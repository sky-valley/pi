package ai

import (
	"context"
	"sort"
)

// googleAIUltraProvider is the catalog provider BuiltinModels passes over.
const googleAIUltraProvider = "google-ai-ultra"

// BuiltinModels constructs a Models collection from the embedded catalog,
// wiring each provider's models, ProviderAuth, and built-in api
// implementations into the runtime Provider/Models object-model (pi
// builtinModels over createModels/createProvider). options configure the
// collection as they do CreateModels — its credential store, models store
// and auth context — and may be nil, as pi's builtinModels(options?) passes
// them to createModels. The implementations are the ones the ai/providers
// package hands over on import (RegisterBuiltInApiProviders), regardless of
// what the ApiProvider registry holds, as pi's builtinModels uses its own api
// objects; a host that imports ai/providers gets fully streamable providers,
// otherwise GetAuth/GetModels still work and unwired apis error on stream
// (matching unported apis).
//
// The pre-existing global free functions (Stream/GetModel/GetEnvApiKey, …)
// remain the compat surface — pi's "@earendil-works/pi-ai/compat".
//
// Every catalog provider but google-ai-ultra is registered, as pi's
// builtinProviders() leaves that one out.
func BuiltinModels(options *CreateModelsOptions) MutableModels {
	LoadBuiltinModels()
	m := CreateModels(options)

	providerIDs := GetProviders()
	sort.Strings(providerIDs) // deterministic collection order

	for _, providerID := range providerIDs {
		if providerID == googleAIUltraProvider {
			// pi's builtinProviders() leaves it out: googleAiUltraProvider
			// needs the app's own Google client (upstream e456b5e5d, queued
			// with its google-interactions adapter). The compat catalog
			// (GetProviders/GetModels) still lists it, as pi's MODELS does.
			continue
		}
		models := GetModels(providerID)
		if len(models) == 0 {
			// A catalog key with no chat models serves only non-chat models:
			// typesafe, whose classifiers pi's builtinModels registers through
			// createProvider's "classifiers" option. Classifiers arrive with
			// Scope queue row 3; until then the provider has nothing to serve,
			// and CreateProvider refuses a provider with no implementation, as
			// pi's createProvider does.
			continue
		}
		// Every api the provider's models use gets an entry, so the provider
		// always has the implementation CreateProvider requires. An api with no
		// built-in implementation — this host did not import ai/providers, or
		// the adapter is not ported — gets an empty one, which streams the
		// same "has no API implementation" error as a missing entry.
		apiMap := map[Api]ProviderStreams{}
		for _, mod := range models {
			if _, seen := apiMap[mod.Api]; seen {
				continue
			}
			var streams ProviderStreams
			if ap, ok := builtinApi(mod.Api); ok {
				streams = ProviderStreams{
					Stream:         ap.Stream,
					StreamSimple:   ap.StreamSimple,
					FetchDeferred:  ap.FetchDeferred,
					CancelDeferred: ap.CancelDeferred,
				}
			}
			apiMap[mod.Api] = builtinProviderStreams(providerID, streams)
		}
		m.SetProvider(CreateProvider(CreateProviderOptions{
			ID:           providerID,
			Auth:         builtinProviderAuth(providerID),
			Models:       models,
			FilterModels: builtinFilterModels(providerID),
			APIByApi:     apiMap,
		}))
	}
	return m
}

// builtinProviderStreams is a built-in provider's implementation of one api:
// the built-in one, which the Cloudflare providers wrap so their endpoint
// placeholders resolve from the request's env (pi's provider factories hand
// cloudflareStreams(api) to createProvider), and the OpenCode providers so
// their requests carry OpenCode's session header (withOpenCodeSessionHeader).
func builtinProviderStreams(providerID string, streams ProviderStreams) ProviderStreams {
	switch providerID {
	case "cloudflare-workers-ai", "cloudflare-ai-gateway":
		return cloudflareStreams(streams)
	case "opencode", "opencode-go":
		return openCodeStreams(streams)
	}
	return streams
}

// builtinProviderAuth builds the ProviderAuth for a built-in provider. Providers
// with known API-key env vars use the standard EnvAPIKeyAuth; providers
// configured only by ambient credentials (Vertex ADC, Bedrock IAM, …) get a
// resolver that defers to GetEnvApiKey, preserving the exact ambient-detection
// behavior of the compat path.
func builtinProviderAuth(providerID string) ProviderAuth {
	switch providerID {
	case "anthropic":
		// Anthropic resolves auth in a custom order (upstream 24e5cc04): a stored
		// key wins, then ANTHROPIC_AUTH_TOKEN authenticates via an Authorization
		// header, then the oauth/api-key env vars. The generic EnvAPIKeyAuth would
		// wrongly surface the auth token as an api key (→ x-api-key).
		return ProviderAuth{APIKey: anthropicAPIKeyAuth()}
	case "cloudflare-workers-ai":
		// The key alone does not configure Cloudflare: the account id (and, for
		// the gateway, the gateway id) is required too (cloudflare_auth.go).
		return ProviderAuth{APIKey: cloudflareWorkersAIAuth()}
	case "cloudflare-ai-gateway":
		return ProviderAuth{APIKey: cloudflareAIGatewayAuth()}
	}
	name := builtinAPIKeyNames[providerID]
	if name == "" {
		name = providerID
	}
	if vars := apiKeyEnvVars(providerID); len(vars) > 0 {
		return ProviderAuth{APIKey: EnvAPIKeyAuth(name, vars...)}
	}
	return ProviderAuth{APIKey: &ApiKeyAuth{
		Name: name,
		Resolve: func(ctx context.Context, _ AuthContext, cred *Credential) (*AuthResult, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if cred != nil && cred.Key != "" {
				// Pass the credential's env section through (upstream 1942b260 —
				// this generic ambient resolver stands in for pi's bedrockAuth et al.,
				// which the fix also touched).
				return &AuthResult{Auth: ModelAuth{APIKey: cred.Key}, Env: cred.Env, Source: "stored credential"}, nil
			}
			key := GetEnvApiKey(providerID, nil)
			if key == "" {
				return nil, nil
			}
			return &AuthResult{Auth: ModelAuth{APIKey: key}}, nil
		},
	}}
}

// builtinAPIKeyNames are the display names pi's provider factories give their
// api-key auth (envApiKeyAuth's first argument, and the AWS and Google Cloud
// resolvers' names): Name, and the login's "Enter <name>" prompt. Anthropic
// and Cloudflare name theirs in their own resolvers.
var builtinAPIKeyNames = map[string]string{
	"amazon-bedrock":                "AWS credentials or bearer token",
	"ant-ling":                      "Ant Ling API key",
	"azure":                         "Azure OpenAI API key",
	"baseten":                       "Baseten API key",
	"cerebras":                      "Cerebras API key",
	"deepseek":                      "DeepSeek API key",
	"fireworks":                     "Fireworks API key",
	"github-copilot":                "GitHub Copilot token",
	"google":                        "Gemini API key",
	"google-vertex":                 "Google Cloud credentials",
	"groq":                          "Groq API key",
	"huggingface":                   "Hugging Face token",
	"kimi-coding":                   "Kimi API key",
	"meta":                          "Meta Model API key",
	"minimax":                       "MiniMax API key",
	"minimax-cn":                    "MiniMax CN API key",
	"mistral":                       "Mistral API key",
	"moonshotai":                    "Moonshot AI API key",
	"moonshotai-cn":                 "Moonshot AI API key",
	"nvidia":                        "NVIDIA API key",
	"openai":                        "OpenAI API key",
	"opencode":                      "OpenCode API key",
	"opencode-go":                   "OpenCode API key",
	"openrouter":                    "OpenRouter API key",
	"qwen-token-plan":               "Qwen Token Plan Team API key",
	"qwen-token-plan-cn":            "Qwen Token Plan Team CN API key",
	"qwen-token-plan-individual":    "Qwen Token Plan Individual API key",
	"qwen-token-plan-individual-cn": "Qwen Token Plan Individual CN API key",
	"radius":                        "Radius API key",
	"together":                      "Together API key",
	"typesafe":                      "TypeSafe API key",
	"vercel-ai-gateway":             "Vercel AI Gateway API key",
	"xai":                           "xAI API key",
	"xiaomi":                        "Xiaomi API key",
	"xiaomi-token-plan-ams":         "Xiaomi Token Plan AMS API key",
	"xiaomi-token-plan-cn":          "Xiaomi Token Plan CN API key",
	"xiaomi-token-plan-sgp":         "Xiaomi Token Plan SGP API key",
	"zai":                           "Z.AI API key",
	"zai-coding-cn":                 "Z.AI Coding CN API key",
}

// anthropicAPIKeyAuth mirrors pi anthropicApiKeyAuth() (upstream 24e5cc04): a
// stored credential key wins; otherwise ANTHROPIC_AUTH_TOKEN authenticates via
// an Authorization: Bearer header (never x-api-key), and only if it is absent do
// ANTHROPIC_OAUTH_TOKEN/ANTHROPIC_API_KEY resolve as api keys; the workload
// identity federation variables (upstream a9424cd43) come last of all. This
// keeps the facade GetAuth/Stream path byte-faithful and preserves pi's
// credential-first precedence, which the generic env-key resolver could not
// express.
func anthropicAPIKeyAuth() *ApiKeyAuth {
	return &ApiKeyAuth{
		Name: "Anthropic API key",
		Login: func(ctx context.Context, interaction AuthInteraction) (*Credential, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			key, err := interaction.Prompt(AuthPrompt{Type: AuthPromptSecret, Message: "Enter Anthropic API key"})
			if err != nil {
				return nil, err
			}
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return &Credential{Type: CredentialAPIKey, Key: key}, nil
		},
		Resolve: func(ctx context.Context, authCtx AuthContext, credential *Credential) (*AuthResult, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if credential != nil && credential.Key != "" {
				return &AuthResult{Auth: ModelAuth{APIKey: credential.Key}, Env: credential.Env, Source: "stored credential"}, nil
			}
			if token := authCtx.Env(AnthropicAuthTokenEnv); token != "" {
				bearer := "Bearer " + token
				return &AuthResult{Auth: ModelAuth{Headers: ProviderHeaders{"Authorization": &bearer}}, Source: AnthropicAuthTokenEnv}, nil
			}
			for _, envVar := range []string{"ANTHROPIC_OAUTH_TOKEN", "ANTHROPIC_API_KEY"} {
				if value := authCtx.Env(envVar); value != "" {
					return &AuthResult{Auth: ModelAuth{APIKey: value}, Source: envVar}, nil
				}
			}

			// Workload identity federation (upstream a9424cd43): the adapter
			// exchanges the identity token for a short-lived access token, as
			// @anthropic-ai/sdk does for pi, and refreshes it itself. Last in line
			// so keys and ANTHROPIC_AUTH_TOKEN keep winning, as in the SDK. The ids
			// are provider config rather than auth, so they travel in Env, with no
			// request auth at all.
			federation := map[string]string{}
			for _, envVar := range []string{AnthropicFederationRuleIDEnv, AnthropicOrganizationIDEnv, AnthropicIdentityTokenFileEnv} {
				value := authCtx.Env(envVar)
				if value == "" {
					return nil, nil
				}
				federation[envVar] = value
			}
			for _, envVar := range []string{AnthropicServiceAccountIDEnv, AnthropicWorkspaceIDEnv} {
				if value := authCtx.Env(envVar); value != "" {
					federation[envVar] = value
				}
			}
			return &AuthResult{Env: federation, Source: "workload identity federation"}, nil
		},
	}
}

// builtinFilterModels returns the credential-specific availability policy for
// a built-in provider, or nil when it has none. github-copilot restricts its
// catalog to the OAuth credential's availableModelIds (pi
// providers/github-copilot.ts filterModels).
func builtinFilterModels(providerID string) func([]*Model, *Credential) []*Model {
	if providerID != "github-copilot" {
		return nil
	}
	return func(models []*Model, credential *Credential) []*Model {
		if credential == nil || credential.Type != CredentialOAuth || credential.AvailableModelIDs == nil {
			return models
		}
		available := make(map[string]bool, len(credential.AvailableModelIDs))
		for _, id := range credential.AvailableModelIDs {
			available[id] = true
		}
		out := make([]*Model, 0, len(models))
		for _, model := range models {
			if available[model.ID] {
				out = append(out, model)
			}
		}
		return out
	}
}
