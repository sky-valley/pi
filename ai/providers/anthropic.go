package providers

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/sky-valley/pi/ai"
	"github.com/sky-valley/pi/internal/jstext"
)

const (
	anthropicVersion          = "2023-06-01"
	fineGrainedToolStreamBeta = "fine-grained-tool-streaming-2025-05-14"
	interleavedThinkingBeta   = "interleaved-thinking-2025-05-14"
	serverSideFallbackBeta    = "server-side-fallback-2026-07-01"
	// The two betas that turn on managed ("mid-conversation") effort: an
	// effort-only system message per turn, plus the thinking block_binding
	// controls that let a prefix mismatch drop a block instead of 400ing
	// (upstream 4e69b0c28).
	midConvoOutputConfigBeta = "mid-conversation-output-config-2026-07-01"
	thinkingBindingBeta      = "thinking-binding-controls-2026-08-01"
	// inlineToolsBeta turns on tool_addition blocks carrying inline tool
	// definitions, and tool_removal blocks, in mid-conversation system messages
	// (upstream b271b0a52; it replaced 9e05370b2's
	// mid-conversation-tool-changes-2026-07-01, whose additions only
	// referenced tools by name).
	inlineToolsBeta         = "inline-tools-2026-09-15"
	claudeCodeVersion       = "2.1.322"
	anthropicDefaultBaseURL = "https://api.anthropic.com"
)

// deferredToolPlaceholder is pi's DEFERRED_TOOL_PLACEHOLDER: a stable deferred
// tool declared whenever native tool changes are in use. Anthropic adds hidden
// prompt scaffolding for mid-conversation tool changes; declaring this
// placeholder from the first request keeps that scaffolding in the cached
// prefix, so the first tool change does not invalidate the cache (measured
// upstream: a full miss without it). It is never activated and the model cannot
// see it.
//
// pi shares one module-level object; this builds a fresh one per request,
// because the request body is handed to OnPayload, and a hook that edits the
// map it was given must not change the next request's placeholder.
func deferredToolPlaceholder() map[string]any {
	return map[string]any{
		"name":          "__pi_deferred_placeholder__",
		"description":   "Reserved placeholder. Never available. Never call this.",
		"input_schema":  map[string]any{"type": "object", "properties": map[string]any{}, "required": []string{}},
		"defer_loading": true,
	}
}

// claudeCodeTools is the canonical Claude Code 2.x tool-name casing used in
// OAuth "stealth" mode.
var claudeCodeTools = []string{
	"Read", "Write", "Edit", "Bash", "Grep", "Glob", "AskUserQuestion",
	"EnterPlanMode", "ExitPlanMode", "KillShell", "NotebookEdit", "Skill",
	"Task", "TaskOutput", "TodoWrite", "WebFetch", "WebSearch",
}

var ccToolLookup = func() map[string]string {
	m := map[string]string{}
	for _, t := range claudeCodeTools {
		m[strings.ToLower(t)] = t
	}
	return m
}()

func toClaudeCodeName(name string) string {
	if c, ok := ccToolLookup[strings.ToLower(name)]; ok {
		return c
	}
	return name
}

func fromClaudeCodeName(name string, tools []ai.Tool) string {
	lower := strings.ToLower(name)
	for _, t := range tools {
		if strings.ToLower(t.Name) == lower {
			return t.Name
		}
	}
	return name
}

// claudeCodeNameOf is pi's `fromClaudeCodeName(event.content_block.name,
// currentTools)` on a tool_use block's raw name. With current tools, its
// `name.toLowerCase()` throws V8's TypeError for a name that is not a string,
// which fails the stream.
func claudeCodeNameOf(raw json.RawMessage, tools []ai.Tool) (string, error) {
	name, isString := rawString(raw)
	if isString || len(tools) == 0 {
		return fromClaudeCodeName(name, tools), nil
	}
	if _, err := rawRead(raw, "toLowerCase"); err != nil {
		return "", err // undefined or null
	}
	return "", errors.New("name.toLowerCase is not a function")
}

// AnthropicOptions are the provider-native options for streamAnthropic.
type AnthropicOptions struct {
	ai.StreamOptions
	// ThinkingProvided mirrors pi's tri-state `thinkingEnabled?: boolean`
	// (anthropic.ts:951,975-977): when false (the zero value, pi `undefined`)
	// the `thinking` key is omitted entirely; when true, ThinkingEnabled
	// selects enabled/adaptive vs an explicit {type:"disabled"}.
	ThinkingProvided     bool
	ThinkingEnabled      bool
	ThinkingBudgetTokens int
	Effort               string // low|medium|high|xhigh|max
	ThinkingDisplay      string // summarized|omitted
	InterleavedThinking  *bool
	ToolChoice           any
	// ClaudeCodeToolNames, with an OAuth token (Claude Pro/Max), sends tools
	// under Claude Code's names (bash as Bash, read as Read, ...), so the
	// model sees those names; tool calls in the reply are mapped back to the
	// request's tool names. nil means true (pi's `claudeCodeToolNames !==
	// false`). The Claude Code system line and the OAuth headers do not
	// depend on it.
	ClaudeCodeToolNames *bool
}

// claudeCodeToolNames reports whether a request renames its tools to Claude
// Code's: only with an OAuth token, and unless the option turns it off.
func (o *AnthropicOptions) claudeCodeToolNames(oauth bool) bool {
	return oauth && (o == nil || o.ClaudeCodeToolNames == nil || *o.ClaudeCodeToolNames)
}

// AnthropicMessagesSettings are the options AnthropicMessagesStreams applies
// to every request (pi AnthropicMessagesSettings); a request's own options win.
type AnthropicMessagesSettings struct {
	// ClaudeCodeToolNames is AnthropicOptions.ClaudeCodeToolNames for every
	// request, e.g. a pointer to false to keep tool names under OAuth.
	ClaudeCodeToolNames *bool
}

// applyTo fills the options a request left unset from the settings (pi's
// `{ ...settings, ...options }`).
func (s AnthropicMessagesSettings) applyTo(o *AnthropicOptions) {
	if o.ClaudeCodeToolNames == nil {
		o.ClaudeCodeToolNames = s.ClaudeCodeToolNames
	}
}

// AnthropicMessagesStreams is the anthropic-messages api with settings
// applied to every request (pi anthropicMessagesStreams, and
// anthropicMessagesApi(settings), which only defers loading it). Its streams
// go into ai.CreateProvider like the built-in ones.
func AnthropicMessagesStreams(settings AnthropicMessagesSettings) ai.ProviderStreams {
	return ai.ProviderStreams{
		Stream: func(ctx context.Context, model *ai.Model, req ai.TranscriptContext, opts *ai.StreamOptions) *ai.AssistantMessageEventStream {
			aopts := &AnthropicOptions{}
			if opts != nil {
				aopts.StreamOptions = *opts
			}
			settings.applyTo(aopts)
			return StreamAnthropic(ctx, model, req, aopts)
		},
		StreamSimple: func(ctx context.Context, model *ai.Model, req ai.TranscriptContext, opts *ai.SimpleStreamOptions) *ai.AssistantMessageEventStream {
			return streamSimpleAnthropic(ctx, model, req, settings, opts)
		},
	}
}

// AnthropicCompat holds resolved Anthropic-messages compatibility flags.
type anthropicCompat struct {
	supportsEagerToolInputStreaming bool
	supportsLongCacheRetention      bool
	sendSessionAffinityHeaders      bool
	// sessionAffinityFormat selects the session-affinity header name (pi
	// AnthropicMessagesCompat.sessionAffinityFormat, upstream bbb61e34a).
	// "openrouter" sends x-session-id; EVERY other value, "" (pi's undefined)
	// included, sends x-session-affinity. Unlike the completions compat this is
	// a single literal upstream, not the three-member format union — it selects
	// a name, and it is never a second enable switch.
	sessionAffinityFormat       string
	supportsCacheControlOnTools bool
	supportsTemperature         bool
	allowEmptySignature         bool
	forceAdaptiveThinking       bool
	// supportsStrictTools reports whether the provider accepts Anthropic strict
	// tool schemas. Default: false.
	supportsStrictTools bool
	// supportsMidConvoEffort reports whether this exact model transport accepts
	// effort-only system messages and thinking binding controls (pi
	// AnthropicMessagesCompat.supportsMidConvoEffort, upstream 4e69b0c28).
	// Default: false. It is a transport capability, not a preference: when set,
	// EVERY request on the model is adaptive-thinking with drop_block binding and
	// carries its per-turn effort in the message list instead of in
	// output_config, and temperature is never sent.
	supportsMidConvoEffort bool
	// supportsMidConvoSystemMessages reports whether the model accepts system
	// messages after the conversation has started (pi
	// AnthropicMessagesCompat.supportsMidConvoSystemMessages, upstream
	// 9e05370b2). Default: false, which folds every later system message into
	// the leading system prompt before the request is built.
	supportsMidConvoSystemMessages bool
	// supportsMidConvoToolChanges reports whether the model accepts
	// tool_addition blocks with inline tool definitions
	// (inline-tools-2026-09-15) and tool_removal blocks in those system messages
	// (pi AnthropicMessagesCompat.supportsMidConvoToolChanges, upstream
	// 9e05370b2, b271b0a52). Default: false. It takes effect only together with
	// supportsMidConvoSystemMessages.
	supportsMidConvoToolChanges bool
	// supportsMessageThreads reports whether the endpoint keeps Anthropic
	// message threads, so a request with a session id can send only the new
	// messages and continue from the previous reply (pi
	// AnthropicMessagesCompat.supportsMessageThreads, upstream a758f3ae4).
	// Default: true for a baseUrl on api.anthropic.com, whatever the provider
	// id (upstream 49fe0a237), false otherwise: a gateway that drops the
	// unknown `thread` field would silently turn a `continue` into a request
	// without the earlier conversation.
	supportsMessageThreads bool
	// allowedFallbackModels are the catalog's permitted server-side fallback
	// models: what the request's `fallbacks` field lists, what turns the fallback
	// beta on, and where the local pricing used to cost a response one of them
	// actually served comes from (pi
	// AnthropicMessagesCompat.allowedFallbackModels).
	allowedFallbackModels []anthropicAllowedFallbackModel
}

// anthropicAllowedFallbackModel is one entry of the catalog's
// `compat.allowedFallbackModels` (pi AnthropicAllowedFallbackModel, upstream
// ed867e909). Go models the compat blob as raw JSON, so the shape lives next to
// the decoder that consumes it rather than in the ai package.
//
// Cost is a pointer even though pi now types it as required, because pi's
// requirement is a TypeScript contract over a value the catalog delivers as
// untyped JSON, and the runtime read is still `find(...)?.cost` under a
// truthiness gate. A pointer reproduces that read on every blob a generator
// could emit: an entry with pricing swaps (a zero-priced one included — an
// object is truthy in JS), while a missing or null `cost` yields no swap, the
// same as `undefined`. Reading it as a value would invent free pricing for both.
type anthropicAllowedFallbackModel struct {
	Provider string        `json:"provider"`
	Model    string        `json:"model"`
	Cost     *ai.ModelCost `json:"cost"`
}

// anthropicFallbackWire is the provider-facing form of one permitted fallback:
// pi projects every entry down to `{ model }` before the request, so neither the
// provider id nor the local pricing reaches Anthropic (pi's explicit
// `.map(fallback => ({ model: fallback.model }))` in buildParams, upstream
// ed867e909). Keeping the projection in a type rather than in a literal makes
// the stripping structural — there is no field here for a provider or a cost to
// travel in.
type anthropicFallbackWire struct {
	Model string `json:"model"`
}

func getAnthropicCompat(model *ai.Model) anthropicCompat {
	// pi 6184307c removed provider/baseUrl auto-detection here, and bbb61e34a
	// brought it back for the two session-affinity keys ALONE: OpenRouter
	// defaults to sending, under its own header name. Every other default stays
	// OpenAI-standard, with fireworks / cloudflare-ai-gateway-anthropic values
	// supplied explicitly by the catalog (model.compat), and
	// sendSessionAffinityHeaders still defaults to false everywhere else.
	isOpenRouter := model.Provider == "openrouter" || strings.Contains(model.BaseURL, "openrouter.ai")
	c := anthropicCompat{
		supportsEagerToolInputStreaming: true,
		supportsLongCacheRetention:      true,
		sendSessionAffinityHeaders:      isOpenRouter,
		supportsCacheControlOnTools:     true,
		supportsTemperature:             true,
		supportsMessageThreads:          strings.Contains(model.BaseURL, "api.anthropic.com"),
	}
	// pi's `?? (isOpenRouter ? "openrouter" : undefined)`: off OpenRouter the
	// format stays unset, which is why sessionAffinityFormatFor is not reused —
	// its "openai" would name a format this adapter does not have.
	if isOpenRouter {
		c.sessionAffinityFormat = sessionAffinityOpenRouter
	}

	// Each key is resolved on its own, as pi's `model.compat?.<key> ?? default`
	// does — a type-mismatched key costs only itself, so the non-bool
	// allowedFallbackModels sits alongside the flags rather than needing its own
	// decode. See compatOverrides.
	o := newCompatOverrides(model.Compat)
	applyCompat(o, "supportsEagerToolInputStreaming", &c.supportsEagerToolInputStreaming)
	applyCompat(o, "supportsLongCacheRetention", &c.supportsLongCacheRetention)
	applyCompat(o, "sendSessionAffinityHeaders", &c.sendSessionAffinityHeaders)
	applyCompat(o, "sessionAffinityFormat", &c.sessionAffinityFormat)
	applyCompat(o, "supportsCacheControlOnTools", &c.supportsCacheControlOnTools)
	applyCompat(o, "supportsTemperature", &c.supportsTemperature)
	applyCompat(o, "allowEmptySignature", &c.allowEmptySignature)
	applyCompat(o, "forceAdaptiveThinking", &c.forceAdaptiveThinking)
	applyCompat(o, "supportsStrictTools", &c.supportsStrictTools)
	applyCompat(o, "supportsMidConvoEffort", &c.supportsMidConvoEffort)
	applyCompat(o, "supportsMidConvoSystemMessages", &c.supportsMidConvoSystemMessages)
	applyCompat(o, "supportsMidConvoToolChanges", &c.supportsMidConvoToolChanges)
	applyCompat(o, "supportsMessageThreads", &c.supportsMessageThreads)
	applyCompat(o, "allowedFallbackModels", &c.allowedFallbackModels)
	return c
}

// usesServerSideFallbackBeta ports pi's shouldUseServerSideFallbackBeta,
// `(model.compat?.allowedFallbackModels?.length ?? 0) > 0` (upstream ed867e909):
// the fallback beta rides on the catalog listing permitted fallback models, not
// on a caller-supplied option. It hangs off the decoded compat rather than off
// *ai.Model so the one call site can reuse the compat it already has instead of
// decoding the blob a second time; pi reads a plain property there and pays
// nothing for it.
func (c anthropicCompat) usesServerSideFallbackBeta() bool {
	return len(c.allowedFallbackModels) > 0
}

// anthropicFallbackModelCost ports pi's
// `allowedFallbackModels?.find(f => f.provider === model.provider && f.model === served)?.cost`
// (anthropic-messages.ts, upstream ed867e909). Both halves of the match matter:
// a catalog entry for another provider's same-named model must not price this
// response. The FIRST match decides, so an entry carrying no pricing yields
// nothing rather than scanning on to a later duplicate — in TS `find` returns the
// first hit and `?.cost` on it is `undefined`.
func anthropicFallbackModelCost(models []anthropicAllowedFallbackModel, provider, modelID string) *ai.ModelCost {
	for _, f := range models {
		if f.Provider == provider && f.Model == modelID {
			return f.Cost
		}
	}
	return nil
}

// anthropicUsageModel is the model a response is COSTED against: the requested
// model, or — when a server-side refusal fallback served it and the catalog
// prices the serving model — that model repriced (pi's
// `fallbackCost ? { ...model, id: responseModel, cost: fallbackCost } : model`,
// upstream ed867e909, 1283afd0d). servedID is message_start's model, which since
// 1283afd0d is no longer the message's own Model.
//
// The swap needs a pricing to have been FOUND, not merely a different served
// model: one the catalog does not list, or lists for another provider, keeps the
// requested model's rates rather than blanking them. The no-swap arm returns the
// caller's own *ai.Model, as pi's `: model` does.
func anthropicUsageModel(model *ai.Model, servedID string) *ai.Model {
	if servedID == model.ID {
		return model
	}
	// Only reached for a served model that differs, so a response no fallback
	// stood in for re-parses no compat blob.
	cost := anthropicFallbackModelCost(getAnthropicCompat(model).allowedFallbackModels, model.Provider, servedID)
	if cost == nil {
		return model
	}
	// pi's spread is a shallow copy: Input, ThinkingLevelMap, SamplingParams,
	// Headers and Compat alias the catalog entry, so nothing beyond ID and Cost may
	// be mutated here — the shared catalog model itself is never written to.
	priced := *model
	priced.ID, priced.Cost = servedID, *cost
	return &priced
}

func resolveCacheRetention(r ai.CacheRetention, env map[string]string) ai.CacheRetention {
	if r != "" {
		return r
	}
	// Match pi: PI_CACHE_RETENTION=long opts the default into long retention.
	// Provider-scoped env overrides win over the OS environment (pi 7f29e7a3).
	if getProviderEnvValue("PI_CACHE_RETENTION", env) == "long" {
		return ai.CacheLong
	}
	return ai.CacheShort
}

type cacheControl struct {
	Type string `json:"type"`
	TTL  string `json:"ttl,omitempty"`
}

func getCacheControl(model *ai.Model, retention ai.CacheRetention, env map[string]string) (ai.CacheRetention, *cacheControl) {
	r := resolveCacheRetention(retention, env)
	if r == ai.CacheNone {
		return r, nil
	}
	cc := &cacheControl{Type: "ephemeral"}
	if r == ai.CacheLong && getAnthropicCompat(model).supportsLongCacheRetention {
		cc.TTL = "1h"
	}
	return r, cc
}

func isOAuthToken(apiKey string) bool { return strings.Contains(apiKey, "sk-ant-oat") }

// hasAnthropicAuthHeader reports whether the request headers already carry the
// credential, which is the escape hatch in pi's assertRequestAuth
// (anthropic-messages.ts:301, upstream 129eb460c):
//
//	if (apiKey) return;
//	if (hasHeader(headers, "authorization") || hasHeader(headers, "x-api-key")
//	    || hasHeader(headers, "cf-aig-authorization")) return;
//	throw new Error(`No API key for provider: ${provider}`);
//
// This is header-OWNED auth: pi's resolver hands the adapter an Authorization
// bearer for ANTHROPIC_AUTH_TOKEN and a cf-aig-authorization for a Cloudflare AI
// Gateway credential, with no apiKey at all, and a consumer may pass any of the
// three itself. Only these three names count, and only for this API — the openai
// adapters take two (clientAPIKey) and google takes none, so the three gates stay
// separate.
//
// pi's hasHeader lowercases the name it compares — with JavaScript's
// toLowerCase (jstext.ToLower), so "X-Ap\u0130-Key" does not match — and
// requires `value !== null && value.trim().length > 0`, so a deletion marker
// (nil here) and a blank value are not credentials.
func hasAnthropicAuthHeader(headers ai.ProviderHeaders) bool {
	for name, value := range headers {
		switch jstext.ToLower(name) {
		case "authorization", "x-api-key", "cf-aig-authorization":
			if value != nil && jstext.Trim(*value) != "" {
				return true
			}
		}
	}
	return false
}

// anthropicAuthToken is ANTHROPIC_AUTH_TOKEN when no key was resolved. pi
// anthropicApiKeyAuth.resolve() consults ANTHROPIC_AUTH_TOKEN ahead of the
// OAuth/API-key env vars and, when set, authenticates via Authorization:
// Bearer (upstream 24e5cc04). GetEnvApiKey deliberately skips it and
// withEnvAPIKey leaves APIKey empty when it is active, so the token surfaces
// here only when no key was resolved — an explicit request key or a stored
// credential (apiKey != "") wins over it, matching pi's credential-first
// precedence.
//
// The arm is the port's own, and has no counterpart in pi's adapter: pi
// resolves ANTHROPIC_AUTH_TOKEN one layer up into the Authorization header
// assertRequestAuth accepts, whereas this adapter reads the env value
// directly so the compat path (ai.StreamSimple, which leaves APIKey empty for
// it) authenticates too.
func anthropicAuthToken(model *ai.Model, apiKey string, env map[string]string) string {
	if model.Provider != "anthropic" || apiKey != "" {
		return ""
	}
	return ai.ProviderEnvValue(ai.AnthropicAuthTokenEnv, env)
}

// anthropicRequestAuth is pi's gate in front of an Anthropic request:
// workload identity federation (upstream a9424cd43) when its config is found,
// otherwise assertRequestAuth — the api key, the auth token, or the credential
// already sitting in a request header (hasAnthropicAuthHeader).
func anthropicRequestAuth(model *ai.Model, apiKey, authToken string, headers ai.ProviderHeaders, env map[string]string) (*anthropicFederation, error) {
	federation := getAnthropicFederation(model, apiKey, authToken, headers, env)
	if federation == nil && apiKey == "" && authToken == "" && !hasAnthropicAuthHeader(headers) {
		return nil, fmt.Errorf("No API key for provider: %s", model.Provider)
	}
	return federation, nil
}

// StreamSimpleAnthropic maps unified reasoning to AnthropicOptions then streams.
//
// Like pi's streamSimple it asserts the request's auth first (upstream
// 8b5899dce), ahead of everything else. pi throws there, before a stream
// exists, and its lazyApi turns the throw into the stream's error with
// createSetupErrorMessage; under G3 (ai/stream.go) the port renders it as
// ai.ErrorStreamContext, which builds that same message — errorMessage before
// timestamp. The full Stream path fails inside its own output object, as pi's
// stream does.
func StreamSimpleAnthropic(ctx context.Context, model *ai.Model, req ai.TranscriptContext, opts *ai.SimpleStreamOptions) *ai.AssistantMessageEventStream {
	return streamSimpleAnthropic(ctx, model, req, AnthropicMessagesSettings{}, opts)
}

// streamSimpleAnthropic is pi's streamSimpleWith: StreamSimpleAnthropic with
// settings applied, which the unified options cannot override.
func streamSimpleAnthropic(ctx context.Context, model *ai.Model, req ai.TranscriptContext, settings AnthropicMessagesSettings, opts *ai.SimpleStreamOptions) *ai.AssistantMessageEventStream {
	var base ai.StreamOptions
	if opts != nil {
		base = opts.StreamOptions
	}
	if _, err := anthropicRequestAuth(model, base.APIKey, anthropicAuthToken(model, base.APIKey, base.Env), base.Headers, base.Env); err != nil {
		return ai.ErrorStreamContext(ctx, model, err)
	}
	// pi buildBaseOptions: maxTokens = clamp(options?.maxTokens ?? model.maxTokens).
	// Anthropic ignores samplingParams when building its body, exactly like pi.
	baseMaxTokens := ai.ClampMaxTokensToContext(model, req, ai.SimpleMaxTokensDefault(model, opts))
	base.MaxTokens = &baseMaxTokens
	aopts := AnthropicOptions{StreamOptions: base}
	settings.applyTo(&aopts)
	if opts != nil {
		// The unified option carries only pi's "auto"/"none"; buildParams wraps a
		// bare string as {type: ...}, which is the shape those two need.
		if opts.ToolChoice != "" {
			aopts.ToolChoice = string(opts.ToolChoice)
		}
	}

	reasoning := ai.ThinkingLevel("")
	if opts != nil {
		reasoning = opts.Reasoning
	}
	// pi streamSimpleAnthropic always passes thinkingEnabled explicitly
	// (false for no reasoning, true otherwise) — so Provided is always set here.
	aopts.ThinkingProvided = true
	if reasoning == "" {
		aopts.ThinkingEnabled = false
		return StreamAnthropic(ctx, model, req, &aopts)
	}

	compat := getAnthropicCompat(model)
	if compat.forceAdaptiveThinking {
		aopts.ThinkingEnabled = true
		aopts.Effort = mapThinkingLevelToEffort(model, reasoning)
		return StreamAnthropic(ctx, model, req, &aopts)
	}

	var budgets *ai.ThinkingBudgets
	if opts != nil {
		budgets = opts.ThinkingBudgets
	}
	adjustedMaxTokens, thinkingBudget := adjustMaxTokensForThinking(base.MaxTokens, model.MaxTokens, reasoning, budgets)
	// pi: maxTokens = clampMaxTokensToContext(model, context, adjusted.maxTokens);
	// thinkingBudgetTokens = min(adjusted.thinkingBudget, max(0, maxTokens-1024)).
	mt := ai.ClampMaxTokensToContext(model, req, adjustedMaxTokens)
	aopts.MaxTokens = &mt
	aopts.ThinkingEnabled = true
	aopts.ThinkingBudgetTokens = min(thinkingBudget, max(0, mt-1024))
	return StreamAnthropic(ctx, model, req, &aopts)
}

func mapThinkingLevelToEffort(model *ai.Model, level ai.ThinkingLevel) string {
	if model.ThinkingLevelMap != nil {
		if mapped, ok := model.ThinkingLevelMap[ai.ModelThinkingLevel(level)]; ok && mapped != nil {
			return *mapped
		}
	}
	switch level {
	case ai.ThinkingMinimal, ai.ThinkingLow:
		return "low"
	case ai.ThinkingMedium:
		return "medium"
	case ai.ThinkingHigh:
		return "high"
	default:
		return "high"
	}
}

// minAnswerTokens is pi's MIN_ANSWER_TOKENS (simple-options.ts, d07889da0):
// tokens always left for the answer when a thinking budget shares the response
// ceiling. Shared with the openai-completions top-level thinking budget field
// and with clampThinkingBudgetToAnswerRoom (pi b23741269).
const minAnswerTokens = 1024

// resolveThinkingBudgets merges the caller's per-level overrides over pi's
// default thinking budgets (pi: `{...defaultBudgets, ...customBudgets}`).
func resolveThinkingBudgets(custom *ai.ThinkingBudgets) map[ai.ThinkingLevel]int {
	budgets := map[ai.ThinkingLevel]int{
		ai.ThinkingMinimal: 1024, ai.ThinkingLow: 2048, ai.ThinkingMedium: 8192, ai.ThinkingHigh: 16384,
	}
	if custom != nil {
		if custom.Minimal != nil {
			budgets[ai.ThinkingMinimal] = *custom.Minimal
		}
		if custom.Low != nil {
			budgets[ai.ThinkingLow] = *custom.Low
		}
		if custom.Medium != nil {
			budgets[ai.ThinkingMedium] = *custom.Medium
		}
		if custom.High != nil {
			budgets[ai.ThinkingHigh] = *custom.High
		}
	}
	return budgets
}

// clampReasoning is pi's clampReasoning (simple-options.ts): the token-budget
// tables have no xhigh/max rows, so both levels collapse to high.
func clampReasoning(level ai.ThinkingLevel) ai.ThinkingLevel {
	if level == ai.ThinkingXHigh || level == ai.ThinkingMax {
		return ai.ThinkingHigh
	}
	return level
}

// thinkingBudgetForLevel is pi's thinkingBudgetForLevel (simple-options.ts:68,
// upstream b23741269): the per-level budget after xhigh/max collapse to high,
// read from pi's defaults with the caller's overrides merged over.
func thinkingBudgetForLevel(level ai.ThinkingLevel, custom *ai.ThinkingBudgets) int {
	return resolveThinkingBudgets(custom)[clampReasoning(level)]
}

// clampThinkingBudgetToAnswerRoom is pi's clampThinkingBudgetToAnswerRoom
// (simple-options.ts:75, upstream b23741269): cap a thinking budget so at least
// minAnswerTokens remain when it shares a response ceiling with the answer.
func clampThinkingBudgetToAnswerRoom(thinkingBudget, ceiling int) int {
	return min(thinkingBudget, max(0, ceiling-minAnswerTokens))
}

func adjustMaxTokensForThinking(baseMaxTokens *int, modelMaxTokens int, level ai.ThinkingLevel, custom *ai.ThinkingBudgets) (int, int) {
	thinkingBudget := thinkingBudgetForLevel(level, custom)
	var maxTokens int
	if baseMaxTokens == nil {
		maxTokens = modelMaxTokens
	} else {
		maxTokens = *baseMaxTokens + thinkingBudget
		if maxTokens > modelMaxTokens {
			maxTokens = modelMaxTokens
		}
	}
	if maxTokens <= thinkingBudget {
		thinkingBudget = clampThinkingBudgetToAnswerRoom(thinkingBudget, maxTokens)
	}
	return maxTokens, thinkingBudget
}

var toolIDCleaner = regexp.MustCompile(`[^a-zA-Z0-9_-]`)

func normalizeToolCallID(id string) string {
	cleaned := toolIDCleaner.ReplaceAllString(id, "_")
	if len(cleaned) > 64 {
		cleaned = cleaned[:64]
	}
	return cleaned
}

// errAnthropicNoBody is what pi's iterateAnthropicEvents throws on its first
// iteration when the response's body is null (nullResponseBody), after pi has
// awaited onResponse and pushed start.
var errAnthropicNoBody = errors.New("Attempted to iterate over an Anthropic response with no body")

// StreamAnthropic streams an assistant response from the Anthropic Messages API.
//
// The transcript is resolved before anything reads it: a model with
// supportsMidConvoSystemMessages keeps later system messages in place, and
// every other model has them folded into the leading one. The request, the
// Copilot headers and the OAuth tool-name mapping all see the resolved
// transcript and its current tools.
func StreamAnthropic(ctx context.Context, model *ai.Model, req ai.TranscriptContext, opts *AnthropicOptions) *ai.AssistantMessageEventStream {
	stream := ai.NewAssistantMessageEventStream()
	if opts == nil {
		opts = &AnthropicOptions{}
	}
	compat := getAnthropicCompat(model)
	normalized := ai.ResolveTranscript(req, compat.supportsMidConvoSystemMessages)
	currentTools := ai.GetCurrentTools(normalized.Messages)

	go func() {
		output := &ai.AssistantMessage{
			Content: ai.ContentList{}, Api: model.Api, Provider: model.Provider, Model: model.ID,
			StopReason: ai.StopPending, Timestamp: nowMillis(),
		}
		fail := func(err error) {
			if ctx != nil && ctx.Err() != nil {
				output.StopReason = ai.StopAborted
			} else {
				output.StopReason = ai.StopError
			}
			output.ErrorMessage = withCauseDetail(err)
			stream.Push(ai.AssistantMessageEvent{Type: ai.EventError, Reason: output.StopReason, Error: output})
			stream.End()
		}

		apiKey := opts.APIKey
		authToken := anthropicAuthToken(model, apiKey, opts.Env)
		federation, err := anthropicRequestAuth(model, apiKey, authToken, opts.Headers, opts.Env)
		if err != nil {
			fail(err)
			return
		}
		// pi never sniffs an OAuth token for github-copilot, whose createClient
		// branch comes ahead of the sniff. An auth-token request is a plain
		// bearer credential, not OAuth, so it never triggers the OAuth body
		// either.
		oauth := authToken == "" &&
			model.Provider != "github-copilot" &&
			isOAuthToken(apiKey)
		claudeCodeToolNames := opts.claudeCodeToolNames(oauth)

		// threadSessionID is the session whose requests may use message threads,
		// "" when threads do not apply: they need a session id, prompt caching
		// and an endpoint that keeps threads (upstream a758f3ae4). A session for
		// which the endpoint rejected threads still sends the threads beta, which
		// the resend that turned them off was accepted with; prepare just sends
		// no `thread` for it.
		threadSessionID := ""
		if compat.supportsMessageThreads && resolveCacheRetention(opts.CacheRetention, opts.Env) != ai.CacheNone {
			threadSessionID = opts.SessionID
		}

		// prepare is one pass of pi's request loop up to the send: the params
		// built — with every strict:"prefer" tool non-strict once the strict-tool
		// fallback is on — and handed to onPayload.
		prepare := func(disablePreferredStrictTools bool) (body map[string]any, hasPreferredStrictTools bool, err error) {
			built, err := buildAnthropicParams(model, normalized, oauth, opts, anthropicBuildFlags{
				disablePreferredStrictTools: disablePreferredStrictTools,
				messageThreads:              threadSessionID != "",
			})
			if err != nil {
				return nil, false, err
			}
			// A response that ran with effort markers records the effort of the
			// last one, so the NEXT request can replay this turn at the same
			// level rather than at the current one (pi 4e69b0c28). pi reads it
			// off the params built (upstream dc939913f), before onPayload; a
			// request without markers leaves it empty, pi's `undefined`.
			if built.providerThinkingLevel != "" {
				output.ProviderThinkingLevel = built.providerThinkingLevel
			}
			body = built.body
			if opts.OnPayload != nil {
				next, perr := opts.OnPayload(body, model)
				if perr != nil {
					// pi: a throw from onPayload propagates and fails the stream.
					return nil, false, perr
				}
				// pi: any `!== undefined` return replaces the params wholesale —
				// except `stream`, which is re-forced to true immediately
				// afterwards (`params = {...next, stream: true}`, upstream
				// 4e69b0c28). A hook cannot turn a streaming request into a
				// non-streaming one.
				//
				// The spread builds a FRESH object, so the map the hook returned
				// stays the hook's: copying rather than writing through it keeps a
				// hook that kept a reference (or handed back the very map it was
				// given) from seeing the request mutate under it. Copying also
				// gives a nil map the meaning pi gives `{...null, stream: true}` —
				// a body of just the re-forced flag — instead of panicking on a
				// write to a nil map.
				if m, ok := next.(map[string]any); ok {
					overridden := make(map[string]any, len(m)+1)
					maps.Copy(overridden, m)
					overridden["stream"] = true
					body = overridden
				}
			}
			return body, built.hasPreferredStrictTools, nil
		}
		// encode turns a body into the wire body and the per-request
		// anthropic-beta value, as the SDK's create() does with the params it is
		// handed.
		encode := func(body map[string]any) (payload []byte, betaHeader *string, err error) {
			// The beta namespace rewrites a deprecated top-level `output_format`
			// into `output_config.format` before it looks at anything else, and
			// refuses a params object carrying both (transformOutputFormat,
			// @anthropic-ai/sdk resources/beta/messages/messages.js). pi never
			// emits `output_format`, so only an onPayload hook reaches either
			// path.
			body, err = transformAnthropicOutputFormat(body)
			if err != nil {
				return nil, nil, err
			}
			// The SDK's beta namespace destructures `betas` OUT of the params
			// object and re-emits it as the per-request `anthropic-beta` header,
			// so it never reaches the wire body — but it is in the object
			// `onPayload` sees, which is why buildAnthropicParams puts it there.
			body, betaHeader = splitAnthropicBetas(body)
			payload, err = json.Marshal(body)
			return payload, betaHeader, err
		}

		// pi's loop opens each pass with signal.throwIfAborted() (upstream
		// d4d53612b), whose default reason is the AbortError undici's fetch
		// rejects with, so an already-aborted stream fails before its params are
		// built or onPayload runs.
		if ctx != nil && ctx.Err() != nil {
			fail(errOperationAborted)
			return
		}
		// A session whose strict tools Claude already rejected or could not
		// follow sends its strict:"prefer" tools non-strict from the start
		// (upstream 45344bd3a, 0f4cef67b); a request without a session tries
		// strict every time.
		disablePreferredStrictTools := strictToolRejectedSessions.rejected(opts.SessionID)
		params, hasPreferredStrictTools, err := prepare(disablePreferredStrictTools)
		if err != nil {
			fail(err)
			return
		}

		baseURL := model.BaseURL
		if baseURL == "" {
			baseURL = anthropicDefaultBaseURL
		}
		// pi calls `client.beta.messages.create(...)`, and the SDK's beta
		// namespace posts to `/v1/messages?beta=true` (upstream 4e69b0c28). The
		// query string is part of the request pi makes; difftest compares bodies
		// only, so it is pinned by test instead.
		// The SDK's buildURL makes the request URL with `new URL(...)` before
		// anything else about the request, and fetch sends what that makes of
		// it (requestURL). A bad URL fails each send after its body is encoded,
		// as create() converts the params before it builds the URL.
		url, urlErr := requestURL(sdkJoinURL(baseURL, "/v1/messages?beta=true"))
		// pi builds the client once per stream, and its constructor reads the
		// environment then (see anthropicClientHeaders).
		headers := anthropicClientHeaders(model, opts, oauth, apiKey, authToken, normalized.Messages)
		retry := retryFromOptions(opts.StreamOptions, anthropicSDKErrorMessage)
		// Each failed attempt reaches onResponse (upstream 8a57d42a5): the
		// rejection a strict-tools or thread fallback answers included.
		retry.onErrorResponse = errorResponseReporter(opts.OnResponse, model, responseHeadersRecord)
		// pi's federation client: one per base URL, config and fetch, so its
		// token cache outlives the request (anthropicFederationTokens).
		var tokens *anthropicTokenCache
		if federation != nil {
			tokens = anthropicFederationTokens(baseURL, federation, retry.httpClient)
			// shouldRetry: a 401 from a request that sent the cached token
			// invalidates it, so the next request exchanges afresh.
			retry.onErrorStatus = func(status int) {
				if status == http.StatusUnauthorized {
					tokens.invalidate()
				}
			}
		}
		headers.validate = anthropicValidateHeaders(tokens != nil)
		// The wire body and anthropic-beta value of the request being sent.
		var payload []byte
		var betaHeader *string
		build := func() (*http.Request, error) {
			r, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
			if err != nil {
				return nil, err
			}
			attempt := headers
			// The betas header is a PER-REQUEST header in the SDK, so it beats
			// every default header the merge produced — including one the
			// consumer spelled differently, and including the empty-string value
			// an empty `betas` list produces, which REPLACES the inherited header
			// rather than leaving it standing. The beta namespace builds it
			// before the client builds any other header, so its value is
			// converted, and refused, first (see sdkHeaders).
			if betaHeader != nil {
				attempt.request = []recordEntry{{"anthropic-beta", *betaHeader}}
			}
			if tokens != nil {
				// The SDK builds the per-request headers before the request, and
				// authHeaders awaits the token (exchanging when it must) as the
				// request is built: each attempt is a fresh create() in pi, so
				// each asks the cache. The token goes out in the SDK's auth
				// bundle, as `Authorization: Bearer <token>`.
				if _, err := headerValues(attempt.request); err != nil {
					return nil, err
				}
				token, err := tokens.getToken(ctx)
				if err != nil {
					return nil, err
				}
				attempt.auth = []recordEntry{{"authorization", "Bearer " + token}}
			}
			if err := attempt.apply(r.Header); err != nil {
				return nil, err
			}
			if tokens != nil {
				appendAnthropicOAuthBeta(r.Header)
			}
			return r, nil
		}

		// send is one create() of the body, with its retries: a 2xx response,
		// or the rejection as an *anthropicAPIError, or the error that kept the
		// request from being answered.
		send := func(body map[string]any) (*http.Response, error) {
			var err error
			if payload, betaHeader, err = encode(body); err != nil {
				return nil, err
			}
			if urlErr != nil {
				return nil, urlErr
			}
			resp, err := sendWithRetry(ctx, build, retry)
			if err != nil {
				return nil, sdkFetchError(err)
			}
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return resp, nil
			}
			nullResponseBody(resp) // a nil Body reads as an empty one
			data, err := readSDKErrorBody(ctx, sdkResponseBody(ctx, resp, opts.HTTPClient))
			resp.Body.Close()
			if err != nil {
				return nil, err
			}
			if err := retry.reportErrorResponse(resp); err != nil {
				return nil, err
			}
			// pi surfaces the SDK's APIError message as is.
			return nil, &anthropicAPIError{status: resp.StatusCode, body: data, message: anthropicSDKErrorMessage(resp.StatusCode, data)}
		}

		// A rejection of strict tools for Anthropic's own limits is retried once
		// with the preferred ones non-strict (upstream d4d53612b): only a
		// rejected request, never a started stream, and never a second time,
		// nor at all once the session's preferred tools already went non-strict.
		var resp *http.Response
		// thread is the thread request that produced resp; nil when no
		// `thread` was sent.
		var thread *anthropicThreadRequest
		for {
			// A replay such as cache warming neither continues the session's
			// thread nor replaces it (StreamOptions.DisableContinuation).
			var prepared *anthropicThreadRequest
			if threadSessionID != "" && !opts.DisableContinuation {
				prepared = anthropicThreads.prepare(model, threadSessionID, params)
			}
			if prepared != nil {
				resp, thread, err = anthropicThreads.send(ctx, prepared, params, send, output)
			} else {
				resp, err = send(params)
			}
			if err == nil {
				break
			}
			var rejected *anthropicAPIError
			if !errors.As(err, &rejected) {
				fail(err)
				return
			}
			var reason strictToolRejectionReason
			if (ctx == nil || ctx.Err() == nil) && !disablePreferredStrictTools && hasPreferredStrictTools {
				reason = anthropicStrictToolRejectionReason(rejected.status, rejected.body, rejected.message)
			}
			if reason == "" {
				fail(errors.New(rejected.message))
				return
			}
			disablePreferredStrictTools = true
			strictToolRejectedSessions.markRejected(opts.SessionID)
			output.Diagnostics = append(output.Diagnostics, ai.Diagnostic{
				Type:      "anthropic_strict_tools_fallback",
				Timestamp: nowMillis(),
				Error:     &ai.DiagnosticErrorInfo{Message: rejected.message},
				Details:   ai.OrderedObject{{Key: "reason", Value: string(reason)}},
			})
			if ctx != nil && ctx.Err() != nil {
				fail(errOperationAborted)
				return
			}
			if params, hasPreferredStrictTools, err = prepare(true); err != nil {
				fail(err)
				return
			}
		}
		nullBody := nullResponseBody(resp)
		defer resp.Body.Close()
		respBody := sdkResponseBody(ctx, resp, opts.HTTPClient)

		// pi awaits onResponse once the SDK has returned the response — a
		// non-2xx one the SDK throws on was reported by send — and before
		// pushing start; a throw fails the stream.
		if opts.OnResponse != nil {
			if err := opts.OnResponse(ai.ProviderResponse{Status: resp.StatusCode, Headers: responseHeadersRecord(resp)}, model); err != nil {
				fail(err)
				return
			}
		}

		stream.Push(ai.AssistantMessageEvent{Type: ai.EventStart, Partial: output.Clone()})
		if nullBody {
			fail(errAnthropicNoBody)
			return
		}

		// blocks is pi's `output.content` as its handler holds it: each block's
		// builder with the raw seeds of its text, thinking and signature, which
		// pi converts only when a delta is appended to them (see anthropicSeed).
		type anthropicBlock struct {
			*blockBuilder
			seeds anthropicSeeds
		}
		var blocks []*anthropicBlock
		materialize := func() {
			content := make(ai.ContentList, len(blocks))
			for i, b := range blocks {
				content[i] = b.toContent()
			}
			output.Content = content
		}
		// openBlocks is pi's openBlocks Map (upstream f715a15c1): the stream
		// state per Anthropic block index, kept off the content blocks — where
		// the block sits in the content and, for a tool call, the arguments
		// stream. A Map finds a key by SameValueZero, which rawStrictEqual is
		// for values from separately parsed events: a string "0" finds no
		// block started at 0, an absent index finds one started without an
		// index, and an object finds nothing. A block started at an index
		// still open takes it over (Map.set), and its stop deletes it.
		type openAnthropicBlock struct {
			index        json.RawMessage
			contentIndex int
			arguments    *ai.ToolCallArgumentsStream
		}
		var openBlocks []openAnthropicBlock
		findOpen := func(index json.RawMessage) int {
			for i, open := range openBlocks {
				if rawStrictEqual(open.index, index) {
					return i
				}
			}
			return -1
		}
		setOpen := func(open openAnthropicBlock) {
			if i := findOpen(open.index); i >= 0 {
				openBlocks[i] = open
				return
			}
			openBlocks = append(openBlocks, open)
		}

		// The model to cost against, recomputed on every message_start and read by
		// both cost sites below. A stream that never delivers one prices at the
		// requested model, as pi does (anthropic-messages.ts:543).
		usageModel := model

		// The last input_transformations list the stream reported. Anthropic
		// resends the whole list rather than a delta, so a later event REPLACES
		// what an earlier one said — including an empty list, which retracts it.
		var inputTransformations []any

		// pi awaits options.onProviderStreamEvent(event, model) first thing in
		// the loop, with the model the stream was called with.
		var onEvent func(any) error
		if opts.OnProviderStreamEvent != nil {
			onEvent = func(data any) error { return opts.OnProviderStreamEvent(data, model) }
		}

		// Each branch reads the event's properties as pi's handler does (see
		// jsread.go): a member of an unexpected type is whatever value it is,
		// and a property read from a missing or null sub-object throws V8's
		// TypeError in pi's read order, failing the stream.
		sawStart, sawStop := false, false
		// errorMessageSet is whether pi's output.errorMessage is truthy: once a
		// stop reason assigned one, however empty its text (see
		// mapAnthropicStopReason).
		errorMessageSet := false
		err = iterateAnthropicSSE(respBody, ctx, onEvent, func(ev rawObject) error {
			typ, _ := rawStringBytes(ev["type"])
			switch string(typ) {
			case "message_start":
				sawStart = true
				msg, err := rawRead(ev["message"], "id")
				if err != nil {
					return err
				}
				output.ResponseID, _ = rawString(msg["id"])
				if list, ok := parseAnthropicInputTransformations(msg["input_transformations"]); ok {
					inputTransformations = list
				}
				// pi 1283afd0d: the message keeps the REQUESTED id, so signed
				// thinking still replays as this model's own when a relay relabels
				// the model; a served model that differs (a server-side refusal
				// fallback, or a relabel) is recorded beside it. A message_start
				// naming the requested id leaves an earlier one standing, while
				// one with no model clears it (pi assigns undefined).
				served, _ := rawString(msg["model"])
				if served != model.ID {
					output.ResponseModel = served
				}
				// pi ed867e909: a response a server-side refusal fallback served is
				// billed at the SERVING model's rates, taken from the catalog.
				// Assigned unconditionally, as pi's ternary is, so a second
				// message_start reprices rather than sticking to the first.
				usageModel = anthropicUsageModel(model, served)
				usage, err := rawRead(msg["usage"], "input_tokens")
				if err != nil {
					return err
				}
				applyMessageStartUsage(&output.Usage, usage)
				ai.CalculateCost(usageModel, &output.Usage)
			case "content_block_start":
				block, err := rawRead(ev["content_block"], "type")
				if err != nil {
					return err
				}
				blockType, _ := rawString(block["type"])
				// A `fallback` block announces that Anthropic served the request
				// with a different model. Before any content it is informational
				// and skipped; after content it means the swap happened mid-output,
				// which pi refuses rather than stitching two models' text together
				// (upstream 4e69b0c28).
				if blockType == "fallback" {
					if len(blocks) > 0 {
						return fmt.Errorf("Anthropic performed an unsupported mid-output model fallback")
					}
					return nil
				}
				var b *blockBuilder
				var seeds anthropicSeeds
				var evType ai.EventType
				switch blockType {
				case "text":
					// The start event may already carry the block's first chunk; seed
					// the builder with it so the deltas that follow append to it.
					// pi: `text: event.content_block.text ?? ""`.
					b = &blockBuilder{kind: "text"}
					var text string
					text, seeds.text = anthropicSeed(block["text"])
					b.text.WriteString(text)
					evType = ai.EventTextStart
				case "thinking":
					// pi: `thinking: ... ?? ""` and `thinkingSignature: ... ?? ""`.
					b = &blockBuilder{kind: "thinking"}
					var thinking string
					thinking, seeds.thinking = anthropicSeed(block["thinking"])
					b.thinking.WriteString(thinking)
					b.thinkingSig, seeds.signature = anthropicSeed(block["signature"])
					evType = ai.EventThinkingStart
				case "redacted_thinking":
					// pi: `thinkingSignature: event.content_block.data`, with no
					// `?? ""` — an absent or null data, which the port holds as "",
					// is falsy all the same when a signature_delta comes.
					b = &blockBuilder{kind: "thinking", redacted: true}
					b.thinkingSig, seeds.signature = anthropicSeed(block["data"])
					b.thinking.WriteString("[Reasoning redacted]")
					evType = ai.EventThinkingStart
				case "tool_use":
					id, _ := rawString(block["id"])
					name, _ := rawString(block["name"])
					if claudeCodeToolNames {
						if name, err = claudeCodeNameOf(block["name"], currentTools); err != nil {
							return err
						}
					}
					// pi: `arguments: event.content_block.input ?? {}` — the
					// arguments stand until the first input_json_delta (or the
					// block's stop) re-parses them from the streamed JSON.
					b = &blockBuilder{kind: "toolCall", toolID: id, toolName: name, args: map[string]any{}}
					if jsonValueKind(block["input"]) == '{' {
						if args, order, err := ai.DecodeOrderedObject(block["input"]); err == nil {
							b.args, b.argsOrder = args, order
						}
					}
					evType = ai.EventToolCallStart
				default:
					return nil
				}
				blocks = append(blocks, &anthropicBlock{blockBuilder: b, seeds: seeds})
				open := openAnthropicBlock{index: ev["index"], contentIndex: len(blocks) - 1}
				if b.kind == "toolCall" {
					open.arguments = &ai.ToolCallArgumentsStream{}
				}
				setOpen(open)
				materialize()
				stream.Push(ai.AssistantMessageEvent{Type: evType, ContentIndex: len(blocks) - 1, Partial: output.Clone()})
			case "content_block_delta":
				delta, err := rawRead(ev["delta"], "type")
				if err != nil {
					return err
				}
				// pi only applies a delta when the indexed block has the matching
				// type; mismatches are dropped silently.
				deltaType, _ := rawStringBytes(delta["type"])
				var kind, member string
				switch string(deltaType) {
				case "text_delta":
					kind, member = "text", "text"
				case "thinking_delta":
					kind, member = "thinking", "thinking"
				case "input_json_delta":
					kind, member = "toolCall", "partial_json"
				case "signature_delta":
					kind, member = "thinking", "signature"
				default:
					return nil
				}
				at := findOpen(ev["index"])
				if at < 0 || blocks[openBlocks[at].contentIndex].kind != kind {
					return nil
				}
				open := openBlocks[at]
				idx := open.contentIndex
				b := blocks[idx]
				// pi's `+=` onto a string appends String() of the member
				// ("undefined" when it is absent); the pushed event carries the
				// member itself.
				pushed, isString := rawString(delta[member])
				piece := pushed
				if !isString && string(deltaType) != "input_json_delta" {
					if piece, err = rawToString(delta[member]); err != nil {
						return err
					}
				}
				switch string(deltaType) {
				case "text_delta":
					if err := b.seeds.text.plusAssign(&b.text, delta[member], piece); err != nil {
						return err
					}
					materialize()
					stream.Push(ai.AssistantMessageEvent{Type: ai.EventTextDelta, ContentIndex: idx, Delta: pushed, Partial: output.Clone()})
				case "thinking_delta":
					if err := b.seeds.thinking.plusAssign(&b.thinking, delta[member], piece); err != nil {
						return err
					}
					materialize()
					stream.Push(ai.AssistantMessageEvent{Type: ai.EventThinkingDelta, ContentIndex: idx, Delta: pushed, Partial: output.Clone()})
				case "input_json_delta":
					if open.arguments == nil {
						return nil
					}
					// Read keeping half a surrogate pair, so a pair cut between two
					// deltas joins again in the arguments, as in pi.
					value, err := jsValueKeepingSurrogates(delta[member])
					if err != nil {
						return err
					}
					if b.args, b.argsOrder, pushed, err = appendToolCallArguments(open.arguments, value); err != nil {
						return err
					}
					materialize()
					stream.Push(ai.AssistantMessageEvent{Type: ai.EventToolCallDelta, ContentIndex: idx, Delta: pushed, Partial: output.Clone()})
				case "signature_delta":
					// pi: `thinkingSignature = thinkingSignature || ""`, then
					// `+= signature`: a falsy value (0, false, a sum that came to
					// 0 or NaN) is dropped first.
					if b.seeds.signature.value != nil && !jsTruthy(b.seeds.signature.value) {
						b.thinkingSig, b.seeds.signature.value = "", nil
					}
					if b.seeds.signature.value == nil {
						b.thinkingSig += piece
					} else if b.thinkingSig, err = b.seeds.signature.plus(delta[member]); err != nil {
						return err
					}
				}
			case "content_block_stop":
				at := findOpen(ev["index"])
				if at < 0 {
					return nil
				}
				open := openBlocks[at]
				openBlocks = slices.Delete(openBlocks, at, at+1)
				idx := open.contentIndex
				b := blocks[idx]
				materialize()
				switch b.kind {
				case "text":
					stream.Push(ai.AssistantMessageEvent{Type: ai.EventTextEnd, ContentIndex: idx, Content: b.text.String(), Partial: output.Clone()})
				case "thinking":
					stream.Push(ai.AssistantMessageEvent{Type: ai.EventThinkingEnd, ContentIndex: idx, Content: b.thinking.String(), Partial: output.Clone()})
				case "toolCall":
					if open.arguments == nil {
						return nil
					}
					b.args, b.argsOrder, b.argsErr = open.arguments.Finish()
					materialize()
					tc := b.toContent().(ai.ToolCall)
					stream.Push(ai.AssistantMessageEvent{Type: ai.EventToolCallEnd, ContentIndex: idx, ToolCall: &tc, Partial: output.Clone()})
				}
			case "message_delta":
				if list, ok := parseAnthropicInputTransformations(ev["input_transformations"]); ok {
					inputTransformations = list
				}
				delta, err := rawRead(ev["delta"], "stop_reason")
				if err != nil {
					return err
				}
				if rawTruthy(delta["stop_reason"]) {
					output.RawStopReason, _ = rawString(delta["stop_reason"])
					sr, errMsg, err := mapAnthropicStopReason(delta["stop_reason"], delta["stop_details"])
					if err != nil {
						return err
					}
					output.StopReason = sr
					if errMsg != nil {
						output.ErrorMessage = *errMsg
						errorMessageSet = true
					}
				}
				// Only update usage fields if present (not null), preserving
				// message_start's input_tokens when a proxy omits it here.
				if rawTruthy(ev["usage"]) {
					applyMessageDeltaUsage(&output.Usage, rawOptional(ev["usage"]))
				}
				output.Usage.TotalTokens = output.Usage.Input + output.Usage.Output + output.Usage.CacheRead + output.Usage.CacheWrite
				ai.CalculateCost(usageModel, &output.Usage)
				// OpenRouter adds billing fields to streamed message_delta usage at
				// runtime, although its OpenAPI schema and the Anthropic SDK do not
				// type those fields (upstream cae8d69e5).
				if isOpenRouterModel(model) && rawTruthy(ev["usage"]) {
					// usage is a member of a frame already decoded, so it decodes.
					if reported, err := ai.DecodeOrderedValue(ev["usage"]); err == nil {
						applyOpenRouterReportedCost(&output.Usage, reported)
					}
				}
			case "message_stop":
				sawStop = true
			}
			return nil
		})

		if err != nil {
			fail(err)
			return
		}
		if sawStart && !sawStop {
			fail(fmt.Errorf("Anthropic stream ended before message_stop"))
			return
		}
		if ctx != nil && ctx.Err() != nil {
			fail(errRequestWasAborted)
			return
		}
		if output.StopReason == ai.StopPending {
			fail(fmt.Errorf("Anthropic stream ended without a stop reason"))
			return
		}
		if output.RawStopReason == string(schemaEnforcementFailed) && hasPreferredStrictTools {
			// The reply is unusable and must be sent again (the error is
			// retryable). Its preferred strict tools go non-strict from now on,
			// so the next attempt cannot fail the same way (upstream 0f4cef67b).
			strictToolRejectedSessions.markRejected(opts.SessionID)
			output.Diagnostics = append(output.Diagnostics, ai.Diagnostic{
				Type:      "anthropic_strict_tools_fallback",
				Timestamp: nowMillis(),
				Details:   ai.OrderedObject{{Key: "reason", Value: string(schemaEnforcementFailed)}},
			})
		}
		if output.StopReason == ai.StopAborted || output.StopReason == ai.StopError {
			// pi: `new Error(output.errorMessage || "An unknown error occurred")`.
			msg := "An unknown error occurred"
			if errorMessageSet {
				msg = output.ErrorMessage
			}
			fail(errors.New(msg))
			return
		}
		// Appended only on a stream that completed successfully — pi's throws for
		// an aborted/errored turn all fire above this point — and a null entry
		// still fails it here, as pi's read of its `.type` throws.
		materialize()
		if thread != nil {
			anthropicThreads.record(model, thread, params, output, claudeCodeToolNames, compat.allowEmptySignature)
		}
		if err := appendAnthropicInputTransformationsDiagnostic(output, inputTransformations); err != nil {
			fail(err)
			return
		}
		stream.Push(ai.AssistantMessageEvent{Type: ai.EventDone, Reason: output.StopReason, Message: output})
		stream.End()
	}()

	return stream
}

type blockBuilder struct {
	kind        string
	text        strings.Builder
	thinking    strings.Builder
	thinkingSig string
	redacted    bool
	toolID      string
	toolName    string
	// toolNamespace is the OpenAI Responses namespace of a namespaced or
	// dynamically loaded tool call; empty for every other provider.
	toolNamespace string
	// arguments is the call's ToolCallArgumentsStream, the stream state pi
	// keeps off the content block (upstream f715a15c1): the raw argument text
	// and its partial arguments. nil on a custom (grammar) tool call.
	arguments *ai.ToolCallArgumentsStream
	args      map[string]any
	// argsOrder is args in the order pi's JS object lists their keys
	// (ai.ToolCall.ArgumentsOrder).
	argsOrder ai.OrderedObject
	// argsErr is the finished call's ai.ToolCall.ArgumentsError, set by
	// ai.ParseToolCallArguments (through ToolCallArgumentsStream.Finish) when
	// the final arguments text is not an object.
	argsErr string
	// grammar is set on custom (grammar-constrained) tool calls, whose raw input
	// is re-synthesized into JSON deltas instead of being parsed as arguments.
	grammar *grammarInputBuffer
	// unsentGrammarJSON is the JSON text of an OpenAI Responses custom tool
	// call's initial input, which the first delta carries (pi's `unsent`).
	unsentGrammarJSON string
	// unfinished marks an OpenAI Responses tool call whose output_item.done has
	// not arrived — pi's unfinishedToolCalls set (upstream 1b2aa0ca0,
	// f715a15c1). The slot map cannot
	// stand in for it: an event without output_index lands every item on one
	// key, so a later item replaces an earlier, still open one.
	unfinished bool
}

func (b *blockBuilder) toContent() ai.Content {
	switch b.kind {
	case "text":
		return ai.TextContent{Text: b.text.String()}
	case "thinking":
		return ai.ThinkingContent{Thinking: b.thinking.String(), ThinkingSignature: b.thinkingSig, Redacted: b.redacted}
	case "toolCall":
		args := b.args
		if args == nil {
			args = map[string]any{}
		}
		return ai.ToolCall{ID: b.toolID, Name: b.toolName, Arguments: args, ArgumentsOrder: b.argsOrder, Namespace: b.toolNamespace, ArgumentsError: b.argsErr}
	}
	return ai.TextContent{}
}

// ---- request building ----

// anthropicActiveEffort is pi's `options?.effort ?? "high"`: the effort a
// managed-effort turn runs at, and the value the response records so a later
// turn can replay it.
func anthropicActiveEffort(opts *AnthropicOptions) string {
	if opts != nil && opts.Effort != "" {
		return opts.Effort
	}
	return "high"
}

// isAnthropicEffort reports whether a recorded providerThinkingLevel is a value
// the Anthropic effort union accepts. Port of pi's isAnthropicEffort: a level
// from some other provider (or a future one this build does not know) is
// ignored rather than replayed into a request Anthropic would reject.
func isAnthropicEffort(value string) bool {
	switch value {
	case "low", "medium", "high", "xhigh", "max":
		return true
	}
	return false
}

// anthropicBetaFlags are pi's BetaFeatureFlags.
type anthropicBetaFlags struct {
	oauth bool
	// nativeToolChanges is buildAnthropicParams' decision to send tool changes
	// as tool_addition/tool_removal blocks, which needs the inline-tools beta.
	nativeToolChanges bool
	// messageThreads is set when the session uses message threads.
	messageThreads bool
}

// getAnthropicBetaFeatures is pi's getBetaFeatures (upstream 4e69b0c28): the
// betas that ride in the request body and, via the SDK, in the `anthropic-beta`
// header. Beta assembly used to live in createClient with a per-auth-branch
// header; it is now one list computed per request.
//
// An `anthropic-beta` header configured on the model or by the consumer REPLACES
// the computed set rather than joining it — the later source (options) wins, a
// deletion marker yields nothing at all, and the value is split/trimmed/deduped.
//
// Every gate below is per pi, and the auth gate is the sharp one: BOTH
// "claude-code-20250219" and "oauth-2025-04-20" hang off isOAuthToken together,
// so an api-key, ANTHROPIC_AUTH_TOKEN, Copilot or Cloudflare-gateway request
// sends neither.
// compat is passed in rather than re-decoded: pi reads plain properties here,
// so a second decode of the raw compat blob would be duplicated per-request work
// and a second place for the two reads to drift (the same reasoning as
// buildAnthropicParams' fallbacks list).
func getAnthropicBetaFeatures(model *ai.Model, req ai.TranscriptContext, opts *AnthropicOptions, compat anthropicCompat, flags anthropicBetaFlags) []string {
	var optHeaders ai.ProviderHeaders
	if opts != nil {
		optHeaders = opts.Headers
	}
	var configured *string
	configuredFound := false
	for _, headers := range []ai.ProviderHeaders{model.Headers, optHeaders} {
		// Sorted within one source: a Go map has no key order to reproduce, the
		// standing tie-break for this divergence class (see headerObject.merge).
		// It only decides between two spellings inside a single literal.
		for _, name := range sortedNames(headers) {
			if strings.EqualFold(name, "anthropic-beta") {
				configured, configuredFound = headers[name], true
			}
		}
	}
	if configuredFound {
		if configured == nil {
			return nil
		}
		var out []string
		seen := map[string]bool{}
		for _, feature := range strings.Split(*configured, ",") {
			feature = jstext.Trim(feature)
			if feature == "" || seen[feature] {
				continue
			}
			seen[feature] = true
			out = append(out, feature)
		}
		return out
	}

	// The six sources below contribute disjoint literals, so pi's `new Set`
	// round-trip cannot drop anything here.
	var features []string
	if flags.oauth {
		features = append(features, "claude-code-20250219", "oauth-2025-04-20")
	}
	if len(ai.GetCurrentTools(req.Messages)) > 0 && !compat.supportsEagerToolInputStreaming {
		features = append(features, fineGrainedToolStreamBeta)
	}
	// Narrowed by 4e69b0c28: interleaved thinking is now asked for only when the
	// model reasons AND thinking is explicitly on. It used to ride on every
	// request whose model was not forceAdaptiveThinking.
	interleaved := true
	if opts != nil && opts.InterleavedThinking != nil {
		interleaved = *opts.InterleavedThinking
	}
	if model.Reasoning && opts != nil && opts.ThinkingProvided && opts.ThinkingEnabled &&
		interleaved && !compat.forceAdaptiveThinking {
		features = append(features, interleavedThinkingBeta)
	}
	if compat.usesServerSideFallbackBeta() {
		features = append(features, serverSideFallbackBeta)
	}
	if compat.supportsMidConvoEffort {
		features = append(features, midConvoOutputConfigBeta, thinkingBindingBeta)
	}
	if flags.nativeToolChanges {
		features = append(features, inlineToolsBeta)
	}
	if flags.messageThreads {
		features = append(features, messageThreadsBeta)
	}
	return features
}

// splitAnthropicBetas reproduces the SDK's `const { betas, ...body } = params`
// together with the header it derives from them: it returns the body with the
// key removed and the `anthropic-beta` value to send, nil for "send no header".
// The body is copied rather than mutated, since after an onPayload override the
// map belongs to the caller.
//
// The presence rule is the SDK's `betas?.toString() != null` (resources/beta/
// messages/messages.js): only an absent or null `betas` sends nothing. An EMPTY
// list does not — `[].toString()` is "", which is not null — so it sends a
// present, empty header, which then deletes any `anthropic-beta` inherited from
// the default headers. buildAnthropicParams never emits an empty list, so this
// case belongs to onPayload, which is the surface `betas` is exposed on.
//
// Only the `[]string` arm is reachable from the port's own code —
// buildAnthropicParams writes nothing else — and it is the one difftest's
// body comparison covers. The rest exist for hook fidelity alone.
//
// A hook may hand back any JSON shape, so the value is stringified the way
// `toString()` would: a list joins with "," (a null element contributing ""), a
// bare string stands for itself. Any other non-null value still sends a header,
// rendered Go-side rather than as JavaScript's "[object Object]" — a shape
// neither pi nor this port ever produces, where only the presence carries over.
func splitAnthropicBetas(body map[string]any) (map[string]any, *string) {
	raw, present := body["betas"]
	if !present {
		return body, nil
	}
	stripped := make(map[string]any, len(body)-1)
	for k, v := range body {
		if k != "betas" {
			stripped[k] = v
		}
	}
	if raw == nil {
		return stripped, nil
	}
	var value string
	switch v := raw.(type) {
	case []string:
		value = strings.Join(v, ",")
	case string:
		value = v
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			if item != nil {
				parts[i] = fmt.Sprint(item)
			}
		}
		value = strings.Join(parts, ",")
	default:
		value = fmt.Sprint(raw)
	}
	return stripped, &value
}

// transformAnthropicOutputFormat ports the beta namespace's
// transformOutputFormat (@anthropic-ai/sdk resources/beta/messages/messages.js),
// which runs on the params — after onPayload has had them — on the way into the
// request: a truthy deprecated `output_format` moves to `output_config.format`,
// and supplying both is an error rather than a silent preference. pi builds
// neither key for an Anthropic request, so this only ever fires on a hook's
// params; it returns a modified copy, as the SDK does, and leaves a params
// object without the deprecated key untouched.
func transformAnthropicOutputFormat(body map[string]any) (map[string]any, error) {
	format := body["output_format"]
	if !jsTruthy(format) {
		return body, nil
	}
	config, _ := body["output_config"].(map[string]any)
	if jsTruthy(config["format"]) {
		return nil, fmt.Errorf("Both output_format and output_config.format were provided. " +
			"Please use only output_config.format (output_format is deprecated).")
	}
	out := make(map[string]any, len(body))
	for k, v := range body {
		if k != "output_format" {
			out[k] = v
		}
	}
	merged := make(map[string]any, len(config)+1)
	maps.Copy(merged, config)
	merged["format"] = format
	out["output_config"] = merged
	return out, nil
}

// parseAnthropicInputTransformations reads an `input_transformations` value
// (what the server dropped or rewrote from the prompt before sampling, pi's
// BetaThinkingDroppedInputTransformation list), reporting whether it was an
// array — pi's `Array.isArray(...)` guard, which lets a non-array (null
// included) leave the previous list standing while an empty array retracts
// it. The guard is the only check: ANY array replaces the list, whatever its
// entries hold. Each entry is kept as JSON.parse made it
// (ai.DecodeOrderedValue: a number past float64's range is Infinity, not a
// failure), so no entry can cost the array its place as the replacement; what
// pi's later reads make of an entry is appendAnthropicInputTransformationsDiagnostic's.
func parseAnthropicInputTransformations(raw json.RawMessage) ([]any, bool) {
	if jsonValueKind(raw) != '[' {
		return nil, false
	}
	value, err := ai.DecodeOrderedValue(raw)
	if err != nil {
		return nil, false // unreachable: raw is a member of a decoded document
	}
	list, ok := value.([]any)
	return list, ok
}

// appendAnthropicInputTransformationsDiagnostic records what the server dropped
// from the prompt, so a turn whose thinking blocks were silently discarded is
// visible after the fact (pi's `anthropic_input_transformations` diagnostic):
// each entry becomes pi's literal {type, path, reason}, in that order, each
// member `entry.x ?? undefined` — omitted when null or absent, kept whatever
// else it is (false, 0, "", a value of the wrong type, Infinity, which is
// written null). An entry that is not an object has none of the three, so it
// is {}; a null entry makes pi's `.type` read throw V8's TypeError, which is
// the error returned — it fails the stream.
func appendAnthropicInputTransformationsDiagnostic(output *ai.AssistantMessage, list []any) error {
	if len(list) == 0 {
		return nil
	}
	details := make([]any, len(list))
	for i, transformation := range list {
		if transformation == nil {
			return errors.New("Cannot read properties of null (reading 'type')")
		}
		obj, _ := transformation.(ai.OrderedObject)
		entry := ai.OrderedObject{}
		for _, key := range []string{"type", "path", "reason"} {
			if v, _ := obj.Get(key); v != nil {
				entry = append(entry, ai.OrderedField{Key: key, Value: v})
			}
		}
		details[i] = entry
	}
	output.Diagnostics = append(output.Diagnostics, ai.Diagnostic{
		Type:      "anthropic_input_transformations",
		Timestamp: nowMillis(),
		Details:   ai.OrderedObject{{Key: "transformations", Value: details}},
	})
	return nil
}

// insertAnthropicThinkingLevelMessages is pi's insertThinkingLevelMessages: an
// effort-only system message before every assistant turn that recorded a
// provider-native level, and one more at the end carrying the effort THIS turn
// runs at. That trailing message — not output_config — is what sets the current
// effort on a managed-effort model.
func insertAnthropicThinkingLevelMessages(messages []map[string]any, levels map[int]string, activeEffort string) []map[string]any {
	out := make([]map[string]any, 0, len(messages)+len(levels)+1)
	effortMessage := func(effort string) map[string]any {
		return map[string]any{"role": "system", "content": []any{}, "output_config": map[string]any{"effort": effort}}
	}
	for i, message := range messages {
		if effort, ok := levels[i]; ok {
			out = append(out, effortMessage(effort))
		}
		out = append(out, message)
	}
	return append(out, effortMessage(activeEffort))
}

// anthropicStrictToolRejectionReason is pi's fallback test on the SDK's
// APIError (upstream d4d53612b, 0f4cef67b): status 400, `type` (the body's
// error.type) "invalid_request_error", and a message rejecting the strict
// tools, whose reason it returns; "" for any other error.
func anthropicStrictToolRejectionReason(status int, body []byte, message string) strictToolRejectionReason {
	if status != http.StatusBadRequest {
		return ""
	}
	// The SDK reads `type` as errJSON?.error?.type off the decoded text; only a
	// string can equal "invalid_request_error".
	text := []byte(jstext.DecodeUTF8(stripBOM(body)))
	if !json.Valid(text) {
		return ""
	}
	errType, _ := rawString(rawOptional(rawOptional(text)["error"])["type"])
	if errType != "invalid_request_error" {
		return ""
	}
	return strictToolRejectionReasonOf(message)
}

// anthropicParams is what pi's buildParams returns: the params; whether a
// strict:"prefer" tool went out strict — the precondition for the strict-tool
// fallback (upstream d4d53612b); and the effort of the final effort marker, ""
// when the request carries none (upstream dc939913f).
type anthropicParams struct {
	body                    map[string]any
	hasPreferredStrictTools bool
	providerThinkingLevel   string
}

// anthropicBuildFlags are pi's BuildParamsFlags.
type anthropicBuildFlags struct {
	// disablePreferredStrictTools sends every strict:"prefer" tool — top-level
	// or inline — with its original non-strict schema, after Anthropic rejected
	// them; strict:"require" tools stay strict.
	disablePreferredStrictTools bool
	// messageThreads is set when the session uses message threads, so the
	// threads beta is sent.
	messageThreads bool
}

// buildAnthropicParams is pi's buildParams.
func buildAnthropicParams(model *ai.Model, req ai.TranscriptContext, oauth bool, opts *AnthropicOptions, flags anthropicBuildFlags) (anthropicParams, error) {
	disablePreferredStrictTools := flags.disablePreferredStrictTools
	retention := ai.CacheRetention("")
	var env map[string]string
	if opts != nil {
		retention = opts.CacheRetention
		env = opts.Env
	}
	_, cc := getCacheControl(model, retention, env)
	compat := getAnthropicCompat(model)
	claudeCodeToolNames := opts.claudeCodeToolNames(oauth)

	maxTokens := model.MaxTokens
	if opts != nil && opts.MaxTokens != nil {
		maxTokens = *opts.MaxTokens
	}

	// The leading system message is the top-level system prompt; the conversation
	// is everything transformed after it.
	initialSystemMessage, hasInitialSystemMessage := ai.GetInitialSystemMessage(req.Messages)
	initialSystemText := ""
	if hasInitialSystemMessage {
		initialSystemText = ai.GetSystemMessageText(initialSystemMessage)
	}
	transformedMessages := transformMessages(req.Messages, model, normalizeToolCallID)
	conversationMessages := transformedMessages
	if hasInitialSystemMessage {
		conversationMessages = transformedMessages[1:]
	}
	// Native tool changes keep the request-level tool list fixed and define every
	// later tool by value in a tool_addition block, which also expresses
	// same-name redefinitions. Anthropic rejects a tool list where every tool is
	// deferred, so there must be an initial active tool to anchor the
	// placeholder. Otherwise the current tool list is sent.
	initialTools := initialSystemMessage.ToolsAdded
	nativeToolChanges := compat.supportsMidConvoSystemMessages &&
		compat.supportsMidConvoToolChanges &&
		len(initialTools) > 0
	var toolCC *cacheControl
	if compat.supportsCacheControlOnTools {
		toolCC = cc
	}
	// convertToolDefinitions converts tools for the top-level list and, under
	// native tool changes, for the inline definitions of tool_addition blocks,
	// which take no cache breakpoint of their own (pi passes none). It notes
	// whether any strict:"prefer" tool came out strict.
	hasPreferredStrictTools := false
	convertToolDefinitions := func(tools []ai.Tool, toolCC *cacheControl) ([]map[string]any, error) {
		definitions, err := convertAnthropicTools(tools, claudeCodeToolNames, compat.supportsEagerToolInputStreaming, compat.supportsStrictTools, toolCC, disablePreferredStrictTools)
		if err != nil {
			return nil, err
		}
		for i, definition := range definitions {
			if definition["strict"] == true && prefersJSONSchemaStrictSampling(tools[i]) {
				hasPreferredStrictTools = true
			}
		}
		return definitions, nil
	}
	var inlineDefinitions func([]ai.Tool) ([]map[string]any, error)
	if nativeToolChanges {
		inlineDefinitions = func(tools []ai.Tool) ([]map[string]any, error) { return convertToolDefinitions(tools, nil) }
	}

	// pi: `model.reasoning && options?.thinkingEnabled === false &&
	// model.thinkingLevelMap?.off !== null` — an explicit off (not unset) on a
	// reasoning model whose map does not mark off unsupported (an explicit
	// off:null, present-nil here; pi 9ccfcd7c).
	thinkingDisabled := false
	if model.Reasoning && opts != nil && opts.ThinkingProvided && !opts.ThinkingEnabled {
		off, present := model.ThinkingLevelMap["off"]
		thinkingDisabled = !present || off != nil
	}
	// Effort cannot change between messages while thinking is disabled, so
	// "off" sends no effort markers (upstream dc939913f).
	effortMessages := compat.supportsMidConvoEffort && !thinkingDisabled

	// A request with effort markers replays each historical turn's own effort,
	// so the conversion records which converted message each recorded level
	// belongs to. The provider is passed in only then — pi's
	// `effortMessages ? model.provider : undefined` — which is also what
	// switches the recording off entirely for every other request.
	managedProvider := ""
	if effortMessages {
		managedProvider = model.Provider
	}
	messages, assistantLevels, err := convertAnthropicMessages(
		conversationMessages, claudeCodeToolNames, cc, compat.allowEmptySignature, managedProvider, inlineDefinitions)
	if err != nil {
		return anthropicParams{}, err
	}
	activeEffort := anthropicActiveEffort(opts)
	providerThinkingLevel := ""
	if effortMessages {
		messages = insertAnthropicThinkingLevelMessages(messages, assistantLevels, activeEffort)
		providerThinkingLevel = activeEffort
	}

	params := map[string]any{
		"model":      model.ID,
		"messages":   messages,
		"max_tokens": maxTokens,
		"stream":     true,
	}
	// `betas` travels in the params object so onPayload observes it; the SDK
	// lifts it back out into the anthropic-beta header before sending.
	betaFlags := anthropicBetaFlags{oauth: oauth, nativeToolChanges: nativeToolChanges, messageThreads: flags.messageThreads}
	if betas := getAnthropicBetaFeatures(model, req, opts, compat, betaFlags); len(betas) > 0 {
		params["betas"] = betas
	}

	textBlock := func(text string) map[string]any {
		blk := map[string]any{"type": "text", "text": sanitizeSurrogates(text)}
		if cc != nil {
			blk["cache_control"] = cc
		}
		return blk
	}
	if oauth {
		system := []any{textBlock("You are Claude Code, Anthropic's official CLI for Claude.")}
		if initialSystemText != "" {
			system = append(system, textBlock(initialSystemText))
		}
		params["system"] = system
	} else if initialSystemText != "" {
		params["system"] = []any{textBlock(initialSystemText)}
	}

	// pi: `!options?.thinkingEnabled` — only an explicit thinkingEnabled:true
	// suppresses temperature; unset (not Provided) behaves like false.
	thinkingOn := opts != nil && opts.ThinkingProvided && opts.ThinkingEnabled
	if opts != nil && opts.Temperature != nil && !thinkingOn &&
		!compat.supportsMidConvoEffort && compat.supportsTemperature {
		params["temperature"] = *opts.Temperature
	}

	if nativeToolChanges {
		// Initial tools stay active with the cache breakpoint on the last one,
		// followed by the placeholder. The list never changes afterwards: later
		// tools are defined by value in tool_addition blocks and withdrawn by
		// tool_removal, so the cached prefix survives every tool change.
		initial, err := convertToolDefinitions(initialTools, toolCC)
		if err != nil {
			return anthropicParams{}, err
		}
		params["tools"] = append(initial, deferredToolPlaceholder())
	} else if tools := ai.GetCurrentTools(req.Messages); len(tools) > 0 {
		converted, err := convertToolDefinitions(tools, toolCC)
		if err != nil {
			return anthropicParams{}, err
		}
		params["tools"] = converted
	}

	// pi tri-state (anthropic.ts:950-978): thinkingEnabled undefined omits the
	// thinking key entirely; explicit true enables; explicit false sends
	// {type:"disabled"} — unless the model's thinkingLevelMap carries an
	// explicit off:null (present-nil), which marks "disabled" as unsupported
	// and omits the key too (pi 9ccfcd7c: `thinkingLevelMap?.off !== null`).
	//
	// Disabled thinking comes first, on a managed-effort model too (upstream
	// dc939913f): no effort is sent, so the model default applies, and
	// Anthropic rejects block_binding with disabled thinking. Otherwise a
	// managed-effort model is adaptive, with block_binding so a prefix
	// mismatch drops the offending block instead of surfacing as a persistent
	// 400, and its output_config effort is the literal "low" — the per-turn
	// effort rides in the trailing system message
	// insertAnthropicThinkingLevelMessages appended, not here (upstream
	// 4e69b0c28).
	if thinkingDisabled {
		params["thinking"] = map[string]any{"type": "disabled"}
	} else if effortMessages {
		display := ""
		if opts != nil {
			display = opts.ThinkingDisplay
		}
		if display == "" {
			display = "summarized"
		}
		params["thinking"] = map[string]any{
			"type":          "adaptive",
			"display":       display,
			"block_binding": map[string]any{"prefix_mismatch_behavior": "drop_block"},
		}
		// Effort markers set the level for every reply. The top-level effort is
		// part of the cached prompt, so it stays fixed. It is "low" because
		// organizations can cap effort and reject requests containing any level
		// above the cap (upstream e3bc05e87, #10063).
		params["output_config"] = map[string]any{"effort": "low"}
	} else if model.Reasoning && thinkingOn {
		display := opts.ThinkingDisplay
		if display == "" {
			display = "summarized"
		}
		if compat.forceAdaptiveThinking {
			params["thinking"] = map[string]any{"type": "adaptive", "display": display}
			if opts.Effort != "" {
				params["output_config"] = map[string]any{"effort": opts.Effort}
			}
		} else {
			budget := opts.ThinkingBudgetTokens
			if budget == 0 {
				budget = 1024
			}
			params["thinking"] = map[string]any{"type": "enabled", "budget_tokens": budget, "display": display}
		}
	}

	if opts != nil && opts.Metadata != nil {
		if uid, ok := opts.Metadata["user_id"].(string); ok {
			params["metadata"] = map[string]any{"user_id": uid}
		}
	}

	if opts != nil && opts.ToolChoice != nil {
		switch tc := opts.ToolChoice.(type) {
		case string:
			params["tool_choice"] = map[string]any{"type": tc}
		default:
			params["tool_choice"] = tc
		}
	}

	// Server-side refusal fallback. pi appends this last, after every other key,
	// and derives it from the catalog alone — there is no caller-facing option
	// (upstream ed867e909). Every permitted model is projected onto
	// anthropicFallbackWire, so neither the provider id nor the local pricing
	// reaches Anthropic. An empty list omits the key: a model with no permitted
	// targets must not send `fallbacks` at all, which Anthropic rejects.
	//
	// The list comes off the compat decoded once at the top of this function —
	// pi reads a plain property here, so a second decode would be pure duplicated
	// work and a second place for the two reads to drift.
	if allowed := compat.allowedFallbackModels; len(allowed) > 0 {
		wire := make([]anthropicFallbackWire, len(allowed))
		for i, f := range allowed {
			wire[i].Model = f.Model
		}
		params["fallbacks"] = wire
	}

	return anthropicParams{body: params, hasPreferredStrictTools: hasPreferredStrictTools, providerThinkingLevel: providerThinkingLevel}, nil
}

// anthropicStrictUnsupportedKeywords are the keywords Anthropic strict tool use
// rejects with a 400 for the whole request (port of
// ANTHROPIC_STRICT_UNSUPPORTED_KEYWORDS).
// https://platform.claude.com/docs/en/build-with-claude/structured-outputs#json-schema-limitations
var anthropicStrictUnsupportedKeywords = map[string]bool{
	"minimum":          true,
	"maximum":          true,
	"exclusiveMinimum": true,
	"exclusiveMaximum": true,
	"multipleOf":       true,
	"maxItems":         true,
	"uniqueItems":      true,
	"minContains":      true,
	"maxContains":      true,
	"minProperties":    true,
	"maxProperties":    true,
}

// anthropicStrictStringFormats are the string formats Anthropic strict mode
// accepts (port of ANTHROPIC_STRICT_STRING_FORMATS).
var anthropicStrictStringFormats = map[string]bool{
	"date-time": true,
	"time":      true,
	"date":      true,
	"duration":  true,
	"email":     true,
	"hostname":  true,
	"uri":       true,
	"ipv4":      true,
	"ipv6":      true,
	"uuid":      true,
}

// isAnthropicStrictUnsupportedKeyword is pi's Anthropic keyword check: a
// "prefer" tool whose schema uses one of these is sent non-strict.
func isAnthropicStrictUnsupportedKeyword(key string, value any) bool {
	if anthropicStrictUnsupportedKeywords[key] {
		return true
	}
	switch key {
	case "minItems":
		// pi: value !== 0 && value !== 1 — anything but the numbers 0 and 1,
		// a string "1" included.
		var n float64
		switch v := value.(type) {
		case int:
			n = float64(v)
		case float64:
			n = v
		default:
			return true
		}
		return n != 0 && n != 1
	case "format":
		format, ok := value.(string)
		return !ok || !anthropicStrictStringFormats[format]
	}
	return false
}

// convertAnthropicTools is pi's convertTools. disablePreferredStrictTools sends
// every strict:"prefer" tool non-strict without resolving it (the strict-tool
// fallback, upstream d4d53612b).
func convertAnthropicTools(tools []ai.Tool, claudeCodeToolNames, eager, supportsStrictTools bool, cc *cacheControl, disablePreferredStrictTools bool) ([]map[string]any, error) {
	out := make([]map[string]any, len(tools))
	for i, t := range tools {
		name := t.Name
		if claudeCodeToolNames {
			name = toClaudeCodeName(name)
		}
		strict := false
		if !disablePreferredStrictTools || !prefersJSONSchemaStrictSampling(t) {
			var err error
			if strict, err = resolveJSONSchemaStrictSampling(t, supportsStrictTools, isAnthropicStrictUnsupportedKeyword); err != nil {
				return nil, err
			}
		}
		parameters, err := jsonSchemaToolParameters(t, strict)
		if err != nil {
			return nil, err
		}
		var full map[string]any
		props := map[string]any{}
		var required []string
		// Root $defs and definitions ride along with the legacy shape so a
		// property's $ref still resolves (upstream 4a6a58eb5), root
		// additionalProperties so the model knows whether extra arguments are
		// allowed (upstream aa47cedce), and the declared root $schema so nested
		// keywords such as Draft 7 tuple items are read in their own dialect
		// (upstream 4245b07b4). Present-but-null is kept, as pi's
		// `=== undefined` test keeps it.
		var additionalProperties, dialect, defs, definitions json.RawMessage
		if parameters != nil {
			if raw, err := json.Marshal(parameters); err == nil {
				if strict {
					// Only strict tools carry the full schema, so skip this
					// decode on the common path (it runs per tool per request).
					// Errors are ignored throughout: a schema that will not
					// round-trip yields the legacy shape, as pi's spread does.
					_ = json.Unmarshal(raw, &full)
				}
				// Exact keys, as pi reads schema.properties etc.: a tagged
				// struct would match "Properties" or "$DEFS" too, since
				// encoding/json folds case.
				var root map[string]json.RawMessage
				_ = json.Unmarshal(raw, &root)
				if p := root["properties"]; len(p) > 0 {
					_ = json.Unmarshal(p, &props)
				}
				if r := root["required"]; len(r) > 0 {
					_ = json.Unmarshal(r, &required)
				}
				additionalProperties, dialect = root["additionalProperties"], root["$schema"]
				defs, definitions = root["$defs"], root["definitions"]
			}
		}
		if required == nil {
			required = []string{}
		}
		// The legacy {type, properties, required} shape (plus root
		// additionalProperties, $schema, $defs and definitions) is always
		// sent; strict tools carry the rest of the JSON Schema underneath it
		// (pi spreads the full parameters first, then the legacy shape over
		// the top). Other root keywords stay out: Anthropic rejects a root
		// anyOf/oneOf/allOf with a 400.
		inputSchema := map[string]any{
			"type":       "object",
			"properties": props,
			"required":   required,
		}
		// Decoded like properties, so an OnPayload hook sees maps, not bytes.
		for key, value := range map[string]json.RawMessage{
			"additionalProperties": additionalProperties, "$schema": dialect, "$defs": defs, "definitions": definitions,
		} {
			if value != nil {
				var v any
				_ = json.Unmarshal(value, &v)
				inputSchema[key] = v
			}
		}
		if strict {
			if full == nil {
				full = map[string]any{}
			}
			maps.Copy(full, inputSchema)
			inputSchema = full
		}
		tool := map[string]any{
			"name":        name,
			"description": t.Description,
		}
		if eager {
			tool["eager_input_streaming"] = true
		}
		if strict {
			tool["strict"] = true
		}
		tool["input_schema"] = inputSchema
		if cc != nil && i == len(tools)-1 {
			tool["cache_control"] = cc
		}
		out[i] = tool
	}
	return out, nil
}

// convertAnthropicMessages converts the transcript to Anthropic message params
// and, for a managed-effort model, records the provider-native effort each
// converted assistant message was produced at, keyed by its index in the result.
// managedProvider is empty for every other model, which switches the recording
// off — pi passes `undefined` there.
//
// The transcript is the conversation after the leading system message. A later
// system message only reaches this point on a model that accepts one natively
// (every other transcript was collapsed first); it is rendered as a framed
// update, with its tool changes as tool_removal/tool_addition blocks when
// convertToolDefinitions is set — pi's converter for the inline definitions,
// nil when tool changes are not native. Its error (a tool that requires strict
// sampling it cannot have) fails the request.
func convertAnthropicMessages(transformed []ai.Message, claudeCodeToolNames bool, cc *cacheControl, allowEmptySig bool, managedProvider string, convertToolDefinitions func([]ai.Tool) ([]map[string]any, error)) ([]map[string]any, map[int]string, error) {
	// Seeded non-nil, like pi's `const params: MessageParam[] = []`: a transcript
	// that converts to nothing must still marshal as `[]`, and a nil slice would
	// marshal as `null`.
	params := []map[string]any{}
	// Left nil until a level is actually recorded: only a managed-effort model
	// passes a managedProvider, and every other request would otherwise allocate
	// a map it is guaranteed to leave empty and discard.
	var assistantLevels map[int]string
	// Later system messages are held back and emitted directly before the next
	// assistant message that is sent (or at the end of the transcript).
	// Assistant messages that convert to no blocks are dropped, so holding past
	// them keeps an update from landing before a user message (#11091).
	// Anthropic requires tool_result blocks to immediately follow their
	// tool_use, so a system message between them is rejected; this also mirrors
	// where the managed-effort system messages are inserted. As a result an
	// update placed before a user message in the transcript lands after it on
	// the wire.
	var pendingSystemMessages []map[string]any
	flushPendingSystemMessages := func() {
		params = append(params, pendingSystemMessages...)
		pendingSystemMessages = nil
	}
	toolReference := func(name string) map[string]any {
		if claudeCodeToolNames {
			name = toClaudeCodeName(name)
		}
		return map[string]any{"type": "tool_reference", "name": name}
	}

	for i := 0; i < len(transformed); i++ {
		m := transformed[i]
		if sm, ok := asSystemMsg(m); ok {
			var blocks []any
			if text := ai.RenderSystemMessageUpdate(sm); text != "" {
				blocks = append(blocks, map[string]any{"type": "text", "text": sanitizeSurrogates(text)})
			}
			if convertToolDefinitions != nil {
				redefined := make(map[string]bool, len(sm.ToolsAdded))
				for _, tool := range sm.ToolsAdded {
					redefined[tool.Name] = true
				}
				for _, tool := range sm.ToolsRemoved {
					// A new definition under the same name replaces the old one, so no
					// removal is needed.
					if redefined[tool.Name] {
						continue
					}
					blocks = append(blocks, map[string]any{"type": "tool_removal", "tool": toolReference(tool.Name)})
				}
				definitions, err := convertToolDefinitions(sm.ToolsAdded)
				if err != nil {
					return nil, nil, err
				}
				for _, definition := range definitions {
					blocks = append(blocks, map[string]any{
						"type": "tool_addition",
						"tool": map[string]any{"type": "tool_definition", "definition": definition},
					})
				}
			}
			if len(blocks) > 0 {
				pendingSystemMessages = append(pendingSystemMessages, map[string]any{"role": "system", "content": blocks})
			}
		} else if um, ok := asUserMsg(m); ok {
			// pi sends string content as a string and block content as blocks.
			if text, isString := um.StringContent(); isString {
				if jstext.Trim(text) != "" {
					params = append(params, map[string]any{"role": "user", "content": sanitizeSurrogates(text)})
				}
				continue
			}
			blocks := convertUserBlocks(um.Content)
			if len(blocks) == 0 {
				continue
			}
			params = append(params, map[string]any{"role": "user", "content": blocks})
		} else if am, ok := asAssistantMsg(m); ok {
			blocks := convertAssistantBlocks(am, claudeCodeToolNames, allowEmptySig)
			if len(blocks) == 0 {
				continue
			}
			flushPendingSystemMessages()
			messageIndex := len(params)
			params = append(params, map[string]any{"role": "assistant", "content": blocks})
			// Only a turn this very transport produced may have its effort
			// replayed: same api, same provider, and a level in Anthropic's own
			// union. Anything else is another provider's vocabulary.
			if managedProvider != "" && am.Api == ai.APIAnthropicMessages &&
				am.Provider == managedProvider && isAnthropicEffort(am.ProviderThinkingLevel) {
				if assistantLevels == nil {
					assistantLevels = map[int]string{}
				}
				assistantLevels[messageIndex] = am.ProviderThinkingLevel
			}
		} else if _, ok := asToolResultMsg(m); ok {
			// Collect all consecutive toolResult messages (needed for z.ai's
			// Anthropic endpoint).
			var toolResults []any
			// Anthropic rejects error tool results that contain anything but
			// text, so their images follow all tool results of the turn, which
			// must come first in the user message (#10794).
			var errorImages []any
			j := i
			for j < len(transformed) {
				next, ok := asToolResultMsg(transformed[j])
				if !ok {
					break
				}
				content := next.Content
				if split, ok := splitErrorToolResultImages(next); ok {
					content = split.content
					errorImages = append(errorImages, map[string]any{"type": "text", "text": split.caption})
					for _, image := range split.images {
						errorImages = append(errorImages, convertImageBlock(image))
					}
				}
				toolResults = append(toolResults, convertToolResult(next, content))
				j++
			}
			i = j - 1
			params = append(params, map[string]any{"role": "user", "content": append(toolResults, errorImages...)})
		}
	}

	flushPendingSystemMessages()

	// Cache the conversation history by marking the last block of the last user
	// or system message; string content becomes a single marked text block.
	if cc != nil && len(params) > 0 {
		last := params[len(params)-1]
		if last["role"] == "user" || last["role"] == "system" {
			switch content := last["content"].(type) {
			case []any:
				if len(content) > 0 {
					if blk, ok := content[len(content)-1].(map[string]any); ok {
						switch blk["type"] {
						case "text", "image", "tool_result", "tool_addition", "tool_removal":
							blk["cache_control"] = cc
						}
					}
				}
			case string:
				last["content"] = []any{map[string]any{"type": "text", "text": content, "cache_control": cc}}
			}
		}
	}
	return params, assistantLevels, nil
}

func convertUserBlocks(content ai.ContentList) []any {
	var blocks []any
	for _, b := range content {
		switch v := b.(type) {
		case ai.TextContent:
			if jstext.Trim(v.Text) == "" {
				continue
			}
			blocks = append(blocks, map[string]any{"type": "text", "text": sanitizeSurrogates(v.Text)})
		case ai.ImageContent:
			blocks = append(blocks, convertImageBlock(v))
		}
	}
	return blocks
}

func convertAssistantBlocks(am *ai.AssistantMessage, claudeCodeToolNames, allowEmptySig bool) []any {
	var blocks []any
	for _, b := range am.Content {
		switch v := b.(type) {
		case ai.TextContent:
			if jstext.Trim(v.Text) == "" {
				continue
			}
			blocks = append(blocks, map[string]any{"type": "text", "text": sanitizeSurrogates(v.Text)})
		case ai.ThinkingContent:
			if v.Redacted {
				blocks = append(blocks, map[string]any{"type": "redacted_thinking", "data": v.ThinkingSignature})
				continue
			}
			hasThinkingSignature := jstext.Trim(v.ThinkingSignature) != ""
			// Keep a thinking block when it carries a real signature even if its
			// text is empty (#6457); only drop it when both are empty.
			if jstext.Trim(v.Thinking) == "" && !hasThinkingSignature {
				continue
			}
			// If the signature is missing/empty (e.g., from an aborted stream),
			// convert to plain text for Anthropic. Some compatible providers emit
			// and accept empty signatures, so let marked models preserve the block.
			if !hasThinkingSignature {
				if allowEmptySig {
					blocks = append(blocks, map[string]any{"type": "thinking", "thinking": sanitizeSurrogates(v.Thinking), "signature": ""})
				} else {
					blocks = append(blocks, map[string]any{"type": "text", "text": sanitizeSurrogates(v.Thinking)})
				}
			} else {
				blocks = append(blocks, map[string]any{"type": "thinking", "thinking": sanitizeSurrogates(v.Thinking), "signature": v.ThinkingSignature})
			}
		case ai.ToolCall:
			name := v.Name
			if claudeCodeToolNames {
				name = toClaudeCodeName(name)
			}
			blocks = append(blocks, map[string]any{"type": "tool_use", "id": v.ID, "name": name, "input": orEmptyArguments(v)})
		}
	}
	return blocks
}

// convertImageBlock is pi's convertImageBlock: an image as an Anthropic base64
// image block.
func convertImageBlock(image ai.ImageContent) map[string]any {
	return map[string]any{
		"type":   "image",
		"source": map[string]any{"type": "base64", "media_type": image.MimeType, "data": image.Data},
	}
}

// convertToolResult builds a tool_result block (port of pi's convertToolResult)
// from content, which is the result's own content unless an error result's
// images were split out of it (splitErrorToolResultImages).
func convertToolResult(tr ai.ToolResultMessage, content ai.ContentList) map[string]any {
	return map[string]any{
		"type":        "tool_result",
		"tool_use_id": tr.ToolCallID,
		"content":     convertContentBlocks(content),
		"is_error":    tr.IsError,
	}
}

// convertContentBlocks returns either a concatenated string (text-only) or a
// content-block array (with images).
func convertContentBlocks(content ai.ContentList) any {
	hasImages := false
	for _, c := range content {
		if _, ok := c.(ai.ImageContent); ok {
			hasImages = true
			break
		}
	}
	if !hasImages {
		var texts []string
		for _, c := range content {
			if tc, ok := c.(ai.TextContent); ok {
				texts = append(texts, tc.Text)
			}
		}
		return sanitizeSurrogates(strings.Join(texts, "\n"))
	}
	var blocks []any
	hasText := false
	for _, c := range content {
		switch v := c.(type) {
		case ai.TextContent:
			hasText = true
			blocks = append(blocks, map[string]any{"type": "text", "text": sanitizeSurrogates(v.Text)})
		case ai.ImageContent:
			blocks = append(blocks, convertImageBlock(v))
		}
	}
	if !hasText {
		blocks = append([]any{map[string]any{"type": "text", "text": "(see attached image)"}}, blocks...)
	}
	return blocks
}

// anthropicClientHeaders is the headers @anthropic-ai/sdk's client sends with
// every request pi makes through it (see sdkHeaders), all but the per-request
// anthropic-beta. pi builds the client once per stream, and its constructor
// reads ANTHROPIC_CUSTOM_HEADERS then.
func anthropicClientHeaders(model *ai.Model, opts *AnthropicOptions, oauth bool, apiKey, authToken string, messages []ai.Message) sdkHeaders {
	// pi builds ONE header object per request (mergeHeaders in createClient)
	// and hands it to the SDK as `defaultHeaders`; headerObject is that
	// object, slots and all, so a case collision resolves by insertion slot
	// rather than by which Set ran last. It holds pi's own accept and
	// anthropic-dangerous-direct-browser-access; the SDK sends both again,
	// with anthropic-version, in its own bundle below the object, the api key
	// or bearer in its auth bundle, and content-type in its body bundle above
	// the object.
	//
	// The github-copilot and api-key branches open the object with the
	// request identity's headers (upstream adc5fa9f8): the User-Agent and
	// provider attribution, so model.Headers (the catalog's GitHubCopilotChat
	// agent on github-copilot models) and the consumer's opts.Headers outrank
	// them, and a deletion marker in either suppresses them. The OAuth branch
	// sends no client identity at all: Claude Code's identity headers stand in
	// for it, its user agent under the lowercase name.
	//
	// The SDK's constructor spreads ANTHROPIC_CUSTOM_HEADERS under the object
	// it is given — `{...parsed, ...defaultHeaders}` — so the variable's
	// headers take the first slots, and a source spelled exactly like one of
	// them takes that slot: "user-agent: x" there puts the OAuth identity in
	// slot 0.
	o := &headerObject{}
	if parsed, ok := sdkCustomHeaders("ANTHROPIC_CUSTOM_HEADERS"); ok {
		o = parsed
	}
	if !oauth {
		setIdentityHeaders(o, model, opts.Identity)
	}
	o.set("accept", "application/json")
	o.set("anthropic-dangerous-direct-browser-access", "true")

	compat := getAnthropicCompat(model)

	// No beta assembly here any more: upstream 4e69b0c28 moved it out of
	// createClient into getAnthropicBetaFeatures, whose list travels in the
	// request BODY and is turned back into an `anthropic-beta` header by the
	// caller — as a per-request header that outranks everything merged below.
	//
	// Branch order mirrors pi createClient (anthropic-messages.ts): github-copilot,
	// then the OAuth sniff, then plain api-key auth. The ANTHROPIC_AUTH_TOKEN
	// bearer path (upstream 24e5cc04) sits ahead of them: it is set only for the
	// anthropic provider and, like pi's resolve(), sends Authorization: Bearer.
	// Each branch now contributes auth and identity only — the betas the OAuth
	// branch used to own are gated on the same `oauth` flag inside
	// getAnthropicBetaFeatures instead. The SDK's own auth header (apiKey,
	// authToken) goes to its auth bundle, not into the object.
	var auth []recordEntry
	switch {
	case authToken != "":
		// pi's resolve() returns this bearer as auth.headers, which enter the
		// merge as a `defaultHeaders` entry, not as SDK auth: a plain slot.
		o.set("authorization", "Bearer "+authToken)
	case model.Provider == "github-copilot":
		// pi: `authToken: apiKey ?? null`. No key means no Authorization header
		// at all — the request rides on whatever header owns its auth — not an
		// empty bearer.
		if apiKey != "" {
			auth = []recordEntry{{"authorization", "Bearer " + apiKey}}
		}
	case oauth:
		auth = []recordEntry{{"authorization", "Bearer " + apiKey}}
		o.set("user-agent", "claude-cli/"+claudeCodeVersion)
		o.set("x-app", "cli")
	default:
		// pi hands the SDK `apiKey: apiKey ?? null`, and a null one sends no
		// x-api-key — its "API key or header-owned auth" branch. A key that
		// reaches createClient is never the empty string (assertRequestAuth
		// rejects a falsy one unless a header carries the credential), so an
		// empty apiKey here is pi's null: emit nothing and let the header that
		// authorized the request do the work.
		if apiKey != "" {
			auth = []recordEntry{{"x-api-key", apiKey}}
		}
		// pi anthropic.ts:496-497: cacheSessionId is dropped when the effective
		// cacheRetention is "none", so no session-affinity header is sent under
		// either name.
		if opts.SessionID != "" && compat.sendSessionAffinityHeaders &&
			resolveCacheRetention(opts.CacheRetention, opts.Env) != ai.CacheNone {
			// One name or the other, never both (pi bbb61e34a).
			if compat.sessionAffinityFormat == sessionAffinityOpenRouter {
				o.set("x-session-id", opts.SessionID)
			} else {
				o.set("x-session-affinity", opts.SessionID)
			}
		}
	}

	o.merge(model.Headers)
	// pi merges copilotDynamicHeaders after model.headers, before options
	// headers (anthropic-messages.ts createClient).
	if model.Provider == "github-copilot" {
		o.mergeStrings(buildCopilotDynamicHeaders(messages, hasCopilotVisionInput(messages)))
	}
	// pi options.headers (consumer) are spread last and win over everything
	// above, including model.Headers and the identity's headers — a deletion
	// marker here suppresses any of them.
	o.merge(opts.Headers)

	return sdkHeaders{own: anthropicOwnHeaders, auth: auth, defaults: o, body: jsonBody, checkName: undiciDeleteHeaderName}
}

// errAnthropicNoRequestAuth is @anthropic-ai/sdk 0.129.0's refusal of a
// request it cannot authenticate (client.validateHeaders).
var errAnthropicNoRequestAuth = errors.New(`Could not resolve authentication method. Expected one of apiKey, authToken, credentials, config, or profile to be set. Or for one of the "X-Api-Key" or "Authorization" headers to be explicitly omitted`)

// anthropicValidateHeaders is @anthropic-ai/sdk 0.129.0's validateHeaders: a
// request goes out with a non-empty X-Api-Key or Authorization, under a
// federation token (federated), or with a marker that deleted either header
// — a caller that deletes one owns the request's auth. Anything else, such as
// a request authenticated by cf-aig-authorization alone, fails before it is
// sent, although pi's own check (assertRequestAuth) let it through.
func anthropicValidateHeaders(federated bool) func(http.Header, map[string]bool) error {
	return func(h http.Header, nulls map[string]bool) error {
		if headersGet(h, "X-Api-Key") != "" || headersGet(h, "Authorization") != "" || federated ||
			nulls["X-Api-Key"] || nulls["Authorization"] {
			return nil
		}
		return errAnthropicNoRequestAuth
	}
}

// anthropicOwnHeaders is the bundle @anthropic-ai/sdk's buildHeaders writes for
// itself ahead of its auth header (0.129.0 client.buildHeaders; pi's
// dangerouslyAllowBrowser adds the browser-access header). Its X-Stainless-*
// telemetry is left out (see sdkHeaders.own), including the
// X-Stainless-Timeout 0.129.0 now sends on every request.
var anthropicOwnHeaders = []recordEntry{
	{"accept", "application/json"},
	{"anthropic-dangerous-direct-browser-access", "true"},
	{"anthropic-version", anthropicVersion},
}

// mapAnthropicStopReason maps an Anthropic stop_reason to the unified
// StopReason and, for a refusal, surfaces the stop_details explanation as an
// error message (pi anthropic.ts mapStopReason returns {stopReason,
// errorMessage?}). reason is the truthy value the event carries: pi's switch
// matches strings only, and any other value is unhandled.
//
// errorMessage is nil where pi's is undefined. Where it is set it is truthy in
// pi — the handler's `if (stopReasonResult.errorMessage)` assigns it, and the
// stream's `errorMessage || "An unknown error occurred"` keeps it — even when
// its String() is empty, as an empty array's is.
func mapAnthropicStopReason(reason, stopDetails json.RawMessage) (ai.StopReason, *string, error) {
	message := func(text string) *string { return &text }
	name, _ := rawString(reason)
	switch name {
	case "end_turn":
		return ai.StopStop, nil, nil
	case "max_tokens":
		return ai.StopLength, nil, nil
	case "tool_use":
		return ai.StopToolUse, nil, nil
	case "refusal":
		// pi: `stopDetails?.explanation || "The model refused..."`. The
		// explanation reaches the stream's error through `new Error(...)`,
		// which takes String() of it; one with no string form makes that
		// throw V8's TypeError, whose text then is the error.
		explanation := rawOptional(stopDetails)["explanation"]
		if !rawTruthy(explanation) {
			return ai.StopError, message("The model refused to complete the request"), nil
		}
		text, err := rawToString(explanation)
		if err != nil {
			text = err.Error()
		}
		return ai.StopError, &text, nil
	case "pause_turn", "stop_sequence":
		return ai.StopStop, nil, nil
	case "sensitive": // Content flagged by safety filters (not yet in SDK types)
		return ai.StopError, message(providerStoppedPrefix + "sensitive"), nil
	case string(schemaEnforcementFailed):
		// Stop reason of Claude 5.6 and later when its output cannot match a
		// strict tool schema or output format. The reply holds only thinking,
		// text before the failure, or nothing; Anthropic advises discarding it
		// and sending the request again (upstream 0f4cef67b).
		// https://platform.claude.com/docs/en/build-with-claude/structured-outputs/output-that-never-matches
		return ai.StopError, message("Claude's output did not match a strict schema (" +
			string(schemaEnforcementFailed) + "); the request can be sent again"), nil
	default:
		// `Unhandled stop reason: ${reason}` — the template takes String().
		text, err := rawToString(reason)
		if err != nil {
			return "", nil, err
		}
		return "", nil, fmt.Errorf("Unhandled stop reason: %s", text)
	}
}

// ---- SSE parsing ----

var anthropicMessageEvents = map[string]bool{
	"message_start": true, "message_delta": true, "message_stop": true,
	"content_block_start": true, "content_block_delta": true, "content_block_stop": true,
}

// iterateAnthropicSSE parses the SSE body and invokes handle for each known
// event (pi iterateSseMessages + iterateAnthropicEvents).
//
// It reads the body as pi's iterateSseMessages does, one read at a time: pi
// checks its signal before each read, and only there, so once a read is in
// hand every line in it is decoded and every event it completes is handled,
// whatever the handling does to the request; an abort seen before a read
// fails the stream "Request was aborted". A read that fails fails the stream
// with the body's error: the port's own client's body rejects one the abort
// cuts short with undici's AbortError, "This operation was aborted"
// (fetchBody), and a custom client's with whatever it rejects with.
// The reads are decoded into events by sseDecoder, pi's SseDecoder (upstream
// da7e26cc8): lines end at "\r", "\n" or "\r\n", a "\r\n" split across two
// reads included, and the raw lines a parse failure reports are the event's
// own (a block with neither an event name nor data is dropped with its
// lines).
//
// Only events named in anthropicMessageEvents reach handle, and only when
// their data is a JSON object: any other JSON value has no `type` for pi's
// loop to match, so pi carries on past it. A `null` fails the stream the way
// pi's `event.type` read does, inside the same try that wraps a parse failure.
//
// onEvent, when non-nil, observes every event pi's iterateAnthropicEvents
// yields — each named message event whose data parses (after repair) to
// anything but null, objects and other values alike — before it is handled
// (pi's onProviderStreamEvent, upstream 002fc8385). It receives the parsed
// value with objects as ai.OrderedObject, and its error ends the iteration.
// handle gets an object event's members, read as pi reads the event (see
// jsread.go), so no member of an unexpected type can fail the event before
// pi's own reads would.
//
// A body whose reads never progress fails with the port's guard
// (progressReader).
func iterateAnthropicSSE(body io.Reader, ctx context.Context, onEvent func(any) error, handle func(rawObject) error) error {
	body = &progressReader{r: body, provider: "anthropic"}

	// handleEvent is pi's iterateAnthropicEvents of one decoded event.
	handleEvent := func(sse serverSentEvent) error {
		name, data, raw := sse.event, sse.data, sse.raw
		if name == "error" {
			return fmt.Errorf("%s", data)
		}
		if !anthropicMessageEvents[name] {
			return nil
		}
		// pi: `Could not parse Anthropic SSE event ${sse.event}: ${message};
		// data=${sse.data}; raw=${sse.raw.join("\\n")}` — the raw lines are
		// joined with a literal backslash-n, not a newline.
		parseFailure := func(cause error) error {
			return fmt.Errorf("Could not parse Anthropic SSE event %s: %v; data=%s; raw=%s", name, cause, data, strings.Join(raw, `\n`))
		}
		text, ev, err := parseAnthropicEvent(data)
		if err != nil {
			return parseFailure(err)
		}
		kind := jsonValueKind(text)
		if kind == 'n' {
			return parseFailure(errors.New("Cannot read properties of null (reading 'type')"))
		}
		if onEvent != nil {
			value, err := ai.DecodeOrderedValue(text)
			if err != nil {
				return parseFailure(err)
			}
			if err := onEvent(value); err != nil {
				return err
			}
		}
		if kind != '{' {
			return nil
		}
		return handle(ev)
	}

	sse := sseDecoder{maxLine: maxAnthropicSSELine, tooLong: errAnthropicSSELineTooLong}
	read := make([]byte, 32*1024)
	for eof := false; ; {
		if ctx != nil && ctx.Err() != nil {
			return errRequestWasAborted
		}
		if eof {
			break
		}
		n, readErr := body.Read(read)
		eof = readErr == io.EOF
		if err := sse.push(read[:n], handleEvent); err != nil {
			return err
		}
		if readErr != nil && !eof {
			return readErr
		}
	}
	return sse.end(handleEvent)
}

// maxAnthropicSSELine is the longest line iterateAnthropicSSE reads. pi's
// reader has no limit; a longer line fails the stream with the port's own
// error (errAnthropicSSELineTooLong).
const maxAnthropicSSELine = 16 << 20

// errAnthropicSSELineTooLong is the port's error for a line past
// maxAnthropicSSELine: it says the limit is the port's, not pi's, and what to
// report. It wraps bufio.ErrTooLong, as openai's line limit does.
var errAnthropicSSELineTooLong = fmt.Errorf("an anthropic stream line is longer than the port's %d MiB limit (pi reads a line of any length); this is a port limit, report it with the provider and model: %w", maxAnthropicSSELine>>20, bufio.ErrTooLong)

// parseAnthropicEvent is pi's parseJsonWithRepair of an event's data: the text
// it parses — the data when that is JSON, else its repair when that differs
// and is — with an object's members, which the one decode that validates the
// text reads (nil for any other value). Its error is the syntax error that
// parse fails with: the repair's, when there is one.
func parseAnthropicEvent(data string) (text []byte, members rawObject, err error) {
	text = []byte(data)
	if members, err = decodeAnthropicEventText(text); err == nil {
		return text, members, nil
	}
	if repaired := ai.RepairJSON(data); repaired != data {
		text = []byte(repaired)
		if members, err = decodeAnthropicEventText(text); err == nil {
			return text, members, nil
		}
	}
	return nil, nil, err
}

// decodeAnthropicEventText validates text as JSON, decoding an object's
// members on the way (a text that is not JSON never decodes, so the decode
// is the validation); members is nil for any other value.
func decodeAnthropicEventText(text []byte) (rawObject, error) {
	if jsonValueKind(text) == '{' {
		return decodeRawObject(text)
	}
	if json.Valid(text) {
		return nil, nil
	}
	var v any
	return nil, json.Unmarshal(text, &v)
}

// applyMessageStartUsage is message_start's usage reads: pi assigns each count
// `|| 0` on EVERY message_start, the 1h cache write included, so a later start
// without a breakdown resets an earlier start's value rather than inheriting
// it. It reads no reasoning breakdown; only message_delta's usage carries one.
// A count Go cannot hold (see rawCount) reads as 0.
func applyMessageStartUsage(usage *ai.Usage, u rawObject) {
	usage.Input, _ = rawCount(u["input_tokens"])
	usage.Output, _ = rawCount(u["output_tokens"])
	usage.CacheRead, _ = rawCount(u["cache_read_input_tokens"])
	usage.CacheWrite, _ = rawCount(u["cache_creation_input_tokens"])
	usage.CacheWrite1h, _ = rawCount(rawOptional(u["cache_creation"])["ephemeral_1h_input_tokens"])
	usage.TotalTokens = usage.Input + usage.Output + usage.CacheRead + usage.CacheWrite
}

// applyMessageDeltaUsage is message_delta's usage reads: each count is
// assigned only when it is `!= null`, so a proxy that omits one leaves
// message_start's standing. A count Go cannot hold (see rawCount) is skipped
// as an absent one is.
func applyMessageDeltaUsage(usage *ai.Usage, u rawObject) {
	assign := func(dst *int, raw json.RawMessage) {
		if n, ok := rawCount(raw); ok {
			*dst = n
		}
	}
	assign(&usage.Input, u["input_tokens"])
	assign(&usage.Output, u["output_tokens"])
	assign(&usage.CacheRead, u["cache_read_input_tokens"])
	assign(&usage.CacheWrite, u["cache_creation_input_tokens"])
	// Vercel AI Gateway reports the TTL breakdown in message_delta too, where
	// the SDK types it only on message_start (upstream 667fc3dd3, #9210).
	// pi's `cacheCreation?.ephemeral_1h_input_tokens != null`: an explicit 0
	// is assigned, while an absent or null cache_creation or key — or a
	// cache_creation that is not an object — leaves the earlier value. It does
	// not depend on cache_creation_input_tokens, so a delta can report more 1h
	// tokens than CacheWrite holds, and CalculateCost prices that exactly as pi
	// does.
	assign(&usage.CacheWrite1h, rawOptional(u["cache_creation"])["ephemeral_1h_input_tokens"])
	// Anthropic reports reasoning tokens as a subset of output tokens, in
	// output_tokens_details.thinking_tokens on the final message_delta usage;
	// pi sets reasoning only when that is present (upstream 4e69b0c28).
	assign(&usage.Reasoning, rawOptional(u["output_tokens_details"])["thinking_tokens"])
}

// anthropicSeeds holds, for a block's text, thinking and signature, what pi
// holds there while it is not a string (see anthropicMember).
type anthropicSeeds struct {
	text, thinking, signature anthropicMember
}

// anthropicMember is a block member pi's handler appends deltas to with `+=`
// (text, thinking, a thinking signature), as far as the port's string field
// cannot show it. value is what pi holds while that is not a string — the raw
// seed content_block_start gave the member (a number, boolean, object or
// array, as ai.DecodeOrderedValue decodes it), or the number a `+` of two
// non-string primitives made of it — and nil once the member is the string
// its field holds. While value is set, the field holds its String() (D82: a
// number pi holds, the port holds as text).
type anthropicMember struct{ value any }

// anthropicSeed is a member content_block_start seeds with a raw value
// (`value ?? ""` for text, thinking and a thinking signature; a redacted
// block's data as it is): the text the member's field starts with — "" for
// undefined or null, a string's text, String() of any other value, "" for a
// value with no string form — and the member, whose value is the raw one
// while pi holds something other than that string. A signature_delta drops a
// falsy value (`|| ""`), and a `+=` fails as pi's throws on a value with no
// string form (anthropicMember.plus).
func anthropicSeed(raw json.RawMessage) (text string, member anthropicMember) {
	if rawNullish(raw) {
		return "", anthropicMember{}
	}
	if s, ok := rawString(raw); ok {
		return s, anthropicMember{}
	}
	value, err := ai.DecodeOrderedValue(raw)
	if err != nil {
		return "", anthropicMember{} // unreachable: raw is a member of a decoded document
	}
	text, _ = jsToString(value)
	return text, anthropicMember{value}
}

// plusAssign is pi's `member += delta` onto the member whose field is b:
// String(delta), piece, appended, while the member is a string, and plus
// otherwise.
func (m *anthropicMember) plusAssign(b *strings.Builder, delta json.RawMessage, piece string) error {
	if m.value == nil {
		b.WriteString(piece)
		return nil
	}
	sum, err := m.plus(delta)
	if err != nil {
		return err
	}
	b.Reset()
	b.WriteString(sum)
	return nil
}

// plus is `member + delta` for a member whose value is set, and the text its
// field then holds: JavaScript's `+` (jsAdd), which concatenates the two
// sides' strings when either side's primitive is a string — the member is
// then that string — and adds them as numbers when neither is (5 + 3 is 8,
// 5 + true 6, 5 + null 5, 5 + an absent delta NaN), a sum the member keeps
// as its value and shows as its String(). Its error is V8's TypeError for an
// operand with no primitive value, which fails the stream.
func (m *anthropicMember) plus(delta json.RawMessage) (string, error) {
	var d any = jsUndefined
	if delta != nil {
		v, err := ai.DecodeOrderedValue(delta)
		if err != nil {
			return "", err // unreachable: delta is a member of a decoded document
		}
		d = v
	}
	sum, err := jsAdd(m.value, d)
	if err != nil {
		return "", err
	}
	if n, ok := sum.(float64); ok {
		m.value = n
		return jstext.NumberToString(n), nil
	}
	m.value = nil
	return sum.(string), nil
}

// responseHeadersRecord is pi's headersToRecord(response.headers) for a
// response net/http read: flattenHeaders of its header map, plus what net/http
// takes out of that map where undici's Headers keeps it as sent —
// Transfer-Encoding (moved to resp.TransferEncoding), a Trailer header (moved
// to resp.Trailer, under canonical names), Content-Encoding when the transport
// undid a gzip body itself (resp.Uncompressed), and on HTTP/1.1 a Connection
// header carrying "close" (deleted, leaving resp.Close — which a
// close-delimited body sets too, so only a body with a length or chunks shows
// the header was there). What net/http leaves no trace of cannot be put back:
// the Content-Length of a body it gunzipped, a close-delimited body's
// Connection: close, a Trailer name's own spelling, and trailing whitespace
// in a value. Over HTTP/2 there is no Transfer-Encoding to put back.
func responseHeadersRecord(resp *http.Response) map[string]string {
	out := flattenHeaders(resp.Header)
	restore := func(name, value string) {
		if _, ok := out[name]; !ok {
			out[name] = value
		}
	}
	if len(resp.TransferEncoding) > 0 {
		restore("transfer-encoding", strings.Join(resp.TransferEncoding, ", "))
	}
	if len(resp.Trailer) > 0 {
		restore("trailer", strings.Join(slices.Sorted(maps.Keys(resp.Trailer)), ", "))
	}
	if resp.Uncompressed {
		restore("content-encoding", "gzip")
	}
	bounded := resp.ContentLength >= 0 || slices.Contains(resp.TransferEncoding, "chunked")
	if resp.Close && bounded && resp.ProtoMajor == 1 && resp.ProtoMinor >= 1 {
		restore("connection", "close")
	}
	return out
}

// flattenHeaders is pi's headersToRecord(response.headers), the record every
// adapter hands onResponse, over a header map as sent. It iterates
// Headers.entries(), which yields each name lowercased with a repeated name's
// values joined by ", " in wire order — except set-cookie, whose values it
// yields one at a time, so the record keeps the last. responseHeadersRecord
// adds what net/http took out of the map.
func flattenHeaders(h http.Header) map[string]string {
	out := map[string]string{}
	for k, v := range h {
		if len(v) == 0 {
			continue
		}
		name := strings.ToLower(k)
		if name == "set-cookie" {
			out[name] = v[len(v)-1]
		} else {
			out[name] = strings.Join(v, ", ")
		}
	}
	return out
}

// flattenResponseHeaders is flattenHeaders of resp's header map, the record
// the openai adapters hand onResponse.
func flattenResponseHeaders(resp *http.Response) map[string]string {
	return flattenHeaders(resp.Header)
}

// RegisterAnthropic registers the anthropic-messages api provider.
func RegisterAnthropic() {
	ai.RegisterApiProvider(anthropicApiProvider())
}

// anthropicApiProvider is the anthropic-messages api's built-in implementation.
func anthropicApiProvider() ai.ApiProvider {
	streams := AnthropicMessagesStreams(AnthropicMessagesSettings{})
	return ai.ApiProvider{
		Api:          ai.APIAnthropicMessages,
		Stream:       streams.Stream,
		StreamSimple: streams.StreamSimple,
	}
}
