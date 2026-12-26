# Release tracker

Release-level view of the pi Go port: each tag mapped to the upstream pi pin it
syncs to and the `@earendil-works/pi-ai` npm catalog the byte-goldens were
captured from. The commit-by-commit triage/port ledger lives in
[`UPSTREAM.md`](UPSTREAM.md); this file is the per-release summary.

- Tags are **annotated, unsigned** (`git tag -a`). Tagger identity:
  `Noam Y. Tenne <noam@10ne.org>`.
- A release tag points at the cycle's ledger/pin-advance commit (the tip of the
  sync), so the catalog + ledger are included.
- From `v1.3.27` on, a release also tags the `env` submodule `env/vX.Y.Z`, on
  the commit one past the root tag that points `env/go.mod` at root `vX.Y.Z`.
- Every tag from `v0.85.21` on also has a **GitHub Release** (body: a short
  highlights header + that tag's Notes entry below), because a bare tag notifies
  no one. Older tags are deliberately left without one.
- The version lives in the tag — there is no `VERSION` file or in-source version
  constant for the port. (`ai.PiAIVersion` is pi's `PI_AI_VERSION`, the
  upstream pi-ai version the catalog tracks, which the detailed User-Agent
  carries.) **As of `v0.80.11` the port's `major.minor` follows the upstream
  `pi-ai` catalog `major.minor`; `patch` is the port's own monotonic counter**
  (it never resets, so it stays distinct from pi's patch — e.g. `v0.80.11` syncs
  pi 0.80.7). Earlier tags (`v0.1.0`–`v0.2.10`) used an independent `v0.2.x`
  line; they are left as-is.

## Releases

| Version | Date | Commit | Upstream pin | npm catalog | Headline |
|---|---|---|---|---|---|
| [`v1.12.40`](#v11240) | 2026-12-26 | `85df53f` | `99807607b6` | pi-ai 1.12.0 | Release v1.12.0 crossed — catalog 1,066,278→1,078,660 B, 1752→1767 models (+37/−22; Claude Opus and Sonnet 5.6 on Copilot, Cloudflare and Radius, GLM 5.4, Kimi K3.2 Flash; 12 Bedrock ids retired); large pi-env writes arrive whole or not at all, pi-env starts no console windows on Windows, command timeouts count from the shell's start and report a shell that had already exited, kept terminals open under a long macOS `TMPDIR`. Tags `v1.12.40` and `env/v1.12.40` |
| [`v1.11.39`](#v11139) | 2026-12-22 | `4786788` | `d9f5a45b39` | pi-ai 1.11.0 | Release v1.11.0 crossed — catalog 1,016,747→1,066,278 B, 1693→1752 models (+116/−57; Claude Opus and Sonnet 5.6, Gemini Helium as the Google AI Ultra default, DeepSeek V4.1 Flash 1214; OpenAI and Azure GPT-5 and o3 retired), draining the catalog-only queue 6→0; Claude 5.6 strict-tool rejections fall back and `schema_enforcement_failed` retries, image reads name the file, file tools find macOS-spelled paths, the client token reaches pi.dev only; pi-env terminals on every system and char tables at Rust 1.100.1 (Unicode 18); **Breaking:** `env.RemoteTerminal.Foreground` returns a tagged value. Tags `v1.11.39` and `env/v1.11.39` |
| [`v1.10.38`](#v11038) | 2026-12-12 | `ae997e6` | `06186461d` | pi-ai 1.10.0 | Release v1.10.0 crossed — catalog 1,020,024→1,016,747 B, 1703→1693 models (+9/−19; GPT-6.3 Astra on six providers, GPT-5 batch/fast/pro and o3 variants retired on OpenRouter and the Vercel AI Gateway, Qwen Token Plan thinking can be turned off); Anthropic OAuth requests can keep tool names (`ClaudeCodeToolNames`), kept terminals take input at once, context files load once through symlinks and casing. Tags `v1.10.38` and `env/v1.10.38` |
| [`v1.9.37`](#v1937) | 2026-12-11 | `298fbda` | `dac18937f` | pi-ai 1.9.1 | Release v1.9.1 crossed — catalog 1,016,875→1,020,024 B, 1703 models (+20/−20; Fireworks spot routers, Radius's routing aliases retired); pi-env fuzzy file search and kept terminals; the system prompt names the model; radius defaults to deepseek-v4.1-flash; pi-env files in each platform's data folders |
| [`v1.9.36`](#v1936) | 2026-12-10 | `5ef0c24` | `7f3e4fa79` | pi-ai 1.9.0 | Release v1.9.0 crossed — catalog 991,136→1,016,875 B, 1666→1703 models (+59/−22; MiniMax M4, Claude Mythos 5.x on OpenRouter, Muse Ember 1.1, Qwen 4 35B-A3B), 43→44 providers (google-ai-ultra listed, its provider queued as row 30); fuzzy model lookup prefers the lowest rank; SSH targets trust only known hosts and can ride the app's master connection and identity agent; pi-env `Connection.Close` returns once everything it started is gone; supportsTemperature gate reverted with upstream |
| [`v1.8.35`](#v1835) | 2026-12-04 | `f3b0b6c` | `233ed8e8d` | pi-ai 1.8.0 | Release v1.8.0 crossed — catalog 1,007,616→991,136 B, 1701→1666 models (+42/−77, 155 changed; Claude Sonnet 4.5, Vertex's Gemini 2.5 trio and 28 Hugging Face models retired), 43 providers, draining the catalog-only queue (Groq tools non-strict, DeepSeek Flash keeps mid-conversation system messages in place); **the CLI's default model is `anthropic/claude-opus-5-5`** (pi's anthropic default; Sonnet 4.5 left the catalog); **more transient provider failures retried** (gateway "upstream SSE stream failed", Google `MALFORMED_RESPONSE`, Bedrock "Too many tokens"), OpenRouter empty-stop retries narrowed; **reasoning survives replay** (URL-safe Google thought signatures, signature-only OpenAI-compatible reasoning deltas); pi-env `FileSystem.FlushDir`, Windows bash commands through an environment variable, `env.Connection` over any transport and `RunDaemon`; env daemon reports pi-env 1.8.0 (`env/v1.8.35`); difftest 86/86 PASS |
| [`v1.7.34`](#v1734) | 2026-11-28 | `eb03c48` | `2126569de` | pi-ai 1.7.0 | Release v1.7.0 crossed — catalog 1,002,034→1,007,616 B, 1696→1701 models (+43/−38, 66 changed; Ling 3.x on Ant Ling, GPT-6/6.1/6.2 Healthcare on OpenAI and Azure, Claude Haiku/Sonnet 5.5 in Canada on Bedrock, Fireworks Inkling 2), 43 providers, draining the catalog-only queue 8→0; **image output priced at the image rate** (`ai.ModelCost.ImageOutput`) and pi 1.7.0's output-cost rounding; **Ant Ling on DeepSeek's thinking toggle**, the old `ant-ling` format kept as an alias; Cloudflare defaults to GLM 5.3; env daemon reports pi-env 1.7.0 (`env/v1.7.34`); difftest 83/83 PASS |
| [`v1.6.33`](#v1633) | 2026-11-26 | `d41c818` | `b2054ce43` | pi-ai 1.6.1 | Release v1.6.1 crossed — catalog 994,211→1,002,034 B, 1698→1696 models (+63/−65, 138 changed; GLM 5.4 on Z.ai, Qwen 4 Max on the Token Plans, Ling 3.x on Hugging Face, retired OpenAI/Azure o-series and GPT-4 entries), 43 providers, draining the catalog-only queue 7→0; Anthropic non-strict tools keep their dialect, more retried failures (rate-increase, `finish_reason: "error"`, OpenRouter failing native stops), HTTP error responses reach `onResponse`, Gemini 4 Hydrogen/Neon xhigh, linear-time streamed line reading |
| [`v1.6.32`](#v1632) | 2026-11-21 | `c5f5ffa` | `780bf31fc` | pi-ai 1.6.0 | Release v1.6.0 crossed — catalog 969,737→994,211 B, 1643→1698 models (+103/−48, 647 changed; GPT-6.2 Astra and Sol, Gemini 4 Carbon/Hydrogen/Neon, Qwen 4 Max), 43 providers, draining the catalog-only queue 10→0; GPT-6.2 Sol is the default for openai, azure and openai-codex; **more transient provider failures retried** (Cloudflare 525, gateway provider-unavailable and cut-short streams, Anthropic `api_error`); bash output keeps the end of an over-long line followed by blank lines; prefixed Gemini ids and `compat.supportsStrictMode`; provider filters get their own copy of the cached catalog |
| [`v1.5.31`](#v1531) | 2026-11-11 | `6e6f39e` | `74dcca7d4` | pi-ai 1.5.2 | Release v1.5.2 crossed — catalog 967,098→969,737 B, 1639→1643 models (+4/−0, 15 changed; Muse Ember 1.0, Claude Fable 5.2 on Radius), 43 providers; **Anthropic message threads by endpoint** (any provider on api.anthropic.com); `ai.PiAIVersion` and the env daemon 1.5.2 |
| [`v1.5.30`](#v1530) | 2026-11-10 | `205509e` | `a05e3a077` | pi-ai 1.5.1 | Release v1.5.1 crossed — catalog 935,772→967,098 B, 1592→1639 models, 42→43 providers (+66/−19, 103 changed; Claude Fable 5.2, Qwen Token Plan Individual CN, Azure long-context tiers), draining the catalog-only queue 8→0; **the read tool streams files** instead of loading them whole and **grep takes context the way ripgrep does**; **prompt cache warming policy** (`ai.EvaluateCacheWarming`) and **Anthropic strict-tool limits remembered per session**; Anthropic message threads; **Windows PowerShell 5.1 reports native exit codes**; streams cut short after the reply began are retried; connection errors keep their cause; model refresh skips OAuth for catalogs served elsewhere (`ai.RefreshModelsAuther`); pi-schema bigint/undefined; Claude Code 2.1.322; env daemon reports pi-env 1.5.1 (`env/v1.5.30`); difftest 71/71 PASS |
| [`v1.5.29`](#v1529) | 2026-11-03 | `0d0b33f` | `90b42bca6` | pi-ai 1.5.0 | Release v1.5.0 crossed — catalog 931,909→935,772 B, 1599→1592 models across 42 providers (+50/−57, 460 changed), draining the catalog-only queue 7→0 (gpt-6.1-terra, Kimi K3.1 Pro, OpenCode protocol-path URLs, OpenRouter's `~anthropic` aliases on Anthropic Messages); **Anthropic tools keep their root `$defs`/`definitions`** so `$ref`s resolve (common in MCP tool schemas); **max tokens leave a 15% margin for OpenRouter's input overcount** (#10497); **pi-env runs long-lived programs over plain pipes** (`env.OpenProcess`, the daemon's `process` operation; for stdio protocols such as MCP); env daemon reports pi-env 1.5.0 (`env/v1.5.29`); difftest 66/66 PASS |
| [`v1.4.28`](#v1428) | 2026-10-23 | `10b2596` | `9ffd27cfa` | pi-ai 1.4.0 | Release v1.4.0 crossed — catalog 939,772→931,909 B, 1614→1599 models across 42 providers (+43/−58, 158 changed), draining the catalog-only queue 4→0; **client identity follows pi into pi-ai**: `ai.ClientIdentity` chooses the User-Agent (`pi/<version> (<platform>; go/<version>; <arch>)` by default) and the provider attribution, which a bare `ai` request no longer sends, the agent loop sends for pi and a coding session sends while install telemetry is on; **OpenRouter usage reports the billed cost** (`totalFromProvider`); status codes inside request ids no longer retry; Anthropic system updates held past dropped replies and a fixed `low` top-level effort; pi-messages `responseModel`; macOS stops a shell group before killing it; env daemon reports pi-env 1.4.0 (`env/v1.4.28`); difftest 66/66 PASS, all against the published build |
| [`v1.3.27`](#v1327) | 2026-10-19 | `eadfcb7` | `d2e7d8b7c` | pi-ai 1.3.0 | Eight releases crossed (v1.0.0 → v1.3.0), regenerated once from 1.3.0 — catalog 867,163→939,772 B, 1529→1614 models across 42 providers (+140/−55, 366 changed), `azure-openai-responses` renamed `azure`, draining the catalog-only queue 20→1; **pi-env ported whole, daemon included**, as the new `env` submodule (first tag `env/v1.3.27`): remote execution over SSH with Go daemons for eight platforms embedded; **following upstream's deletions** of the protocol, client and server packages, chord's service runtime and the harness; Azure Chat Completions deployments, Gemini 4 `thinkingLevel`, Anthropic inline mid-conversation tools (SDK 0.129.0) and strict-tool fallback; `pi.ai.request` telemetry; response and tool durations; `*` patterns and `+name/-name` in `ToolNames`; Cloudflare auth and endpoints resolved as pi resolves them; `telemetry/telemetrytest`, pi's adapter conformance suite; **a Cloudflare model reaches the account the environment names from an SDK session too** (the README's pattern sent `{CLOUDFLARE_ACCOUNT_ID}` literally); **Breaking:** `coding.NewSession` returns an error, `coding.DefaultCompactionSettings` is a function, `SessionOptions.APIKey` is removed and `SetModel` takes no key, as in pi — a key goes on the session's `Models` (`coding.RuntimeCredentials`); `ai.BuiltinModels` takes `*CreateModelsOptions`, `ProviderRequestOptions.TelemetryContext` is `Telemetry`, telemetry adapters implement `Metrics()`/`Propagation()`/`AddLink`, and the `protocol`, `client` and `server` packages are removed; difftest 66/66 PASS, all against the published build |
| [`v0.99.26`](#v09926) | 2026-10-01 | `99e58d5` | `5806068c2` | pi-ai 0.99.2 | Release v0.99.2 crossed — catalog regen 862,603→867,163 B, 1523→1529 models across an unchanged 42 providers (+6/−0, 24 changed); **Anthropic workload identity federation** (the SDK's token exchange and cache, reproduced in Go); **Anthropic tools with bounds or unlisted formats are sent non-strict** instead of failing every turn with a 400; an unreadable Retry-After backs off; **tool schemas serialize as pi sends them** (key order, off-type values kept) and the built-in tools' numeric parameters are `number`; the CLI starts with ANTHROPIC_AUTH_TOKEN or federation alone; difftest 66/66 PASS, all against the published build |
| [`v0.99.25`](#v09925) | 2026-09-30 | `884377d` | `3dd803d7e` | pi-ai 0.99.1 | Releases v0.99.0 and v0.99.1 crossed — catalog regen 823,821→862,603 B, 1495→1523 models, **41→42 providers (typesafe, classifiers only)** (+59/−31, 1,464 changed, every model typed), draining the catalog-only queue 9→0: Claude Sonnet 5.5 and GPT-6.1 Sol, the new Codex default; **Sign in with ChatGPT requests** leave out the fields a token rejects; **scripts get up to 1 MiB of a shell command's output**, decoded as pi decodes it, and a full output that cannot be saved fails the call; also publishes the 09-24→09-29 cycles (provider stream events, openai SDK 7.19.0, structured tool results and `RunToolCall`, model types, Kimi K3 defaults); **Breaking:** `ai.Models` gains the all-model accessors and `Login` takes `*LoginOptions`, as `OAuthAuth.Login` does, `ai.MergeSamplingParams` is removed, and `chord/delta.Track` returns no error; difftest 65/65 PASS, all against the published build |
| [`v0.87.24`](#v08724) | 2026-09-23 | `8fd1432` | `b313731b8` | pi-ai 0.87.1 | Release v0.87.1 crossed — catalog regen 791,953→823,821 B, 1445→1495 models across an unchanged 41 providers (+62/−12, 35 changed), draining the catalog-only queue 1→0: Claude Opus 5.5, GPT-6 Sol and Luna, new Copilot models, and Grok 4.7 as the xai default; the split-turn compaction prompt and the neutral summarization system prompt (missed since v0.79.0); **`/new` no longer sends the previous conversation's summary, and resuming a session file resumes its compaction**; costs bit-exact with pi on arm64; **Breaking:** `chord/delta` takes pi's immutable tracker (`Tracker`/`Change`/`Prepared` replace `Track`'s `State`/`Flush`), `Index`/`PathID` widen to `int64`; difftest 60/60 PASS, all against the published build |
| [`v0.87.23`](#v08723) | 2026-09-22 | `639e791` | `95fbc0499` | pi-ai 0.87.0 | Release v0.87.0 crossed — catalog regen 667,778→791,953 B, 1443→1445 models across an unchanged 41 providers (+4/−2, 1,270 changed), draining the catalog-only queue 2→0: `inputLimits` on all 960 vision models and opt-in strict tool support with 0 of 689 catalog requests moving; **Breaking:** `agent` replaces `ShouldStopAfterTurn` with `FinishTurn` + `PrepareRequest`; session `context_edit` entries; JSON.stringify-faithful tool-call text; difftest 60/60 PASS |
| [`v0.86.22`](#v08622) | 2026-09-21 | `a5f5223` | `f5c946480` | pi-ai 0.86.1 | Two releases crossed (v0.86.0, v0.86.1) — catalog regen 592,846→667,778 B, 1354→1443 models, **39→41 providers (Meta, Radius)** (+145/−56, 767 changed), draining the catalog-only queue 10→1 with every row measured; **`--continue` reopens the session last WRITTEN to** — it ranked by the header timestamp, set once at creation, so a fresh session outranked one resumed and worked in all morning; **images are resized to the model's own profile** at the read tool, on tool results and on images passed to `Session.Run`, whose conversion/resize notes now reach the user text (`Model.InputLimits`; no model sets one until the next regen); compaction no longer stalls when trailing tool results alone exceed the keep budget; Cerebras stops being sent `strict`; base64 decoding stops at the first `=` as Node does, and the scale note rounds ties the way JS `toFixed` does; **`coding.ResizeImageDecision` takes a resize profile (sanctioned API break, mirrors pi's `resizeImage`)**; differential harness re-pinned at 58 PASS / 0 KNOWN / 0 FAIL after fixing the harness itself, which had turned 46 scenarios red in one npm bump |
| [`v0.85.21`](#v08521) | 2026-09-07 | `e204bf1` | `9767ba275` | pi-ai 0.85.1 | Two releases crossed (v0.85.0, v0.85.1) — catalog regen 563,988→592,846 B, 1290→1354 models across an unchanged 39 providers (+92/−28, 86 changed), draining the catalog-only queue 7→0; **built-in tools now prefer strict sampling by default** (the `PI_EXPERIMENTAL` gate is gone upstream, so read/bash/powershell/edit/write carry `json_schema`/`prefer` on every request); GPT-5.6+ models express long prompt caching as `prompt_cache_options: {ttl:"30m"}` and no longer also send `prompt_cache_retention: "24h"`; default Radius model `auto`→`balanced`; `:max` fixed as a valid thinking level (a missed half of upstream `fbdd46389` — `--model …:max` had been resolving to a bogus custom model id); **`coding.GetExperimentalToolSampling()` removed (sanctioned API break)**; differential harness re-pinned and **51/51 `dist`-backed for the first time since 0.84.2**, at 51 PASS / 0 KNOWN / 0 FAIL. First tag since `v0.84.20`, so it also publishes the 09-01→09-04 cycles — chord delta/core, protocol v8, Phase 0 parity ports, per-key compat decode |
| [`v0.84.20`](#v08420) | 2026-08-29 | `886ece5` | `853a80d26` | pi-ai 0.84.4 | Release v0.84.4 crossed — catalog regen 558,804→563,988 B, 1312→1290 models across an unchanged 39 providers (+57/−79, 227 changed) with no schema drift at any level, draining the whole three-item generator queue; the agent loop now prepares each turn immediately before its request rather than right after the previous one, so `ShouldStopAfterTurn` runs first on the completed turn, preparation no longer fires after a final turn, and steering typed during a long preparation reaches the turn it was typed for; two exported hooks gain the doc comments their changed contract needs; differential harness re-pinned and green at 49 PASS / 0 KNOWN / 0 FAIL on the new 0.84.4 dist |
| [`v0.84.19`](#v08419) | 2026-08-25 | `2f4e336` | `a79b37334` | pi-ai 0.84.3 | Release v0.84.3 crossed — catalog regen 536,642→558,804 B, 1267→1312 models, draining the whole eight-item generator queue and activating `allowedFallbackModels` (0→2) for the first time; PowerShell joins the built-in tools (opt-in, not default-active) on a shared shell-tool factory, moving the bash `command` schema description to "Shell command to execute"; OpenRouter `reasoning_details` deltas now concatenate into logical entries; `tool_choice` is omitted when a request carries no tools; the image MIME detector joins the public API; differential harness fully dist-backed again at 49 PASS / 0 KNOWN / 0 FAIL |
| [`v0.84.18`](#v08418) | 2026-08-15 | `3c909e6` | `086c32e74` | pi-ai 0.84.2 | Release v0.84.2 crossed — the catalog regen (536,642 B, 1220→1267 models) drains the entire four-item generator queue: DeepSeek `max_tokens` field, `supportsStrictMode` on 34 cloudflare-ai-gateway models, deepseek-v4-flash low thinking level, and the KimiCLI/1.5 static headers gone; Google MAX_TOKENS stops with tool calls keep `length` instead of being clobbered to `toolUse`; Z.AI Coding Plan defaults glm-5.1→glm-5.3 plus a new every-default-resolves-in-catalog guard test; differential harness fully dist-backed for the first time — all 21 scenarios against the published 0.84.2 build, 21/21 PASS with an empty known-divergence baseline |
| [`v0.84.17`](#v08417) | 2026-08-07 | `7a95c4b` | `e0900a6ea` | pi-ai 0.84.1 | Two releases crossed (v0.84.0, v0.84.1) — first catalog move since 0.83.0: 511,913 B, 1153→1220 models, 37→39 providers (+baseten data, +qwen-token-plan-individual), activating the already-ported `chat_template_args` / `stream_options.include_usage` paths; **breaking wire change** — session summaries replaced by durable `SessionMetadata`, so listing is no longer per-connection and one snapshot is broadcast to all peers; `Agent.Reset()` now refuses mid-run (API break); blocked tool calls can join the batch early-termination rule; telemetry gains an in-memory reference recorder; PI_* system-prompt guideline softened |
| [`v0.83.16`](#v08316) | 2026-07-30 | `13088d2` | `c13ffe18` | pi-ai 0.83.0 | First catalog move since 0.82.0 — 1116→1153 models (477,229 B), regenerated from the 0.83.0 build and endpoint-pinned both ends; Qwen token-plan `reasoning_effort` via `thinkingLevelMap` under `??` semantics (a live request-body change for 27 models); `rawStopReason` preserved across the four ported providers with pi's `Provider stopped with: …` strings; tool calls carrying both `custom` and `function` treated as function calls; three missing `defaultModelPerProvider` entries restored (qwen-token-plan fallbacks were cloning the wrong context/token limits) |
| [`v0.82.15`](#v08215) | 2026-07-26 | `b3785a1` | `5bc1c2c0` | pi-ai 0.82.1 | Release v0.82.1 crossed but catalog byte-identical to 0.82.0 (no regen); `ANTHROPIC_AUTH_TOKEN` bearer auth via a custom anthropic resolver (credential-first precedence, `Authorization: Bearer`, never `x-api-key`); `ModelsStoreEntry.etag` for remote-catalog ETag revalidation (latent); ModelsError keeps its underlying cause (already faithful in Go, locked) |
| [`v0.82.14`](#v08214) | 2026-07-24 | `b017378` | `7df73a00` | pi-ai 0.82.0 | Catalog 0.81.1→0.82.0 (456,576 B, +19/−1 models); constrained sampling — JSON-schema `strict` and Lark/regex grammar tools across anthropic/openai-completions/openai-responses/google, incl. `custom` tool calls and streaming grammar deltas; abortable provider retries with fail-fast on oversized `Retry-After`; explicit prompt-cache mode for GPT-5.6+ |
| [`v0.81.13`](#v08113) | 2026-07-21 | `b224be0` | `dd6bea41` | pi-ai 0.81.1 | Catalog 0.80.10→0.81.1 (2 upstream tags, 431,732 B) + Qwen Token Plan built-ins; tool_call_id item-level uniqueness ({call_id}_{item_id}); RetryAssistantCall bounded-backoff retry loop; compaction retainedTail reconstruction; credential env-section passthrough on env-key + ambient resolvers |
| [`v0.80.12`](#v08012) | 2026-07-17 | `7cc7772` | `a9f6a315` | pi-ai 0.80.10 | Catalog 0.80.7→0.80.10 (3 upstream tags); model-runtime facade ported SDK-scoped (ModelsStore, refresh/checkAuth/getAvailable/login/logout, header transforms, force flag); Kimi K3 deferred tools live on openai-completions; xai default grok-4.5 + encrypted-reasoning include; Responses early-EOF retry |
| [`v0.80.11`](#v08011) | 2026-07-15 | `cff5172` | `dcfe36c7` | pi-ai 0.80.7 | Catalog 0.80.6→0.80.7; system-prompt `Current date` line removed; rolls up the 07-11→07-15 cycles — deferred/message-anchored tool loading, Responses `tool_choice` + OpenRouter session-affinity formats, openai-responses `encrypted_content` backfill, new `pi-messages` provider API |
| [`v0.2.9`](#v029) | 2026-07-10 | `e77a1cc` | `81de5702` | pi-ai 0.80.6 | Catalog 0.80.3→0.80.6; input-based pricing tiers + `max` thinking level; ResourceExhausted / CF-524 / Bun-socket retry patterns; stale-usage-after-compaction guard; fail tool calls from length-truncated messages; `(no tool output)` placeholder; Vercel AI Gateway attribution removed |
| [`v0.2.8`](#v028) | 2026-07-01 | `261985e` | `8c943640` | pi-ai 0.80.3 | Catalog 0.80.2→0.80.3 (claude-sonnet-5 across providers, Fireworks GLM-5.2 Fast realign, claude-3.5-haiku pruned); bash tool timeout validation |
| [`v0.2.7`](#v027) | 2026-06-24 | `b75f5da` | `a2e3e9d8` | pi-ai 0.80.2 | Catalog 0.79.10→0.80.2; models-runtime migration complete (auth substrate + Models runtime + request-scoped auth + api_key/env credential); OpenAI Responses terminal events; anthropic compat→catalog; header-only client auth |
| [`v0.2.6`](#v026) | 2026-06-22 | `d91f8b7` | `2417adb4` | pi-ai 0.79.9 | Catalog 0.79.9; chat-template thinking compat (latent); fuzzy-edit untouched-line preservation; legacy WSL bash stdin; session-branch linearization |
| [`v0.2.5`](#v025) | 2026-06-19 | `d5f2c73` | `56b22768` | pi-ai 0.79.8 | Catalog 0.79.8 (GLM-5.2 opencode-go, openrouter/fusion, Mistral prompt-caching data); no behavior change vs v0.2.4 |
| [`v0.2.4`](#v024) | 2026-06-17 | `a9b7e5c` | `29c1504c` | pi-ai 0.79.6 | GLM-5.2 reasoning_effort; null Responses content; provider-scoped env overrides; deepseek gate live |
| [`v0.2.3`](#v023) | 2026-06-16 | `c655c5a` | `f8a77f47` | pi-ai 0.79.4 | Docs-only: disclose default provider-attribution headers (no code change vs v0.2.2) |
| [`v0.2.2`](#v022) | 2026-06-16 | `39b3879` | `f8a77f47` | pi-ai 0.79.4 | 1h cache-write 2×; bash stdout drain; deepseek/gemini thinking gates; provider-attribution headers |
| [`v0.2.1`](#v021) | 2026-06-13 | `ca0d684` | `6f29450e` | pi-ai 0.79.3 | Catalog 0.79.3; Anthropic refusal details; fallback thinking flip; late-tool-update guard; Fable-5 gate live |
| [`v0.2.0`](#v020) | 2026-06-12 | `a2f0471` | `3f44d3e2` | pi-ai 0.79.1 | First synced catalog (Fable 5, zai payload, anthropic off:null gate, PI_EXPERIMENTAL); UPSTREAM.md pipeline |
| [`v0.1.1`](#v011) | 2026-06-11 | `b09cb46` | — | — | Built-in providers register on import (init()) |
| [`v0.1.0`](#v010) | 2026-06-10 | `1210b0a` | — | — | Initial tagged baseline |

## Notes

### v1.12.40
Upstream sync `d9f5a45b39 → 99807607b6` (pi 1.12.0), four cycles since
v1.11.39. This cycle: 74 changes on the union range `0f7525ae67..99807607b6`
(first-parent 74, no merges): 1 port, 4 queued, 0 catalog-only, 69 n/a,
0 decide. **Release v1.12.0 crossed** (`145f6b3a1f`), confirmed by an explicit
tag fetch and by `packages/ai/package.json`. The env submodule tags alongside:
`env/v1.12.40` requires root `v1.12.40`.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 1.12.0
build, after first reproducing the outgoing 1.11.0 catalog byte for byte.
**1,767 models** (+37, −22; 59 re-priced) across **44 providers**,
1,066,278 → 1,078,660 B. New: Claude Opus 5.6 and Sonnet 5.6 on GitHub
Copilot, the Cloudflare AI Gateway, Radius and Bedrock (listed; the Bedrock
adapter is not ported yet), GLM 5.4 on Fireworks and Hugging Face, Kimi K3.2
Flash, Hy4.1 Flash, SubQ Savant 1.4 and 1.5. Gone: 12 Bedrock ids (Nova 2
Lite, the Claude ids without a region prefix, Llama 4, Pixtral Large, Palmyra
X4 and X5), Nemotron 3 Nano and Inkling Small. GPT-5.4 and 5.5 on the
Cloudflare AI Gateway are priced by their long-context tiers.

Across the release:
- **Large remote writes arrive whole or not at all**: pi-env's `WriteFile`
  stages content over 512 KiB in the daemon and writes it only once all of it
  has arrived, so a dropped connection or an abort midway no longer leaves a
  truncated file. Daemons without the `stagedWrite` feature are written to as
  before.
- **No console windows on Windows**: the pi-env daemon, `ssh` and
  `ssh-keygen` start without one when the program that starts them has none.
- **A command's timeout counts from when its shell has started**: slow
  starting no longer uses up the time. pi-env's timeouts also say when the
  command itself had already exited and only what it left running kept
  writing: `env.ExecutionError.Exited` carries its exit code and time.
- **pi-env on macOS**: kept terminals open under a `TMPDIR` too long for
  their socket paths, such as a Nix shell's.
- Also: `ai.AuthEvent.VerificationURIComplete`, the device-code address with
  the code filled in (no built-in login sets it yet).
- `ai.PiAIVersion` and the env daemon's version are 1.12.0.

Gate: race tests green on root and env (environment-only failures as
before), windows and linux/386 builds; difftest re-pinned to npm 1.12.0 /
src `99807607b6`, 86 PASS / 0 KNOWN / 0 FAIL.

### v1.11.39
Upstream sync `06186461d → d9f5a45b39` (pi 1.11.0), ten cycles since
v1.10.38. This cycle: 92 changes on the union range `dc6ef6315..d9f5a45b39`
(first-parent 75, 4 merges): 4 port, 2 queued, 1 catalog-only (drained by
this regen), 85 n/a, 0 decide. **Release v1.11.0 crossed** (`968e93846b`),
confirmed by an explicit tag fetch and by `packages/ai/package.json`. The env
submodule tags alongside: `env/v1.11.39` requires root `v1.11.39`.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 1.11.0
build, after first reproducing the outgoing 1.10.0 catalog byte for byte.
**1,752 models** (+116, −57; 95 re-priced) across **44 providers**,
1,016,747 → 1,066,278 B. New: Claude Opus 5.6 and Sonnet 5.6 (Anthropic,
OpenCode, OpenRouter, the Vercel AI Gateway), Gemini Helium on seven
providers and as the Google AI Ultra plan's default, DeepSeek V4.1 Flash
1214 across a dozen providers, Mistral 5 Flash and Nano, GPT-6.3 Astra on
Bedrock, Copilot and Radius. Gone: OpenAI's and Azure's GPT-5, GPT-5 mini,
nano and pro, o3 and o3-pro, five Z.AI GLMs and the Muse Spark contributor
models. Google and Vertex models now carry their thinking and tool-call-id
flags in the catalog (the runtime half shipped earlier in this release).

Across the release:
- **Claude Opus 5.6 and Sonnet 5.6**: when they reject a strict tool schema
  (an unsupported keyword such as `nullable` or `x-order`, or the strict-tool
  limits), the request is sent again without strict tools, the
  `anthropic_strict_tools_fallback` diagnostic names the reason, and the
  session stays non-strict. Their new `schema_enforcement_failed` stop is an
  error that can be retried (it was "Unhandled stop reason"), and the next
  request drops strict on optional tools.
- **Image reads name the file**: the note beside an image the read tool
  returns is "Read image file <path> [<mime>]", so after several reads the
  model can tell the images apart.
- **File tools find the file you named**: paths keep their Unicode spaces,
  and read, edit, ls, find and grep try the macOS spellings (narrow
  no-break space before AM/PM, NFD, curly apostrophe) one lookup at a time;
  edits queue on every place a path can resolve to.
- **The client token goes to pi.dev only**: the User-Agent's trailing
  product token (`pi-coding-agent`, `pi-agent-core`, `pi-ai`) reaches pi.dev
  and its subdomains (Radius); model providers get the plain User-Agent.
  Hosts are read as a WHATWG URL parser reads them (`formats.WHATWGHostname`),
  which also corrects the OpenCode and NVIDIA attribution checks on unusual
  spellings.
- **pi-env**: terminals on every system with a tagged foreground
  (`ForegroundKind`), kept-terminal resources released on exit and last
  close, a holder that waits for its connection, Windows commands each ended
  through a job object of their own, `DaemonCommandsExecutionEnv` (a local
  environment's commands through the daemon), uploads in Pi's platform data
  folder and agents' files in `~/.config/pi`. The daemon's char tables follow
  Rust 1.100.1 (Unicode 18), as pi-env 1.11.0's daemons are built, and its
  oversize-truncate error reads as theirs.
- Also: `ai.CompareProviders` / `IsPreferredProvider` (preferred provider
  ordering), `DefaultModelIDer` (a provider's recommended chat model),
  `ai.MergeHeaders`, the auth redirect catcher and select defaults,
  `MissingToolError` for calls of a tool the agent lacks, `checkAuth`
  resolving with the credential it read, PowerShell 7 telemetry off for
  powershell tool commands, and a leading `@` kept in tool paths.
- `ai.PiAIVersion` and the env daemon's version are 1.11.0.

**Breaking:** `env.RemoteTerminal.Foreground` returns a `TerminalForeground`
value tagged by `Kind`, as upstream's `ptyForeground` (`4414d73c2`).

Gate: race tests green on root and env (environment-only failures as
before), windows and linux/386 builds; difftest re-pinned to npm 1.11.0 /
src `d9f5a45b39`, 86 PASS / 0 KNOWN / 0 FAIL.

### v1.10.38
Upstream sync `dac18937f → 06186461d` (pi 1.10.0), one cycle since v1.9.37:
201 changes on the union range (first-parent 201, no merges): 4 port,
18 queued, 2 catalog-only (drained by this regen), 177 n/a, 0 decide.
**Release v1.10.0 crossed** (`23b38e60d`), confirmed by an explicit tag
fetch and by `packages/ai/package.json`. The env submodule tags alongside:
`env/v1.10.38` requires root `v1.10.38`.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 1.10.0
build, after first reproducing the outgoing 1.9.1 catalog byte for byte.
**1,693 models** (+9, −19; 28 re-priced) across **44 providers**,
1,020,024 → 1,016,747 B. New: GPT-6.3 Astra on OpenAI, Azure, Codex,
OpenCode, OpenRouter and the Vercel AI Gateway, and a DeepSeek V4.1 Flash
spot model on Together. Gone: OpenRouter's and the Vercel AI Gateway's
GPT-5 batch, fast and pro variants, o3 and o3-pro. The Qwen Token Plan
models can now turn thinking off, and toggle-only Qwen models send their
budget as `thinking_budget`.

Across the release:
- **Anthropic subscription requests can keep tool names**: with an OAuth
  token, pi sends tools under Claude Code's names (`read` as `Read`). The new
  `AnthropicOptions.ClaudeCodeToolNames` (per request) and
  `AnthropicMessagesSettings` / `AnthropicMessagesStreams` (for every
  request of a provider) turn that off. The default still renames; the
  Claude Code system line and OAuth headers are unchanged.
- **Kept terminals take input at once**: the daemon registers a kept
  terminal's attachment before it reports `started` or `attached`, so input
  written right after `OpenTerminal` or `AttachTerminal` is no longer
  dropped.
- **Context files load once**: a global `AGENTS.md` reached through a
  symlinked agent dir, an ancestor symlink or (on Windows) other casing is
  injected into the system prompt once; file-mutation queues key paths by
  platform casing too, and the worktree shadow checks compare paths as pi
  does.
- `ai.PiAIVersion` and the env daemon's version are 1.10.0.

Gate: race tests green on root and env (environment-only failures as
before), windows and linux/386 builds; difftest re-pinned to npm 1.10.0 /
src `06186461d`, 86 PASS / 0 KNOWN / 0 FAIL.

### v1.9.37
Upstream sync `7f3e4fa79 → dac18937f` (pi 1.9.1), one cycle since v1.9.36:
197 changes on the union range (first-parent 197, no merges): 9 port,
3 queued, 185 n/a, 0 decide. **Release v1.9.1 crossed** (`85d8aa110`),
confirmed by an explicit tag fetch and by `packages/ai/package.json`. The
env submodule tags alongside: `env/v1.9.37` requires root `v1.9.37`.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 1.9.1
build, after first reproducing the outgoing 1.9.0 catalog byte for byte.
Still **1,703 models** (+20, −20; 46 re-priced) across **44 providers**,
1,016,875 → 1,020,024 B. New: 17 Fireworks spot routers, Inkling 2 Mini on
NVIDIA, OpenCode's Flint v1.1 (free) and Gemini 4 Carbon on Radius. Gone:
Radius's `balanced`, `cheap` and `precise` routing aliases (and two of its
models), five GitHub Copilot and seven old Hugging Face models.

Across the release:
- **pi-env fuzzy file search**: `env.FileSearch` (`OpenFileSearch` on local
  and remote environments) walks a directory in the daemon's background and
  ranks paths as fzf does, with nucleo-matcher's scoring ported to Go,
  matched characters marked, and names that start with the query ranked with
  exact names, shallower first. The daemon advertises `search`.
- **Kept terminals**: a terminal opened with `Keep` lives in its own holder
  process and outlives the connection; `AttachTerminal` picks it up again
  with up to 4 MiB of replayed output, `ListTerminals` and `CloseTerminal`
  manage it. Unix only (`keptPty`); Windows answers not supported.
  **Breaking:** `TerminalOptions.OnData` now also receives the output offset.
- **The system prompt names the model** it is sent to (name, id and
  provider), and the session updates that line when the model changes.
- Radius's default model is `deepseek-v4.1-flash`.
- pi-env's own files follow each platform's conventions on a remote:
  `PiFolders`, `EnvPaths`, the daemon in the Tools folder of the data home
  (`LOCALAPPDATA` on Windows), and paths cmd.exe would interpret are refused.
- `ai.PiAIVersion` and the env daemon's version are 1.9.1.

Gate: race tests green on root and env (environment-only failures as
before), windows, darwin and linux/386 builds; difftest re-pinned to npm
1.9.1 / src `dac18937f`, 86 PASS / 0 KNOWN / 0 FAIL.

### v1.9.36
Upstream sync `233ed8e8d → 7f3e4fa79` (pi 1.9.0), over six cycles since
v1.8.35: `800bd8273`, `0cee95fcf`, `821944ac1`, `902cd683f`, `ff8cfd1f1`
and `7f3e4fa79`. The last: 117 changes on the union range up to the new pin
(123 to upstream HEAD `fc0d458cf`; first-parent 99, 3 merges): 6 port,
3 queued, 108 n/a, 0 decide; upstream's pi-env fuzzy file search
(`60edbb398`, `aa3323c05`, after the release) is left for the next cycle.
**Release v1.9.0 crossed** (`1a6ac0bd5`), confirmed by an explicit tag
fetch and by `packages/ai/package.json`. The env submodule tags alongside:
`env/v1.9.36` requires root `v1.9.36`.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 1.9.0
build, after first reproducing the outgoing 1.8.0 catalog byte for byte.
1,666 → **1,703 models** (+59, −22; 70 re-priced, 19 maxTokens, 8
contextWindow, 13 Hugging Face thinking maps) across 43 → **44 providers**,
991,136 → 1,016,875 B. New include MiniMax M4 (MiniMax, OpenCode Go,
OpenRouter, Vercel), Claude Mythos 5/5.1/5.2 and GPT-5.6 Cyber on
OpenRouter, Muse Ember 1.1, Qwen 4 35B-A3B, GLM 5.4 and Kimi K3.1 Pro on
the Qwen Token Plans, and the new `google-ai-ultra` provider's four Gemini
models. No api flips, no compat changes; fallback chains unchanged. The
catalog-only queue ends at 0: `1174d0a04`'s generator rows were retired,
reverted upstream before the release.

Across the release:
- **Fuzzy model lookup prefers the lowest rank**: `Model.Rank` and
  `Model.Label`, one scale across providers, so a query such as `qwen3.8`
  picks llama.cpp's preset rather than its cached draft copy.
- **SSH targets trust only what they are told**: every other source of
  host-key trust is off (`KnownHostsCommand=none`, `VerifyHostKeyDNS=no`,
  `UpdateHostKeys=no`), `SSHTarget.IdentityAgent` authenticates by public
  key alone, `SSHTarget.ControlPath` rides the application's master
  connection, and `SSHConnectOptions.BinaryFor` picks the daemon for the
  detected remote.
- **Closing a pi-env connection waits until it is really closed**:
  `Connection.Close` returns once the daemon process and any detection or
  deployment under way are gone, and a stopped ssh reports
  "ssh <host> was stopped" after it has exited.
- Google AI Ultra plan groundwork: the plan's monthly allowance and
  not-on-the-plan errors are final, not retried; its default model is
  `gemini-4-hydrogen`; `ai.APIGoogleInteractions` and
  `OAuthAuth.SignedInLabel`. The provider itself (an app-registered Google
  sign-in, as in pi) is Scope queue row 30, behind the OAuth row.
- The `supportsTemperature` gate on openai-completions, openai-responses
  and Google, ported after v1.8.35, is gone again: pi reverted it before
  1.9.0, so no tag ever carried it. Anthropic's gate is unchanged.
- `ai.PiAIVersion` and the env daemon's version are 1.9.0.

Gate: race tests green on root and env (environment-only failures as
before), windows and linux/386 builds; difftest re-pinned to npm 1.9.0 / src
`7f3e4fa79`, 86 PASS / 0 KNOWN / 0 FAIL.

### v1.8.35
Upstream sync `2126569de → 233ed8e8d` (pi 1.8.0), over six cycles since
v1.7.34: `b9aae3596`, `11296003c`, `7a534dd19`, `a2195fa3a`, `a67fa4f20`
and `233ed8e8d`. The last: 609 changes on the union range (first-parent
507, 40 merges), 1 port, 592 n/a, 16 added to the Scope queue, 0 decide.
**Release v1.8.0 crossed** (`867444aa6`), confirmed by an explicit tag
fetch and by `packages/ai/package.json`. The env submodule tags alongside:
`env/v1.8.35` requires root `v1.8.35`.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 1.8.0
build, after first reproducing the outgoing 1.7.0 catalog byte for byte.
1,701 → **1,666 models** (+42, −77, 155 changed in place, most of them
prices) across an unchanged 43 providers, 1,007,616 → 991,136 B. Retired:
`anthropic/claude-sonnet-4-5` and its dated alias, Vertex's Gemini 2.5
Flash, Flash Lite and Pro, and 28 Hugging Face models. It drains the
catalog-only queue to 0: Groq's tools go non-strict, and DeepSeek sends a
mid-conversation system message in place for Flash, folded into the leading
one for V4 Pro. No api flips; fallback chains unchanged.

Across the release:
- **The CLI's default model is `anthropic/claude-opus-5-5`**, pi's default
  for anthropic: `anthropic/claude-sonnet-4-5` left the catalog, and a run
  without `-m` resolved it as a custom id, with a warning and placeholder
  prices and limits.
- **More transient failures are retried**: a gateway's "upstream SSE stream
  failed", native Google `MALFORMED_RESPONSE` stops and Bedrock's "Too many
  tokens" throttling; OpenRouter's empty-stop retry is narrowed to
  `MALFORMED_RESPONSE`.
- **Reasoning survives replay**: URL-safe base64 Google thought signatures
  are kept, and OpenAI-compatible streams keep signature-only
  `reasoning.text` deltas and per-index reasoning entries.
- pi-env: `FileSystem.FlushDir`, so renames and new files survive a power
  loss; Windows bash commands reach the shell through an environment
  variable; `env.Connection` runs over any transport, not only a command,
  and `RunDaemon` serves one.
- The session directory is created with the first session file; a loaded
  skill no longer keeps its SKILL.md in memory; opencode defaults to
  `kimi-k3.1-pro`; `chord/delta`'s `OpAt` re-addresses an op into a larger
  value.
- `ai.PiAIVersion` and the env daemon's version are 1.8.0.

Gate: race tests green on root and env (environment-only failures as
before), windows and linux/386 builds; difftest re-pinned to npm 1.8.0 / src
`233ed8e8d`, 86 PASS / 0 KNOWN / 0 FAIL, every scenario on the published
build (three new: Groq non-strict tools, DeepSeek Flash and V4 Pro
mid-conversation system messages).

### v1.7.34
Upstream sync `6bec0ca53 → 2126569de` (pi 1.7.0), one cycle: 12 changes on
the union range (no merges; first-parent the same), 4 port (one of them
added to the Scope queue: durable row 8), 8 n/a, 0 decide. **Release v1.7.0
crossed**, confirmed by an explicit tag fetch and by
`packages/ai/package.json`. The env submodule tags alongside: `env/v1.7.34`
requires root `v1.7.34`.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 1.7.0
build, after first reproducing the outgoing 1.6.1 catalog byte for byte.
1,696 → **1,701 models** (+43, −38, 66 changed in place) across an
unchanged 43 providers, 1,002,034 → 1,007,616 B. It drains the catalog-only
queue **8 → 0**: Ant Ling's Ling 3.x line replaces Ling/Ring 2.6, GPT-6,
6.1 and 6.2 Healthcare models on OpenAI and Azure, Claude Haiku and Sonnet
5.5 in Canada and Kimi K3/K3.1 in India on Bedrock, Fireworks' Inkling 2
and Nemotron 3 models, Qwen 4 Max on the individual Token Plans, and
GitHub Copilot's Claude and GPT models keep the prompt cache across effort
and tool changes (`supportsMidConvoEffort`, `supportsMidConvoToolChanges`,
`promptCache`). Retired Workers AI, Together and Bedrock models leave. No api
flips; fallback chains unchanged.

Across the release:
- **Image output is priced at the image rate**: `ai.ModelCost.ImageOutput`
  (pi `cost.imageOutput`); `ai.CalculateCost` prices a usage's image tokens
  at it and the rest of output at the output rate, and all output at the
  image rate when the provider reports no split. The output cost now rounds
  as pi 1.7.0 computes it, for every model.
- **Ant Ling takes DeepSeek's thinking toggle**: `thinking: {type:
  "enabled"}` at every level, `{type: "disabled"}` for off; an explicit
  `thinkingFormat: "ant-ling"` from an older models.json still works, as an
  alias of `deepseek`. Its default model is `Ling-3.1-flash`.
- Cloudflare Workers AI and AI Gateway default to `@cf/zai-org/glm-5.3`.
- `ai.PiAIVersion` and the env daemon's version are 1.7.0.

Gate: race tests green on root and env (environment-only failures as
before), windows and linux/386 builds; difftest re-pinned to npm 1.7.0 / src
`2126569de`, 83 PASS / 0 KNOWN / 0 FAIL, every scenario on the published
build (the ten GitHub Copilot `reasoning_opaque` scenarios moved from src,
and two new Ant Ling scenarios).

### v1.6.33
Upstream sync `780bf31fc → b2054ce43` (pi 1.6.1), over four cycles (pins
`9c4652688`, `117eac3a0`, `660831bf8`, then `b2054ce43`). The last cycle: 285
changes on the union range (266 commits and 19 merges), 81 first-parent,
177 port (all but the release added to the Scope queue — Bedrock row 9,
AgentSession row 12, 168 chord commits on row 27 — or held for the next
catalog regen), 108 n/a, 0 decide. **Release v1.6.1 crossed**, confirmed by
an explicit tag fetch and by `packages/ai/package.json`. The env submodule
tags alongside: `env/v1.6.33` requires root `v1.6.33`.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 1.6.1
build, after first reproducing the outgoing 1.6.0 catalog byte for byte.
1,698 → **1,696 models** (+63, −65, 138 changed in place) across an
unchanged 43 providers, 994,211 → 1,002,034 B. It drains the catalog-only
queue **7 → 0**: shut-down OpenAI, Groq, Mistral, Copilot and OpenCode models
leave, four Workers AI models send non-null assistant content, and Claude
models take their thinking support from models.dev. No api flips; fallback
chains unchanged.

Across the release:
- **Anthropic**: non-strict tool schemas keep their declared JSON Schema
  dialect.
- **More failures are retried**: "request rate increased too quickly",
  a `finish_reason: "error"`, and OpenRouter stops whose
  `native_finish_reason` names a failure (OpenRouter's native finish reason
  is now recorded on the message).
- **HTTP error responses reach `onResponse`**, and Google reports a final
  error response only where @google/genai would have built an `ApiError`.
- **OpenAI Responses** replays tool calls with `status: "completed"`;
  **Google** tells prompt blocks apart from incomplete streams, and Gemini 4
  Hydrogen and Neon support xhigh thinking.
- **Bash output** keeps its tail when the temp file cannot be saved, and the
  unsaved-file fallbacks are corrected; Git Bash is found through git on PATH
  on Windows; Mistral defaults to `mistral-medium-latest`.
- Streamed lines and SSE events are read in linear time (ai and env).
- `ai.PiAIVersion` and the env daemon's version are 1.6.1.

Gate: race tests green on root and env (environment-only failures as
before), windows and linux/386 builds; difftest re-pinned to npm 1.6.1 / src
`b2054ce43`, 71 PASS / 0 KNOWN / 0 FAIL, with every scenario back on the
published build.

### v1.6.32
Upstream sync `74dcca7d4 → 780bf31fc` (pi 1.6.0), over nine cycles (pins
`406e719a6`, `c773ca2e5`, `4f95fbe2f`, `9bd70ea1d`, `4afe78de1`,
`05fd3fbda`, `653f332b6`, `f472efdc1`, then `780bf31fc`). The last cycle: 45
changes on the union range, 6 first-parent, 17 port (8 of them added to the
Scope queue: rows 3, 8, 9, 21, 27), 28 n/a, 0 decide. **Release v1.6.0
crossed**, confirmed by an explicit tag fetch and by
`packages/ai/package.json`. The env submodule tags alongside: `env/v1.6.32`
requires root `v1.6.32`.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 1.6.0
build, after first reproducing the outgoing 1.5.2 catalog byte for byte.
1,643 → **1,698 models** (+103, −48, 647 changed in place) across an
unchanged 43 providers, 969,737 → 994,211 B. It drains the catalog-only
queue **10 → 0**: GPT-6.2 Astra and Sol (Codex's Sol at 500,000 tokens),
Copilot's strict-mode and strict-tools flags and its reasoning-effort models,
Codex's mid-conversation effort, the Qwen Token Plan's new hosts and models,
and the `supportsDeveloperRole: false` entries that the shipped
system-role default made redundant. No api flips; fallback chains unchanged.

Across the release:
- **More transient provider failures are retried**: Cloudflare 525,
  gateway "provider temporarily unavailable" and cut-short streams,
  Anthropic's `api_error`, queue admission ceilings, OpenRouter's empty or
  stopped responses, Node socket error codes, "Connection closed.", and
  Codex's websocket connection limit.
- **openai-completions sends `system` as the instruction role** unless the
  host is OpenAI's own API, and the shared Responses processor reports the
  reasoning items OpenAI drops from a request.
- **Bash output** keeps the end of an over-long line, also when blank lines
  follow it, and names the right line in its notice.
- **Google**: Gemini 3+ is recognised under prefixed model ids, and
  `compat.supportsStrictMode` overrides the id check; a custom fetch reaches
  the GenAI adapter.
- Non-strict Anthropic tool schemas keep their root `additionalProperties`;
  strict tool schemas with untyped nodes fall back to non-strict.
- `createProvider` merges its catalog once per publish; filter callbacks
  receive their own copy of it.
- find anchors path patterns at the search path and ignores a leading `./`;
  /copy skips turns that ended without an answer; read's non-vision image
  warning stays out of what the model gets; an aborted tool batch answers
  every call; LocalEnv.ListDir fails on stat errors other than not-found.
- `ai.PiAIVersion` and the env daemon's version are 1.6.0.

Gate: race tests green on root and env (environment-only failures as before;
one known load flake in the bash timeout test, 20/20 alone), windows and
linux/386 builds; difftest re-pinned to npm 1.6.0 / src `780bf31fc`, 71 PASS
/ 0 KNOWN / 0 FAIL, with every scenario back on the published build.

### v1.5.31
Upstream sync `a05e3a077 → 74dcca7d4` (pi 1.5.2), one cycle. 51 changes on
the union range, the same first-parent, 6 port — 3 of them added to the
Scope queue (durable row 8, chord row 27) — 45 n/a, 0 decide. **Release
v1.5.2 crossed**, confirmed by an explicit tag fetch and by
`packages/ai/package.json`. The env submodule tags alongside:
`env/v1.5.31` requires root `v1.5.31`.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 1.5.2
build, after first reproducing the outgoing 1.5.1 catalog byte for byte.
1,639 → **1,643 models** (+4, −0, 15 changed in place) across an unchanged
43 providers, 967,098 → 969,737 B: Muse Ember 1.0 on Meta, Claude Fable 5.2
on Radius, MiniMax M3.1 Flash (free) on OpenCode, Nex N2.6 on OpenRouter, and
refreshed OpenRouter prices and limits. No generator deltas were queued.

This cycle:
- **Anthropic message threads default by endpoint** (upstream `49fe0a237`,
  #11987): any provider whose baseUrl is on api.anthropic.com now creates and
  continues threads, not only the `anthropic` provider; gateways stay off
  unless `compat.supportsMessageThreads` opts in.
- The read tool's abort on a local file is pinned by characterization tests
  (`ef9361ab7`, #11956): the port already had the shape upstream's crash fix
  moved to.
- `ai.PiAIVersion` and the env daemon's version are 1.5.2.

Gate: race tests green on root and env (environment-only failures as before),
windows and linux/386 builds; difftest re-pinned to npm 1.5.2 / src
`74dcca7d4`, 71 PASS / 0 KNOWN / 0 FAIL.

### v1.5.30
Upstream sync `90b42bca6 → a05e3a077` (pi 1.5.1), over seven cycles (pins
`ee962fb4d`, `7a52c2108`, `4ffe32c6f`, `085c84e98`, `e49b14950`,
`ea1cfcc4c`, then `a05e3a077`). The last cycle: 56 changes on the union range,
the same first-parent, 13 port, 43 n/a, 0 decide. **Release v1.5.1
crossed**, confirmed by an explicit tag fetch and by `packages/ai/package.json`.
The env submodule tags alongside: `env/v1.5.30` requires root `v1.5.30`.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 1.5.1
build, after first reproducing the outgoing 1.5.0 catalog byte for byte.
1,592 → **1,639 models** (+66, −19, 103 changed in place), 42 → **43
providers** (`qwen-token-plan-individual-cn`), 935,772 → 967,098 B. It drains
the catalog-only queue **8 → 0**: Claude Fable 5.2 (falling back to Opus 5),
Azure's OpenAI models keeping OpenAI's long-context price tiers, Azure
Foundry's GPT-6 models at 1,050,000 tokens, Claude Sonnet 5 without
temperature, OpenCode's Claude models with per-message effort, and the new
Qwen provider's models.

Since v1.5.29:
- **The read tool streams files** instead of loading them whole (upstream
  `3a7bb6f48`), and **grep takes its context lines the way ripgrep does**
  (`8da141c2a`), matching globs relative to its path (`6bf2ab9bb`).
- **Prompt cache warming policy** in pi-ai (`c9552c7d8`):
  `ai.EvaluateCacheWarming`, `CacheWarmingDelayMs`, `PromptCacheTTLMs`.
- **Anthropic remembers strict-tool limit rejections per session**
  (`45344bd3a`) and keeps message threads (`a758f3ae4`).
- **Windows PowerShell 5.1 reports native exit codes** (`c9dd2c530`, #8842):
  `git push 2>&1 | Select-Object -Last 3` no longer fails when git succeeded.
- Streams cut short after the reply had begun are retried (`566344046`);
  connection errors keep their underlying cause (`4c992154d`); bash reports
  the shell's own exit code when it times out after the shell exited
  (`06aa6563e`); find stops before walking once aborted (`a07f25129`).
- Model refresh can skip OAuth for catalogs served from elsewhere
  (`6382d8706`, `ai.RefreshModelsAuther`); OpenAI Responses sends
  `session-id`; `compat.promptCacheKeyMode`; the default Anthropic model is
  Claude Opus 5.5; pi-schema's TypeBox bigint and undefined; telemetry spans
  at microsecond resolution; pi-env's Stop and timeouts end remote calls at
  once while the host is down.
- `ai.PiAIVersion` and the env daemon's version are 1.5.1; Anthropic OAuth
  reports Claude Code 2.1.322. Every src capture earlier cycles asked to
  re-verify is confirmed by the 1.5.1 build.

Gate: race tests green on root and env (environment-only failures as before),
windows and linux/386 builds; difftest re-pinned to npm 1.5.1 / src
`a05e3a077`, 71 PASS / 0 KNOWN / 0 FAIL.

### v1.5.29
Upstream sync `d0fe21308 → 90b42bca6` (pi 1.5.0). 68 changes on the union
range, the same first-parent. 15 port — 11 of them added to the Scope queue
or the catalog queue — 53 n/a, 0 decide. **Release v1.5.0 crossed**,
confirmed by an explicit tag fetch and by `packages/ai/package.json`. The env
submodule tags alongside: `env/v1.5.29` requires root `v1.5.29`.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 1.5.0
build, after first reproducing the outgoing 1.4.0 catalog byte for byte.
1,599 → **1,592 models** (+50, −57, 460 changed in place) across an
unchanged 42 providers, 931,909 → 935,772 B. It drains the catalog-only
queue **7 → 0**: gpt-6.1-terra across OpenAI, Azure, Codex, Copilot,
Bedrock and the gateways; Kimi K3.1 Pro and Highspeed with K3's request
format; OpenCode's protocol-path base URLs; OpenRouter's
`~anthropic/claude-*-latest` aliases on Anthropic Messages with adaptive
thinking; gpt-5.4/5.5 without additional tools. Two newer generator deltas
wait for the next release.

This cycle:
- **Anthropic tool schemas keep root `$defs` and `definitions`** (upstream
  `4a6a58eb5`, #9557). A non-strict tool sent only `type`, `properties` and
  `required`, so a property's `$ref` pointed at nothing and Claude produced
  wrong arguments (common in MCP servers). Root keys are read by exact name,
  as pi reads them.
- **Max tokens leave room for OpenRouter's input overcount** (upstream
  `0a4fad548`, #10497). The clamp keeps `max(4096, ceil(input × 0.15))` free
  while that still leaves 32,768 output tokens, and otherwise the fixed 4096
  with output capped at 32,768. Small contexts are unchanged.
- **pi-env runs long-lived programs over plain pipes** (upstream
  `9c9ce8547`). `env.OpenProcess` starts a program through the daemon with
  piped stdin, stdout and stderr — raw bytes per stream, writes in arrival
  order, `CloseStdin`, cancel or a lost connection kills the process group —
  for programs that speak a protocol on stdio, such as MCP servers. A daemon
  that predates it reports `not_supported`. Spawning, reaping and argv
  handling are shared by exec, pty and process; on Windows the daemon's ends
  of child pipes are overlapped, so closing one cancels a blocked read or
  write. Matched against upstream's Rust daemon and TypeScript client.
- `ai.PiAIVersion` and the env daemon's version are 1.5.0. The env daemon
  oracles for darwin and linux/arm64 were derived on linux/x86_64 this cycle
  (hello's `version` and `features` only) and are flagged for re-capture.

Gate: race tests green on root and env (environment-only failures as before),
windows, darwin and linux/386 builds; difftest re-pinned to npm 1.5.0 / src
`90b42bca6`, 66 PASS / 0 KNOWN / 0 FAIL.

### v1.4.28
Upstream sync `82432219a → 9ffd27cfa` (pi 1.4.0). 47 changes on the union
range, 46 first-parent (one merge, `scripts/` noise). 22 port — 10 of them
added to the Scope queue — 25 n/a, 0 decide. **Release v1.4.0 crossed**,
confirmed by an explicit tag fetch and by `packages/ai/package.json`. The env
submodule tags alongside: `env/v1.4.28` (`8562ba2`) requires root `v1.4.28`.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 1.4.0
build, after first reproducing the outgoing 1.3.0 catalog byte for byte, and
derived a second time through the build's compat layer. 1,614 → **1,599
models** (+43, −58, 158 changed in place) across an unchanged 42 providers,
939,772 → 931,909 B. It drains the catalog-only queue **4 → 0**: MiniMax
M3.1 Flash with adaptive effort levels, Codex's gpt-5.5 and gpt-5.3 Spark
retired, models.dev's retirements, and the classifiers' image-input compat.

This cycle:
- **Client identity and attribution, now pi-ai's.** `ai.ClientIdentity`
  (on `ProviderRequestOptions`, `CreateModelsOptions`, `ai.WithClientIdentity`
  and `agent.AgentOptions`) chooses the `User-Agent` — detailed by default,
  `pi/1.4.0 (<platform>; go/<version>; <arch>)`, or `ai.UserAgentShort`, or a
  custom one — and the provider attribution headers (OpenRouter, NVIDIA,
  OpenCode). A bare `ai` request sends no attribution; the agent loop
  attributes to pi; a coding session does too while install telemetry is on
  (`PI_TELEMETRY=0` turns it off). Anthropic's OAuth branch sends Claude
  Code's identity alone. `x-opencode-session` comes from the Models layer, for
  any provider pointing at OpenCode, and Cloudflare no longer gets a
  `pi-coding-agent` user agent. pi-messages sends the identity too, and a
  caller's header in any spelling now replaces its fixed headers. Matched
  against 204 requests sent through pi's own adapters.
- **Cost.** Every computed cost records `totalFromProvider`, and OpenRouter
  requests (Chat Completions and Anthropic Messages) use the cost OpenRouter
  billed, including the upstream inference cost on BYOK.
- **Retries.** A status code inside a request id or byte count no longer makes
  an error retryable; a proxy-relayed Codex "stream disconnected before
  completion" does.
- **Anthropic.** A system update is held past an assistant reply that is
  dropped, so it never lands before a user message (Claude rejected those);
  managed-effort models send a fixed `low` top-level effort, which effort caps
  accept.
- **Smaller.** pi-messages carries the backend's `responseModel`; device-code
  login events carry pi's browser and clipboard hints; on macOS a shell's
  process group is stopped before it is killed, so `a; b` cannot start `b`
  during cancellation; the env daemon reports pi-env 1.4.0.

### v1.3.27
Upstream sync `5806068c2 → d2e7d8b7c` (pi 1.3.0). 338 changes on the union
range, all first-parent (no merges). 202 port — 129 of them added to the Scope
queue, 14 catalog-only — 136 n/a, 0 decide. **Eight releases crossed** (v1.0.0,
v1.0.1, v1.0.2, v1.0.3, v1.0.4, v1.1.0, v1.2.0, v1.3.0), confirmed by an
explicit tag fetch and by `packages/ai/package.json`; by the owner's ruling the
intermediate releases were skipped, the catalog was regenerated once, from
1.3.0, and this is the one release for all eight. It is also the first release
of the `env` submodule: `env/v1.3.27` (`16d23af`) requires
root `v1.3.27`.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 1.3.0
build, after first reproducing the outgoing 0.99.2 catalog byte for byte, and
derived a second time through the build's compat layer. 1,529 → **1,614 models**
(+140, −55, 366 changed in place) across an unchanged 42 providers, 867,163 →
939,772 B. Provider `azure-openai-responses` is now `azure` (44 models
re-keyed). It drains the catalog-only queue **20 → 1**: among them Claude Haiku
5.5, Kimi Coding on Chat Completions, OpenCode's inference endpoints, GPT-6's
mid-conversation effort, Xiaomi MiMo's on/off thinking, Codex GPT-6.1 Sol at
500K context, and `off` thinking on Claude Opus 5 and Haiku 5.5. New defaults:
NVIDIA's Nemotron 3.5 Super VL and Xiaomi's MiMo v2.6 Pro.

This cycle:
- **pi-env, ported whole.** `github.com/sky-valley/pi/env` mirrors
  `@earendil-works/pi-env`: `ConnectSSH` checks the host key, detects the
  remote platform, deploys the daemon by SHA-256 and returns a
  `RemoteExecutionEnv` for files, commands, terminals and watches. The daemon,
  Rust upstream, is ported to Go and its builds for eight platforms ship inside
  the module, so neither end needs Node or Rust. Upstream's own test suite
  passes against the Go daemon as it does against the Rust one, on macOS and
  Linux, and the daemon's replies in its oracle scenarios match the Rust
  daemon's byte for byte.
- **Following upstream's deletions.** pi removed its experimental server stack
  with the client, protocol and server packages, chord's service runtime, and
  pi-agent-core's harness. Their Go mirrors are gone, and a compaction entry's
  `retainedTail` no longer changes how a session's context is rebuilt, as in pi
  1.3.0.
- **Providers.** Azure Chat Completions deployments, with the base URL and
  deployment names from the environment; Gemini 4 and later send
  `thinkingLevel`; GPT-6 keeps its prompt cache when the thinking level
  changes; sampling parameters per thinking level; a completions chunk's
  reasoning comes before its content; whitespace-only tool output counts as
  empty; a replayed Responses item id must match its item type.
- **Anthropic.** Mid-conversation tools are defined inline (SDK 0.129.0's
  `inline-tools` beta); requests fall back to non-strict tools when Anthropic's
  strict-tool limits are hit; error tool results keep their images, sent after
  the tool results; `off` on Claude Opus 5 and Haiku 5.5 sends disabled
  thinking; another model's thinking is dropped rather than sent as text; HTTP
  errors read as the SDK's message.
- **Tool calls.** Malformed final arguments fail validation with an
  `argumentsError` that shows the model what it sent, and assistant responses
  and tool executions record their `durationMs`.
- **Telemetry.** `Models` requests report pi's `pi.ai.request` and
  `pi.ai.poll` spans, events and metrics, recorded before the consumer sees
  each event and the result; the telemetry package gains propagation, span
  links, metrics and the schema data, and a chord context carries its
  telemetry parent. `telemetry/telemetrytest` is pi's adapter conformance
  suite, for any adapter's own tests, and checks the Go-only contract that an
  adapter is safe for concurrent use.
- **Coding.** `ToolNames` takes `*` patterns and `+name`/`-name` modifiers;
  model references resolve through one provider-selection policy; hidden tools
  stay out of the prompt; the read and bash output schemas follow pi; tool
  output files are private and created exclusively; compaction summaries leave
  out thinking, set no output limit and, by default, retry as pi does; a
  worktree's symlinked AGENTS.md is loaded; read tells a non-vision model its
  image was left out.
- **Retries and auth.** Retry patterns from eight upstream commits (capacity,
  server busy, gateway and node-fetch failures); a started OAuth refresh
  survives its caller's cancellation; request context is estimated at 3.5
  characters per token; OpenRouter's catalog is personalised to the key; the
  Cloudflare AI binding is a plain binding fetch.
- **Cloudflare and the compat layer.** Workers AI and AI Gateway resolve auth
  as pi does: the key, the account id and, for the gateway, the gateway id are
  all required, from the stored credential or the environment, and the
  endpoint placeholders fill from the request's env. `ai.Stream` sends a
  built-in model through its built-in provider, as pi's compat layer does, and
  an unkeyed Cloudflare model through the built-in `Models`, where it is
  traced. The anthropic and openai adapters refuse a request their SDK could
  not authenticate, built-in providers' api-key auth carries pi's display
  names, and the model registry lists in registration order, keeping a model
  added through `ai.RegisterModel` instead of overwriting it with the catalog.
- **chord.** An append to a long array is planned and applied without walking
  the array or copying it twice.

Queued for later slices: the durable runtime (57 deltas, row 8), the chord2
host runtime (new row 27), codemode (14), MCP (10), and the agent
`streamProxy` (new row 26). Rows 7, 11 and 14 closed with their upstream
sources.

**Breaking:** `coding.NewSession` returns `(*Session, error)` (an invalid tool
list is an error, as in pi). `ProviderRequestOptions.TelemetryContext` is
`Telemetry` and takes a `telemetry.Span`; a telemetry adapter implements
`Metrics()`, `Propagation()` and `Span.AddLink`, and `telemetry.NoopContext` is
a span. `ai.AssistantMessageEventStream` is a struct, no longer an alias, and
`providers.FauxAssistantMessage` takes options. `coding.DefaultCompactionSettings`
is a function that returns each caller its own settings, with pi's retry
defaults. `providers.RegisterBuiltins` no longer replaces an api a host
registered first, `ai.BuiltinModels` streams through the built-in
implementations whatever the registry holds, and `ai.GetApiProviders` returns
registration order instead of sorted. The `protocol`, `client` and
`server` packages, `coding`'s remote session and transcript, chord's service
API (`DefineService`, the service wire and value types) and the AI Gateway
binding shim are removed, following upstream.
`coding.SessionOptions.APIKey` is removed and `Session.SetModel(model)` takes
no key, as pi's `createAgentSession` and `setModel` take none: a session's
requests resolve their auth themselves, through `SessionOptions.Models` — now
the session's model runtime, which streams its turns, compaction and branch
summaries — or, without it, from the environment through compat. To give a
session a key, set it on a `coding.RuntimeCredentials` (pi's
`ModelRuntime.setRuntimeApiKey`) and pass
`ai.BuiltinModels(&ai.CreateModelsOptions{Credentials: credentials})` as
`Models`. `ai.BuiltinModels()` is `ai.BuiltinModels(options
*ai.CreateModelsOptions)`, as pi's `builtinModels(options?)`; pass nil for the
old collection. `ai.RegisterBuiltInApiProviders()` with no arguments records
the registry anew, as pi's does.

Differential harness: re-pinned to 1.3.0 and `d2e7d8b7c`, 66/66 PASS, all
against the published build; `anthropic-native-tool-changes`, red against
0.99.2 since the inline-tools beta landed, passes.

### v0.99.26
Upstream sync `3dd803d7e → 5806068c2` (pi 0.99.2). 50 changes on the union
range, 45 first-parent (merge `8f89293a2` carries the async-SQLite PR). 30
port — 26 of them added to the Scope queue — 20 n/a, 0 decide. **One release
crossed** (v0.99.2), confirmed by an explicit tag fetch and by
`packages/ai/package.json`.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 0.99.2
build, after first reproducing the outgoing 0.99.1 catalog byte for byte.
1,523 → **1,529 models** (+6, −0) across an unchanged 42 providers, 862,603 →
867,163 B: Claude Sonnet 5.5 and GPT-6.1 Sol on Bedrock, GPT-6.1 Sol on GitHub
Copilot (on Responses) and OpenCode, DeepSeek V4.1 Flash Fast on Baseten;
prices and limits moved for 24 more. No thinking-level, compat or api change.

This cycle:
- **Anthropic workload identity federation.** With
  `ANTHROPIC_FEDERATION_RULE_ID`, `ANTHROPIC_ORGANIZATION_ID` and
  `ANTHROPIC_IDENTITY_TOKEN_FILE` set (and no key), the anthropic provider
  exchanges the identity token for a short-lived access token exactly as
  Anthropic's SDK 0.124.0 does, shares it across requests, refreshes it
  before it expires and drops it on a 401. Keys and `ANTHROPIC_AUTH_TOKEN`
  keep precedence; `ANTHROPIC_SERVICE_ACCOUNT_ID` and
  `ANTHROPIC_WORKSPACE_ID` ride along when set.
- **Bounded tools no longer break Anthropic strict mode.** A strict-prefer
  tool whose schema uses a keyword Anthropic's strict mode rejects (`minimum`,
  `maximum`, `maxItems`, `uniqueItems`, an unlisted `format`, …) is sent
  non-strict instead of failing the whole request; a strict-require tool
  fails naming the keyword.
- **An unreadable Retry-After backs off.** A `Retry-After` or
  `retry-after-ms` that is not a finite delay falls back to the exponential
  backoff instead of retrying at once or failing fast.
- **Tool schemas as pi sends them.** A schema serializes in TypeBox's key
  order (a decoded one in its own), and keyword values its typed fields
  cannot hold are kept rather than dropped. Every built-in tool schema now
  matches pi's byte for byte — which also fixed read/ls/find/grep declaring
  their numeric parameters `integer` since the port began; pi's are `number`.
- **The CLI starts without an API key** when the provider is configured
  another way (`ANTHROPIC_AUTH_TOKEN`, federation), gating on the provider's
  auth check as pi does.

Queued for later slices: MCP (10 deltas, row 21), the durable harness
(Packages 19–23 and async SQLite storage, row 8), codemode, tool
orchestration, the remote catalog, virtual models, and Anthropic's headless
copy-code login (row 1).

Differential harness: re-pinned to 0.99.2 and `5806068c2` at **66 PASS / 0
KNOWN / 0 FAIL, all 66 against the published build**, with a new scenario for
the Anthropic strict-keyword fallback.

### v0.99.25
Upstream sync `4259686d9 → 3dd803d7e` (pi 0.99.1). 37 changes on the union
range, equal to first-parent (no merges). 15 port, 22 n/a, 0 decide. **Two
releases crossed** (v0.99.0 and v0.99.1), confirmed by an explicit tag fetch
and by `packages/ai/package.json`. First tag since `v0.87.24`, so it also
publishes the 09-24 → 09-29 cycles (pins `8676a0dcd`, `49681e1b7`,
`2b0a123de`, `6f7551516`, `4259686d9`), which crossed no release.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 0.99.1
build, after first reproducing the outgoing 0.87.1 catalog byte for byte.
41 → **42 providers** (`typesafe`, which serves only classifiers), 1,495 →
**1,523 models** (+59, −31), 823,821 → 862,603 B. Every entry is now typed
(`"type":"chat"`). It drains the catalog-only queue **9 → 0**: Claude Sonnet
5.5, GPT-6.1 Sol (off is not a level: OpenAI rejects effort "none"), and
OpenCode's qwen3.8-flash replaying empty thinking signatures.

This cycle:
- **Sign in with ChatGPT requests.** A request to OpenAI itself with a
  credential that is not an `sk-` key leaves out the fields token sharing
  rejects (`max_output_tokens`, `temperature`, the prompt-cache retention
  settings). A usage-limit failure points at the ChatGPT usage page, and it
  is not retried; the two temporary sign-in errors are. `Models.Login` passes
  app options (`LoginOptions`, a device ID) to a provider's OAuth flow. The
  sign-in flow itself waits on Scope queue row 1.
- **Scripts get the whole bash output.** A shell tool's structured result
  holds up to 1 MiB of output, not the model's 2000-line/50 KB view. Longer
  output keeps its first and last 512 KiB around an omission marker, with
  `truncated` and `full_output_path`.
- **Shell output decoded as pi decodes it.** A leading byte-order mark is
  dropped, invalid bytes show as U+FFFD per malformed sequence, and the
  display limits count the decoded text. Before, the port kept raw bytes.
- **A full output that cannot be saved fails the call**, with the cause and
  how to fix it, rather than handing a script cut-off output marked
  complete. pi can crash or hang there instead (D90).
- **GPT-6.1 Sol is the Codex default.**

From the untagged cycles:
- **Provider stream events.** `StreamOptions.OnProviderStreamEvent` sees each
  raw provider event, in order, before pi normalizes it (anthropic,
  pi-messages, openai completions and responses, google), and the session
  forwards them to observers. Porting it brought each adapter's stream
  reading, error text and aborts in line with pi's SDKs.
- **OpenAI SDK 7.19.0.** Stream reading, error bodies, header-name checks and
  the 300 s headers timeout follow the SDK version pi now ships.
- **Structured tool results.** Tools return structured content and error
  results. `agent.RunToolCall` runs a tool call through the agent's hooks,
  and nested calls are recorded on the result, the groundwork for codemode.
- **Model types.** `ai.Model.Type`, and `Models` accessors across chat, image
  and classifier models; sessions refuse a non-chat model.
- **Pricing and defaults.** 1-hour cache writes reported mid-stream are
  priced, OpenAI's "fast" tier is priced like priority, and Kimi K3 is the
  default on Fireworks, OpenCode Go and Together. A direct `Stream` call
  applies the model's sampling defaults too.
- **Sessions** are written to disk at the first user message, as pi writes
  them.
- **chord** takes pi's immutable delta tracker and the reset subscription
  update.

**Breaking:** `ai.Models` gains the all-model accessors (`GetAllModels`,
`GetModelsOfType`, `GetModelOfType`, `GetAllAvailable`, `GetAvailableOfType`),
and its `Login` takes a trailing `*LoginOptions`, as `OAuthAuth.Login` does
(pass nil). `ai.MergeSamplingParams` is gone; the adapters merge sampling
params themselves. `chord/delta.Track` returns the tracker without an error,
and `ValueError` is an alias of the JSON value error.

Differential harness: re-pinned to 0.99.1 and `3dd803d7e` at **65 PASS / 0
KNOWN / 0 FAIL, all 65 against the published build**. The two `src`
scenarios flipped to `dist`, two sign-in scenarios were added, and the
OpenAI-endpoint scenarios use `sk-` keys so they keep covering the fields a
sign-in token drops.

### v0.87.24
Upstream sync `95fbc0499 → b313731b8` (pi 0.87.1). 21 changes on the union
range, 19 first-parent — upstream's `durable` branch now carries the
first-parent line, so triage ran on the union. 11 port, 10 n/a, 0 decide.
**One release crossed** (v0.87.1), confirmed by an explicit tag fetch and by
`packages/ai/package.json`.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 0.87.1
build, after first reproducing the outgoing 0.87.0 catalog byte for byte. 41
providers (unchanged), 1,445 → **1,495 models** (+62, −12, 35 changed),
791,953 → 823,821 B. It drains the catalog-only queue **1 → 0**: Claude Opus
5.5 (Anthropic and Copilot, effort up to `max`), GPT-6 Sol and Luna (OpenAI
and Copilot; reasoning off sends `none`), and Grok 4.7 with its long-context
price tiers, now the xai default.

Behaviour:
- **Compaction prompts.** The split-turn summary request uses pi's new
  checkpoint wording and `# Conversation` / `# Instructions` framing, which
  upstream adopted to stop model refusals, and the summarization system
  prompt says "AI assistant", as pi's has since v0.79.0. An empty summary is
  kept and an aborted one discarded, as in pi.
- **`/new` and resume.** `Session.Reset` and `LoadHistory` kept the old
  compaction, so the first request after `/new` sent the previous
  conversation's summary and dropped the new prompt. Resuming a session file
  now resumes its compaction (`Session.LoadBranch`): the next compaction
  updates the stored summary instead of re-summarizing it as a user turn, and
  usage recorded before a compaction no longer triggers another one.
- **Costs match pi to the last bit on arm64.** Go fused multiply-adds in
  `ai.CalculateCost` and Responses service-tier pricing, so about 1 in 6
  computed costs differed from pi's in the final digit.
- **Anthropic** reports Claude Code 2.1.280.
- **`chord/delta` gets pi's immutable tracker.** `Track` returns a `Tracker`;
  `BeginChange` hands out a `Draft`, `Prepare` yields the ops, `Adopt`
  commits them (`PrepareReplace` for whole values). `DiffRevisions` and
  `Overlap` are exported, and the package builds on 32-bit.

**Breaking:** upstream deleted chord's mutable tracker, so `chord/delta`'s
`Track(root, opts...)`, `State`, `Flush`/`Rebase`/`Discard`/`Dirty` and
`WithMaxOverlapScan` are gone. Use `Track(initial)` →
`BeginChange()` → `Change.Prepare()` → `Tracker.Adopt()`. `Index` and `PathID`
are now `int64`.

Queued: `packages/durable` and the pico3 half of the tracker change (entry 8),
chord's replicated-state services (entry 11), and pi's three-point compaction
trigger timing (entry 12). difftest re-pinned to 0.87.1 / b313731b8: **60
PASS / 0 KNOWN / 0 FAIL**, all 60 against the published build.

### v0.87.23
Upstream sync `8bfef4de8 → 95fbc0499` (pi 0.87.0). 17 changes; the union and
first-parent ranges agree. 7 port, 10 n/a, 0 decide. **One release crossed**
(v0.87.0), confirmed by an explicit tag fetch and by `packages/ai/package.json`.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 0.87.0
build, after first reproducing the outgoing 0.86.1 catalog byte for byte. 41
providers (unchanged), 1,443 → **1,445 models** (+4 — three Grok 4.7 routes and
Hy4-preview — −2, 1,270 changed), 667,778 → 791,953 B. It drains the
catalog-only queue **2 → 0**: every one of the 960 vision models now carries
its image input limits (at exactly the resize profile the port already used,
so no resize decision moves), and strict tool support is stamped explicitly on
the 620 capable openai-completions models.

Behaviour:
- **Strict tool support is opt-in.** openai-completions no longer assumes an
  OpenAI-compatible endpoint accepts `strict` on tools; the catalog opts
  capable models in. Measured per model, **no catalog model's request
  changes** — only hand-built models without the compat key stop sending it.
- **Agent loop hooks.** `FinishTurn` runs after the assistant message and tool
  results, before `turn_end`, and can end the run or ask for exactly one more
  request; `PrepareRequest` runs before every provider request and can swap
  the context, model or thinking level; `PeekQueuedMessages` previews the next
  queued batch. `ShouldStopAfterTurn` is gone, as upstream removed it.
- **Session files honour `context_edit`.** An append-only edit can omit or
  replace an earlier message in future model context without touching raw
  history; retain-none compaction and the newest-compaction-only rule match
  pi. `SessionTree.BuildProjection` exposes each message's source entry.
- **Tool-call text is JSON.stringify's.** Replayed tool-call arguments on
  openai-completions and Responses, the compaction summary prompt, and token
  estimates used to carry Go's `\u0026`-style escapes for `&`, `<` and `>` —
  so `make && ./run` reached the model's history escaped, and tool schemas
  over-counted tokens. Fixed across the board.
- **Smaller fixes:** text files starting with "GIF" read as text, not images;
  image-only user messages on openai-completions drop the empty text part some
  providers reject; `chord/delta` gains the `m` (permute) op.

**Breaking:** `agent.AgentOptions.ShouldStopAfterTurn` /
`AgentLoopConfig.ShouldStopAfterTurn` are removed and `ShouldStopAfterTurnContext`
is renamed `AgentTurnContext`. Use `FinishTurn` returning `agent.TurnEnd` (skip
error/aborted turns to keep the old normal-response-only behaviour).

Queued: the SessionManager/AgentSession half of the context-boundary work
(entry 12), chord's transactional replicated state (entry 11), and the Grok 4.7
default, which waits for the model to reach the catalog. difftest re-pinned to
0.87.0 / 95fbc0499: **60 PASS / 0 KNOWN / 0 FAIL**.

### v0.86.22
Upstream sync `590144609 → f5c946480` (pi 0.86.1). 46 changes in the union
range — first-parent shows 41 and hides five real mainline commits that arrive
as merge second parents, one of them a change this release ports. 10 port,
8 port-but-queued, 1 port-but-catalog, 27 n/a, 0 decide. **Two release tags
crossed** (v0.86.0 and v0.86.1). Neither showed up in `git tag --contains` until
the tags were fetched explicitly — the sync fetches `origin main`, which does not
bring them — so the version in `packages/ai/package.json` at each sha is what
confirmed them.

Catalog: regenerated by executing `JSON.stringify(MODELS)` against the 0.86.1
build, after first proving the method by reproducing the outgoing 0.85.1
catalog byte for byte. 39 → **41 providers** (Meta and Radius), 1,354 →
**1,443 models** (+145, −56, 767 changed), 592,846 → 667,778 B. It drains the
catalog-only queue **10 → 1**; every queued row landed as predicted, measured
per row — mid-conversation system-message support on 63 models, session
affinity on OpenRouter and Baseten, `allowEmptySignature` on Vercel AI Gateway
and Fireworks, 57 re-derived thinking maps, the DeepSeek Flash collapse, and
`github-copilot/gpt-6-astra` moving onto the Responses API.

Behaviour:
- **`--continue` reopens the session you last wrote to.** It used to rank
  sessions by the header timestamp, which is written once at creation, so a
  session made minutes ago outranked one resumed and worked in all morning.
  `LatestSession` now mirrors pi's `findMostRecentSession`: file mtime, lazy
  header reads. Tied session listings also come back in pi's order.
- **Images are resized to the model's own profile** as they enter the
  transcript — at the read tool, on tool results, and (new) on images passed to
  `Session.Run`, whose conversion and resize notes now reach the user text
  instead of being dropped. `Model.InputLimits` carries the profile; no model
  sets one until the next regen, which will stamp the port's own historical
  2000px / 4.5 MiB defaults onto every vision model.
- **Compaction no longer stalls** when the trailing tool results alone exceed
  the keep budget: the cut falls back to the assistant call that produced them
  instead of keeping everything.
- **Cerebras** is no longer sent `strict` on tools, which it rejects.
- **Meta** joins the providers with `META_API_KEY`; its Muse subscription
  sign-in is queued with the rest of OAuth acquisition.
- `Model.PromptCache` carries prompt-cache lifetimes (14 Anthropic models); the
  cache warmer that consumes them is queued.
- **Base64 decoding matches Node**: stop at the first `=`. Concatenated,
  separately padded chunks used to decode to all of them — or, worse, to bytes
  from neither.
- **The image scale note rounds like JS.** "Multiply coordinates by N" rounded
  exact ties to even where `toFixed` rounds them up, so a 2250px image read 1.12
  instead of pi's 1.13 — about 20px off across a 2000px screenshot.
- `LatestSession("", dir)` applies no cwd filter, as pi's
  `findMostRecentSession` doesn't for an empty cwd (SDK callers only).
- **API break (sanctioned, mirrors pi's `resizeImage`)**:
  `coding.ResizeImageDecision` takes a `*ai.ModelImageResizeOptions`.

Verification: every behaviour change observed red for a behavioural reason
first; all 12 commits green on their own. Three review gates found 9 issues, 3
of them filed by two gates, and every one reproduced before it was fixed. The
one worth knowing about: the new image-resize getter read the session's model
without the lock `SetModel` needs, a data race for any embedder that switches
models mid-turn — fixed before release, with a `-race` test. One finding is
recorded rather than fixed (K20: under a narrowed `maxBytes`, resize dimensions
differ from pi's because Go's encoders and Photon's differ in output size; not
live until a provider narrows it). Two carried oracles came due and were
re-captured from the build — the Responses HTTP-error table (now an oracle for
provider labels across all 35 rows) and the Anthropic response-model capture,
whose behavioural entries came back byte for byte. Differential harness
re-pinned to 0.86.1 / `f5c946480` at **58 PASS / 0 KNOWN / 0 FAIL** — after
fixing the harness itself, which had been feeding the new build a context shape
it no longer accepts and turned 46 scenarios red in one bump.

### v0.85.21
Upstream sync `744a94d7d → 9767ba275` (pi 0.85.1). 19 first-parent changes, no
merge-smuggled commits: 3 ports, 2 port-but-catalog (the release commits), 1
port-but-queued, 13 n/a, 0 decide. **Two release tags crossed** (v0.85.0 and
v0.85.1), so the catalog was regenerated by executing `JSON.stringify(MODELS)`
against `dist/models.generated.js` on both npm builds rather than by reading
git, and endpoint-pinned at both ends — the outgoing catalog is byte-identical
to a fresh 0.84.4 derivation and the incoming one to a fresh 0.85.1 derivation,
so the committed diff is provably the upstream release diff. It drains the
catalog-only queue 7→0 (all seven queued deltas plus this cycle's `gpt-6-astra`
generator half are ancestors of the v0.85.1 tag). All four recorded regen
tripwires were checked: `allowedFallbackModels` entries still carry `provider`
so billing is unaffected, `4e69b0c28`'s OpenRouter reroute is live (15
`anthropic/*` models on `anthropic-messages`, `:batch` correctly excluded), 21
surviving models changed `thinkingLevelMap`, and `grok-build-0.1` is gone.

Behaviour: **strict sampling is now the default for built-in tools.** Upstream
deleted `PREFER_STRICT_TOOL_SAMPLING` and the `PI_EXPERIMENTAL` gate that fed
it, so read, bash, powershell, edit and write carry
`constrainedSampling: {json_schema, prefer}` on every request rather than only
under an opt-in env var; grep, find and ls stay unconstrained. This changes the
tool definitions every request carries, not just experimental ones.
`AreExperimentalFeaturesEnabled` survives as published SDK surface even though
its only port-side consumer went with the gate.

Also: GPT-5.6+ models (anything with `supportsExplicitPromptCacheMode`) now own
long prompt-cache retention through `prompt_cache_options: {ttl: "30m"}` and
must **not** also send `prompt_cache_retention: "24h"`, which stays the older
models' spelling — the port had been emitting both. And
`defaultModelPerProvider["radius"]` moves `auto`→`balanced`, the split-by-hunk
site the ledger flags as having caused a missed port twice; it fired correctly
this time.

One **pre-existing** parity bug was found by the cycle's own review and fixed
rather than deferred: `validThinkingLevels` carried six of pi's seven
`VALID_THINKING_LEVELS`, missing `max`. The port had taken the ai-side half of
upstream `fbdd46389` and missed the resolver-side list, so
`--model anthropic/claude-opus-4-8:max` did not parse `:max` as a thinking
suffix — it resolved to a synthesized custom model whose id was literally
`claude-opus-4-8:max`, with a spurious "not found for provider" warning. The
covering test looped over six levels where upstream loops over seven, so it
pinned the omission instead of catching it; and because it only walked the
custom-id path — where a missing level is indistinguishable from a real custom
id — it could not have caught this at all. Both were fixed.

**Breaking change.** `coding.GetExperimentalToolSampling()` is **removed**. It
returned the strict-sampling config only when `PI_EXPERIMENTAL=1` and nil
otherwise; upstream deleted both it and the constant behind it, and the mirror
ruling is that upstream deletes, we delete — no shim, no deprecation window.
Migration: if you called it to mirror the gate, drop the call, because the
built-in tools now carry that config unconditionally. If you wanted the value
itself, construct it — `&ai.ConstrainedSamplingConfig{Type:
ai.ConstrainedSamplingJSONSchema, Strict: ai.ConstrainedSamplingPrefer}`.
`AreExperimentalFeaturesEnabled()` is unaffected and still exported.

Nothing else left the public surface. `protocol.ValidationError` and
`protocol.Validator` moved to `internal/jsonstrict` during the 2026-09-03
layering work but remain as type aliases with the same shape, so
`&protocol.ValidationError{Msg: …}` and `protocol.Validator` still compile —
verified against this tag, not assumed.

**This tag rolls up more than its own cycle.** It is the first release since
`v0.84.20` (2026-08-29), and no tag was cut on 2026-09-01, 09-02, 09-03 or 09-04
because none of those cycles crossed an npm bump. So `v0.85.21` also publishes
25 commits of earlier work: the `chord` delta + core layers and protocol v8
envelopes (both additive, beside v1), the Phase 0 parity ports, per-key compat
key resolution, the `supportsMaxOutputTokens` gate, the preflight-abort fix, and
the three answered dependency consults (Bedrock, Codex, session-backends) with
their mechanically-enforced dependency policy test. Those are described in
`UPSTREAM.md` and in their own commits; this entry covers the 09-07 cycle.

The differential harness is **51/51 `dist`-backed for the first time since the
0.84.2 era**: 0.85.1 shipped both surfaces that had been holding 14 scenarios on
TypeScript source — `supportsMaxOutputTokens` and `4e69b0c28`'s beta-namespace
migration, which moves `betas` out of the header — so every scenario is once
again checked against the published build. 51 PASS / 0 KNOWN / 0 FAIL with an
empty known-divergence baseline. This also closes the Anthropic `betas`/URL
caveat the pin has carried since 2026-09-04.

### v0.84.20
Upstream sync `56f3f33a9 → 853a80d26` (pi 0.84.4). 7 first-parent changes, no
merges: 2 ports, 2 port-but-queued, 3 n/a, 0 decide. **Release v0.84.4
crossed**, so the catalog was regenerated from the integrity-verified build —
558,804→563,988 B, 1312→1290 models across an unchanged 39 providers (+57/−79,
227 changed) — with the decision made by executing `JSON.stringify(MODELS)`
against both builds rather than by reading git, and endpoint-pinned at both ends
so the ported diff is exactly the upstream release diff. Both review gates
re-derived it independently. The regen drains the entire three-item generator
queue that had accumulated since 0.84.3, and the queue does not reopen — no
generator delta landed this cycle. There is **no schema drift at any level**,
and `compat.allowedFallbackModels` keeps its two anthropic entries and their
chains, so the refusal-fallback path is unaffected.

Behaviour: **the agent loop prepares each turn immediately before its request**
(upstream #8782) instead of right after the previous turn ended. Three
consequences reach the public API. `ShouldStopAfterTurn` now runs first, on the
context of the turn that just completed. `PrepareNextTurn` runs only when
another turn will actually happen, so it no longer fires after a final or
terminating turn — if you were doing end-of-run work there, move it to
`agent_end` handling. And because preparation can be long-running, steering
queued while it ran is picked up before the turn starts, so a message typed
during compaction reaches the turn it was typed for rather than the one after.
Both hooks gained doc comments recording the new ordering; upstream filed the
same change under Breaking Changes.

The coding-agent half of that upstream fix needed no port: the port drives auto
compaction through a per-request `TransformContext` hook, which already fired
before every provider request including post-tool ones — the property upstream
was adding. One residual is recorded as a deliberate divergence in
`UPSTREAM.md`: because the port compacts inside the request rather than in
`prepareNextTurn`, steering typed *during* compaction lands one turn later than
in pi, costing one extra provider round-trip. It is a tripwire on the
compaction-placement ruling, not a defect.

Two upstream changes are in scope but have no Go base yet and were queued rather
than ported: a Mistral tool-call chunk-merging fix (Scope queue entry 6) and an
image-model catalog refresh (entry 3).

### v0.84.19
Upstream sync `4af9d21d3 → a79b37334` (pi 0.84.3). 22 first-parent changes,
no merges: 6 ports, 3 port-but-catalog-only, 13 n/a, 0 decide. **Release
v0.84.3 crossed**, so the catalog was regenerated from the integrity-verified
build — 536,642→558,804 B, 1267→1312 models across an unchanged 39 providers
(+81/−36, 88 changed) — with the decision made by executing
`JSON.stringify(MODELS)` against both builds rather than by reading git, and
endpoint-pinned at both ends so the ported diff is exactly the upstream
release diff. The regen drains the entire eight-item generator queue that had
accumulated since 0.84.2, and the queue reopens at three for the next one.

The regen also **activates a feature that had shipped dormant**: the catalog
now carries `compat.allowedFallbackModels` for two anthropic models (0→2),
so the server-side refusal-fallback path ported back in `a20597b` — until now
exercised only by tests that built their own compat — is live against real
catalog data for the first time.

Behaviour: **PowerShell becomes a built-in tool** (upstream #8512), built on
the same shared shell-tool factory bash now uses. It is opt-in: `ToolNames`
gains it, the default active set does not, so the default system prompt is
byte-unchanged. What does move on the wire is bash's own `command` parameter
description, now "Shell command to execute". OpenRouter streams
`reasoning_details` as deltas, and consecutive text/summary deltas now
concatenate into one logical entry instead of piling up as separate ones — a
session-format and request-body change that turns on JS's `??=` versus `||=`
distinction, where an index of 0 survives but an empty format string does not.
`tool_choice` is no longer sent on requests that carry no tools. A compaction
summary that stopped on `length` is now rejected rather than installed as a
checkpoint, so a truncated summary can no longer become permanent. And
`DetectSupportedImageMimeTypeFromFile` joins the public Go API, matching what
pi publishes — and only that, the buffer variant deliberately staying internal.

Milestone: the differential harness is **fully dist-backed again**. All 27
`src` scenarios flipped to `dist` once 0.84.3 shipped the surface they cover,
and two new `src` scenarios were added for this cycle's own `tool_choice`
change — 49 PASS / 0 KNOWN / 0 FAIL, with the new pair proven load-bearing by
watching it fail against the pre-fix published build.

### v0.84.18
Upstream sync `f3c406a9b → 086c32e74` (pi 0.84.2). 14 first-parent changes:
4 ports (one a verified no-op), 10 n/a, 0 decide. **Release v0.84.2 crossed**,
so the catalog was regenerated from the integrity-verified build — 536,642 B,
1220→1267 models (+71/−24) — and independently re-derived byte-identical by
the parity reviewer. The regen drains the whole four-item generator queue that
had accumulated since 0.84.1: DeepSeek now gets `max_tokens` from catalog data,
34 cloudflare-ai-gateway models carry `supportsStrictMode`, deepseek-v4-flash
maps the `low` thinking level, and the static `KimiCLI/1.5` headers are gone
(the runtime UA override ported last cycle now merely re-asserts the catalog).

Behaviour: upstream `5093641a5` — a Gemini turn that hits MAX_TOKENS while
carrying a tool call now keeps its `length` stop instead of being reported as
`toolUse` (the override applies only to plain STOP finishes). And `e429d90b8`
re-points the Z.AI Coding Plan defaults to glm-5.3 — glm-5.1 had left the zai
catalogs at 0.84.1, so the defaults dangled for a whole release; the newly
ported guard test (every catalog provider's default must resolve) makes that
class of orphan impossible to reintroduce silently.

Milestone: with 0.84.2 shipping every wire-relevant behaviour the port
carries, all 15 remaining `backend: "src"` harness scenarios flipped to
`"dist"` — the entire 21-scenario suite now compares against the published
build, the strongest ground truth, with an empty known-divergence baseline:
21/21 PASS.

Gates: parity **4/4 FAITHFUL**, go-review **SHIP** (4 LOW applied). Full
`-race` suite green.

### v0.84.17
Upstream sync `9859eaa26 → e0900a6ea` (pi 0.84.1). 51 first-parent changes:
9 ports, 41 n/a, 1 decide (resolved). **Two release tags crossed**, so the
catalog was regenerated for the first time since 0.83.0 — 511,913 B, derived by
executing the integrity-verified build and endpoint-pinned at both ends. Its
only schema drift is two compat keys that Go already consumed, so the regen
mostly *activated* the Baseten support ported in an earlier cycle (17 models,
`chat_template_args` + `stream_options.include_usage` now live).

The headline behaviour change is upstream `6189e53b3`: `SessionSummary` is
replaced by `SessionMetadata`, dropping every live field from server snapshots
and list results. Because `attached` was per-connection, the server now builds
one snapshot and broadcasts it to every peer, and the client can no longer
rebuild attachments from a snapshot. The wire byte-goldens moved and were
re-derived by executing upstream's own codec at the new sha — proved
non-circular against the previous pin, with exactly three vectors changing.

Also: `Agent.Reset()` and `coding.Session.Reset()` return an error and refuse
while a run is active (sanctioned API break); `beforeToolCall` can return
`terminate` alongside `block`; a new `telemetry.InMemoryContext` reference
recorder; the Qwen Token Plan Individual provider; and the PI_* environment
guideline softened, moving the system-prompt golden.

Gates: parity **FAITHFUL**, go-review **SHIP WITH NITS**, all findings applied.
Differential harness 13/13 against the 0.84.1 build, now including a permanent
catalog-backed baseten scenario. `go test -race ./...` green.

**Scope note:** the owner reopened the agent-harness boundary this cycle
(ruling (c)). `packages/agent/src/harness/**` and `packages/session-backends/**`
are in scope as of this release but are **not ported** — ~12.4k lines tracked
as an explicit deferral in UPSTREAM.md. This tag does not imply harness parity.

### v0.83.16

- **Tagged commit**: `13088d2`
- **Upstream pin**: `c13ffe18` (delta `cced6a21..c13ffe18`, 17 first-parent changes — 3 ports, 13 n/a, 0 decides)
- **npm catalog**: `@earendil-works/pi-ai` 0.83.0 / `pi-coding-agent` 0.83.0
- **Release crossed**: v0.83.0 (`845d6ff1`). Unlike the last four cycles the
  catalog **did** move: 456,576 → 477,229 B, 1116 → 1153 models (+64/−27/91
  changed), no schema drift.

Headline is the **Qwen token-plan thinking controls** (upstream `4c1a0b92`),
which is really two halves that only work together. The code half emits
`reasoning_effort` on the qwen branch when the model supports it, mapped through
`model.thinkingLevelMap`; the data half — the generator rewrite — ships only in
the 0.83.0 build. The subtle part is that pi uses **`??`** here, not the zai
branch's `=== undefined`: a *present-null* map entry is nullish, so it falls back
to the raw level and is still emitted. Go routes this through `effortValue`
rather than `mappedEffortOrRaw` for exactly that reason.

Shipping the code without the data would have sent `reasoning_effort` to
precisely the nine model ids the upstream fix was written to exclude — a state
no published pi ever had. The parity review demonstrated this by crossing 0.83.0
code against 0.82.0 data, which is why the regen landed in the same cycle.

This cycle also produced a **procedural correction worth keeping**: the model
data lives in `dist/providers/data/*.json`, generated at publish time and never
committed upstream, and `dist/models.generated.js` is a 4,373-byte aggregator
that is byte-identical between 0.82.0 and 0.83.0. A git-diff sweep and a
file-level `cmp` both said "no catalog change"; both were wrong. Whether a regen
is needed must be decided by **executing** `JSON.stringify(MODELS)` against both
builds.

Also in: `AssistantMessage.rawStopReason` preserved by anthropic,
openai-completions, openai-responses and google, with pi's byte-exact
`Provider stopped with: …` messages (upstream `d7b02636`); tool-call deltas
carrying both `custom` and `function` treated as ordinary function calls so
streamed arguments are no longer discarded (upstream `34239180`); and a
pre-existing fix found by the parity re-gate — `coding/resolve.go` was missing
three of pi's 38 `defaultModelPerProvider` entries, so a custom model id under
`qwen-token-plan(-cn)` fell through to MiniMax-M2.5 and cloned its
196608/32768 limits instead of qwen3.7-max's 1000000/131072, changing the
emitted `max_tokens` and the context clamp.

Verification: live pi-vs-Go request diff **8310/8310** (554 openai-completions
models × 15 scenarios), catalog endpoint-pinned at both ends, in-repo
differential 38/38, `-race` green.

### v0.82.15

- **Tagged commit**: `b3785a1`
- **Upstream pin**: `5bc1c2c0` (delta `7df73a00..5bc1c2c0`, 19 first-parent changes — 3 ports, 15 n/a, 0 decides)
- **npm catalog**: `@earendil-works/pi-ai` 0.82.1 / `pi-coding-agent` 0.82.1
- **Release crossed**: v0.82.1 (`b4f29368`), one tag — but `models.generated.ts`
  is unchanged across the range, so the catalog is **byte-identical to 0.82.0**
  (456,576 B) and no re-derivation ran; every byte-golden is untouched.

Headline is **`ANTHROPIC_AUTH_TOKEN` support** (upstream `24e5cc04`, #6148): the
token participates in env discovery/status but authenticates as
`Authorization: Bearer` — never `x-api-key`. Upstream swaps anthropic from the
generic env-key auth to a custom `anthropicApiKeyAuth` whose precedence is
**stored/explicit credential → `ANTHROPIC_AUTH_TOKEN` (header) →
`ANTHROPIC_OAUTH_TOKEN`/`ANTHROPIC_API_KEY` (api key)**. The Go port mirrors that
with a custom resolver on the facade (`ModelAuth.Headers`) plus compat-path
handling (`withEnvAPIKey` leaves the api key empty when the token is active; the
provider reads it only when no key resolved), so credential-first precedence
holds on both paths — an explicit request key beats the env token, and the env
token beats a plain `ANTHROPIC_API_KEY`.

The initial port inverted that precedence (the env token overrode an explicit
key, and the facade `GetAuth` surfaced the token as an api key); both independent
reviews caught it and it was fixed before shipping.

Also this cycle: **`ModelsStoreEntry.etag`** (`b1c444d9`) — a latent field
carrying the remote catalog's ETag validator for host-side revalidation; and a
regression lock that **`ModelsError` keeps its underlying cause** (`4cf0a729`),
which Go's `Error()` already did.

### v0.82.14

- **Tagged commit**: `b017378`
- **Upstream pin**: `7df73a00` (delta `34f3719a..7df73a00`, 21 first-parent changes — 4 ports, 17 n/a, 0 decides)
- **npm catalog**: `@earendil-works/pi-ai` 0.82.0 / `pi-coding-agent` 0.82.0, both integrity-verified against the registry
- **Release crossed**: v0.82.0 (`083e6162`), one tag

Headline is **constrained sampling** (upstream `24bace27`): tools can now ask the
provider to constrain sampling to their JSON schema (`strict`, prefer-or-require)
or to a Lark/regex grammar, with `type:"custom"` tool calls and a streaming
grammar-delta path on openai-completions and openai-responses, strict tool
schemas on anthropic, and `VALIDATED` function-calling mode on Gemini 3+.

Two silent request-body changes ride along and are worth knowing about:
openai-responses `supportsStrictMode` now defaults **false**, so the `strict` key
disappears for the 53 of 99 catalog responses models that lack the flag
(github-copilot, cloudflare-ai-gateway, opencode, azure) while the 46 under the
`openai` provider are unchanged; and function-call replay now drops item ids that
do not start with `fc_`.

Also: provider retries are abortable and now **fail fast** when a server requests
a delay above `maxRetryDelayMs` rather than silently ignoring it, and
`prompt_cache_options:{mode:"explicit"}` is emitted for GPT-5.6+ when cache
retention is none.

The adversarial parity review caught a **missed hunk** that would otherwise have
shipped as a feature that silently does nothing for this port's own consumers:
`24bace27` threads `constrainedSampling` through `tool-definition-wrapper.ts`,
which reaches `AgentTool` for free in TypeScript via interface inheritance but had
no Go home, leaving constrained sampling implemented in `ai` and unreachable from
`agent/` and `coding/`. Fixed before the tag.



### v0.81.13
Upstream sync `8b937370 → dd6bea41` (pi 0.81.1; two release tags crossed —
v0.81.0, v0.81.1). 42 first-parent changes → 6 ports (8 Go commits), 33 n/a,
0 decides. Catalog regenerated byte-identical from the 0.81.1 build (420,411 →
**431,732 B**, `cmp`-clean) and the **Qwen Token Plan** built-in providers
(`qwen-token-plan`, `qwen-token-plan-cn`) wired via env keys — models + baseURL +
api ride in from the catalog. Behavior ports: `tool_call_id` now preserves
item-level uniqueness (`{call_id}_{item_id}`, hash fallback >40) so tool calls
sharing a call_id when switching models stay distinct; a policy-driven
`RetryAssistantCall` retry loop (bounded exponential backoff, fail-fast on
quota, abort-normalization) landed as latent SDK surface; compaction
`retainedTail` reconstruction so pi-0.81.x sessions rebuild identically; and the
"env section ignored" credential fix on **both** the env-key and the ambient
(bedrock/vertex) auth resolvers — the ambient half was caught by the adversarial
parity review. Ruled n/a: usage-on-entries (`2fd38684`, no ported consumer) and
the stream-fn/compat decouple (`1235c0ec`/`b9e5c5d9`, Go defaults `ai.StreamSimple`
inline). go-review **ship** (3 LOW polish); parity review **fix-first → fixed**;
gofmt/build/vet/`-race` green, differential 37/37.

### v0.80.12
Upstream sync `dcfe36c7 → a9f6a315` (pi 0.80.10; three release tags crossed —
0.80.8 rode in via merge). The model-runtime facade landed **SDK-scoped** per
the 2026-07-17 ruling: ModelsStore persistence (`checkedAt` entries), context-
taking provider refresh with offline restore + `force`, `checkAuth`/
`getAvailable`/`login`/`logout`, overloaded `getAuth` with case-insensitive
model-header merge, Models-only header transforms, provider-scoped api-key
resolution (`AuthInteraction` rename), and github-copilot credential-based
model filtering — host runtime, OAuth acquisition, and the radius provider
stay out. Kimi K3 deferred tools went **live** on openai-completions with the
0.80.10 catalog (system-message tool re-declaration); xai's default is now
grok-4.5, routed through Responses with `include:["reasoning.encrypted_content"]`.
The adversarial parity review caught two merge-carried hunks first-parent
triage missed (the xai include + the force flag) — both ported and
mutation-verified; triage now sweeps the whole-range `packages/ai/src` diff.
Differential 37/37; `-race` green; catalog 420,411 B endpoint-pinned.

### v0.80.11
First release under the pi-tracking scheme (`major.minor` = pi 0.80; patch 11
continues the port's own counter from `v0.2.10`). Upstream sync
`81de5702 → dcfe36c7` — rolls up four cycles (07-11, 07-13,
07-14, 07-15). npm reference build advanced 0.80.6 → **0.80.7** (single release
crossed, this cycle). Per-cycle triage/port detail is in
[`UPSTREAM.md`](UPSTREAM.md); headline ports:

- **Catalog → 0.80.7** (`818d6745` + data commit `1f9e846c`) — re-derived
  byte-identical (**416,889 B**) from the integrity-verified build's MODELS,
  endpoint-pinned both ends. Drains the deferred queue (fable-5 xhigh/max,
  copilot 1M, mai-code `/responses` routing, opencode `sessionAffinityFormat`);
  adds gpt-5.6 luna/sol/terra, gpt-realtime-2.1, kwaipilot kat-coder; prunes 11
  openrouter/vercel ids. No schema drift.
- **System-prompt `Current date` removed** (`f4e9ca74`) — the daily date line
  (and its computation) dropped from both prompt branches, keeping only
  `Current working directory`. Byte-confirmed against the shipped build.
- **`pi-messages` provider API** (`961fa6c1`, 07-14 ruling) — new first-class
  provider API (POST `{model,context,options}` + SSE), SDK-only; Radius OAuth +
  host wiring stay out. Hardened after review (stream-goroutine recover, CRLF
  normalization, `OnResponse` error propagation).
- **openai-responses `encrypted_content` backfill** (`1f0dbc00`) — indexes
  reasoning blocks by item id and backfills a late signature from the terminal
  response so `store:false` replay stays stateless.
- **Deferred / message-anchored tool loading** (`3d8f7435`) — cache-friendly
  dynamic tool loading (`AddedToolNames`, `ai/deferred_tools.go`), gated to
  first-party Claude ≥4.5 + openai-responses.
- **Responses `tool_choice` + OpenRouter session-affinity formats**
  (`eacaa130` / `298665cf`) — latent `ToolChoice`, and a `sessionAffinityFormat`
  selector replacing the boolean toggles across both OpenAI-compatible providers.

Reviewed each cycle via independent go-review + adversarial parity review (all
faithful; catalog endpoint-pinned; differential 37/37); `-race` suite green.

### v0.2.9
Upstream sync `8c943640 → 81de5702` — five cycles (07-06 through 07-10). npm
reference build advanced 0.80.3 → **0.80.6** (v0.80.4/5/6; each regen supersedes
the prior).

- **Catalog → 0.80.6** (`d321e2b`) — re-derived byte-identical (411,270 B);
  legacy claude-3.x/4-0 pruned, smoke pin repointed to
  `claude-haiku-4-5-20251001`.
- **Input-based pricing tiers + `max` thinking level** (`fbdd4638` + `a9ecf301`)
  — `ModelCost.Tiers`; `ThinkingMax` above `xhigh`; openai-responses parses
  `cache_write_tokens`.
- **Retry-classifier expansions** — CF-524 (`d53b5676`), Bun socket drop
  (`4285712b`), gRPC ResourceExhausted (`57d96d72`).
- **Stale-usage-after-compaction guard** (`8973ae28`); **fail tool calls from
  length-truncated messages** (`351efc82`); **`(no tool output)` placeholder**
  (`279f53b0`); **anthropic empty-text signed thinking block** (`6731a0ba`);
  **remove Vercel AI Gateway attribution** (`83cbfc65`); **clamp openai-responses
  max-output floor to 16** (`2e4ad6a0`).

Reviewed via independent go-review + adversarial parity review each cycle (all
faithful; request diff 37/37); `-race` suite green.

### v0.2.8
Upstream sync `9be55bc7 → 8c943640` (upstream release v0.80.3). Catalog
regenerated from npm `@earendil-works/pi-ai` 0.80.3 (endpoint-pinned,
integrity-verified) — claude-sonnet-5 across anthropic/bedrock/openrouter/
vercel/copilot, Fireworks GLM-5.2 Fast realign, claude-3.5-haiku-* removed; plus
bash-tool timeout validation (reject non-positive / oversized). Independent
go-review (ship) + adversarial parity review (both faithful).

### v0.2.7
Rolls up **three upstream cycles** untagged since v0.2.6 (`2417adb4 → a2e3e9d8`):
the v0.79.10 catalog cycle, the 2026-06-23 model-registry adopt (`732bb161`
auth substrate + Models runtime + BuiltinModels), and the 2026-06-24 migration
completion. npm reference build advanced 0.79.9 → **0.80.2** (via 0.79.10,
0.80.0, 0.80.1, 0.80.2 — each regen supersedes the prior). The model-registry
migration is now **complete**. Per-cycle triage/port detail is in
[`UPSTREAM.md`](UPSTREAM.md); headline ports below.

- **Catalog → 0.80.2** — endpoint-pinned, re-derived byte-identical (386,548 B),
  integrity-verified `sha512-5GNKfdrR…uy9RQ==`. huggingface registration
  provider + glm-5.2/glm-5v-turbo; `off:null` tripwires intact.
- **Models-runtime migration** (`732bb161` + the 2026-06-24 follow-through) —
  auth substrate (credential store, provider auth, OAuth-under-lock), Models
  runtime (Provider iface, CreateModels/CreateProvider, BuiltinModels),
  request-scoped auth resolution (`ef231c49`), and the `api-key`→`api_key` /
  credential `metadata`→`env` alignment (`49fbe683`). Globals remain the compat
  consumer surface.
- **OpenAI Responses terminal events** (`cd95c274`) — `response.incomplete`
  finalizes like `response.completed`; the stream fails when it ends with no
  terminal event.
- **anthropic compat → catalog** (`6184307c`) — provider/baseUrl auto-detection
  removed; fireworks / cloudflare-ai-gateway-anthropic values come from the
  catalog. Byte-identical for catalog models.
- **header-only client auth + vercel routing ungate** (`129eb460`) — an
  authorization / cf-aig-authorization header satisfies auth without an api key;
  vercel gateway routing is no longer baseUrl-gated.
- **Deliberate divergences** (2026-06-24 ruling): `ProviderHeaders`
  null-suppression, cloudflare base-URL relocation, and compat
  `shouldUseBuiltinModels` routing are not transliterated — confirmed
  observably byte-identical through the Go compat-globals consumer path.

Reviewed via independent go-review (ship) + adversarial parity review (all
faithful; catalog re-derived byte-identical; 6/6 differential request diff).

### v0.2.6
Upstream sync `56b22768 → 2417adb4` — 22 main-line changes (**4 behavior/perf
ports + 1 catalog regen, 17 n/a, 0 decides**). npm reference build advanced
0.79.8 → **0.79.9**.

- **Catalog → 0.79.9** (`615bf2f8`) — endpoint-pinned byte-identical both ends
  (old ≡ 0.79.8 build, new ≡ 0.79.9, integrity-verified). 0 added, **2 removed**
  (`google/gemma-4-E2B-it`, `gemma-4-E4B-it`; no Go refs), 20 changed (cost/
  metadata churn + the folded-in data commits). `off:null` gates intact.
- **chat-template thinking compat** (`8b97e75c`) — new openai-completions
  `thinkingFormat:"chat-template"` emits configurable `chat_template_kwargs`
  ($var/omitWhenOff/scalar), with insertion-order-preserving output for
  byte-exact request bodies. **Latent**: no 0.79.9 catalog model sets it
  (reachable only via custom model config).
- **Fuzzy edit preserves untouched lines** (`128330e3`) — a fuzzy edit now
  rewrites only the touched line-blocks and copies every other line back
  verbatim, instead of globally normalizing the file.
- **Legacy WSL bash via stdin** (`1287b69f`) — the Windows-bundled
  System32/Sysnative `bash.exe` (which mishandles `-c "<cmd>"` quoting) is run
  as `bash -s` with the command on stdin.
- **Session-branch linearization** (`a1da88ae`) — O(n²) prepend replaced with
  append+reverse; behavior-neutral.

Reviewed via an independent idiomatic go-review (ship) + adversarial parity
review (5/5 faithful; catalog endpoint-pinned byte-identical, tripwire +
orphaned-id checks passed); `-race` suite green.

### v0.2.5
Upstream sync `29c1504c → 56b22768` — 32 main-line changes, **0 behavior
ports, 32 n/a, 0 decides**. npm reference build advanced 0.79.6 → **0.79.8**
(two release tags crossed; v0.79.7 superseded by v0.79.8).

- **Catalog → 0.79.8** (`8eb9704b`) — endpoint-pinned byte-identical both ends
  (old ≡ 0.79.6 build, new ≡ 0.79.8 build, integrity-verified). +9/−3 ids
  (opencode-go GLM-5.2, openrouter/fusion alias, fireworks glm-5p2,
  poolside/qwen/cohere/gemini-3-pro-image/liquid; pruned glm-5/raptor-mini/
  xiaomi-mimo); 44 changed entries are data churn (Mistral prompt-caching cost
  fields, fireworks/openrouter/vercel metadata). `off:null` gates intact.
- **No behavior change vs v0.2.4.** The substantive upstream changes landed on
  unported surface: the compaction trio (overflow-retry recovery, empty-summary
  guard, post-compaction token estimates) edits the agent-session-runtime
  auto-compaction orchestration + event lifecycle the Go port doesn't have;
  RPC unknown-command id (`modes/rpc`), Mistral prompt-caching (Mistral
  provider), and the `CONFIG_DIR_NAME`/edit-diff SDK exports are all out of
  scope.

Reviewed via an independent adversarial parity review (catalog endpoint-pinned;
schema-drift, tripwire, and orphaned-id checks passed); `-race` suite green.

### v0.2.4
Upstream sync `f8a77f47 → 29c1504c` — 20 main-line changes (3 ported, 16 n/a,
1 decide ruled). npm reference build advanced 0.79.4 → 0.79.6.

- **Z.AI GLM-5.2 native reasoning_effort** (`75b0d723`) — emits the
  `thinkingLevelMap`-mapped effort alongside `thinking:{type}`; `minimal:null`
  omits the field.
- **Null Responses message content** (`2d597f02`) — no code change; Go ranges a
  nil slice safely, matching pi's `?? ""`. Locked with a regression test.
- **Provider-scoped env overrides** (`7f29e7a3`, owner-ruled) — `StreamOptions.Env`
  consulted ahead of `os.Getenv` for `PI_CACHE_RETENTION` + Cloudflare base-URL.
  Bun `/proc` fallback omitted (no Go analog); host-side population unported.
- **Deepseek disabled-thinking gate went live** — 0.79.6 ships Kimi K2.7 Code
  `off:null`; tripwire converted to `TestDeepseekDisabledThinkingGateLive`.

Reviewed via independent go-review + adversarial parity (request diff 12/12).

### v0.2.3
Docs-only release: README disclosure that the SDK sends pi's attribution headers
by default and how to disable (`PI_TELEMETRY=0`) or override
(`model.Headers`/`opts.Headers`). No code change vs v0.2.2.

### v0.2.2
Upstream sync to `f8a77f47` (pi 0.79.4). Anthropic 1h cache-write priced at
2×input; bash stdout drained past child exit; deepseek `off:null` +
`gemini-flash-latest` thinking gates; provider-attribution headers
(OpenRouter/NVIDIA/Cloudflare/Vercel/OpenCode, `PI_TELEMETRY`-gated). Review
caught an attribution header-precedence divergence, fixed and re-verified.

### v0.2.1
Upstream sync `3f44d3e2 → 6f29450e` (pi 0.79.3). Catalog at 0.79.3; Anthropic
refusal-detail error messages; custom-fallback thinking reasoning flip; agent
ignores late tool-progress updates. Claude Fable 5 disabled-thinking gate went
live (0.79.3 ships `off:null`). Parity 4/4, request diff 6/6.

### v0.2.0
First catalog-synced release (pi 0.79.1): Claude Fable 5 + moonshot/opencode
compat, zai thinking payload, anthropic `off:null` thinking gate, `:thinking`
suffix in custom-model fallback, `PI_EXPERIMENTAL` guard. Introduced
`docs/UPSTREAM.md` and the daily sync pipeline.

### v0.1.1
Fixes the SDK trap where importing only the coding package raised
"No API provider registered" on the first live call — providers now register via
`init()` (pi's module-load side effect), wired through coding's import.

### v0.1.0
Initial tagged baseline of the Go port.
