# Upstream provenance & sync ledger

Tracks exactly which upstream pi the Go port corresponds to, and the
commit-by-commit sync pipeline that keeps it current.

- **Upstream**: https://github.com/earendil-works/pi (TypeScript, by Mario Zechner)
- **This port started**: 2026-06-08 (cloned upstream `main` HEAD of the day)

## Current pin

| What | Value |
|---|---|
| TS source fully reviewed/ported | **`fb582c9f46`** — "fix(pi-roam): a key typed in a session no longer has WebKit check the whole conversation" (advanced 2027-01-02 from `8449f2218b`; no release crossed: `git tag --contains 8449f2218b` is empty after an explicit tag fetch, `packages/ai/package.json` still 1.12.0). **43 changes in `8449f2218b..fb582c9f46` (union 43, first-parent 43, no merges). Verdicts: 0 port / 2 queued / 0 catalog-only / 41 n/a / 0 decide.** Upstream HEAD at triage = the pin. **Queued:** `72b4904b19` and `807b598fd6` on row 27. **n/a (41):** every other change touches only `apps/roam/**` and `apps/roam-mac/**` (E1) and repo-root `scripts/`, `.github/`, `.pi/` and `AGENTS.md`. **REVIEW-complete, not port-complete — still owed from earlier pins:** everything the `8449f2218b` pin cell (`14b999e`) carried: `58ac65df24` on row 29, and the `6549fef836` pin cell's list (`49df56e`: `ed3cf65fb4` on row 29, and all that the `d5c6ac060b` pin cell (`371e747`) carried: `7b169fb991`'s Durable half on row 8, `4595411f84` on rows 29 and 31, and all that the `99807607b6` pin cell (`85df53f`) carried: its row 8 and row 27 deltas, the `906b29b89b` pin cell's list and theirs, and the `0f7525ae67` pin's row 27 deltas). Expect grok-4.5 to leave `github-copilot` (`c5896f350e`), and `kimi-k2.6`, `kimi-k2.7-code` and `kimi-k2.7-code-highspeed` to leave the global `moonshotai` (`0bf1039d21`), at the next regen. Catalog-only queue: 1. |
| npm build the byte-goldens were captured from | **2026-12-26 (release `145f6b3a1f`, pi 1.12.0; unchanged at the `fb582c9f46` pin but for the defaultmodels golden, `default-models-8449f2218b.json` from `capture.mjs --src 8449f2218b`; a capture at `fb582c9f46` differs from it only in the sha: one entry moved from 1.12.0's, `moonshotai` → `kimi-k3.1-pro` (`0bf1039d21`)):** `@earendil-works/pi-ai` **1.12.0** (and `pi-coding-agent`, `pi-env`, `pi-durable` 1.12.0). `ai/models_catalog.json` regenerated from it (`ae057fa`; the 1.11.0 dump reproduced the outgoing file byte for byte): 1,066,278 → 1,078,660 B, 1,752 → 1,767 models (+37/−22: Claude Opus/Sonnet 5.6 on bedrock, copilot, cloudflare-ai-gateway and radius, GLM 5.4, Kimi K3.2 Flash, Hy4.1 Flash and SubQ Savant 1.4/1.5 in; 12 bedrock ids, Nemotron 3 Nano and Inkling Small out; cost 59, maxTokens 17, contextWindow 14, name 2, `discount` 2, input/inputLimits 1, no compat or level change), 44 providers; IMAGE_MODELS 90 → 92, CLASSIFIER_MODELS 122 (+1/−1) (row 3's record). `defaultModelPerProvider` was unchanged at the release. Goldens re-captured (each 1.11.0 control byte for byte): envkeys, builtin-auth, cost (1,133 → 1,147 rows), service-tier, cloudflare-auth, unported-apis, modelresolver, defaultmodels, systemprompt, identity, strict-fallback, readimagenote; retry-classify stays `classify-968e93846.json` (`retry.ts` unchanged); `schema/formats` hostname golden from node v22.24.0. The env daemon reports 1.12.0; the oracles take the version by substitution, the control a live x86_64 capture of the 1.12.0 daemon (remaining differences: hello's arch and `exe` (`83fac8734`, row 31), readdir order). |
| Parity proofs at the pin | **2027-01-02, at `fb582c9f46`:** no code ported, so no port to review; the two source changes are queued. difftest re-pinned to src `fb582c9f46` / npm 1.12.0: 86 PASS / 0 KNOWN / 0 FAIL. Root race gate green under go1.26.0; env gate shows only the two cloud-only failures. Previous: **2027-01-01, at `8449f2218b`:** the ports reviewed faithful (parity) / ship (Go); refute pass: 1 finding, a comment. Grok 5 Beta needs no Go runtime change: with the model in a scratch catalog, eight requests (effort clamps, output budget, encrypted reasoning replay) and the 255,999/256,000 cost tiers matched upstream's source exactly. difftest re-pinned to src `8449f2218b` / npm 1.12.0: 86 PASS / 0 KNOWN / 0 FAIL. Root race gate green under go1.26.0; env gate shows only the two cloud-only failures, the same on the base. Previous: **2026-12-31, at `58ac65df24`:** no code ported, so no port to review; the only change is queued. difftest re-pinned to src `58ac65df24` / npm 1.12.0: 86 PASS / 0 KNOWN / 0 FAIL. Root race gate green under go1.26.0; env gate shows only the two cloud-only failures. Previous: **2026-12-30, at `6549fef836`:** no code ported, so no port to review; the only source change is queued. difftest re-pinned to src `6549fef836` / npm 1.12.0: 86 PASS / 0 KNOWN / 0 FAIL. Root race gate under go1.26.0: every package green but `ai/providers`, which failed once on `TestSetupErrorMatchesPi/google/streamSimple` and passed on a rerun. **Known flake, not a regression:** `startStreamSetup` reads the clock before it creates the stream, as pi's `lazyStream` does, so when the millisecond turns between the two the setup error counts as older than its stream and gets no `durationMs`; the test expects one always (a 2 ms sleep between the two fails every `streamSimple` row). Env gate shows only the two cloud-only failures. Previous: **2026-12-28, at `d5c6ac060b`:** the ports reviewed faithful (parity) / ship (Go); refute pass 4 → 4, fixed; each new abort check fails its own test when removed. difftest re-pinned to src `d5c6ac060b` / npm 1.12.0: 86 PASS / 0 KNOWN / 0 FAIL. Root race gate green under go1.26.0; env gate shows only the two cloud-only failures, the same on the base. Previous: 2026-12-26, at `99807607b6`: the 1.12.0 regen reviewed faithful (parity) / ship (Go); refute pass 7 → 7, all comments, provenance or test coverage, fixed in the two commits: the cost golden now has a row that fails for each `float64()` in `CalculateCost` (checked by mutation at GOAMD64=v3; the two output products had none). The Go daemon matches the live npm 1.12.0 Rust daemon on every oracle scenario but hello's `exe`, and the published 1.12.0 client reproduces `env/testdata/wire/frames.json` byte for byte. difftest re-pinned to src `99807607b6` / npm 1.12.0: 86 PASS / 0 KNOWN / 0 FAIL, plus 116 of 116 bodies over the 29 new models on its apis. Root race gate green under go1.26.0; env gate shows only the two cloud-only failures (run it with `GOTOOLCHAIN=go1.26.0`). Not run anywhere here: the Windows and macOS halves of pi-env. By reading, two older tests fail on macOS: `TestOracle`'s "kept terminals" (never captured in `darwin.json`) and `TestTheHolderBindsOnlyInItsScopesFolder` (its `t.TempDir()` is too long for a socket). |
| Reviewed via | Last triage: 2027-01-02 (`fb582c9f46`) — all 43 changes, by the paths each touches; the two `packages/chord` diffs read in full. Detector pass (`--no-renames`, no pathspec): outside `apps/roam/` and `apps/roam-mac/` it prints only `packages/chord/**` (those two commits), repo-root `scripts/`, `.github/`, `.pi/` and `AGENTS.md`. |

## The scope boundary (rewritten 2026-08-27 — read this before triaging anything)

**The port is pi's SDK half.** Scope is decided by two **exclusion tests** —
E1 and E3. A hunk is `n/a` if and only if one of them fires; **otherwise it is
IN scope**. (E2 was an exclusion test until 2026-08-27; the owner replaced it
with a consult — see below.)

*The tests are the authority.* Every path list — in this file, in the
`pi-triage` skill, anywhere — is a **derived convenience**. When a list and a
test disagree, the test wins and the list is fixed in the same commit. This
replaces the old "Deliberately not ported" enumeration, which was a path list
pretending to be a boundary: 12 of 16 scope rulings in this ledger resolved a
path INTO scope, every reversal ran OUT→IN, and twice the cause was upstream
simply moving a file across the line.

**Reachability is evidence, not a test.** "Published, independently reachable
surface" (`src/index.ts`, the `exports` map) is what tells you something is SDK
surface *at all* — it is the deciding fact in 2026-08-07, 2026-08-11 and
2026-08-18, and it is why the default is IN. But it argues in **one direction
only**: it can never override E1–E3. pi exports its entire application from
`packages/coding-agent/src/index.ts`, `InteractiveMode` and the TUI components
included; being root-exported does not make something SDK surface.

### E1 — host surface

Fires when the file belongs to **the application pi ships around the SDK**
rather than to the SDK itself: its entry points and its modes of operation
(interactive, rpc, print — *headless or not*; `modes/rpc` is a JSON-stdio
embedding surface and is still host), its terminal UI, its operator
configuration, its packaging and installer — **or when its only consumers are
host surface.**

That last clause is load-bearing and is what the older rulings were reaching for
without naming: it covers host machinery that *populates* an already-ported SDK
seam (the seam is ported and latent; the populator is not — 2026-06-17) and
constructs that exist to serve the TUI (2026-07-30). **It fires only when EVERY
consumer is host surface. A mixed consumer set does NOT fire it — read the
hunk.** That restriction is the whole safety margin: without it the clause
would swallow files the port has already partly ported.

Derived list (today): `packages/tui`, `packages/evals`, `packages/ai/src/cli.ts`,
and under `packages/coding-agent/src` — `modes/**`, `cli/**`, `main.ts`,
`core/extensions/**`, `core/export-html/**`, `core/settings-manager.ts`,
`core/prompt-templates.ts`, `core/agent-session-runtime.ts` and the session
reload / `/new` lifecycle, `core/model-registry.ts`,
`core/resolve-config-value.ts`, `core/radius.ts`, `core/resource-loader.ts`
source-info accessors, `core/provider-composer.ts`, `core/model-config.ts`,
`migrations.ts`, `bun/**`, `package-manager-cli.ts`, `core/keybindings.ts`,
`core/tools/renderers/**`, `extensions/llama/**`, the `builtin:<name>`
extension resolution (`4259686d9`), and the host files of the built-in
extensions ruled IN on 2026-09-29 — `extensions/mcp/ui.ts`,
`extensions/mcp/cli.ts` + `cli.lazy.ts`, `extensions/codemode/renderer.ts`.
**`extensions/{mcp,codemode,tool-search}/**` otherwise are IN** (2026-09-29
ruling), and `extensions/mcp/index.ts` splits by HUNK.

**A commit whose excluded content is entirely on that list is triaged on its
non-host hunks alone, and never escalates on account of the host half.** No
hunk-reading is owed; the diffstat is enough. This is the single highest-value
rule here — roughly half of all mixed commits per 90 days are mixed *only*
because of host content, and ~65% of mixed commits end in `n/a` anyway.

#### Files that must be split by HUNK — never diffstat-dispatched

These are **partly ported**. The diffstat shortcut above does not apply to them,
and treating them as host surface would manufacture exactly the miss this
ledger has already recorded twice:

| file | ported half | host half |
|---|---|---|
| `core/model-resolver.ts` | `defaultModelPerProvider`, the fallback-model construction and (since `9a6d5bd`, `d7f7e0dfe`) the reference-resolution policy → `coding/resolve.go` (`defaultModelPerProvider`, `buildFallbackModel`, `resolveModelReference`, `resolveCliModel`) | the host resolution flow: `resolveModelScope*`, `restoreModelFromSession`. `findInitialModel` and `findProviderDefault` (`1b602e5b5`: built-in providers first, then custom providers in catalog order, each provider's `getDefaultModelId()` recommendation tried before its built-in default, else `available[0]`) are NOT host-only — `core/sdk.ts`'s `createAgentSession` calls `findInitialModel` — they are unported because of the `DefaultModelSpec` divergence (`coding/resolve.go`); retiring that divergence brings both in. A port of `interactive-mode.ts`'s `accountDefault = !!provider?.getDefaultModelId` (E1) would need a has-getter signal: every `CreateProvider` provider implements `ai.DefaultModelIDer`. **The table has been the source of a MISS twice** (2026-07-26 `24e5cc04`, 2026-08-04 `c1019d920`); the standing rule to diff `defaultModelPerProvider` on every touch is still in force. At every re-pin, re-capture `coding/testdata/defaultmodels` — from the npm build when the pin is a release, from a src extraction at the pin otherwise (`capture.mjs --src`, file named by the sha) — and point the test at it: `TestDefaultModelPerProviderMatchesPi` requires the whole table to equal it |
| `core/package-manager.ts` | project/user skill discovery → `coding/resources.go` (it is the `if (projectTrusted)` site the 2026-08-27 trust ruling cites) | npm install / self-update, no Go surface |
| `core/trust-manager.ts` | the trust decision and gate (2026-08-27) | the prompt, selector and persistent store |
| `packages/telemetry/src/index.ts` | the runtime contract (2026-08-06) with its propagation, links, metrics and capabilities, and the schema DATA (`telemetry/schema.go`, `NewTypedMetrics`; 2026-10-19) | the schema's type inference — E3 |
| `core/model-runtime.ts` (2026-09-24) | the `Models` contract it forwards — the typed accessors and the chat guard on `stream`/`streamSimple`/`streamDeferred`/`cancelDeferred` → `ai.Models` (`ai/models_runtime.go`); image/classifier operations → Scope queue row 3 | auth.json credential store, models.json + extension composition (`provider-composer.ts`), radius wiring; the remote-catalog wrapping is row 19 |

Three riders:
- **E1 applies to a HUNK, not only a file.** A hunk whose added lines serve only
  host surface is host, even inside a file that is not. The converse also holds
  and is the 2026-07-21 lesson: a hunk inside a host file is `port` when its Go
  home is a shared or generic function.
- The port deliberately has **no mode layer**. `cmd/pi` is a hand-rolled SDK
  CLI, not a port of pi's modes; never map a mode change onto it.
- **A gate is in scope exactly when the port has the thing it gates**
  (2026-08-27 project-trust ruling). Host code that only *asks* the user stays
  out; the decision and the gate come in the moment the port grows the consumer.

### E2 — a third-party dependency is a CONSULT, not an exclusion

**Owner ruling, 2026-08-27 (evening): if it is part of the pi SDK, the port
supports it. Full stop. If porting it would need an outside Go dependency, that
is a question to bring to the owner — not a reason to decide `n/a` on your
own.**

This replaces the earlier form of E2, which made "would this add a `require`
line?" an automatic exclusion and ruled bedrock and codex permanently out. That
was the port drawing its own boundary rather than following pi's, which is the
thing this whole rewrite exists to stop. **E2 is therefore no longer an
exclusion test** — the boundary has two: E1 and E3.

The standing preference still holds and is worth stating: the port's runtime
module today depends only on the Go standard library and `golang.org/x/*`, and
staying there is a real asset (trivial cross-compilation, no cgo, a tiny supply
chain). **As of 2026-08-31 this is enforced mechanically, not by this
paragraph** — `internal/policy/deps_test.go` fails when the build reaches a
module outside its allowlist, or when any non-stdlib package carries cgo files.
It runs under the base gate's existing `go test ./...`, which is the only thing
this repo runs every cycle (there is no CI). Adding a module means editing that
allowlist, which is the consult, made unskippable. So the rule is:

> A `packages/ai/src` adapter is **IN scope**, like everything else the SDK
> publishes. If a faithful Go port of it would require a third-party module for
> the transport, the wire encoding, or the credential chain, **resolve it with
> the standing formula** (see the 2026-08-31 governing ruling) and record the
> answer as an ordinary triage decision. Open a Scope queue row flagged
> `CONSULT` **only** when the formula's answer is one of the three escalating
> kinds: it requires cgo, it costs supported build targets, or it is large
> enough to change the port's shape. Do not port it silently, and do not
> `n/a` it. **Three of the first three E2 consults rested on a premise that was
> already false at the pin** — check what upstream does *today* before writing
> the question, and most of the time there is no question.

Riders that survive unchanged: a hunk inside such an adapter is still `port`
when its Go home is a shared or generic function (the 2026-07-21 lesson); and a
transparent JSON/SSE-over-HTTPS vendor wrapper like `@google/genai` raises no
dependency question at all, since the port already hand-rolls what the `openai`
and `@anthropic-ai/sdk` packages do.

**Consequence: `amazon-bedrock` and `openai-codex` are back IN scope**, as queue
entries with open consults. The catalog's 125 bedrock + codex models stop being
"accepted debt that fails at stream time" and become work with a question in
front of it.

#### The two consults, stated so they can be answered

- **Bedrock** — **ANSWERED 2026-08-31: TAKE `aws-sdk-go-v2` (with `config`),
  confined to a `github.com/sky-valley/pi/providers/bedrock` submodule** with its
  own tag series, so the root module's graph stays at its two `golang.org/x/*`
  requires. See the 2026-08-31 ruling and Scope queue entry 9. The question as
  originally posed — "needs AWS SigV4 signing, the `vnd.amazon.eventstream` binary
  frame format and the AWS credential chain; SigV4 is ~300 hand-rollable Go lines
  and eventstream ~200, so hand-roll or take the SDK?" — **and its conclusion that
  parity 'argues for hand-rolling' are WITHDRAWN**: that reasoning priced only the
  signer. Signing is roughly a third of the work and the credential chain is the
  rest, and pi carries no credential-resolution code at all, so `AWS_PROFILE`,
  ECS task roles and IRSA (all advertised in `packages/coding-agent/docs/providers.md`)
  work only because the SDK's default chain is linked in. Hand-rolling would ship
  a documented-feature regression.
- **Codex** — ANSWERED 2026-08-31, and the question as written was wrong on its
  facts. There is **no zstd decompression**: no `Accept-Encoding` is ever set and
  no response-side decode exists anywhere in `packages/ai/src`. It is request-body
  **compression** only, on the SSE path only, and the WebSocket transport sends
  uncompressed JSON. It is also severable by construction —
  `compressRequestBodyZstd` returns `null` when zstd is unavailable and the caller
  sends plain JSON with no header. Upstream takes **no** third-party package for
  either capability: zstd is `process.getBuiltinModule("node:zlib")` and WebSocket
  is `globalThis.WebSocket`. So: **take nothing for zstd**, and defer the
  WebSocket module to the WS slice. See the 2026-08-31 ruling.

### E3 — no Go representation

Fires when the construct is a **TypeScript type-level artifact with no runtime
behavior**, so there is nothing to port. Today this is exactly one thing: the
type inference of `packages/telemetry`'s schema (`defineTelemetrySchema`'s
typing, `Infer*`, `SchemaTelemetrySpan`, `createTypedSpanStarter`'s typing,
`TypedTelemetryMetrics` — 2026-08-06, narrowed 2026-10-19). It is
root-exported, which is why it needs E3 rather than reachability: exported
*types* are not runtime surface. **The schema's DATA is not E3** and is ported
(`telemetry/schema.go`): since `2ec55d808` pi-ai reads `AI_TELEMETRY_SCHEMA` at
runtime, through `createTypedMetrics`, to hand adapters each metric's
description, unit and boundaries. Inference and data share `src/index.ts` with
the runtime contract, so **this one must be split by HUNK** — and it is the
standing example of an exclusion that is not expressible as a path.

Go generics do not change the answer: the inference exists to make
`Infer<typeof schema>` produce a compile-time span type, which is a TypeScript
type-system feature with no runtime residue at all.

### What this leaves genuinely out

| out | test | note |
|---|---|---|
| `packages/tui` + `coding-agent/src/modes/**` | E1 | 37,257 LOC of implementation — **69% of the 53,706 LOC this table excludes**. TUI alone is 16,966 LOC (34,144 with upstream's own test suite) across 101 commits in 90 days, yet the sole cause of only **4** mixed commits, one triage lesson and zero defects: the cheapest exclusion the port has. `modes/**` is the other 20,291 LOC and 56 sole-cause mixed commits. The pair is ~95 port-cycles, and there is no oracle — a request body is a value you can diff, an escape-byte stream interpreted by a terminal is not. |
| extensions runtime (`core/extensions/**`) | E1 | 4,121 LOC. Runs operator-authored JS in the host process. |
| `cli/**`, `main.ts`, `bun/**`, `package-manager-cli.ts`, `migrations.ts`, `packages/ai/src/cli.ts` | E1 | 4,303 LOC plus `ai/src/cli.ts`. Entry points, installer/self-update, config migrations. `ai/src/cli.ts` was carved out by the old skill table ("except … cli") and keeps its exclusion here on E1 rather than on a list entry. |
| `core/settings-manager.ts`, `core/prompt-templates.ts` | E1 | 1,645 LOC. Operator configuration. |
| `core/agent-session-runtime.ts` + the session reload / `/new` lifecycle | E1 | Drives the interactive and print session lifecycle; its consumers are modes. |
| `core/model-registry.ts`, `core/resolve-config-value.ts`, `core/radius.ts` | E1 (only-consumers clause) | 445 LOC. The host-side machinery that POPULATES ported SDK seams — `StreamOptions.Env` (2026-06-17) and the Radius host wiring (2026-07-14). The seams stay ported and latent. **`core/model-resolver.ts` (782 LOC) is deliberately NOT here** — it is partly ported and is in the split-by-HUNK table above. |
| `core/provider-composer.ts`, `core/model-config.ts` | E1 (operator configuration) | 2026-09-24. They layer the operator's models.json and extension provider registrations over a built-in `Provider`; `ModelRuntime` bypasses the composer when neither layer exists (`model-runtime.ts:276-280` at `a328aa89a`). Previously out only by the 2026-07-17 note's only-consumers premise, which no longer holds for the cluster as a whole. |
| `core/export-html/**` | E1 | 746 LOC of TypeScript plus 4,275 lines of bundled template/asset files. Renders a session to an HTML file for a human. |
| `core/resource-loader.ts` source-info accessors | E1 (only-consumers clause) | 2026-07-30. Sole upstream consumer is `modes/interactive`. |
| `core/keybindings.ts`, `core/tools/renderers/**` | E1 | Recorded 2026-09-29 so the next touch does not default IN. Keybindings' importers at `4259686d9` are `cli/**`, `core/extensions/**`, the experimental TUIs, the extensions' `ui.ts` and `migrations.ts`; the renderers draw tool calls in the TUI. |
| `extensions/llama/**` | E1 (only-consumers clause) | 2026-09-21 (`1e39862f6`), re-verified 2026-09-29 at `4259686d9`: its only consumer is `extensions/index.ts`'s `builtInExtensions`, imported only by `main.ts`, and it is not root-exported. The built-ins that ARE root-exported and wired into `createAgentSession` — mcp, codemode, tool-search — are IN (2026-09-29 ruling). |
| the built-in extensions' host files — `extensions/mcp/ui.ts`, `extensions/mcp/cli.ts` + `cli.lazy.ts`, `extensions/codemode/renderer.ts` | E1 | 2026-09-29. The `/mcp` screen, `pi mcp list\|login\|logout`, and codemode's TUI rendering. `extensions/mcp/index.ts` is not here: it mixes registration with ~20 lines of `/mcp` command and `ctx.ui` code, so it splits by hunk. |
| `builtin:<name>` extension resolution — `package-manager.ts`'s built-in extension half, `resource-loader.ts`'s built-in loading, `source-info.ts` `BUILTIN_PATH_PREFIX`/`isSyntheticPath` | E1 (operator configuration) | 2026-09-29 (`4259686d9`). It enables and disables built-ins through the `extensions` setting (`-builtin:mcp`) and `-e builtin:<name>`; the Go features are switched on by session options, so it has no Go analog. `package-manager.ts`'s skill-discovery half is unaffected and stays split by hunk. |
| `packages/evals` | E1 | 1,277 LOC. Upstream's own eval harness. |
| — | — | **No longer out:** `amazon-bedrock` and `openai-codex` are IN scope as queue entries 9 and 10, not exclusions. Their dependency consults were both ANSWERED 2026-08-31 (bedrock: `aws-sdk-go-v2` in a submodule; codex: no dependency needed to ship) — see E2. |
| the telemetry schema's type inference | E3 | Split by HUNK — shares `src/index.ts` with the ported runtime contract and the ported schema data. |
| the trust prompt, selector and store — `cli/project-trust.ts`, `modes/interactive/components/trust-selector.ts`, and `core/trust-manager.ts`'s persistence | E1 | Asking the user is host surface. The trust *decision and gate* are ported (2026-08-27), so **`core/trust-manager.ts` splits by HUNK** — see the table above. |
| docs, CHANGELOG, CI, `.github/`, `.pi/`, examples, per-package `package.json` version bumps, repo-root `scripts/` | — | Always noise; not a scope question. |

**That table is exhaustive.** If a hunk is not covered by a row above and no
test fires on it, it is **in scope** — that is the default, and it is the
direction this boundary has always moved. If you believe something belongs out
and no test reaches it, that is a `decide`: it means a test needs changing.

### Rulings (answers to `decide` escalations — triage must not re-ask)

- **2026-10-19 — GOVERNING: pi-env is ported in full, this cycle, daemon
  included. The daemon is rewritten in Go, its binaries are embedded with
  `go:embed` in the `env` submodule, and `github.com/fsnotify/fsnotify` is
  allowed as a dependency of that submodule.** Owner ruling, answering the
  CONSULT every triage range that met `packages/env` raised (`ba03e03f2` added
  `@earendil-works/pi-env`, first published in 1.0.4: a Durable `ExecutionEnv`
  over SSH, with a Rust daemon shipped as prebuilt binaries in the npm package
  and deployed by SHA-256). Triage split — one range recommended a Go daemon,
  another deploying upstream's Rust binaries as a byte-golden peer — and the
  owner chose the Go daemon: the mirror, with no foreign binaries in the
  module.

  What it settles, and what triage may therefore never re-ask:
  1. `packages/env` is IN and has a Go base: the client (`src/**`) is package
     `github.com/sky-valley/pi/env`, the daemon (`daemon/src/**`) is
     `env/daemon` (mirrored module by module) with its binary `env/cmd/pi-env`.
     **A Rust-only upstream change to `packages/env/daemon` is an ordinary
     `port`** to `env/daemon`, never "the peer changed, re-check goldens". The
     oracle is the npm build's Rust daemon: `TestOracle` compares replies byte
     for byte, and upstream's `packages/env/test` runs against both daemons.
  2. The embedded daemons (`env/bin/pi-env-<platform>-<arch>.gz` +
     `manifest.json`, eight targets) are generated: `go generate ./...` in `env`
     rebuilds them reproducibly (pinned go environment, `-trimpath`, recorded
     toolchain). Any change to `env/daemon`, `env/internal/frame` or
     `env/cmd/pi-env` regenerates and commits `env/bin` in the same change;
     `TestEmbeddedDaemonsAreCurrent` fails until it does.
  3. The submodule's dependencies are `golang.org/x/sys` and `fsnotify` (Linux
     and Windows watching; macOS uses the daemon's own kqueue watcher), plus the
     root module's `x/image` and `x/text` reached through `coding`.
     `env/internal/policy` holds the daemon's graph to {x/sys, fsnotify} and
     forbids cgo. The root module's graph is unchanged.
  4. `env` is the first real submodule — see "Submodule shape" for its tag
     series and release steps. The daemon's `Version` tracks pi-env's npm
     version (`1.3.0`), since `hello.version` reports it.
  5. The Durable types the client needs (`FileError`, `ExecutionError`,
     `BinaryReader`, `WatchTarget`, …) live in package `env` until Scope queue
     row 8 lands the durable `ExecutionEnv`; then they move there.

- **2026-10-19 — skip the intermediate releases: one regen, from the last
  release crossed, and one port release.** Owner, on this cycle's drift (eight
  releases, v1.0.0 to v1.3.0). The catalog is regenerated once, from npm 1.3.0,
  and goldens are captured from that build; the triage worklists' per-release
  regens (1.0.2, 1.0.3/1.0.4, 1.1.0, 1.2.0) are drained by it, not run; and one
  tag is cut, versioned by the last release (`v1.3.27`). The intermediate
  releases get no regen, no tag and no `RELEASES.md` row, and the catalog-only
  queue drains by ancestry of the LAST release (`git merge-base
  --is-ancestor`). This is how the earlier two-release cycles ran too (v0.86.22,
  v0.85.21), and it matches pi-sync's one-tag-per-cycle rule.

- **2026-09-29 — GOVERNING: the built-in extensions pi's SDK exports are Go SDK
  features. MCP, codemode and tool_search are IN; the port mirrors their file
  layout; `extensions/llama` stays out.** (re: `8562bcf66` "feat(coding-agent):
  codemode and MCP", riders `1d74741e1` and `4259686d9`.) Asked whether the Go
  port should offer them as SDK features or port only the underlying libraries,
  the owner chose SDK features ("make it so", on the option recommended as A)
  after noting what makes it cheap to sustain: the extensions live in the same
  upstream repo, so their changes arrive in the same drift range.

  What upstream did: codemode (`packages/codemode`, `@earendil-works/pi-codemode`),
  MCP (`packages/mcp`, `@earendil-works/pi-mcp`) and tool_search ship as
  built-in extensions — plug-ins on the extension runtime, which is E1 — but
  `createCodemodeExtension`, `createMcpExtension` and `createToolSearchExtension`
  are root-exported from `packages/coding-agent/src/index.ts`, and
  `examples/sdk/14-codemode-mcp.ts` wires them into `createAgentSession`. The
  core gets only general mechanisms: tool exposure, `prepareLoadout`,
  `ctx.executeTool` nested calls, `structuredContent`/`outputSchema`, and
  `isError` results.

  What it settles, and what triage may therefore never re-ask:
  1. `packages/mcp` and `packages/codemode` are IN — published SDK packages,
     no exclusion fires. `packages/coding-agent/src/extensions/{mcp,codemode,tool-search}/**`
     are IN as SDK features, not E1: the port has no extension runtime, so in
     Go they become opt-in session features over the same general mechanisms.
     Their host files stay E1 — `extensions/mcp/ui.ts` (the `/mcp` screen),
     `extensions/mcp/cli.ts` + `cli.lazy.ts` (`pi mcp list|login|logout`) and
     `extensions/codemode/renderer.ts` (TUI rendering). `extensions/mcp/index.ts`
     mixes both (about 20 of its 985 lines are `/mcp` command and `ctx.ui`
     code), so it splits by HUNK and is never diffstat-dispatched.
  2. **The layout mirrors upstream** (2026-09-03 mirror ruling): Go packages
     mirroring `packages/mcp` and `packages/codemode`, and the built-ins'
     logic mirrored file for file — MCP's config, oauth, runtime, tools and
     resources; codemode's tool and execute; tool-search's tool — with the
     session-option wiring a thin layer on top. Following their upstream
     changes must stay a file-to-file mapping: a reshaped Go structure turns
     every later delta into a hand translation, which is where this ledger's
     recorded misses came from.
  3. `extensions/llama/**` stays E1. Its only consumer is `extensions/index.ts`'s
     `builtInExtensions`, imported only by `main.ts`, and it is not
     root-exported (re-verified at `4259686d9`). The line the owner drew is
     root-export plus SDK wiring, not "built-in".
  4. `builtin:<name>` resolution (`4259686d9`) is operator configuration of
     the extension runtime — E1. The Go features are switched on by session
     options, so it has no Go analog.
  5. codemode's dependency is answered by the 2026-08-31 formula, not a
     CONSULT. Upstream takes `quickjs-wasi` inside its own package and loads it
     lazily; the Go equivalent is `github.com/tetratelabs/wazero` (pure Go, no
     cgo, every target) running the same QuickJS wasm, contained in a
     `codemode` submodule with its own go.mod — the settled bedrock shape — so
     the root module stays stdlib + `golang.org/x/*`. Pre-decided, as the
     Codex WebSocket module was: if the slice meets cgo, a lost target or a
     shape change, that is when it becomes a CONSULT. `packages/mcp`'s one
     dependency, `cross-spawn`, is Node's Windows spawn shim; `os/exec` covers
     it, so take nothing.
  6. Sequencing, Scope queue rows 20-24: 20 (the tool orchestration core)
     first, because MCP, codemode and tool_search all stand on it; then 21
     (MCP), 23 (tool_search), 22 (codemode). 24 (virtual models) depends on
     none of them.

- **2026-09-03 — GOVERNING: the port is a MIRROR of upstream. Harness shape (b)
  is OVERRULED in favour of (a). Breaking the port's public Go API is not a
  cost that needs weighing.** Owner, verbatim: *"our repo should be a mirror
  repo, but in go. we can in our monorepo bundle a new equivalent of chord. then
  integrate that into wherever it is used and is relevant. then cleanup all the
  things that were removed. no backwards compatibility when the upstream didn't
  maintain it themselves. mirror image, maximum parity, with go affordances per
  usual. breaking is not an issue. backwards compat is not an issue."*

  Made in response to the 2026-09-03 drift, where upstream fast-forwarded `main`
  onto its long-lived `dev` branch: 338 first-parent changes, +90,866/−24,426,
  a new published package (`@earendil-works/chord`), `protocol`/`client`/`server`
  rebuilt on service-addressed routing, and the deletion of eleven files whose Go
  counterparts this port had shipped under tags through `v0.84.20`.

  What it settles, and what triage may therefore never re-ask:
  1. **Layout mirrors upstream's packages.** The recorded shape (b) — keep
     `coding/` as the port's harness and port only the delta — is dead. It bought
     cheapness at the price of a layout that drifts from upstream's, and the
     owner has priced that trade the other way. `chord/` becomes a Go package in
     this monorepo, and the durable runtime grows beside `coding/` (upstream's
     `agent/src/harness` until `7fd478a2e` deleted it; `packages/durable` now).
     Note what mirroring actually requires here: upstream runs the durable and
     coding-agent forks side by side with zero cross-imports, so the mirror
     keeps **both** — see "Durable shape" below before assuming a merge.
  2. **Upstream deletes, we delete.** No shims, no aliases, no deprecation
     window, no keeping a symbol because a tag published it. The 2026-08-19
     revert ruling's "unless a cut tag already published it" carve-out is
     **withdrawn** — it was the last thing standing between the port and this
     ruling, and it no longer holds.
  3. **An API break is not an escalation.** Do not open a `decide` to ask
     whether breaking is acceptable, and do not propose staging one.
  4. **"Mirror" is architectural, not lexical.** The standing formula still
     governs the how: Go's idioms and upsides, not transliterated TypeScript.
     Where upstream's shape exists only to satisfy TypeScript or the Node
     runtime — Promise chains, `AbortSignal` option bags, structural types,
     `undefined`-vs-absent, module-graph tricks — the mirror does the equivalent
     thing idiomatically. A Go file that reads like translated TS is a failed
     mirror, not a faithful one.
  5. **Irrelevance in Go is not a scope question.** Owner, verbatim: *"on the
     bundling, if its irrelevant in go, don't include it. simple as."* Chord's
     `bundler.ts` and `node/bundle*.ts` bundle JavaScript facet plugins with
     esbuild; this port has no JS extension runtime, so they have no subject and
     are simply not mirrored. This is a **triage call, not a CONSULT** — where a
     construct's whole purpose is absent in Go, drop it and say so in the cycle
     entry. Reserve E2 consults for things the port genuinely needs and cannot
     reach with stdlib + `golang.org/x/*`.

- **2026-09-02 — the boy-scout rule.** Do not leave an old bug to rot because it
  predated the change you are porting: a pre-existing defect surfaced while
  porting is fixed in the same cycle, not filed as debt and deferred. **The
  boundary drawn the same day:** the rule yields where the repair means changing
  a subsystem's shape and carries its own parity surface — the parallel
  `tool_execution_end` ordering divergence (**D2**) was recorded and NOT fixed on
  exactly that ground. Fix in place when the fix is local and provable; record it
  with its cost stated when it is not. **This voids every "not folded into this
  cycle per the standing practice" deferral written before it.**

- **2026-09-02 (`23842b1e6`) — `core/http-dispatcher.ts` is host surface;
  `n/a`.** Ruled on substance, and this **replaces** the mechanism-only grounding
  of the four earlier `n/a`s on this file (`91050859`, `a93f0666`, `2117b61c`,
  `14551e769`), which rest on "Go uses `net/http`" — a statement about mechanism
  that does not reach the substance of any change. Do not inherit them.
  Structural ground: every non-test importer is host surface (`cli.ts`,
  `main.ts`, `rpc-entry.ts`, `core/settings-manager.ts`, two `modes/interactive`
  files) and the module is re-exported from neither package index; it is also
  process-global undici configuration, i.e. packaging. **Re-verify the importer
  set before reusing this — the only-consumers clause fires only while every
  consumer stays host.** Add to E1's derived list.

- **`core/auth-storage.ts` is E1 host surface, no Go analog** (`f8bec25f`, then
  `d2be68dbe`, 2026-08-02). The port takes an injected `ai.CredentialStore`
  (`ai/auth_types.go`) and deliberately does not port the host-side on-disk
  credential store, its process-shared read cache, or its coalesced in-flight
  reload. Add to E1's derived list — it is absent from the exclusion table, which
  this document declares exhaustive, so the next touch would otherwise default IN
  or open a `decide`.

- **2026-09-01 (`62835ea81`) — the ctx-passthrough seam is settled; resolve with
  the formula, do not re-escalate.** "Use `ctx.cwd` for cwd-sensitive tools" is
  `port` with an EMPTY Go delta, not `n/a`. Do not re-cite E1's only-consumers
  clause here: `wrapToolDefinition` takes its factory from host code, but its
  *caller* is `core/agent-session.ts`, which wraps both `customTools` and the
  built-in definitions — ported SDK surface — so the consumer set is mixed and
  the clause cannot fire. The verdict rests on the change being a provable no-op.
  **Two generalizations:** follow a supplier chain to its CALLER, never to the
  first factory site — the question is who decides a context is installed, not
  who installs it; and prefer a no-op grounding to a category grounding, because
  a no-op survives a boundary rewrite.

- **Two verified-and-rejected parity findings; do not re-raise.** (1) The 15s
  OAuth refresh bound belongs to `resolveStoredOAuth` only
  (`ai/auth_resolve.go:203`); the second refresh site
  (`ai/models_runtime.go:962`) is unbounded upstream too, so bounding it would
  invent a limit pi lacks. (2) `publishProviderModels` returning an *error* on
  cancel is correct: upstream returns `raceWithAbortSignal(queued, signal)`, so
  the promise the provider awaits rejects on abort and only the inner `queued`
  resolves false. Both look like bugs to a fresh reviewer and have each been
  filed once.

- **`defaultTools` tripwire.** pi's `defaultTools` setting gives an initial active
  *built-in* tool selection decoupled from the allowlist — a capability Go's
  `SessionOptions` cannot express. It is reachable only through the settings
  file, so `4d9aa837c` / `541045ae0` were `n/a`. **Tripwire: the first upstream
  commit that surfaces `defaultTools` as a `createAgentSessionOptions` field
  (published SDK surface) is `port`**, with a new `SessionOptions` field seeding
  `resolveTools`' initial built-in set without populating the allowlist.

- **2026-08-31 — GOVERNING: the owner's standing formula decides dependency
  questions; E2 escalates only for cgo, a target loss, or a shape change.** Owner,
  verbatim: *"follow upstream in terms of impl, engineering and ergonomics by
  understanding the motivations. find the go equivalent. implement."* That is a
  decision procedure, not a preference, and it supersedes the reflex to escalate.
  As a procedure:

  1. **Establish what upstream actually does, at the pin.** Not from this ledger,
     not from the consult text — from `git show <pin>:<path>`. Three of the first
     three E2 consults were written against premises that were false by the time
     they were asked: session-backends was said to need `better-sqlite3` (upstream
     had moved to builtin `node:sqlite` and declares **zero** sqlite deps), Bedrock
     was said to favour hand-rolling (true of the signer, which is a third of the
     work, and false of the credential chain, which pi does not implement at all),
     and Codex was said to need "zstd decompression" (there is none — no
     `Accept-Encoding`, no response decode; it is severable request-body
     compression). A stale premise is the normal case, not the exception.
  2. **If upstream took no dependency, take none.** The Go question is then
     "what is the Go equivalent of their builtin or their fallback", and the
     answer is usually the stdlib or simply doing without, exactly as upstream
     does on every non-Node runtime.
  3. **If upstream took one, take the Go equivalent — and reproduce their
     containment, not just their dependency.** Upstream's containment is
     expressed in whatever mechanism their ecosystem gives them (a lazy
     variable-specifier import so bundlers cannot follow; a package split so the
     core does not pull native code). Go has no bundler, so the equivalent
     mechanism is the module boundary. Contained upstream → submodule here.
     Uncontained upstream → root is fine.
  4. **Escalate only when the Go equivalent is materially worse than upstream's
     position**, which means exactly three things: it requires **cgo**, it
     **costs supported build targets**, or it is large enough to **change the
     port's shape**. Binary size alone is not an escalation — record the measured
     number and decide. Measure marginal cost against the **real `cmd/pi`**, never
     against hello-world, which links neither `net/http` nor `crypto/tls`.

  Consequence for triage: a third-party dependency question is an ordinary
  decision with a recorded ruling, like every other parity gap resolved by the
  standing formula. It is not a `decide`, and it does not wait on the owner.

- **2026-08-31 — the Codex consult is answered NO DEPENDENCY REQUIRED TO SHIP;
  zstd takes nothing, and the WebSocket module is deferred to the WS slice and
  pre-decided as `github.com/coder/websocket` in the ROOT module.**

  **The premise was wrong.** The consult said Codex "needs a WebSocket transport
  and zstd **decompression**". There is no decompression: `git grep -i
  'accept-encoding\|decompress'` over `packages/ai/src` at the pin returns
  nothing, and the response is read as `text/event-stream`. It is request-body
  **compression**, on the SSE path only; the WebSocket transport sends
  uncompressed JSON. The distinction decides the entry — a decoder is a
  correctness requirement, an encoder is an optimization.

  **zstd — take nothing.** Upstream takes no package for it: zstd is
  `process.getBuiltinModule("node:zlib")` → `zstdCompressSync`, and it is
  severable by construction — `compressRequestBodyZstd` returns `null` when
  unavailable, the caller does `sseBody = compressedBody ?? bodyJson`, and the
  `content-encoding` header is set only on success. Every browser/Vite build
  already takes that path. Upstream pays zero for zstd; Go would pay 264 KiB and
  a supply-chain entry for a bandwidth optimization on the *fallback* transport.
  Parity risk is near zero and was checked rather than assumed: `difftest/`
  captures via `onPayload`, which upstream fires on the body object **before**
  `JSON.stringify` and long before compression, so zstd is structurally invisible
  to the port's fidelity harness.

  **WebSocket — deferred, not declined.** Ship SSE first. An SSE-only adapter is
  an upstream-defined runtime state rather than a parity gap: `transport: "sse"`
  has its own `prompt_cache_key` affinity path, upstream ships a live e2e test
  for it, and an explicit `transport: "websocket"` falls back to SSE when the
  runtime lacks one — emitting `provider_transport_failure` with
  `fallbackTransport: "sse"` and the literal message "WebSocket transport is not
  available in this runtime". The Go port emits the same diagnostic and is
  faithful.

  **When the WS slice lands, the module is `github.com/coder/websocket`, in the
  root.** `golang.org/x/net/websocket` is **disqualified on capability, not
  policy** — it is already inside the allowlist, so policy was never the binding
  constraint. Its entire message API (`Codec.Receive`) has no continuation-frame
  accumulation. Measured by execution against an independent server: one
  4,000-byte message sent in 4 fragments arrived as **5 separate `Message.Receive`
  results**, and `JSON.Receive` failed with `unexpected end of JSON input`;
  `Conn.Read` does span fragments but reports no message boundary, so a JSON
  event stream cannot be delimited from it. Codex's WS transport is exactly a
  stream of discrete JSON events, and the failure is server-controlled and
  intermittent — it works until the backend fragments. `coder/websocket`
  reassembled the same message correctly, dials through the caller's
  `*http.Client` (so it inherits `ai/providers/retry.go`'s
  `Proxy: http.ProxyFromEnvironment` for free — proxy support is a documented pi
  feature, and hand-rolling would regress it), has **zero transitive requires**,
  is cgo-free, and builds on all 12 supported targets. Measured on the real
  `cmd/pi` (linux/amd64, `-s -w`): **+92 KiB, 1.009×**; zstd would have been
  +264 KiB, 1.025×.

  **Why this departs from the Bedrock submodule shape**, as that ruling requires
  a departure to be stated. Magnitude: 92 KiB against the 3.12 MiB already
  accepted for Bedrock, while the submodule's price — a two-step tag ritual every
  release plus silent rot with no CI — is fixed and recurring. Structure: Bedrock
  severs cleanly because AWS owns *both* halves, wire and credentials; Codex's
  credential half is **pi's own OAuth**, which is entry 1, root-module and
  stdlib-only. A `providers/codex` submodule would split one adapter across a
  module boundary with the root owning half of it.

  **Sequencing:** entry 10 is **blocked on entry 1**. Codex is OAuth-only —
  `options.apiKey` *is* the OAuth access token, there is no API-key path — and
  the port's `OAuthAuth`/`LazyOAuth` seams have zero implementers. The
  dependency question must not hold the entry's ~1,000 lines of business logic
  hostage; it no longer does.

  **Tells that flip the zstd half to "take klauspost" as a correctness
  requirement**, worth one grep per cycle: upstream adds an `Accept-Encoding`
  header, `compressRequestBodyZstd` loses its `return null` branch, or any
  response-side decode appears.

- **2026-08-31 — the Bedrock consult is answered TAKE `aws-sdk-go-v2`, CONFINED
  TO A SUBMODULE: `github.com/sky-valley/pi/providers/bedrock`, own tag series,
  root module untouched.** This is the first ruling to admit a non-`golang.org/x`
  module into the port at all, and it is admitted *outside* the root module.

  **Why not hand-roll.** The 2026-08-27 framing ("~500 Go lines, stdlib only")
  priced the signer and nothing else. A trimmed SigV4 plus an eventstream decoder
  is plausibly 600–900 Go lines — the SDK's own are `signer/v4` 1,197 +
  `signer/internal/v4` 528 + `eventstream` 1,353 = 3,078 — and that is the cheap
  third of the job. The expensive part is credentials, which pi does not
  implement: it contains **no credential-resolution code**, delegating entirely
  to the SDK default chain. `packages/coding-agent/docs/providers.md` advertises
  `AWS_PROFILE`, ECS task roles and IRSA as supported Bedrock credential sources,
  and `AWS_ENDPOINT_URL_BEDROCK_RUNTIME` likewise appears in zero lines of pi
  source. All of it is free only because the chain is linked in. The Go
  equivalent of that surface is `config` 7,297 + `credentials` 2,970 + `imds`
  1,752 = **12,019 LOC**, and the sharpest edge is not EKS but **SSO** — the
  `~/.aws/sso/cache` token store and OIDC refresh, i.e. the enterprise laptop
  path. Lambda alone would survive a hand-roll, because it injects static env
  keys. So hand-rolling does not buy independence; it buys a documented-feature
  regression.

  **Why the root module still must not carry it.** This follows upstream's own
  engineering rather than departing from it. Upstream *took* the AWS SDK
  (`@aws-sdk/client-bedrock-runtime` + `@smithy/node-http-handler`, declared in
  `packages/ai`), then deliberately quarantined it: `bedrock-converse-stream.lazy.ts`
  loads the implementation through a **variable specifier** so bundlers cannot
  follow the import into the Node-only SDK, with a `setBedrockProviderModule`
  override for the Bun binary build. Take the dependency; do not let it reach
  everyone. Go has no bundler, so the module boundary is the mechanism that
  expresses the same intent.

  **Verified in a three-module prototype, not argued:** root `go list -m all`
  contains **0** `github.com/aws/` modules and `go.sum` stays at **4 lines**; the
  submodule builds and carries 6 aws modules; `internal/policy/deps_test.go`
  stays **green** on the root, so this shape needs no exception to the gate
  landed the same day. Marginal binary cost, measured on the real `cmd/pi` at
  linux/amd64 `-s -w`: **10,674,338 → 13,951,138 bytes, +3.12 MiB (1.31×)** with
  the full credential chain — and only for consumers who opt in. The earlier
  "5.5× blowup" figure was measured against hello-world, which links neither
  `net/http` nor `crypto/tls`; pi already pays for both.

  **Scope note:** roughly **1,021 of the ~1,459 upstream lines is business logic**
  — message conversion, thinking payloads, GovCloud display omission, the
  byte-stable error prefixes `agent-session` string-matches, diagnostics, stop
  reasons. That work is identical under every option, so the dependency question
  governs about a third of the entry and must not be allowed to hold the other
  two thirds hostage.

  **Known risk — the submodule rots silently, because there is no CI.** Only the
  root is built each cycle, so a change to `ai`'s `ApiProvider`, `StreamOptions`
  or the assistant event-stream contract leaves root green while nothing compiles
  `providers/bedrock`. Tells: `go build ./...` inside the submodule fails at a
  pin advance, `go list -m -u github.com/sky-valley/pi` there reports the root
  requirement behind the newest root tag, or a cycle tags `v0.8x.NN` with no
  matching `providers/bedrock/v0.8x.NN`. Mitigation follows the enforcement
  correction already on record — not a `CGO_ENABLED=0` build, which is
  structurally useless, but a per-module build plus a dependency-set assertion
  (zero `^github.com/aws/` in root, non-zero only in the submodule), extending
  `internal/policy/deps_test.go` when the submodule actually exists. Absent CI it
  is a release-checklist step run at each pin advance.

- **2026-08-31 — SQLite: when the port needs it, the driver is
  `modernc.org/sqlite`, in a `github.com/sky-valley/pi/backends/sqlite`
  submodule with its own tag series, never in the root module.** Asked first
  for `packages/session-backends`, which `7fd478a2e` deleted (Scope queue row 7
  closed); it now governs the SQLite storage on row 8 — durable's
  `storage/sqlite/**`, whose drivers `c268154ca` moved into chord's `./sqlite`,
  `./sqlite/node` and `./sqlite/cloudflare` exports. Upstream still takes no
  sqlite package: the node driver is Node's builtin `node:sqlite`, and the
  cloudflare one adapts a Durable Object's `ctx.storage.sql`, which has no
  meaning in Go (dropped when row 8 lands).

  **The merits, established by EXECUTING a probe against both drivers:**
  `modernc.org/sqlite` v1.57.0 (SQLite 3.53.3) passes every exotic construct
  the upstream schema used — FTS5 external-content with `content_rowid`, the
  `trigram remove_diacritics 1` tokenizer, the `ai`/`ad`/`au` sync triggers,
  `VALUES('rebuild')`, `bm25()` + `MATCH`, conditional `UPSERT … RETURNING`,
  nested `SAVEPOINT`/`ROLLBACK TO`, `WITHOUT ROWID`, WAL and `BEGIN IMMEDIATE` —
  **with no build tags**. `mattn/go-sqlite3` needs cgo *and* a non-default
  `-tags sqlite_fts5`, failing at runtime with `no such module: fts5` without
  it. Measured cost of putting the driver in the root: non-stdlib modules
  **2 → 11**, binary **13.9 → ~21.9 MB**, and the loss of the dragonfly,
  solaris, illumos and aix targets that build clean today. Re-run the probe
  against durable's schema at the sha when row 8's storage slice opens. Land
  the in-memory backend in the same slice, so the storage seam never ships
  with zero implementers.

  **Correction to the enforcement story, worth more than the ruling itself.**
  The obvious no-cgo check does not work: adding `mattn/go-sqlite3` and
  building with `CGO_ENABLED=0` **succeeds**, because mattn ships a
  build-tagged stub that fails only at runtime ("requires cgo to work. This is
  a stub"). And "assert no package has `CgoFiles`" is blind for the same
  reason when it runs with cgo off (`mattn/go-sqlite3 v1.14.50`: `cgofiles=0`
  under `CGO_ENABLED=0`, `10` under `CGO_ENABLED=1`). The gate that works
  asserts the dependency set, and any cgo check forces `CGO_ENABLED=1`.
  **Implemented 2026-08-31** as `internal/policy/deps_test.go` — two
  independent tests (allowlist, cgo), both proven to fail against a real
  violation before landing, the cgo one against third-party *and* first-party
  `import "C"`. `env/internal/policy` follows the same shape for the env
  submodule.

- **2026-08-27 — scope is decided by EXCLUSION TESTS, not by a path list; the three
  tests are in "The scope boundary" above and they are authoritative over
  every list in this repo.** This is the structural answer to a failure the
  ledger had recorded six separate times without naming: the boundary was drawn
  on paths, and upstream refactors move files across paths. Evidence, all
  already in this file — host→SDK relocations (2026-06-23, 06-25, 07-17), a
  type's home moving into a brand-new package (08-06), an exclusion becoming a
  published npm artifact (08-07), a carve-out outliving the directory it named
  (08-25), and the 2026-08-22 sweep rewrite independently concluding that "some
  real exclusions are unexpressible as paths at all." **Twelve of sixteen scope
  rulings resolved a path INTO scope**. The other four (2026-06-12 trust,
  2026-06-24 null headers, 2026-07-30 resource-loader, 2026-08-05 harness) all
  DECLINED to bring something in; **not one ruling has ever moved surface that
  was already in scope back OUT**, and two of those four were themselves
  reversed IN later — null headers after 41 days, the harness after two. So a
  list of exclusions was a lagging indicator being maintained as though it were
  a contract. Consequence for triage: when a list and a predicate
  disagree, the predicate wins and the list is fixed in the same commit — and a
  hunk no predicate excludes is IN scope by default. This ruling does not move
  any single boundary by itself; it changes what a boundary IS.

- **2026-08-27 — the host seam replaces the TUI / modes / extensions / cli /
  settings / packaging entries as a single structural exclusion, and a commit
  spanning it never escalates on account of its host half.** These were seven
  separate list entries describing one thing: pi's host application. Stated as a
  seam it is self-maintaining — a new host file is host surface on the day it
  appears, with nothing to add to a list. **This is a restatement, not a
  boundary change**: nothing moves in or out, and the TUI's exclusion is
  reaffirmed on its merits (16,966 LOC of implementation, 34,144 with
  upstream's own tests; 101 commits touching it in 90 days yet
  the sole cause of only 4 mixed commits; zero defects; and no oracle — a
  request body is a value you can diff, an escape-byte stream interpreted by a
  terminal is not). `modes/**` is a further 20,291 LOC and 56 sole-cause mixed
  commits; the pair costs ~95 port-cycles to take on. The cost it removes is
  per-commit hunk-reading that ended in `n/a` ~65% of the time.

- **2026-08-27 — `go.mod` decides adapter scope. Azure, Mistral, Vertex, Radius
  (+ `radius-config`) and the whole OAuth token-acquisition tree are IN scope
  and queued. Bedrock and Codex are OUT for as long as the go.mod policy holds.** This **supersedes the 2026-07-14 ruling** insofar as that ruling
  put the Radius provider and its host wiring out: `providers/radius-config.ts`
  is reachable through pi-ai's `"./providers/*"` exports wildcard, i.e.
  published SDK surface, which is the exact fact that ruled the Cloudflare
  binding IN on 2026-08-11 — and the 2026-08-22 tripwire had already recorded
  that "daylight in the ruling text," noting it was spared a `decide` only
  because `packages/ai` had no delta that range. It is closed now rather than
  when it fires. The OAuth tree is the highest-value item and is not really "an
  excluded provider" at all: `OAuthAuth.Refresh`/`ToAuth` and `LazyOAuth` are
  **already-ported seams with zero implementers**, so Anthropic Pro/Max,
  Copilot, OpenRouter, Kimi and xAI subscriptions are unreachable from Go
  today — and closing that needs no dependency the port does not already have.
  The host-side *env-override population* machinery (2026-06-17) and the Radius
  HOST wiring (`core/model-registry.ts`, `core/resolve-config-value.ts`,
  `core/radius.ts`) stay OUT under **E1's only-consumers clause**, not under the
  reachability default, and are named in E1's derived list and in the out-table.
  `core/model-resolver.ts` is the exception and must NOT be dispatched from a
  diffstat: it is partly ported (`defaultModelPerProvider` → `coding/resolve.go`)
  and sits in the split-by-HUNK table instead. The queue entry covers the
  `packages/ai` half only.

- **2026-08-27 — image generation is IN scope and queued.** It was a
  founding-day list entry with **no recorded reasoning**, which is precisely why
  it kept regenerating the question: a triager had nothing to apply.
  `packages/ai/src/index.ts` carries `export * from "./images-models.ts"`, so
  `ImagesModels` / `createImagesModels` / `createImagesProvider` sit on the
  **root** export of `@earendil-works/pi-ai` — strictly stronger reachability
  than the `./api/*` wildcard that decided 2026-08-11. Under predicate 2 it was
  never out. `image-models.generated.ts` joins the catalog-regen surface;
  `scripts/generate-image-models.ts` becomes `port-but-CATALOG-ONLY` like its
  sibling.

- **2026-08-27 — project trust: a gate is in scope exactly when the port has the
  thing it gates, and any new project-local read must ship WITH its gate.**
  This **supersedes the 2026-06-12 ruling in part**. That ruling rested on three
  criteria, the third being "verified not to change behavior of ported surface";
  that criterion stopped holding — not through an upstream commit but because
  **the port grew the consumer**. `coding/session.go` called `LoadSkills(cwd)`
  unconditionally, and `coding/resources.go` scanned `<cwd>/.pi/skills`, a
  directory upstream reaches only inside `if (projectTrusted)`
  (`package-manager.ts:2417`) and answers *untrusted* for a UI-less host
  (`project-trust.ts`). The port answered *trusted*: a parity inversion on a
  security default, in public MIT code, letting a hostile repository author part
  of the system prompt. Fixed in `873e35a` with the gate defaulting untrusted
  and `SessionOptions.TrustProject` as the opt-in.
  **The load-bearing half of this ruling is the corollary**, and it is a rule
  that would have caught the regression on the day it shipped: *whenever the
  port adds any new project-local read — anything under `<cwd>/.pi/**` or an
  ancestor `.agents/**` — that same change must carry the gate. A new reader
  shipping ungated is a defect, not a scope question.* The trust *prompt*,
  selector and store stay out under E1 (asking the user is host surface); the decision and the gate are in. Ancestor `<project>/.agents/skills`
  discovery remains unimplemented (2026-08-18) and `TrustProject` does not
  enable it — when it is implemented, it ships gated.

- **2026-08-27 (evening) — if it is part of the pi SDK, the port supports it; a
  third-party dependency is a CONSULT, not a reason to say no.** Owner ruling,
  overturning the `go.mod`-decides form of E2 written earlier the same day.
  That rule made "would this add a `require` line?" an automatic exclusion and
  put `amazon-bedrock` and `openai-codex` permanently out — which was **the port
  drawing its own boundary instead of following pi's**, the exact failure this
  rewrite exists to stop. A dependency question is a real question, but it is
  the owner's to answer per case, not a standing no.
  **Effects:** the boundary now has TWO exclusion tests (E1, E3), not three.
  Bedrock and codex return to scope as queue entries with open consults, each
  stated concretely enough to answer — bedrock may need no dependency at all
  (SigV4 and `vnd.amazon.eventstream` are both hand-rollable against stdlib),
  codex realistically needs `klauspost/compress` for zstd. The session-backends
  sqlite question (entry 7) becomes the same kind of consult rather than a
  precondition for the entry surviving. The stdlib-plus-`golang.org/x/*`
  preference stays as a stated preference and a thing to weigh, not a gate.

- **2026-08-27 (evening) — the durable runtime is FUNDED (ruled as "harness is
  in").** Scope queue entry 8 is an active drain, not a parked item, and triage
  carries its backlog as ordinary queued deltas; its shape is the 2026-09-03
  mirror. **The subject moved twice, the funding did not:** the Pico kernel
  left `packages/agent/src` for the new `packages/durable` package
  (`080160162`, 2026-09-18), and `7fd478a2e` (2026-10-01) deleted
  `packages/agent/src/harness/**`, `search/**`, the harness subpath exports and
  `packages/session-backends`, leaving pi-agent-core as `agent.ts`,
  `agent-loop.ts`, `proxy.ts`, `stream-fn.ts` and `types.ts`. **Applied
  2026-10-19:** the Go mirror of the deleted trees is gone (`0e4f9e1`: the
  harness-only compaction `retainedTail`), and `coding/execenv.go` is NOT
  deleted, because its upstream source moved rather than died — it is
  `packages/durable/src/env/{index,node}.ts` (published `./env`, `./env/node`),
  re-pointed in `8adf788`. Entry 8 is now `packages/durable`.

- **[AMENDED 2026-08-27] 2026-08-25 — the `pi-triage` skill's `port` definition is the single list of
  in-scope trees, and this ledger is authoritative over it.** Closing an item
  carried OPEN since 2026-08-22. The skill's verdict-assigning text named three
  trees while these Rulings had put five more in scope (protocol, client, server,
  telemetry, session-backends), and a second, correct map sat further down the
  same file — so the skill held both the wrong answer and the right one. It never
  bit only because those trees happened not to change. **Not a boundary change:**
  no tree was added or removed, the definition was made to match rulings already
  given. The duplicate map is gone; there is now ONE table, in the verdict rules.
  If the table and this file ever disagree again, this file wins and the table
  gets fixed.


  > **AMENDED 2026-08-27.** The mechanism this ruling installed — one
  > authoritative LIST — is superseded by the three exclusion tests in "The
  > scope boundary". Its *substance* stands: this ledger is authoritative over
  > the skill, and there must never be two copies of anything. Read "single
  > list" as "single source of truth", which is now the tests.
- **2026-08-19 — an upstream REVERT is ported like any other change, even when
  it removes exported Go API the port shipped days earlier.** (re: `3a0b9a3ee`
  reverting `2509b5c03`, which the port had landed the previous day as
  `0f0b461` + `b548506`.) Triage must not treat "we just built this" as a
  reason to keep it, and must not escalate the API removal as a `decide`.
  **The deciding fact is that the port's public surface is downstream of pi's,
  not a commitment of its own.** `BuildProviderContext`,
  `Agent.BuildProviderContext` and `ContextPipeline` existed for exactly one
  reason — to mirror `2509b5c03` — so once upstream withdrew it, keeping them
  would have *created* a divergence rather than avoided one. The pi-sync hard
  rule "anything that would change the public Go API → escalate" aims at the
  port diverging from pi under its own steam; following pi back is the rule's
  purpose, not its exception.
  **Bounded by the release line.** This was safe to do silently because the API
  was never released: it landed after `v0.84.18` and this cycle crossed no
  release tag, so no consumer could have depended on it. **If a future revert
  targets surface that a cut tag already published, that IS a `decide`** — the
  question stops being "what does pi do" and becomes "what did we promise" —
  and the escalation should offer keeping the Go symbol as a deprecated
  no-op-forwarding shim until the next minor.
  **Verify the un-port is exactly the revert, no more.** The 2026-08-19 cycle
  proved it by byte-comparing `agent/loop.go` and `agent/agent.go` against
  `b79c9e6` (the pre-port parent) — identical — and by diffing `go doc -all`
  across the change to confirm the exported delta was exactly the three
  identifiers upstream removed, with no remaining callers anywhere including
  `examples/` and `cmd/`. Do that comparison every time; a revert is the one
  shape of port where "restore the old file" is checkable exactly.
  **Test coverage does not revert with the code.** The un-port deleted a test
  that pinned four properties; the replacement initially covered two, and the
  gap was invisible to the suite. When a revert removes a test, re-establish
  what it pinned through whatever path survives before shipping.

- **[AMENDED 2026-08-27] 2026-08-18 — `.agents/skills` discovery: the USER directory is IN scope
  (port it, as backlog); the project-ancestor directories stay `n/a` under the
  trust ruling.** (re: `5e11f6586` "load nested markdown skills", which only
  widens `collectSkillEntries` for mode `"agents"`.) Deliberately NOT escalated
  as a `decide`: the owner's **standing formula** (2026-08-11) already answers
  it, and re-asking would be re-litigating. Full pi SDK functionality as
  represented in Go; deciding fact = **published, independently reachable
  surface**.
  **The user half is in scope.** `collectAutoSkillEntries(join(homedir(),
  ".agents","skills"), "agents")` is unconditional — no gate, no runtime
  dependency, plain filesystem enumeration — and it feeds the same `loadSkills`
  whose Go counterpart (`coding/resources.go` `loadSkillsFromDir`) is already
  ported and already feeds the ported system prompt. That makes this a **parity
  gap inside a ported function**, not a boundary question.
  **The project half is not.** `collectAncestorAgentsSkillDirs(cwd)` is gated on
  `settingsManager.isProjectTrusted()`, and project trust is on the non-port
  list (2026-06-12) — the same fact that decided the resource-loader accessors
  (2026-07-30).
  **Recorded as a pre-existing gap, not this cycle's work.** Agents-mode
  discovery predates the port: it landed upstream in `39cbf47e4` (2026-02-20),
  before the port started (2026-06-08). So `5e11f6586` itself is `n/a` — a no-op
  for the `"pi"` mode the port implements — and the user-dir port is backlog.
  When it lands, implement HEAD semantics directly: in mode `"agents"` a NESTED
  `.md` counts and a ROOT-level `.md` does not (the mirror image of `"pi"` mode),
  `SKILL.md` still stops recursion, and the agents directory carries its own
  baseDir (`~/.agents`) for relative-path resolution.
  **Landed the same day in `d7f4daf`**, implementing HEAD semantics directly:
  `~/.agents/skills` is scanned last (upstream's own position among its four
  discovery calls), in agents mode, and since names dedup first-wins it can only
  ADD names no pi directory already resolved. Three mutations verified red.
  Triage from here: `package-manager.ts` skill-discovery commits are judged
  against BOTH modes now; the ancestor `<project>/.agents/skills` dirs stay `n/a`
  while project trust is unported.


  > **AMENDED 2026-08-27 — the trust legs below are DEAD; do not cite them.**
  > Every sentence in this ruling that grounds the project-ancestor `n/a` on
  > "project trust is on the non-port list" or "while project trust is
  > unported" is false since `873e35a`: the gate IS ported
  > (`SessionOptions.TrustProject`, `LoadSkillsWithTrust`).
  > **Corrected disposition:** ancestor `<project>/.agents/skills` discovery is
  > IN scope and has no Go home, which under the rewritten boundary is a
  > **Scope queue** matter, not an `n/a` — it is folded into queue entry 3's
  > neighbourhood as a one-file item and ships GATED when built, per the
  > 2026-08-27 project-trust corollary. Marking it `n/a` would re-create exactly
  > the "in scope, no home, called n/a" pattern the queue exists to end.
- **2026-08-11 — a transport is not out of scope for being runtime-specific.**
  (re: `230029078`, the Cloudflare AI-binding gateway transport, #7901.) The
  surviving rule: **triage must not re-escalate a transport merely for depending
  on a runtime Go does not target — that axis is settled.** A genuinely new
  question would be a transport that changes the `ai.HTTPDoer` seam itself. The
  deciding fact was published, independently reachable surface (pi-ai's
  `exports` map carries a `"./api/*"` wildcard), and latency-pending-a-runtime
  was judged not to matter.

  **Its subject was replaced, and the port followed on 2026-10-19 (`602450c`).**
  Upstream deleted `packages/ai/src/api/cloudflare-gateway-binding.ts`
  (`55adba4f2`) for `api/cloudflare-ai-binding.ts`, a plain binding fetch
  (`AiBinding`, `createAiBindingFetch`, the auth sentinel
  `"cloudflare-gateway-binding"`). The translating shim
  `ai/providers/cloudflare_gateway_binding.go` is deleted and the binding fetch
  is ported as `ai/providers/cloudflare_ai_binding.go` (`AIBinding`,
  `CreateAIBindingFetch`, `CloudflareGatewayBindingAuthSentinel`) — latent, as
  pi's is outside a Worker.

- **2026-08-07 — a package published to npm is SDK surface, whatever its
  maturity.** (re: `6fb2d766a`, the Harness factory.) The deciding fact was the
  npm registry, not the source tree: `@earendil-works/pi-session-backend-sqlite-node`
  0.84.0 and 0.84.1 were the first releases to ship a harness-v2 component as an
  independently installable artifact, and `pi-agent-core@0.84.1` exported the
  harness API, so both trees were reopened IN. Both are deleted upstream since
  `7fd478a2e`; what survives is the rule, and its corollary: port against the
  published npm surface, which carries the stability claim, rather than
  head-of-churn.

- **2026-08-06 — the telemetry package is IN scope** (re: `04d6447f7` +
  `6b461b75b`, `@earendil-works/pi-telemetry`). Owner call (noam): **port the
  telemetry as well.** Scope as ported, widened 2026-10-19 by `48909d987` and
  `2ec55d808` (`061629c`, `7fedbfa`, `32eca5d`): the top-level Go `telemetry`
  package — `Context`/`Span` (callback-scoped `StartSpan`;
  `AddEvent`/`SetAttributes`/`SetStatus`/`AddLink`), `SpanOptions` with links,
  the `Metrics` and `Propagation` capabilities with their no-op forms,
  `NoopContext` (a span, as pi's `NOOP_TELEMETRY_CONTEXT` is), the in-memory
  recorder, the schema DATA (`telemetry/schema.go`, `NewTypedMetrics`), and
  pi's adapter conformance suite (`src/testing/**` → `telemetry/telemetrytest`,
  `348aa86`); chord's context member (`chord.Telemetry`, `WithTelemetry`, `TraceIn`); and
  `ai.ProviderRequestOptions.Telemetry telemetry.Span` (renamed from
  `TelemetryContext`), under which `Models` emits pi's `pi.ai.request` /
  `pi.ai.poll` spans, events and metrics (`ai.TelemetrySchema`). **Excluded:**
  only the schema's TypeScript type inference (E3). The 2026-08-06 text
  excluded the whole schema half as "compile-time machinery whose only consumer
  is the unported agent harness"; that stopped holding when pi-ai began reading
  `AI_TELEMETRY_SCHEMA` at runtime. Going forward: commits to the runtime
  contract or the schema data are `port`; commits to the inference typing are
  `n/a` (E3); durable's span catalog (`DURABLE_TELEMETRY_SCHEMA`) is row 8.
  One Go-only contract rides it: every `Context`, `Span`, `Metrics`,
  instrument and `Propagation` must be safe for concurrent use (documented on
  each; `telemetrytest`'s `concurrency` group checks it under `-race`).

- **2026-08-04 — null-`ProviderHeaders` suppression is now IN scope; port it**
  (re: `a24fb9e96` "preserve auth header deletion markers", #7539). Owner call
  (noam): **port it.** This closes the 2026-06-24 deferral on its own terms —
  that ruling declined `Record<string,string|null>` null-suppression explicitly
  *"Revisit only if a consumer needs to suppress a default header"*, and this
  commit is that consumer arriving: upstream's host stops stripping nulls and
  passes `ProviderHeaders` through intact, with a cloudflare-compat test. The
  hunk itself is in `coding-agent/src/core/model-registry.ts` (host), so it is
  not `port` by path — it is `port` because it fires the named trigger. The
  resulting public Go API change (`StreamOptions.Headers` / `Model.Headers` can
  no longer be a plain `map[string]string`) is sanctioned under the 2026-07-17
  clause that upstream-driven public Go API breaks are allowed. **Supersedes
  item 1 of the 2026-06-24 divergence list** — Go's conditional-skip workaround
  for cloudflare-ai-gateway's `Authorization` suppression should collapse into
  the real null-marker mechanism rather than sitting beside it. Future commits
  to null-header plumbing in `packages/ai/src` are `port`.

- **2026-08-04 — upstream `DRAFT:` commits are ported like any other change
  (INTERIM)** (re: `382aa641c` "DRAFT: add openai background mode responses",
  the deferred-response capability class: `DeferredHandle`, new `StopReason`
  value `"deferred"`, `fetchDeferred`/`cancelDeferred` on
  `Provider`/`Models`/`ProviderStreams`, `SimpleStreamOptions.deferred`,
  `lazyApi` capability flags, `providers/faux.ts`). Owner call (noam): **port
  it for now**, pending an answer to the open question below. Rationale: on
  *scope* the 2026-08-01 ruling already answers this — it is `packages/ai/src`
  SDK surface, i.e. exactly the "full functionality of the pi SDK as
  represented in Go" class. The only thing the DRAFT label raised was
  *stability*, which is a different axis and is not on its own a reason to
  hold. Triage must not re-escalate a change **solely** because its subject
  says `DRAFT:` — judge it on scope like anything else.
  **OPEN QUESTION (unresolved — when answered, replace this ruling): when is a
  draft no longer a draft?** Upstream's `DRAFT:` is a free-text subject prefix
  with no lifecycle behind it: the commit is already on `main` (not a branch or
  a PR left open), carries no tag, and nothing marks the transition when it
  stabilizes — a later commit may simply edit the surface without ever removing
  the word. So there is no upstream signal to wait *for*, which is part of why
  holding was the weaker option. Candidate signals if we want a rule later:
  first release tag that ships the surface, or the surface surviving N sync
  cycles unmoved.
  **Standing caution while this is interim**: the new `StopReason` value
  `"deferred"` enters the **session/message format** (a byte-golden surface).
  Port it, but treat any golden movement it causes as requiring an explicit
  parity note rather than a silent regen, and expect churn — this surface is
  not frozen upstream.

- **[PARTLY SUPERSEDED 2026-08-27] 2026-07-17 — the model-runtime facade is ported SDK-scoped** (re:
  `ff28097a` "merge model runtime facade" + rider `bd9e09db` "expose dynamic
  provider refresh"). Owner call (noam): maximum fidelity to source via
  maximum Go idioms, and the port supports **only the SDK and everything it
  depends on**. Judgement: the facade's `packages/ai/src` deltas are **port**
  — Provider `refreshModels(context)`/`filterModels`, `ModelsStore` (+
  `ModelsStoreEntry{models, checkedAt}`), `Models`
  `refresh(options)→{aborted,errors}` / `checkAuth` / `getAvailable` /
  `login`/`logout` / overloaded `getAuth(+overrides)` / stream transforms,
  the auth-type overhaul (`AuthInteraction` rename, provider-scoped
  `ApiKeyAuth.resolve`, optional `check`, `CredentialStore.list`,
  `Credential.availableModelIds` typed), github-copilot `filterModels`,
  `radius`→`RADIUS_API_KEY`. Upstream-driven public Go API breaks are
  sanctioned under this ruling (pre-1.0, upstream broke the same APIs).
  **Not ported**: the OAuth reorg (`utils/oauth`→`auth/oauth` — acquisition),
  `cli.ts`, extension-oauth compat types, the host `coding-agent/src/core`
  restructuring (`model-runtime`/`model-config`/`provider-composer`/
  `models-store`/`remote-catalog-provider` + the
  `model-registry` collapse and `ModelRegistry`→`ModelRuntime` renames), the
  radius provider (2026-07-14 ruling stands), and `bun-oauth.ts`. G3 stands
  (`ai.Stream`'s doc: a setup failure is an error in the stream, where pi
  throws); the compat-routing and inline-Cloudflare divergences this ruling
  also kept were ported away 2026-10-19 (see 2026-06-24). Future commits to the facade surface in
  `packages/ai/src` are `port`; commits only to the host runtime files above
  are `n/a`.


  > **PARTLY SUPERSEDED 2026-08-27.** Its "Not ported" list has moved: the
  > **OAuth reorg / acquisition tree is now IN scope and queued** (entry 1),
  > and `radius`/`radius-config` with it (E2). `cli.ts` and the host
  > `coding-agent/src/core` restructuring (`model-runtime`, `model-config`,
  > `provider-composer`, `models-store`,
  > `remote-catalog-provider`) stay out — `cli.ts` under E1 directly, the `core`
  > cluster under E1's only-consumers clause where every consumer is host.
  >
  > **RE-JUDGED 2026-09-24 (standing formula — the test wins and the list follows).**
  > At `a328aa89a` the only-consumers premise is false for two of those files.
  > `core/model-runtime.ts` is imported by `core/sdk.ts` (`createAgentSession`
  > defaults `ModelRuntime.create` and streams through `modelRuntime.streamSimple`),
  > `core/agent-session.ts`, `core/cache-warmer.ts` (entry 17) and
  > `experimental/**` (entry 11), so it is split by HUNK: its `Models`-contract
  > half is `ai.Models` (the chat guard shipped 2026-09-24), its composition half
  > — auth.json, the extension registry, radius wiring — stays E1.
  > `core/remote-catalog-provider.ts` inherits the mixed consumer set and is now
  > Scope queue row 19. `core/provider-composer.ts` and `core/model-config.ts`
  > stay OUT on E1's operator-configuration ground, not the only-consumers one:
  > they layer models.json and extension registrations, and `ModelRuntime`
  > bypasses the composer entirely when neither layer exists
  > (`model-runtime.ts:276-280`). `core/runtime-credentials.ts` was re-examined
  > 2026-10-20: PORTED as `coding.RuntimeCredentials` (`059d9c6`). It is pi's
  > only way to hand an SDK session a key (`ModelRuntime.setRuntimeApiKey`;
  > `createAgentSession` takes none), so it is SDK surface whatever its one
  > importer is; it is exported because its owner, `ModelRuntime`, is not ported
  > (D109). `models-store.ts` was not re-examined.
- **[PARTLY SUPERSEDED 2026-08-27] 2026-07-14 — port the `pi-messages` provider API; leave Radius OAuth + host
  wiring out** (re: `961fa6c1` "feat(ai): add Radius gateway support"). The
  commit adds a new first-class provider API `pi-messages` — a generic
  POST-`{model,context,options}` + SSE wire protocol — plus a `radius` provider
  that authenticates via OAuth with a dynamic (non-catalog) model list. Owner
  call (noam): stay loyal to canon + lean into Go idioms, and we currently ship
  **only the SDK**. Judgement: **port the `pi-messages` API** (`ai/providers/pi_messages.go`,
  new `Api` const `APIPiMessages`, `radius`→`PI_GATEWAY_API_KEY` env-key —
  renamed upstream to `RADIUS_API_KEY` in `ff28097a`, ported in the 07-17
  cycle — `RegisterPiMessages`) — it lives in `packages/ai/src/api/` (the ported layer,
  not an excluded provider), is a **generic protocol usable by any custom
  provider** via `"api":"pi-messages"`, and authenticates by plain API key
  (`PI_GATEWAY_API_KEY` through the already-ported env-key path) with **no OAuth
  dependency in the streaming path**. **Not ported** (stay on the existing
  boundary): `packages/ai/src/utils/oauth/radius.ts` (OAuth token acquisition),
  `coding-agent/src/core/radius.ts`, the `model-registry.ts` `oauth:"radius"`
  wiring, `model-resolver.ts` (`radius:"auto"`), `provider-display-names.ts` —
  all host-side / OAuth-acquisition. `radius` is a dynamic OAuth-only provider
  with **no static catalog entry**, so no catalog model is added; the built-in
  `radius` provider stays latent until a host wires OAuth. Future commits to
  `packages/ai/src/api/pi-messages.ts` are `port`; commits only to the Radius
  OAuth/host machinery are `n/a` under this ruling.


  > **PARTLY SUPERSEDED 2026-08-27.** The Radius *provider* + `radius-config`
  > are IN scope and queued (E2). The *host wiring* stays out under E1's
  > only-consumers clause. See the 2026-08-27 go.mod ruling.
- **2026-06-25 — adopt the relocated SDK retry classifier as a latent export**
  (re: `371adcf3` "retry explicit provider retry errors", #6019). Upstream moved
  `isRetryableAssistantError` out of host code (`coding-agent/src/core/agent-session.ts`)
  into the in-scope SDK package (`packages/ai/src/utils/retry.ts`) and added three
  new retryable patterns (`"you can retry your request"`, `"try your request
  again"`, `"please retry your request"`). Owner call (noam): **port it** — mirror
  pi's SDK structure even though the Go port currently has **no consumer** (Go's
  `MaxRetries`/`ai/providers/retry.go` is provider-HTTP-level backoff *within* one
  request; the assistant-turn auto-retry loop that calls this classifier lives in
  the unported agent-session-runtime). Consistent with the 2026-06-23 "maximum
  parity with the SDK package" adopt ruling: port the classifier + its
  non-retryable/retryable pattern sets as idiomatic Go in package `ai` (latent
  until an auto-retry loop consumes it). The `isContextOverflow` pre-check stays
  unported — see **K15**. **[CORRECTED 2026-09-03: the reason originally given
  here, "upstream keeps it in `agent-session.ts`", is false. Upstream keeps it in
  `packages/ai/src/utils/overflow.ts` and re-exports it from
  `packages/ai/src/index.ts:43` — published SDK surface. The correct ground is a
  recorded absence pending a consumer, not a scope exclusion.]**
  Future commits to `packages/ai/src/utils/retry.ts` (new patterns, etc.) are
  `port` under this ruling. This makes `371adcf3` a `port`, no longer a `decide`.

- **2026-06-24 — models-runtime migration completed under the "globals stay as
  compat" divergence** (re: the `129eb460` "complete models runtime migration"
  consolidation). **[The three pieces it left untransliterated are all ported
  now — (1) 2026-08-04, (2) and (3) 2026-10-19; only its premise stands.]** A
  coding session streams through `SessionOptions.Models` — pi's `modelRuntime` —
  when the host gives it one, and through the **compat globals**
  (`ai.StreamSimple` → `withEnvAPIKey` → the built-in provider) when it does not
  (D109; `4a4de98`). No session carries an API key of its own; `cmd/pi`'s
  session has no `Models` and `requireProviderAuth` only gates, so compat
  resolves auth per request. The three pieces:
  1. **`ProviderHeaders` null-suppression** (`Record<string,string|null>`) —
     **[SUPERSEDED 2026-08-04: this is PORTED. See the 2026-08-04 ruling above;
     the public-API-break objection below is additionally void under the
     2026-09-03 mirror ruling. Retained only because D15 cites the original
     reasoning by analogy.]** NOT
     ported. `Headers` stays `map[string]string`. Porting it would change the
     public Go API (`StreamOptions.Headers`/`Model.Headers`) for a **latent**
     capability: zero 0.80.2 catalog models set a null header, and pi's only
     real null use (cloudflare-ai-gateway suppressing `Authorization`) is
     already handled in Go by a conditional skip, not a null marker. Revisit
     only if a consumer needs to suppress a default header.
  2. **Cloudflare base-URL placeholders + gateway auth** — PORTED 2026-10-19
     (`828dd7a`, `ccefe2b`; upstream `129eb460c`, `49fbe6834`, `bdd5c53bc`,
     `9993c9690`, `fed6009cc`, `a7d17e39a`) where pi has them:
     `ai/cloudflare_auth.go` (`cloudflareWorkersAIAuth`/`cloudflareAIGatewayAuth`:
     key, account id and, for the gateway, gateway id all required, each read
     from the credential and then the env; the ids handed on as resolution env;
     the gateway key as header-owned auth with `Authorization`/`x-api-key`
     markers; pi's login prompts) and `ai/cloudflare_stream.go`
     (`cloudflareStreams`: placeholders filled from the request env alone, never
     failing). The adapters carry no Cloudflare code (`ai/providers/cloudflare.go`
     deleted). The inline version this item kept was not byte-identical, as it
     claimed: with an explicit key or a `cf-aig-authorization` header, 65 compat
     rows of `ai/providers/testdata/cloudflare-auth` differed (pi sends the key
     as `Authorization`/`x-api-key` to a URL whose unfilled placeholders stay
     literal, `%7BCLOUDFLARE_ACCOUNT_ID%7D`; the port filled them from the process
     env and sent `cf-aig-authorization`).
  3. **compat `shouldUseBuiltinModels` routing** — PORTED 2026-10-19 (`6e11500`,
     `c5dbe91`). compat `Stream`/`StreamSimple` send a built-in model through its
     built-in provider (`builtinProviderFor` = `getBuiltinProviderForModel`: the
     registry must still hold the registration `RegisterBuiltInApiProviders`
     recorded for the api) with `withEnvAPIKey`, and a Cloudflare model without
     a key or `cf-aig-authorization` of its own through `compatModels`
     (`BuiltinModels`), where it is observed under `opts.Telemetry` and must be
     a chat model, as in pi.
  In scope and ported that cycle (all faithful): `ef231c49` (request-scoped auth
  overrides — the named `auth/resolve.ts` boundary edge), `49fbe683`
  (`api-key`→`api_key`, credential `metadata`→`env`), `cd95c274` (OpenAI
  Responses terminal-event requirement + compaction zero-usage guard),
  `6184307c` (anthropic compat now from catalog — byte-safe; the 0.80.2 catalog
  carries the fields the removed auto-detect synthesized), `129eb460`'s
  `getClientApiKey` "unused" sentinel + vercel routing ungate (byte-safe for the
  catalog). The catalog-data reorg (per-provider `*.models.ts` + huggingface
  registration provider) landed via the 0.80.2 regen. Future commits to the
  null-`ProviderHeaders` plumbing, compat routing or Cloudflare auth in
  `packages/ai/src` are `port`.

- **2026-06-23 — adopt the SDK-side model-registry / env-resolution overhaul**
  (re: the `732bb161` "Merge model-registry into main" merge + rider
  `2cbce395` "pass provider-resolved env to APIs"). Owner call: **maximum
  parity with the source + maximum use of Go idioms** — port the new
  `packages/ai/src/auth/` resolution layer (`context`/`credential-store`/
  `helpers`/`resolve`/`types`), give `AuthResult` its `env` (`ProviderEnv`),
  and populate `StreamOptions.Env` from `resolution.env` merged with explicit
  `options.env` inside the Go `models.ts`/`Stream` resolution path. This
  **supersedes the latency clause** of the 2026-06-17 ruling: `StreamOptions.Env`
  no longer stays latent-until-a-host-sets-it — the ported SDK resolution now
  populates it itself, as upstream moved that machinery out of host-side
  coding-agent and into `packages/ai/src`. The earlier-named "host-side
  population machinery (resolve-config-value, model-registry, settings)" is
  re-scoped accordingly: the part that now lives in `packages/ai/src` (the
  model-registry + auth resolution) is **in scope**; whatever remains in
  `coding-agent` host wiring stays out. Idiomatic Go, not transliterated TS
  (the `pi-go-review` bar applies). Consequences: `732bb161` and `2cbce395`
  are `port` (no longer `decide`); the catalog *data* reorg
  (`models.generated.ts` → per-provider `*.models.ts`, new providers) is still
  deferred to the next release regen since 0.79.10 was not re-published; new
  providers are catalog-data/registration and land with that regen unless they
  introduce genuinely new provider *behavior* (judge per provider at port
  time). `8eeaa2bc` (compat scoped-env API-key injection) remains a `port`
  under the 2026-06-17 plumbing clause and now composes with the populated
  `Env`. The `auth/resolve.ts` credential→env resolution is the new boundary
  edge: future commits to it in `packages/ai/src` are `port`.

- **[RE-DERIVED 2026-08-27] 2026-06-17 — provider-scoped env overrides ported faithfully** (re:
  `7f29e7a3`). Owner call: maximum parity. `StreamOptions.Env`
  (`map[string]string`) is consulted ahead of `os.Getenv` (helper
  `getProviderEnvValue`: non-empty scoped value wins, empty falls through —
  pi's `||`) for the consumer pi touches: `PI_CACHE_RETENTION`, across
  anthropic/openai-completions/openai-responses. (Cloudflare's base-URL
  placeholders were the second until `9993c9690`; pi, and since 2026-10-19 the
  port, fills them in `cloudflareStreams` from the request env alone — no
  process env, and `??`, so an empty value fills.) pi's `getBunSandboxEnvValue` `/proc/self/environ` fallback
  is DELIBERATELY OMITTED — it works around oven-sh/bun#27802 (Bun compiled
  binaries expose an empty `process.env` in Linux sandboxes), a runtime defect
  Go does not have. The host-side population machinery stays unported (field
  latent, matching pi SDK consumers that don't populate it). Future commits to
  the env-override *plumbing in ported providers* are `port`; commits only to
  the unported host-side population are `n/a`.


  > **RE-DERIVED 2026-08-27.** Verdict unchanged; the host-side population
  > machinery stays out under E1's only-consumers clause, and those files are
  > now named explicitly in E1's derived list rather than left to prose.
- **2026-06-16 — provider-attribution ported faithfully** (port-it ruling): the
  port sends pi's attribution headers wherever pi does. Since upstream
  `adc5fa9f8` that is `ai.ClientIdentity`'s: none from a bare `ai` request,
  pi's from the agent loop, and pi's from a coding session while install
  telemetry is on.

- **[PARTLY SUPERSEDED 2026-08-27] 2026-06-12 — project trust stays excluded** (re: `718215bd`, `d8aef0fe`,
  and the wider upstream trust push). Criteria set by the owner: not an SDK
  use case (host apps control what loads), postponable (purely additive
  subsystem), and verified not to change behavior of ported surface (the only
  ported-adjacent diff was a behavior-neutral refactor inside the unported
  extension resource-loader; `skills.ts` untouched). Future trust commits are
  `n/a` under this ruling UNLESS they change behavior of surface we ported —
  that re-escalates.


  > **PARTLY SUPERSEDED 2026-08-27.** The trust DECISION and GATE are ported
  > (`873e35a`); only the prompt/selector/store stay out under E1. This
  > ruling's third criterion — "verified not to change behavior of ported
  > surface" — stopped holding when the port grew the consumer.
- **2026-07-30 — catalog data lives only in the npm build, never in upstream
  git.** The per-provider model data (`dist/providers/data/*.json`) is generated
  at publish time by the generator (`catalog/generate.ts` since `2e0f175bd`,
  `scripts/generate-models.ts` before); it is **not committed**
  upstream. A `git diff <pin>..origin/main` sweep therefore can NEVER detect a
  catalog change, and `packages/ai/src/models.generated.ts` is a small
  aggregator whose own bytes rarely move. This cycle's triage initially and
  wrongly concluded "no regen needed" from exactly that git sweep, and a
  file-level `cmp` of the two builds' `dist/models.generated.js` **confirmed the
  error** — that file is byte-identical (4,373 B) across 0.82.0 and 0.83.0 while
  the real data differs by 20,653 B. **Rule: whenever a release tag is crossed,
  decide the regen by executing `JSON.stringify(MODELS)` against both npm
  builds and comparing — never by reading git, and never by `cmp`-ing
  `models.generated.js`.** A generator-only (`packages/ai/catalog/**` or `scripts/`) hunk
  in the delta is a positive signal that the next release WILL move the catalog.

- **[RE-DERIVED 2026-08-27] 2026-07-30 — `core/resource-loader.ts` source-info additions stay `n/a`**
  (re: `bff5ab71`, extending the `66eead65` precedent). The port has no
  `ResourceLoader` object, no `SYSTEM.md`/`APPEND_SYSTEM.md` discovery, and no
  path-or-inline prompt source — `BuildSystemPromptOptions.AppendSystemPrompt`
  is a plain literal string. The new `getSystemPromptSource()` /
  `getAppendSystemPromptSources()` accessors have exactly one upstream consumer
  (`modes/interactive/interactive-mode.ts`, unported TUI), and their backing
  discovery is gated on `isProjectTrusted()`, which is itself on the non-port
  list (2026-06-12). Porting them would mean inventing an entire exported
  subsystem to serve no ported consumer. Future `resource-loader.ts` commits are
  `n/a` UNLESS the port grows a resource-loader analog.


  > **RE-DERIVED 2026-08-27.** Verdict unchanged, ground restated: it is E1's
  > only-consumers clause (sole upstream consumer is `modes/interactive`). The
  > second leg below — "gated on `isProjectTrusted()`, itself on the non-port
  > list" — is DEAD: the trust gate is ported as of `873e35a`. Do not cite it.
## Scope queue (IN scope, not yet built — opened 2026-08-27)

The 2026-08-27 rewrite moved surface into scope faster than it can be ported.
Those items live here, and this queue is why that is **not** the
"IN-but-deferred" trap the harness fell into: each entry has an order, a size
measured at `ccfe79ed2`, and a place to accumulate deltas, and the queue is
reported in every cycle's ledger entry like the catalog-only queue is.

**How triage handles a queued tree.** An upstream change touching one is
`port-but-QUEUED`: verdict `port`, no Go commit this cycle, delta appended to
the entry below. That is the `port-but-CATALOG-ONLY` pattern generalized — these
trees have **no Go base yet**, so a hunk-sized port of a file that does not
exist is not a thing that can land. Once an entry's base port ships, its queued
deltas land with it, the entry closes, and that tree triages as ordinary `port`.

**How to OPEN an entry — this is the part the harness never had.** If a change
is IN scope (no exclusion test fires) and the port has no Go home for it, do
**not** escalate and do **not** mark it `n/a`. Open a new row here: name the
tree, size it at the pin, and put it at the bottom. Opening a row is a normal
triage action requiring no owner decision, because the scope question was
already answered by the tests — only the scheduling is open. Say so in the
cycle's ledger entry so the row is visible the day it appears.

Drain order is value-first, not size-first. Sizes are upstream source lines at
`ccfe79ed2`, implementation only.

| # | entry | size | est. | why here | queued deltas |
|---|---|---|---|---|---|
| 1 | **OAuth token acquisition** (`auth/oauth/**`, `oauth.ts`) | 2,983 LOC / 12 files — **corrected 2026-08-31**: the old parenthetical read "2,439 excluding `openai-codex.ts`, whose adapter is OUT under E2", which has been stale since the 2026-08-27 rewrite (the Codex adapter is entry 10, back in scope) and contradicted it. `openai-codex.ts` is the 544-line **OAuth** file and belongs to this entry; note it is also inside entry 10's 2,228, so the two entries **double-count** those 544 lines — 2,983 − 2,439 = 544. Do not sum the queue's sizes | ~3 | Highest value in the queue. `OAuthAuth.Refresh`/`ToAuth` and `LazyOAuth` are **ported seams with zero implementers** — Anthropic Pro/Max, Copilot, OpenRouter, Kimi and xAI subscription auth are simply unreachable from Go. Needs nothing beyond `crypto/rand`, `crypto/sha256`, `net/http`, `os/exec`. Carries `auth/oauth/radius.ts` (403), so land it with entry 2. | **+1 (2026-09-20)** — `b73412a37`: `metaOAuth` (`auth/oauth/meta.ts`, 208 LOC), Meta's Muse SUBSCRIPTION flow — `isSubscription: true` with a `Sign in with Meta` login label, the first entry-1 row that is a subscription rather than a key exchange. The provider's models, base URL and env-key auth already arrived with the 0.86.1 regen and `7cb43ec`; only the acquisition is missing, so a Meta user with `META_API_KEY` set is served today and one relying on the subscription is not. **+2 (2026-09-30)** — `4df157433`: one loopback callback server and sign-in page for every flow that takes a browser redirect (`auth/oauth/callback-server.ts`, new; `utils/oauth-page.ts`, moved from `auth/oauth/`); the anthropic, openai-codex, openrouter and radius flows use it, and so does MCP's (row 21). Oracle: `oauth-callback-server.test.ts`. `02eed88fd`: Sign in with ChatGPT — `auth/oauth/openai-chatgpt.ts` (the flow; it sends `LoginOptions.getDeviceId()` as the agent host ID), and the `openai` provider gains `oauth: lazyOAuth({name: "OpenAI (ChatGPT subscription)", isSubscription: true, loginLabel: "Sign in with ChatGPT"})` beside its API key. Its request side (fields a token omits, the usage hint, retry patterns, `LoginOptions`) shipped (`d8532cc`). Oracles: `openai-chatgpt-oauth.test.ts`, `oauth-auth.test.ts` › 'OpenAI exposes ChatGPT OAuth alongside API-key auth'. **+1 (2026-10-01)** — `7a11fe1c7`: `anthropicOAuth.login` prompts a `select` between "browser" (the existing callback-server flow) and "copy_code" (headless): PKCE with `redirect_uri` `https://platform.claude.com/oauth/code/callback` and `code=true`, an `auth_url` notify, a `manual_code` prompt parsed as `code#state` (state must equal the verifier), then the same code exchange. Unknown method ids throw `Unknown Anthropic login method: <id>`. Oracle: `anthropic-oauth.test.ts`. **+4 (2026-10-19)** — `233f17440`: the sign-in page's `LOGO_SVG` is coloured (`utils/oauth-page.ts`). `eeac84ca9`: `openai-chatgpt.ts` throws "Port … is in use …" on `EADDRINUSE` instead of falling back to a manual paste. `8d8ae2fc2`: Anthropic's callback server falls back to a free port when its own is taken (`auth/oauth/anthropic.ts`). `9ad083102`'s flow half: the ChatGPT and Codex flows name the app with `LoginOptions.agentName` (the field shipped, `47bdcc8`); its two tests are the oracle. **+1 (2026-10-23)** — `7151099d0`'s `compat/extension-oauth-types.ts` hunk: `OAuthDeviceCodeInfo` gains `openBrowserOnConfirm?` and `copyCodeOnConfirm?`. Its `auth/types.ts` half shipped as `ai.AuthEvent`'s `OpenBrowserOnConfirm`/`CopyCodeOnConfirm` (`9806e65`). **+1 (2026-10-28)** — `89c921d8b`'s oauth hunks: new `auth/oauth/trusted-url.ts` `trustedHttpUrl(value)` (a string `URL.canParse` accepts, protocol `http:`/`https:`, returned as the normalized `url.href`, else null; normalizing percent-encodes control characters) replaces the private copies in `kimi-coding.ts` and `meta.ts` and the inline check in `github-copilot.ts`; Radius's discovery `authorizationEndpoint` and device `verification_uri` must pass it too ("Invalid Radius OAuth config from <gateway>" / "Untrusted verification_uri in Radius OAuth device authorization response"); Kimi now stores the normalized `verification_uri` and `verification_uri_complete`. Oracle: `radius-oauth.test.ts`. (Its `cli.ts` and `login-dialog.ts` hunks are E1.) **+1 (2026-11-25)** — `90ef46ffe`'s `auth/oauth/github-copilot.ts` hunk: the Copilot login also records `availableClassifierModelIds` from the account's catalog, which `filterAllModels` reads (row 3). **+1 (2026-12-02)** — `268d21d13`'s `auth/oauth/callback-server.ts` hunk: `close()` also calls `server.closeAllConnections()`, so a browser keep-alive connection left open does not hold the loopback server open after the callback (its `openai-chatgpt.ts` and pi-mcp `oauth/callback.ts` hunks are comments only). **+1 (2026-12-10)** — `e456b5e5d`: `createGoogleAiUltraOAuth(client)` (`auth/oauth/google-ai-ultra.ts`, 329 LOC; loader `loadGoogleAiUltraOAuth` in `load.ts`/`lazy-oauth.ts`), the Google AI Ultra plan sign-in: loopback callback with PKCE, `nonce` and id-token issuer/audience checks; scopes `openid email profile …/generative-language.peruserquota`, refused without the quota scope; DPoP (RFC 9449, an ES256 P-256 key stored in the credential as `dpopKey`, `dpopNonce` kept across refreshes, the `use_dpop_nonce` retry, a server-`Date` clock check) on every token-endpoint call, plain Bearer on model calls; `isSubscription`, `loginLabel` "Sign in with Google (AI Ultra)", `signedInLabel` "Google AI Ultra plan connected" (the `signedInLabel` field itself shipped this cycle). Stdlib only (`crypto/ecdsa`). Oracle: `google-ai-ultra-oauth.test.ts`. Row 30 needs it. **+1 (2026-12-13)** — `a777bd5ff`'s flow hunks: `auth/oauth/callback-server.ts` — `complete(code, redirectUri)` receives the redirect URI the token request repeats; new `catchOAuthRedirectInApp(interaction, {providerName, accepts, state?, complete})` (a callback-server-shaped object from the app's `catchRedirect`, or undefined without one) and `authorizationCodeFromRedirect(address, providerName, state)` ("Expected the full address from the browser's address bar" / "State mismatch" / "<P> authorization failed: …" / "Missing authorization code"); the Anthropic, Codex and Radius method selects set `default:` to the browser login; the Radius browser flow asks the app's catcher first (`accepts: {type:"loopback"}`), then `listen(1456)`, then `listen(0)`, takes `redirect_uri` from the winner, races the paste prompt, and says "Listening for OAuth callback on …" only when it listens itself. The `auth/types.ts` half (`AuthPrompt` default, `AuthRedirect*`, `catchRedirect`) shipped this cycle. Oracles: `radius-oauth.test.ts`, `anthropic-oauth.test.ts`, `openai-codex-oauth.test.ts`. **+1 (2026-12-17)** — `cd55b232b`: `utils/oauth-page.ts` exports `oauthPageHtml()` and `OAUTH_PAGE_STYLE`, one Pi-themed landing page following the system's light or dark appearance; `openai-chatgpt.ts`'s success page uses it. HTML only; its p4 half is E1. **+1 (2026-12-19)** — `1d39ee368`'s `auth/oauth/{radius,load}.ts` hunks: `RadiusOAuthOptions.product?` (the app signing in, e.g. `pi-roam`); when set it goes on the browser authorization URL's query (after `state`) and in the `POST /v1/oauth/device` form body (`client_id`, `scope`, `product`); unset changes nothing. `loadRadiusOAuth` takes `RadiusOAuthOptions`. Oracle: `radius-oauth.test.ts`. Its `apps/p4` hunk is E1. **+1 (2026-12-22)** — `d9f5a45b39`'s `auth/oauth/google-ai-ultra.ts` hunk: a failed refresh reads "Your Google AI Ultra plan sign-in is no longer valid. Please sign in again."; a pasted redirect goes through the shared `authorizationCodeFromRedirect` (state mismatch → "State mismatch"; an `error` parameter → "Google AI Ultra plan authorization failed: <error_description ?? error>"; an unparsable address → "Expected the full address from the browser's address bar"). Oracle: `google-ai-ultra-oauth.test.ts`. Its `apps/roam` half is E1. **+1 (2026-12-23)** — `e11309f658`'s `auth/oauth/radius.ts` hunk: the device authorization reads `verification_uri_complete`, keeps it only if `trustedHttpUrl` accepts it, and emits it as `verificationUriComplete` on the `device_code` event. The `auth/types.ts` half shipped as `ai.AuthEvent.VerificationURIComplete` (`e031196`). Oracle: `radius-oauth.test.ts`. |
| 2 | **Radius provider** (`providers/radius.ts`, `providers/radius-config.ts`) | **178 LOC** | ~0.5 | Smallest entry by an order of magnitude, and it closes the **2026-08-22 tripwire**, which is loaded and will fire on the next behavioral commit: `radius-config.ts` is reachable through pi-ai's `"./providers/*"` exports wildcard, i.e. published SDK surface the 2026-07-14 ruling did not name. Only ~8 first-parent commits in 90 days touch anything Radius-named, so this is bought for the tripwire, not for churn relief. | **+1 (2026-09-20)** — `4d38031fb`: `radiusProvider` stops serving only the dynamically fetched list. It now merges a STATIC baseline (`RADIUS_MODELS`, 27 models, shipped in the 0.86.1 catalog and present in the port's embedded copy since this cycle's regen) under the fetched ones, by id, and only when the gateway is the default. So an offline or unreachable gateway still lists models. The port carries the catalog rows already; what is missing is the merge and the fetch. **Also carried, found by the 0.86.1 parity review:** the 27 Radius catalog models carry three keys no other provider has — `lab`, `enabled` and `providers` — and `ai.Model` has no field for any of them, so the port decodes those rows and silently drops the keys. Harmless while nothing reads them; the base port has to decide what they mean before it can serve Radius's routing faithfully. **+1 (2026-10-19)** — `43d376399`: once the gateway's catalog is known (fetched, or restored from the store) it REPLACES the static baseline instead of merging over it — `getModels` is `dynamicModels ?? baselineModels` — so a model an organization owner disabled stops being listed; the baseline covers only the time before any catalog exists. Supersedes the 2026-09-20 merge above. Oracle: `radius-provider.test.ts`. **+1 (2026-10-24)** — `f715a15c1`'s radius-config hunk: the 512-character error excerpt is `ownedSlice`d (a copy, not a view of the whole body; Go's analog is `strings.Clone`). **+2 (2026-11-25)** — `f25aecaa1`: Radius serves classifier models (`radius-config.ts` fetches and caches the classifier catalog beside the chat one; `radius.ts` registers them). `9553d5834`'s radius hunks: the API id is `pi-decision` (was `pi-classifier`). Oracle: `radius-provider.test.ts`. **+2 (2026-11-27)** — `f7470d066`: Radius serves image models — `radius-config.ts` parses `images[]` from `/v1/config` into `ImageModel<"pi-image">`, persists and restores them offline beside the chat and classifier catalogs, and `radiusProvider()` exposes `generateImages()` while `getModels()` stays chat-only (`radius.ts`). `5c0917b7a`'s `radius-config.ts`/`radius.ts` hunks: the static baseline gains Radius's decision and image models (its catalog half is in the catalog-only queue). Oracle: `radius-provider.test.ts`. **+1 (2026-12-13)** — `a777bd5ff`'s radius hunks: `RadiusOAuthCredential.gateway` (the origin) is recorded at sign-in and each refresh; `assertRadiusCredentialGateway` throws "This Radius sign-in is from `${issuer}`, not `${origin}`. Sign in to Radius again." (a credential without the field passes) in `refresh`, `toAuth` and before the catalog fetch (wrapped as `ModelsError("oauth", "Model refresh failed for <id>")`); `refreshModels` restores the stored catalog only if `stored.source === origin`, the legacy import requires `credential.gateway === origin`, and persists carry `source: origin` (the `ModelsStoreEntry.source` field shipped this cycle). Oracles: `radius-provider.test.ts`, `radius-oauth.test.ts`. **Rider (2026-12-14)** — `72e6db45a`: `radius.ts` drops the legacy import of a pre-ModelsStore credential's `gatewayConfig` catalog (`getRadiusModels` no longer imported): no credential carries both `gatewayConfig` and `gateway`, so such a catalog is discarded and fetched again. Oracles: `radius-provider.test.ts`, coding-agent `radius.test.ts`. **+1 (2026-12-16)** — `dbbee5c8d`'s radius hunk: `radiusProvider` declares `chatApis: ["pi-messages"]`, `classifierApis: ["pi-decision"]`, `imageApis: ["pi-image"]` (the `Provider` fields are row 3's). **+1 (2026-12-19)** — `1d39ee368`'s `providers/radius.ts` hunk: `RadiusProviderOptions.product`, passed to `loadRadiusOAuth({name, gateway, product})` (row 1's option). **+1 (2026-12-21)** — `1fdd6b30f`'s pi-ai half: `RadiusGatewayConfig.defaultModel` (`sanitizeRadiusGatewayConfig` keeps it only when a string); `radiusProvider` implements `getDefaultModelId()` (port: `ai.DefaultModelIDer`) from it, set only by a successful authenticated `/v1/config` fetch and cleared on every refresh's first publish, so a restored or offline catalog never recommends one; the stored catalog's restore and the clearing publish happen together, and a refresh with no credential key returns before the fetch (`if (!apiKey) return`). Oracle: `radius-provider.test.ts`. |
| 3 | **Non-chat model operations — image generation + classification** (widened 2026-09-24) | at `a328aa89a`: ~670 LOC of image/classifier files in `packages/ai/src` (`api/openrouter-images.ts`, `api/typesafe-system-one.ts` 187, `providers/typesafe.ts`, `image-models.ts`, `images.ts`, `images-api-registry.ts`, `providers/images/register-builtins.ts`) + ~90 in `models.ts` + ~120 of `types.ts`. The old "684 is `image-models.generated.ts`" figure is dead: `a328aa89a` deleted that file | ~2.5 | Root-export surface (2026-08-27 ruling). **Widened 2026-09-24:** `a328aa89a` unified image generation and a new `classifier` model type (TypeSafe System One, provider `typesafe`, model `typesafe/jev-latest`) on the ONE `Models`/`Provider`/`createProvider` infrastructure, and both catalogs now come out of `models.generated.ts` (`IMAGE_MODELS`, `CLASSIFIER_MODELS`), so they queue together. **The base port must build on `ai.Models`/`ai.Provider`, never an `ImagesModels` collection** — upstream deleted `images-models.ts` and the separate `openrouter-images` provider. The chat-side half of the same commit SHIPPED this cycle (`Model.Type`, `GetModelType`/`IsModelType`, `AssertChatModel`, the optional `AllModelsLister`/`AllModelsFilterer`, the typed `Models` accessors, the unknown-type store filter, `TYPESAFE_API_KEY`). Contents still owed: `Model.Output` for image models; `Models.GenerateImages`/`Classify` (never reject — `imageErrorResult`/`classifierErrorResult`: stopReason `aborted` when the signal is aborted else `error`, errorMessage = message); `Provider` optional generate/classify; `CreateProviderOptions` `Images`/`Classifiers` maps and their arms of the `Provider <id>: at least one of "api", "images", or "classifiers" is required.` validation; `assertImageModel`/`assertClassifierModel` (`Model p/id is not an image model` / `… a classifier model`); dispatch errors `Provider X does not support image generation` / `… classification` and `Provider X has no image generation implementation for "<api>"` / `… no classifier implementation for …`; the openrouter-images api + the openrouter provider's `images` wiring (OAuth via row 1); the typesafe-system-one api (POST `systemone` under the base URL, bool questions sent as `type:"noul"`, headers `providerHeadersToRecord({authorization, content-type}, model.headers, options.headers)` — so a null marker can delete the adapter's own authorization — retry maxRetries 2, `Request timed out after ${ms}ms`) + `typesafeProvider()` in `builtinProviders()`; the compat `image-models.ts`/`images.ts`/`images-api-registry.ts`/`register-builtins.ts`; embedding the `IMAGE_MODELS`/`CLASSIFIER_MODELS` dumps from the npm build. **Known gap this row closes:** pi's `builtinModels()` registers `typesafe` (classifier-only) so `Models.getProviders()`, `checkAuth` and `getAllModels("typesafe")` see it; the port's catalog-derived `BuiltinModels` cannot until the classifier base lands. `scripts/generate-image-models.ts` no longer exists (the image catalog is `generate-models.ts` + `scripts/openrouter-catalog.ts`). Oracles: `typesafe-system-one.test.ts`, `classifier-models.test.ts` (classify half), `images-models.test.ts` (generateImages cases), `openrouter-images.test.ts`, `images.test.ts`, coding-agent `model-runtime-images.test.ts` (a),(d),(e) and case (g)'s built-in half, `model-runtime-classifiers.test.ts`. | **SUBSUMED 2026-09-24:** the four image-catalog deltas this cell carried (`5ce4afbd9`, `fbc87d25a`, `bdee230f1`, `b7f4b05c7`) targeted `image-models.generated.ts`, which `a328aa89a` deleted — they are retired, not replayed; the image catalog now lands whole as the `IMAGE_MODELS` dump of whichever npm build the base port pins. **+1 (2026-09-24)** — `a328aa89a`: the unification above, including the new `typesafe` classifier provider. **+1 (2026-09-25)** — `a7d17e39a`: the classifier operation reaches two more providers. OpenRouter serves TypeSafe's System One protocol at `/api/v1/systemone`, so `providers/openrouter.ts` lists its decision models and registers `classifiers: {"typesafe-system-one": typesafeSystemOneApi()}`; Cloudflare Workers AI gets a `cloudflare-workers-ai-system-one` classifier API (`api/cloudflare-workers-ai-system-one.ts` + `.lazy.ts`: `POST <base>/run` with `{model, input}`, answers read out of Cloudflare's `{success, result: {state: "Completed", result: {answers}}}` envelope, errors joined from `errors[].message` as "Cloudflare Workers AI error: …"), wrapped in `cloudflareClassifier` (`providers/cloudflare-stream.ts`, the `{CLOUDFLARE_ACCOUNT_ID}` base-URL substitution for classifiers, with `resolveCloudflareModel` generalized to any model with a `baseUrl`). Request building and answer parsing move from `typesafe-system-one.ts` into a shared `api/system-one-shared.ts` (`classifySystemOne(transport, …)`), which the base port should mirror rather than duplicate; `KnownClassifierApi` gains `"cloudflare-workers-ai-system-one"`, and `api/cloudflare.ts` exports `CLOUDFLARE_WORKERS_AI_REST_BASE_URL`. Its generator hunks are catalog-only. Upstream CI failed on it until `567469096` fixed two model-count tests. **+1 (2026-09-29)** — `04efdfc38`: a llama.cpp classifier API, `api/llama-cpp-classify.ts` (458 lines) + its `.lazy.ts` loader — `KnownClassifierApi` gains `"llama-cpp-classify"` — and `ClassifierOptions.temperature` (answer logits divided by it before normalization; APIs that cannot apply it ignore it). Oracle: `llama-cpp-classify.test.ts`. Its `extensions/llama/provider.ts` half is E1. **+2 (2026-09-30)** — `33e203354`: OpenCode Zen and Vercel AI Gateway serve System One (`classifiers: {"typesafe-system-one": typesafeSystemOneApi()}` and their `*_CLASSIFIER_MODELS`). `89a5c7bda`: `ClassifierResult.usage` from System One's `{input_tokens, output_tokens}`, priced at the catalog rate and set before the answers parse (a malformed answer was still billed); the transports return the whole output (`output`, was `answers`). Oracles: `classifier-models.test.ts`, `typesafe-system-one.test.ts`. **Known gap at 1.3.0 (`797d14f`):** the embedded catalog is chat-only, so every non-chat model is missing from the Go `Models` accessors — the 60 image and 40 classifier models in this row's 2026-10-19 delta — and `BuiltinModels` passes over `typesafe`, a provider with no chat models, which pi registers through `createProvider`'s `classifiers` — so `BuiltinModels().GetProvider("typesafe")` is nil and `CheckAuth` reports nothing for it where pi reports `TYPESAFE_API_KEY`. `TestCatalogProvidersWithoutChatModels` fails if that set grows. Landing this row embeds `IMAGE_MODELS`/`CLASSIFIER_MODELS` and removes the skip. **+3 (2026-10-19)** — `4812cb268`: `api/cloudflare-workers-ai-system-one.ts`'s `output()` accepts Cloudflare's direct `{model, answers, usage}` result as well as the run record (the Clef classifiers). `ce8972a0e`: the `openai-decisions` classifier API (OpenAI Decisions, `gpt-6-luna`), `classifier-shared.ts`, `ClassifierContext.images` with `assertClassifierInputSupported` (in `models.ts` and `model-runtime.ts`'s classifier half), the openai provider hiding classifiers under OAuth (`filterAllModels`), and `provider-retry.ts`'s `noRetryStatuses`, whose Go home is `ai/providers/retry.go` but whose only consumer is openai-decisions. `6b5854454`: empty OpenAI classifier catalogs are typed. Rider: `195120a91`'s opencode Jev URLs (`/inference/v1/systemone`, `classifier-models.test.ts`). **The 1.3.0 dumps (not embedded):** `IMAGE_MODELS` 60, all openrouter on `openrouter-images` (57 at 0.99.2); `CLASSIFIER_MODELS` 40 across six providers — cloudflare-workers-ai 3, openai 1, opencode 2, openrouter 23, typesafe 1, vercel-ai-gateway 10 (15 at 0.99.2). `TestCatalogProvidersWithoutChatModels` still reads `[typesafe]`. **+3 (2026-10-23)** — `adc5fa9f8`: `openrouter-images` and the classifier apis (`classifier-shared.ts`, `llama-cpp-classify.ts`) open their headers with `getIdentityHeaders(model, identity)`; land them through `ai/providers/identity_headers.go`. `7c22a93d0`: `openrouter-images`' `parseUsage` sets `totalFromProvider: false`. `7f225f25d` (src): System One classifiers take images — `SystemOneCompat` (`imageInput`: `assets` | `images` | `state-image-urls`; `sendImageOptInHeader`), `system-one-shared.ts`'s image encoding, compat-schema entries for `typesafe-system-one` and `cloudflare-workers-ai-system-one`. Catalog at 1.4.0: `IMAGE_MODELS` 63, `CLASSIFIER_MODELS` 51. **+1 (2026-11-03)** — `0ec20e157`: GitHub Copilot serves Microsoft-Decision-1 through System One — `githubCopilotProvider` adds `classifiers: {"typesafe-system-one": copilotSystemOne(typesafeSystemOneApi())}`, which appends `/v1` to the model's (login-replaced) base URL per request (`${baseUrl.replace(/\/+$/u, "")}/v1`), and registers `GITHUB_COPILOT_CLASSIFIER_MODELS` beside its chat models. Its generator hunk (`catalog/providers/github-copilot.ts`) is on the catalog queue; the classifier rows arrive with the next regen after 1.5.0. **Regen record (2026-11-11, 1.5.2):** `IMAGE_MODELS` 66, unchanged from 1.5.1; `CLASSIFIER_MODELS` 63 → 64 (`openrouter/nace-ai/drex-max-finance` new, `openrouter/morph/reflex` changed). Neither is embedded until this row lands. **+1 (2026-11-21)** — `e5d93ea0a` (#12358): `classifier-shared.ts`'s `parseClassifierUsage` splits `input_tokens_details.cached_tokens` and `cache_write_tokens` out of `input_tokens` (each clamped: `cacheRead = min(cached, total)`, `cacheWrite = min(write, total - cacheRead)`; `input = total - cacheRead - cacheWrite`; `totalTokens` stays `total + output`). Its generator half (OpenAI Decisions `gpt-6-luna` priced `cacheRead`/`cacheWrite` 0.1, the input rate) landed after the 1.6.0 release, so it is on the catalog checklist for the next regen. Oracle: `openai-decisions.test.ts`. **Regen record (2026-11-21, 1.6.0):** `IMAGE_MODELS` 66 → 74; `CLASSIFIER_MODELS` 64 → 81. Neither is embedded until this row lands. **+6 (2026-11-25)** — `c2f3a5cea` (#12421): a new `pi-classifier` classifier API (`api/pi-classifier.ts`, root-exported). `9553d5834` renames it `pi-decision` (`api/pi-decision.ts`, `types.ts`), and `604359311` posts its requests to `/decision`. `bff71c709`: `ClassifierResult.responseId` (OpenRouter's generation id) and the billed cost (`cost.totalFromProvider`) when OpenRouter reports one (`system-one-shared.ts`, `typesafe-system-one.ts`, `pi-classifier.ts`). `90ef46ffe`: Copilot serves `openai-decisions` under `/v1` (`copilotV1`) and `filterAllModels` filters classifier models by the login's `availableClassifierModelIds` (chat models' `filterModels` is unchanged in behaviour, already `ai/builtins_models.go`). `8a57d42a5`'s `classifier-shared.ts`, `llama-cpp-classify.ts`, `openrouter-images.ts` hunks: failed attempts reach `onResponse` (the chat adapters' half shipped, `6c44229`). Oracles: `pi-decision.test.ts`, `openrouter-classifier*.test.ts`, `github-copilot-*.test.ts`. **+5 and 1 half (2026-11-27)** — `39bfcfca1` (#12535): a `pi-image` api, the image counterpart of `pi-messages`/`pi-decision` (`api/pi-image.ts` + `.lazy.ts`, `KnownImageApi` gains `"pi-image"`, root-exported `PiImageOptions`/`PiImageRequest`/`PiImageResponse`), and the JSON request plumbing `classifier-shared.ts` and `pi-decision.ts` shared moves to a new `api/json-request.ts` (behaviour unchanged for decisions). `c863bdf19`'s ai half: `ImagesOptions` gains `aspectRatio` and `size`, forwarded unchanged as OpenRouter's `image_config` (its codemode half is row 22). `596540d43`: openrouter-images returns `stopReason: "error"` for no choices, a choice/response error or a non-`stop` `finish_reason` (`"error"` on HTTP 200), and applies OpenRouter's reported `usage.cost` (`applyOpenRouterReportedCost`). `d02145c49`: image and decision usage report reasoning tokens (`json-request.ts`, `openrouter-images.ts`). `a512c3fe2`'s producer half: openrouter-images and `json-request.ts` fill `Usage.imageOutput` (the `Usage` field itself shipped this cycle). Oracles: `pi-image.test.ts`, `openrouter-images.test.ts`, `pi-decision.test.ts`. **+2 halves (2026-11-28)** — `ccda1f74b`: `openrouter-images.ts`' `parseUsage` prices through `calculateCost` (image tokens at `cost.imageOutput`, context tiers applied; `ai.CalculateCost` and `ModelCost.ImageOutput` shipped as `dd1e8ed`), and `openrouter-api.ts`' `openRouterImageCost` (`image_output` → `imageOutput`, per million). **Regen record (2026-11-28, 1.7.0):** `IMAGE_MODELS` 74 (70 gain `imageOutput`); `CLASSIFIER_MODELS` 81 → 83 (`openrouter/antdigital/lingdt-decision-fast-1.0:free`, `vercel-ai-gateway/nace-ai/drex-max-v1.2`). Oracles: `openrouter-images.test.ts`, `image-model-data.test.ts`. **+1 half (2026-11-30)** — `0e2fa0b81`'s `types.ts` hunk: `ClassifierOptions` and `ImagesOptions` gain an optional `sessionId`, which `pi-image` forwards in its request (`api/pi-image.ts`; `pi-decision` likewise). **+2 (2026-12-01)** — `47396cfb2` (`openrouter-images.ts` posts through the existing `json-request.ts` `postJsonRequest`; error bodies pass through as there) and `7c6aa9112` (its helpers move to the new `api/openrouter-images-shared.ts`: `failImageResult`, `parseOpenRouterError`, `parseDataUrl`, `parseOpenRouterImageUsage`; only `openrouter-images.ts` imports it). Oracles: `openrouter-images.test.ts`, `provider-error-body-passthrough.test.ts`. **+2 (2026-12-02)** — `9a8156376`: the chat-completions image API's id is renamed `openrouter-images` → `openrouter-chat-images` (`api/openrouter-chat-images.ts`, `generateChatImagesOpenRouter`; `KnownImageApi`, `register-builtins.ts`, `providers/openrouter.ts`'s `images` map). `c80b089fb`: a NEW `openrouter-images` API for OpenRouter's `POST <baseUrl>/images` (`api/openrouter-images.ts`): body `{model, prompt, response_format: "b64_json", aspect_ratio?, resolution? (= size), input_references?}`, `maxRetries` defaults to 0 (each completed image is billed), errors "Image generation request requires a text prompt", "Provider returned no images", "…without a media type", "…no inline image data"; registered beside the chat API, `KnownImageApi` gains it. Both commits' `catalog/sources/openrouter.ts` hunks are in the catalog-only queue. Oracles: `openrouter-images.test.ts`, `openrouter-chat-images.test.ts`. (Go's only `"openrouter-images"` string is the decoding fixture at `ai/types_test.go:754`, unaffected.) **+1 (2026-12-03)** — `f6b8d974f`: OpenCode Go serves System One classifiers (`providers/opencode-go.ts` registers `classifiers: {"typesafe-system-one": typesafeSystemOneApi()}` and `OPENCODE_GO_CLASSIFIER_MODELS` beside its chat models, at `/inference/go/systemone/v1/systemone`). Its `catalog/**` hunks (`modelsDevClassifiers()`, Zen and Go decision models from models.dev: jev-1.14, gemini-decision-1, gpt-6-luna-decision, Zen's jev-1.13 with images and a 64K window) are on the catalog-only queue. Oracle: `classifier-models.test.ts`. **+1 (2026-12-04)** — `1a6fcaeb0`: Baseten serves System One classifiers (`providers/baseten.ts` registers `classifiers: {"typesafe-system-one": typesafeSystemOneApi()}` and `BASETEN_CLASSIFIER_MODELS` beside its chat models; Baseten's endpoint is `/v1/systemone`). Its `catalog/providers/baseten.ts` hunk (`modelsDevClassifiers(ctx, "baseten", {api: "typesafe-system-one", protocol: "systemone", compat: {imageInput: "state-image-urls", sendImageOptInHeader: false}})`: bison-1, groundhog-1, elephant-1, mammoth-1, joey-1) drained with the 1.8.0 regen as `CLASSIFIER_MODELS` record. Oracle: `classifier-models.test.ts`. **Rider (2026-12-09)** — `93b64ba7f`: image and classifier models inherit `BaseModel`'s `rank`/`label` (the chat-model half shipped as `2b03f2b`). **+2 (2026-12-16)** — `b5e9aa67f`'s runtime hunk: `system-one-shared.ts`'s `addImages` drops the fixed `MAX_DATA_URL_IMAGES = 4` (it applied to `imageInput: "images"` only); for every image form, when `model.inputLimits?.images?.maxPerRequest` is set and exceeded it throws before sending `` `${label} accepts at most ${max} images for ${model.id}, got ${n}` `` (no field, no count check). `ai.ModelInputLimits.Images.MaxPerRequest` (`ai/types.go`) exists with no consumer yet; this is its first. Oracle: `cloudflare-workers-ai-system-one.test.ts` › 'rejects more images than %s takes before sending' (clef-2 32, the other Clefs 4). Its catalog half is in the catalog-only queue. `dbbee5c8d`: a classifier API registry (`classifier-api-registry.ts`: `registerClassifierApiProvider`/`getClassifierApiProvider`, `Mismatched api: ${model.api} expected ${api}`), `providers/classifiers/register-builtins.ts` (typesafe-system-one, cloudflare-workers-ai-system-one, llama-cpp-classify, openai-decisions, pi-decision) re-exported from `compat.ts`, `pi-image` in the images registry, and `Provider.chatApis`/`imageApis`/`classifierApis`, which `createProvider` fills (chat: a single `api` implementation's unique model apis, else `byApi`'s defined keys; images/classifiers: the maps' defined keys; omitted when empty); its only consumer upstream is `provider-composer.ts` (E1), so `chatApis` lands with this row rather than alone; `compat-schema.ts`'s imageInput description text. The models.json half (`model-config.ts`, `provider-composer.ts`, `pi-ai-schemas.ts`, `schemas/models.schema.json`, llama) is E1. Oracles: `classifier-models.test.ts`, coding-agent `model-runtime-classifiers.test.ts`, `model-runtime-images.test.ts`. |
| 4 | **Azure OpenAI Responses** — provider `azure` (renamed from `azure-openai-responses` by `a37306d43`; the api id is unchanged): `api/azure-openai-responses.ts` and the Responses half of `providers/azure.ts` | 249 + 55 LOC at `d2e7d8b7c` | ~1 | JSON over HTTPS, header auth. **The Chat Completions half SHIPPED** (`48bf4b6`): `api/azure-openai-config.ts`'s base-URL and deployment-name resolution (env only) and `providers/azure.ts`'s completions wrapper, keyed on provider `azure` inside `StreamOpenAICompletions` because Go dispatches by api. **Still owed:** the options layer (`azureBaseUrl`, `azureResourceName`, `azureDeploymentName`, `azureApiVersion`, which precede the env in pi's resolvers), `resolveAzureConfig`'s api version (`AZURE_OPENAI_API_VERSION`, default `v1`), the AzureOpenAI client's semantics (the `api-version` query, its auth header), `formatAzureOpenAIError` ("Azure OpenAI API error"), `AZURE_TOOL_CALL_PROVIDERS`, and its own buildParams and stream over `responsesInput` and the Responses event processing — factor that out of `StreamOpenAIResponses`' goroutine. Until then an azure Responses model fails "Provider azure has no API implementation for "azure-openai-responses"" (D107). | **+1 (2026-09-24)** — `002fc8385`: `stream()` forwards `options.onProviderStreamEvent` into `processResponsesStream`; landing on the Go responses loop inherits `openai_responses.go`'s callback site (shipped this cycle). Oracle: `azure-openai-base-url.test.ts` › 'forwards parsed events in order before normalizing the response' (response.created + response.completed, identity, responseId `resp_azure`). **+1 (2026-09-27)** — `c01f687e5`: `buildParams` ends `Object.assign(params, model.samplingParams, options?.samplingParams)`: the model's defaults, then the request's per key, after the named request fields. Land it as `openai_responses.go`'s `buildResponsesParams` does since `433fcdd`. Oracle: `sampling-options.test.ts` › the azure-openai-responses row of 'applies model-level sampling params with request keys taking precedence for %s'. **+2 (2026-10-19)** — `a37306d43`: the provider rename and `providers/azure.ts`'s api table (`azure-openai-responses` → `azureOpenAIResponsesApi()`); its completions half shipped. `76dfb88f6`: `azure-openai-responses.ts` resolves sampling params per thinking level (`resolveSamplingParams` at `reasoningEffort ?? (reasoningSummary ? "medium" : undefined) ?? "off"`), as `openai_responses.go` does since `f6a41b0`. **+1 (2026-10-20)** — `caa6967b6`'s azure hunk: `buildParams` resolves transcript tools through `getResponsesToolSupport({supportsMidConvoSystemMessages, supportsAdditionalTools, supportsToolSearch})` (each defaulting false) — inherited for free if the azure Responses half reuses `openai_responses.go`'s `responsesInput` and `getResponsesToolSupport`, shipped this cycle. `530015d93` rides along through the shared conversion. **+1 (2026-10-23)** — `adc5fa9f8`: `azure-openai-responses`' client opens with `getIdentityHeaders(model, identity)` (as `openai_responses.go` now does). **+1 (2026-11-05)** — `0f4d5e960`'s azure hunk: `buildParams` sends `prompt_cache_key` unless `model.compat?.promptCacheKeyMode === "disabled"`. The mode itself shipped for `openai_responses.go` with that commit's port (`2abdab9`); reuse it. **+1 (2026-11-20)** — `03de604b8`: `processResponsesStream` (shared with `azure-openai-responses`) records removed reasoning items as an `openai_input_transformations` diagnostic. Shipped for `openai_responses.go` as `appendResponsesReasoningRemovals` (`578729e`); the azure half inherits it by reusing that processor. **+2 (2026-11-25)** — `a588a7bc4`: `azure-openai-responses.ts` builds its prompt through `prepareResponsesPrompt` (same tools and input; no behaviour change for Azure). `8a57d42a5`: failed attempts reach `onResponse`. ~~+1 half (2026-12-08) — `1174d0a04` (#11063): `azure-openai-responses.ts` sets temperature after reasoning and only when `sendsTemperature(model.compat?.supportsTemperature ?? true, params.reasoning?.effort)` holds; land it through `ai/providers/openai_temperature.go` (`temperatureSupport.sends`, shipped `07bb315` for Completions/Responses). Oracle: `temperature-compat.test.ts`.~~ **Withdrawn 2026-12-10:** upstream reverted `1174d0a04` exactly (`699e93dfe`), so this adapter keeps its pre-`1174d0a04` temperature handling. |
| 5 | **Google Vertex** | 710 LOC | ~2 | IN under E2's transparent-wrapper rider (`@google/genai`). ADC is the risk — scope it to the credential paths Go reaches with stdlib. | **+1 (2026-09-24)** — `002fc8385`: `onProviderStreamEvent` fires first in the googleStream loop with the `generateContentResponseFromVertex` shape (+ `sdkHttpResponse`); mirror `google.go`'s shipped callback (the Generative-AI half shipped this cycle). Oracle: the Vertex case of `google-raw-stop-reason.test.ts` › 'forwards each SDK chunk in order before normalizing it'. **Rider (`a328aa89a`):** route `options.headers`/`model.headers` through `headerObject.applyAsRecord(h, literals...)` (the case-folding `providerHeadersToRecord` shipped this cycle), passing the SDK's own default headers as literals in their exact spelling, never a bespoke merge. **+1 (2026-10-19)** — `1692bba63`: Gemini 4 and later send `thinkingLevel` (`usesGoogleThinkingLevel`, shared with `google.go`, shipped `2c687bb`). The motivating model is catalog `google-vertex/gemini-4-argon` (#10890: Vertex rejects `thinkingBudget`), which fails "Provider google-vertex has no API implementation for "google-vertex"" until this row lands (D107). Measured against pi 1.3.0: with an api key it posts to `https://aiplatform.googleapis.com/v1/publishers/google/models/gemini-4-argon:streamGenerateContent?alt=sse` with google's `thinkingConfig`. **+1 (2026-10-23)** — `adc5fa9f8`: `google-vertex`'s client headers come from `getIdentityHeaders(model, identity)` on both the ADC and the API-key paths. **+1 (2026-11-14)** — `f72f799a4`'s `google-vertex.ts` half: custom fetch reaches both client paths (`buildHttpOptions` always passes `fetch ?? globalThis.fetch`, because without one `@google/genai` installs a per-request dispatcher that disables undici's header and body timeouts), `automaticContinuation: false` (SDK-local, no wire change) and `CONTINUATION` → `length` through the shared `google-shared.ts`. The google half shipped (`131ae86`). **+1 (2026-11-21)** — `fe8a6f5dc`'s Vertex half (#12371): `google-vertex.ts`'s `buildParams` calls `supportsGoogleStrictToolSampling(model)`, so `compat.supportsStrictMode` overrides the Gemini 3+ id check there too, and the shared `getGeminiMajorVersion` is unanchored (`vendor-gemini-4-argon`). The shared half SHIPPED in `ai/providers/google.go` (`8056cd2`); the adapter must call that function with the model, not the id. **+1 (2026-11-23)** — `117eac3a0`'s Vertex half (#12330): `google-vertex.ts` counts chunks and keeps the first `promptFeedback.blockReason` report through the shared `formatGooglePromptBlockError("Google Vertex", …)`, so a stream with no finish reason fails with "Google Vertex prompt blocked: …" (not retryable) or "Google Vertex stream ended without a finish reason after receiving N chunk(s)". The shared formatter SHIPPED as `googlePromptBlockError(providerName, feedback)` in `ai/providers/google.go` (`3b2a7a7`); call it with "Google Vertex". Oracle: `google-stream-errors.test.ts`'s Vertex row. **+2 (2026-11-25)** — `001ffff32`'s vertex half: xhigh sent as `XHIGH`, budget models use the high budget for xhigh, the five 3.x finish reasons map to error, and the shared `getGoogleBudget` table fixes Vertex Gemini 2.5 Flash-Lite getting Flash budgets (the google-generative-ai half shipped, `0f9e9db`). `8a57d42a5`'s vertex hunk: `retryGoogleRequest(…, model, …)` reports failed attempts to `onResponse` with no headers. ~~+1 half (2026-12-08) — `1174d0a04` (#11063): `google-vertex.ts` omits `generationConfig.temperature` when `model.compat?.supportsTemperature === false` (the google-generative-ai half shipped, `07bb315`). Oracle: `temperature-compat.test.ts`.~~ **Withdrawn 2026-12-10:** upstream reverted `1174d0a04` exactly (`699e93dfe`), so this adapter keeps its pre-`1174d0a04` temperature handling. |
| 6 | **Mistral conversations** | 963 LOC | ~1.5 | JSON over HTTPS, header auth. | **3** — `6c87d9a02` (2026-08-29: merge indexed Mistral tool-call chunks — `consumeChatStream`'s `toolBlocksByKey` is rekeyed from the composite `` `${callId}:${index}` `` string to `toolCall.index ?? callId`, so chunks of one call that arrive with differing ids still merge. No Go base: `ai/providers/` has no mistral adapter, only registry-level references in `ai/envkeys.go`, `ai/types.go` and `coding/resolve.go`), `96617628e` (2026-09-08: `usesReasoningEffort` widens from the exact ids `mistral-medium-3.5` to the prefix `mistral-medium-`, so every reasoning-capable `mistral-medium-*` model sends `reasoning_effort` instead of prompt-mode reasoning. No Go base: `ai/providers/` still has no mistral adapter, only registry-level references in `ai/envkeys.go`, `ai/types.go` and `coding/resolve.go`), `4bd3f48df` (2026-09-10: `usesReasoningEffort` gains the exact id `zai-glm-5-2`, so Mistral-hosted GLM-5.2 sends `reasoning_effort` when thinking is on instead of `prompt_mode`, which Mistral ignores for that model (#9375); thinking off still sends neither. `mistral/zai-glm-5-2` is already in the shipped catalog as a `mistral-conversations` model, so the adapter must carry the id when it lands, and pi's two new `mistral-reasoning-mode.test.ts` cases are its oracle. No Go base: `ai/providers/` still has no mistral adapter) **+1 (2026-09-24)** — `002fc8385`: `consumeChatStream` takes `onProviderStreamEvent` and awaits it on `event.data` before `output.responseId \|\|= chunk.id`. Oracle: `mistral-http-transport.test.ts` › 'forwards each parsed SSE payload before normalizing it' (unknown `provider_metadata` round-trips). **+1 (2026-09-27)** — `8930b9ec0`: `consumeChatStream` skips an empty text delta (a string item, or a `{type: "text"}` item whose text is empty after `sanitizeSurrogates`) instead of opening a text block: GLM models on Mistral send empty deltas around thinking and tool calls, and a block opened for one splits the thinking into several blocks, which Mistral rejects on replay. Oracle: `mistral-http-transport.test.ts` › 'ignores empty content deltas'. **+1 (2026-09-29)** — `dc84c1ac0`: `streamSimple` sends the requested thinking level to Mistral reasoning models. A reasoning model with a `thinkingLevelMap` sends `reasoning_effort` = the map's value for the clamped level (`?? "high"`), or the map's `off` value when reasoning is off; one without a map (Magistral) sends `prompt_mode: "reasoning"`. `usesReasoningEffort`/`usesPromptModeReasoning`/`mapReasoningEffort` and their model-id lists are deleted, and `MistralReasoningEffort` widens to `none\|low\|medium\|high\|max`. Oracle: `mistral-reasoning-mode.test.ts`. Its generator half is catalog-only. **+4 (2026-10-19)** — `7fb59f995`: a `finish_reason: "error"` becomes `Provider stopped with: error (server error)`, which the retry patterns accept. `6b07b4e57`: the request timeout covers only the wait for response headers ("Mistral response headers timed out after Nms"); body reads abort only on the caller's signal. `87f9a3641`'s mistral hunk: finished tool-call arguments go through `parseToolCallArguments` (`Object.assign(block, …)`; Go's `ToolCall.ArgumentsError` is ready). `911309429`: another model's thinking is dropped, through the shared `transformMessages` (`ai/providers/transform.go`), automatic once the adapter uses it. **+1 (2026-10-23)** — `adc5fa9f8`: `mistral-conversations`' request headers open with `getIdentityHeaders(model, identity)`. **+1 (2026-10-24)** — `f715a15c1`: `consumeChatStream` feeds tool-call argument deltas to one `ToolCallArgumentsStream` per call (`ai/streaming_json.go` once it lands this cycle) instead of re-parsing the buffer, with stream state kept off the content blocks. **+1 (2026-11-16)** — `2c2a77f9f`: strict tools are opt-in (#12148: Mistral Large 4 can go silent for minutes before a strict tool call). `buildChatPayload` passes `model.compat?.supportsStrictMode ?? false` to `toFunctionTools`, which hands it to `resolveJsonSchemaStrictSampling` (was a hard-coded `true`; Go's `resolveJSONSchemaStrictSampling` in `ai/providers/constrained_sampling.go` already takes the flag); `MistralConversationsCompat` gains `supportsStrictMode` (default false). Oracle: `mistral-tool-schema.test.ts`. **+2 (2026-11-25)** — `4f3d2be9a` (#12455): `mapChatStopReason` drops its `"error"` case, so `finish_reason: "error"` reads `Provider stopped with: error` and is retryable through the classifier's new alternative (shipped, `9c058bb`). `da7e26cc8`: the stream reader moves onto `utils/sse.ts`'s `SseDecoder` (the shared decoder shipped as `ai/providers/sse.go`, `0fed085`). ~~+1 half (2026-12-08) — `1174d0a04` (#11063): `buildChatPayload` omits temperature when `model.compat?.supportsTemperature === false`; `MistralConversationsCompat` gains `supportsTemperature` (default true). Oracle: `temperature-compat.test.ts`.~~ **Withdrawn 2026-12-10:** upstream reverted `1174d0a04` exactly (`699e93dfe`), so this adapter keeps its pre-`1174d0a04` temperature handling. |
| 7 | ~~**session-backends**~~ (`packages/session-backends/**`) | — | — | **CLOSED 2026-10-19** — `7fd478a2e` deleted `packages/session-backends` (sqlite-node was its only backend); the port had no code for it, and the four sqlite deltas it carried died with it. Its driver answer now governs row 8's storage (Rulings, 2026-08-31 SQLite). | — |
| 9 | **Bedrock adapter** | 1,459 LOC | ~3 + consult | **CONSULT ANSWERED (2026-08-31) — TAKE `aws-sdk-go-v2` (with `config`), CONFINED TO A `github.com/sky-valley/pi/providers/bedrock` SUBMODULE** with its own tag series; the root module's graph stays at its two `golang.org/x/*` requires. Back in scope 2026-08-27. The 2026-08-27 note that parity "favours hand-rolling" is **withdrawn**: it is true that there is no pi-authored byte sequence to match, but it priced only the signer. Signing is roughly a third of the work and the credential chain is the rest — and pi carries **no credential-resolution code at all**, so `AWS_PROFILE`, ECS task roles and IRSA (all advertised in `packages/coding-agent/docs/providers.md`) work only because the SDK's default chain is linked in. Hand-rolling ships a documented-feature regression. See the 2026-08-31 ruling. | **2** — `a63fb12c1` (2026-09-01: `utils/node-http-proxy.ts` rewrites `NO_PROXY` matching — entries are normalized by stripping a leading `*.`/`.`/`*` to a bare domain, then matched by exact host OR dot-suffix, with `stripBrackets` applied to BOTH the entry and the target host, and port-scoped entries parsed for bare and bracketed IPv6. `bedrock-converse-stream.ts:207` is one of the file's only two importers, so this lands with the adapter. **Do NOT assume `http.ProxyFromEnvironment` covers it** — measured non-equivalence, see the 2026-09-01 cycle note), `8a7b0c03d` (2026-09-15: `bedrock-converse-stream.ts` `handleMetadata` sets `usage.cacheWrite1h` to the sum of `event.usage.cacheDetails[].inputTokens` over entries whose `ttl === CacheTTL.ONE_HOUR`, so the shared cost path bills Bedrock's 1h cache writes at 2× input (#9457). Checked against the 2026-07-21 generic-collapse lesson and it does NOT collapse: the generic half — `Usage.CacheWrite1h` (`ai/types.go:446`) and the `rateInput*2*longWrite` term in `ai/models.go` `CalculateCost` — shipped with the Anthropic port, and upstream's `models.ts` is untouched in range; the delta is adapter-local extraction with no Go home until the adapter lands. Oracle: `packages/ai/test/bedrock-cache-write-1h-cost.test.ts` (new, 78 lines) as amended by `4c2d91339`, which derives the expected `cost.cacheWrite` from `model.cost` instead of the literal 7.75. **Rider:** the comment at `ai/types.go:444–445` says only Anthropic reports this split — true of the port today and false the day this lands; fix it in the same commit) **+1 (2026-09-24)** — `002fc8385`: `onProviderStreamEvent` fires first for every SDK union item, exception items included, BEFORE the adapter throws on them. Oracle: `bedrock-raw-stop-reason.test.ts` (errorMessage `bedrock stream failed`). **Rider (`a328aa89a`):** custom headers via `headerObject.applyAsRecord(h, literals...)`, the SDK's defaults passed as literals. **+6 (2026-10-19)** — `69f0be6f0`: Claude replays send `thinking.block_binding {prefix_mismatch_behavior: "drop_block"}` and `anthropic_beta: ["thinking-binding-controls-2026-08-01"]` for Opus 4.7/4.8/5, Sonnet 5 and Fable 5, never on GovCloud. `2989eb581`: reasoning effort for OpenAI models on Bedrock. `f76c1db66`'s bedrock half: Haiku 5.5 joins the adaptive-thinking, xhigh, block-binding and prompt-caching predicates. `87f9a3641`'s bedrock hunk: finished-call arguments through `parseToolCallArguments`. `5ab7fe74c`'s bedrock hunk (Claude only): an error tool result's images go after the tool results, through `splitErrorToolResultImages` (`ai/providers/transform.go`) as `convertAnthropicMessages` does. `911309429`, through the shared `transformMessages`. **+1 (2026-10-23)** — `adc5fa9f8`: `bedrock-converse-stream`'s request headers open with `getIdentityHeaders(model, identity)`. **+1 (2026-10-24)** — `f715a15c1`: `bedrock-converse-stream` feeds tool-call argument deltas to a `ToolCallArgumentsStream` per call and keeps the stream state, including the redacted-reasoning chunks joined into `thinkingSignature` (`bytesToBase64(open.redactedChunks)`) at block end, off the content blocks. Oracle: `bedrock-stream-state.test.ts`. **+1 (2026-10-28)** — `842c73170`'s Bedrock half: `bedrock-converse-stream` retries once with preferred-strict tools disabled (`convertToolConfig(…, disablePreferredStrictTools)`) when Claude on Bedrock rejects the request with a strict-tool-limit message (`isStrictToolLimitErrorMessage`, shared with Anthropic — that helper and `prefersJsonSchemaStrictSampling` shipped with the Anthropic half). Oracle: `bedrock-strict-tool-fallback.test.ts`. **+1 (2026-11-09)** — `45344bd3a`'s Bedrock half: `bedrock-converse-stream` starts with `disablePreferredStrictTools = hasExceededStrictToolLimits(options.sessionId)` and calls `markStrictToolLimitsExceeded(options.sessionId)` when it falls back, so a session Claude on Bedrock rejected sends its prefer tools non-strict from then on. The session set is shared with Anthropic and SHIPPED with the Anthropic half (`ai/providers/strict_tool_limits.go`, `47d4d26`): use `strictToolLimitSessions`, never a second set. Oracle: `bedrock-strict-tool-fallback.test.ts`. **+1 (2026-11-21)** — `be269f57b` (#12365): with `HTTPS_PROXY` set, the default credential chain (SSO and SSO OIDC clients included) is given the Bedrock client's proxying request handler (`config.credentialDefaultProvider = init => defaultProvider({...init, clientConfig: {...init.clientConfig, requestHandler}})`, new dependency `@aws-sdk/credential-provider-node`); explicit keys keep precedence and need no proxy. In `aws-sdk-go-v2/config` the credential chain's clients take the loaded config's HTTP client, so the Go base port gets this by building one proxying `HTTPClient` and passing it to `config.LoadDefaultConfig`. Oracles: `bedrock-proxy-credentials.test.ts`, `bedrock-credentials.test.ts`. **+2 (2026-11-26)** — `c89effc72` (#12551): `buildAdditionalModelRequestFields` returns nothing only when `!model.reasoning`; for a model that is neither Anthropic Claude nor OpenAI GPT (Kimi K3, GLM 5.3 — the flat-`reasoning_effort` families) it sends `{reasoning_effort: thinkingLevelMap[options.reasoning ?? "off"]}` when that value is a string — off included, since without a value Kimi K3.1 reasons at max — and nothing otherwise (Nova and Grok have no map); the `gpt-` branch becomes the fallthrough after `gpt-oss`. Its `catalog/providers/amazon-bedrock.ts` half takes the efforts from models.dev (Catalog regen checklist). Oracle: `bedrock-thinking-payload.test.ts`. `f81d4bfda` (#12555): `convertMessages` skips assistant `thinking` blocks when `model.compat?.supportsReasoningReplay === false`; the new Bedrock compat field (`compat-schema.ts` `BedrockCompatProperties`, default true) is set false by the catalog for Kimi K3 models. Oracle: `bedrock-convert-messages.test.ts`. **+1 (2026-12-04)** — `d4464a67e` (#12822): the adapter rejects a custom `options.fetch` (one that is not `globalThis.fetch`) before it builds the client, ending the stream with `Custom fetch is not supported by the Amazon Bedrock adapter`. In Go: a non-default `StreamOptions` HTTP doer must error the same way once the submodule lands, since the AWS SDK's own transport would otherwise skip it silently. Oracle: `fetch-option.test.ts` (the Bedrock case). ~~+1 half (2026-12-08) — `1174d0a04` (#11063): `inferenceConfig.temperature` is omitted when `model.compat?.supportsTemperature === false`; `BedrockCompat` gains `supportsTemperature`. Oracle: `temperature-compat.test.ts`.~~ **Withdrawn 2026-12-10:** upstream reverted `1174d0a04` exactly (`699e93dfe`), so this adapter keeps its pre-`1174d0a04` temperature handling. **+1 half (2026-12-16)** — `ad224e730`'s Bedrock hunk: `bedrock-converse-stream.ts` appends `[client]` (the identity's client token, `getClientName`) to the AWS SDK user-agent pairs when non-empty. `ai.GetClientName` shipped this cycle. Oracle: `bedrock-user-agent.test.ts`. **+1 half (2026-12-22)** — `0f4cef67ba`'s Bedrock hunk: a `ValidationException` is classified by the shared `strictToolRejectionReason` (the anthropic half is ported: `ai/providers/strict_tool_rejections.go`, `262916d`), its reason goes in `bedrock_strict_tools_fallback`'s `details.reason`, and Bedrock shares the rejected-session set; Bedrock gets no `schema_enforcement_failed` handling. Oracle: `strict-tool-rejections.test.ts`, `bedrock-strict-tool-fallback` cases. **+1 half (2026-12-22), REVISES the 2026-12-16 half** — `aaf8155f37`: `bedrockUserAgent` never appends the client token (only pi.dev and its subdomains receive it), and `getClientName` is deleted upstream (`ai.GetClientName` deleted with it, `e05ef6a`). Oracle: `bedrock-user-agent.test.ts` at `aaf8155f37`. |
| 10 | **Codex adapter** | 2,228 LOC | ~3 + consult | **CONSULT ANSWERED (2026-08-31) — NO DEPENDENCY REQUIRED TO SHIP.** Upstream takes no third-party package here (`node:zlib` builtin, `globalThis.WebSocket`), and the consult's premise — "zstd decompression" — does not exist: it is request-body compression only, SSE-path only, with a `return null` fallback to plain JSON. **zstd: take nothing**, mirroring upstream's own null-compression branch. **WebSocket: deferred to the WS slice**, pre-decided as `github.com/coder/websocket` in the **root** module (not a submodule — see the ruling). Ship SSE first; an SSE-only adapter is an upstream-defined runtime state, not a parity gap. **Blocked on entry 1** — Codex is OAuth-only and the port's OAuth seams have zero implementers. Back in scope 2026-08-27. | **2** — `a63fb12c1` (2026-09-01: the same `utils/node-http-proxy.ts` `NO_PROXY` rewrite; `openai-codex-responses.ts:972` is the file's other importer. Shares the delta with entry 9 — **the two entries do not sum**, it is one upstream change landing in whichever adapter ships first), `e86102f18` (2026-09-10: `buildRequestBody` stops collapsing a `null` `thinkingLevelMap.off` into `"none"` — `reasoningEffort: "none"` now sends the mapped value only when the key is DEFINED, so a null mapping suppresses the `reasoning` block instead of forcing `effort: "none"` — and a request that passes NO `reasoningEffort` at all now sends `reasoning: {effort: thinkingLevelMap.off ?? "none"}` whenever the model reasons and `off` is not null. No Go base: `grep -rin codex --include='*.go'` finds only the `APIOpenAICodexResponses` api id, a tool-call-id provider-set entry and a default-model row — `ai/types.go:583` states the adapter is deliberately not ported. Checked against the 2026-07-21 generic-collapse lesson and it does NOT collapse: `openai_responses.go` is a different adapter with its own effort mapping) **+1 (2026-09-24)** — `002fc8385`: `mapCodexEvents` fires the callback for every parsed SSE and WebSocket event before the type check; a throwing callback is wrapped as `ProviderStreamEventCallbackError` (message `formatThrownValue(cause)`), which `isCodexNonTransportError` accepts, so it skips the WebSocket retry and the SSE fallback. Oracle: `openai-codex-stream.test.ts` (5 events, `response.done` in the WS fixture). **+1 (2026-09-30)** — `02eed88fd`: the provider's display name becomes "OpenAI Codex (legacy)" now that the `openai` provider signs in with ChatGPT. The Go provider is named by its id until this row lands. **+1 (2026-10-19)** — `0cf65d2bf`: `buildBaseCodexHeaders` sets its `originator`/User-Agent defaults first, so a caller's headers override them. **+1 (2026-10-20)** — `caa6967b6`'s codex hunk: `buildRequestBody` resolves its transcript tools through `getResponsesToolSupport({supportsMidConvoSystemMessages, supportsAdditionalTools, supportsToolSearch})` (`"changes"` / `"additions"` / `"none"`), the shared Responses conversion shipped this cycle in `ai/providers/openai_responses.go`; the adapter must call it the same way. Codex passes `includeSystemPrompt: false`, which Go's shared conversion does not model (no other caller passes it): carry pi's `if (!isLeadingSystemMessage || includeInitialSystemMessage)` guard around the removal notice and its unavailable-tool bookkeeping when this lands. **+1 (2026-10-23)** — `adc5fa9f8` + `04a93bad8`: `openai-codex-responses`' headers open with `getIdentityHeaders(model, identity)`; the Codex `originator` header stays `pi` whatever the attribution (`04a93bad8`). **+1 (2026-11-03)** — `90b42bca6`: the SSE retry backoff's `sleep(ms, signal)` removes its abort listener when the timer fires (`{ once: true }` plus `removeEventListener` in the timeout), so a long-lived signal no longer accumulates listeners across retries. In Go a `select` on `ctx.Done()` and a timer has nothing to remove; carry it as a test that a completed backoff leaves no pending abort handling. **+1 (2026-11-06)** — `36142c1c7`: the provider's display name is `OpenAI Codex`, no longer `OpenAI Codex (legacy)` (`providers/openai-codex.ts`'s `name`). The port carries no provider display name for Codex today; it lands with the adapter. **+1 (2026-11-17)** — `bb1a2b354` (#12229, #12124): `SESSION_WEBSOCKET_MAX_AGE_MS` drops from 55 to 45 minutes, so a request starting on a reused cached socket has at least 15 minutes before the server's 60-minute connection limit. The classifier half (`websocket.?connection.?limit.?reached` in `retry.ts`) shipped as `5d4c2ce`. Oracle: `openai-codex-stream.test.ts`'s mock-WebSocket cases at `bb1a2b354` (the limit error after metadata, rate-limit metadata or partial thinking leads `retryAssistantCall` to a second, fresh socket with no `previous_response_id` and no SSE fallback; the age test rotates at 46 minutes). **+3 (2026-11-20)** — `edfe6b2ef`: the system prompt goes into a leading developer input item instead of top-level `instructions` (the `"You are a helpful assistant."` fallback and the `includeSystemPrompt` conversion option are gone; the shared conversion's option was never in Go, so `openai_responses.go` is unchanged). `fcc33744b`: thinking-level changes on models with `supportsMidConvoEffort` travel as `configuration_update` items with a fixed request `reasoning.effort` of `medium` and the level recorded as `providerThinkingLevel` (`getConfigurationUpdateEffort`, `resolveReasoningEffort`); off is sent as effort `none` on reasoning models; `max_output_tokens` is sent (floor 16) when `supportsMaxOutputTokens` allows it. Its generator half (`OPENAI_MID_CONVO_EFFORT_MODEL_IDS` shared by openai and openai-codex) is on the catalog checklist. `03de604b8`: Codex's `response.done` carries `input_transformations` into the shared processor's diagnostic (shipped for the shared processor as `578729e`). Oracles: `openai-codex-stream.test.ts` and `openai-responses-input-transformations.test.ts` at `f472efdc1`. **+1 (2026-11-23)** — `69a699348` (#12367, motivated by the Codex WebSocket: after the connection expires the full resend must match the API's stored items, or GPT-6.2 drops later reasoning as `prefix_mismatch`): replayed `function_call`/`custom_tool_call` items carry `status: "completed"`. It lives in the shared Responses conversion, SHIPPED in `ai/providers/openai_responses.go` (`36edb46`); the adapter inherits it by calling that conversion. **+2 (2026-11-25)** — `a588a7bc4` (#12437): Codex pins request effort to the initial selection — `prepareResponsesPrompt(…, {effortBaseline: "initial"})` puts the first effort in the top-level `reasoning` and emits a `configuration_update` only when it changes (the shared `renderResponsesTranscript` refactor is behaviour-neutral for openai-responses). `da7e26cc8`: its SSE reader moves onto `SseDecoder`. **+1 (2026-11-29)** — `b9aae3596` (#12444): `requestBodyWithoutInput` (`api/openai-codex-responses.ts`) also strips `max_output_tokens` before comparing request bodies for WebSocket continuation, so a shrinking context-window clamp no longer drops `previous_response_id` and resends the full history. Request-body behaviour: a golden surface once the WS slice exists. Oracle `openai-codex-stream.test.ts`. ~~+1 half (2026-12-08) — `1174d0a04` (#11063): `openai-codex-responses.ts` never sends temperature (the `temperature` body field is deleted: the ChatGPT Codex backend rejects it at every effort, including none); compat `supportsTemperature` is ignored there. Oracle: `temperature-compat.test.ts`.~~ **Withdrawn 2026-12-10:** upstream reverted `1174d0a04` exactly (`699e93dfe`), so this adapter keeps its pre-`1174d0a04` temperature handling. |
| 8 | **Durable** — `packages/durable` (`@earendil-works/pi-durable`: the durable harness and task runtime, storage backends, the `env/` ExecutionEnv, its tools and code mode, the `./testing` suites), plus the chord exports whose consumer is durable (`./output`, `./sqlite`, `./sqlite/node`) | 26,012 LOC / 84 files of `src` at `d2e7d8b7c` | not yet sized | **FUNDED 2026-08-27**; shape: the 2026-09-03 mirror (see "Durable shape"). **Retitled 2026-10-19:** `7fd478a2e` deleted `packages/agent/src/harness/**` and `search/**`, so this row is `packages/durable` alone (the Pico kernel moved there on 2026-09-18, `080160162`), and the harness, `pico3/**` and agent-Pico deltas it carried are pruned. **Shipped ahead of the base:** slice 8b-i (`b677517`, `7c3ea77`) — the `ExecutionEnv`/`FileSystem`/`Shell` contract as `coding/execenv.go`, at the harness shape of `ccfe79ed2` + `3e4bc2680`, its provenance re-pointed to `packages/durable/src/env/{index,node}.ts` (`8adf788`); a hunk on a method `LocalEnv` has is an ordinary `port`. **Durable `ExecutionEnv` members with no Go interface yet** (measured at `d2e7d8b7c`): `FileSystem.id` (`"node:local"`); `openBinaryReader` → `BinaryReader{info, read, scanLines → LineScan, close}`; `truncateFile`; `flushFile`; optional `listFiles` (`ListFilesOptions`, `FileListing`); `openDirReader` → `DirReader`; `watch` (`WatchTarget`, `FileChange` (kind-tagged since `5f312dac4`), `FileWatcher{mode, stop}`); `createDir`; `remove`; `createTempDir`; `createTempFile`; `cleanup` on FileSystem (Go has `Shell.Cleanup` only); `writeFile`/`appendFile` of `string \| Uint8Array`; and Durable's `exec` — `string \| argv` (argv runs without a shell), output only through `onOutput(text, ctx, {stream, skipped?})`, `spill` and `window` options, `{exitCode, spillPath?}` — where `coding.Shell.Exec` is the older collect-stdout/stderr shape; typed `ExecutionError{code, spillPath?}` and `FileError{code, path?}`. Semantics that already differ: `readTextLines` with `maxLines <= 0` returns `[]` (Go: no limit); a non-file/dir/symlink is `FileError("invalid")` (Go: `FileKindOther`); exec `timeout <= 0` is `ExecutionError("timeout")` (Go: no timeout). `NodeExecutionEnv` takes a `shellPath` option and its no-bash error reads "3. Configure an explicit shellPath" (`LocalEnv` has no option and returns coding's "3. Set shellPath in settings.json"); `EnvBashOperations` truncates a fractional timeout to whole seconds for `ShellExecOptions.TimeoutSeconds`, so 0.5 means no timeout (2026-10-20). **pi-env carries these types today** in package `env` (`FileError`, `ExecutionError`, `BinaryReader`, `DirReader`, `LineScan`, `ListFilesOptions`, `FileListing`, `WatchTarget`, `FileChange`, the exec option types; `RemoteExecutionEnv.RunShell`/`RunProgram` for Durable's exec). When this row lands they move to the Go durable package, `RemoteExecutionEnv` implements its `ExecutionEnv`, and pi-env's differential "read and bash tool results" case lands with Durable's tools. Re-align `TestTextLineReaderMatchesPiContract` (transliterated from the deleted harness test at `3e4bc2680`) with `packages/durable/test/env-node.test.ts` then. SQLite: Rulings, 2026-08-31 SQLite. Durable Object adapters (`da866ada1`'s `./storage/sqlite/cloudflare`, now chord's `./sqlite/cloudflare`) have no meaning in Go and are dropped. | **Carried: 32** (durable only). **+4 (2026-09-23)** — `packages/durable` (`@earendil-works/pi-durable`): `8158b0321` versioned document storage (memory storage + types); `5901c9b9e` a SQLite storage backend on Node's builtin `node:sqlite` (`storage/sqlite/**`, new `./storage/sqlite` and `./storage/sqlite/node` exports) — the driver question is already answered by the 2026-08-31 ruling: `modernc.org/sqlite` in a `backends/sqlite` submodule, never the root module; `898ab8040` a JSONL storage backend plus `env/**` (node environment, output capture, truncation, adaptive publisher); `b313731b8` JSONL sidecar reclamation. **+1 (2026-09-24)** — `b45597504`: `packages/durable`'s storage conformance suite moves from `test/` into a published `./testing` export (`createStorageConformance`, `registerStorageConformance(runner, name, withStorage)`, `createExpectAssertions`, the `StorageConformance*` types) and the memory/JSONL/SQLite backend tests are rewired onto it. Land it with the durable base port as a Go testing helper package. **+5 (2026-09-25)** — `packages/durable`: `601437d5a` `env/utils/output-capture.ts` reports `truncatedBy` from the retained window's own decision and a trailing newline's `lastLineBytes`, keeps a four-byte allowance past twice the byte limit, and fixes `truncateHead`/`truncateTail`'s `truncatedBy` (only omitted lines prove the line limit) — durable's fork only: `coding-agent/src/core/tools/truncate.ts`, which `coding/truncate.go` mirrors, keeps the old rule at `49681e1b7`, so the port must not carry the fix across; `3f0573877` exports the storage benchmark workloads from `./testing`; `19a0361be`'s durable half, transactional sessions and documents (`session/{session,transaction,publications}.ts`, `documents.ts`, the storage backends and `types.ts`), which copies with chord's `copyJson` — build it on `chord.CopyJSON`, shipped this cycle; `5d4de953c` checkpoints and document migrations; `5fd446ca1` document replay (conformance cases added). **+2 (2026-09-27)** — `packages/durable`: `507d7649e` conversation document forks (`session/forks.ts`: when a fork is created, the backend copies the conversation's documents by policy; `Tx.createConversation()` is split from `Tx.forkConversation()` and raw conversation-record input goes; `ConversationQuery` on Storage and transaction conversation scans; `errors.ts` holds `ReadAfterWrite` and the new `StorageRejected`, for a batch storage rejected before any durable effect; conformance cases added); `04b5bad66` typed IDs and explicit ownership (branded numeric ID types in `ids.ts` replace untyped record ids and the `TaskRef` wrapper, with a result-typed `TaskId<R>`, branded commit sequences and a generic `Storage.mintId()`; a conversation is created explicitly ownerless or task-owned; a task's conversation membership is immutable after creation). `d6af72e18` rewrites only `test/scratch.ts`'s usage examples (n/a). **+4 (2026-09-29)** — `packages/durable`: `35180b9df`'s durable half, document states and buffered watches (`session/observation.ts`, new, 289 lines; `session/session.ts`, `session/transaction.ts`, `types.ts`; `session/publications.ts` shrinks as delivery moves into observation); `11894012d`, deltas since base exposed to checkpoint predicates (`documents.ts`, `session/{session,transaction}.ts`, `storage/memory.ts`, `storage/sqlite/storage.ts`, `types.ts`); `3883fcb1f`, the openable Harness with its registry and conversation config (`harness/{config,context,harness,registry,types}.ts`, new, ~1,035 lines; `entries.ts`, `index.ts`); `cb7969d21`, the durable task runtime (`harness/scheduler.ts`, new, 703 lines; `tasks.ts`, `types.ts`). No Go base: `grep -rn --include='*.go' -i -e pi-durable -e 'package durable'` is empty. The milestone docs commits `cd5ff1125` and `034be02d2` are n/a. **+5 (2026-09-30)** — `837d8a16b` (Package 15: the first runnable chat turn — `harness/{generation,scheduler,submissions,prompt,live}.ts`, `session/transaction.ts`), `445770e03` (Package 16: the first coding-agent tool turn — `harness/{tool,output,post-tools}.ts`, `env/{node,utils/output-capture,utils/adaptive-publisher}.ts`, `tools/{bash,edit,edit-diff,read,write,image}.ts`), `47f65f1a3` (Package 17: inbox, reset, usage, conversation view and experimental events — `harness/{inbox,usage,view,events}.ts`, `session/observation.ts`), `2532a0bef` (Package 18: conversation abort, ownership cascades, subagent handles), and `ba7d5fbed`'s durable half (TypeBox dropped from `harness/generation.ts`; its `pi-ai/models` package entry is packaging, E1). `1b347794e` adds only race tests for `2532a0bef` — the oracle to start from. The spec and README commits are n/a. **+11 (2026-10-01)** — the async SQLite storage PR (`f3e68e8ea` async storage, `fd3af5ee2` transaction handle to callbacks, `cd0ba2fab` SQL-text queries with a per-connection statement cache, `77ac62f22`, `a0feabda7`, `ed391c4f0` queue and close hardening, carried by merge `8f89293a2`; `storage/sqlite/**`), `03180653c` (Package 19: structured concurrency — task ownership, waiting, completing holds, bottom-up abort; `harness/scheduler.ts`, `post-tools.ts` deleted), `ed0d6b91b` (Package 20: compaction and overflow — new `harness/compaction.ts`), `b56702ad3` (Package 21: extensions and per-conversation agents — new `harness/{agent,define}.ts`, `registry.ts` −334, `config.ts` emptied), `49683a364` (Packages 22–23: lifecycle conformance and the task-graph view, new `harness/task-graph.ts`). The spec and README commits are n/a; `5609b0d6c`'s experimental TUI agent on pi-durable is E1 (unexported, `dist/experimental` is not published). **+57 (2026-10-19)**, plus riders. *Env:* `1543dd8f6` (`flushFile` on a directory is `is_directory`), `4748c627a` (bounded binary and directory readers, argv exec with stream info, the published `./testing` env conformance suite), `acfc60198` and `be882f3fa` (conformance timing), `a19c09d9b` (a bounded read tool over `BinaryReader.scanLines`; `env/{decode,line-scan}.ts`), `a84510819` (`FileSystem.watch`, `env/node-watch.ts`), `864777ba6` (polling watches on Windows), `1965a8069` (the FSEvents 500 ms settle rescan), `cd60a5b99` (watcher coverage, growing reads, output BOM), `abfe62928` (optional `listFiles` with conformance). *Tools and output:* `cdf79797b` (windowed shell output with counted skips, `ShellOutputSkip`), `68c22123b` (powershell over argv exec), `42a3497d0` (read returns images; Photon's Go equivalent is `coding/imageresize.go`, no consult), `cdaf6c227` (image preparation off-thread: a goroutine), `b04299717` (base64 with `btoa`), `4a5d37291` (`OutputBuffer` and `Progress` move to chord's `./output`), `f75b3240a` and `ec1be23eb` (`Progress` takes an injectable `ProgressClock`; its timer re-checks the clock). *Harness:* `70eceaade` (a persisted per-conversation provider session id, UUIDv7), `674d64f09` (configurable progress commit intervals), `68ccef176` (a scanned context range reused), `b0114ef5f` (models on `ToolExecutionApi`/`HookApi`), `76f6c06da` and `636703a0a` (context as of an earlier entry, as an options object), `92216fa15` (the initial system message leads context), `ae92585d3` (settings failures reported), `eba849739` (nested tool calls, structured output, callers; storage errors end the Session), `cb4375493`, `4ac0bd8c7` (one document per nested call, `ownedTasks()`), `e37cdc420`, `ea448f454` and `eb2fce43d` (scheduler indexes, bounded ownership, wait-cycle rejection), `f44707e7f` (`documentRetentionMs`), `e6b9a6af5` (inputs as application entries), `89e5c2c07` (a failed blocking compaction fails the run), `d77d2752e` (a schema tool's error result gives programs its output), `5713c9507` (the system baseline after a compaction that keeps assistant messages), `77332f7a3` (deferred tools and `tool_search`), `6085986e4` with `c4cf7957b`/`790271cd0` netting to its tree (per-model `compaction.modelOverrides`; `ToolControl.terminate` a boolean), `7ec1f648e` (`models`/`settings` as per-use getters), `ea7c64843` and `00bf7193d` (Durable Object hosting timers), `a30c2a81d`, `440a5fcdb`, `5ba1cbaf3` and `91b33cab3` (crash-loop guard, report sources, a failed-run inbox, blocked tasks, typed `ReportInfo` reasons). *Code mode:* `7b597d148`, `127b77121`, `04566631c`, `8bb180bec`, `c661bc574` (`pi-durable/codemode`). *Storage:* `4dd2af42c` (scans in either order), `da866ada1` (in-memory context; its Durable Object SQLite adapter is dropped), `f7e3cb543` (namespaced SQLite, #10937), `c268154ca` (the SQLite drivers move to chord's `./sqlite{,/node,/cloudflare}`). *Telemetry:* `48909d987`'s `HarnessOptions.telemetry`; `2ec55d808`'s `DURABLE_TELEMETRY_SCHEMA`, the `pi.durable.submit`/`pi.durable.phase` spans, stored trace carriers on submissions and tasks, `TaskOptions.trace`/links, the phase/active-task/report metrics and `harness/telemetry.ts` — the Go pieces it needs (propagation, links, `NewTypedMetrics`, `SchemaDefinition`) shipped in `061629c`. Riders: `15e7bdc14` (no thinking in the compaction summary), `f11e50f72` (`output.ts`'s linear join), `36a686ee8` (durable task times), `ed94330a2` (the output decoder is `TextDecoder(ignoreBOM)`). **+3 (2026-10-20)** — `5c1736f82`: `checkpointWhen` becomes REQUIRED on `defineDoc`/`defineDocFamily` (`documents.ts`, `types.ts`; no default), so `Transaction` calls it unconditionally; the built-in documents set it — `CodemodeRunDoc`, `CodemodeJournalDoc` and `NestedCallDoc` `() => false` (they retire with their task), `CodemodeStoreDoc` `deltasSinceBase >= 64`. Oracles: `session-definitions.test.ts`, `codemode-checkpoints.test.ts`. `48c8f3228`: chord's `./sqlite/node` gains `NodeSqliteDatabase.exclusive()` (an operation alone on the connection, outside a transaction, rolling back a transaction it left open) and an UNEXPORTED replicated-connection wrapper (`sqlite/replication/node.ts`: automatic checkpoints off, every operation reported, a hook before checkpoint + WAL delete on close). Oracles: `test/sqlite/{node,replication-node}.test.ts`. `d9025a5f5`'s chord half: the new `@earendil-works/chord/telemetry-sqlite` export (`createSqliteTelemetry` over chord's `./sqlite` — settled spans with inline events and links, metrics aggregated per series per 10 s, a 1 s batched flush with retention, a bounded queue that drops and counts — implementing the `TelemetryStore` whose contract and in-memory implementation shipped this cycle in `telemetry/`). It lands with this row's SQLite drivers. Oracles: `test/telemetry-sqlite{,-store}.test.ts` and pi-telemetry's `test/store-conformance.ts`. **+5 (2026-10-23)** — `adc5fa9f8` + `04a93bad8`: `HarnessOptions.identity`, pi's attribution by default, applied through `withClientIdentity` over the harness's Models (`ai.WithClientIdentity` shipped). `89e309581`: chord's `sqlite/node.ts` loses WAL page replication and `sqlite/replication/node.ts` is deleted (`4759f09fb` added the rest of `replication/**` and this removed it within the cycle; not carried). `92ab53602`: storages adopt inside the commit callback, watches are retired explicitly, session observation and the task-graph/view watches, the storage conformance suite's new cases. `be14d9732`: open a Harness read-only (scheduler and session read-only mode, a new error). `42cb822f1`: durable's watches use chord's `Watch`/`NativeWatch` (row 27). Not carried: `4c25119f5` and its revert `cae9fd28a`, net zero. **+4 (2026-10-24)** — `f715a15c1`'s durable hunks: bounded error excerpts and summaries own their characters (`ownedSlice`: `harness/tool.ts` summaries, `codemode/codemode.ts`, `harness/scheduler.ts`'s task error). `da412b039`: partial commits append text and thinking deltas with chord's `appendText` (an `assignJson` plan checked by length) and apply tool-call argument changes from their own `StreamingJsonParser` over the raw `toolcall_delta` text (`harness/partial-changes.ts`, new, 166 lines; `harness/generation.ts`, `harness/json.ts`). `d8d99950a`'s durable half: `watchEvents` keeps every event batch in order (a `NativeWatch` with a snapshot replace); document, view and task-graph watches fold through chord's `PendingOps`; spec, README, example 04. `6c2fd73b0`: deferred storage of throttled commits — `persistence: {kind: "deferred", withinMs?}` on Session, Conversation, TaskRuntime and a tool's `api.commit`; adopted in memory and shown to watches at once, stored with the next commit that touches the document, before eviction, at close, or within `withinMs` (default `settings.progress.persistWithinMs`, 1000 ms); `subscribeCommits()` sees them only once stored; the partial and tool-output throttles use it (spec §1/§13, new §4.1). `38ff99177`: runs continue after tool handoffs (`harness/generation.ts`, `harness/types.ts`; oracle `harness-inbox.test.ts`). Test-only riders, not carried: `1e42501bb`, and `bdb151774` (chord fuzz timing). **+9 (2026-10-28)** — `d5b3de22d`: assistant messages record the requested thinking level (`harness/generation.ts`; oracles `harness-generation{,-recovery}.test.ts`). `8b0caefc2`: commits are published inside `Storage.commit`'s adopt (telemetry, durable's own observers, then host `subscribeCommits` a microtask later, before the waits and aborts it triggers); a throwing telemetry adapter is `host_error "telemetry"`; document watches follow their address; new synchronous observers `observeDoc`/`observeConversation`/`observeTaskGraph` (`session/session.ts`, `harness/{harness,scheduler,task-graph,view,events,types}.ts`, `types.ts`; spec rewritten). `f3255de76`: windowed `ConversationView` (`entries` over the fork-aware history, `before`; `watch(ctx, {from, min, max})`), `ConversationTranscript` (`harness/transcript.ts`: windows merged with gaps, `loadEarlier`, `fillGap`, `resume`), `pi.live.runFailure`; `watchEvents` and `harness/events.ts` are deleted. `b3a29f111`: a host death during a generation's request or poll charges one retry attempt; `restartLimit` ends tasks visibly (tool error result, `compactionFailure`, `runFailure` `restart_limit`, `task_interrupted`) and `retryTask`, `task_parked` and the `restart_limit` blocked reason are removed. `5f312dac4`: one vocabulary — observers `advance(call, ctx)`/`end(end)`, `onReport(report)` with `kind`/`error`, `session_failed` → `storage_failed`, `subscribeCommits` → `observeCommits`, kind-tagged `SessionEnd`/`ReportFrom`/`DocumentCommitChange`, `CompactionFailure`/`CompactionStatus` name their trigger (`pi.live` version 2 with a migrate), `TaskInspection.ready` → `pending`; durable's `src/env` `FileChange` is kind-tagged and `FileWatcher.close` → `stop` (the env module's mirror of that type shipped this cycle). `bb65e3e49`: codemode imports `toCodemodeIdentifier` from `pi-codemode/declarations`, not `/portable` (no meaning until row 22's split exists in Go). `89c921d8b`'s `harness/json.ts` hunk: `assignJson` reads a missing own `__proto__` member as undefined (in Go a map has no prototype; carry as a test case). Chord's sqlite (durable's code): `8025c414d` `SqliteExecutor.runCounted` resolves with the rows a statement changed (`changes()`); `db14038bd` the Node driver keeps only the 256 most recently used prepared statements per connection. Test-only, not carried: `973b74c55`. **+11 (2026-10-29, `93029a0f1..babe30a7e`)** — harness: `87eff524f` `afterTool` runs on every result a tool task writes, the Harness's own error results included (`tool_unavailable`, `invalid_arguments`, `blocked`, `interrupted`, `restart_limit`, `aborted`; `harness/tool.ts`); `1c6928b30` a call to a tool its request did not offer runs as a `pi.tool` task flagged `unoffered: true`, settling `tool_unavailable`; `fb524dd2e` continue submissions (`submit({ type: "continue" })`, `SubmissionRecord`'s `continue` variant, `RunFailureReason` `nothing_to_answer`); `f6a9db1d8` per-conversation turn limit (`AgentState.maxTurns`, `pi.live.run.turns`, `RunFailureReason` `turn_limit`); `6a2825113` `whenIdle: "reject"` (`ConversationIdle`); `cc9c52310` `Conversation.submit(tx, draft)` admits inside the caller's commit; `65fba65b2` `HookApi.entry()`/`entries()` and `TaskRuntime.entries()` read raw history; `7e15f9601` run-end tasks (`GenerationHooks.afterRun`, `runEndTask`); `018fdcf43` `pi.live` version 3 (`migrate` adds `turns: 0`). Storage: `14b4c56e5`'s durable half, `StoreStorage` on Chord v2's store, a new export `./storage/store` (`storage/store/**`, `testing/storage-conformance.ts`; needs row 27's Chord v2 store). `6eb99ad65`'s durable half: a Session's close fails synchronous observers `"session closed"` instead of ending them, and `registryReader(value, context)` over a Chord v2 registry (`harness/registry-reader.ts`, root-exported). No `src/env/**` hunk, so `coding/execenv.go` owes nothing. Examples/tests only, not carried: `3ac64a074`. **+8 (2026-10-31, `908aa7b74..44d9fb5f6`)** — `e5c6182ba`'s durable half, group commit: `Storage.commit(batches, receive, context)` resolves with `CommitResult {stored, refused?}` (replaces `commit(writes, adopt, context)`; the first batch durable's own checks refuse is not stored, nor anything after it); a Session no longer holds its line while a commit is stored (jobs wait only on a key an in-flight commit wrote); publication after the storage call settles, in line order; read caches (`session/{cached-storage,conversation-tails,keys,writer}.ts`, new) so a normal run makes no storage reads, frozen shared read results; `commitWrites` in `./testing`; every backend (`memory`, `jsonl`, `sqlite`, `indexeddb`, `store`) and the conformance suite rewritten for it. `50d9f823e` (chord `./output`, durable's code): `sanitizeOutput` removes whole 7-bit escape sequences (OSC/DCS/APC/PM/SOS to BEL or ST, CSI, short `ESC x`) before the control-character strip, across `OutputBuffer` pushes (oracle `chord/test/output.test.ts`, #11604). `044148392`: the built-in `read` declares a `structuredOutputSchema` (text, or an image's `ImageContent`), so Code Mode's `image(await tools.read(...))` works (#11015). `d280e1ffa`: `GenerationHooks.beforeProviderRequest({model, payload}, api)` replaces a generation request's provider body for that request; hooks chain in extension order, a throw is reported and the chain continues; compaction requests do not use it (#10804). `c7372af42` + `79006f061`'s durable half: `search.ts` ranks like the coding agent (exact name first, more matched query words first, a name word outweighs description mentions) and tokenizes Unicode words (`Intl.Segmenter`, NFC) — the same ranker row 23 carries. `35dfa7573`: idle checks only for conversations above tasks that became live or ended, an expiry-ordered context-range index, `wake()` from the earliest sleep. No `src/env/**` hunk, so `coding/execenv.go` owes nothing. **+1 (2026-11-02)** — `6536f8012`'s durable half (pi-schema replaces TypeBox): `harness/tool.ts`'s structured-output check compiles `outputSchema` with `compile(schema, {formats, unresolvedRefs: "reject"})` (no coercion) in a WeakMap, and reports the FIRST pi-schema error at its dotted path (`/a/b` → `a.b`, `~1`/`~0` unescaped, `root` for the value itself — the same rule as `ai/validation.go`'s `validationPath`); `tools/{bash,edit,read,write}.ts`, `tool-search/tool-search.ts` and `codemode/{codemode,models}.ts` build their schemas with pi-schema's builders (same JSON); `harness/{types,define}.ts` are type-level. The validator it needs SHIPPED this cycle as package `schema` (row 28 closed). `6291b9bcc`'s durable half is type-level (E3). **+3 (2026-11-05)** — `dbc61d647` (#10410): `harness/types.ts` exposes the thinking budget and the websocket timeout as harness options. `fabf916fc`: `SqliteStorage.commit(batches)` reads every batch's check state up front, checks each in memory against what the earlier ones left (the same prefix-stop refusals, no savepoints), and writes the accepted batches per table — small rows as one JSON-array parameter through `json_each`, text-heavy rows bound column by column within 100 parameters (`storage/sqlite/{commit,rows,statements}.ts`, new; `storage.ts` −360). `9ca159208`: `Tx.submission(id)` reads a submission record by ID (`session/transaction.ts`, `types.ts`). Test-only, not carried: `469d8651b`. **+1 (2026-11-06)** — `6d3e342b2` (#11850)'s durable half: `tool-search/tool-search.ts`'s `schemaText` follows local `$ref`s (each referenced subschema read once, so recursion and shared definitions neither loop nor inflate BM25 counts; unreferenced `$defs` and remote refs stay out), the same fix as row 23's. Oracle: `durable/test/tool-search.test.ts`. **+1 (2026-11-07)** — `922c3ff2b`: per-conversation compaction settings. `AgentState.compaction?: CompactionSettings`, set through a `pi.agent` change (`null` clears; undefined fields dropped; `reserveTokens`/`keepRecentTokens`/`backgroundTokens` must be safe integers ≥ 0, else `RangeError("compaction.<key> must be an integer 0 or more, got <v>")`, per entry of `modelOverrides` too), carried by `resolveAgent` and inherited by task-owned children and forks. `compactionPolicy(settings, model, conversation)` resolves field by field: the conversation's `modelOverrides[provider/modelId]`, the harness's, the conversation's own fields, then the harness-wide policy — except the conversation's own `enabled: false` also beats the harness's model override; the overflow path reads the agent only when it compacts (`harness/{agent,compaction,generation,types}.ts`). Oracle: `durable/test/harness-compaction.test.ts`. **+2 (2026-11-09)** — `e50dc7af9` (#11892): the harness scheduler's reservation and finalize passes take their entries out of the pending set before they plan, instead of clearing the shared set after awaiting their decision region, so a waiter or holder a publication queued meanwhile is no longer erased (tasks stuck waiting or completing) (`harness/scheduler.ts`; oracle `harness-tasks.test.ts`). `f5f4a71af`: `JsonlStorage.open()` / `openNodeJsonlStorage()` take `{ readOnly: true }` for viewers — recovery skips torn lines and unconfirmed sidecar tails in memory, reclaims nothing, creates no directory, `commit()` rejects with `JsonlStorageReadOnlyError`, and a recovery that fails while `main.jsonl` changed size (a writer's commit raced it) is retried; `HarnessOptions.readOnly` does not reach the storage open (`storage/jsonl/{index,node,storage}.ts`, `docs/spec.md`; oracles `jsonl-storage.test.ts`, `harness-read-only.test.ts`). **+2 (2026-11-11)** — `64c96d00d` (#11961): `Harness.close()` releases pi-ai session resources after joining its tasks — `ensureProviderSessionId` records each provider session id it resolves in a per-runtime set (`providerSessionsByRuntime`, a `WeakMap` keyed by the task runtime), and `beforeClose` calls `cleanupSessionResources(id)` for each once the tasks join, reporting a throw as a `host_error` (`callback: "models"`) and clearing the set; scoped to one Harness, persisted ids untouched (`harness/{harness,provider,scheduler}.ts`; oracle `harness-lifecycle.test.ts`). The Go side already has `ai.CleanupSessionResources`; pi-ai's new `./session-resources` export is packaging. `473515f9c`: suspendable work per `docs/suspendable/spec.md` — signals (`defineSignal`, `harness.signal()`/`tx.signal()`, `readSignal()`, sleeps on signals with optional `until`, `WakeReason`, waits with `policy: "any"`), tools that park (`{ sleep }`/`{ wait }`, `cancel`, `invalid_park`, `pi.tool` v4), `executeTool(..., { wait: false })` and keyed `createTask`, `SubmissionDraft.notify` → `SubmissionSettled`, `beforeTool` gates that sleep, `afterTools`/`onYield` hook tasks (`pi.generation` v3; `RunEndTask`/`runEndTask` renamed `HookTask`/`hookTask`), `durationMs` from the tool task's first run; storage conformance additions (`harness/{agent,define,generation,harness,live,parks,scheduler,submissions,task-graph,tool,types}.ts`, `signals.ts` new, `types.ts`, `session/transaction.ts`, `testing/storage-conformance.ts`; ~1,650 LOC; examples 38-46). **+3 (2026-11-12)** — `d9d535b6c` (#12041): `Waiters.add` (`harness/util.ts`) marks the waiter promise handled (`promise.catch(() => {})`) before handing it out and rejects it, rather than returning a bare `Promise.reject`, when the signal is already aborted, so a `Submission.wait()`/`waitForTask()` rejected while its job's result waits on the session line is not an `unhandledRejection` (Node-specific symptom; the portable half is that the wait still rejects with the abort reason). `628d8ab52`: `harness/scheduler.ts` finds the conversations above a changed task from the task's own conversation instead of walking its owner chain (a child lives in its owner's conversation), O(depth) to O(1) per change; the 20,000-deep chain tests are its oracle. `5e24c6b1f` (breaking): code-mode namespaces are declared by extensions — `Extension.namespace` (`{ name, description, instructions? }`, `ToolNamespace`), a tool several extensions name belongs to the first; prefix namespaces (`CodemodeNamespace.prefix`, `namespaceOf`, `CodemodeToolOptions.namespaces`) removed; the codemode section lists every selected extension's namespace as `## <name>` plus its description without tool counts (prompt byte-stable as deferred tools appear), instructions only from `describeNamespace()`, `searchTools()` searches both, `namespacesOf(extensions)` maps tools (`codemode/{codemode,describe,index}.ts`, `harness/types.ts`, `index.ts`; oracles `codemode{,-describe}.test.ts`). `75ca6e7d0`'s `env/node.ts` hunk (skip `ENOENT` between enumeration and `lstat` in `NodeExecutionEnv.listDir`) needs no Go code: `coding.LocalEnv.ListDir` already skips a child whose stat fails. **+1 (2026-11-14)** — `4be4cb4f5`'s `src/tools/read.ts` hunk: the non-vision diagnostic is gone; `ImageModel` becomes `{limits, imageUnsupportedByModel?}` and `readImage` returns `details: {imageUnsupportedByModel}` for UIs, the model seeing pi-ai's per-request placeholder. Oracle: `tools-images.test.ts`. The coding half shipped (`de2c178`). **+1 (2026-11-15)** — `76c79d8bb`'s durable half: a new `./images/fit` export (`src/images/fit.ts`: `fitImage`, `fitImages`, `createFitImagesExtension`, the `fit-images` `afterTool` hook that fits every top-level tool result's images to the conversation model's limits before it is committed, with an `info` diagnostic, code `image`, naming what changed; an image that cannot be prepared is left out with a note); `tools/image-processor.ts` gains `imageLimits(model)`, `preparedNotes(prepared)` and `fromBase64`, onto which `tools/read.ts` (same note text) and `codemode/output.ts` move. Oracles `images-fit.test.ts`, example 47. Its p2 half is n/a. **+1 (2026-11-16)** — `e67aa1a4e`: `onAbort: "keep"` on a submitted input keeps it queued through `Conversation.abort()` and abort cascades (as `afterFailedRun: "keep"` keeps a failed run's queue): the next input places it and that run answers it; `Submission.abort()` still withdraws it. The inbox item records the flag as an optional field (`harness/{inbox,types,harness,submissions}.ts`). Oracle: `harness-input-entries.test.ts`. Not carried: `f8a292842` (Stop withdraws the queue in the abort's commit) and its exact revert `684fddee0`, whose durable halves cancel. **+1 (2026-11-21)** — `32c71a6d4` (breaking, after 1.6.0): tagged unions replace `in` checks across the public types — tool parks `{kind: "sleep", checkpoint?, until?, signals?}` / `{kind: "wait", checkpoint?, on, policy}` flat (a result has no `kind`; another `kind` is an invalid park); `Wrap` `{kind: "tool"|"section", …}` (`wrapTool()`/`wrapSection()`); `onYield` results `{kind: "continue"|"tasks"}`; `beforeCompact` results `{kind: "decline"}`/`{kind: "summary", summary}`; `Conversation.submit(tx, draft)`/`ConversationHandle.submit(tx, draft)` renamed `admit` (`submit(draft, context)` unchanged); `SignalState` `{kind: "value", value}`/`{kind: "expired"}` (stored memos keep their shape); `CommitResult` `{kind: "stored"}`/`{kind: "refused", stored, refused}`. Touches `harness/**`, `signals.ts`, `session/transaction.ts`, the storage backends and `testing/storage-conformance.ts`; nothing under `src/env`, so `coding/execenv.go` is unaffected. The base port should take the tagged shapes from the start. **+1 half (2026-11-27)** — `a512c3fe2`'s `harness/usage.ts` hunk: the harness's usage sum carries `imageOutput` beside `reasoning`. **+1 (2026-11-28)** — `cdf740625`: `codemode/codemode.ts` keeps a nested tool's own truncation and spill notices off the script value and on the outer result as `nested_output_truncated` warn diagnostics — the first five truncated calls in call order (`MAX_TRUNCATION_EXAMPLES`, each message cut to 2,048 chars, `tools.<identifier>: <message>` plus the spill notice), then `Additional nested calls with truncated output: N.`; structured tools are skipped. Oracle: `durable/test/codemode.test.ts`. **+3 and 1 half (2026-11-30)** — `a30f02d85`, `e52580266`, `8195f08ad` (ERNDL-1289): the conversation view and task-graph observers keep no first revision, a reader that reused a conversation mount no longer puts it back stale, and an absent conversation still rejects, the record taken before the window's read (`harness/{task-graph,view}.ts`; oracle `harness-observers.test.ts`). `28e57fcbe`'s durable half: `SqliteStorage` scans bind their limit as `LIMIT +?` so SQLite compiles the statement once (`storage/sqlite/storage.ts`; oracle `sqlite-storage.test.ts`, `store-storage.test.ts`). **+8 and 1 half (2026-12-01)** — `1e0cc0cc0`'s durable half: `FileSystem.flushDir(path)` (`env/{index,node}.ts`; add it to the members `LocalEnv` lacks, beside `flushFile`; the pi-env client and daemon halves SHIPPED, `a7fa471`) and the JSONL storage's directory flush after its renames and new files (`storage/jsonl/storage.ts`). Durable images, ERNDL-1340: `d5cd365d4`, `c5df56a72`, `b8cbb6502`, `6a9fdb6ba`, `cf73932a9`, `e0f20e32a`, `53fdc1b58` — a second processor on the pi-images wasm beside Photon, sharing one fit policy (`images/encode.ts`, the part with Go meaning; Go's resize is `coding/imageresize.go`) and one Node thread host (`images/thread.ts`, `pi-images/**`: host lifecycle, likely no Go subject). `9efae994c`/`d4d827d1d` (the `@earendil-works/pi-images` 0.1.1 dependency) ride along. When the durable FileSystem lands, re-capture `env/testdata/differential/{linux,darwin}.json` with pi's random `flushDir` op (left out of `env/differential_test.go` until then). **+1 (2026-12-02)** — `21b2e786c`: identity strings are validated (`ids.ts`'s `identityProblem`/`checkIdentity`: a task kind, request id, document kind or key holding a lone surrogate or NUL is refused, and an empty request id or document key), session reads refuse them with `StorageRequestError` before storage, document keys go through `toWellFormed()`, and sqlite migration v3 plus the new `storage/store/migrations.ts` rewrite indexed strings from JSON literals to plain text (`json_extract`) under a CHECK refusing escaped surrogates or NUL; 103 lines leave `testing/storage-conformance.ts` (its `chord/src/store/store.ts` hunk is a comment). **+3 (2026-12-07)** — `41579bb07`'s durable hunks: `src/search.ts` (the BM25 ranker) moves to pi-codemode's `ranking.ts`, and `codemode/codemode.ts` and `tool-search/tool-search.ts` answer from pi-codemode's `discover()`/`searchCatalog()` (row 22). `fac8a1e85`: the codemode section lists namespaces one line each and names the other script-callable tools (leaving out those offered to the model), `inlineBudget` defaults to 0, the tool description shrinks and points to `api()` (`codemode/{codemode,describe}.ts`). `2f824e0f4`: `discoveryCatalog(agent)` exported (what `api()` answers from); example 21's subagent tool primes a child with its `apis`. Oracles: `test/codemode{,-describe}.test.ts`, `codemode/test/ranking.test.ts`. **+2 (2026-12-08)** — `edd7b0707` (ERNDL-1581): pi.live is version 4 — `generation.retry` and a compaction status's `retry` carry `from` (the scheduling commit's now) beside `at`, a backoff stored by an earlier version reads `from = at` (`harness/{live,generation,compaction}.ts`, `docs/spec.md`). `3b308631d`'s durable half: the codemode section opens with pi-codemode's `offeredToolsLine()` naming what offered tools resolve to in scripts (`codemode/{codemode,describe}.ts`). Oracles: `harness-compaction.test.ts`, `harness-restart-failure.test.ts`, `codemode-describe.test.ts`. **+3 (2026-12-09)** — `fb20656a9` + `3f5b89d94`: `harness/prompt.ts` `planSystemEntry` (was `planSystemEntries`) makes one minimal section patch whatever the order, tool changes through pi-ai `getToolStateChanges` (Go has `ai.GetToolStateChanges`), or none; `generation.ts` `thresholdCompaction` counts the planned entry. `8b70ad1eb`'s durable half: `harness/submissions.ts` allows input-entry kinds starting `pi.`; `generation.ts` refuses hooks the built-in tasks by identity (Generation/Tool/CompactionTask), not by the `pi.` prefix. Oracles: `harness-prompt.test.ts`, `harness-input-entries.test.ts`. **+3 (2026-12-10)** — `e69eb3ce0`: `ToolRegistration.namespace` beats the extension's; `namespacesOf`/`declaredNamespaces` (the codemode section, `api()`, `describeNamespace`) include tools' own namespaces, first declaration wins (oracle `codemode-describe.test.ts`; upstream notes it is unreleased, not in 1.9.0). `60edbb398` and `aa3323c05`'s `env/index.ts` hunks: optional `FileSystem.openFileSearch?(path, FileSearchOptions, ctx)` → `FileSearch{query(text,{limit},ctx), close}`, with `FileSearchOptions{gitignore, exclude, defer, maxEntries}`, `FileSearchMatch{path, dir, marks?}`, `FileSearchResult{matches, scanned, complete, truncated}` — another member with no Go interface, beside optional `listFiles`. (Those two commits sit past the 2026-12-10 pin; this records their durable half only.) **+1 (2026-12-11)** — `72a81685f`: an untagged prompt section takes any non-empty key; only a tagged section's key must match `^[a-z][a-z0-9_-]*$` (`TAG_KEY`), an empty key throws "Extension <name> has a section with an empty key", `instructions` stays reserved (`harness/registry.ts`, `types.ts`; oracle `harness-registry.test.ts`). `60edbb398`/`aa3323c05`'s `env/index.ts` hunks (recorded above) are now inside the pin; the pi-env side shipped as `env.FileSearch`. **+1 (2026-12-12)** — `d3a56cf94`'s durable half: `ToolNamespace.pending`, `Extension.namespaces` (`harness/namespaces.ts`); `executeTool()`'s `namespace` option resolves the call among the namespace's tools, runs and hooks it under the tool's name (recorded in checkpoints) and parks while the namespace is pending; pi.tool version 5; codemode `describe.ts`/`codemode.ts`. Oracles: `codemode.test.ts`, `harness-nested-tools.test.ts`. **+19 (2026-12-13, #12026)** — code mode parks: `f3317eaa9`, `b344cccfc`, `e569d0c01`, `51c64654f`, `614e5c2be`, `2ef346f70`, `0e5b9ccf9`, `4f52d52cb`, `702f2f36f`, `e848eb06c`, `e29f2d1ff`, `97bd22d9b`, `92318ee75`, `1ec6336f0`, `a7cd27e7d`, `565f2740d`, `e3aeeba24`, `c4b25209e`, `52d0ff095` (`src/codemode/{codemode,deadline,nested-status}.ts`): a script waiting only on parked nested calls (slot `sleeping`/`waiting`, decided synchronously by the calls' slots) stops its VM with no outcome and waits on those calls' tasks (policy `any`); a wake replays the script from its journal and reattaches calls by key, delivering calls that ended while no VM ran first (by `endedAt`, then call ID); a script with `timeout_ms` parks beside a `pi.codemode.deadline` task (installed by `createCodemodeExtension()`; with only the tool, a timed script does not park); the timeout reads "Script timed out: its deadline passed while it was not running." plus the call list (also in `details`). Oracles: `test/codemode-park{,-deadline,-restart,-kill}.test.ts`. Rider from `7d0211f53`: durable's `tools/path-utils.ts` drops `normalizeToolPath`'s leading-`@` strip (`resolveToolPath` only folds unicode spaces), so durable `read`/`edit`/`write` keep `@`. **+7 and 2 halves (2026-12-14)** — ERNDL-1783 durable tool paths: `d5d8eb722` (paths keep Unicode spaces, reads try the path as written first), `93529941f` (vary only the given spelling, place lazily, name the spelling found), `8555976a8` (vary a file URL's decoded path), `91b9b1578` (file URL forms round-trip name by name), `ef38d6842`'s durable half (the form count derived from `forms`) — `tools/path-utils.ts`, `tools/{read,edit,write}.ts`, oracle `test/tools-path-utils.test.ts`; the coding-agent half SHIPPED (`e6a00ca`). Nested-call summaries: `49d1f9cc2` (a tool's summary of a nested call, kept whole where callers list their calls), `f8ef0f3d8` (a nested call's subject is its recorded intent, once per settling attempt, reported when dropped), `18527526f` (a park stores the recorded intent; a dropped subject is its tool's `extension_error`) — `harness/tool.ts`, `harness/types.ts`, `types.ts`, `codemode/codemode.ts`, `tools/{edit,write}.ts`; oracles `test/harness-nested-{subject,summary}.test.ts`, `test/codemode*.test.ts`, `test/tools.test.ts`. `e89292e28`'s durable half: `createPowerShellTool` runs with `POWERSHELL_TELEMETRY_OPTOUT: "1"` unless `prepare` set it (`tools/bash.ts`). **+2 (2026-12-15)** — `31b25f7a3` (`harness/transcript.ts` `ConversationTranscript`: unchanged items keep their identity; one private `Missing{item, last}` per gap, lowered in place; an empty window at or before `newest` is a no-op, past it opens or widens a gap; `fillGap` matches a stale descriptor only to an overlapping gap and shares loads keyed by `after`; spec §9.3; oracle `test/conversation-transcript.test.ts`). `cc4611821`'s durable half: `src/index.ts` root-exports `recordUsage` (the rest is p4, E1). **+7 (2026-12-16)** — ERNDL-1852 `onRunEnd` (`afdb967e2`, `1038a449d`, `3694e68db`): the commit that ends a run notes a `RunEnd` (answered: answer or terminate, `cut` when its onYield/afterRun tasks were stopped; unanswered: runFailure's reason and detail; its first and last entries and ending generation); one microtask after that commit's publication the Harness calls the extensions' `onRunEnd` hooks, before host observers, waits and any later commit; every hook is resolved before any is called (a registry throw is one `host_error` report and no calls); `answerOf()` decides a held run's answer, summary first; `src/index.ts` exports `RunCut`, `RunEnd`, `RunEndApi`. Oracles: `test/harness-run-end.test.ts`, example `48-run-ends.ts`, spec 7.2 and 8.8 (`bbbe31728`, docs). `Conversation.abort()` answers the inputs it withdrew (`4c6a5711b`, `60391fb84`): it resolves `ConversationAbortResult` with `WithdrawnInput`s decided in the commit that marks the run, onAbort keep items excluded, copied only at abortConversation's call site (CHANGELOG: breaking). Oracle: `test/harness-input-entries.test.ts`. `c97567e53`'s durable half: the codemode `scriptOnlyHint` `afterTool` hook rewrites the `tool_unavailable` diagnostic with row 22's text; `HookApi.agent(context)` is new. Oracle: `test/codemode.test.ts`. `ad224e730`'s durable half: `DEFAULT_HARNESS_IDENTITY` gains `client: "pi-durable"` (`ai.ClientIdentity.Client` shipped this cycle). **+4 (2026-12-18)** — `1866e2fd4`'s durable half: `ReadToolOptions{maxLines, maxBytes}` (`readHead`/`truncateHeadOf`/`characterEnd`, the diagnostics naming the limits, `outputLimits: limits` on read); `ShellOutputOptions{maxLines, maxBytes}` on `BashToolOptions`/`PowerShellToolOptions` (`spill` and `outputLimits` from them); descriptions read `Output is truncated to last ${maxLines} lines or ${formatLimit(maxBytes)} (whichever is hit first)...` and read's `truncated to ${maxLines} lines or ${formatLimit(maxBytes)}`; `truncate.ts` `formatLimit` is `${bytes/1024}KB` for a whole number of KiB of at least 1024, else `formatSize`; `createCodingTools` passes `maxLines`/`maxBytes` to read and bash; `CodemodeToolOptions.maxOutputTokens` sits between the script's own option and `DEFAULT_MAX_OUTPUT_TOKENS`. Oracles: `test/{tools,codemode}.test.ts`. `df24abf2c`: `readHead` counts the UTF-8 size per chunk (was quadratic). `fab806529`: `ToolOutcome{structuredOutput, details}`; a nested call's `subject(args, outcome?)` gets the outcome only for a completed, non-error call (`outcomeOf`); `index.ts` exports `ToolOutcome`. Oracle: `test/harness-nested-subject.test.ts`. `cce88ce41`'s durable half: read's image diagnostic is `Read image file ${path} [${mime}].` **+1 (2026-12-23)** — `12bc72fe59` (#13526)'s Durable half: `ExecutionError.exited` (`{exitCode, afterMs}`), set on a timeout when the process exited before the deadline; `NodeExecutionEnv` times the process and the deadline from when `spawn()` returned and computes `exitCode` (`code ?? 128+signal ?? 1`) before the interrupted branch; the `bash` and `powershell` tools say "Command timed out after ${timeout} seconds. The shell exited with code ${exited.exitCode} after ${Math.round(exited.afterMs / 100) / 10} seconds, but background processes it started kept writing output until the timeout." (without `exited`, unchanged). The deadline-from-Start half on `LocalEnv` shipped (`c83ae88`); `LocalEnv` still reports a timeout as an exit-137 result, not a typed error. Oracles: `test/env-node.test.ts`, `test/tools.test.ts`. **+1 (2026-12-24)** — `773096070b` (#13546): `SummaryRequest` loses `maxTokens` (was `min(floor(0.8 * reserveTokens), model.maxTokens)`) and the summary request sets none, so the provider sizes the output as for a turn; a stored checkpoint with a `maxTokens` field is read without it; `reserveTokens` only decides when compaction starts. The coding half has been so since #11036. Oracle: `test/harness-compaction.test.ts`. **+1 (2026-12-26)** — `8e9c39d9de`: `ToolExecutionApi.caller` (`"model"`, or `"tools"` for a call made through `executeTool()`; `harness/{types,tool}.ts`). `bash` and `powershell` give another tool's call the whole spilled output as `structuredOutput.output`: when the tail was truncated, a spill file exists and `outputWindow` is set, `tools/bash.ts` `readSpill` reads up to `max(1 MiB, window.maxBytes)`, else the first and last halves around `\n\n[... ${omitted} bytes omitted ...]\n\n` (up to three continuation bytes trimmed from the tail's start, both parts sanitized); a failed or short read keeps the tail, an abort throws after it. The tool descriptions' line begins "The output you see is truncated to last ..." and the schema texts change: Durable's wording only, coding-agent's `bash.ts` is untouched. Oracles: `test/harness-{callers,structured-output}.test.ts`. **+1 (2026-12-28)** — `7b169fb991` (#13228)'s Durable half: `NodeExecutionEnv.writeFile` passes no signal to the write (the `LocalEnv` half shipped); oracle `test/env-node.test.ts` "finishes a write aborted after it emptied the file". `5af5d4a76c`: that file's exit-time test accepts `afterMs` from 100 for a 0.2 s sleep. |
| 11 | ~~**The 2026-09-03 architecture migration**~~ | — | — | **CLOSED 2026-10-19 — every subject it carried was deleted upstream.** `7472cda0d` deleted `packages/{protocol,client,server}` and `coding-agent/src/{client,experimental,cli/experimental}/**` (Go: `83a344c`, ten of the eleven deletions this row listed); `7fd478a2e` deleted the harness (row 8 is durable now); `0104fef1e` deleted chord's service runtime (`d202916`, with `internal/jsonstrict`). The eleventh deletion was a re-port: `cloudflare-ai-binding.ts` (`602450c`, Rulings 2026-08-11). The chord2 host runtime that replaced the services is row **27**; the `services/**` and `experimental/**` deltas recorded here died with their sources. | — |
| 12 | **`SessionManager` / `AgentSession` base port** — `core/session-manager.ts` (1,746 LOC), `core/agent-session.ts` (3,524 LOC) | 5,270 LOC src | ~6 as hunk-ports, ~16 as base ports | **OPENED 2026-09-03.** The port has no `SessionManager` class: `SessionRecorder` is an append-only writer keyed to a file, `SessionTree` a read-only parser; there are **no label entries** (`grep -c label coding/session.go coding/session_store.go coding/session_tree.go` = 0; the only `coding/session*` hits are a fixture and comments in `session_tree_test.go`), no `createBranchedSession` fork writer, no `inMemory` constructor. Read-side version migration is NOT a gap: `coding/session_store.go` `readSessionEntries` → `migrateSessionEntries` ports `migrateToCurrentVersion` V1→V2→V3 on both read paths. `coding/session.go` has `WaitForIdle` but no `IsIdle` and no compaction/branch-summary abort controllers. **`core/session-manager.ts` is PARTLY ported — split it by HUNK (2026-09-16):** its static discovery surface is `coding/session_store.go` — `getDefaultSessionDir` → `DefaultSessionDir`, `list` → `ListSessions`, `LatestSession`, `findById` → `FindSessionByID` (`57a3304`), `readSessionHeader`/`readSessionHeaderForDiscovery`, the `list`/`findById` cwd-filter prologue (`sessionListingDir`, `sessionCwdMatches`), plus `generateId`, the safe-path encoding and the migrations — so a hunk on that half is an ordinary `port` (the row-8 lesson: this cycle's draft parked `findById` here first, and the adversarial pass caught it); only hunks on the class itself (labels, fork, `inMemory`, tree navigation, compaction/abort state, `SessionInfo`'s full shape) queue here. Known remainder inside the ported half, carried by this row: `SessionInfo` is a five-field shape, and `ListSessions` orders by header timestamp where pi's `list()` orders by `modified` (last message activity → header → mtime). | **8** — `2631b25c3` (preserve compaction boundary when forking: `firstKeptEntryId` re-chained through removed labels), `2b768ba42` (`inMemory(cwd, options, entries)` + `_loadEntries`), `bea67d90d` (abort cancels compaction + branch summary; `isIdle` includes compacting), `e266507b6` (drop duplicate `auto_retry_end` event type), `e44d75c20` (2026-09-04: branch-summary output cap `maxTokens: 2048` → `Math.min(4096, model.maxTokens > 0 ? model.maxTokens : Infinity)`, plus the `reserveTokens` doc correction — it reserves for *history selection*, not for prompt+response. No Go base: `coding/compaction.go` ports the COMPACTION summarizer (`summaryMaxTokens(frac, reserveTokens)`), a different function; `generateBranchSummary` itself is unported and its only `src` consumer is `core/agent-session.ts`. The port renders branch summaries (`coding/messages.go`, `coding/session_tree.go`) but never generates one), `e687434a6` (2026-09-07: `navigateTree` gains an `isCompacting` guard beside its existing `isStreaming` one, throwing "Wait for the current compaction or tree navigation to finish before navigating the session tree." No Go base: the port has no tree-navigation API at all — no `Navigate`/`SetLeaf`/`ResetLeaf`/`Branch` surface and no compaction-state flag in `coding/`). `c37b0e03b` (2026-09-09: `_scheduleAutoRetry`'s delay becomes `retryDelayMs(settings, this._retryAttempt)` instead of the inline `settings.baseDelayMs * 2 ** (this._retryAttempt - 1)`, so the AgentSession auto-retry inherits the 60s cap. No Go base: `grep -rni --include='*.go' -e auto_retry -e retryPolicy -e retryCallbacks coding/ agent/` returns nothing — the port has no AgentSession auto-retry loop. The shared helper it now calls DID ship this cycle as `ai.RetryDelayMs`, so this delta is the call site only), `46bde88a1` (2026-09-07: the four `settingsManager.getCompactionSettings()` call sites become `getCompactionSettings(model)`, so compaction budgets resolve against the CURRENT model at each call rather than once. The resolution itself is host surface — `core/settings-manager.ts`'s new `compaction.modelOverrides` table, E1, and the port has no settings reader (`grep -rn SettingsManager --include='*.go'` finds three comments and no type) — but the CALL SITES are `core/agent-session.ts`, this entry's tree, and the portable semantic is that pi RE-RESOLVES per call where `coding/compaction.go` freezes `CompactionSettings` at `EnableCompaction` while reading `s.Model.ContextWindow` live. Filed here rather than `n/a` on this file's own rule that a queued tree is never `n/a`; that is not in tension with 2026-09-09's `faa9863cb` ruling, which turned on a provable no-op — the whole path there was gated on an extension runtime the port lacks, and nothing gates this one). **Counter corrected 2026-09-08: this cell read `**4**` while enumerating FIVE deltas** — `e44d75c20` was appended by `cb254e1` without bumping the number — so appending `e687434a6` took it to 6, not 5; the 2026-09-10 cycle's two took it to 8. **+2 (2026-09-20), taking it to 10.** `de2de549b`: compaction cancellation races. `abort()` now sets `_agentRunAbortRequested` while a run is active, and every continuation point in `_runAgentPrompt`/`_handlePostAgentRun` consults it, so an abort during a retry or an auto-compaction stops the loop instead of being overtaken by the next continue; `_willRetryAfterAgentEnd` returns false outright; the summarization auth call takes the compaction `AbortSignal`; and `aborted` is decided by `signal.aborted \|\| cancelledByExtension` rather than by STRING-MATCHING the error message, which is the part worth carrying — the port would inherit the same fragility if it copied the old shape. `3c75b2747`: bug reporting adds `AgentSession.summarizeForBugReport` (asks the current model to describe what went wrong, for a user who declines to share the transcript) and splits `serializeSessionBranch` out of `exportSessionToJsonl`. The rest of that commit is E1 — `modes/interactive/bug-report.ts`, the `/bug` slash command, `utils/zip.ts`, `core/crash-log.ts` and the upload — and the port has no session export at all. **+1 (2026-09-22)** — `466db0fec` "canonical session context boundaries", the SessionManager/AgentSession half. **Shipped this cycle on the static half:** `context_edit` entries, retain-none compaction and the newest-compaction-only rule in `SessionTree.BuildContext`/`BuildProjection` (`fb1f9df`), and `estimateTokens`' system case. **Queued here:** `SessionManager.appendContextEdit` (validation: target on the active branch, editable role, string→text-block normalization for assistant/toolResult), `appendCompaction(summary, null, …)` storing its own id, the fork-path re-chaining of a self-referencing `firstKeptEntryId`, `ReadonlySessionManager.buildSessionProjection`; `compaction.ts`'s projection-based `prepareCompaction` (`findProjectedCutPoint` with the recovery-omission suffix rule, `estimateProjectedContextTokens` invalidating usage after a later `context_edit`/compaction); and `agent-session.ts` making the SessionManager projection canonical for every provider request via `agent.prepareRequest` (assigning `agent.state.messages` no longer changes history), turn-end boundary drafts committed through `agent.finishTurn`, and post-run recovery omitting the failed attempt with a persisted `context_edit` instead of slicing agent state. The agent hooks it builds on (`finishTurn`, `prepareRequest`, `peekQueuedMessages`) SHIPPED (`5c6af5a`). The extension boundary events (`turn_end` result, `agent_before_settle`) are E1. **Two estimate gaps this entry must close when the cut-point rework lands** (measured 2026-09-22 against pi 0.87.0): (a) `SessionTree` converts `bashExecution`, `branchSummary` and `compactionSummary` to user messages at load, so `EstimateMessageTokens` weighs the wrapped text where pi's `estimateTokens` weighs the raw fields (6/30/32 vs 3/5/5 tokens on the reviewer's fixtures) — `BuildProjection`'s per-entry messages carry the converted form, and `findProjectedCutPoint` will consume them, so carry the raw role's weight through the projection first; (b) without trusted usage the port counts every system patch, where pi's `estimateProjectedContextTokens` counts only `getCurrentSystemMessage(projection.messages)` once. **(c) (2026-11-27, the review of `e73029b8e`):** pi keeps an excluded `!!` `bashExecution` entry as a valid cut point and turn start (`findValidCutPoints` and `isTurnStartEntry` read `sessionEntryToContextMessages(entry)`, which keeps it, and `isCutPointMessage`/`isTurnStartMessage` accept the role), while the port drops it at load (`coding/session_tree.go`), so `firstKeptEntryId` can differ (assistant tool call, large tool result, `!!`, user: pi cuts at the `!!` entry, the port at the user) though the model sees the same context. Its estimate is 0 on both sides (`e73029b8e`; locked by `TestExcludedBashExecutionAddsNoTokens`). **+ (2026-09-23)** — **Shipped ahead of the base port, from this cycle's reviews:** a compaction aborted mid-summary is no longer checkpointed (pi's `throwIfAborted()` before `appendCompaction`; `224fd46`); resuming a session file resumes its compaction (`Session.LoadBranch`; `edc0727`, `11ebece`); and the invalidation half of `estimateProjectedContextTokens` — usage recorded before the latest compaction or `context_edit` is not trusted, and without trusted usage the current system message counts once (`9ad9374`), which closes estimate gap (b) on that path; gap (a) stays open. **Queued here — compaction trigger timing** (measured 2026-09-23 against 0.87.1 by the round-4 review): pi checks at three sites — before the prompt lands, on the last assistant's usage alone; at `agent_end`, on the final assistant's usage (`_checkCompaction`); and between turns, in `_compactBeforeNextAssistantResponse` via `prepareNextTurn` — while the port checks only in the per-request transform, after the new prompt and its system declaration are in the transcript. Measured effects: a large prompt that tips the estimate compacts one turn early and moves the cut; a threshold crossed at the end of a run compacts at the next request with the new prompt already inside, so the cut can land on it; a switch to a model with a larger window right after the threshold skips a compaction pi performs (32 messages sent where pi sends 10); a thinking-level change after the threshold makes the summarization requests carry the new level. With small prompts the bytes are identical. Fix shape: mirror the three sites and keep the transform only to re-apply the checkpoint, locked by a live pi-vs-Go capture whose prompts are big enough to move the cut; lock two estimate mutants with it (the current system message dropped from the estimate, and usage distrusted exactly at the boundary). Drains with the `agent.prepareRequest` item above. **+1 (2026-09-24)** — measured at `a328aa89a` `agent-session.ts:1677-1690`: `AgentSession.prompt()` throws before any streaming when neither `hasConfiguredAuth(provider)` nor `checkAuth(provider)` passes — `Authentication failed for "<p>". Credentials may have expired or network is unavailable. Run '/login <p>' to re-authenticate.` for OAuth, `formatNoApiKeyFoundMessage(provider)` otherwise. `coding/` holds neither text. So pi reaches `a328aa89a`'s chat assertion from `prompt()` only once auth is configured, while the port's session chat guard (`6e78ccc`, `sessionStreamFn`) runs for any session. **+2 (2026-09-27)** — `e473b5cd8`: `prompt()` reports how an accepted prompt was dispatched through `preflightResult(disposition)` — `"handled"` (an extension command, or input an extension handler consumed), `"queued"` (steered or followed up while streaming) or `"started"` — and no longer calls it on a rejection, which still throws; `steer()` and `followUp()` return a `QueuedInputDisposition` (`"handled" \| "queued"`). `coding.Session`'s `Steer`/`FollowUp` pass messages to the agent's queues and are not this text-input API, so nothing in `coding/` changes; the RPC consumers are host (E1). `ff72faba2`'s `createBranchedSession` half: a fork writes its file at once iff the branched path already holds a user or assistant message (`_hasConversation`, the rule `_persist` uses, which `SessionRecorder` ships since `c0687e6`), otherwise the first such message creates it. Oracles: `tree-traversal.test.ts` › 'does not duplicate entries when forking from before the first user message' and 'writes file immediately when forking at a user message'. **+5 (2026-10-19)** — `27c7b6ff4`: the user `!` command strips an ANSI sequence split across output chunks (`core/bash-executor.ts`'s `executeBashWithOperations`, `utils/ansi.ts`'s `splitIncompleteAnsiSuffix`; Go has neither). `503c60552`: `agent_settled` gains `aborted: boolean` (Go has no `agent_settled`). `a447ba11f`: `_startRun`/`_prepareRun` give `sendCustomMessage({triggerTurn})` the same setup as `prompt()` — `before_agent_start` fires for custom-message runs, the session is busy from setup, held messages flush after preparation, and an abort during setup aborts at `agent_start`. `6fcb48670`'s branch-summary half: `generateBranchSummary` sets no `maxTokens` (the `e44d75c20` cap above is gone). `8e53e0e49`'s session half (pre-pin): `_runDefaultCompaction` passes `settingsManager.getRetrySettings()` (enabled by default; `maxRetries`, `baseDelayMs`, `maxAgentDelayMs` from `SETTINGS_DEFAULTS`) and `_summarizationRetryCallbacks` (`summarization_retry_scheduled`/`_finished` events). Its compact() half shipped (`8c84cb3`: `CompactionSettings.Retry`/`RetryCallbacks`, nil = no retry), and `DefaultCompactionSettings().Retry` is pi's `SETTINGS_DEFAULTS.retry` (`24adc3e`, `0eba718`); what stays here is a *configured* retry setting (`getRetrySettings` with user overrides) and the `summarization_retry_*` events. pi passes `sessionId: undefined` there; Go's `CompactionSettings.SessionID` stays compact()'s parameter. **+3 (2026-10-23)** — `bd3c9b823`: `_restoreToolsFromTranscript` replays every system message on the branch (across compactions) and activates extension tools registered after the branch recorded its loadout, unless `defaultActive: false` (#11062, #11075). `02726086d`: `_omitRecoveryAttempt` finds the truncated call's tool results in the projected context itself, so pre-prompt recovery omits the pair together (#11227). `adfc14461`: manual `compact(customInstructions)` also appends `Additional focus: <instructions>` to the split-turn prefix summary — the port has no entry point for compaction instructions at all yet (its compaction is automatic only), so it lands with manual compaction, history summary and split-turn prefix together. **+1 (2026-10-24)** — `8ddc44ec8`: `SessionManager.forkFrom` writes the new header and every copied entry through one file descriptor (opened `wx`, closed in `finally`) instead of reopening the file per entry. I/O only; the file's bytes are unchanged. Lands with the fork writer this row already owes. Oracle: `custom-session-id.test.ts`'s copied-content case (`ed76cca69`). **+2 (2026-10-28)** — `269afc66a`: `generateBranchSummary` takes `thinkingLevel` and sends `reasoning` when the model reasons and the level is not off (the port's shared `completeSummarization` already does this for compaction; branch summaries land with `navigateTree`). Oracle: `branch-summarization.test.ts`. `807a5c051`: `_appendEntry` rolls back `fileEntries`, `byId` and `leafId` when `_persist` throws, so an unwritten entry never becomes a parent. `SessionRecorder` cannot surface the error (it keeps the entries pending and retries the create), so this lands with the class. Oracle: `session-manager/file-operations.test.ts`. **+1 (2026-10-28, `a92283056..93029a0f1`)** — `b9e3eef6c`: `_applyToolLoadout` treats the requested names as a set: tools that stay active keep their current order and newly active ones are appended, so `setActiveTools` with the same names reordered changes neither the prompt's tool snippets and guidelines nor records a "System Prompt Update" (#11495). The port fixes its tools when `coding/session.go` builds the session and has no `setActiveTools`, so this lands with the class's tool loadout. Golden surface: the system prompt's tool order. Oracle: `system-prompt-updates.test.ts`. **+1 (2026-10-29)** — `b5fc6dc84`: `utils/ansi.ts`'s `stripAnsi` strips a private-parameter CSI sequence whole (`ESC[<35;59;1M`, an SGR mouse report), taking one `<`, `=` or `>` only right after a real introducer (`ESC [` or `0x9B`), so `ESC=`/`ESC>` keep the digits that follow (#11377). Consumers: `core/bash-executor.ts` (the user `!` command; `executeBashWithOperations` is root-exported through `core/index.ts`) and `core/tools/render-utils.ts`'s `getTextOutput` (host renderers, and `extensions/mcp/tools.ts`, row 21). Go has no `stripAnsi`; lands with `executeBashWithOperations` (see `27c7b6ff4` above). Oracle: the commit's `ansi.test.ts` rows. **+1 (2026-11-02)** — `d0fe21308`: `prepareBranchEntries` collects the branch's latest `context_edit` per target and applies it to the entries it converts (an omission drops the entry, a replacement swaps its content) through `projectContextEntry`, now exported from `session-manager.ts`, so a failed attempt hidden from model context no longer reaches the branch summarizer (#11680). Lands with `generateBranchSummary`; the projection itself is already `coding/session_tree.go`'s `projectContextEntry`. Oracle: `branch-summarization.test.ts`'s new cases. **+3 (2026-11-04)** — `4cf69332c`: `AgentSession.steer(text, images)` / `followUp(text, images)` mark a queued user message that carries images, and `_handleAgentEvent` normalizes them at its `message_start` — before events and persistence see it — through `_normalizePromptImages` with the CURRENT model's limits, appending the hints to its text (#11738). The port's `Session.Steer`/`FollowUp` are passthroughs of a whole message to the agent queue (pi's `agent.steer`, which never normalizes), so there is no session-level text+images queue to hang it on; `normalizePromptImages` (`coding/session.go`) is the shipped half to reuse. `a63c4ec5c`: the display-queue lookup at `message_start` no longer requires non-empty text, so a delivered image-only entry leaves `_steeringMessages`/`_followUpMessages` (the port has no display queues). `66c655677`: `executeBashWithOperations` (`core/bash-executor.ts`, root-exported through `core/index.ts`, consumed by `AgentSession.executeBash`) reports `truncated` whenever it discarded early chunks past `2 × DEFAULT_MAX_BYTES`, even when the final truncation does not fire (#10165); no Go base (`grep -rn executeBash --include='*.go'` is empty). **+2 (2026-11-05)** — `8a3e163b0` (#9155): `AgentSession.prompt` counts a prompt preflight (`_promptPreflightCount`) across its async input hooks and auth checks (`_preparePrompt`, split out, returns the run trigger), so `navigateTree` refuses while one is pending ("Wait for the current response to finish before navigating the session tree."); a prompt is refused while a branch summary runs too; and navigation owns its own `AbortController`, cleared before `session_tree` fires so its handlers may prompt or navigate again. `5732bac06` (#11832): `_cycleScopedModel` and `_cycleAvailableModel` use `getNextCycleIndex` — when the active model is outside the list, forward picks the first entry and backward the last, so a one-entry list still selects its model; only a one-entry list holding the active model returns nothing. **+1 (2026-11-07)** — `7860ff528` (#11888, #11451): `_recordSelection` splits into `_recordModelSelection(branch)` (unchanged) and `_recordThinkingLevel(branch)`: before each prompt, when the branch's latest `thinking_level_change` — clamped to the current model's available levels when it is not one of them — differs from the live level, a `thinking_level_change` with the live level is appended, so a resume after tree navigation restores it; a branch with no such entry records nothing. Oracle: `test/suite/regressions/11451-thinking-level-after-tree-navigation.test.ts`. **+0 (2026-11-17, test only)** — `bb1a2b354`'s `test/suite/regressions/12124-websocket-connection-limit-retry.test.ts`: when an assistant message ends with a retryable error after partial thinking, auto-retry drops the failed message from model context and does not re-run the tool calls of earlier completed turns. No source hunk here (the classifier shipped as `5d4c2ce`); keep it as an oracle for the auto-retry port. **+2 (2026-11-25)** — `943a99e3c`, `8209929fb`: `bash-executor.ts` / `AgentSession.executeBash` record `fullOutputError` on a `BashExecutionMessage` whose temp file could not be saved — set only when `truncated` — and `8209929fb` decides the executor's result when `exec` settles (`acceptingOutput` stops output after it; `cancelled` is captured before the temp file closes) (the tool half and `bashExecutionToText`'s `bashTruncationNote` shipped, `223a6a8`, `38540ee`). **+1 (2026-11-26)** — `eee9f85fc` (#12523): `createAgentSessionServices` pushes a `warning` diagnostic `"models.json error: " + modelRuntime.getError()` onto its diagnostics after `modelRuntime.refresh({allowNetwork: false})`, so every mode reports a broken models.json (a warning, not an error, so the CLI keeps running without the file's models). Its `cli/list-models.ts` and interactive-mode halves (removing their own reports) are E1. Oracle: `test/models-json-error-diagnostic.test.ts`. **+2 and 1 half (2026-12-01)** — `12a7ca7ee` (#12577): `navigateTree` summarizes the branch up to and including the selected user prompt (`resolveTreeNavigationTarget`, `collectEntriesForBranchSummary(newLeafId | null)` in `compaction/branch-summarization.ts`; oracle `suite/regressions/12576-tree-summary-selected-user-message.test.ts`). `c0b022eb1` (#12708): a prompt that arrives while another prompt's preflight started a run is queued into that run (`prompt`, `_preparePrompt`, `_queuePrompt`, `_validateModelAndAuth`; oracle `suite/agent-session-prompt.test.ts`). `9063e9d1f`'s class half: `customSessionDir`, `getCustomSessionDir()`, `usesDefaultSessionDir()`, `open()` without a sessionDir resolving the cwd's default, and the create/continueRecent/inMemory/forkFrom constructor args (oracle `session-manager/file-operations.test.ts`); its lazy-mkdir hunk SHIPPED (`96f5015`), its runtime and interactive halves are E1. **+1 (2026-12-07)** — `4d1a0f0fa`'s `agent-session.ts` hunk: `getAllTools()` reports each definition's `outputSchema` (and `ToolInfo` picks it), which codemode's section declarations need (row 22). Oracle: `suite/agent-session-codemode.test.ts`. **+1 (2026-12-14)** — `8577533cf`'s `session-manager.ts` hunk: `getSessionName()` caches its answer with the entries array and length it covers and walks only entries appended since; a failed write's pop clears the cache (oracle `session-manager/session-name.test.ts`). Behaviour unchanged; its `tui` half is E1. |
| 13 | **Edit-tool result `details`** — `core/tools/edit-diff.ts` (structured diff + unified patch + `firstChangedLine`) | 556 LOC | ~1 | **OPENED 2026-09-03.** pi's edit returns `details: {diff, patch, firstChangedLine}` (`core/tools/edit.ts:211`); the Go edit tool returns a bare `textResult("Successfully replaced %d block(s) in %s.")` with no details (`coding/tools.go`). Surfaced while auditing every `Details` site during the write-tool port. Not a one-liner: it lands a new structured payload on the session entry and the server bridge, so it carries its own goldens. Slice: port `edit-diff.ts` as `coding/editdiff.go` with parity tests against pi's diff/patch text, then wire it into the edit result. The ~500-line matching/apply engine is byte-identical between upstream's two forks, so it is shared (`internal/`), not duplicated. | **+1 (2026-11-07)** — `d448c51e2` (#11751)'s display half (its write half shipped as `cc05d89`): `generateEditDiff(path, base, new, replacements)` returns the `EditDiff` details (`diff`, `patch`, `firstChangedLine`), computed before the write so a diff failure leaves the file unchanged, and diffs only windows around the replacements (`getDiffWindows`, `formatDisplayDiff`; line numbers padded to the file's widest). Oracles: `test/edit-diff-window.test.ts`, `test/edit-tool-diff-before-write.test.ts`. |
| 14 | ~~**`assistant-message-frame.ts`**~~ | — | — | **CLOSED 2026-10-19** — `b39979799` deleted `utils/assistant-message-frame.ts` and its root export. The port never had a frame encoder, so there was nothing to delete; its two deltas died with it. | — |
| 15 | ~~**Mirror pi's attribution placement**~~ | — | — | **CLOSED 2026-10-23** — upstream `adc5fa9f8` + `04a93bad8` moved client identity and provider attribution into pi-ai itself (`utils/identity.ts`), so the shape this row asked for became upstream's: the port's `ai/providers/attribution.go` is deleted, attribution rides on `ai.ClientIdentity` (off by default in `ai`, pi's in the agent loop, telemetry-gated in a coding session), `x-opencode-session` moved to the Models layer and the opencode providers' own wrapper, and every cell this row tracked now matches pi on the bare-SDK path too (`f3f7de9`, oracle `ai/providers/testdata/identity`). | — |
| 16 | **Context-overflow detection** — `packages/ai/src/utils/overflow.ts` | 180 LOC / 1 file (at `16292398a`) | ~1 | **OPENED 2026-09-18.** `isContextOverflow` and its `OVERFLOW_PATTERNS` / `NON_OVERFLOW_PATTERNS` decide whether a failed assistant turn was a context overflow — the signal that drives compaction rather than a retry. The port has **no Go base**: `grep -rn --include='*.go' -e context_length_exceeded -e 'too many tokens' -e 'token limit exceeded' ai coding agent` is empty, and `coding/compaction.go` triggers on its own estimate alone, never on a provider's refusal. So the port cannot react to a provider that says "too long" when the estimate said otherwise. Root-exported (`export * from "./utils/overflow.ts"`), no dependency question, and the patterns are the same JS-RegExp-under-RE2 translation `ai/retry_classify.go` already solves with `buildProviderErrorPattern` — so this is a small, well-shaped slice, not a research problem. Land it beside `retry_classify.go`, not inside `coding/`. | **1** — `661619e87` (2026-09-18: the Cerebras bodyless-400/413 pattern moves OUT of `OVERFLOW_PATTERNS` into its own `CEREBRAS_BODYLESS_OVERFLOW_PATTERN`, applied only when `message.provider === "cerebras"` (#9482). A bodyless 400/413 from any other provider stops counting as an overflow. Port it WITH the base, not after: shipping the base without it would build in the bug upstream just fixed.) **+1 (2026-09-20)** — `0e283203c`: `OVERFLOW_PATTERNS`' first entry widens from `/prompt is too long/i` to `/prompt (?:is )?too long/i`, so z.ai's `{"code":"1261","message":"Prompt too long"}` is recognised as an overflow instead of a hard failure. z.ai also overflows SILENTLY on other paths (`usage.input > contextWindow`), which the same file handles; the doc comment is updated to stop claiming z.ai never errors. Land the widened pattern with the base port — it is one character class, but it is the whole value of the row for z.ai users. **+1 (2026-09-22)** — `466db0fec`: `_checkCompaction` now treats an explicit `stopReason: "error"` overflow as recoverable only while the assistant is still projected (no later `context_edit` hid it), and the recovery omits the attempt with a persisted `context_edit` (entry 12) rather than dropping it from agent state. Land together with entry 12's recovery half. **+1 (2026-09-30)** — `3dd803d7e`: `OVERFLOW_PATTERNS` gains `/prompt exceeds max length/i`, Z.AI's CN endpoint's `{"code":"1261","message":"Prompt exceeds max length"}`. Oracle: `overflow.test.ts`. **+1 (2026-10-20)** — `73f8de80b`: `OVERFLOW_PATTERNS` gains `/^(?:[\w -]+ API error \(413\):\|413(?:\s\|:\|$))/i` — an HTTP 413 is a request-size overflow whatever the provider or body (GitHub Copilot answers an oversized request with 413 "failed to parse request"), matched on a raw SDK error's leading status or `formatProviderError`'s `<provider> API error (413):` prefix, never on a 413 mentioned in the body. Oracles: `overflow.test.ts`, `github-copilot-request-size-overflow.test.ts`; the coding-agent regression `copilot-request-size-overflow.test.ts` lands with entry 12's recovery half. **+1 (2026-10-28)** — `d3398f826`: `OVERFLOW_PATTERNS` gains `/context window exceeded/i` (LiteLLM's pre-call `ContextWindowExceededError`). Oracle: `overflow.test.ts`. **+1 (2026-11-25)** — `32c7f6d7b` (#12438): `request_too_large` matches only as a whole identifier (`(?<![a-z0-9_])request_too_large(?![a-z0-9_])`, case-insensitive; RE2 has no lookbehind). Oracle: `overflow.test.ts`. **+1 (2026-12-01)** — `e2e8a4fb2` (#12700): `OVERFLOW_PATTERNS` gains `/decoded body exceeds \d+ bytes/i` (OpenCode Go's body size limit), after `request_too_large`. Oracle: `overflow.test.ts`; the coding-agent regression is renamed `request-size-overflow.test.ts` (lands with entry 12's recovery half). |
| 17 | **Prompt cache warming** — `core/cache-warmer.ts` (437 LOC) plus its wiring: `core/usage-totals.ts`, and the `createAgentSession` streamFn refactor in `core/sdk.ts` (`core/cache-stats.ts` was listed here until 2026-12-12: its only importer is `modes/interactive/interactive-mode.ts`, so E1's only-consumers clause fires (triage of `d71e7d693`); `provider-composer.ts`'s `promptCache` merge was listed here until 2026-09-24; it is the models.json layer, E1 — see the out-table) | ~500 LOC src | ~1.5 | **OPENED 2026-09-20** (`c596d09d9`, rider `3390bd936`). pi issues SPECULATIVE provider requests to keep a prompt cache alive between turns, driven by the new `Model.promptCache` lifetimes. The data half SHIPPED this cycle (`120e5d9`: `ai.ModelPromptCache` + `Model.PromptCache`, and the 0.86.1 catalog carries it for 14 anthropic models), so the port reads the lifetimes and does nothing with them. The warmer itself has no Go base: `grep -rn 'CacheWarmer\|cache_warm' --include='*.go'` returns nothing, and its collaborators are absent too — no `UsageTotals`, no `CacheStats`. **Not E1**, and that is the call worth recording: its consumers are mixed (`core/sdk.ts` and `core/agent-session.ts` alongside `settings-manager`, `model-registry` and the interactive footer), so the only-consumers clause does not fire and the default is IN. It changes what requests reach the provider, which is SDK behaviour, not presentation. `3390bd936` is already a bug fix on it — a late refresh must be skipped once the context it was warming has moved on — so expect the upstream shape to keep moving; take it after entry 16, which is smaller and unblocks compaction. | **1** — `3390bd936` (skip late cache-warming refreshes) **+1 (2026-09-30)** — `9a100c7cc`: `combineUsage` moves from `compaction/compaction.ts` to `usage-totals.ts`, exported (compaction imports it; behaviour unchanged), and becomes the adder for nested-call usage (row 20). **+1 (2026-10-23)** — `7c22a93d0`: `combineUsage`'s `totalFromProvider` is true only when both parts' are (`ai.CostBreakdown.TotalFromProvider` shipped, `f5f39cb`). **+1 (2026-11-04)** — `a758f3ae4`'s `cache-warmer.ts` hunk: the warm request passes `disableContinuation: true`, so a replay never replaces the session's Anthropic message thread. The option itself shipped with that commit's port. **+1 (2026-11-05)** — `a013448fb`: `formatCacheWarmingUsage(totalCost, note?)` formats the total of one or more consecutive warms (the interactive mode merges back-to-back warm notices into one line, E1); each warm is still persisted as its own usage entry. **+1 (2026-11-09)** — `c9552c7d8`: the warming numbers move out of `cache-warmer.ts` into pi-ai's new root-exported `cache-warming.ts`, which SHIPPED as `ai/cache_warming.go` (`0d78421`: `EvaluateCacheWarming`, `CacheWarmingDelayMs`, `PromptCacheTTLMs`, `CacheWarmingReplayable`, `CacheWarmingRequestOptions` and the four constants). The warmer now calls them (`isReplayable` → `isCacheWarmingReplayable`, the inline refresh options → `getCacheWarmingRequestOptions(run.options, signal)`) and re-exports `CacheWarmingAction`/`CacheWarmingDecision`; behaviour unchanged. When this row lands, build the warmer on those `ai` functions rather than porting its old private copies. The `apps/p2` half is E1. **+1 (2026-11-10)** — `7bcc15c92`: `settings-defaults.ts`'s `cacheWarming` default moves from `"streaming"` to `"idle"`, so a session warms the prompt cache only between runs unless configured. Land it with the warmer; its oracle is `settings-manager.test.ts`. **+1 half (2026-11-27)** — `a512c3fe2`'s `core/usage-totals.ts` hunk: `combineUsage` sums `imageOutput` when either side has it, as it does `reasoning`. Oracle: `usage-totals.test.ts`. |
| 18 | **A model on the tool execution context** — pi's `AgentTool.execute` receives a ctx carrying the request's `model`; the port's `agent.AgentTool.Execute(ctx, toolCallID, params, onUpdate)` does not | ~1 | ~1 | **OPENED 2026-09-20** (`f5c946480`). The read tool reads `ctx?.model?.inputLimits?.images?.resize` to pick an image resize profile, and pi's own `ReadToolOptions.resizeOptions` exists as the fallback for a context with no model. The port shipped that fallback this cycle (`c87df16`) as an `imageResizeFn` getter installed by `NewSession`, read per call so a mid-session `SetModel` still reaches the tool. **The second reader has arrived:** `getNonVisionImageNote` (`2f4f283cc`, pre-pin) also reads `ctx.model`, and was missing until `418b74e` generalized the getter to the request's model (`toolModelFn`, `Session.currentModel`). The read tool now reads two things off the model through a bespoke getter, which by this row's own measure is the point where widening `Execute` is the better trade. Cheap, and an API break the mirror ruling already permits. | — |
| 19 | **pi.dev remote model-catalog overlay** — `core/remote-catalog-provider.ts` (`withRemoteCatalog`, the stored-overlay restore, the ETag/Last-Modified refresh protocol, `?types=` negotiation, `minimumPiVersion`) | ~250 LOC src at `a328aa89a` | ~1.5 | **OPENED 2026-09-24.** Filed `n/a` since 2026-07-17 under E1's only-consumers clause, whose premise is false at `a328aa89a`: its sole importer is `core/model-runtime.ts`, which `createAgentSession` (`core/sdk.ts`, SDK) defaults via `ModelRuntime.create`, and `ModelRuntime.create` wraps every built-in except radius and runs `refresh({allowNetwork:false})`, which publishes the restored stored overlay; the networked path is `ModelRuntime.create`'s `refreshFromNetwork` (its earlier `experimental/services/models-provider.ts` caller died with `7472cda0d`). Mixed consumers, so the clause does not fire and no other E1 category fits a catalog fetch. No Go base (`grep -rn --include='*.go' -e 'api/models/providers' -e withRemoteCatalog -e parseCatalog ai coding agent cmd internal` is empty apart from the attribution HTTP-Referer); the `ai.ModelsStoreEntry.{Etag,LastModified,CheckedAt}` seams are already ported and latent. Wire note: `url.searchParams.set("types", "chat,image,classifier")` percent-encodes the commas (`types=chat%2Cimage%2Cclassifier`), which `url.Values.Encode` reproduces and a hand-built query does not. Oracles: `remote-catalog-provider.test.ts`, `model-catalog-protocol.test.ts` (`7fd564cbb`: the `?types=` request, the 307 to `&pi-version=<VERSION>`, per-`minimumPiVersion` selection). | **1** — `a328aa89a`: type-aware overlay — `REMOTE_CATALOG_MODEL_TYPES = ["chat","image","classifier"]`, `parseCatalog` keeps entries whose `type` is undefined or a listed string (drops `"video"`; drops `type: null`, unlike pi-ai's `getModelType`), `mergeModels` replaces by `(getModelType, id)`. **+1 (2026-10-01)** — `c34f2d6ad`: `mergeModels` builds a `Map` keyed `` `${getModelType}\0${id}` `` over `[...baseline, ...dynamic]` — positions match the old replace-in-place, but duplicate keys inside `baseline` now collapse to one entry (the last wins, at the first's position). **+2 (2026-10-19)** — `ee409a85f`'s session half: `withPersonalizedCatalog` (`remote-catalog-provider.ts`) and `model-runtime.ts`'s OpenRouter branch; the ai half shipped (`7f6069b`: `providers.PersonalizeOpenRouterCatalog`, `RefreshModelsContext.BaseURL`). `a3f265b1c`'s `scripts/publish-model-catalog.mjs` raises `MINIMUM_PI_VERSION` to 1.2.1: the overlay serves the kimi-coding Chat Completions catalog only to clients declaring at least 1.2.1, a bar the port's `pi-version` must clear when this lands. **+1 (2026-11-10)** — `6382d8706`'s `remote-catalog-provider.ts` hunk: `withRemoteCatalog` sets `refreshModelsAuth: "configured"`, since pi.dev serves the catalog and a stale provider login must neither block nor fail its refresh. The ai seam shipped (`a03436d`: `ai.RefreshModelsAuther`, `RefreshModelsAuthConfigured`); the overlay must implement it when this row lands. (`provider-composer.ts`'s pass-through and `package-manager-cli.ts`'s warning are E1.) **+1 (2026-12-02)** — `a523974e3`: `withPersonalizedCatalog` migrates a stored OpenRouter image model's api from `openrouter-images` to `openrouter-chat-images` (`migrateOpenRouterChatImageApi`, `remote-catalog-provider.ts:203`, applied at :234 and :254), following row 3's rename. Also `scripts/model-catalog-minimum-version.mjs` raises `MINIMUM_PI_VERSION` to `"1.7.1"` (`c80b089fb`). **+1 (2026-12-15)** — `c2a95128e`: `getBuiltinModelDataGeneratedAt()` moves to `providers/model-data-generated-at.ts` (reachable through `./providers/*`; `all.ts` re-exports it). No behaviour delta, but Go has no equivalent at all: this row's base must also bring the catalog manifest's `generatedAt` (captured at catalog regen) and an `ai` accessor for it, which `withRemoteCatalog`/`withPersonalizedCatalog` compare against. **Note (2026-12-16)** — `ad224e730`: pi.dev's `PI_USER_AGENT_RE` (`scripts/model-catalog-protocol.ts`, server side) now accepts a trailing client token; the port's detailed User-Agent carries one since this cycle (`pi-coding-agent` in a coding session). **+1 (2026-12-20)** — `1b602e5b5`: `withRemoteCatalog` and `withPersonalizedCatalog` forward `getDefaultModelId: provider.getDefaultModelId?.bind(provider)`; the Go overlay must implement `ai.DefaultModelIDer` by delegating to the wrapped provider (`3045e9d`). |
| 20 | **Tool orchestration core** — the general mechanisms `8562bcf66` adds for tools that call tools: `ToolExposure` (`direct`, `model-only`, `codemode`, `deferred`, `hidden`) and `defaultActive`; `prepareLoadout` and the hidden-declarations projection over the transcript's system messages; `ctx.executeTool()` through `core/nested-tool-calls.ts`'s `NestedToolCallRunner` (bounded `nestedCalls` recorded onto the calling tool's result message at `message_start`; `parentToolCallId` on nested `tool_execution_*` events and `tool_call`/`tool_result` hooks); `getCallableToolNames`; `setActiveToolsByName`'s dedup and hidden filtering; loadout restore from the transcript through `setActiveToolsByName` | ~550 LOC src at `4259686d9` (`nested-tool-calls.ts` 238 + the `agent-session.ts` hunks + the `ExecuteToolOptions`/`ToolLoadout`/`ExtensionToolContext` types) | ~2 | **OPENED 2026-09-29** under the ruling of that date. Rows 21-23 stand on it. The agent-core half shipped this cycle (`7559a04`: `RunToolCall`, `AgentToolCallOutcome`, structured content, `IsError` results, `OutputSchema`), as did the `nestedCalls` record type and its compaction reader (`58ad297`), so this row is the session half only. No Go base: `grep -rn --include='*.go' -e Exposure -e prepareLoadout -e NestedToolCallRunner -e parentToolCallId coding agent` is empty. **Carries a Go-only requirement from the review of `7559a04`:** `agent.RunToolCall` runs its hooks on the caller's goroutine, outside the parallel executor's `serialMu`, so nested hook bodies must be serialized with the loop's own (pi gets this free from its single thread). A lock private to the runner is not enough — `serialMu` is a local of `executeToolCallsParallel` — so either the session installs mutex-wrapped hooks on the Agent and hands the same wrappers to `RunToolCall`, or agent core exposes its lock. Nested `tool_execution_*` emits take the same lock (the loop serializes its listeners through `safeEmit`). Hold it around hook bodies and emits only, never across a nested tool's `Execute`, which can itself call tools and would deadlock a non-reentrant mutex. Serializing whole hook bodies is stricter than pi, which interleaves at awaits (a pending permission prompt would stall sibling tools), and matches what the loop already does for `AfterToolCall`. The refuter's `-race` repro — two parallel tools calling `RunToolCall` with the agent's hooks — is the test to start from. | **+1 (2026-09-30)** — `9a100c7cc`: `NestedCallRecorder.addUsage` sums the `usage` of every nested result, calls dropped from the record included; `takeRecord` returns `{calls, usage}`; `AgentSession` adds that usage onto the calling tool's result message at `message_start` (`combineUsage`), so the session's cost counts codemode's nested calls. Oracles: `nested-tool-calls.test.ts`, `suite/agent-session-codemode.test.ts`. **+1 (2026-10-01)** — `028c0ec56`: tools in `_hiddenDeclarations` are dropped from the system prompt's tool snippets, both in `_rebuildSystemPrompt` and in the per-request section diff, so the `<tools>` list matches the declarations the request carries (codemode `only`). Oracle: the commit's `agent-session` codemode test. **+6 (2026-10-19)** — `c662ec7e3`: restored or reloaded loadout tools that are not registered yet wait in `_pendingToolNames` and activate when registered (dropped when `setActiveToolsByName` deactivates them or the next run starts); `_restoreToolsFromTranscript` goes through `_setActiveTools`. `6f2f164ab`: resume restores the transcript's loadout when `usesDefaultTools`, applying `defaultToolModifiers` (#10887). `04b97ef00`'s `_isActivatable` (MCP tools stay activatable under an allowlist; `toolNameMatcher` shipped, `602d46e`). `c30840c2e`'s session wiring: `_hiddenDeclarations` feed `hiddenTools` into `_rebuildSystemPrompt`, and `ToolLoadout.getPromptGuidelines` (`BuildSystemPromptOptions.HiddenTools` shipped, `51cba15`; `NewSession` sets none). `36a686ee8`'s `nested-tool-calls.ts` rider (nested results carry `durationMs`). `24382bedd`: `reachesTools(input)` passed through on tool info. **+1 (2026-10-23)** — `bd3c9b823`'s activation rule for tools registered after the recorded loadout (`_isActivatedOnRegistration`, `defaultActive`), riding with row 12's hunk. **+1 (2026-11-12)** — `3345c2925` (#12054): `_restoredToolNames` records the restored or reloaded loadout (`_restoreToolsFromTranscript`: the branch's current tools with the modifiers applied; reload: the active tools), and `setActiveToolsByName` drops the pending (not yet registered, e.g. MCP) tools only when a tool **of that loadout** is turned off — an extension hiding only its own newly registered loader tool at `session_start` no longer clears them. Oracle: `test/suite/agent-session-mcp.test.ts`. **+1 (2026-12-16)** — `c97567e53`'s coding-agent half: `ToolDefinition.directCallError(name, loadout)`; `AgentSession._directCallError` takes the first non-undefined answer among the active tools (a throw is reported as extension error event `direct_call_error` and falls back to the loop's text) and is wired as the agent's `missingToolError` (shipped this cycle as `agent.MissingToolErrorFunc`); `_toolLoadout` is extracted. Only the model's direct calls go through it; nested `ctx.executeTool` calls keep `Tool X not found`. Oracle: `suite/agent-session-tool-orchestration.test.ts`. |
| 21 | **MCP** — `packages/mcp` (`@earendil-works/pi-mcp`: JSON-RPC client, stdio and streamable-HTTP transports, OAuth discovery/flow/provider, protocol content types, in-memory transport and `./testing`) and `extensions/mcp/**` (config from global and trusted-project `mcp.json` plus `pi.registerMcpServer`, lazily loaded runtimes, tool exposure per server, resources, OAuth token storage, log), `core/mcp-servers.ts` (registry and config validation), `core/tools/truncate.ts`'s `truncateMiddle` (its only consumer is `extensions/mcp/tools.ts`), and `mcp.json`'s project-trust gate (`trust-manager.ts` lists it as trust-requiring) | 3,020 LOC / 18 files (`packages/mcp/src`) + 2,742 of `extensions/mcp`'s 3,586 (`ui.ts`, `cli.ts`, `cli.lazy.ts` are E1) + 237 + 38, at `4259686d9` | ~6 | **OPENED 2026-09-29** under the ruling of that date. Shape: a Go package mirroring `packages/mcp`, the extension's logic mirrored file for file, a thin session option on top. `cross-spawn` → `os/exec`, no dependency. `extensions/mcp/index.ts` splits by hunk. After row 20. | **1** — `1d74741e1`: MCP OAuth refreshes are serialized across processes, because rotating refresh tokens (Cloudflare) were lost when two pi processes refreshed at once. A refresh holds a per-server lock file (`proper-lockfile` on `mcp-auth-refresh-<sha256(key)[:16]>` in the agent dir; stale after 20s, waits up to 25s at 100ms retries) from reading the tokens to saving new ones, reuses tokens another process already refreshed, bounds each refresh request to 15s, and closing a connection waits for a running refresh (`McpAuthProvider.settled()`; `extensions/mcp/{oauth,runtime}.ts`). Oracle: `mcp-oauth-refresh.test.ts`. **+1 (2026-09-30)** — `4df157433`: MCP's OAuth callback (`packages/mcp/src/oauth/callback.ts`, `extensions/mcp/oauth.ts`) uses the shared callback server and sign-in page (row 1). Oracle: `packages/mcp/test/oauth.test.ts`. `5257d0d5f`'s `renderCall`/`renderResult` on MCP tools are host rendering (E1). **+10 (2026-10-01)** — `7ef68d4f2` (Streamable HTTP calls `fetch` without a receiver), `7c9fe6645` (custom OAuth `clientName` per server), `b29db895c` (MCP tool names aligned with codemode identifiers; its `core/extensions/loader.ts` hunk is E1), `91f9f3b5d` (a server can authenticate with a provider login: `auth: {provider}` in config, `runtime.ts` resolves the provider's credential), `e029c3ed0` (the first prompt stops waiting for MCP servers to connect; `extensions/mcp/index.ts` +215, with codemode and tool_search adjusting to late tools), `1c7e7df76` (codemode lists MCP servers rather than their tools; `core/mcp-servers.ts`, `extensions/mcp/{index,tools,config}.ts`), `d850edee9` (`oauth.authServerMetadataUrl` and the RFC 9207 `iss` check — `packages/mcp/src/oauth/{discovery,errors,flow,types}.ts`), `8ce69e9d2` (empty and null optional OAuth fields read as absent), `e529a82c9` (step-up authorization keeps granted scopes), `5806068c2` (OAuth credentials stored per server name AND URL). `a4715ec9b` adds upstream's run of the official MCP client conformance suite in CI — the oracle to start from. `0582d9c11`'s result previews and `41169ba2a`'s clickable login link are E1. **+10 (2026-10-19)** — `1499466d8` (opt-in OAuth CIMD: `oauth.clientRegistration: "dcr"\|"cimd"`, exact redirect-URI acceptance), `1387af7b4` (a trusted project `mcp.json` overrides a global server's `enabled` and exposure; keep the trust gate), `147b50281` (`application_type` in OAuth DCR), `8c911797c` (shutdown cancels connecting servers and their retry sleeps), `2db5e359b` (connection attempts, `getClient` resolving the current connection, serialized reconnects), `f10993bc7` (cancellable OAuth sign-ins; no refresh after close), `c5f5b3282` (**security**, the RFC 9207 mix-up: reject `iss` when no AS metadata was discovered — land it with the OAuth flow), `f4cca2dc2` (no resource listing on connect), `67996ab75` (`structuredContent` is any JSON — Go's `StructuredContent` must admit arrays and null), `da0eadf04` (a per-request signal on `McpTransport.send`; no retry of a cancelled request after an auth refresh). Riders: `6f1072cc0` (`renderServersSection`'s intro per reach, `serversSectionIntro`), `d677d0ee7` (`saveToTempFile` through `writeOutputFile`; `createOutputFile` shipped, `1a5f453`), `04b97ef00` (`isMcpToolName`, `_allowlistFiltersMcp`: an allowlist with no `mcp__` entry keeps MCP tools registered for codemode and tool_search, so `isAllowed` gains pi's third arm), `24382bedd` (activation driven by `reachesTools`, namespace aliases, a self-describing result schema). **+1 (2026-10-21)** — `bdd9f0399`: `extensions/mcp/config.ts` strips a UTF-8 BOM (`stripBom` from `utils/text.ts`, already ported as `coding/text.go` `stripBOM`) before `JSON.parse` on both reads: `readConfigFile` and `editMcpServers` (#11191). Oracle: `mcp-extension.test.ts` › the BOM case. **+1 (2026-10-23)** — `9ffd27cfa`: OAuth URLs must be `http:` or `https:` (`isHttpUrl`): discovery's `safeUrl` refuses any other scheme, and `startAuthorization` refuses a non-http authorization endpoint, since the platform URL handler would launch files and custom protocols. **+1 (2026-10-24)** — `f715a15c1`'s mcp hunk: `transports/streamable-http.ts` copies the bounded error body (`MAX_ERROR_BODY_BYTES`) rather than keeping a slice of the whole response. **+1 (2026-10-30)** — `908aa7b74`: `oauth.clientRegistration` gains `"auto"`, the new default — pi's Client ID Metadata Document when the authorization server supports it for public clients, else DCR; always DCR with `clientName` or a `callbackUrl` other than `/callback` on localhost/127.0.0.1 (`core/mcp-servers.ts` `isClientMetadataDocumentCallback`, validation message now `"auto", "dcr", or "cimd"`; `extensions/mcp/oauth.ts`). Oracle: `mcp-oauth-refresh.test.ts`, `mcp-extension.test.ts`. Its `mcp/cli.ts` `--oauth-client-registration` flag is E1. **+1 (2026-10-31)** — `6454d07ec`'s `utils/open-browser.ts` hunk: the launcher starts with `cwd: "/"` (WSL's explorer.exe fails on a `\\wsl.localhost\...` cwd past MAX_PATH, #11592); its consumers are `mcp/index.ts`'s default `openUrl` (IN) and host code, so E1 does not fire. Carry it if row 21's default opener spawns a process. The clipboard and external-editor hunks are E1. **+1 (2026-11-03)** — `42849bb84`: stdio transport cleanup — `liveProcessGroups.delete(pid)` moves from the child's `exit` to its `close` event (children of the server can outlive it while still holding its pipes), and `close()` skips its early return for an already-exited server when process groups are in use, so the group kill still runs for those children. Oracle: `test/stdio.test.ts` with `fixtures/exiting-parent-server.mjs`. **+8 (2026-11-04)** — `c158fa2ee` (`PipeTransport`: stdio over a program the caller started; `transports/lines.ts` split out of `stdio.ts`), `bb266bf35` (MCP OAuth sign-in moves from `extensions/mcp/oauth.ts` into `packages/mcp/src/oauth/` in two halves: `auth-provider.ts`, `client-settings.ts`, `loopback.ts`, `sign-in.ts`), `76c040a2a` (shared helpers move into `packages/mcp`: `config.ts`, `naming.ts`, `input-schema.ts`, `output-limit.ts` — `truncateMiddle` leaves `core/tools/truncate.ts` for `output-limit.ts`; `core/mcp-servers.ts` shrinks onto them; the `core/extensions/loader.ts` hunk is E1), `797e122cb` (refresh with the app's redirect URI; sign-in cancellable during the lock wait; `oauth/errors.ts`), `f40984747` (#11735: cancel an SSE response stream that fails the message-size limit), `4a8b60bc3` (#11749: `maxMessageBytes` applies to Streamable HTTP JSON responses), `b64e6badd` (#11775: CR-only line endings in Streamable HTTP SSE), `f6278a472` (#11791: stdio reads large messages in linear time, `transports/lines.ts`). **+1 (2026-11-05)** — `9e870f6f0`'s mcp hunks: `extensions/mcp/index.ts`'s `truncate` cuts with `sliceHead` and `mcp/runtime.ts`'s stderr tails with `sliceTail` (`core/tools/truncate.ts`), so neither splits a surrogate pair. `coding/truncate.go` has `sliceHead` since `29959fb`; `sliceTail` lands with this row. `4d72d05bc` (provider tokens in `pi mcp list`) is `extensions/mcp/cli.ts`, E1. **+1 (2026-11-06)** — `63ea042ce` (#11855): `oauth/callback.ts`'s `OAuthCallbackServer.close()` drops every remaining connection (`server.closeAllConnections()`) after rejecting pending sign-ins, instead of waiting for a browser's idle keep-alive or preconnect socket. In Go that is `http.Server.Close` rather than `Shutdown`. `136a7b2d7` (`LICENSES/` → `THIRD_PARTY_NOTICES/`) touches only comments and packaging. **+1 (2026-11-15)** — `356798725`'s pi-mcp and extension hunks: `naming.ts` gains the root-exported `mcpServerSummary(description, instructions)`, and `extensions/mcp/index.ts`'s `renderServersSection` uses it in place of its private `serverSummary`. One behaviour change: the instructions are now trimmed before the first line is taken, so instructions that open with blank lines give a summary instead of none. Oracle `naming.test.ts`. Its p2 half is n/a. **+1 (2026-11-21)** — `1acc72acd`: `packages/mcp` gains `createMcpResultSchema(outputSchema)` (`result-schema.ts`: the whole `CallToolResult` with the tool's output schema as `structuredContent`, local `$ref`s rewritten) and `toMcpModelContent(server, result, options)` (`model-content.ts`: embedded text blobs as text, binary resources saved through the caller's `McpOutputSaver` or left out, resource links naming the caller's `readResourceTool`), both moved out of `extensions/mcp/tools.ts`, which now calls them (−147 lines); `extensions/mcp/resources.ts` follows. Oracles: `packages/mcp/test/{model-content,result-schema}.test.ts`, `mcp-extension.test.ts`. Its p2 half is n/a. **+2 (2026-11-25)** — `c717e647d` (#12430): the client matches a response whose `id` echoes a numeric request id as a string (`client.ts`, `protocol`, `transports`). `da7e26cc8`: `transports/streamable-http.ts` reads SSE in linear time. **+2 (2026-11-29)** — `981a5ee96` (#12652, the reland of `356d346e4`, which `d9ebb4125` reverted: net zero, not carried): MCP revision 2026-07-28. `packages/mcp` gains the `protocol` option (`"auto" | "2026-07-28"`; `auto` sends `initialize` first and switches to `server/discover` plus the stateless revision only when the server rejects it), multi round-trip requests, the `Mcp-Method`/`Mcp-Name`/`Mcp-Param-*` headers (`protocol/http-headers.ts`), `logLevel`, `McpClient.listen(filter)` over `subscriptions/listen`, `McpInitializeRejectedError`, `McpTransport.sendsHeaders`, `connectTimeoutMs`, and `protocol` on the shared `mcpServers` config (`config.ts`, `core/mcp-servers.ts`); `extensions/mcp/runtime.ts` restarts a stdio server that rejects `initialize` once on the stateless revision unless the failure was a timeout (its `server/discover` capped at 10,000 ms), keeps a `subscriptions/listen` stream open for tool-list changes on stateless servers (reopening after 1,000, 5,000, 30,000 ms, refreshing tools on each reopen), and sends `logLevel: "info"` when a log is attached. Oracles: `mcp-extension.test.ts`, `packages/mcp/test/{client,http-headers,streamable-http}.test.ts`, the conformance `baseline.json`. `57310f8ce`: `extensions` on `ClientCapabilities`/`ServerCapabilities` and the `onExtensionResult` request option (`McpExtensionResultHandler`): the caller answers an extension result type (the files extension's `upload_required`) with a `requestState` and the request is resent with it; without the hook such results fail as before. Oracle `client.test.ts`. **+1 (2026-12-02)** — `9171697c0`: pi-mcp gains a `./config-schema` export (`src/config-schema.ts`, built with pi-schema) from which `config.ts` derives `McpStdio/Http/OAuthConfig` (validator unchanged); `core/mcp-servers.ts` exports `MCP_EXPOSURES`/`MCP_EXPOSURE_ALIASES` (`isExposure` over a Set, no behavior change); `extensions/mcp/config.ts` exports `OVERRIDE_KEYS`; and a new `core/mcp-config-schema.ts` generates `schemas/mcp.schema.json`, whose only runtime consumer is the build script — judge at landing whether that editor-facing schema file is SDK or packaging (E1). **+2 (2026-12-07)** — `3775f0fa2`: `isMcpInputSchemaDeclarable()` (every `properties` name at any depth matches `^[a-zA-Z0-9_.-]{1,64}$`, skipping `const`/`enum`/`default`/`examples`); `extensions/mcp/index.ts` reaches a direct tool with an undeclarable schema from codemode instead of declaring it; `result-schema.ts`'s content block schema is titled `McpContent`; `mcpServerSummary()` skips heading lines ending in `:` when a line follows. Oracles: `input-schema.test.ts`, `naming.test.ts`, `suite/agent-session-mcp.test.ts`. `4d1a0f0fa`'s mcp hunks: connected servers are listed with their summary in the `codemode` system-prompt section instead of `mcp_servers` (`extensions/mcp/{index,tools}.ts`; `core/mcp-servers.ts` comment only). Oracle: `suite/agent-session-mcp.test.ts`. **+1 half (2026-12-08)** — `3b308631d`'s mcp hunk: `reachesServer` compares a reached word and the server's namespace without case and punctuation (`comparable`: lowercase, strip `[^a-z0-9]`), so `tools.MCP__Docs__search` waits for server `docs` (`extensions/mcp/index.ts`). Oracle: `suite/agent-session-mcp.test.ts`. **+2 (2026-12-10)** — `99b4e678e`: `StdioTransport` ends the server's process group (`killProcessTree(child, "SIGTERM")` under `USE_PROCESS_GROUPS`) when the server exits on its own before `close()` (oracle `stdio.test.ts`, fixture `exiting-wrapper-server.mjs`). `22444492a`: `OAuthCallbackServer.handle` answers 400 `{ok:false, message:"Bad request"}` to a request target `URL.canParse` rejects (oracle `oauth.test.ts`). **+2 (2026-12-11)** — `11fa0516c`: `StdioTransport.close()` resolves at its deadline even when a process that inherited the pipes keeps them open (oracle `stdio.test.ts`, fixture `escaping-launcher-server.mjs`). `06034b155`: on Windows, a host exiting without closing a stdio transport kills the server's tree (`taskkill /T /F`), since libuv's job object lets grandchildren break away (oracle `stdio.test.ts`, fixtures `exiting-host.mjs`, `helper-server.mjs`). **+1 (2026-12-12)** — `d3a56cf94`'s `extensions/mcp/index.ts` half: connecting servers are declared pending (also on a reconnect without tools), lookups wait only for the pending namespaces they name. The session seam is `registerPendingNamespace`/`getPendingNamespaces` (`ExtensionRuntimeState.pendingNamespaces`, in `core/extensions` — E1 by path, but its consumers are mcp/codemode, so the Go base needs a session-level equivalent). Oracle: `suite/agent-session-mcp.test.ts`. **+1 (2026-12-16)** — `05ef087bc`: `startMcpSignIn`/`completeMcpSignIn` take a `fetch`, routed through `timedFetch(options.fetch)` and the pre-browser refresh; `createMcpAuthProvider({fetch})` uses it for the pre-expiry refresh (a refresh after a 401 still uses the transport's fetch). Oracles: `mcp/test/{auth-provider,sign-in}.test.ts`. **+0 (2026-12-18)** — not carried: `cce88ce41`'s `protocol/content.ts` hunk (`[Image resource <uri> (<mime>)]` before an embedded image resource) and its revert `502cda253`, net zero. **+0 (2026-12-24)** — not carried: `52bddb5f7d` (a rejected pre-registered OAuth client keeps its sign-in) and its revert `6f9680ef3d`, net zero; upstream says the work goes on in a branch. |
| 22 | **codemode** — `packages/codemode` (`@earendil-works/pi-codemode`: a QuickJS wasm VM in a worker, the host/worker protocol, tool declarations rendered for scripts, source handling) and `extensions/codemode/**` (the Codex-compatible `codemode` tool, `on`/`only` modes, per-session store, catalog and classifier access from scripts, large results to a JSON temp file) | 1,579 LOC / 10 files + 933 of `extensions/codemode`'s 1,047 (`renderer.ts` is E1), at `4259686d9` | ~4 + submodule | **OPENED 2026-09-29** under the ruling of that date. Dependency pre-decided by the formula (ruling point 5): `github.com/tetratelabs/wazero` running the same `quickjs-wasi` wasm, in a `codemode` submodule; a CONSULT only if the slice meets cgo, a lost target or a shape change. Needs row 20's nested calls. | **+1 (2026-09-30)** — `9a100c7cc`: codemode reports its classifier usage and its nested tools' usage in the session cost (`extensions/codemode/{execute,tool}.ts`; `renderer.ts` is E1). `1ff5b6fdd`'s 1 MiB structured bash output, which codemode scripts receive, shipped (`9c75fa1`). **+2 (2026-10-01)** — `d2931ad3d`: the prelude's `image()` validates base64 and detects the image type (`runtime/prelude-source.ts`); `1c7e7df76`/`e029c3ed0`'s codemode halves (`extensions/codemode/{execute,tool}.ts`: MCP servers listed instead of their tools, late-connecting servers). `4a42f8faf`'s `workerUrl: string \| URL` exists for Bun's compiled binary and has no meaning under wazero (dropped; its `config.ts` half is packaging, E1). **+14 (2026-10-19)** — `aab34df65` (`models.generateImages()` for scripts; needs row 3), `319fecb89` (a cap on script output), `b223082bb` (scripts that patch built-ins), `269121616` (lookup helpers described as async), `eb326d265` (separate output items), `748b351fe` (the execution/inline/vm/remote host split and `/portable`; `cloudflare.ts`, a Worker Durable Object module, has no Go subject and is dropped), `0fb1aee74` (deterministic runs: a virtual clock, seeded randomness, `sandbox.start`), `8a9c051f8` (schema constraints as `@` tags in declarations), `427052247` (description: schema tools resolve with a value on failure), `24382bedd` (MCP decoupled from codemode: `MCP_TYPESCRIPT_PREAMBLE` and `mcpStructuredContentSchema` leave pi-codemode), `f11e50f72` (linear output joining), `014873d7d` (an initial empty `details` update before the first nested call), `b6d505cd1` (a `// @options:` line that is not the first throws `CodemodeSourceError`), `3daa20280` (the cancellation prompt kept and bounded). Riders: `6f1072cc0` (`renderToolOutputType`, `prelude-source.ts`, the shrunk prompt), `d677d0ee7` (`image()` output saved to private temp files, labelled `[Image saved to …]`), `c30840c2e` (guidelines in declarations), `ce8972a0e` (classifier images in `execute.ts`). **+1 (2026-10-21)** — `885a564b3`: worker admission in `extensions/codemode/execute.ts` queues instead of failing at the limit: `reserveCodemodeWorker` waits in arrival order for a free slot, settling `reserved`/`aborted` (signal)/`timeout` (`CODEMODE_WORKER_WAIT_MS` 60,000, for a script waiting on another script, e.g. an in-process subagent), `admitCodemodeWorkers` grants freed slots, and the limit is `PI_CODEMODE_MAX_WORKERS` when a positive integer (read per call), else `DEFAULT_MAX_CODEMODE_WORKERS` 2. Oracle: `codemode-worker-admission.test.ts`. **+1 (2026-10-28)** — `f6ee9ce9c`: the `on`-mode description suffix (`extensions/codemode/tool.ts` `describeOutput`, now taking the tool name) summarizes an `anyOf`/`oneOf` of objects as each variant's field names joined by ` \| ` (`describeUnionFields`, variants at depth 0), shows a `const` field's value as `JSON.stringify(const)` (`{ action: "start", id }`), keeps a one-line rendered type as is, and replaces a multi-line one with ``a value; `await describeTool("<name>")` shows its type`` instead of collapsing it onto one line (#11501). Golden surface: model-visible tool descriptions. Oracle: `suite/agent-session-codemode.test.ts`. **+1 (2026-11-05)** — `9e870f6f0`'s codemode hunks: `extensions/codemode/execute.ts`'s `truncateText` and `truncateOutput` cut with `sliceHead`/`sliceTail`, never splitting a surrogate pair. **+1 (2026-11-06)** — `6d3e342b2` (#11850): pi-codemode exports its local JSON Pointer resolver as `resolveSchemaRef(ref, root)`, and a malformed percent escape resolves to nothing instead of throwing `URIError` (also in `schemaToType()`); `extensions/codemode/tool.ts`'s `describeFields`/`describeUnionFields` follow `$ref` chains against the output schema root, so a field behind a `$ref` shows its field names in the `resolves to` summary. Golden surface: model-visible tool descriptions. Oracles: `codemode/test/declarations.test.ts`, `suite/agent-session-codemode.test.ts`. **+1 (2026-11-09)** — `33cd7e507` (#11945): the prelude's `format()` prints a number with `String(value)` before trying `JSON.stringify`, so `NaN`, `Infinity` and `-Infinity` reach console output and thrown values as themselves instead of `null` (`runtime/prelude-source.ts`). Model-visible tool output. Oracle: `codemode/test/sandbox.test.ts`. **+1 half (2026-11-27)** — `c863bdf19`'s `extensions/codemode/execute.ts` hunk: scripts' `models.generateImages()` takes an optional third argument `{ aspectRatio, size }`, validated (unknown keys such as `apiKey` or `aspect_ratio` throw) and forwarded to `ImagesOptions`. Model-visible (the declaration and its errors). Oracle: `suite/agent-session-codemode.test.ts`. **+1 half (2026-11-30)** — `0e2fa0b81`'s `extensions/codemode/execute.ts` hunk: scripts' classifier and image calls pass the session's `sessionId` (needs row 3's `sessionId`). Oracle: `suite/agent-session-codemode.test.ts`. **+1 (2026-12-01)** — `771a327f9` (#11878): scripts may declare their own `tools` and `console` — the runtime no longer passes them as parameters (`runtime/prelude-source.ts`: `fn(toolsProxy, console)` → `fn()`; `runtime/vm.ts`: `(async (tools, console) => {…})` → `(async () => {…})`). Oracle: `codemode` sandbox tests. **+2 (2026-12-07)** — `41579bb07`: a new `./discovery` export (`src/discovery.ts`, 681 lines): `discover()` answers the new `api()` global and `searchTools()`/`describeTool()`/`describeNamespace()` over one catalog, `searchCatalog()` is the BM25 search hosts' `tool_search` uses (ranker moved into `src/ranking.ts` from durable and coding-agent; in-namespace search no longer ranks by the namespace's own text), `CODEMODE_DESCRIPTION` and `codemodeSection()` (namespaces one line each, tool names, declarations within a token budget); the sandbox resolves dotted namespace members (`tools.mcp.radius.x`) to flat names and its errors say when a namespace is called or a declaration hides a global (`runtime/prelude-source.ts`); `extensions/codemode/{execute,tool}.ts` answer from it. `4d1a0f0fa`: the codemode tool description is fixed and short; script-callable tools move to a `codemode` system-prompt section (tool names, one line per namespace including deferred tools' namespaces); `codemode.inlineBudget` default 3000 → 0 (`core/settings-defaults.ts`); tools hidden only by mode stay listed with declarations; the models line no longer says to read the docs first. Model-visible. Oracles: `discovery.test.ts`, `sandbox.test.ts`, `suite/agent-session-codemode.test.ts`. **+2 (2026-12-08)** — `4b2431df3`: `findTools` (`discovery.ts`) no longer treats `_` as a namespace separator — a tool's full name in any spelling wins, then a tool named with its namespace in front (`<ns>__<name>`), then up to 5 tools whose name ends in `__<name>`; `localName` deleted. `3b308631d`: `describeToolOutput()` moves into pi-codemode (`declarations.ts`), `offeredToolsLine()` (``In scripts, the tools you are offered resolve to text, except: `tools.bash()` to `{ output, exit_code }`.``, tools with one shape share an entry, `undefined` when all resolve to text) is exported, and the prelude's guard resolves a member that differs from exactly one member only in case and punctuation (`tools.Bash` calls `bash`); coding-agent's `extensions/codemode/tool.ts` drops the "resolves to a string" ending on text tools. Model-visible. Oracles: `discovery.test.ts`, `declarations.test.ts`, `sandbox.test.ts`, `suite/agent-session-codemode.test.ts`. **+1 (2026-12-12)** — `d3a56cf94`: pending namespaces for tools that arrive late. `CodemodeExecuteOptions.pendingNamespaces` + `executePending`, `CodemodeRunOptions.pendingNamespaces`; the prelude calls a pending namespace's missing members by the namespace name plus the rest as written (longest namespace wins, segments compared by `comparableName`); `names.ts` replaces `identifier.ts` (`toCodemodeIdentifier`, `comparableName`, `findToolNamed`, `pendingNamespaceOf`); `namedNamespaces()` in `discovery.ts`; `extensions/codemode/{execute,tool,index}.ts` wait at most 60s and fail saying whether the namespace failed, is still connecting or has no such tool, the section lists the namespace as connecting, `reachesTools` returns `[]`. Model-visible. Oracles: codemode `sandbox`/`discovery`/`deterministic` tests, `suite/agent-session-codemode.test.ts`. **+1 (2026-12-16)** — `c97567e53`'s codemode half: the codemode tool's `directCallError` returns undefined when the tool is in `loadout.declared` or not in `loadout.callable`, else `` Tool ${name} is not available as a direct tool call: call it from a codemode script, as `await tools.${toCodemodeIdentifier(name)}(args)` `` (model-visible). Oracles: `suite/agent-session-codemode.test.ts`, `suite/agent-session-mcp.test.ts` (`mcp__docs__search`). **+1 (2026-12-19)** — `e5d29bdc4`: `discovery.ts` `CODEMODE_DESCRIPTION` adds, after "…count inside the script.", the model-visible sentence "The sandbox is plain JavaScript without Node or browser APIs (no `process`, `require`, `fs`, `fetch` or timers): reach files, commands and the network through tools." |
| 23 | **tool_search** — `extensions/tool-search/**`: a tool that lets the model look up `deferred` tools instead of seeing every declaration up front | 287 LOC at `4259686d9` | ~0.5 | **OPENED 2026-09-29** under the ruling of that date. Needs row 20's `deferred` exposure and loadout. | **+1 (2026-10-19)** — `24382bedd`'s tool-search hunk: activation through `reachesTools`. **+1 (2026-10-28)** — `ae823bc0b`: `Bm25Ranker` ranks a tool first when the query names it — `normalizeName` (trim, lowercase, `[^a-z0-9_$]` → `_`) equals the tool's name or a suffix after `__` — ahead of score; also reaches codemode's `searchTools()`. Oracle: `tool-search.test.ts`. **+3 (2026-10-31)** — `cc44fa216`: a query word in a tool's name scores above any number of description mentions, a tool whose whole name is in the query gets a large bonus, long server instructions no longer dilute their tools' scores (#11331). `e033f255f`: a tool matching more query words ranks above one matching fewer. `79006f061`: Unicode tokenization (any script's words, `Intl.Segmenter` for unspaced text such as `搜索记录`, NFC so `café` = `cafe\u0301`; #10816) — Go needs a word segmenter and `x/text/unicode/norm` (already an indirect require). Oracle: `tool-search.test.ts`; durable's `search.ts` (row 8) is the same ranker. **+1 (2026-11-06)** — `6d3e342b2` (#11850): `schemaText` follows local `$ref`s through `resolveSchemaRef` (row 22), each referenced subschema read once; unreferenced `$defs` and remote refs stay out. Oracle: `tool-search.test.ts`; durable's copy rides row 8. **+2 (2026-12-07)** — `41579bb07`: `extensions/tool-search/tool.ts` drops its own ranker for pi-codemode's `searchCatalog()` (row 22; the oracle moves from `coding-agent/test/tool-search.test.ts` to `codemode/test/ranking.test.ts`). `3775f0fa2`: candidates whose parameters fail `isMcpInputSchemaDeclarable()` (row 21) are not offered. |
| 24 | **Virtual models** — `core/virtual-models.ts` (`VirtualModelDefinition`, `ModelRoute`, `getBranchSelection`, `VIRTUAL_MODEL_STATE_ENTRY` router state on the session branch), `ModelRuntime.registerVirtualModel`/`unregisterVirtualModel`/`resolveModel` and the routing of direct `streamSimple` calls (credentials withheld from another provider's model, output budget capped to the routed model), `AgentSession`'s per-request routing and `model_change`-based selection, and `sdk.ts` restoring the session model through `getBranchSelection` | ~650 LOC src at `540e174c7` (`virtual-models.ts` 227 + the `model-runtime.ts`, `agent-session.ts` and `sdk.ts` hunks) | ~2 | **OPENED 2026-09-29** (`540e174c7`). IN on reachability: `ModelRuntime` is root-exported and `createAgentSession` takes one, so a virtual model can be registered without the extension API (`pi.registerVirtualModel`, E1). The agent-loop half shipped this cycle (`86fd2a4`: responses record the requested `thinkingLevel`). The `sdk.ts` restore differs from `buildSessionContext().model` only for a virtual selection, so it lands here, not before. Off the spine; independent of rows 20-23. | **+1 (2026-10-01)** — `a0660b174`: `getBranchSelection` scans the branch backwards and returns at the first `model_change` or physical assistant response, looking up at most one model (the last `model_change` before that response) to decide whether a virtual selection holds. Equivalent to the forward scan except that it no longer calls `getModel` per entry. **+1 (2026-11-04)** — `f3a64af07`'s `model-runtime.ts` hunk: the virtual-model direct-routing `lazyStream` passes the request's signal, so a routing setup that fails after an abort reads as `aborted` (the rest of that commit shipped as `d796118`). **+1 (2026-12-20)** — `1b602e5b5`: `withVirtualModels` forwards `getDefaultModelId: provider.getDefaultModelId?.bind(provider)`; the Go wrapper must delegate `ai.DefaultModelIDer` (`3045e9d`). |
| 26 | **agent `streamProxy`** — `packages/agent/src/proxy.ts` (`streamProxy`, `ProxyStreamOptions`, `ProxyAssistantMessageEvent`), root-exported by pi-agent-core (`export * from "./proxy.ts"`) | 393 LOC at `d2e7d8b7c` | ~1 | **OPENED 2026-10-19** (triage of `f284a2460`). A stream function for apps that route model calls through their own server: the server holds the credentials and sends events with `partial` stripped, and `streamProxy` rebuilds the message from them. IN on reachability, no exclusion fires, and no Go home (`grep -rn streamProxy --include='*.go'` is empty); earlier cycles filed its hunks "subsumed, no Go analog" without opening a row. Independent of every other row. (Row 25 was never opened: triage's proposed pi-env row shipped in the same cycle.) | **1** — `f284a2460`: `streamProxy` returns a real `AssistantMessageEventStream` (`createAssistantMessageEventStream()`), so proxied responses get `durationMs` (shipped for the port's own streams, `a1fec17`). **+1 (2026-10-24)** — `f715a15c1`: `streamProxy` keeps one `ToolCallArgumentsStream` per open tool call (by content index, off the content blocks) and sets `arguments` from `append(delta)` on a new block object, instead of re-parsing a `partialJson` scratch field. Oracle: `proxy.test.ts`'s new cases. **+1 (2026-11-04)** — `a758f3ae4`: `ProxySerializableStreamOptions` and `buildProxyRequestOptions` carry `disableContinuation`. **+1 (2026-11-25)** — `da7e26cc8`: `proxy.ts` reads its line stream in linear time (no behaviour change). |
| 27 | **chord2 host runtime** — `packages/chord/src` beyond the ported value layer: `contract`, `declare`, `cell`, `cluster`, `connection`, `host`, `link`, `loader`, `manager`, `object`, `publish`, `registry`, `reload`, `remote`, `schema`, `state` (replicated state; the renamed `services/state.ts`), `types`, `websocket`, `wire` (frames), `errors` (`ChordError`) and `./node` (host manager, child control, process locks) | 9,189 LOC / 22 files at `d2e7d8b7c` | not yet sized | **OPENED 2026-10-19**, from row 11's chord half — a row of its own because row 11's other subjects are all deleted and this one is new code with a new size, so the title should say what is owed. `0104fef1e` deleted the facet and service runtime the port mirrored (`d202916`) and put this runtime in its place. Go `chord` keeps `context.go` (with its telemetry member, `7fedbfa`), `json.go` and `delta/`. The WebSocket link takes `github.com/coder/websocket`, pre-decided (2026-08-31 Codex ruling), so no consult. `loader.ts`'s `nodeLoader` (`node:module` hooks and dynamic `import()`) has no meaning in Go and is not mirrored (`7d75a0e3e`). chord's `./output` and `./sqlite*` exports are durable's code and ride row 8. Carries the runtime interfaces the old value/wire mirror (D52, pruned) left to the runtime slices: `ReplicatedState`/`MutableReplicatedState`, `ReplicatedStateDelivery`, and the source-backed `replicatedState(source, options)` family (`ReplicatedStateSource`, `…Attachment`, `…Frame`, `…Options`, `AttachedReplicatedState`). **Slice `state.ts` first:** durable (row 8) imports `replicatedState` and `AttachedReplicatedState` from chord's root. | **15** — `0104fef1e` (the runtime itself), `7f022043f` (never keep a connection whose link was already closed), `cd6b2a555` (the process-lock socket path fits `sun_path` on macOS), `90f17f59a` (wire frames declared once, as the schema that validates them; `CHORD_ERROR_CODES`; its `delta/index.ts` widening needs no Go change), `018c87ddc` (large frame payloads deflated on links), `a4d040d30` (a forked child host does not inherit `CHORD2_LOCK`), `db6497c3d` (end-to-end flow control: `ack` frames, `hello.acks`, a call limit per link), `2688aba7d` (concepts renamed — `record.ts` → `object.ts` — object variants, a link protocol version, object lifetimes), `d20c6e966` (declarations by name, void and no-arg methods, per-cell state versions), `00d8d0495` (reload and retirement across hosts), `39294a5e9` (a failed IPC write ends the link), `301617df7` (lifetime `"host"` checked by the type system), `aa9cf15be` (init for state, typed principals, contract placement: protocol 3), `b45e0ebcc` (references hydrate their state before use: protocol 4), `9a3ca68bd` (remote references refuse a foreign ctx). **+3 (2026-10-23)** — `92ab53602`, `42cb822f1`, `a2fd25f56`: chord's new `watch.ts`, root-exported (`Watch`, `NativeWatch`, `Watchable`, `WatchEnd`, `WatchHandle`), the shared watch-handle implementation durable consumes — row 8 depends on it as on `replicatedState`. **+2 (2026-10-24)** — `5e106ab1c`: `NativeWatchable<T>` (`value`, `watch(ctx)` → `NativeWatchHandle<T>`), the in-process counterpart of `Watchable`, root-exported. `d8d99950a`'s `watch.ts` half: `Watch` queues frames in chord/delta's `PendingOps` while its listener is busy or not started and delivers one call per busy period with the newest value, the folded ops (or `[["r", newest]]` after an overflow) and the newest frame's context, replacing the 100-frame collapse; `NativeWatch` takes an optional `replace()`. `PendingOps` itself is `chord/delta` and ships this cycle. Oracle: `watch.test.ts`. **+2 (2026-10-28)** — `8b0caefc2`'s `watch.ts`: listeners take one change object `{value, ops, retired}` (`{value}` for native watches); retirement is a flag, not an end. `5f312dac4`'s `watch.ts`: listeners take a tagged call, `{kind: "value", value, ops, retired}` or `{kind: "failed", error}`; a recoverable failure keeps the watch open and the next value arrives as `[["r", value]]`; `WatchEnd` is kind-tagged and an aborted context ends a watch `"aborted"`. Oracle: `watch.test.ts`. **+1 (2026-10-28, `a92283056..93029a0f1`)** — `93029a0f1`: **Chord v2**, a second object runtime in `src/next/**` (contracts, data, documents, host, jobs, link, remote, state, store; 21,345 lines / 131 files of `src` at `93029a0f1`, the layers' READMEs included) and `src/next-node/compression.ts`, with its design, decision log and slice plan in `docs/next/**`. Experimental and **not exported**: `package.json`'s `exports` has no `next` entry, and upstream says its API changes with every slice until it gets an entry point. In scope by the tests (reachability is evidence only), so it rides this row rather than `n/a`. **Scheduling:** v2 is set to replace the v1 runtime this row describes, so do not start this row's base port against v1; wait for v2's entry point and size the row against it then. **+4 (2026-10-29, `93029a0f1..babe30a7e`)** — Chord v2 is now **exported**: `14b4c56e5` adds `@earendil-works/chord/next` to `package.json`'s `exports` (and `tsconfig.json`'s paths), so the scheduling note above (wait for v2's entry point) is satisfied; size the row against `src/next/**` at the pin when it starts. `14b4c56e5` slice 6b: Durable and jobs on the store (`store/**` adapter, allocator, claims, refusal, apply-batch; `jobs/{persisted,run-states,stored}.ts`; `host/follow.ts`, `self.follow`). `391e83fb1`: v2 follows its design where the audit of slices 1-6a found it did not. `6eb99ad65` slice 8: registries (`registries/**`) and `host.root`, `state/native-source.ts`, `state/writable.ts`, `host/retry-on.ts`. `5ec241882`: `hostAddress` replaces `placement`, required on remote types; only hosts with an address serve remote types. The `docs/next/**` commits between them (62) are prose: n/a. **+2 (2026-10-30, `babe30a7e..908aa7b74`)** — `339847eb1` slice 7a: the dependency model (`remote/{hold,remote-object,provider,consumer,relay,host-link}.ts` and the host's dependency, unbound and startup handling). `4b535d57e` slice 7b: reload in the kernel (`state/{batch,watchable}.ts`, `store/{claims,store,table-handle,table-migration}.ts`, staged reload and versions). Both touch `src/next/**` and tests only. The 7 `docs/next/**` commits between them are prose: n/a. **+3 (2026-10-31, `908aa7b74..44d9fb5f6`)** — `50af8c160`: simplification audit of slices 6a-7b (`next/{host,link,registries,remote}/**`; `registries/record.ts` removed). `a14cdf90f` slice 7c: plugins (`next-node/plugins/**`: discovery, esbuild build, `vm.Script` evaluation, `mapStack`, dependency install, watcher and rollout) and per-plugin `host.load`/`host.reload` (`{ failed }`); the esbuild/vm half has no meaning in Go as-is (chord's esbuild bundler precedent, 2026-09-03) and the per-plugin load/reload semantics are IN. `e5c6182ba`'s chord half: `ChordStore.commitSeries(commits, receive, ctx)` replaces `commitInBatch` (`next/store/store.ts`). The 13 `docs/next/**` commits between them are prose: n/a. **+2 (2026-11-01, `44d9fb5f6..2c8d1feb1`)** — `8959ad6e6` slice 10, HTTP and workers: `next-node/http/**` (a Web fetch handler built from the registry's `Http` — routes, wraps, sockets, hosts, relays, CSP sources — and `Authenticators`, responses as descriptions, a security baseline on by default, Chord's own Node listener as a host-lifetime object, `nodeRequest`), `next-node/workers/**` (a forked worker per address, started on demand, stopped when idle, never restarted by itself), plugin kinds with platform and host packages, `createPluginRuntime`, `scripts(kind)`, per-host rollout results, plugins importing each other by name (`next-node/plugins/**`), and in the kernel `RouteHandle` (retry, suspend; no route backoff), an anonymous `host.root` and origins only from relays (`next/{host,remote}/**`); `ws` becomes an optional peer dependency. The forked-process worker and the Node listener map to goroutines/processes and `net/http` when the row starts; the plugin build/evaluate half keeps the esbuild/vm precedent above. `cc08278a6` (`next-node/http/{node,request,response}.ts` build without DOM types; type-only, no Go delta beyond the slice). Test-only, not carried: `20362c155`. The 23 `docs/next/**` commits in range are prose: n/a. **+2 (2026-11-02)** — `be039fb31`: Chord v1 and v2 move onto pi-schema and drop TypeBox (`contract.ts`, `schema.ts` (+183), `wire.ts`, `cell.ts`, `object.ts`, `remote.ts`, `next/contracts/**`, `next/data/validator.ts`, `next/store/{archive,columns,expression,json-column,table-evolve}.ts`, `next/link/message.ts`, `next/{documents,jobs}/definition.ts`); the validator this row will use SHIPPED this cycle as package `schema` (row 28 closed). Test-only, not carried: `test/next/schema/**`. `c09c98d7d`: `HostImpl.#resolve` adds the routed host's downstream connection BEFORE the second authorize and revocation checks, so a host spawned for a request that is refused or gone meanwhile is still admitted and its own references to this host do not wait on an unread link (oracle: `links-review.test.ts`'s new case). The four `docs(chord)` commits in range are prose: n/a. **+7 (2026-11-03) — Chord v2 becomes the package.** `e9c0ff4d8` moves Chord v2 from `src/next/**` (and `src/next-node/**`) to `src/**` and the package root; the v1 runtime this row's title lists (`cell`, `cluster`, `connection`, `contract`, `declare`, `errors`, `host`, `link`, `loader`, `manager`, `node`, `object`, `publish`, `registry`, `reload`, `remote`, `schema`, `state`, `types`, `websocket`, `wire`) is deleted from `src/` (a copy lives on in `src/old/` until p2 finishes moving, `d5c4b80eb`). The ported value layer is untouched: `context/index.ts`, `json.ts` and `delta/**` are byte-identical across `d0fe21308..90b42bca6`; consumers now import them by subpath (`@earendil-works/chord/context`, `/json`, `/delta`). Re-size this row against v2 before slicing it: its subjects are now `contracts`, `data`, `documents`, `host`, `jobs`, `link`, `node`, `registries`, `remote`, `state`, `store`, `surfaces` (`web`, `tui`, `react` — the surfaces are host/E1 by hunk), `telemetry-sqlite`, `sqlite`, `output.ts` (rows 8's) and `watch.ts`. Also: `5bc414516` (slice 11, web and terminal surfaces), `9823079ad` (slice 12, the plugin model), `072e413bf` (slice 13, the app kit), `5bd014b1c` (mistakes that wait are reported at once), `51bb8f5c0` (`createWorkers`' route resolve types), `d7704516e` (`int()` table keys type as numbers). **+6 (2026-11-04)** — `ed4f48840` deletes Chord v1 (`src/old/**`, the `./old` and `./old/node` exports, its tests); the port never mirrored v1, so there is nothing to delete, and only its `src/index.ts` and `node/workers/{lock,process}.ts` hunks queue here. `7aed50ae8` (stale worker lock files cleared on macOS and the BSDs, `node/workers/lock.ts`), `9f7d909f8` (worker links recover after a sleep or a lost link: `host/host.ts`, `link/channel.ts`, `node/workers/workers.ts`, `remote/host-link.ts`; its p2 hunk is n/a), `8f9446a06` (`invalid` and `forbidden` exported from `data/`, `host/route.ts`, `node/app/data.ts`; its `react`, `tui` and `surfaces/page-state.ts` hunks are E1), `2439933cf` (`self.query`: live queries over an object's own tables, `store/live-query.ts` with `host/{attempt,object,staging}.ts` and `documents/transaction.ts`), `0c2b568fd` (calls during a swap never see `not_ready`; a reload starts its dependents' fates first: `host/host.ts`, `host/object.ts`). `3d11c3510` (the app kit's messages and languages, i18n) is n/a, E1: its `surfaces`/`web`/`tui`/`react` hunks are surface code, and its `node/app/{app,worker}.ts` hunks only register the `translationsFacet`/`localeChoiceFacet` surface facets, whose consumers are those surfaces. **+7 (2026-11-05)** — `378d45a05` (slice 9, telemetry across hosts: chord's telemetry schema; spans for calls, methods, relays, holds, activations, natives, loads, reloads, resolves, revocations, routines, jobs and HTTP requests; bounded printable trace carriers on hold and call; host-wide metrics; `telemetry-sqlite/**`; its pi-telemetry `render.ts` hunk shipped as `61fbe27`), `ff33ef42c` (pages and workers send span batches to the server's ingest object, which is the store's only writer; `principalAttributes`; times from pi-telemetry's `telemetryNow`, which shipped as `telemetry.Now` in `fb9c142`), `15a511459` (the server drops a page's own `chord.*` span attributes), `6515a7977` (calls in flight survive an unbind with loading: each waits at the instance or the gate), `edc9c6989` (the reload suite; kit timeouts and base marks; four reload fixes — a call crossing a failure gets the cause, an old method index decodes by the consumer's old names until the new bound is acked, a page retries a failed script fetch, `applyChanges` runs one at a time), `8889e623d` (S18 group commit in the store: queued commits share the next step's backend transaction, a refusal rolls the group back and reruns its commits alone), `5ff8c0270` (workers fork from the base code the server booted with). `7ac1a9e3a` (the worker base split at dynamic imports with esbuild) has no meaning in Go: the bundler is the construct (2026-09-03 call). The chord docs and tutorial commits are n/a. **+5 (2026-11-06)** — `e5f3b4150` (#11696, a new `./sync` export, experimental: session sync over a store's outbox — `uploadSession`/`pullSession`/`foldSession`, `FlushScheduler`, batch and snapshot encoding, the log-line format `LOG_VERSION`, the `RemoteHistory`/`SyncStateStore` interfaces and the directory-backed `FileSystemSyncRemote`; a device that uploads second forks to a new session; no consumer in `packages/` yet), `d7a988d18` (a call's answer follows its state: `remote/provider.ts`; its `tui/scope.ts` hunk is E1), `a5d209afd` (reload restarts every affected object and old work finishes on old code: `host/{attempt,ctx,host,internal,object,old-work,readiness,reference,reference-keys,reload-cycle,staging}.ts`, `data/{errors,failure}.ts`, `jobs/job.ts`, `link/{binary,message,text}.ts`, `remote/{consumer,hold,provider,relay,remote-object}.ts`, `store/table-handle.ts`, `telemetry.ts`, `node/app/app.ts`), `bb5eafa8a` (per-host stores and Files v2 in the app kit: `node/app/{blobs,files,files-copy,files-entry,files-index,folder-views,uploads}.ts`; its p2 half is n/a), `f617ed317` (archived sessions' files answer at once, migrated files keep their times: `node/app/files{,-index}.ts`). `20d86c365`'s chord hunks are `tui/**`, E1. **+3 (2026-11-08)** — `de229e073` (the app kit's owner is a principal the app chooses: `startServer`'s `principal.owner`, strict JSON, never the server's principal; the owner link, owner token file and pairing sign in as it; owner-only routes compare by principal key, `samePrincipal` in `data/principal.ts`; AppInfo v2 serves the owner, read by `inviteFacet()`; a replaced owner token file's session is revoked; `principal.worker` required only with worker kinds: `data/{internal,principal}.ts`, `node/app/{app,data,index,info,invite,owner,pairing}.ts`), `c32730f46` (reload bugs, its IN half: the watcher's `base` mark is true exactly while a recorded base input's content differs, ancestor directories watched by identity: `node/plugins/{plugins,watcher}.ts`, `node/app/app.ts`; its esbuild half — `node/plugins/base-inputs.ts`'s recording loader, `buildBase`/`nodeBaseInputs` conditions in `node/workers/base.ts` and `node/surfaces/bundle.ts` — has no meaning in Go (2026-09-03 bundler call), and its stylesheet half — `web/{page,scripts,styles}.ts`, `surfaces/client.ts`, `node/surfaces/{published,tui,web}.ts` — is E1), `284e63d9c` (server start off the build path: the restart-mark scan after listening, bases built in parallel after listening with a failing base reported as `AppError` `base_build` while the server keeps running, `app.basesBuilt`, synchronous `createWorkers`/`build()`, the worker base written at first fork under the data-dir lock and removed only by its writer, files edited after process start stay base changes until a restart: `node/app/{app,layout}.ts`, `node/plugins/{plugins,watcher}.ts`, `node/workers/{base,index,workers}.ts`; `NODE_COMPILE_CACHE` is Node-only; `node/surfaces/**` incl. the new `surface-build.ts` is E1; its p2 hunks are n/a). **+4 (2026-11-10)** — `7e713da29`: `node/http/upgrades.ts` stops terminating a socket on a protocol error while it is CLOSING, so ws's close frame (such as 1009) reaches the peer. `602b8d1cb`: workers fork without `--enable-source-maps` (apps may pass it), the worker base's source maps are linked files beside it, and facet maps are parsed at `mapStack`'s first lookup (`node/plugins/stack.ts`, `node/workers/{base,workers}.ts`; Node-specific, but the lazy facet-map parse is the portable half). `8a5da3ce6`: documents and table rows can belong to a host — `defineState` keyed by a host kind, `host(Kind)` table columns, `keyed(schema, Kind)` contract members, store schema 3 (an indexed host column), export/import (refuse, replace, copy; older table versions migrated through the owner's history) and delete of one address's data coordinated with live owners in one batch, archive format 2 (`host/{host-data,host,members,object,reference}.ts`, `store/{host-data,host-column,import-migration}.ts` new, much of `store/**` and `node/app/**`; spec `docs/host-keyed/spec.md`, example 66). `8f0d35811`'s chord half: a new `./compression` export of `src/node/compression.ts`'s `nodeCompression` (raw deflate level 1, inflate bounded by `maxOutputLength`, `too_large`/`corrupt`) for `createHost({ compression })` — Go's `compress/flate`. Not carried: `cd5e3d2a6`, `23303aed6` and `7e713da29`'s test hunks (tests only), `3b921e31d` (`node/tui/sandbox.ts`, E1). **+1 (2026-11-11)** — `75d59639a`: plugin dependency install reads `npm pack --json` output in both shapes — a list (npm ≤ 11) or an object keyed by package name (npm 12) — taking `output[0]` or `output[name]`, still `packed nothing` when absent (`node/plugins/install.ts`). Not carried: `65c43bb52`, `f2bd84a51`, `91d9719b4` (tests only). **+3 (2026-11-12)** — `6268cc5cd` (#12042, chord half): `Store.onCommitted(listener, onError)` announces the new `lastSeq` once per microtask after commits are durable and adopted (commit, group, series, applied batch); a throwing listener is removed and its error goes to `onError`, never the commit (`store/store.ts`); sync's upload takes only `SessionSyncUploader = Pick<SessionSyncStore, "putBatch">` (`sync/{client,index,remote}.ts`). `8d30e6306`: events — a third member kind (`self.events()` emits JSON values, references subscribe with `on()`; sent per link and origin after the turn's state, never folded or kept, dropped past a per-origin `eventWindow`, default 32, with tickets through relays) — and call windows by trust (none on trusted links, `callWindow` default 10,000 on untrusted; relays queue per upstream window); fixes a consumer acking a rebinding bound after its parked calls (`contracts/**`, `host/{adapted,attempt,events,host,internal,members,reference,reference-events,staging}.ts`, `link/**`, `remote/**`, `telemetry.ts`; ~1,900 LOC; its `react/` and `tui/` hunks are E1; spec `docs/events/spec.md`). `822b37a27` (chord half): `Plugins.build` discovers again when a named plugin is unknown to discovery or a file it found is gone, so a plugin deleted or written just before a build is removed or added even when watcher events lag (`node/plugins/plugins.ts`). Not carried: `926b2f8cd` (peer-dependency ranges, packaging), the chord docs commits. **+4 (2026-11-14)** — `47e9d74f9` + review fixes `90ed3e3b1`: remote references of one host share a hold (`host/{host,object,reference,reference-source,route}.ts`, `remote/{calls,consumer,hold,path,remote-object,replica}.ts`, `contracts/{internal,params}.ts`, `data/{internal,principal}.ts`; example 68, `test/bench/shared-holds.ts`). `ff7414d51`: the app kit's Sessions become sign-ins (`node/app/{sign-ins,ephemeral-sign-ins}.ts` replace `sessions.ts`/`ephemeral-sessions.ts`; `app`, `ephemeral`, `index`, `invite`, `layout`, `owner`, `pairing`, `node/http/http.ts`); its `node/surfaces/web.ts` hunk is E1. `7ae9ff8c7`: a new `./telemetry-ingest` subpath export (`src/telemetry-ingest/facet.ts` gains `admit(principal)`) and `node/app/app.ts`'s ingest wiring. Not carried (E1 surfaces or the bundler, which has no meaning in Go): `22fe46c7b`, `da44c4df3`, `3c771bd18`, `53af02378`, `21e4cb80d`. **+2 (2026-11-15)** — `92e1db6ca` (slice 14, first part): named live queries, column sets (`defineColumns`, `defineTable`'s `exposes`, `exists`/`existsNode`/`join`/`whereNode`, `compile`), lists (`self.list`, bookmarked pages), counters `chord.query.{probes,skips,rows}` (`contracts/**`, `documents/transaction.ts`, `host/{attempt,host,host-data,members,object,reference,staging}.ts` + new `host/{list,named-query,query-reader,read-declarations,tiling}.ts`, `remote/remote-object.ts`, `state/{internal,framed}.ts`, `store/**` + new `store/{column-set,open-query,page,read-plan,read,reads,skip}.ts`, `telemetry.ts`; examples 70-72; design `docs/slice-14{,-design}.md`). `0db9861ec`'s chord half: `node/app/index.ts` exports `appInfoFacet`/`workerInfoFacet`. Not carried: `34fb59f67` (`surfaces/client.ts`, `web/page.ts`: E1), `7f021f0ee` (test only), `12d7d5ca9` (docs). **+4 (2026-11-16)** — `8270d9af6` (slice 14, second part): admission with a typed value, route admission, host-data delete by plugin (`contracts/{contract,declare,evolve,index}.ts`, `data/failure.ts`, `host/{attempt,dependencies,facet,host-data,host,index,internal,object,reference-source,reference,route,staging}.ts` + new `host/{admission,route-admission,read-declarations}.ts`, `link/{channel,message}.ts`, `node/workers/workers.ts`, `remote/{consumer,hold,host-link,internal,path,provider,relay,remote-object}.ts`, `store/host-data.ts`, `telemetry.ts`; example 69). `f57cd9484`'s chord half: a worker's exit is published only after its link closed and its queued commits settled (`host/{host,route}.ts`, `node/app/app.ts`, `node/workers/{process,workers}.ts`, `remote/host-link.ts`, `store/store.ts`; example 76); its `react/`, `tui/` and `surfaces/variant.ts` (`useVariant`) hunks are E1. `36c709e72`: a framed source set several times in one commit publishes one frame (`state/framed.ts`). `f6600b58f`: a watched derive changed twice in one commit publishes one frame (`state/derive.ts`). **+1 (2026-11-18)** — `5f89cc0a7`'s chord half: `memberNames(contract, variant)` and the exported `MemberNames`, `Method`, `LiteralsSchema` and `HostKeyed` types (`contracts/{contract,index}.ts`); `createHttp`'s `links.opened(request, principal, close)` takes a `close` that ends that link at once (`node/http/{http,upgrades}.ts`); the worker base is minified (`node/workers/base.ts`: bundler only, no meaning in Go). The rest of the commit is `apps/p3` (E1) and a root `release:p3:local` script. **+1 (2026-11-20)** — `f472efdc1`'s chord half: a sync client continues a backup from a full copy after the outbox was turned off (`sync/{client,remote}.ts`; oracle `test/sync/sync.test.ts`). `ff8970889` deflakes two chord tests only. The `apps/p2` half is E1. **+4 (2026-11-21)** — `434dc5e4d` (in 1.6.0): `pullSession` calls `return()` on every remote body it read, and a `FileSystemSyncRemote` body closes its file on `return()` even before its first read (`sync/{client,filesystem,remote}.ts`; oracle `test/sync/sync.test.ts`). `122db8483`'s chord half: `SYNC_PROTOCOL = 1` exported from `sync/remote.ts` and the sync index, sent by a remote adapter with every request (its `apps/p2` half is E1). `23cba8556` (breaking): `RolloutHost` is tagged `{kind: "reloaded", host, report}` / `{kind: "stopped", host}` / `{kind: "failed", host, error}`; a worker's reload reply is `reloaded` or `reload_failed` (`node/{plugins,surfaces,workers}/**`; `d3c9059a6` is its docs and tests). `befc2d59b` (breaking): `PluginSource` tagged `{kind: "git"|"npm"}`, `SeriesResult` (`ChordStore.commitSeries`) `{kind: "stored"}`/`{kind: "refused", stored, refused}`, and tagged discrimination in `data/args.ts`, `link/{binary,internal,message,text}.ts`, `remote/{consumer,host-link}.ts`, `store/{expression,open-query,store}.ts`, `node/http/admission.ts`. None touches the ported `context`, `json` or `delta`. **+3 (2026-11-25)** — `a4c097630`: sync writer epochs removed (`sync/**`). `b81e9ed66`: a backup whose remote copy was deleted starts over (`sync/**`). `da7e26cc8`: `store/jsonl.ts` and `sync/batch.ts` read lines in linear time. None touches the ported `context`, `json` or `delta`. **+168 (2026-11-26)** — the slice-15 and hot-path passes, 168 commits touching `packages/chord/src` in `660831bf8..b2054ce43` (subjects `feat` 9, `fix` 155, `refactor` 1, two reverts; ERNDL-954, 1060, 1061, 1130, 1131, 1133–1136). Headline changes: grantable members and flags replace contract variants (`e8836af17`, breaking; `6690e7dc8` simplifies the grant types; the refusal/denial fixes through `98e13def9`), deny with a message for the person (`286d58e71`), the commit index — a commit skip-tests only the reads its writes can concern (`10c476f45`), heartbeat-closed links reported and stalls leave no live holder (`c5a5614a0`), a reference makes its named queries on first use (`ba0e18c89`), `openStore`/`importStore` resolve with `ChordStore` and `clearStaleLock` exported from `workers/child` (`6747a9f4b`), `testPlugin`'s `hostStubs` (`7b15e0331`), a page's base bundle built in a short-lived child (`cdb839802`, node host), a held object keeps about half the memory on its host (`4f941f5d2`), errors made where something ends carry no stack (`8feec0144`), and the encoder hot-path pass (`3b9a00775`, `98a93c706`, `46f7f5f2e`, `9fbbe2060` — text reservation and message-buffer growth in `link/**`). Files: `host` 20, `store` 12, `contracts` 11, `node` 9, `data` 9, `remote` 8, `surfaces` 7, `link` 7, `state` 6, `react` 4 and `tui` 3 (E1 by hunk), `telemetry-ingest` 3, `documents` 2. None touches the ported `context`, `json` or `delta`. The `apps/{p2,p3}` halves are E1. **+28 and 2 halves (2026-11-27)** — 28 commits touching `packages/chord/src` in `b2054ce43..6bec0ca53` (ERNDL-1130, 1155, 1176, 1190, 1191): flag labels and denials are messages (`09972559e`, `535ef5d69`, `268c66f58`, `bc091c235`), identical live reads share one source (`d4093010a`, `e39e5dae1`, `f78639d72`, `9a6cbcedc`; `store/shared-read.ts`, `decoded-rows.ts`), a store's outbox switches at runtime (`e23f1932c`), `self.follow(over, attach)` re-attaches over a changing source (`fd5631189`, `72a6433dd` and rounds 2–7 through `8c5e4ef78`; `host/follow-over.ts`), a transaction its own object's end cancelled is not reported (`5e4fc58f6`, `058a9a9fa` — the new `context/abort-origin.ts` is consumed only by `documents`, `host` and `jobs`, and `context/index.ts` does not export it), `FileSystemSyncRemote` (`829486a8e`), a registry served at another version (`b9488a95f`), the esbuild service and counting (`f577d23b6`, `dc742c843`, `2400268c9`, `9a4dcacb7`; `node/**`), sync cleanups (`0ef20e8a3`, `5d0823bb3`), a reconnect before the surface built (`f86677f79`). Halves: `8bbc119b9`'s and `ca4badd82`'s `store/read-index.ts` (their `delta/diff.ts` halves shipped this cycle). `90540d36b`'s `context/index.ts` hunk (`awaitWithContext` observes the abandoned promise's rejection) has no Go home: the port mirrors upstream's context with `context.Context` and has no `awaitWithContext` (chord divergence), and Go has no unhandled rejections. None touches `json`. The `apps/{p2,p3}` halves are E1. **+98 (2026-11-30)** — 98 commits touching `packages/chord/src` in `b9aae3596..11296003c` (ERNDL-1155, 1177, 1242, 1289, 1290, 1292–1297, 1304, 1305): lists send only the rows a commit changed, as splices (`fa9acdc58` and the ERNDL-1177 rounds; its `delta/index.ts` `opAt` SHIPPED as `delta.OpAt`, `ccaf24a`), a bound limit compiled once (`28e57fcbe`, `BOUND_LIMIT`), facades over named queries (ERNDL-1290), followed members, shared entries added then removed (`2827f8774`, `74e80a450`), what a worker runs decides a rollout, tick versions, file tracking hashed in steps, `FileSystemSyncRemote` writes one at a time (`11296003c`). No commit but `fa9acdc58` touches `context`, `json` or `delta`. The `apps/{p2,p3,p4}` halves are E1. **+30 and 1 half (2026-12-01)** — the 30 commits touching `packages/chord/src` in `11296003c..7a534dd19` (ERNDL-1155, 1317 and the plugins/messages series): bool columns in table and column-set indexes, lists over an ordered in-memory source (`host/list-lifecycle.ts`), the plugins state naming changed base files, sync pull/upload/outbox/FlushScheduler fixes, `renderMessage` in a language, `CurrentTicks<C>` (type only), and `dbdae018d` (sync flushes the directory after each rename); plus `1e0cc0cc0`'s `node/app/{sync-directory,secrets,files-entry}.ts` flushDir half. No commit touches `context`, `json` or `delta`. The `apps/**` halves are E1. **+33 (2026-12-02)** — the `7a534dd19..a2195fa3a` chord src commits: replacements (ERNDL-1358: `e9c339709`, `6c78f467d`, `d85af22c5`), cached tables (ERNDL-1354: `faab782e0`, `fec5e72f0`, `8002bc37f`, `e6c11dbf6`, `c28e4ea4c`, `5288e6f52`, `d97099ce8`), `defineState` → `defineDocument` (ERNDL-1374: `38389034b`; its `surfaces/preference.ts` hunk is E1), cached records (ERNDL-1380: `0dc78b0c4`, `428ab8d4d`, `42b68b69b`, `108a639ef`, `51a1bca58`), ordered sources (ERNDL-1381: `0382abb26`, `c1957462a`, `d01ddf3aa`, `6f1293f64`, `eaaa03ce3`, `6c979a985`), performance (ERNDL-1382: `235217b6e`, `b4212209f`, `ff1c75f91`, `00c015011`), `subscribeCommit` (ERNDL-1389: `f316e1743`, `a704a2b9c`), cache `where` filters (ERNDL-1390: `7a827519d`, `06af22b3f`, `cf2f32596`), `CachedRead.rows()` (ERNDL-1395: `ec9b8bff2`), and `b05dec168` (`FileSystemSyncRemote` never creates its root). No commit touches `context`, `json` or `delta`. **+14 (2026-12-03)** — `5162b0105` (`sync/client.ts`: a sync reads each batch once and commits few large batches at a time). `23eb8c551`: `self.ordered(over, attach)` over a writable input lets go of the attachment at each new value (`host/ordered-{list,source,window}.ts`, `attempt.ts`, `staging.ts`, `list-requests.ts`, `telemetry.ts`). The paged-read planner: `c1656ebbc` + `9351e21e7` (`rows()` pages by at least the values its condition's lists bind; one `pagedRows` generator; `documents/transaction.ts`, `store/{expression,table-handle}.ts`), `f197fbb80` (a paged read seeks to its cursor within a fixed key, `store/read-plan.ts`), `23261054f`, `86c59eff3`, `440fdbe75`, `e1601e525`, `0d934e2e8` (every `inArray` list of a condition in one materialized CTE per term, a bounds layout of its own, `store/{read-plan,sql}.ts`; `updateWhere`/`deleteWhere` take a list's text). `d9babc2a7`: `schemaFingerprint(schema, name)` exported from `contracts` (`efee093b0` routes documents through it, no behaviour change). `62d574435`, `ba5f5d81d`, `5a01b6fe9`: `self.list` without options reads a list whole and forgets the kept end at its declaration (`host/list*.ts`, `read-declarations.ts`, `store/window.ts`). Oracles: the touched `test/{host,store,sync,contracts,documents}/**` suites. **+13 (2026-12-04)** — ERNDL-1477, answers past the flow-control window (`remote/{hold,provider,relay,path}.ts`; protocol wording in `link/{binary,message,text}.ts`, `data/errors.ts`): `02f9182fa` (answers go past the window, pushes stay under it), `80e2c27b9`, `2989e8809` (a relay's re-hold carries `hold.rebind` and binds as a push), `2f9d20022`, `710b620fb`, `31a35848c` (cut back to a hold's first bound past the window), `9aff148de`, `b05a9f77d`, `a0639c6ad`, `626ffde74`, `1f8a15029` (`Path.releasedOn`; only a bound from the link a relayed hold is held on spends its answer); `acac57ef8` (ERNDL-1269: an archive or batch with a bool index column imports, `store/{applier,table}.ts`); `4c2d8283a` (ERNDL-1476: a hold declares the followed members its holder reads — `host.hold`/`host.get` `{ follow }`, `HoldOptions`, `FollowedName<C>`, `followMembers`, new `state/first-outcomes.ts`; `contracts`, `host/{attempt,host,member-demand,object,reference}.ts`, `remote/{hold,remote-object}.ts`). None touches `context`, `json` or `delta`. Oracles: `test/remote/{hold,provider,relay,path}.test.ts`, `test/host/{route-admission,member-demand,reference}.test.ts`, `test/store/{applier,apply-batch,import}.test.ts`, `test/state/first-outcomes.test.ts`. **+11 (2026-12-06)** — ERNDL-1536, a reference that goes away keeps its last state for sync reads: `fe90260c2` (`host/{object,reference,reference-source}.ts`, `remote/{hold,remote-object}.ts`, `surfaces/live.ts`), review rounds `2cbaf7485`, `b0b6a329c` (`host/reference-keys.ts`), `ba622faea` (`host/members.ts`), `a09771b52`, `b9718f7b9` (the not-granted failure kept at a reference's end keeps no host); their `react/stores.ts` hunks are E1. ERNDL-1537, brands (types only, no runtime change; they shape the Go API when the base lands): `c786e1a08` (`Brand<B, N>`, `str<T>()`/`int<T>()`/`num<T>()`, `StringSchema<T>`…), `233043352` (a brand takes a default; `replacePrefix<T>`), `c8ae964c0` (`T` any string or number subtype), `bef483b5c` (a key keeps each key column's type, `ValueOf`; `NoInfer` in `eq`…`inArray`). ERNDL-1539: `ca70713ed` (a restricted name is `[a-z0-9@/._-]`, `~` dropped from `contracts/names.ts`' `NAME` and its error text). None touches `context`, `json` or `delta`. Oracles: `test/host/{reference,reference-source,admission,adapted,object,host}.test.ts`, `test/remote/remote-object.test.ts`, `test/contracts/{schema,host-kind}.test.ts`, `test/store/{expression,table}.test.ts`, example `101-branded-ids.ts`. **+9 (2026-12-07)** — ERNDL-1542, a plugin is a folder of a repository: `cdce7438e` (discovery by repositories — one plugin with its facets at the top or in `src/`, or `chord.plugins` folders — named by the folder path; dependencies from the nearest `package.json`, installed once per install top; builds copy any root file and check bare imports against the importing package), `f5d9f59c3` (a repository linked into the root counts as the root's; plain plugin names in `host/{host,staging}.ts`), `9b8331983` (an unreadable `package.json` reports its root and takes none of its folders; one rule for whether a `package.json` lists plugins; globs follow in-repository links), `08f398c39` (install marks compare installed bytes; an install rebuilds every facet that bundled the package), `378df9732`, `fee403629` (links a resolution or relative import walked are build inputs; workspace membership by npm's rule, ported from `@npmcli/map-workspaces`), `d0a9e394d` (the walked path is the one the resolution selected). ERNDL-1548: `1f285c9fd`, `b50f78115` (a facet is bound to its plugin's directory: the same script from another directory is evaluated again and shipped to workers; `node/workers/{control,main,runs,workers}.ts`, `node/plugins/runtime.ts`; `surfaces/**` and `node/surfaces/published.ts` hunks E1). The esbuild/`vm` halves have no meaning in Go. None touches `context`, `json` or `delta`. Oracles: `test/node/plugins/{discover,install,build,plugins,testing}.test.ts`, `test/surfaces/client.test.ts`, example `102-plugin-layout.ts`. **+4 (2026-12-09)** — `4e761f8a8` (`data/plain-json.ts`: `sameJson` compares any depth, past 256 levels by a pending-pairs list), `e10c475fd` + `7f0f9e7e5` (ERNDL-1588: one `inside()`/`within()` rule in `node/plugins/{discover,evaluate,watcher,build}.ts` — a name starting with `..` lies inside, a directory is itself by relative path, trailing separator and Windows case included; the `build-memo.ts` hunk is E1), `64dec65b9` (`node/workers/{lock,workers,child}.ts`: process locks on macOS/BSD are an exclusive flock on a directory per name, `clearStaleLock` removed, `processLockState` added; precedent `7aed50ae8`). None touches `context`, `json` or `delta`. Oracles: `test/data/plain-json.test.ts`, `test/node/plugins/{discover,evaluate,win32-paths}.test.ts`, example `80-process-locks.ts`. **+17 (2026-12-12, ERNDL-1721/1725/1726)** — spared and committed calls: `bc7d94015`, `9652b99d2` (incl. `context/abort-origin.ts`'s `abortFrom` keeping the first cause — not `context.go`: not exported from `context/index.ts`), `47012b0c6`, `ba653fa54`, `c506b0722` (new `host/call-chain.ts`), `57a120a93`, `2b1cabf79`; reload fates and teardown ownership: `b991eb056`, `d584e76fe`, `8ea096f72`, `6d802950d`, `c424e1318`; post-commit containment with a new `reload_step_failed` onError kind: `f2495266c`, `e5d3eea20`, `4559c04c5`; shape-only refactors `e7b841167`, `f1f32d69f` (`Retirement` tagged state). None touches `context/index.ts`, `json` or `delta`; the `apps` test half is E1. Oracles: `test/host/**`, `test/context/abort-origin.test.ts`. **+1 (2026-12-13)** — `ee47047a6` (ERNDL-1745): the root exports `uuidv7` (`host/index.ts` re-exports `host/uuid.ts`) for apps' own ids; oracle `test/host/uuid.test.ts`. Not `context`/`json`/`delta`. **+12 (2026-12-14)** — `ef5182760` + `34d973740`: a call reads the origin its link was admitted from (`ctx.admittedOrigin`; `host/ctx.ts`, `host/host.ts`, `node/http/{http,upgrades}.ts`, `remote/{host-link,provider}.ts`; `AcceptOptions` exported). ERNDL-1797 watch first failure (BREAKING upstream): `e28c08745` (`watch()` waits through a failure before the first value instead of rejecting), `f84030883` (waits wake on a failure gaining a last value), `39d54a051` (a waiting watch rechecks only on a last value gained or a move onto an ended chain) — `state/{watchable,derive,framed,internal}.ts`, `watch.ts`, `host/{follow,reference,reference-source,list,ordered-list,list-lifecycle,routines}.ts`, `documents/**`, `jobs/running.ts`, `remote/replica.ts`, `store/live-query.ts` (the `react/stores.ts` hunks are E1). ERNDL-1786 workers: `3fa33e0db` (a running worker that closed its own link and exited 0 is a lost link, not a crash), `c0cd79a21` (a second lost link within a minute fails the address also when its last holder left in between) — `node/workers/workers.ts`. `d84a9b8f1` (Chord's own random ids are UUIDv7: `node/app/{app,files-index,worker}.ts`, `telemetry-sqlite/index.ts`). `493a59c7c` (restore tells backups apart by when each last backed up: `sync/{filesystem,remote}.ts`). `89555e095` (`followedNames(contract)`: `contracts/contract.ts`). `970404c7a` (`host.usableRegistry`, a synchronous registry read: `host/host.ts`, `registries/{internal,value}.ts`; its consumers `59905912b` in `react/hooks.ts`/`tui/scope.ts` are E1). `f6d014849` (ssh runs in batch mode for plugin installs: `node/plugins/install.ts`). None touches `context/index.ts`, `json` or `delta`. **+12 (2026-12-15)** — `87b058778` (`node/http/request.ts` `HttpRequest.framer`, named in a route's CSP `frame-ancestors`). ERNDL-1851 `OnRoutine` (`host/routines.ts`; oracle `test/host/routines.test.ts`): `e67d8f6f7`, `9362692b1`, `c7e2518d9`. ERNDL-1781 Chord's file watcher, new `node/files/**` (`FileWatcher`, scan, snapshot, targets, content-reads): `dd88f1add`; the plugins' marks on it (`node/plugins/{watcher,base-records,package-records,running-records,discover,plugins}.ts`; `fingerprints.ts`/`content-reads.ts` deleted; the esbuild input-recording half of `build.ts` has no Go meaning, 2026-09-03 point 5): `9f793c039`; fixes `bf56d39fa`, `b30dfb800`, `930a0eb9d`, `64c865649`, `d13d31d24`, `fa3db3883` (a tree scanned once at start, partial rescans, `node_modules`/`.git` in no listing, a plugin's `test/` folder skipped, never in a folder view, watched with a rebuild once a build reads it). `FacetCache` (`d39e5b3b4`, `13081ce3b`, `c46c21017`, `9c4e887f9`, `e5297b7ee`) and the scoped-CSS source-map hunks (`0befdc140`, `2e16e99ad`) are esbuild-only, n/a under point 5. **+24 (2026-12-16)** — staging named queries (ERNDL-1854: `870a1c666`, `a2e8dfc13`, `d4eaeec5c`: staging lists over a named query of a reference whose contract has ordered or followed members; readers take only a named query the object or reference declares); hot swap (`539be0d81`, `aba603099`, `f82ce61f0`: a shared remote object keeps no consumer's contract, a failure keeps its stack as text, a private retry is placed before it holds; test `bd0fc6546`); ERNDL-1842 (`66510df74`, `710156968`: a thrown value no string conversion reads is named by its type in `PluginError`; `crossed` never throws — a revoked proxy or a ChordError with throwing getters crosses by its safe message, code and reason only when they read as strings); `1a4b97e77` (the file watcher exported as `./files`); `fetchPlugin` (ERNDL-1737: `b7486cdc4`, `ae1df06d9`, `6d3fd2426`, `9cdf411ff`: installPlugin's fetch alone, claims its folder first and removes only that, an npm package bounded by its archive's decompressed bytes, output kept as a 64 KiB byte tail, install commands in a process group killed and awaited on abort, taskkill on Windows); plugin selection (ERNDL-1839: `2efd935ef`, `81977cd8c` (their `env/docs/paths.md` sentences are mirrored), `23c7f8457`, `c0bb86326`, `79ab42de6`, `5fdb5e2a5`, `97c1d9fb2`, `9c2a69bb1`, `62226a0c0`, `03c8f64ac`, `4907ec67d`: `PluginRoot.only`, the app chooses which discovered plugins load with `required` per plugin, roots in a stack where a Pi's own plugins shadow shared ones, Windows case-insensitive nesting). `BuildMemo` (`0359e8f7c`, `85474425c`, `eef3268ef`, `1911c1c79`, `f5632dc58`) is esbuild-only, n/a under point 5 (`node/surfaces/**` is E1). **+16 (2026-12-17)** — plugin selection (ERNDL-1839): `0f3a727cc` (`applyOnly`, a scoped apply: only the plugins a predicate takes are built or removed), `ef5a6ff8b`, `01601b9ec` (its review rounds: a facet a made kind holds but the plugin lost is dirty; what a host reports it took, a load took or a throwing step was given counts as running); `3ecb8d076` (`contracts/evolve.ts`: the member editor's `addMembers`); `38138d8ab` (`fetchPlugin` refuses an npm package over `maxUnpackedBytes` with `FetchRefused` reason `unpacked_too_large`, `max`) and `3bb36e890` (its bound on Node 22, a Node quirk with no Go delta); hot swap: `41144fbd4` (registries drop what a reload retired; a lost value is told once), `f89b67a7d` (retire by what each kept value was derived from), `a5ab954e6` (a stop or abort between a source's end and the last notification cancels it), `efa9d9ffe` (types only), `8bcd2b2d8`, `0b2fd5d8d`, `90b459bfd`, `29aa64a3f`, `ebdcf7f3c`, `209d9ddfa` (kept errors and failures are inert copies keeping no retired code: new `data/kept.ts`, `host/creator-context.ts`). Their `react`/`surfaces`/`web`/`tui` hunks are E1. **n/a (2026-12-18)** — `cd9984848`, `c5e039daf` (`HostExports`/`HostResolution`, the `chord-host` stub namespace, the `hostExports` options and `FacetCache` key) are esbuild-only, n/a under point 5, as `BuildMemo`; `df3e47977` docs. **+2 (2026-12-19)** — `e4910a164`: `contracts/{snapshot,declare}.ts` — a `Snapshot` keeps the app's schema object uncopied and walks it at its first read (`Unread`), so a schema outside the vocabulary throws at first read (each read), not at declaration; `keyedSnapshot` reads through getters. Oracles: `test/contracts/{snapshot,declare,evolve}.test.ts`. `c755dbce8`: `contracts/{contract,fingerprint,snapshot}.ts` — a version's `fingerprint` is computed at first read (`versionNormal`), one snapshot per schema object and rule (WeakMap memo), `hash64` loops by index. Oracles: `test/contracts/{fingerprint,snapshot}.test.ts`. Neither touches `context`, `json` or `delta`. Not carried: `5c82498ad`, `6ba493e2f` (esbuild-only, Ruling 2026-09-03 point 5), `37a6f6e5a` (V8 `cachedData` code cache, no meaning in Go), `a16e8fd80` (`node/surfaces`, E1). **+1 (2026-12-22)** — `2f3ce5455e`'s chord half: `store/schema.ts` adds the empty migration `{ version: 4, statements: [] }`, a marker that a store was converted to a clean history (Pi Roam's `pi-roam migrate`), so code at schema version 3 refuses it rather than migrating it again. Its `apps/roam` half is E1. **+4 (2026-12-23)** — `fad635d293`: `plugins.installed(name)` accepts an install made outside Chord (clears the install mark of every sharer of the install top, dirties those plugins and the facets bundled from it; `installDependencies` is npm plus the same crediting). `a52ffff2f5`: `installed(name)` becomes `acceptInstall(accept, ctx)`: one discovery, `accept(top, sharers, ctx)` per install top judged on the bytes that discovery read, crediting shared with `installDependencies`, one verify (`node/plugins/{plugins,package-records,watcher,index}.ts`). `d4ea8bf0cb`: `acceptInstall` awaits each judge with `awaitWithContext` against the caller's and the component's signal; no judge starts after an abort, tops already credited stay credited; `packageHashOf(own, top)` and `buildFailure(built)` exported (`discover.ts`, `runtime.ts`). Oracles: `test/node/plugins/{plugins,discover,runtime}.test.ts`. Not carried: `47d23946e1` (`contracts/params.ts` builds its refusal `Error` only when it throws: JS stack cost, same message, Ruling 2026-09-03 point 5). **+4 (2026-12-25)** — `66ed57a164` (BREAKING upstream) **removes scope from this row**: the app kit (`node/app/**`, exports `./app` and `./app/files`) and the workers component (`createWorkers`, `workerMain`: `node/workers/{base,child,control,main,process,workers}.ts`, export `./workers/child`) are deleted, so every `node/app/**` and `node/workers/{base,child,main,process,workers}.ts` hunk listed above is void (mirror ruling 2026-09-03). What stays of them: `node/workers/{lock,runs,crossed}.ts` (`crossed.ts` is the error and reload-report half of `control.ts`), exported as `./workers` for an app's own runner, and `flushDir`, now `node/files/flush-dir.ts`, exported from `./files`. Its `surfaces`/`web`/`tui`/`react`/`node/{surfaces,tui}` hunks are E1. `f238dfd40d`: `samePrincipal` deleted from `data/{internal,principal}.ts` (only the kit called it); the rest is comments and docs. `8054b532a4`'s `state/{internal,watchable}.ts` half: `openWhenValued` reads a context value `FIRST_FAILURE` and, once, in a microtask after the waiter saw a failure with no last value, calls it unless the watch was aborted, the source ended or it has a value by then; a throwing callback is reported as a listener's error; its `react/stores.ts` half (`subscribe(changed, onFirstFailure?)`), the only setter of that value, is E1. `882d0f10e2`: `node/plugins/{running-records,watcher}.ts` — a facet whose copied file lies in a directory first listed while the build ran (`directoriesOf`, now exported) is built again at once (`built` answers `"again"`) instead of being marked dirty until the next apply. Oracles: `test/node/react.test.ts*`, `test/node/plugins/**` at `0f7525ae67`. **+3 (2026-12-26)** — `a0eacfd174`: `Host.updatePrincipal(update, context)`: asked for the principal of every open child and route link; every answer is checked first (another kind or principal key throws `invalid/args`, nothing updated), then calls that start later see the new principal, and relayed holds are told by a new link message `principal` (`holds`, `principal`, optional `origin`; text tag `A`, last in the binary `KINDS`), honoured from the parent only; presence entries are replaced in place; `PROTOCOL_VERSION` 5 → 6; `telemetry-ingest/facet.ts` reads `ctx.principal`. `008166a98b`: it compares keys with `principalKeyOf`. `e85bdbe11f`: `node/plugins/discover.ts` `PathOwners` walks stop at a `node_modules` folder, so a plugin installed in another's dependencies lies inside none. Oracles: `test/host/host-principal-update.test.ts`, `test/link/message.test.ts`, `test/node/plugins/discover.test.ts`, `test/telemetry-ingest/facet.test.ts`. None touches `context`, `json` or `delta`. **+2 (2027-01-02)** — `72b4904b19`: `HttpOptions.mirror` (`Mirror{prefix, covers}`, exported; new `node/http/mirror.ts`, `node/http/{http,index}.ts`): paths whose first segment, compared as sent, is in `covers` (`""`: the root alone) also answer under `prefix`, taken off once before admission for requests and upgrades; an absolute-path or same-origin redirect to a covered path answers under it, a relative one is left as is. `807b598fd6`'s `host/host.ts` half: `contract_mismatch` at the served version number says `<name> v<n> was changed without a new version: what asks has another definition of it`. Its `node/plugins/{build,index}.ts` half (`ApiFiles.releaseOf`, `ApiRelease`, `PackageManifest`, `BuiltFacet.release`) is esbuild-only, n/a under Ruling 2026-09-03 point 5. Oracles: `test/node/http/mirror.test.ts`, `test/remote/provider.test.ts`. None touches `context`, `json` or `delta`. |
| 28 | ~~**pi-schema**~~ — `packages/schema` (`@earendil-works/pi-schema`: JSON Schema drafts 2020-12 and 7 compiled once into plain closures, no eval; `compile(schema, options)` → `Validator{check, errors}` with JSON Pointer error paths; the builders `str`/`int`/`num`/`bool`/`obj`/`opt`/`arr`/`map`/`tuple`/`union`/`oneOf`/`lit`/`nullable`/`nul`/`bytes`/`unknown` returning plain JSON Schema; the optional `./formats` entry adapted from TypeBox) | 3,702 LOC / 39 files of `src` at `2c8d1feb1` (the formats ~1,300 of it) | not yet sized | **CLOSED 2026-11-02** — the base port SHIPPED with the switch that needed it (`6536f8012`): package `schema` (validator, explainer, coercion, resolver, builders; `Compile`/`Validator.Check`/`Errors`/`Coerce`/`Parse`, `Decode`, `Object`) and `schema/formats` (the 21 format checks, `All()`), both at `6536f8012`; `ai.ValidateToolArguments` runs on them. Their divergences are in "Divergences" → `### schema`. Its queued deltas `fab2c5353` and `8ffea8a1b` are inside that base. From here `packages/schema` triages as ordinary `port`. History: **OPENED 2026-11-01** (`fab2c5353`, `8ffea8a1b`). A new published package, root-exported, no runtime dependencies, so no exclusion test fires and no consult is owed (hand-rolled Go, like the rest of `ai`). Nothing upstream consumes it yet at `2c8d1feb1`. **Why it matters:** the schema-switch decision recorded in `packages/chord/docs/next/decisions.md` at `2c8d1feb1` (owner, 2026-10-31) removes TypeBox from pi-ai, pi-agent-core, Chord and Durable; pi-ai will then validate and coerce **every** tool's arguments through `compile(schema, {coerce: true})`'s `coerce`/`parse` (the superset of TypeBox's `Value.Convert` rules and pi-ai's own, TypeBox's first on conflict), with **pi-schema's own error texts**, and still check `format` on tool arguments. The Go home for that is `ai/schema.go` + `ai/validation.go` (`ValidateToolArguments`, `Schema.Coerce`), whose error text is model-visible — so when the switch lands upstream it is an ordinary `port` against those files (golden: the validation error strings), and this row supplies the validator it needs. The `Static`/`StaticObject` type inference is E3. Oracle to start from: `packages/schema/test/{validator,builders,shared,conformance}.test.ts` and the vendored JSON-Schema-Test-Suite (2,222/2,223 core tests pass upstream). | — |
| 29 | **`pi-env agent`** — `packages/env/daemon/src/agent/**` (Rust, ~5,000 LOC at `492bd42e5`): `pi-env agent\|install\|enroll\|status\|uninstall`, a Radius relay host that enrolls the machine with Radius (OAuth code redemption, `server_id_claimed`/`server_id_mismatch` re-enrollment), installs a user service (launchd, systemd user unit), serves pi-env sessions over relayed channels and HTTP/WebSocket port forwards (the `forwards`/`forwardSet`/`forwardRemove` operations and the `forwards` hello feature, agent sessions only), with handshake timeouts and forward hardening; `docs/agent.md`, `docs/protocol.md`'s forward operations | ~5,000 LOC Rust + 1,700 LOC of TS tests and fixtures | ~4 + consult | **OPENED 2026-12-03** (triage of `492bd42e5`). IN: the daemon is ported whole (2026-10-19), and no exclusion fires. Its client half (`Connection`'s transport option, `runDaemon`) SHIPPED the same day. **CONSULT (dependency shape):** upstream added `rustls` + `webpki-roots` (TLS), `tungstenite` (WebSocket client, handshake only), `httparse` and `ring` to the daemon. Go's standard library covers TLS, HTTP parsing and the crypto, but `env/internal/policy` holds the daemon graph to `x/sys` + `fsnotify`, so the WebSocket client is the open question: hand-roll the RFC 6455 subset in `env/daemon`, or admit a module (the root's pre-decided `github.com/coder/websocket`, row 10) to the daemon graph. Also: `webpki-roots` pins Mozilla's roots where Go reads the system pool (Android included). The daemon's `serve` path is unchanged by the commit (`run_session` is a refactor; `serve`'s silent-client exit and hello features are as before). Oracles: `test/agent.test.ts`, `agent-launchd.test.ts`, `fixtures/agent-{relay,ws,bridge}.ts`. | `492bd42e5`'s daemon half; **+1 (2026-12-04)** — `8187fa63d`: the agent's TLS to Radius offers the hybrid post-quantum group X25519MLKEM768 first, then X25519, with P-384 leading the classical groups (rustls moves from `ring` to `aws-lc-rs`, vendored via `daemon/.cargo/config.toml`; `agent/net.rs`, `docs/agent.md`). For the consult: Go's `crypto/tls` offers X25519MLKEM768 by default since Go 1.24, so the Go port needs no dependency for it — only the curve preference order to match. Not in the 1.8.0 npm build (lands after `867444aa6`). **+1 (2026-12-11)** — `0a8915c92`'s daemon half: `paths.rs` (Platform/dirs/ignored_variables, 3 unit tests and the shared fixture, already in `env/testdata/paths`), `pi-env paths [--state DIR] [--json]`, the split data/state `State` with the `~/.pi/env` fallback, `status.dataDir`, `agent_args`, the XDG warnings on stderr and in the agent's log, `docs/agent.md` "Files". The client half shipped (`5afd563`). **+2 riders (2026-12-16)** — `83fac8734`'s `agent/{http,net,proxy,ws}.rs` hunks: the agent now uses the shared `crate::http1`/`crate::net` (row 31's), and the agent session's `hello.exe` names `<data>/bin/pi-env` (`docs/agent.md`); land row 31 first and reuse its Go `http1`/`net`. `f17e7e2d9`: `scaled()` reads `PI_ENV_AGENT_TIME_SCALE` once (positive float, default 1) and scales `RETRY_INITIAL`, `RETRY_MAX`, `HEARTBEAT_TICK`, `LOCAL_TIMEOUT` and the WebSocket `CLOSE_WAIT`; `test/agent.test.ts` runs at 0.1. **Rider (2026-12-17)** — `7deb7dc73`'s `paths.rs` and `docs/agent.md` hunks: the agent's folders below the family folders are lower case (`env`, `tools`; Windows `Pi\logs`); the client half shipped (`7a9388f`). **+2 (2026-12-19)** — `0d44b97f0`'s daemon half (`agent/{mod,oauth,service,state}.rs`, `main.rs`): `install --managed-by NAME` records `managedBy` and the installed `version` in `agent.json`; `--force` always replaces the binary, otherwise install never downgrades and a no-op install neither stops nor restarts the service, its last line adding `changed` and `binary` (`replaced`/`kept`); `status` reports `managedBy`, `version`, `principalId`; `uninstall` first revokes the grant (`POST /v1/oauth/revoke`, output `unregistered`), with `--keep-registration` and `--force`; running with no command also prints `agent::USAGE`. Oracles: `test/agent.test.ts`, `test/fixtures/agent-relay.ts`; doc `docs/agent.md`. `19cad589b`'s `agent/mod.rs` hunk: `newer()`/`ordered()` sort a CI build `X-build.<YYYYMMDDhhmm>` after release X and the later build first (Rust test `orders_ci_builds_after_their_release_and_by_their_time`); its `build.rs` `PI_ENV_BUILD` hunk is E1 packaging (only `env-daemons.yml` sets it, for `apps/p4`; the npm daemon's version is unchanged). **+1 (2026-12-23)** — `683a4bd738`: on macOS, `pi-env install`'s LaunchAgent starts `<app>.app/Contents/MacOS/<name> --pi-env-agent <pi-env> <agent args>` instead of pi-env itself when the first of `~/Applications` then `/Applications` × `["Pi Roam", "Pi Roam Dev"]` has an `Info.plist` whose `plutil -extract PiEnvAgent raw` is `true` and whose executable is a file; otherwise pi-env as before. macOS privacy (TCC) then attributes the agent to the app. Oracles: `service.rs` `finds_the_app_that_runs_the_agent`, `test/agent-launchd.test.ts`; doc `docs/agent.md`. **+1 (2026-12-28)** — `4595411f84`: see row 31; the agent's connections (`agent/net.rs`, `agent/proxy.rs`) go through the same `connect_any`. **+1 (2026-12-30)** — `ed3cf65fb4` (`agent/{relay,ws}.rs`, `docs/agent.md` "Relay host"): reconnects go through `Backoff`, 1 s doubling to 30 s, or to 5 min while refused with 409 (another agent holds the server ID, as every copy of an enrolled machine's image does); at least a refusal's `Retry-After` (trimmed ASCII digits only, a date is ignored, saturating, at most 1 h; it does not feed the doubling); each wait up to a quarter longer at random; the backoff starts over only after a connection that lasted 60 s (was: on every connect). `scaled()` now applies to the whole wait and to the 60 s, not to `RETRY_INITIAL`/`RETRY_MAX`. The status and log text for a 409 is `OCCUPIED_TEXT` + ` (409: <body>)`, for a 1012 replacement `OCCUPIED_TEXT` alone (add the copy as a new machine). Oracles: the four `Backoff` tests in `relay.rs`, `ws.rs` `reads_retry_after_saturating_at_any_length`, `test/agent.test.ts` "the copy's cure". **+1 (2026-12-31)** — `58ac65df24` (`agent/service.rs`, `docs/agent.md` "Services"): what the agent runs no longer inherits background priority. The LaunchAgent plist gains `ProcessType` `Interactive`, last in the dict after `ThrottleInterval`; the Windows task XML gains `<Priority>4</Priority>` between `ExecutionTimeLimit` and `RestartOnFailure` (a task without it runs at 7). An installed agent gets it when an update replaces the binary and rewrites the service; the systemd unit is unchanged. Oracles: `service.rs` `the_launch_agent_runs_the_arguments_as_interactive_work` and `the_task_runs_the_command_at_normal_priority`, `test/agent-launchd.test.ts` "an update rewrites a LaunchAgent from before ProcessType". |
| 30 | **Google AI Ultra plan — the `google-interactions` api** — `api/google-interactions.ts` (466), `api/google-interactions-errors.ts` (184), `.lazy.ts`, compat's `BUILTIN_APIS` entry, `GoogleInteractionsOptions{toolChoice, thinkingLevel}` in `ApiOptionsMap`, `providers/google-ai-ultra.ts` (`googleAiUltraProvider(client)`, deliberately NOT in `builtinProviders()`: each app registers its own Google client), `core/client-identity.ts`'s `PI_GOOGLE_AI_ULTRA_CLIENT` and `core/model-runtime.ts`'s registration of the provider with it | ~700 LOC src at `e456b5e5d` | ~1.5 | **OPENED 2026-12-10** (triage of `e456b5e5d`). IN, no exclusion fires, no Go home. Mirrors row 10 (the Codex adapter) against row 1 (its flow): the provider's auth is OAuth only, and `/interactions:createPerUserQuota` needs the `generative-language.peruserquota` scope only row 1's Google AI Ultra sign-in grants, so it is **blocked on row 1** for real use. `@google/genai` is `import type` only: no E2 consult. Behaviour: stateless (`store: false`), the whole conversation as typed steps, SSE `step.start`/`delta`/`stop` closed by `interaction.completed` ("Google stream ended before interaction.completed"), identity headers plus `accept: text/event-stream`, retry through `ai/providers/retry.go`, the header-only `timeoutMs` ("Google response headers timed out after Nms"), `classifyGoogleInteractionsError` deciding final vs retryable (its three provider-limit texts are already in `ai/retry_classify.go`), `onResponse`/`onPayload`/`onProviderStreamEvent`. Request body is a golden surface. Oracles: `google-interactions.test.ts`, `-errors.test.ts`, `-replay.test.ts`. Shipped ahead: the `google-interactions` api constant, the catalog's 4 `google-ai-ultra` models (1.9.0 regen; `BuiltinModels` skips the provider as pi's `builtinProviders()` does, compat lists it), its `defaultModelPerProvider` entry, the retry patterns. **Known gap until this lands:** pi's `ModelRuntime` lists `google-ai-ultra`; the port's coding Models does not. | — **Rider (2026-12-19)** — `a2f9e2d7d`: Gemini Helium joins the plan and becomes its default model (`defaultModelPerProvider["google-ai-ultra"]`, held for the next regen on the catalog checklist); no `api/google-interactions*.ts` change. — **+1 (2026-12-22)** — `d9f5a45b39`'s `api/google-interactions-errors.ts` hunk: `SIGN_IN_AGAIN` is "Please sign in again." (was "Run /login to sign in again."), so the 401/403 messages end with it; `core/client-identity.ts` changes a doc comment only (`PI_GOOGLE_AI_ULTRA_CLIENT`). The 2026-12-19 rider's held default landed with the 1.11.0 regen (`b485ed6`: `google-ai-ultra` → `gemini-helium`). |
| 31 | **`pi-env http`** — `packages/env/daemon/src/{http/**,http1.rs,net.rs,link.rs}` (a second mode of the daemon binary: HTTP/1.1 requests from the machine over the existing link), `main.rs`'s `hello.exe` (every mode) and `http` mode, the client's `src/http.ts` (`openHttp`, `connectionFetch`) and `RemoteInfo.exe` | ~1,600 Rust LOC new (+~400 moved out of the agent) and ~400 TS at `83fac8734`; Go estimate ~2,300 LOC plus ~1,300 of tests | ~3 + consult | **OPENED 2026-12-16** (triage of `83fac8734`, `f8267c8ee`). IN: pi-env is ported whole (2026-10-19), no exclusion fires, and the Go base does not exist (`env/daemon` links no `net`, D108). **CONSULT (dependency shape, answer with row 29's):** the Rust side reads the platform root store (`rustls-native-certs`) and falls back to Mozilla's roots (`webpki-roots`) only when the store is empty. Go's `crypto/tls`/`x509.SystemCertPool` covers the store; the fallback in Go is `golang.org/x/crypto/x509roots/fallback`, outside the daemon allowlist (`x/sys` + `fsnotify`, `env/internal/policy`). Options: admit that module, embed a generated root bundle (no dependency), or drop the fallback (requests fail in a minimal container). Smaller divergences to settle with it: Go's cgo-free resolver on Android (no `/etc/resolv.conf`; Rust goes through bionic's `getaddrinfo`); `SSL_CERT_FILE` ignored by Go on macOS; key-exchange group order (Rust: X25519MLKEM768, P-384, X25519, P-256); every embedded daemon grows by `net` + `crypto/tls` (D102's 11.1 MB). **Contents:** `pi-env http --token <hex>` started through `process` with `inheritEnv`, reusing serve's link (`link.rs`: sync line, frames, cancel, 5 s ping, 30 s silence exit); operations `hello` (`features: ["http"]`), `http {method, url, headers:[[n,v]...], timeoutMs?}` (body as payload; events `{kind:"head", status, headers}` once (case kept, repeats apart, 1xx but 101 skipped) and `{kind:"body"}` ≤ 256 KiB; result `{}`), `httpCredit {target, bytes}` (`EBADF "no such request"`, `EINVAL "httpCredit needs target and bytes"`), anything else `EINVAL "unknown operation <op>"`; cancel → `aborted`. Constants: 64 requests (later ones wait, the wait not timed), 5 s sweep, 1 MiB credit window polled every 100 ms, body events wait while > 4 MiB of link output is unsent, 30 s head deadline, 30 s idle (or Keep-Alive timeout − 1 s), 64 idle connections, 64 KiB read buffer/head, 256 headers, 8 KiB chunk/trailer line. Errors in Node codes (`ENOTFOUND`, `ECONNREFUSED`, `ECONNRESET`, `ETIMEDOUT "the response head did not arrive in time"`, `EPROTO`, `ERR_TLS_CERT_ALTNAME_INVALID`, `UNABLE_TO_VERIFY_LEAF_SIGNATURE`, `EINVAL "invalid URL: <why>"` (credentials refused, URLs and proxies never echoed), `EINVAL "timeoutMs is out of range"`, a mismatched `Content-Length` or any `Transfer-Encoding`, `EAGAIN`). Adds `Host` and `Content-Length` (body or POST/PUT/PATCH), no `Accept-Encoding`, no redirects. Proxies: loopback direct; `https_proxy`/`http_proxy` lower then upper case, empty = unset, no `ALL_PROXY`; `no_proxy` with `*`, suffixes, IPs, CIDRs; `http://` proxies only (CONNECT for https, absolute form for http, `Proxy-Authorization: Basic`, default port 1080). Idle reuse peeks first; connect on its own thread, a stopped connect tries no further address; TLS ALPN `http/1.1`. Hand-roll HTTP/1.1 parsing (header case and order kept; `net/http`/`textproto` canonicalize). Client: `openHttp` is `not_supported` without `exe` or `process`; after the program ends requests fail `RemoteError{code:"unknown", message:"pi-env http ended", lost:true}`; `connectionFetch` reopens after an end or a lost request, never resends, `"Closed"` after close; Node redirect rules (20 max; 301/302 after POST and 303 → GET; cross-origin drops `authorization`, `proxy-authorization`, `cookie`, `host`; `redirect: "error"` → `TypeError "fetch failed"`); a status outside 200–599 is `EPROTO "The server answered with status N"`; body limit 16 MiB − 64 KiB; grant step a quarter window; a response dropped unread is cancelled once collected (`f8267c8ee`; Go form: `runtime.AddCleanup`, nothing the request holds may keep the response reachable). Go shape: an `http.RoundTripper` doing its own redirects. Golden: `hello` gains `exe` (normalize it in `TestOracle` until the next release's recapture); the wire tests cover `http`/`httpCredit`. Oracles: `daemon/src/http/tests.rs` (21), the unit tests in `url.rs`, `proxy.rs`, `http1.rs` (certificates in `http/testdata/*.der`), `test/http.test.ts`. | **+2 (2026-12-16)** — `83fac8734` (the base), `f8267c8ee` (a dropped response is collected and cancelled on Node 22 and 24 too). **+1 half (2026-12-18)** — `2fdc24792`'s `docs/http.md` half: the client is named Pi Roam instead of p4; it lands with the row's doc. **+1 (2026-12-28)** — `4595411f84`: `net.rs` `connect_any` waits on Windows (`settle`, 1 s at most, 1 ms steps) until a duplicate of the new socket has a peer address: one made right after a connect with a timeout counts as not connected for good, so its `shutdown` failed and a cancelled or timed-out request kept its connection and its place among the 64. The Go requirement is the outcome (a cancel closes the connection at once); a design that closes the `net.Conn` itself, not a duplicate, may need no wait. Oracle: `net.rs` `a_duplicate_of_a_new_connection_shuts_it_down`. |
| 32 | **pi-env Windows terminals** — `packages/env/daemon/src/pty/{windows,conpty}.rs`, `kept/windows.rs`, `sys/windows.rs`'s console and detached spawns, `build.rs`'s console-host download (from `4414d73c2`, `9123df765`) | ~1,500 Rust LOC at `9123df765` | ~1.5 | **OPENED 2026-12-17, CONSULT.** Upstream's Windows daemon runs `pty` in a pseudo-console of Microsoft's console host, not the system's `conhost.exe` (which re-renders output: clears the screen, sets its title, rewrites links, breaks long lines): `build.rs` downloads the NuGet package `Microsoft.Windows.Console.ConPTY` 1.25.261109001 (pinned SHA-256; `PI_ENV_CONPTY_PACKAGE` for offline builds) and embeds the target's `conpty.dll` and `OpenConsole.exe` (MIT, Microsoft-signed; `THIRD_PARTY_NOTICES.md`), about 1.2 MB per Windows daemon, written on first use to `conpty-<hash>` in the Tools folder. **The question for the owner:** the Go daemons are built offline and reproducibly (`go generate`, `TestEmbeddedDaemonsRebuildIdentically`) and the 2026-10-19 ruling keeps foreign binaries out of the module, so mirroring upstream means either vendoring the `.nupkg` or fetching it in `go generate`, and embedding a third-party binary in `env/bin`. No cgo is needed (`x/sys/windows`: `LoadDLL` by full path, named pipes, SDDL, job objects, the registry) and no build target is lost. The alternative is the system's `CreatePseudoConsole` (a documented output divergence), or keeping Windows terminals unported. Contents: ConPTY `pty` (`CreatePseudoConsole`, `ConptyReleasePseudoConsole` ending the output, resize as a console buffer event, `ptyForeground` always `{kind:"unknown"}`; default shell OpenSSH's `DefaultShell`, else `pwsh.exe` on `PATH`, else Windows PowerShell, else `ComSpec`; batch files refused); `spawn_in_console` (suspended, own job, `PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE`, null std handles); kept terminals on Windows (holder `pi-env hold` started detached, out of the daemon's job where allowed; named pipe `\\.\pipe\pi-env-<user>-<scope folder>-<id>`, `<user>` = 12 hex digits of SHA-256 of the SID, user-only DACL, remote clients rejected, identification-level client, peer-user check both ways, one waiting instance always, flush-then-disconnect; runtime folder `<TEMP>\pi-env-<user>` refusing links and junctions; `ptyClose` exit code 1); `hello` lists `pty` and `keptPty` on Windows. Landing it ends D116. Oracles: `pty/mod.rs` and `kept/windows.rs` tests, the Windows cases of `test/terminal.test.ts` and `test/kept-terminal.test.ts`. | **+2 (2026-12-17)** — `4414d73c2` (the base), `9123df765` (review follow-ups: one per-OS module pattern, `sys::PipeWriter`'s single overlapped event, the `Pty` dropped outside the terminals lock, the Windows holder's reused event). **+1 (2026-12-24)** — `01ce5791a3`'s Windows hunk: `temp_folder` ignores its length argument and is `TEMP`'s (a pipe's name is no path). |

Entries 1–6 total **~10 port-cycles**. Entries 7, 11 and 14 are CLOSED
(2026-10-19: their sources were deleted upstream), and 15 (2026-10-23: upstream
adopted its shape); their rows stay one line long so older references resolve. Entry 8 (durable) is the spine now that 11
is gone. It needs one slice of entry 27 (chord2) first: replicated state
(`state.ts`'s `replicatedState`, `AttachedReplicatedState`), which durable
imports from chord's root beside `Context`, `JsonValue` and `copyJson`; the rest
of 27 is independent of 8. Entries 16, 17, 18 and 26 are off that spine and depend on
nothing in it — take them in any cycle with room, smallest first: 18 is an
afternoon, 16 and 26 one slice each, 17 about one and a half. Entries 20-24 were
opened by the 2026-09-29 ruling: 20, then 21, 23 and 22 in that order; 24 is
independent.

### Catalog regen checklist

The `port-but-CATALOG-ONLY` queue: catalog-generator deltas (`packages/ai/catalog/**`
since `2e0f175bd`, and what is left of `packages/ai/scripts`) that land only
when a release tag is crossed and `ai/models_catalog.json` is regenerated from
the matching npm build. **Currently 1 (2027-01-01).** The 1.12.0 regen (`ae057fa`) drained nothing: no generator commit lies between the two releases, and all its changes are live source data. **Drained 6 on 2026-12-22 by the 1.11.0 regen (`b485ed6`, release `968e93846b`; each an ancestor of it by `git merge-base --is-ancestor`):** `ab4f5645a` (+`f85707971`): 48 compat diffs on google, google-vertex, opencode and opencode-go, Gemini 3+ and the unversioned ids to `level`/true/true, gemini-2.5 and deep-research `budget`/false/false, gemma-4 `level`/false/false; `559d3127f`: `gemini-flash-latest` lost `minimal` as predicted, but its cost landed at $1.50/$7.50/$0.15 (models.dev data at publish time), not the predicted $0.75/$3.75 — the build wins; `flash-lite-latest` 0.25/1.5/0.025 → 0.3/2.5/0.03; `a2f9e2d7d`: `google-ai-ultra/gemini-helium` (minimal..xhigh) in, the "4" dropped from the Hydrogen, Neon and Carbon names, and its held `defaultModelPerProvider` move landed in the same commit (`default-models-1.11.0.json`); `55477557b`: no unexplained diff; `b5e9aa67f`: classifier catalog only (CLASSIFIER_MODELS 104 → 122, Clef `maxPerRequest` 32/4, Clef Omni contextWindow 64000); and the new `d115dd4976` (Claude Opus 5.6 and Sonnet 5.6, no `allowedFallbackModels`; `TestCatalogClaude56`). **Was 5 (2026-12-19):** the two below, plus `ab4f5645a`'s generator half (`catalog/build.ts` calls the new `applyGoogleFamilyRules`; `catalog/families/google.ts` sets `thinkingConfig` (`level` when the model has a level map or its id says so, else `budget`), `requiresToolCallId` and `supportsStrictMode` (Gemini 3+ by id, or a gemini model with levels) on every `google-generative-ai` and `google-vertex` model, flags the provider sets itself winning — expect a compat diff on every google and google-vertex model, ids without a version such as `gemini-pro-latest` switching to level, ids and strict mode; its src half shipped this cycle, so re-run the Google difftest scenarios at the regen; `f85707971`'s import-path hunk in `families/google.ts` rides with it and carries no data), `559d3127f` (`catalog/providers/{google,google-vertex}.ts` drop `GOOGLE_ALIAS_TARGETS`: `gemini-flash-latest` and `gemini-flash-lite-latest` take their own models.dev levels and costs — flash-latest loses `minimal`, $0.75/$3.75), and `a2f9e2d7d` (`catalog/providers/google-ai-ultra.ts` adds `gemini-helium`, levels minimal..xhigh, and drops the "4" from the Hydrogen, Neon and Carbon display names). **Its `core/model-resolver.ts` hunk rides with it:** `defaultModelPerProvider["google-ai-ultra"]` moves `gemini-4-hydrogen` → `gemini-helium` (`coding/resolve.go`), held because `gemini-helium` is not in the 1.10.0 catalog (`TestDefaultModelsExistInCatalog`; the `e56d35ce5` precedent). Land it in the regen commit and point `TestDefaultModelPerProviderMatchesPi` at that pin's capture; until then it reads `default-models-1.10.0.json`, which a src capture at `b807b284b` differs from in exactly that entry. All three land after release `23b38e60d`. **Was 2 (2026-12-16):** `55477557b` (#13223: `catalog/providers/{baseten,fireworks,github-copilot,google-vertex,nvidia,openai,opencode,qwen-token-plan,xai,zai}.ts` drop corrections for models upstream no longer lists) and `b5e9aa67f`'s generator half (`catalog/define.ts` `modelsDevClassifiers` options `baseUrl` and `map`; Cloudflare Workers AI's Clef models from models.dev with `inputLimits.images.maxPerRequest` clef-2 32 and the others 4, Clef Omni's contextWindow pinned to 64000, Jev hand-listed; classifier catalog only). Both land after release `23b38e60d`, so the next regen takes them. **Was 0 (2026-12-12).** **Drained 2 on 2026-12-12 by the 1.10.0 regen (`f7d038d`, release `23b38e60d`; each an ancestor of it, each landed as its row predicted):** `1685f685f` (`catalog/providers/qwen-token-plan.ts`: 30 Token Plan models drop `off: null`, 14 toggle-only models gain `thinkingTokenBudgetField: "thinking_budget"`, which the adapter already read; difftest sweep of seven bodies against 1.10.0 identical) and `03808d77c` (GPT-6.3 Astra on six providers). **Previously 0 (2026-12-10).** **Retired 1 on 2026-12-10:** `1174d0a04`'s generator hunks — `699e93dfe` reverted them exactly, and both are ancestors of the release `1a6ac0bd5`, so 1.9.0 carries neither (the same 51 anthropic-messages models keep `supportsTemperature: false`; no compat diff at the regen). **Drained by the 1.9.0 regen (`ee2bdd7`):** `e456b5e5d`'s `catalog/providers/{google-ai-ultra,index}.ts` (the four `google-ai-ultra` models; an ancestor of `1a6ac0bd5`, landed as predicted). **Previously 1 (2026-12-08).** **Previously 0 (2026-12-04).** **Drained 4 + hunks on 2026-12-04 by the 1.8.0 regen (`0a18af3`, release `867444aa6`; each an ancestor of it, each landed as its row predicted):** `4240517b5` (Groq's four models `supportsStrictMode` true → false; difftest `groq-tools-non-strict`), `f9570df6c` (`supportsMidConvoSystemMessages` moves from `deepseek-v4-pro` to `deepseek-flash`; difftest `deepseek-{flash,v4-pro}-midconvo-system`), `f6b8d974f`'s and `1a6fcaeb0`'s generator hunks (OpenCode Zen/Go and Baseten decision models, `CLASSIFIER_MODELS` 83 → 104, row 3's record), and `9a8156376`'s and `c80b089fb`'s `catalog/sources/openrouter.ts` hunks (`IMAGE_MODELS` 75: `openrouter-images` 56, `openrouter-chat-images` 12, radius 7; row 3's record). The adapter already read both compat fields, so nothing ported with them. **Drained 8 on 2026-11-28 by the 1.7.0 regen (`5a7e4fd`):** `5c0917b7a`'s generator half (Radius's decision and image models, row 3's record; Radius's Claude entries now name `vercel-ai-gateway`), `d5b453814` (Copilot Claude/GPT gain `supportsMidConvoEffort`/`supportsMidConvoToolChanges` and `promptCache`), `29e3fccf7` (comments only), `e459be65a` (Together's `DeepSeek-V4-Pro-0813` and `gpt-oss-120b` gone), `22f5f2995`'s generator half (`qwen4-max-preview` → `qwen4-max`), `9627ebab8`'s (Ling 3.x replaces Ling/Ring 2.6, `off`/`high`, `thinkingFormat: "deepseek"`), `c89effc72`'s and `f81d4bfda`'s (Bedrock Kimi K3/K3.1 `supportsReasoningReplay: false`, five effort maps) — each an ancestor of `fb0fe8235`, each landed as its row predicted. The two held ports (`9627ebab8`'s adapter half and default, `22f5f2995`'s Cloudflare defaults) landed in the same commit. `ccda1f74b`'s `catalog/sources/openrouter.ts` hunk (`openRouterImageCost`) is in the 1.7.0 build: its `imageOutput` rates are in `IMAGE_MODELS` only. **Drained 7 on 2026-11-26 by the 1.6.1 regen (`8b30708`):** `b8be10a7a`, `b3adbc804`, `8c47efc7b`, `45a3cb606`, `90ef46ffe`'s generator half, `433c1fd94` and `e5d93ea0a`'s generator half — each an ancestor of `ef4a1cfcc`, each landed as its row predicted (4 Workers AI `requiresNonNullAssistantContent`; `gpt-5-chat-latest`, the Groq models and `mistral-medium-3.5` gone; Copilot `claude-opus-5`/`gpt-5.6-terra` and OpenCode `kimi-k2.5`/`k2.6` gone; 71 Claude entries gain `thinkingLevelMap.off: null`; Copilot `gpt-6-luna-decisions` and OpenAI `gpt-6-luna` `cacheRead`/`cacheWrite` 0.1 in `CLASSIFIER_MODELS`). The measurements are in `8b30708`'s message. **Drained 10 on 2026-11-21 by the 1.6.0 regen (`6338949`):** `1e34c3b4c` (2026-11-19, #12313: `qwen4-max-preview` joins `catalog/providers/qwen-token-plan-individual{,-cn}.ts`; `scripts/model-data.ts` loses `assertExactModelIds`). `e5c01ca6c` (2026-11-19, #12329: `catalog/providers/github-copilot.ts` sets `openai-responses` `supportsStrictMode: true`). `c815a3dfe` (2026-11-19, #12332: the same file sets `anthropic-messages` `supportsStrictTools: true`). `b82477b7b`'s generator half (2026-11-20, #12134: about 18 `catalog/providers/*.ts` and `families/kimi.ts` drop `supportsDeveloperRole: false`; the code default it relies on shipped as `699489e`, so the regen changes no request). `fcc33744b`'s generator half (2026-11-20: `OPENAI_MID_CONVO_EFFORT_MODEL_IDS` moves to `catalog/families/openai.ts`, and openai-codex's GPT-6 models gain `supportsMidConvoEffort`). `e56d35ce5` (2026-11-17: GPT-6.2 Astra and Sol on openai, azure and openai-codex — `catalog/families/openai.ts` costs, tool search and the new `GPT_6_NO_NONE_EFFORT_MODEL_IDS`, so both 6.2 models drop `off` and `minimal`; `catalog/providers/{openai,azure,openai-codex}.ts`). **Its `core/model-resolver.ts` hunk rides with it:** `defaultModelPerProvider`'s `openai`, `azure` and `openai-codex` move `gpt-6.1-sol` → `gpt-6.2-sol` (`coding/resolve.go` lines 32–34). It is a `port`, held for this regen because its target exists only through this generator delta: shipped against the 1.5.2 catalog it fails `TestDefaultModelsExistInCatalog` and `buildFallbackModel` would template custom ids from `providerModels[0]`. Land it in the regen commit, and point `TestDefaultModelPerProviderMatchesPi` at the capture for that pin (until then the test reads `default-models-4afe78de1.json`, and the capture at `05fd3fbda` differs from it in exactly those three entries). `cead615b4` (2026-11-17: `catalog/providers/openai-codex.ts` — Codex `gpt-6.2-sol` takes a 500,000-token context window, `gpt-6.2-astra` stays at 272,000). `139707002` (2026-11-12, #12112: `catalog/providers/qwen-token-plan{,-individual}.ts` — the Qwen Token Plan providers move to `token-plan.maas.qwencloudapi.com` / `token-plan.maas.qianwenaiapi.com`, the team plans are renamed "Qwen Token Plan Team[ CN]", the individual allowlist gains `deepseek-v4.1-flash[-1017]`, and `skipDeprecated` replaces the excluded-id set); `86918f9ee` (2026-11-13, #12110: `catalog/providers/github-copilot.ts` sets `supportsReasoningEffort` from the source's effort options, so Copilot's Gemini and Kimi models send `reasoning_effort`); `e675a0d7f` (README only, no data — listed so the regen reads it: a catalog published after a release must work with that release's code). Each was checked as an ancestor of the release commit `faac58588` with `git merge-base --is-ancestor`, and each landed as its row predicted (in the 1.6.0 dump: 570 `supportsDeveloperRole: false` gone, 14 Copilot `supportsStrictMode` and 10 `supportsStrictTools`, 5 Codex `supportsMidConvoEffort`, 3 Copilot `supportsReasoningEffort`, Codex `gpt-6.2-sol` at 500,000 tokens, the token-plan hosts, `qwen4-max-preview`); e56d35ce5's `defaultModelPerProvider` hunk landed in the regen commit. The measurements are in `6338949`'s message. **Drained 8 on 2026-11-10 by the 1.5.1 regen (`20f20d2`):** `ea1cfcc4c` (2026-11-09, #11949: `catalog/providers/azure.ts` no longer rebuilds `cost` from the four base rates, so Azure's OpenAI models keep OpenAI's long-context price `tiers` above 272K input tokens; lands after 1.5.0, so it waits for the next regen); `4b9777737` (2026-11-05: `catalog/families/anthropic.ts` marks Claude Sonnet 5 as not supporting temperature, #7961); `3e4f87265`'s generator hunks (2026-11-05: the new `catalog/providers/qwen-token-plan-individual-cn.ts` and its `providers/index.ts` entry, `qwen-token-plan-cn.ts` and `-individual.ts` reshaped, a `deepseek` family rule, and the generated `providers/qwen-token-plan-individual-cn.models.ts` / `models.generated.ts` rows; the provider's env key, key prompt and default model shipped as `9a239cc`, its `all.ts` registration arrives with its models); `b317575fd` (2026-11-04: Azure Foundry's GPT-6 models — `gpt-6-astra`, `gpt-6-luna`, `gpt-6-sol`, `gpt-6.1-sol`, `gpt-6.1-terra` — take the 1,050,000-token context window override in `catalog/providers/azure.ts`); `d53980fe1` (2026-11-04: `glm-5.3` joins `catalog/providers/qwen-token-plan-individual.ts`'s model list); `9ee7586a9` (2026-11-02: OpenCode Zen and Go Claude models send `thinking.block_binding: drop_block` and use per-message effort, like the Anthropic provider — `catalog/providers/opencode.ts`; lands after the 1.5.0 release commit `f9a263655`, so it waits for the next regen); `0ec20e157`'s generator hunk (2026-11-02: `catalog/providers/github-copilot.ts` adds the Microsoft-Decision-1 classifier — classifier catalog only, Scope queue row 3); and `0d1793c2b` (2026-11-09: Claude Fable 5.2 added to the anthropic provider until models.dev lists it, with Opus 5 as its refusal fallback, and the Fable/Mythos 5.1 mid-conversation effort and system-message rules extended to 5.2). Each was checked as an ancestor of the release commit `dd30101cf` with `git merge-base --is-ancestor`, and each landed as its row predicted (spot-checked in the 1.5.1 dump: Azure `gpt-5.4` carries the 272K `tiers`, Azure `gpt-6-luna` 1,050,000 tokens, `claude-sonnet-5` `supportsTemperature: false`, OpenCode `claude-opus-5-5` `supportsMidConvoEffort`, `qwen-token-plan-individual/glm-5.3` and the new provider present); the measurements are in `20f20d2`'s message. claude-fable-5-2's fallback list is `[claude-opus-5]` only: `finalizeAll` keeps only fallbacks with per-message effort for a model that has it. **Drained 7 on 2026-11-03 by the 1.5.0 regen (`1a7bbff`):** `44f6851b7` (OpenRouter's `~anthropic/claude-*-latest` aliases to `anthropic-messages` with adaptive thinking — the four aliases flipped `api`), `2e0f175bd` (the `defineProvider()` generator; no unexplained output change), `1de2d7ade` (Kimi K3.1 Pro and Highspeed with K3's request format), `89c921d8b`'s generator hunk (`opencode/deepseek-v4.1-flash` gains `supportsLongCacheRetention: false`), `363ad78bf` (`gpt-6.1-terra` across openai, azure, openai-codex and the gateways), `177e2ad7e` (OpenCode's protocol-path base URLs: 109 `baseUrl` changes), `81d6759fc` (gpt-5.4, 5.4-mini, 5.4-pro and 5.5 lose additional tools and tool search). Each was checked as an ancestor of `f9a263655` with `git merge-base --is-ancestor`, and each landed as its row predicted; the measurements are in `1a7bbff`'s message. **Earlier, drained 4 on 2026-10-23 by the 1.4.0
regen (`6732c2f`):** `d2e7d8b7c` (MiniMax-M3.1-Flash with adaptive effort
levels), `fdce48eb4` (Codex's gpt-5.5 and gpt-5.3-codex-spark leave),
`e5fe9777b` (models.dev retirements, Together's reasoning-only maps, Copilot's
extended-context set), and `7f225f25d`'s generator hunk (classifier image
compat, classifier catalog only). Each was checked as an ancestor of the
release commit `4a080252f` with `git merge-base --is-ancestor`, and each
landed as its row predicted; the measurements are in `6732c2f`'s message.

**At every regen also:** set `ai.PiAIVersion` (`ai/version.go`, pi's
`PI_AI_VERSION`, which the detailed User-Agent carries) and the env daemon's
`daemon.Version` (hello's version, `env/daemon/daemon.go`) to the new npm
version, then `go generate ./...` in `env` and re-capture both daemon oracles
from the new Rust daemons (linux in a linux/arm64 container); and re-point any
difftest `catalogModel` scenario whose model the release retired (1.4.0
retired `baseten/moonshotai/Kimi-K2.5`; `baseten-catalog-glm` now copies
`baseten/zai-org/GLM-5.2`). In the cloud the oracles take a substitution of
the values that changed (the version, and any std message text), with a live
x86_64 capture of the new daemon as the control (`be00632`, `1750dec`).
Then compare the release's `packages/env/daemon/rust-toolchain.toml` with the
header of `env/internal/rustchar/testdata/chars.txt`: a moved toolchain
regenerates the char tables (D109) and can change std error texts the daemon
mirrors (1.100.1: `bae9cd6`). And move every source-labelled golden whose
sha the release now contains to a capture from the build (1.11.0:
`readimagenote`).

**How the regen is decided, and it is not by reading git.** Catalog data is
generated at publish time and never committed upstream, so a `git diff` over
the delta can never see it (2026-07-30). Execute `JSON.stringify(MODELS)`
against `dist/models.generated.js` in both npm builds and compare. **Verify the
method before trusting the output:** dumping the OLD version must reproduce the
committed catalog byte for byte. On 2026-10-19 that check passed at 867,163
bytes (0.99.2), and a second derivation of the new file, through the build's
`compat.getProviders()`/`getModels()`, matched the 1.3.0 dump byte for byte
(939,772 B). Also re-capture `ai/testdata/envkeys` at every regen
(`capture.mjs`): `TestAPIKeyEnvVarsMatchPi` fails when a catalog provider is
missing from the capture. Re-capture `ai/testdata/builtin-auth` too:
`TestBuiltinAPIKeyAuthNamesMatchPi` walks the capture, so a provider added
since is not checked until it is in it.

**A queued row can be killed by a later upstream change, and this queue is
where that gets noticed.** `d92eb8d4b` queued `supportsToolReferences: true`
onto the Fireworks compat; `9e05370b2` then deleted that key from
`AnthropicMessagesCompat` outright, along with the row's own oracle. Replaying
it would have emitted a key the type no longer has. It was RETIRED, not
drained. **So: verify every queued row against the generator at HEAD before
replaying it** (`git -C <clone> grep -n "<the key>" origin/main -- packages/ai`)
— a row is a description of code that may no longer be there.

| delta | what regenerates |
|---|---|
| `dda8e30b94` (2027-01-01) | `xai/grok-5-beta` in: Responses api at `https://api.grok.com/v1`, text and image, 576,000 context, 128,000 max tokens, levels low/medium/high/max (the rest null), $1/$3/$0.1, doubled above 255,999 prompt tokens. Also expect the default `inputLimits.images.resize` (`catalog/build.ts` adds it, the literal omits it) and new cost-golden rows for the tier. `addMissing` applies the literal only while models.dev does not list the id; once it does, the build wins. No runtime half |

**Regen tripwire — BILLING.** `allowedFallbackModels` entries must carry
`provider`. A regen that drops it decodes fine, but `anthropicFallbackModelCost`
(`ai/providers/anthropic.go`) gates on `f.Provider == provider`, so no entry
matches and every fallback-served response is billed at the requested model's
rates. `TestAnthropicCatalogFallbacksAreLive` does NOT catch this — the wire
projection strips `provider`. Check the generator shape by eye after any regen
touching `applyAnthropicAllowedFallbackModelMetadata`. Checked and clean at
1.3.0 (claude-fable-5, 2/2 entries carry it).

**Regen tripwire — thinkingLevelMap is request-body-affecting.** Since
`265a33393` most of the tree derives it from models.dev rather than a
hand-maintained map, so diff it PER MODEL after a regen, not just the model
list. 0.86.1 moved **57** of them, concentrated in fireworks (`6b94ae2ec`) and
google/vertex (`aa50fe778`), and the direction matched each row's prediction. At
0.99.1 it moved 13: seven mistral maps (`dc84c1ac0`), the openrouter aliases
`~anthropic/claude-sonnet-latest` and `~openai/gpt-sol-latest` (off `none` →
null, their targets moved), three radius models (Radius's own catalog) and
cloudflare-workers-ai `gpt-oss-20b` (models.dev reasoning options). At 1.3.0 it
moved 24, among them xiaomi's on/off maps (`6374c2baf`) and claude-opus-5 and
claude-haiku-5-5 losing `off: null` (`dc939913f`), which made `off` selectable
and needed that commit's runtime half (`24b908d`) to send disabled thinking.

**Regen tripwire — a hard-coded generator entry can be displaced by models.dev.**
The generator hard-codes a model "until models.dev includes it"; once models.dev
lists it, the models.dev entry wins and the hard-coded overrides no longer
apply, so upstream's CI (which regenerates from live models.dev) and the
published build can disagree. **The build wins**, and a Go test that mirrors
upstream's expectation fails by design until it follows the build. Recorded
case: `github-copilot/claude-opus-5.5` (`27c072e98` hard-coded it, models.dev
listed it by `b313731b8`, `fde38ed7c` extended the effort-map override to it);
the 0.99.1 build kept `[low medium high xhigh max]` and `TestCatalogClaudeOpus55`
held.

**Regen tripwire — model types (`a328aa89a`, embedded since 0.99.1).** (i) Every
`MODELS` entry carries `"type":"chat"` (the last key, the first for
openrouter's), decoded into `ai.Model.Type`; a test that deep-compares a catalog
model against a literal needs `Type: "chat"`. (ii) A provider key with no chat
models is still a built-in provider (pi's `getBuiltinProviders` is
`Object.keys(MODELS)`): the loader records every key
(`TestGetProvidersListsEveryCatalogKey`), and `BuiltinModels` passes over such a
provider until Scope queue row 3 brings the classifier and image models pi
registers it with. `TestCatalogProvidersWithoutChatModels` fails when that set
changes from `[typesafe]`; record the new provider on row 3 before moving it.
(iii) Per-provider key order can churn under `localeCompare`: compare dumps
parsed, after reproducing the outgoing catalog byte for byte. (iv) Dump
`IMAGE_MODELS` and `CLASSIFIER_MODELS` at every regen for row 3's record; do
not embed them until it lands (1.3.0: 60 image, 40 classifier).

**Regen tripwire — `discount` (since 1.12.0).** Radius's catalog marks
`mistral-5-flash` and `mistral-5-nano` with `discount` (`percent`, `endsAt`
2027-01-01, `listCost`); `cost` holds the discounted rates. No pi type declares
the key and no pi code reads it, so the port drops it, and both price these
models at the discount after it ends, until the next regen. When pi starts
reading it, `ai.Model` needs the field.

**Regen tripwire — a copilot model moving onto Responses changes its code
path.** `ai/providers/openai_responses.go` carries `github-copilot`-specific
branches, so a copilot model whose `api` flips from `openai-completions` starts
executing code it never reached. `7d8ab31a4` did exactly that to
`github-copilot/gpt-6-astra` at the 0.86.1 regen. Its request body was read by
hand and is correct. **The hole this exposed is now closed:**
`TestCopilotGPTModelsUseResponsesApi` derives every `github-copilot` `gpt-*`
model from the catalog and asserts the Responses api, with a precondition check
so the loop cannot go vacuous — before it, nothing pinned any copilot model's
api and the flip would have happened in silence. The same holds for any api
flip: at 1.3.0 four kimi-coding models moved from `anthropic-messages` to
`openai-completions` at `https://api.kimi.com/coding/v1` (`a3f265b1c`), and
opencode-go's qwen3.7-plus and qwen3.8-max the other way (models.dev data); each
flipped model's payload was swept against the 1.3.0 build.

**Regen tripwire — model ids are load-bearing in Go tests.** A regen that
removes a model can turn a green test red or, worse, leave it green while it
silently stops testing anything. **Prefer fixtures that DERIVE the expectation
from the catalog and assert the precondition that makes the behaviour
deterministic.** 0.86.1 removed 56 models, including `deepseek/deepseek-v4-flash`
(`12f59336a`), which two tests in `ai/providers/openai_compat_test.go` named
outright. Both now iterate `ai.GetModels("deepseek")` and fail loudly on an
empty result, so the next rename can leave them neither red nor vacuous.

**Regen tripwire — the difftest harness can be wrong about which side is
ahead.** `difftest/pi/capture.mjs` used to early-return the raw context for
`dist` scenarios because "the published build predates `9e05370b2`". 0.86.1
does not, and that one stale assumption turned **46 of 58** scenarios red at
once, each reading as a port bug — pi apparently missing the system message and
the tools. It now PROBES the backend for `utils/transcript.js` instead. The
general rule: when a bulk of scenarios fails the same way right after an npm
bump, suspect the harness's model of the build before suspecting the port.
A bump also re-checks every `catalogModel` scenario, which `pi/capture.mjs`
refuses until its copy is refreshed from the new build's entry.


### Submodule shape for heavy optional dependencies (settled 2026-08-31)

The Bedrock ruling establishes a reusable layout, and future consults of the
same kind should follow it or say why they depart from it.

```
github.com/sky-valley/pi                     root — stdlib + golang.org/x/* only
github.com/sky-valley/pi/env                 SHIPPED 2026-10-19 — pi-env; x/sys + fsnotify; tags env/vX.Y.Z
github.com/sky-valley/pi/providers/bedrock   planned (row 9) — own go.mod, own tag series, requires root
```

**`env` is the first real submodule** (2026-10-19 pi-env ruling). Its go.mod
requires the published root (`github.com/sky-valley/pi v0.99.26` when it
landed; bumped at every release), `golang.org/x/sys` and
`github.com/fsnotify/fsnotify`, with the root's `x/image` and `x/text` as
indirect requires reached through `coding`. What it adds to the rules below:
- **Development runs in an uncommitted workspace** (`go.work` listing the root
  and `env/`; never commit one), because the client imports root packages that
  change in the same cycle. `GOWORK=off` builds against the required root tag,
  so between releases it proves only what that tag already had; both are gated
  (pi-sync §4).
- **Two-step release, in this order:** tag root `vX.Y.Z`, push it; in `env/`,
  bump the root require to `vX.Y.Z` and run `GOWORK=off go mod tidy`; commit;
  tag that commit `env/vX.Y.Z`; push. The env tag points one commit past the
  root tag (pi-sync §5).
- **Generated artifacts:** `env/bin` (the eight gzipped daemons and
  `manifest.json`) is rebuilt by `go generate ./...` in `env` whenever
  `env/daemon`, `env/internal/frame` or `env/cmd/pi-env` change, and committed
  with that change; the staleness tests fail until it is.
- **Its own dependency gate:** `env/internal/policy` holds the daemon's graph
  (`./cmd/pi-env`) to {x/sys, fsnotify}, the module to those plus the root's
  allowlist, and forbids cgo on every target. The root's
  `internal/policy/deps_test.go` never sees `env/`, by the rule below.
- Root `internal/` packages are importable from `env` (same module path
  prefix); the daemon avoids `internal/jstext` because it drags `x/text` into
  the daemon graph.
- **Owed at the next env require bump:** root `internal/nodepath` (2026-10-20,
  for `coding`'s Windows shell resolution) is a superset copy of
  `env/internal/nodepath` (adds `ToNamespacedPath` and its corpus rows). It
  could not be imported yet because `GOWORK=off` builds env against root
  v1.3.27, which lacks it. When the release step bumps env's root require past
  the release carrying it, delete `env/internal/nodepath` (sources, tests,
  testdata) and import `github.com/sky-valley/pi/internal/nodepath`.

Rules that make it work, all verified in prototype rather than assumed:

- The submodule **requires a tagged root**, never a `replace` directive —
  `replace` is ignored for downstream consumers, so a `replace`-based submodule
  is unimportable and proves nothing. This is what makes `difftest/` (module
  `pidiff`, `replace … => ..`) precedent for confining something nobody imports,
  and *not* precedent for this.
- It gets its **own tag series** (`providers/bedrock/v0.8x.NN`), which means a
  two-step release: tag root, then tag the submodule against it.
- The seam it plugs into already exists and is public: `ai/registry.go` exposes
  `RegisterApiProvider` over an open map, so a provider registers at runtime and
  no root code changes to admit one.
- Root stays clean by construction, and `internal/policy/deps_test.go` proves it
  each cycle — the submodule's dependencies never enter the root graph because
  `go list ./...` in the root does not descend into a nested module.

The cost is the risk recorded in the Bedrock ruling: with no CI, a submodule
the cycle gate does not build can rot silently against root API changes. That
cost is accepted deliberately — it is the price of keeping the root module's
dependency budget, the port's most-stated invariant — and it is why the cycle
gate builds every submodule that exists (`env` since 2026-10-19).

### Durable shape — SETTLED 2026-09-03: mirror upstream

Closed by the 2026-09-03 governing ruling. **`coding/` STAYS, and a Go
`durable` package mirroring `packages/durable` grows beside it. They are not
merged** — upstream keeps `packages/coding-agent/src/core` and
`packages/durable/src` side by side with zero cross-imports (as it kept the
`agent/src/harness` fork until `7fd478a2e` deleted it), and the forks differ on
purpose. Merging `coding/` into a Go durable package would be a divergence FROM
upstream, not convergence on it.

Three riders that are not optional:
- **`coding/execenv.go` is a relocation, not a fork.** Upstream has exactly one
  `ExecutionEnv`, in `packages/durable/src/env` (it was
  `agent/src/harness/types.ts` until `7fd478a2e`; provenance re-pointed in
  `8adf788`). Its exported symbols leave package `coding` for the Go durable
  package when row 8's env slice lands, the seven `Env*Operations` bridges in
  `coding/tooloperations.go` absorb the break, and pi-env's Durable types move
  with them (2026-10-19 pi-env ruling).
- **Genuinely identical halves get shared, not duplicated.** `edit-diff.ts`
  diverges between the forks by 69 lines, *all* of them TUI-preview deletions —
  the ~500-line matching/apply engine is byte-identical. Those move to
  `internal/`. Fork only where upstream forked, and never reuse one fork's
  constant for the other: the same name can hold a different value in each.
- **Mirror at file level inside a package, not at directory level.** Upstream's
  TS graph has real cycles Go forbids (`core/extensions/loader.ts` →
  `../../index.ts`). Fold such directories into one Go package.

**Slice 8b-ii's remainder — coding-agent code, shipped 2026-08-28 with a
remainder, and not entry 8's tree.** The seven per-tool `*Operations` seams
(`coding/tooloperations.go`, `ce76e94`, `cd0e3b9`, `1f49233`; structs of funcs,
since pi's members are individually overridable): (a) `FindOperations.Glob` is
declared, defaulted, bridged and **never consulted**, while pi consults it
(`find.ts:169-178`): upstream a supplied glob replaces the matcher wholesale.
(`EditOperations.Access` and `LsOperations.Exists`, once in this list, are
consulted since the ERNDL-1783 path lookup, `e6a00ca`, 2026-12-14.) (b) **No host can
reach any of this** — every `*ToolOps` constructor is unexported and
`CreateTool`/`CreateCodingTools`/`CreateAllTools` take only `cwd`. (c)
`EnvBashOperations` drops `BashExecOptions.Env` (the `PI_*` session metadata
never reaches the child) and never yields `ErrShellAborted`/`*ShellTimeoutError`.
(d) find and grep still enumerate the local disk directly, faithful to pi's
fd/ripgrep architecture but meaning an injected remote filesystem enumerates
nothing.

**Queue discipline.** An entry untouched for more than ~10 cycles is evidence
the ruling that created it was wrong; re-open the ruling rather than letting the
row rot. Entry 8 taught it for 16 cycles.

## Divergences

Places the Go port knowingly behaves differently from pi and intends to keep
doing so. **Each is decided: a review finding against one of these is refuted,
not fixed.** Where a code comment carries the mechanism, this list carries only
the decision. Roughly two dozen further divergences live only at their code
site — the source is the port's real divergence register, and this list is not a
shadow copy of it.

**D1 — proxy handling diverges from pi, measured.** `http.ProxyFromEnvironment`
is NOT a drop-in for pi's `resolveHttpProxyUrlForTarget`. Six measured divergent
rows: `.example.com`/`*.example.com` vs `example.com`, `*example.com` vs
`api.example.com`, portless bracketed IPv6, `[::1]:9001` vs port-mismatched
target, empty `NO_PROXY` vs loopback, and CIDR entries (which pi has no concept
of). Go's `httpproxy` only suffix-matches any entry starting with `.` and never
exact-matches the root, short-circuits loopback ahead of `NO_PROXY`, and
supports CIDR. **Consequences:** the Bedrock and Codex adapters need their own
resolver — the stdlib will not do; pi reads `no_proxy` from the provider env
overlay first, which the stdlib cannot, so honouring `StreamOptions.Env` proxy
settings is part of that work. Live and narrow: upstream pins CONNECT
tunnelling for plain-HTTP origins (`23842b1e6`), while Go forwards an `http://`
target by absolute URI.

**D2 — parallel batches do not reproduce pi's `tool_execution_end` ordering.**
pi invokes deferred entries inside one synchronous `finalizedCalls.map(...)`, so
end events are strictly slot-ordered. The port spawns a goroutine per slot and
gates emits behind `serialMu`, so ordering follows the Go scheduler. Measured
over 300 iterations of a plain 3-call batch: four orderings (229 `c,a,b`, 64
`c,b,a`, 4 `a,b,c`, 3 `a,c,b`) where pi always emits `a,b,c`. The all-aborted
batch IS deterministic, and tool *result messages* are slot-ordered on both
sides. **The comment at `agent/loop.go:476-483` claiming `serialMu` "keeps the
emit order and tool-result ordering identical to pi" overstates this and should
be narrowed when the area is next touched.** Second residual: the single
`batchAborted` snapshot matches pi for an external abort but not when a tool
aborts synchronously from inside its own `Execute`. Invisible to difftest, which
compares request bodies only.

**D3 — compat overrides: the port skips a type-mismatched key and applies the
default.** Go cannot type-erase, so `applyCompat` leaves the default standing
where pi passes the mistyped value through to its use site. Two live gaps: a
**falsy** mistyped value on a default-TRUE flag (`{"supportsMaxOutputTokens":""}`
— pi omits `max_output_tokens`, the port emits it); a **truthy** mistyped value
on openai-completions' `supportsStrictMode`, default-FALSE since `890f92088`
and tested `!== false` at the tool site (`{"supportsStrictMode":"yes"}` — pi
0.87.0 sends `strict:false`, the port omits the key; unreachable through
`models.json`, whose schema types it boolean); and nested mistyping inside
an object-valued key, in both `allowedFallbackModels` and
`vercelGatewayRouting`. Two more since 2026-11-05, both unreachable through
`models.json`, whose schema types them: a non-string
`promptCacheKeyMode` on openai-completions (`5`, `true`, `{}` — pi's bare read
is neither "enabled" nor "auto" and sends no key; the port keeps auto and sends
one to api.openai.com or with long retention), and a truthy non-boolean
`requiresNonNullAssistantContent` (`"yes"`, `1`, `{}` — pi sends `content: ""`,
the port `null`). Two more on google-generative-ai, both unreachable
through `models.json`, whose schema types them boolean: a non-boolean
`requiresToolCallId` (`"yes"`, `1`, `{}`, `""`, `0` — pi uses its truthiness,
since `??` keeps it; the port falls back to the model-ID check, since
`ab4f5645a`), and a non-boolean `supportsStrictMode` (`fe8a6f5dc` — pi's
truthiness picks strict sampling, the port keeps the Gemini 3+ ID check).

**D4 — steering typed during compaction lands one turn later.** pi compacts
inside `prepareNextTurn` and re-polls steering after compaction, sending one
request carrying both. The port compacts in a per-request `TransformContext`
invoked after `runLoop`'s pending-injection loop, so a message typed while
compaction runs is picked up by the end-of-turn poll and lands one turn later —
one extra provider round-trip. Final transcript content converges; the turn
boundary and request count do not. **Tripwire:** this becomes a defect the
moment the port gains a `PrepareNextTurn`-driven or persisted compaction path.

**D5 — `reasoning_details` merge: a saturated `index` renders differently.**
`{"index": 1e400}` followed by an adjacent same-type delta yields no `index` key
in the port and `"index":null` in pi. Unmerged, the two agree. And since
`a9ee7a358` (deltas merge only when their `index` agrees), `{"index": 1e400}`
then `{"index": -1e400}` merge in the port, both rendering `null`, where pi's
`Infinity === -Infinity` is false and keeps them apart. Mechanism stated in full
on `mergeOpenAIReasoningDetail` and `sameReasoningDetailIndex`
(`ai/providers/openai_reasoning_details.go`); this entry exists so those
comments' "see docs/UPSTREAM.md" resolves.

**D6 — `PackageDir`: two divergences from pi's `getPackageDir`.** (1) Above
cosmetic: `PI_PACKAGE_DIR` is returned raw (`coding/resources.go:37-38`) where
pi returns `normalizePath(envDir)`, so a quoted/systemd/Docker
`PI_PACKAGE_DIR="~/pkg"` leaves a literal `~` in the system prompt's doc paths.
(2) LOW, effectively unreachable: Go's `fileExists` rejects directories where
Node's `existsSync` accepts them. **Do not close (1) by reusing `coding/tools.go`
`normalizePath` — see K13.**

**D8 — Google honors retry headers and retries transport failures; pi's Google
does not.** pi routes Google through `retryProviderRequest` with `@google/genai`'s
`ApiError`, which carries `status` but no `headers`, so pi's Google adapter alone
ignores `retry-after`/`x-should-retry`. That is SDK information loss, not policy
— upstream's own docstring states the intent is the shared honor-retry-after
policy. Go speaks raw `net/http`, has the headers, and keeps using them. **A
parity sweep must not re-flag this, and must not reproduce pi's absence as an
invented mechanism** (the `headerlessErrors` proposal was rejected once already).

**D9 — every request body HTML-escapes on the wire.** Go's `encoding/json`
marshals with `escapeHTML=true`, so every request body escapes `<`, `>`, `&`,
U+2028 and U+2029 where `JSON.stringify` emits them literally. `SetEscapeHTML`
appears nowhere in `ai/`; the six body-marshal sites are in `anthropic.go`,
`google.go`, `openai.go`, `openai_responses.go` (two) and `pi_messages.go`. Value-preserving after parse, which is why nothing catches
it. **INVISIBLE TO DIFFTEST** — its Go side captures bodies through its own
`marshalWire` with `SetEscapeHTML(false)`, not through the real client. Fix is
one shared encoder helper across all six; needs its own golden pass.

**D10 — Google: a record entry spelled differently from one of genai's own
defaults arrives comma-joined with it; the port sends the entry alone.** Since
`a328aa89a` pi's `providerHeadersToRecord` folds names case-insensitively (last
slot wins, last spelling kept), so pi's own sources no longer collide. What is
left is `@google/genai` 2.21.0 (the lockfile version at `a328aa89a`): it seeds
`{"User-Agent": "google-genai-sdk/2.21.0 gl-node/<v>", "x-goog-api-client":
<same>, "Content-Type": "application/json"}`, spreads the record over them by
exact key, and fills the request with `Headers.append`, which comma-joins case
variants. Measured: record `{user-agent: X}` → `google-genai-sdk/2.21.0
gl-node/v26.4.0, X` (port: `X`); `{X-Goog-Api-Client: m}` → the genai value
`, m`. `{content-type: text/plain}` → `application/json, text/plain`, which the
port DOES reproduce: Content-Type is passed to `applyAsRecord` as an adapter
literal (`f9c0b54`); `x-goog-api-key` in any spelling is replaced by the record
value, since genai appends the key only when absent (port matches). The gap is
therefore only genai's User-Agent and x-goog-api-client defaults, which the port
never sends (D12). Pinned by `TestGoogleCaseCollidingModelUserAgentWins`.

**D11 — an empty or whitespace-only User-Agent vanishes in Go; pi sends it
present-and-empty.** pi sends `User-Agent: ` for `""`, `" "`, `"\t"` on all five
ported adapters (measured at `8676a0dcd` with @anthropic-ai/sdk 0.124.0, openai
6.40.0, genai 2.21.0; both openai loops re-measured at `2b0a123de` under openai
7.19.0, unchanged). Since `8c4f08f` every header value is trimmed as fetch's
`Headers` trims it, so the whitespace-only values become `""` too, and both
net/http's HTTP/1 writer and its HTTP/2 encoder drop an empty User-Agent. NOT
fixable through `http.Header`, and RFC 9113 forbids a raw `" "` over HTTP/2
anyway. Pinned by `TestEmptyUserAgentIsDroppedEntirely` (its two `""` rows; the
whitespace widening is documented in its comment, not pinned).

**D12 — base-UA substitution class, and no `x-goog-api-client` at all.** Once a
deletion marker removes pi's user agent, the runtimes substitute different
transport defaults (`Go-http-client/1.1` vs undici's `node` vs
`google-genai-sdk/2.21.0 gl-node/<v>`). Separately, the port sends no
`x-goog-api-client` header at all on google requests. Since `a328aa89a` this row
also owns google's case-variant marker: opts `{user-agent: null}` folds pi's
record to `undefined`, so pi's wire carries genai's own agent and the port's
`Go-http-client/1.1` (`TestUserAgentMarkerBeatsPiDefault`, weak assertion). The
request headers undici's fetch adds by default are the sibling class, K22. **This is why the marker tests assert only
that pi's own agent did not survive rather than asserting a literal — that weak
assertion is deliberate and must not be "tightened."**

**D110 — the detailed User-Agent names the Go runtime.** pi's
`formatUserAgent` writes `pi/<version> (<platform>; node/<process.version>;
<arch>)` (or `bun/<v>`, or `pi/<version> (browser)` outside both); the port
writes `go/<version>` in the runtime slot (`go/1.26.4` for go1.26.4) and keeps
Node's spelling for the other two (`win32`, `x64`, `ia32`), so only that token
differs from pi's string (`ai.FormatUserAgent`, upstream `adc5fa9f8`). The
port has no node runtime to name, and claiming one would misreport the client;
`TestIdentityHeadersMatchPi` swaps pi's slot for the port's before comparing,
and `TestFormatUserAgentDetailed` pins the shape.

**D111 — `ClientIdentity.Version` is a string whose empty value is unset.**
pi's `version?: string` lets an explicit `""` override a merged version and
print `pi/ (…)`; the port cannot tell `""` from absent, so an empty version
falls through to the identity beneath or to `ai.PiAIVersion`. Nothing sets an
empty version on purpose; `TestClientIdentityFunctionsMatchPi` skips exactly
the two captured cells that do.

**D113 — Anthropic message threads (`a758f3ae4`): what the port treats as no
session, and how it fingerprints a thread's prefix.** Measured against pi's
adapter at `a758f3ae4` over 65 scenarios (62 byte-identical): (1) an empty
`SessionID` is no session, so `""` never opens a thread, where pi keys one by
`""`; (2) the prefix digest is SHA-256 over messages decoded and re-marshaled
with sorted keys, so a request whose messages differ from the last one only in
JSON key order (an `onPayload` that reorders keys) continues the thread where
pi starts a new one — the server holds the same messages, so the continue is
valid, and the port never continues where pi would not; (3) a reply with an
empty response id is not recorded, where pi records it and spends one rejected
`continue` before resending as `create`; (4) `messages` that an `onPayload`
turns into a non-list goes out as a new thread and is not recorded, where pi's
spread throws (unreachable: the server rejects such a body); (5) the body's
`thread` key sits where the port's sorted body puts it, not last.
`ai.CleanupSessionResources` joins its cleanups' errors after pi's
`AggregateError` text, and a panicking cleanup propagates.

**D114 — grep, find and ls emulate rg and fd (`8da141c2a`, `676af1d77`).** The
port has no rg: grep walks and matches in Go and reads each file through
`GrepOperations.ReadFile`, which upstream removed with its own read and the
port keeps as its only read (so a huge file is still loaded whole, the OOM
upstream #9276 fixed). Upstream `244e5f5db` restored `readFile` as an optional,
deprecated member grep never calls; the port's is still called, and a nil one
reads local files as pi's ripgrep does (`0a88b30`). Since `463b8f893` pi
matches Windows path patterns with minimatch (fd lists every entry), which also
expands `{1..2}`, accepts `[[:alpha:]]` and lets a trailing `/` match
directories; the port keeps fd's glob on every platform (decided: no minimatch
port for syntax fd itself rejects on POSIX), and its smart case tests for an
upper-case rune where pi compares with `toLowerCase()` (titlecase runes only). Its output matched pi's real tool with real rg 14.1.0
over 400 random context/limit cases and the review's fixture sets. Decided
differences: find does not reproduce pi handing fd an unparsable
`--max-results` (`String(limit + 1)` prints `1e+30` for a limit of 1e30, and fd
rejects it) — the port clamps and lists; and find sorts and keeps every result
where pi's fd branch stores up to the byte cap (same output and totals).

**D115 — connection errors' causes are rendered from Go's net errors
(`4c992154d`).** pi appends the deepest `cause` of a connection-level failure
(`withCauseDetail`); the port has no undici, so `ai/providers/fetch_cause.go`
renders what Node would put there from net/http's errors — measured against
openai 7.19.0 and @anthropic-ai/sdk 0.129.0 over node 22's undici 6.29.1 and
re-measured on undici 8.12.3 with pi's own dispatcher (`http-dispatcher.ts`):
ECONNREFUSED/ENOTFOUND/ECONNRESET, `other side closed (UND_ERR_SOCKET)`,
`terminated: …`, the connect and headers timeouts, TLS verification codes,
zlib and `bad port` (undici's blocked-port list now applies to the port's own
client, not to an injected one, as in pi). Decided differences: a hostname
whose several addresses all refuse reports the first address's error where
undici reports `AggregateError (<code>)` (dual-stack `localhost`); a connect
timeout names `attempted address: <url host>:<port>` where undici names
`attempted addresses: <ip:port>, …` once DNS returned several, and says
`timeout: 10000ms` although Go's dial timeout is 30s; a response that is not
HTTP keeps net/http's words where llhttp's `HPE_*` texts cannot be told apart;
a TLS name mismatch and other failures with no Node rendering keep the deepest
Go error's text; an injected `HTTPClient`'s error is walked by Go's
`Unwrap` (the first of a joined error); and a proxy's non-200 CONNECT reply
keeps net/http's reason phrase where undici says `Proxy response (407) !== 200
when HTTP Tunneling (UND_ERR_ABORTED)` — Go's transport keeps no status code. The replay oracles' errorMessages for these rows come from a node 22
recapture (`testdata/*/cause-detail-4c992154d.json` overlays, each entry
asserted to be the node-26 capture's message plus `": <cause>"`).

**D13 — `StreamOptions.HTTPClient` does not carry `TimeoutMs`.** An injected
client bypasses `sharedClient`, so `TimeoutMs` does not apply. pi keeps its
timeout under an injected fetch because its SDKs apply it outside fetch, whereas
Go expresses it as `ResponseHeaderTimeout` on the transport being replaced. On
the port's own client the three providers that honour `TimeoutMs` through
`sendWithRetry` (anthropic, openai-completions, openai-responses) wait for
headers until the first of `TimeoutMs` and undici's headersTimeout
(`undiciHeadersTimeoutMs`, 300s), as pi's fetch does (`49bf984`, measured at
`2b0a123de`). When undici's fires first, both openai loops fail with openai
7.19.0's `Request timed out. Node.js fetch timed out waiting for response
headers; configure a matching undici fetch and fetchOptions.dispatcher with an
Agent whose headersTimeout is at least the SDK timeout.` and anthropic with
`Request timed out.`. A tie is the SDK's own timer, which starts first
(`Request timed out.`); undici's timers are coarse (about 500ms), so in pi a
`timeoutMs` within that of 300s can go either way. A dial or TLS handshake that
times out is undici's connect timeout, not its headers one. google also routes
through `sendWithRetry` but, like pi's, ignores `TimeoutMs` and waits on
undici's 300s alone (`bb33378`), and so does pi-messages, which calls fetch
itself. pi's CLI installs its `httpIdleTimeoutMs` (default 300s) as undici's
headersTimeout and as the default timeoutMs; `undiciHeadersTimeoutMs` is
undici's own default, fixed. `ProviderRequestOptions.HTTPClient`'s doc points
here.

**D14 — bash child `PATH` lacks pi's bin-dir prepend.** pi's `getShellEnv()`
prepends pi's own bin directory to `PATH`; `coding/tools.go:795` passes
`os.Environ()` verbatim. Pre-existing, never ported.

**D16 — retired 2026-09-17 (`16dda13`).** pi trims with
`String.prototype.trim` (strips U+FEFF, keeps U+0085), `strings.TrimSpace` the
reverse. Every site whose pi counterpart is a trim now uses
`internal/jstext.Trim`/`TrimStart`/`TrimEnd` (node's whitespace set, pinned by
`testdata/whitespace-node.json`); `strings.TrimSpace` remains only where pi's
counterpart is not a trim (the site table is in `16dda13`'s message). Kept as a
row because code comments cite D16 for that rule.

**D17 — session repair is narrower than pi's.** pi repairs an unterminated tail
inside its one shared loader, so read-only loads repair too and merely listing
sessions rewrites files. The port repairs only in `ResumeSession`, so reads never
mutate. Nothing model-visible differs. Upstream's ordering constraint is
preserved exactly — the header validates first.

**D17 addendum — session-version migration keeps the read/write boundary.**
pi's `_loadEntries` migrates a v1/v2 file to v3 in memory and rewrites the file
whenever anything changed, on every open. The port carries both migrations
(`migrateSessionV1ToV2`/`migrateSessionV2ToV3`, `coding/session_store.go`)
behind pi's `if (header)` gate, but `LoadSessionTree`/`LoadSessionMessages`
migrate in memory only and never write; `ResumeSession` migrates and rewrites
before appending. Two unobservable deltas in the rewritten bytes: sorted key
order rather than pi's insertion order (the recorder already writes sorted), and
the v1 id walk registers each generated id in its collision set where pi's
`migrateV1ToV2` never adds to `ids`.

**D19 — auth substrate ships as files in package `ai`, not a subpackage.
DECIDED 2026-09-03: the carve-out stays.** pi keeps auth resolution in
`packages/ai/src/auth/`; the port ships `auth_context.go` / `auth_helpers.go` /
`auth_resolve.go` / `auth_types.go` inside package `ai`, because a subpackage
creates an import cycle with `ai` itself. This is a **named exception** to the
2026-09-03 mirror ruling's "layout mirrors upstream's packages", granted on the
ruling's own clause 4: working around a language constraint is what "Go
affordances" means, and upstream's layout is not expressible here without
restructuring `ai` itself. A mirror-driven refactor of `ai/` will walk into this
— it is an exception, not an oversight.

**D21 — empty-string `namespace` is dropped.** `ai.ToolCall.Namespace` is a
plain `string` with `omitempty`, so an explicitly empty namespace does not
replay on the Responses wire; pi guards on `namespace !== undefined` and emits
`"namespace": ""`. Same class as the `ThoughtSignature`/`ErrorMessage`
precedents. Pinned by `TestResponsesEmptyNamespaceDroppedDivergence`; do not
"fix" without reopening the decision.

**D22 — the skills formatter's fall-through arm is inverted, deliberately.**
pi's `formatSkillsForPrompt` picks its load sentence with
`fileReadTool === "read" ? readLine : bashLine` (`skills.ts:355-368` @
`64eeb82a4`), so anything that is not exactly `"read"` gets the BASH sentence.
`FormatSkillsForPromptWithTool` (`coding/resources.go`) tests
`== SkillFileReadToolBash` instead, so anything that is not exactly `"bash"`
gets the READ sentence. **On both members of pi's union the two are
byte-identical** — no reachable path differs; both arms and the one-argument
default are pinned by `TestFormatSkillsForPromptWithToolBothArms`. They part
only OUTSIDE the union, unreachable for typed callers. **Kept:** Go has no
default argument, so the fall-through arm is also what the zero value lands on,
and pi's documented default is `"read"`. Matching pi's ternary literally would
make an unset field silently mean bash — a worse footgun than an out-of-union
disagreement no in-union caller can reach.

**D23 — the WebP RIFF walk stops on a non-EXIF chunk whose size has the sign
bit set.** pi's `findWebpTiffOffset` assembles the chunk size with JS bitwise
operators, so a declared size ≥ 2^31 is NEGATIVE. On the EXIF chunk itself the
port mirrors that exactly (`int32` size, negative passes the EOF check, payload
read as a bare TIFF block — pinned by `TestWebpOrientation` "chunk size with
the sign bit set", pi = 6 on identical bytes). On a chunk the walk must move
PAST, pi adds the negative size to the offset and walks backwards; with
`0xFFFFFFF8` it lands on the same chunk and spins forever (observed: the
verbatim transcription hangs until SIGALRM). The port returns -1 there —
orientation 1 — because there is no non-hanging value to match. Deliberate.

**D25 — `AssistantMessageEvent.partial` is an event-time snapshot, not pi's
shared live object.** pi's `partial` (types.ts docblock, rewritten by
`5c6655e76`) is "the shared live response-so-far helper": every event points at
the same mutable `AssistantMessage`, so a consumer that buffers events and reads
`partial` afterwards sees the final message. Port emitters pass
`AssistantMessage.Clone()` at push time (`ai/util.go`), so a deferred read sees
the state at that event. Live-consuming code observes identical values; only a
deferred read differs. Deliberate: events cross goroutines here, and a shared
mutable message would make every consumer a data race. Recorded in the
`AssistantMessageEvent` doc comment (`ai/events.go`).

**D61 — the anthropic adapter accepts one credential pi's adapter does not:
`ANTHROPIC_AUTH_TOKEN`.** `8b5899dce` re-attached pi's `assertRequestAuth` to
`streamSimple`, and the port's gate was widened to match its acceptance set —
an api key, or a non-empty `authorization` / `x-api-key` /
`cf-aig-authorization` request header (`hasAnthropicAuthHeader`,
`ai/providers/anthropic.go`). The port keeps a third arm pi's *adapter* has no
counterpart for: it reads `ANTHROPIC_AUTH_TOKEN` from the env inside the
adapter (upstream `24e5cc04`). pi resolves that env var one layer **up**, in the
provider resolver, into exactly the `Authorization: Bearer` header the first arm
already accepts (`8b5899dce:packages/ai/src/providers/anthropic.ts:24-31`), so
**end to end the two accept the same set** — the port's compat path
(`ai.StreamSimple` → `withEnvAPIKeySimple`, which deliberately leaves `APIKey`
empty for this var) simply reaches it later. The sets differ only for a caller
who invokes `StreamSimpleAnthropic`/`StreamAnthropic` directly with the env var
set and no header, which pi's adapter would reject and this one serves. Pinned
by `TestAnthropicStreamSimpleAuthTokenStillAuthenticates`. Do NOT "fix" this by
deleting the arm — that would break the port's own env-key path, which has no
resolver layer to fall back on. **Federation (upstream `a9424cd43`) follows the
same arm:** with `ANTHROPIC_AUTH_TOKEN` and the federation variables both set,
the port's compat path sends the auth token and exchanges nothing — pi's
resolver order end to end (the auth token resolves before federation is
consulted), though pi's own compat `stream()`, which never reads the auth
token, would federate. Pinned by `TestAnthropicFederationAuthTokenWins`.
**Behind the gate, the SDKs' own check (`fc3b432`):** pi builds the request
through the vendor SDK, whose `validateHeaders` runs after pi's gate. A request
whose only credential is a `cf-aig-authorization` header (no key, no
`Authorization`/`x-api-key` deletion marker) passes `assertRequestAuth` and then
fails in `@anthropic-ai/sdk` 0.129.0 with "Could not resolve authentication
method. …", as does an `X-Api-Key` or `Authorization` the caller replaced with
`""` (openai 7.19.0 likewise for an empty `Authorization`). The port runs both
SDKs' checks and fails those requests as pi does (`TestAdapterAuthHeadersMatchPi`,
21 rows). The Models path is unaffected: `cloudflareAIGatewayAuth` hands the
adapter its markers, which satisfy the SDK.

**D63 — a terminal event releases the consumers it did not reach; pi leaves them
pending.** pi's `push` hands the terminal event to one waiter and leaves every
other registered waiter parked until `end()` resolves them with `{done: true}`
(event-stream.ts `push`/`end` @ `96617628e`). `ai/eventstream.go` closes the
remaining waiters as soon as a terminal event sets `done`, so their `Next`
returns `ok=false` immediately. Observationally identical whenever `end()`
follows — which pi's own producers always do — and it diverges only when a
producer terminates via a `done`/`error` event and never calls `End`, where pi
would park those consumers forever. A pending JS promise costs nothing; a parked
goroutine is a leak. This preserves the behaviour the port has had since the
`sync.Cond` implementation, where `Broadcast` woke every consumer and the
`done` check returned them. Deliberate.

### schema (ported 2026-11-02, upstream `packages/schema` at `6536f8012`)

Package `schema` (pi-schema's runtime) and `schema/formats` (its format
checks), behind `ai.ValidateToolArguments`. The authoritative lists are the
package docs (`schema/doc.go`, `schema/formats/formats.go`); in short:

- **S1 — regular expressions are RE2.** `pattern`/`patternProperties` are
  translated from ECMAScript; one RE2 cannot express (lookaround,
  backreference, a repeat count over 1000, a property RE2 lacks) matches every
  string, as the old validator treated it. Invalid ECMAScript (a duplicate
  group name included) fails `Compile` with V8's message. A pattern the `u`
  flag rejects matches by UTF-16 code unit as upstream's does (surrogates
  mapped into plane 15); with `u`, a lone surrogate in a string is not one
  character to RE2.
- **S2 — a schema that applies itself to one value** (`{"$ref":"#"}`)
  overflows V8 where a value reaches the cycle; Go cannot recover a stack
  overflow, so `recursion.go` finds such cycles: `Errors`/`Parse` return
  `ErrStackOverflow` ("Maximum call stack size exceeded", pi's text), `Check`
  reports invalid, `Coerce` takes the branch as not passing. A value nested
  thousands deep under a recursive schema validates in Go where V8
  overflows.
- **S3 — a failed lazy compile repeats its error** on later calls, where
  upstream's half-built cache throws "slot.check is not a function".
- **S4 — value model:** a `map[string]any` has no insertion order (keys
  listed index-first, then sorted); JS `undefined` is the sentinel
  `schema.Undefined` (2026-11-06, `af79b0c3d`: `{type: "undefined"}` and a
  required property set to undefined need a present-but-undefined value),
  which `Decode` never produces and `Coerce`/`Parse` return only where a
  schema converts to undefined; a bigint is a non-nil `*big.Int` (a `big.Int`
  value is not one); the regex cache is not weak; `Errors`/`Coerce`/`Parse`
  return the error upstream throws.
- **S5 — formats:** lone surrogates reach a Go string as U+FFFD (one
  `regex` answer differs); NFC in idn-email/idn-hostname is `x/text`'s
  Unicode 15.0 against Node's 17.0 (20 code points listed in the package
  doc); Node 22's optimized `URL.canParse` Latin-1 misread is not reproduced.
- **S6 — `ai.ValidateToolArguments`** refuses, with an error, a schema that
  coerces the arguments to a non-object (pi returns the value; Go's map
  return cannot carry it), and compiles a decoded tool schema's source text
  while it is unmodified (K41). Members a schema converts to `undefined`
  (TypeBox's `Type.Undefined` from JSON `null`) are dropped from the
  arguments map, as pi's JSON form has them (`{}`); pi returns `{n: undefined}`.
- **S7 — TypeBox extras (2026-11-06, `af79b0c3d`):** `Validator.validate()` is
  Go's existing `Errors` (check plus explain, no coercion, nil when valid);
  `unsafe<T>` and `Static` are type-level (E3); bigint bounds have no helper
  (the bound helpers stay `float64`; pass `Member{"minimum", big.NewInt(0)}`).
  `writeJSON` of a bigint fails with V8's `Do not know how to serialize a
  BigInt`, as `JSON.stringify` throws.

Oracles: `schema/formats/testdata/golden/capture-6536f8012.json` (confirmed by
the 1.5.0 build); src captures at `55a5c6914`, re-verify against the first
build that ships it: `schema/testdata/golden/capture-55a5c6914.json`,
`ai/testdata/validation-errors/validation-errors-55a5c6914.json`,
`ai/testdata/validation-probes/validation-probes-55a5c6914.json`; upstream's
JSON-Schema-Test-Suite run (`schema/conformance_test.go`).

### chord (ported 2026-09-03, upstream `packages/chord` at `64eeb82a4`; service runtime deleted 2026-10-19)

Recorded by the porters and re-verified by independent reviewers, several by
running pi under node against the Go function on identical inputs. Go `chord`
mirrors chord's value layer — `context/index.ts`, `json.ts` and `delta/` — and
imports only `chord/delta`, `chord/internal/jsonvalue` (the strict-JSON rules
both share) and `telemetry` (since `7fedbfa`; upstream's boundary test allows
pi-telemetry since `1402973a9`). The facet and service runtime it also mirrored
was deleted upstream by `0104fef1e` and here by `d202916`; the chord2 runtime
that replaced it is Scope queue row 27.

**D26 — chord core.** Context: chord defines NO Context type, no BACKGROUND_CONTEXT/TODO_CONTEXT, no withAbortSignal/withCancel/withoutAbortSignal/awaitWithContext. Upstream's src/context/index.ts is a TypeScript reimplementation of Go's context (README: "a Go-like context system"); the mirror is context.Context + typed keys. Key[T] is a pointer identity (upstream Symbol), Key.Value returns (T, bool) (upstream T | undefined), WithValue is a generic free function over context.WithValue so T binds at both ends. The upstream toString assertions ("[Context BACKGROUND_CONTEXT].WithValue(first)...") are context-implementation internals and are not mirrored; Key.String() returns its name so Go's own ctx.String() reads sensibly. **Telemetry member (`48909d987`, `2ec55d808`; `7fedbfa`):** upstream's `Context.telemetry` (always a `TelemetrySpan`, `NOOP_TELEMETRY_CONTEXT` by default) is a value under an unexported `Key[telemetry.Span]`, read through `chord.Telemetry(ctx)`, which defaults to `telemetry.NoopContext`; `WithTelemetry(ctx, span)` and `TraceIn(ctx, options, fn)` mirror `withTelemetry` and `traceIn`.

**D30 — chord core.** IsValue and CopyJSON (`chord/internal/jsonvalue`, which draft placements share) are one Go spelling of strict JSON. Every Go numeric kind is a number, and so is a json.Number (JS has one number type); only finite ones pass; []byte is rejected (upstream rejects Uint8Array; encoding/json would base64 it); structs are rejected as class instances; pointers/funcs/chans/complex have no JSON form; any string-kind map key is an object key, and a typed slice, array or map copies to the plain one. No depth limit since `19a0361be`: a cycle is refused by an ancestor set keyed by a map's header, or a slice's backing array plus its length — a descendant equal to an ancestor in both is the same array, so the key is sound (the claim this row used to make, that no visited set could be, was wrong). Go has no undefined, so upstream's `{omitted: undefined}` case is pinned as an object holding a non-JSON member (a func), and copyJson's `omitUndefinedProperties` has no Go form. A `*delta.Draft` is not a value to CopyJSON, where pi's copyJson reads a proxy through its traps; placed in another draft, a draft is copied as it holds its content now.

**D31 — chord core.** Value is `type Value = any` (alias), so a decoded tree already is one; IsValue is the contract check. Upstream JsonRepresentation<T> is a type-level mapping with no Go form and is not mirrored.

**D35 — chord/delta.** `chord/delta` — a path segment that is neither a string nor an integral number (null, bool, object, 1.5) is refused by ParseOp/ParseWireOp/Path.UnmarshalJSON as an ErrInvalidOp-wrapped shape error; upstream's assertSafePath throws UnsafePathError(seg) for it. Both refuse before any walk; only the error class differs, because such a value is not a Seg in Go (Seg is sealed to Key and Index). A negative or unsafely large integer IS an Index, decodes, and fails Validate as *UnsafePathError exactly as upstream.

**D36 — chord/delta.** `chord/delta` — an integral number of any magnitude parses (Number.isInteger(1e300) is true): a "t" count and "p" index/remove saturate to math.MaxInt, and apply clamps them against the value's length, so the outcome equals pi's slice(1e300) / splice(0, 1e300) / splice(1e300, 0, x) (truncate-all, remove-all, append). Two residuals: (1) an Index beyond 2^53 is refused by Path.Validate as *UnsafePathError — pi's own class when the parent is an array (assertIndexInRange), but where the parent is an OBJECT pi writes the property spelled by String(n) ("1e+300") and Go refuses instead, since no double spells that address exactly and an int cannot spell "1e+300"; (2) a "#" id beyond 2^53 is refused (ErrInvalidOp) where pi's decoder would define it — pi's encoder counts ids up from 0 and can never emit one. A saturated count re-marshals as 9223372036854775807, not 1e300; no pi producer emits either.

**D37 — chord/delta.** `chord/delta` — Path.String/PathError text escape U+2028/U+2029 as `\u2028`/`\u2029` (Go's encoder) where JSON.stringify writes the raw characters. The codec dictionary key stays injective and the wire bytes decode identically; only error text differs.

**D39 — chord/delta.** `chord/delta` — Apply[[]any](nil, []Op{Splice{...}}) splices an empty array and returns the items where pi's apply(undefined, [p]) throws PathError []: a nil Go slice is a legitimate empty array (and a Replace could carry one). Apply[any](nil, …) and a nil map root DO fail as pi does. A stream missing its base batch is therefore caught by an any- or map-typed replica but absorbed by a []any-typed one.

**D40 — chord/delta.** `chord/delta` — (1) upstream splits inserts into 10,000-element splice(...items) calls because a JS spread is bounded by the engine's argument-count limit; slices.Insert takes any count (pinned by the 300,000-item case). (2) upstream writes with Object.defineProperty and reads with Object.hasOwn so an inherited accessor never runs; a Go map has no prototype, so m[k] = v is the whole story; ReservedSegments are still refused because a Go producer's ops reach TypeScript replicas. (3) a "t" that splits a surrogate pair leaves U+FFFD where pi holds a lone low surrogate no Go string can carry; U+FFFD is what encoding/json makes of that value crossing the wire, so later counts agree (one unit either way).

**D41 — chord/delta.** `chord/delta` — `Overlap(a, b, scan)` is exported as upstream's `overlap` is; its optional `probe` and `maxCandidates`, which no caller in pi passes (diff.ts and delta.test.ts give three arguments), are fixed at their defaults, 64 and 8. It counts scan, probe and result in UTF-16 code units, pi's unit and the unit a "t" count carries; the search runs on bytes with the head/tail boundaries translated, and the pair-splitting cuts pi's units produce (a head ending in a lone high surrogate, a tail opening with a lone low one) are reproduced by a same-high-surrogate check on the following rune and by starting the tail after the split pair. 37 inputs pinned against pi under node (TestOverlapMatchesUpstream, re-checked at `9a139c62b`), including those cuts. The two sides can only differ on strings one of them cannot hold: a Go string with invalid UTF-8 (each bad byte counts one unit) or a pi string with a lone surrogate — neither is a JSON value.

**D42 — chord/core.** IsValue rejects a fixed-size [N]byte as well as []byte. Upstream's only oracle is the Uint8Array case, which maps to []byte; a Go [N]byte has no upstream counterpart (encoding/json would write it as a number array, not base64). The port treats every byte container as a binary blob rather than an array; unreachable from the wire, no test pins it either way, so the reviewer's narrowing mutation survives by design rather than by gap.

### chord/delta immutable tracking (ported 2026-09-23 at `9a139c62b`; the overlay tracker 2026-09-25 at `9e70c3d50`)

Upstream replaced the diff-based tracker with an overlay (`d5cba1d97`): `track(initial)` takes ownership of the root in O(1), `beginChange()` opens an overlay whose nodes record writes, deletions and structural edits, `prepare()` emits the ops those records mean — without diffing — and materializes the revision, `adopt()` swaps the root and stales every competing change. `diffRevisions` stays, unused by the tracker. The oracle is `chord/delta/testdata/upstream_delta.json`, captured by `testdata/capture.mts` from pi's own `packages/chord/src/delta` at `d2e7d8b7c` (recaptured with `091bcc099`'s append path, `4b8f194`; every record of the `9e70c3d50` capture byte-identical; no npm build carries either; **recaptured 2026-11-27 at `ca4badd82`**, `407e6f3`/`64e9e68`, after reproducing the `a92283056` capture byte for byte under node v22.23.5 — the shifted-window fast path, 1,291 diffs in all, the 1,007 new `shift-*` entries generated by name on both sides: windows shifted down and up by 50, a 50-row rotation, windows of 50 and 500, 2×500 random shifts with pi's high-bit LCG, and both edited rotations): 284 diffRevisions pairs (upstream's state-diff suite, 120 random identity-sharing arrays, the op cap, the anchor and semantic-table budgets, and the snapshot threshold and each cost term at pi's flip point), 119 tracker/draft scenarios, 17 generated cases (dense regions, the op cap, a 20,000-op queue, fragmentation, 100,000-item inserts, an append to a 10,000-item array, a whole-root replacement), state-fuzz's 100 seeds × 100 steps, and 20 random scripts over every draft operation. Every batch is compared byte for byte: a tracker's in pi's own order, a diff's modulo D69.

**D69 — chord/delta.** Object member order, in the diff. JavaScript enumerates an object's keys integer-like first (ascending), then in insertion order; a Go map keeps none, so `DiffRevisions` visits a revision's members — and `Draft.Keys` lists them — integer-like first, then by UTF-16 code unit: the order of an object whose keys were inserted sorted (`Draft.Keys` lists the string keys a change adds after them, in the order it added them, as pi does). Where pi's insertion order differs, a diff lists the same member ops in a different order (sets, then deletes, on both sides; nothing else moves) — upstream's own state-diff case "emits sets and deletes" is one (`change` was inserted before `add`). A tracker's batches are not affected since `d5cba1d97`: the overlay emits in the order the change made its edits, which the Go overlay keeps (`chord/delta/ordered.go`), so they match pi's op for op, in pi's order. encoding/json marshals a payload's members in a third order, byte order (`{"10","9","a","｡","😀"}` in that order, where `Draft.Keys` gives `9 10 a 😀 ｡`), so a pi replica decoding a Go payload inserts them in byte order. The replica is the same value either way. Not fixable without an ordered object in the port's value model, which has none (`chord.Value` is `any`, D31) and adds none, since a replica is the same value either way; the golden records pi's own diff order as `raw` beside Go's.

**D70 — chord/delta.** The draft is methods, not a Proxy; doc.go maps each trap to its method. Consequences: a write through a settled draft returns `ErrDraftSettled` and a read panics with it (pi throws a TypeError from both); `Has` on an array sees its indices and `"length"`, not `Array.prototype`'s members (`"push" in draft` is true in pi), and `Get` of a named key on an array reads nothing where pi reads the prototype's; `Pop`/`Shift` return `(value, present, err)` where pi returns undefined; an array method on an object draft fails with upstream's "Array mutator called on incompatible receiver" (pi's text for a borrowed mutator), and `SetLen` on an object draft is refused (pi's `obj.length = n` writes a member, as `Set("length", n)` does here); `Splice` always takes a start and a count, so upstream's zero- and one-argument forms have no Go spelling; Go has no undefined, so `Set(k, nil)` writes null where pi's `draft.k = undefined` deletes (that is `Delete(k)` here); a numeric Go key is the key its integer spells, and an integral float past int64 saturates (`Set(1e21, v)` writes `"9223372036854775807"` where pi's `draft[1e21]` writes `"1e+21"`); `Change.State` still returns the draft after the change settles, where pi's getter throws, and fails on first use instead; the traps with no Go spelling (defineProperty, getPrototypeOf, setPrototypeOf, preventExtensions, symbol keys, `6966636db`'s `then` probe) have no port. `Get("length")` and `Set("length", v)` on an array are kept, since they are the property they spell; `Set` converts `v` as ArraySetLength does (ToNumber: null 0, booleans 0/1, strings by StringToNumber, arrays through their string form, an object with a "toString" member a TypeError), pinned by 64 assignments captured from pi.

**D71 — retired 2026-09-25.** Upstream stopped freezing revisions (`d5cba1d97`: immutability is an ownership contract, nothing is frozen or copied), so applying a tracker's batch with the mutable applier writes into its revisions in pi as in Go; doc.go (Streams) directs in-process consumers to `ApplyImmutable` on both sides' terms.

**D72 — chord/delta.** Container identity. `===` on containers is a map's header address, or a slice's backing array plus its length; an empty slice with no capacity — every `[]` encoding/json decodes, each its own array in pi's `JSON.parse` — has none, since Go gives every one the same zero-size address. The overlay therefore finds the node of a container read from the revision by its slot (member key or entry index), not by identity, so two such empty arrays stay two drafts (TestDraftEmptyArraysAreDistinct, red with identity keys); a container a change placed is its own copy, allocated with capacity at least one, and is found by identity. `DiffRevisions` treats an identity-less array as identical to nothing, so decoded revisions align exactly as pi's do (golden "parsed empty arrays …"). Two residuals of `DiffRevisions` over values a Go caller builds by hand: one empty `[]any{}` shared by both revisions is one array in pi but identical to nothing here (give it capacity, `make([]any, 0, 1)`, as the golden's `$ref` does — "a shared empty array …"), and two headers over one backing array with one length are one array here where pi would hold two. Either can change which elements anchor an alignment, never the replica. A value with no JSON form handed to `DiffRevisions` matches nothing.

**D73 — chord/delta.** 32-bit lengths. Growing an array's length past 2^31 - 1 fails on a 32-bit build with an error naming the limit, where pi's arrays reach 2^32 - 1; indices, keys and wire addresses past 2^31 otherwise mean the same as on a 64-bit build (`Index` and `PathID` are int64). Growth inserts nulls in both, materialized in both since `d5cba1d97`.

**D74 — chord/delta.** `Draft.Sort` sorts its entries with `slices.SortStableFunc`; V8 runs TimSort. Both are stable, so a consistent comparator yields the same order and the same ops, but the comparator is called on different pairs a different number of times — measured under node, 5 descending ranks take 8 calls in V8 and 10 in Go, 5 ascending 6 and 4, 2 elements one each. A comparator with side effects agrees only as far as its calls do: a write inside an element stays, a write over an element is put back when the sort ends, and a comparator that restructures the array leaves duplicated entries as copies — each pinned by a golden comparator that does the same thing on every call (write, unshiftOnce). A comparator that prepares or aborts its own change, or adopts a competitor, is out of contract upstream (README: unspecified; pi throws an internal TypeError on the first two); Go's Sort returns `ErrDraftSettled`. The nil comparator is JavaScript's default order, each element's `String()` in UTF-16 code units, taken once before sorting, which matches V8 exactly: with two or more elements every one is compared, so an element with no string form (an object with an own "toString" member, directly or inside an array) fails the sort with pi's TypeError whichever pair V8 would have compared first, and the array is left untouched either way.

**D75 — chord/delta.** Go values in, JSON values out. Track and PrepareReplace take the root as it is, in O(1), as pi does — a nil map or slice root is null; since `a92283056` a change of a scalar or null root opens and prepares or aborts untouched and a replacement may be a scalar or null (`["r", v]`), while every use of such a draft is refused with ErrScalarRevision: otherwise the root must already be strict JSON in the representation encoding/json decodes (float64 numbers, []any, map[string]any, no nil map or slice — encoding/json writes one as null, which a replica cannot hold members of — and no container reachable twice), and one that is not has unspecified behavior, as in pi. `chord.CopyJSON` makes exactly that representation from any Go value; `chord.IsValue` accepts more (aliases, other numeric kinds, typed and nil containers), so it is no check for a root. Every value a draft places is copyJson's copy (D30): any Go numeric kind or json.Number becomes a float64, a typed slice, array or string-keyed map the plain one, a typed nil container an empty one, and anything else is refused with pi's copyJson text before the draft changes. The Go errors also name the offending type, and a map is walked in key order, so that of several bad members the one reported is always the same.

**D76 — chord/delta.** Not ported: `delta/revision-validator.ts`'s `JsonRevisionValidator` (`d5cba1d97`). Its one caller, `services/state.ts`'s `ReplicatedStateReplica`, went with `0104fef1e`: at `d2e7d8b7c` the file survives with no caller in `packages/chord/src` (only `test/delta-traversal.bench.ts` imports it) and no export (`./delta`'s `index.ts` does not re-export it), and `src/state.ts`, the renamed replicated state, holds no replica. So there is nothing to mirror (C2). Port it with its first caller, which would land on Scope queue row 27. `value.ts` (the `JsonRevisionStore`) and `draft.ts`'s `produce` helpers are gone upstream, and so is their Go.

**D112 — chord/delta: the draft of a scalar or null root is refused.** Since
`a92283056` pi opens a change of a scalar or null revision; the port does too,
but refuses every use of its draft with `ErrScalarRevision` (reads panic, writes
return it). Measured 2026-10-28 with pi's `track()` at `a92283056`: pi's draft
writes on such a root emit ops its own `applyImmutable` rejects (`applyImmutable(1,
[["s",["x"],1]])`, `("ab", …)` and `(true, [["s",["0"],1]])` all throw
`unresolvable path: []`), so the tracker adopts a value no replica following the
ops can reach (for `"ab"` with `d.x = 1` the value `{"0":"a","1":"b","x":1}`
and the ops disagree), and reads answer from the Proxy's empty target (`"x" in
d` false, `Object.keys("ab")` `["0","1"]`). It is outside pi's own contract
(`track<T extends object>`). **Only this is refuted-by-default:** opening,
preparing, aborting and staling such a change, and `PrepareReplace` with a scalar
or null (`["r", v]`), follow pi and are pinned by the `scalar root changes`
oracle scenario.

### coding shell exit status (ported 2026-09-18, upstream `a8b3dd199`)

**D68 — coding/execenv.go + coding/tooloperations.go.** A shell killed by a
signal **Node cannot name** is a FAILED command in the port (128 + the signal
number) and a SUCCESSFUL one in pi. pi reads Node's `close` event rather than
the raw wait status, and `??` falls through only on null/undefined: for a signal
outside Node's own 31-entry `os.constants.signals` table — **7 (SIGEMT) on
darwin, the realtime signals (34–64) on Linux** — Node reports
`code: 0, signal: null`, so `code ?? (signalCode ? 128 + … : 1)`
short-circuits to `0` and `bash.ts`'s `exitCode !== 0` test passes the
termination off as a clean exit with whatever partial output the command
produced. Measured under node v26.4.0 on darwin: `printf 'before\n'; kill -EMT $$`
→ `close(code=0, signal=null)` → pi exit code **0**, tool SUCCESS; the port
returns **135**, tool FAIL. Named signals agree on both sides (KILL 137,
TERM 143, ABRT 134).

**Kept deliberately, against pi's observable behaviour and with pi's stated
intent.** `a8b3dd199`'s own commit message is "Use the standard shell convention
so callers do not mistake the termination for a successful command" — which is
exactly what pi fails to do here, because Node's table, not pi's logic, decides.
Reproducing pi would mean importing an accident that reports a killed command as
successful, in the one commit whose purpose was to stop doing that.

**Worth stating plainly: `a8b3dd199` is what introduced this gap.** Before it
the port returned a nil exit code for every signal and the tool treated that as
success, so it agreed with pi on the unnamed case by accident too. The port
traded agreement on a rare case for agreement on the common one, and this row is
the record of that trade rather than a claim that the two now match. Pinned by
`TestLocalBashOperationsUnnamedSignalStillFails`. Revisit if upstream ever reads
the raw status or widens its table — the port would then simply match again.
Since `8562bcf66` a non-zero exit is an error RESULT rather than a thrown error
on both sides, and the divergence carries into its structured content: for the
unnamed signal pi reports `exit_code: 0` on a success, the port `exit_code: 135`
on an error result.

**D77 — `ai.Model.Type`: an explicit JSON `"type": ""` reads as chat.** Go's
zero value must mean chat (every hand-built `*Model` literal is a chat model),
and a string field cannot tell `""` from absent. pi's `getModelType` is
`model.type ?? "chat"`, so an explicit `""` stays `""`: `assertChatModel` throws,
`isModelType(chat)` is false, and `hasKnownModelType` drops the model from stored
and fetched catalogs. pi-generated data never holds it (its model-data
validation rejects any type outside chat/image/classifier); only a host
`ModelsStore` or hand-written JSON can. JSON `null` is safe — both read it as chat.

**D78 — `Models.GetAllAvailable`'s fallback for a handwritten provider.** pi keeps
every model of `getAllModels()` when the provider has no `filterModels`; the Go
`Provider` interface always has `FilterModels`, so the fallback always filters
chat ids through it. A handwritten provider without `AllModelsFilterer` whose
`GetAllModels` lists a chat model its `GetModels` does not: pi keeps it, Go
drops it. `CreateProvider` providers are unaffected (`FilterAllModels`
reproduces pi's branch). Documented on `ai.AllModelsFilterer`.

**D79 — `ModelsError` with a cause whose message is empty.** pi's
`withCauseDetail` uses `formatThrownValue(cause)`, which is `message || name`, so
an `Error("")` cause appends `: Error`. A Go error has no name; nothing is
appended. The rest of pi's message rule is exact since `06b134a` (no code
prefix, cause appended only when not already contained, `jstext.Trim`).

**D80 — response-header records on the wire: pi's CLI speaks HTTP/1.1 through
undici, the port negotiates HTTP/2 and reads through net/http.** pi's
coding-agent pins HTTP/1.1 for every provider (`http-dispatcher.ts`
`allowH2:false`); the port's `sharedClient` negotiates h2 with TLS hosts, so on
real traffic `onResponse`/`sdkHttpResponse.headers` records differ in hop-by-hop
headers (`transfer-encoding: chunked`, `connection`). Over HTTP/1.1, net/http
also consumes headers before any record sees them: a `Connection` header holding
`close` in any case becomes a lone `close`, `Transfer-Encoding` comes out
lowercase `chunked`, `Trailer` names come out sorted and canonical, two equal
`Content-Length` lines are merged (undici fails `fetch failed`), and transparent
gunzip deletes `Content-Length` (restored for google, which now undoes its own
codings). `responseHeadersRecord` (anthropic, pi-messages) and
`googleSDKResponseHeaders` restore what can be restored; the rest are tagged
divergence scenarios in `ai/providers/testdata/google-stream-events` guarded by
`TestGoogleDivergencesStillDiffer`. A joined request value with an empty
contribution differs in bytes only (`Bearer k, ` on pi's HTTP/1.1 wire, `Bearer
k,` over HTTP/2). Forcing HTTP/1.1 for every adapter is the fix if this ever
matters; it is a transport change for all providers, not taken this cycle.

**D81 — google offers only `gzip, deflate`.** Since `a5a1f96` google undoes its own
content codings, as undici does, and sends undici's cleartext value
`Accept-Encoding: gzip, deflate` unless the caller names one. Over https undici
offers `br, gzip, deflate, zstd`; Go's standard library has no brotli or zstd
decoder, so the port never offers them, and a caller who asks for one gets a
hinted error. Taking them would be an E2 consult; nothing needs it.

**D82 — JavaScript values no Go field can hold (representation class).** Where
pi stores a wire value as it came and the port has a typed field: google usage
counts sent as strings (pi `"2"+1` = `"21"`), fractional or infinite counts,
a numeric `responseId`, a non-string text delta, non-string tool-call
id/name/thoughtSignature and non-object args; openai-completions tool-call
ids/names that are not strings (`String()` is stored; `[]` and `[""]` are truthy
in pi and `""` here); `parseStreamingJSON` results that are not objects (pi keeps
`12`, `"x"`, `[1]`, `null` as the arguments; the port has `{}`), non-finite
numbers (held as nil; the persisted bytes match, since JSON.stringify writes
null) and half a surrogate pair (U+FFFD); a pi-messages event with no
`contentIndex` carries `ContentIndex -1` where pi's event has none (every other
index pi now refuses, `89c921d8b`, and so does the port).
anthropic text, thinking and signature that pi holds as a number (a numeric or
boolean seed plus non-string deltas, `f19e982`) are held as their String(); after
a block's stop, `undefined + <number>` makes pi's partialJson NaN, which only
non-object arguments show.
Each measured row is a tagged scenario in the capture oracles
(`ai/providers/testdata/{google-stream-events,openai-stream,streaming-json,pi-messages,anthropic-sse}`);
the observer (`OnProviderStreamEvent`) still sees pi's value. A pi-messages `toolcall_end` carrying a tool-call key outside pi's `ToolCall`
type (a gateway's extra) loses it here, where pi keeps it through
`Object.assign`; a null or non-string `argumentsError` persists as `""` or its
JS string where pi keeps the raw value (validation outcome and text identical;
`e12b8e6`).

**D83 — port limits pi does not have.** Each fails with a hinted error: an
openai or anthropic SSE line past 16 MiB (`maxOpenAISSELine`,
`maxAnthropicSSELine`), openai stream JSON nested past 10,000 levels
(encoding/json's limit; `jstext.JSONSyntaxError` recurses per level too), which
fails with the port's hinted error whether pi's JSON.parse would read it or fail
it with openai 7.19.0's `Error reading response: malformed server-sent event
JSON.`, a response body
that returns no data and no error 100 reads in a row, where pi's reader would
wait forever (`progressReader` in `ai/providers/body_progress.go`,
`maxEmptyBodyReads`, on the openai, anthropic, pi-messages and google SSE
readers alike: `the <provider> response body returned no data and no error 100
reads in a row; this is a port guard against a broken body reader, report it
with the provider: multiple Read calls return no data or error`, wrapping
`io.ErrNoProgress`). And JSON repair (`87f9a3641`): should Go's decoder ever refuse a text
V8's `JSON.parse` accepts, the `argumentsError` is the decoder's error plus
"(JSON.parse accepts this text; report it as a port bug)" — not observed over
the 5,500-input capture.

**D84 — an openai-completions error whose `metadata.raw` cannot be stringified.**
pi's completions catch block throws inside itself (e.g. `{toString: 1}`) and its
stream never ends: for an SSE error chunk and, since the completions HTTP path
follows pi (`b9de81e`), for a non-2xx response too (measured at `2b0a123de`: no
end after 3s, an unhandled `TypeError: Cannot convert object to primitive
value`). A hang cannot be ported. The port ends the stream with the message and
does not append raw (`openai_stream.go` `metadataRaw`, `errors.go`
`formatCompletionsHTTPError`).

**D85 — a failure later in the chunk that ended a gzip member (google).** node's
zlib works one body chunk at a time and drops a whole chunk's output on a
failure anywhere in it; Go's decoders hand output over as they go, so a complete
member's events reach the callback before a corrupt next member in the same
chunk fails the read. Both end `terminated`. Tagged in the google capture.

**D86 — undici reads one HTTP chunk at a time; Go reads everything buffered.**
A bare-JSON google error sent in the same TCP segment as an event makes pi throw
the SDK's ApiError and the port fail `Incomplete JSON segment at the end`.
Tagged in the google capture.

**D87 — node v26's streaming TextDecoder can drop a U+FEFF after a character
held across reads at a stream's start; the port decodes as the Encoding
Standard does.** node's UTF-8 fast path decodes the rest of a read that
completes a character held from earlier reads with `ignoreBom || prefix`, a
Uint8Array where the binding keeps a mark only for `true`. So while no text has
been decoded yet, a U+FEFF leading that rest is dropped as if it began the
stream: `EF | BB BF EF BB BF 78` reads `x` where one read gives U+FEFF `x`, and
`E2 | 82 AC EF BB BF 78` reads `€x` where one read gives `€`, U+FEFF, `x`. It
touches every streaming decode in pi (anthropic, pi-messages, @google/genai,
and coding-agent's shell OutputAccumulator, whose display snapshot drops that
U+FEFF while its readFullOutput, one decode of the saved file, keeps it), is
node's bug rather than pi's code, and depends on the node version. The port
follows the Standard (`jstext.TextDecoder`, and anthropic's and pi-messages'
per-line decode); `internal/jstext/testdata/text-decoder` tags these rows
`nodeQuirk`.

**D88 — a custom body's openai read still pending at an abort gets 100ms.**
openai 7.19.0 races each body read against the request's signal, and
JavaScript's event order settles the race: a custom fetch's body keeps its own
error only when it errors its stream before the microtask openai's abort
listener queues — at once from an abort listener, or a microtask later from one
that fires ahead of openai's (on the caller's signal, or added to the fetch's
signal before openai began reading) — and only when that error is not an
AbortError. An error after that microtask (two microtasks on, setTimeout(0),
5ms, 50ms), or none, is dropped: openai ends its reading and cancels the body
at the abort, and pi fails the stream `Request was aborted` (completions, after
closing its open blocks) or, short of a terminal event, `OpenAI Responses
stream ended before a terminal response event`, within a few ms (measured at
`2b0a123de`, node v26.4.0). Go has no such order, as a body answers ctx on a
goroutine of its own, so `openaiAbortableBody` gives a read still pending when
ctx ends `openaiAbandonedReadGrace` (100ms) and takes what it returns by then.
A custom HTTPClient's body that fails within 100ms of the abort therefore
always fails the port's stream with its own error (`context.Canceled` aside),
where pi keeps that error only in the cases above; one that answers only to
Close, or not within 100ms, ends the stream as an abort 100ms after it rather
than at once. The stopReason is `aborted` on both sides. A body that answers
the abort with `context.Canceled` at once, as an `*http.Client`'s does, ends the
stream as an abort at once, and the port's own client's body is not raced
(`fetchBody` fails a read at once when ctx ends). The grace serves
stream-abort's rows `a custom fetch's body fails once the signal aborts` (its
body fails at once from a listener on the caller's signal; with the grace at
zero the row flakes) and `a custom fetch's body hangs, ignoring an abort while
a read is pending`.

**D89 — `TimeoutMs` zero is unset.** pi passes any defined `timeoutMs` to the
anthropic and openai SDKs (`options?.timeoutMs !== undefined`), and they treat
an explicit `0` as an immediate timeout (pi's own CLI sends int32 max to mean
"no timeout" for that reason, #5294); the port's `TimeoutMs` is a plain `int`
whose zero means the SDKs' default (`retryFromOptions` maps anything not
positive to 600s). An explicit zero cannot be expressed without making the field a
pointer, and it would only reproduce a configuration that fails every request.

**D90 — RETIRED 2026-11-25.** It recorded that the port failed a shell call
whose full output could not be saved ("could not save the full command output:
<cause>; point TMPDIR …", `da98715`) where pi crashed or hung. Upstream
`943a99e3c` (#12452) and `8209929fb` (#12461) made pi stop crashing: the call
succeeds, the truncation note ends "Could not save the full output: <error>",
`details.fullOutputError` and the structured `full_output_error` carry the
cause, and the full output falls back to the retained tail. The port follows
(`223a6a8`, `38540ee`), so the divergence is gone; the error's own text is K54.

**D91 — telemetry's instrument cache holds one slot.** pi caches the four
request instruments per metrics capability in a WeakMap. Go has no ephemeron
map: any map holding the instruments would pin the adapter they record into,
and with it, for an `InMemoryContext`, every recorded span. So
`ai.instrumentsFor` keeps one slot, holding the last capability; a program that
alternates between adapters re-creates the instruments at each switch, which
only an adapter counting its factory calls can see. The no-op capability never
takes the slot, and a capability that is not comparable is not cached. With one
adapter per host, the normal shape, the result is pi's. The slot's two costs
are on its comment (`7d7826f`): it keeps the last adapter, and what that adapter
recorded, alive until another takes the slot; and it compares with `==`, so
equal values of a comparable value type share one entry where pi's WeakMap
keeps one per object.

**D92 — telemetry's shape in Go.** (1) pi's optional `metrics?`/`propagation?`
members are `Context.Metrics()`/`Propagation()` methods that return nil when the
capability is absent, so a tracing-only adapter adds two one-line methods. (2)
`RecordedSpan.ParentID` is 0 for pi's null, and `InMemoryContext.Measurements()`
is pi's `getMetrics()`, since `Metrics()` is the capability accessor. Since
`d9025a5f5` carrier identifiers are unchecked, and an extracted own-scope carrier
whose span is not a safe integer, or is `""`/`"0"`, also reads 0 — pi records
`Number(span)` there (0, a fraction, NaN, Infinity); that input is unspecified. (3)
`StartSpan` is callback-scoped, so a traced request runs the span's callback on
a goroutine that hands the span back and waits for the request to finish; a
stream that never ends keeps that goroutine, as pi keeps a pending promise. (4)
`errorMessage.slice(0, 500)` can end on a lone high surrogate no Go string
holds; `ai.truncateUTF16Units` writes U+FFFD there — one code unit, pi's length,
and what encoding/json makes of pi's value (capture row `error-bounded`). (5)
Whether the request span or the caller's span settles first is scheduling on
both sides (microtasks in pi, goroutines here); upstream's own tests wait
rather than assert it, and the capture does not compare `endSequence`. Go does
not wait for the adapter to settle the request span before delivering, which
would hang a request whose adapter never returns from `StartSpan`. (6) pi's
"unreadable" Proxy payloads (getters that throw) have no Go form. (7) Order
(`156067c`): the observer records each event before the consumer sees it, and
the result before the terminal event and `End`, as pi's lazyStream does, so no
Go consumer sees a result whose telemetry is unrecorded. pi's own lazyStream
test registers a `result()` reaction inside `onEvent` and pins
`["event","resolved","result"]`; Go cannot order a `Result` waiter apart from an
iterating consumer, so both come after `onResult`: `["event","result","resolved"]`
(a pi `await complete()` can see an unrecorded result). (8) An adapter whose
`StartSpan` returns without running its callback (`4cebca3`) fails the request
as pi does — the first event delivered, then an error event and an error
result; a stream without events ends with its own result — with a hinted Go
message where pi's is the TypeError reading `addEvent` of undefined. On a setup
failure pi then never ends the stream, and its `onResult` throw is an unhandled
rejection; Go ends the stream with the setup error and records nothing. (9)
`telemetrytest` (`348aa86`) is pi's `./testing` (`Cases` =
`createTelemetryAdapterConformance`, `Run` = pi README's registration loop), case
for case with upstream since `d9025a5f5` dropped the malformed-input cases; a fixture with nil `Spans` is a non-recording
adapter, checked for behaviour only (how `NoopContext` runs it; pi requires
`getSpans`); recorded values compare as JSON (pi `deepStrictEqual`), so an
adapter may normalize `[]string` to `[]any` or ints to floats; and a Go-only
`concurrency` group drives one adapter from many goroutines (run it with
`-race`). (10) `render.Trace` (pi's `./render` `renderTrace`, `d9025a5f5`) lists
span, event and link attributes as array-index keys ascending, then the rest by
UTF-16 code unit — D69's rule — where pi uses insertion order, which a Go
`SpanAttributes` map does not keep; upstream's first render case is ported with
its expected line reordered. Fixable only with an ordered `SpanAttributes`. (11)
`telemetry.Store` is pi's `TelemetryStore`: each method takes a `context.Context`
and returns an error; `GetTrace` returns nil for undefined; `TraceQuery`'s
`StartMin`/`StartMax` are `*float64`, an empty `Name`/`Cursor` means absent (pi's
`name: ""` filter has no Go form), and `Limit` 0 is the default 20 where pi throws
on `limit: 0` once a trace matches. A negative `Limit` is refused with a hinted
error: pi throws a TypeError when no more than `|limit|` traces match and
otherwise returns all but the last `|limit|` with a cursor. A cursor
`FindTraces` did not write is refused with a hinted error where pi's
`JSON.parse` throws or compares garbage. pi's non-string-carrier half of the
remote-trace case has no Go form (`Carrier` is `map[string]string`). Settlement
also covers `runtime.Goexit`, the Go analog of pi's new `finally`. pi's store
conformance (`test/store-conformance.ts`, unpublished) is package-internal in
`telemetry/store_test.go`; the chord `telemetry-sqlite` port (Scope queue row 8)
moves it to a root `internal/` package with a clock hook, since chord's test
reaches it by relative path.

**D93 — a stream that ends without a result: pi waits forever, the port ends.**
pi's `forwardStream` (the `Models` lazy stream) awaits `source.result()`, which
never resolves when a provider ends with neither a result nor a terminal event;
the port ends the outer stream with no result and reports `onResult(nil)` to
telemetry. Coding's `completeSummarization` likewise fails such an attempt like
a dropped stream (retryable under its policy) where pi would wait. A hang cannot
be ported (D63's class), and no well-formed provider reaches either.

**D94 — OpenRouter: a present-but-null `min_prompt_tokens`.** pi's
`openRouterCost` keeps it as `inputTokensAbove: null`; Go's
`ModelCostTier.InputTokensAbove` is an int, so 0. Pricing is identical
(`input > null` coerces null to 0); only the persisted JSON differs, and the
shape is unrealistic, so the capture has no row for it. Its kin, commented in
`ai/providers/openrouter.go` and not pinned: a price object with an own
`toString` key, a non-array `overrides` and a null override throw in pi and fall
back here.

**D95 — tool selection around the port's extra tool.** `web_fetch` (Go-only) is
admitted by its exact name only — a plain allowlist entry or `+web_fetch` — and
a `*` pattern never opts it in, so `ToolNames: ["*"]` selects exactly pi's eight
built-ins (`TestSessionWebFetchOptInByNameOnly`). The `Tools` override, Go's
analog of `baseToolsOverride`, supplies the default selection that
`+name`/`-name` modifiers edit, as it already supplied the default active set.

**D96 — `localeCompare` in the model resolver is a root-locale collator.**
`bestFuzzyMatch`'s `b.id.localeCompare(a.id)` and the ambiguity list's sort use
a root-locale `collate` collator, as the ls tool does. Byte order would differ
for `_`, case and some symbols; pi's ICU tailoring (Danish "aa", for one)
depends on the machine's locale.

**D107 — compat's error for a built-in model whose api the port has not
ported.** With `ai/providers` imported, a built-in model on one of the five
unported apis (`bedrock-converse-stream`, `mistral-conversations`,
`google-vertex`, `openai-codex-responses`, `azure-openai-responses`) fails,
through compat's `Stream`/`StreamSimple`, `Provider <provider> has no API
implementation for "<api>"` — pi's `createProvider` dispatch error — where
before `c5dbe91` it failed `No API provider registered for api: <api>`; a host
that does not import `ai/providers` gets the same for every built-in api. This
is pi's compat algorithm on the port's state: such an api has no registry entry
and no recorded built-in, which compare equal (`getBuiltinProviderForModel`:
`undefined === undefined`), so the request goes to the built-in provider, which
has no implementation of the api. Unreachable in pi, whose `BUILTIN_APIS`
implement all ten apis and register them at load. An api registered and later
unregistered (a recorded built-in, no entry) fails `No API provider registered
for api: <api>`, as pi's does. Through `Models` an unconfigured provider fails
`Provider is not configured: <provider>` before dispatch, as pi's does. Pinned
by `TestUnportedApisFailAsPisDispatch` (`testdata/unported-apis`, npm 1.3.0:
both texts for one catalog model per built-in api).

**D108 — "Invalid tools option" carries a hint.** `coding.NewSession` fails an
invalid `ToolNames` list with pi's "Invalid tools option: <problem>", followed
by how to fix it: " (pass either tool names and * patterns, or only +name/-name
entries naming exact tools, e.g. ["+grep", "-write"])" — errors carry
resolution hints. `TestSessionToolSelectionMatchesPi` compares pi's text as a
prefix followed by " (".

**D109 — a coding session without `Models` streams through compat, and the
runtime-key overlay is a public type.** pi's `createAgentSession` always has a
model runtime: `options.modelRuntime ?? ModelRuntime.create()`, which composes
`auth.json`, `models.json`, the remote catalog and extension providers (E1). The
port has no `ModelRuntime`. A session given `SessionOptions.Models` streams
turns, compaction and branch summaries through `Models.StreamSimple`, as pi's
streams through `modelRuntime.streamSimple`; a session without one streams
through compat's `ai.StreamSimple`, which resolves each request's key from the
environment (env keys, ambient auth, an unkeyed Cloudflare model through the
built-in Models). For auth that comes from the environment the requests are
pi's (`TestSessionRequestsResolveAuthAsPi`, scenario `env/compat`); they differ
only where pi's default runtime would read `auth.json`, `models.json` or an
extension provider. `coding.RuntimeCredentials` is exported although pi's is
internal to `ModelRuntime`, because it is the only place a Go host can set pi's
runtime key: `NewRuntimeCredentials(store)` with
`ai.BuiltinModels(&ai.CreateModelsOptions{Credentials: credentials})` as
`SessionOptions.Models`. A nil store is an empty in-memory one (pi's default is
`auth.json`), and setting a key does not refresh the provider's models (pi's
`setRuntimeApiKey` also runs `synchronizeCredentialState`, a `ModelRuntime`
composition step). A summary lays the session's `Headers` (a Go-only option)
over the auth headers it resolved; pi has no session headers.

### pi-env (ported 2026-10-19, upstream `packages/env` at `d2e7d8b7c`, npm 1.3.0)

The daemon is measured against npm 1.3.0's Rust daemons (`TestOracle`; the
`PI_ENV_RUST_DAEMON` differentials) and upstream's own suite, the client against
upstream's TS client (wire, connection and ssh oracles) and `NodeExecutionEnv`
(the differential). **Run only on darwin-arm64 and linux-arm64 (a container).**
The Windows code, a line-by-line port of `sys/windows.rs`, and the Android
behaviours are cross-built and vetted, never run; Android's pidfd case was shown
under a seccomp filter, not on a device.

**D97 — macOS watching is the daemon's own kqueue watcher, not FSEvents.**
FSEvents needs a C callback (cgo). `watch_darwin.go` (x/sys only) lists a
directory again on NOTE_WRITE and opens regular files with O_SYMLINK for their
writes, never following links; Linux and Windows watch through fsnotify
(inotify on Linux, as the notify crate does). Cost on a 710-file, 90-directory
worktree: 857 descriptors and 442 ms to `ready`, against Rust's 7 and 26 ms,
because every ancestor's entries are opened too. A tree beyond the descriptor
limit falls back to polling with `overflow`, the path Rust takes when it runs
out of watches. The FSEvents 500 ms settle rescan is kept for its timing.

**D98 — android/amd64 is a tagged linux/amd64 build.** Go links android/amd64
only with cgo, so that daemon is `GOOS=linux GOARCH=amd64 -tags pienv_android`,
which flips the three Android behaviours (`hello.os` "android", `$PREFIX/tmp`,
bionic's default PATH; `env/daemon/onandroid*.go`). Commands start through
`syscall.ForkExec` and `wait4`, never `os.StartProcess`, so Go's pidfd probe,
which Android < 12's seccomp kills with SIGSYS, never runs (`970d4ed`). Other
GOOS=android-only runtime behaviour is absent; none is known to matter.
android/arm64 is a real GOOS=android build.

**D99 — signals the daemon inherited ignored.** Children always get SIG_DFL and
an empty mask, as in Rust (`c4db8fa`, `a941ed1`). The daemon itself keeps
ignoring SIGHUP, SIGINT, SIGTSTP, SIGTTIN and SIGTTOU when started with them
ignored, but the Go runtime installs its handler over any other inherited
SIG_IGN before `main` and keeps no record of it: a daemon started with SIGTERM
ignored dies on SIGTERM, where Rust's keeps ignoring it.

**D100 — the daemon answers what Rust's cannot, and takes its whole descriptor
budget.** An exec `timeoutMs` that is negative or beyond a Duration panics
Rust's request thread (`Duration::from_secs_f64`) and the request never
settles; Go replies `EINVAL invalid field timeoutMs` (the client validates
timeouts first, so it never sends one). At start Go raises the soft
RLIMIT_NOFILE to the hard limit (children get the original back), so under a
low `ulimit -n` it reaches its own 4,096-handle EMFILE where Rust hits the
system's limit first.

**D101 — the C library's behaviour is emulated, not linked.** Rust's daemons
link musl (Linux), Apple's libc and bionic (Android). `execvp` is foreseen
rather than called: each candidate's `execve` outcome is predicted from
stat/access (and on macOS from `#!`/Mach-O magic, since a failed pty child
revokes the terminal there), and only the predicted-runnable one starts; a
failure metadata cannot show (ETXTBSY, a foreign-arch ELF) ends the search where
the library might move on, and macOS execvP's "path too long" stderr line is not
reproduced. `realpath` is ported line for line, musl's on Linux and Apple's on
macOS (getattrlist case, mount points), and pinned by `TestOracle/musl` and an
8,000-path differential. Bionic's `execvpe` (`.` for an empty entry,
`/system/bin/sh` for ENOEXEC) and realpath (the glibc walk, taken to agree) come
from source and were never run. On Windows, `remove_dir_all` is `os.RemoveAll`,
which continues past errors, and environment values that are not valid UTF-16
decode lossily where Rust's `env::var` treats them as unset.

**D102 — the embedded daemons' size.** Stripped Go daemons are 3.1–3.55 MB per
target (Rust: 1.9–2.6 MB), 26.5 MB raw for the eight; embedded gzipped, they add
**11.1 MB** to any program that imports package `env`. That is the price of
`go:embed` under the owner's ruling.

**D103 — client contexts.** `Connection.Request` waits for the daemon to start
without its ctx, as upstream does (the cancel follows the request). Where
upstream checks for an abort right after that wait — file operations,
`RenameFile`, `Watch`, `Exec`/`RunShell`/`RunProgram`, `ListFiles` — a Go
operation stops waiting when ctx ends: the same `aborted`, earlier.
`AbsolutePath`, `JoinPath`, `CreateTempDir` and every post-request path lookup
wait as upstream does. `Connection.Info(ctx)` stops waiting for a start when ctx
ends (a started daemon's info is returned regardless), and
`ScanHostKey`/`DetectPlatform`/`DeployDaemon`/`ConnectSSH` kill ssh when ctx
ends, where upstream has only its timeouts.

**D104 — client values: zero means unset, and numbers are integers.**
`SSHTarget.User`/`IdentityFile`/`ConfigFile`/`IdentityAgent`/`ControlPath` `""` and `Port` 0 are not passed
(upstream refuses `""` and 0, and passes `-F ""`); `RunOptions.Timeout` 0 is no
timeout (upstream: "Invalid timeout"); `CreateTempDir(ctx, "")` uses `tmp-`
(upstream keeps `""`); zero `RemoteWatchOptions` fields are not sent. Offsets,
lengths, bounds and `timeoutMs` are integers, so upstream's `1.5` conformance
assertions are not ported. `ReadTextLines(ctx, path, maxLines)` follows
`coding.FileSystem` — `maxLines <= 0` reads every line — where Durable returns
`[]` without opening the file (row 8 re-aligns it). `SSHConnectOptions.BinaryFor`
(2026-12-09, `0b35a3ca6`) is upstream's function-valued `binary`: it wins over
`Binary` (one union field upstream, so both cannot be set there), and an answer
`""` is the embedded daemon (upstream deploys `""` and fails).

**D105 — client delivery and hangs.** A `watch` or `pty` request that ends
successfully before `ready`/`started` leaves upstream's promise pending
forever; Go returns an error. A panicking `onChange` is recovered, as upstream
catches a throwing one. `onChange` runs on the watcher's own goroutine, one call
at a time: `Close` from another goroutine while a call runs returns without
waiting for it (no call starts after it returns), and a reopened watcher's
`Overflow` is queued when the new watch is ready, so it always precedes that
watch's changes (upstream can deliver a change from the same chunk first).
`OnLog` runs on the connection's own goroutine, in order, possibly after the
output that caused it. Queues are unbounded, like Node's buffering. Upstream has
one thread, so none of this arises there.

**D106 — client packaging and representation.** `PackagedDaemon` returns the
embedded bytes (upstream: a path into the npm package); `LocalDaemon` writes
them to `os.UserCacheDir()/pi-env/pi-env-<sha256[:32]>[.exe]` (0700, temp and
rename), and a Connection whose command is such a path re-verifies and rewrites
it at each start; the SHA-256 that names the remote file is over the
uncompressed bytes. Durable's `FileError`/`ExecutionError` live in package `env`
until row 8; `FileError.Error()` is the message alone, and both also answer
`errors.Is(fs.ErrNotExist|fs.ErrPermission)`, `errors.Is(coding.ErrShellAborted)`
and `errors.As(*coding.ShellTimeoutError)`; spawn failures copy Node's
`spawn <program> ENOENT|EACCES`, others carry Go's text. A request's `env` object
encodes sorted where JS keeps insertion order; neither daemon sees the order
(serde_json's BTreeMap, a Go map), and every other request field is
byte-identical (the wire oracle). `readTextFile` decodes the whole file once
(WHATWG, BOM kept) where Node streams through StringDecoder at 512 KiB reads —
equivalent, since StringDecoder splits only where WHATWG ends a sequence (the
differential's 600 KB "é" file crosses those boundaries). `LocalExecutionEnv`
embeds `coding.LocalEnv`, not Durable's `NodeExecutionEnv` (row 8), so only its
`ListFiles` is pi-env's. `DaemonCommandsExecutionEnv` (2026-12-18, `2d0a8dbbc`)
embeds it too, so its options are `DaemonCommandsExecutionEnvOptions`
(`LocalExecutionEnvOptions` + `ShellPath`/`ShellEnv`, which upstream takes from
`NodeExecutionEnv`'s options), and its conformance run covers the exec and
listFiles cases; the file cases stay `coding`'s, as for `LocalExecutionEnv`.

**D107 — a transport's end, and the races Go has where JS has ticks (2026-12-03, `492bd42e5`'s client half).** `ConnectionOptions.Transport` is upstream's `transport` option, and the command path is one transport as upstream's `spawnTransport` is. Go adds, each test-locked in `env/transport_test.go`: (a) a stream that ends between hello's answer and the session becoming ready tears the session down at once with `pi-env connection lost` (upstream keeps the dead session until the silence limit); (b) the command transport's exit also ends a stream whose daemon became ready after it exited (upstream checks `ready()` only at exit); (c) a hello answer dispatched before an end-before-ready wins, as upstream's `Promise.race` settles with the first to resolve; (d) `End(nil)` reads as `pi-env connection lost` (TS cannot pass nothing); (e) a transport torn down while still opening (a corrupt frame from inside the open) is closed once returned — upstream's `#teardown` runs before `session.transport` is set and leaks it. A `*RemoteError` is found with `errors.As`, where upstream tests `instanceof`. `RunDaemonOptions.Timeout` zero is the default (D104), where upstream's `timeoutMs: 0` times out at once. Since `1dadc97f3` (2026-12-13) the silence check runs only once the session is ready, as upstream's; (a) is unchanged. `timing.start` exists so tests can shorten the start; the timeout's message always names the production 60 s.

**Upstream-shared, not a port defect:** `ssh -o SendEnv=-*` does not stop a
`SendEnv` in an ssh config file (OpenSSH 10.3). Upstream passes the same option,
and the port keeps it.

**D108 — kept terminals (2026-12-11, `c4f758c56`).** The holder catches
SIGHUP and SIGPIPE with `signal.Notify` instead of ignoring them, so the
program it starts gets the default dispositions (exec resets caught signals as
Rust's reset the ignored one). Unreachable holder texts ("invalid request", some
ECONNRESET framing wording) are Go's, not serde's. `TerminalKeep.Tag == nil`
sends no tag (D104), `KeptTerminal.Tag` is `json.RawMessage`. Sockets go through
x/sys, not `net` (the daemon links no `net`). `run_session`'s cancel-all at a
session's end is agent-only (row 29): `serve` ends the process. Since `60d7d03d7` (2026-12-13): the accept thread's spawn failure (kill, collect, `spawn_error`) has no counterpart, since a goroutine cannot fail to start, so only its ordering (before success is reported) is ported; collect closes the master explicitly where Rust drops its `Arc`, and the descriptor goes once the reader's 100 ms poll and the writer are out of it (`SyscallConn().Control` holds it).

**D109 — file search (2026-12-11, `60edbb398`..`3b8c1b768`).** Walkers are
goroutines, so Rust's `spawn_error` has no counterpart; `FileSearch.Close`
always returns nil (TS swallows close errors). Char properties and lowering
follow the daemon's Rust (1.100.1, Unicode 18, since 2026-12-22; was 1.96,
Unicode 17) through `env/internal/rustchar`'s generated corrections over Go's
`unicode` tables; regenerate them when upstream's `rust-toolchain.toml` moves.
**Missed once:** `f6dd80407` moved it 1.96.0 → 1.100.1 and was triaged n/a at
the `9a1e8eb23` pin; the 1.11.0 parity review caught it (its binaries embed
rustc 1.100.1's commit hash), and the same move changed `TryFromIntError`'s
text (`bae9cd6`). A toolchain move is a `port`, never n/a.

**D110 — platform paths (2026-12-11, `0a8915c92`).** A zero
`RemotePlatform.DataHome` (`""`) means unset where TS has `undefined` (D104);
`env` is a `map[string]string`; `launchCommand` returns an error where TS throws.

**D116 — no terminals on Windows yet (2026-12-17, `4414d73c2`, `9123df765`).**
Upstream's Windows daemon runs `pty` through ConPTY with a bundled console host
and keeps terminals through a holder on a named pipe, and every upstream daemon
lists `pty` and `keptPty` in `hello.features`. The Go Windows daemon still answers
`pty` (kept or not), `ptyAttach`, `ptyList` and `ptyClose` with `ENOTSUP` and lists
neither feature, so clients (Go's and upstream's) refuse it up front with
`not_supported` ("The pi-env daemon cannot run terminals on Windows; update it",
or "The pi-env daemon cannot keep terminals; update it" with `keep`), as they
refuse an upstream Windows daemon released before them; no update fixes it yet.
The Unix daemons' features match upstream's byte for byte, and the unreachable
Windows `ptyForeground` answers `{ kind: "unknown" }` as upstream's does.
`env/docs/protocol.md`, `README.md` and `paths.md` mirror upstream's Windows text
and mark the gap. Ends when scope queue row 32 lands.

**D117 — macOS's per-user temporary folder comes from `getconf` (2026-12-24, `01ce5791a3`).**
Rust calls `confstr(_CS_DARWIN_USER_TEMP_DIR)`, which only libSystem has (it asks
opendirectoryd), so the cgo-free daemon runs `/usr/bin/getconf
DARWIN_USER_TEMP_DIR` for the same value, only when `TMPDIR` is too long for the
holders' sockets, and keeps the first answer. Where `getconf` cannot run,
`TMPDIR` stays and the request fails with `ENAMETOOLONG`, as Rust's does when
confstr has no value. `os/exec` adds about 85 KB to each macOS daemon.

**D118 — a staged write's content is reserved outside Go's heap (2026-12-25, `011a543e56`).**
Rust answers a size it cannot reserve with `ENOMEM` (`try_reserve_exact`). Go's
`make` ends the process there, so the daemon takes the content from `mmap`
(`VirtualAlloc` on Windows) and frees it with the handle's last user. The wire is
the same; on Unix, memory not yet written to stays uncommitted, where Rust zeroes
all of it up front.

## Open re-judgements

Two entries carry a re-judge instruction rather than a settled decision. They are
here rather than under Divergences so a skim does not read them as decided.

**D15 — pi's tool options: bash and PowerShell ported, the rest owed.** Ported
2026-10-20 (`dd78ecd`, `2755190`): `BashToolOptions` (operations,
commandPrefix, shellPath, exposeSessionEnvironment, spawnHook), `CreateBashTool`,
`PowerShellToolOptions`/`CreatePowerShellTool`,
`LocalBashOperations(LocalBashOptions{ShellPath})`, `LocalPowerShellOperations`,
with pi's timeout validation inside the local operations. **Owed:** pi's
`ToolsOptions` and the options-taking `createTool`/`createCodingTools`/
`createReadOnlyTools`/`createAllTools`; the other tools' `*ToolOptions` (read,
edit, write, grep, find, ls); `createBashToolDefinition`/
`createPowerShellToolDefinition` (the port has no ToolDefinition→AgentTool
split); `BashSpawnContext.cwd` from `ctx.cwd` (no ctx in Execute; row 18). The
session's `shellPath`/`shellCommandPrefix` come from pi's settings manager (E1),
so SDK callers pass them through `SessionOptions.Tools` + `CreateBashTool`.
pi's `windowsHide` on the `where` and shell spawns has no Go counterpart.

**K16 — session-entry `usage` fields.** pi records `usage` on branch-summary,
compaction and tool-result session entries; `coding/session_tree.go` and
`coding/session_store.go` carry zero occurrences. Triaged `n/a` 2026-07-21 on
the grounds that every consumer is unported so the fields would be dead code.
**That justification is exactly what the mirror ruling voids** — a mirror carries
upstream's fields whether or not the port consumes them. Not covered by Scope
queue entry 8 (which is for trees with no Go base; this one has a Go base that
omits fields), so nothing else will resurface it.

## Known parity debt

Places the port is KNOWN WRONG and pi is right, with no fix scheduled. Distinct
from Divergences: these are bugs, not decisions. **Not
`difftest/known-divergences.json`** — that file excuses one scenario at one
request-body JSON path, and only D3/D9-class items can ever be entries in it.

**K31 — JSON key order that one layout cannot reproduce.** The port writes
each message type with one key layout — pi's, since `1849a00`, measured by
`ai/testdata/key-order/key-order-1.3.0.json` (five adapters × success/400 ×
stream/agentLoop) — but pi's order depends on which adapter assembled the
object and when (`Object.assign`, late writes): (1) anthropic's strict-fallback
`diagnostics` sit right after `timestamp`/`providerThinkingLevel`; (2)
anthropic's `usage.reasoning` comes last, after `cacheWrite1h`; (3)
pi-messages' done and error events order their keys their own way; (4) a
Responses tool call whose `namespace` first appears at `output_item.done` gets
`argumentsError` before `namespace` (the port always writes `argumentsError`
last); (5) a message decoded from a pi session and re-encoded takes the
encoder's layout (canonical; Responses' `providerThinkingLevel` first by api;
the error literal only for messages built with `ai.NewErrorMessage`), so a
pi-written error literal re-encodes with `errorMessage` after `timestamp`; (6)
`endTurn` (codex only, unported) sits after `rawStopReason` with no oracle; (7)
`ai.Model` and `ModelCostTier` serialize in Go's struct order rather than the
catalog's (`type` first, a tier's `inputTokensAbove` last), which only
models-store persistence shows. Values are equal after parsing and no model or
provider sees the order — K12/K24/K28's class. Fix shape: per-adapter layouts
captured from pi, as `key-order` does for the common case.

**K32 — `Models` streams take no API-native options.** pi's
`ModelsApiStreamOptions` can carry an api's native fields (bedrock's and
pi-messages' `reasoning: ThinkingLevel`, among others); Go's
`ModelsStreamOptions` is `StreamOptions` plus transforms, so a Go caller cannot
pass native options through `Models` at all. Seen through telemetry's
`reasoning` start attribute, which pi reads from `options.reasoning` when it is
a string: no Go input reaches that branch, so the capture's `stream` row passes
none. Predates `2ec55d808`. Fix shape: a native-options field on
`ModelsStreamOptions`, forwarded to the adapter, with telemetry reading it as pi
does.

**K33 — pi-env's `nodepath.FileURLToPath` parses no IPv6 or IDNA host.**
`file://[::1]/x` and punycode or non-ASCII hosts are kept as typed (an ordinary
relative path), where Node v26's `url.fileURLToPath` returns a UNC path on a
Windows remote: 3 cases of the 13,260-answer node corpus, logged by
`TestAgreesWithNode` and not asserted. POSIX remotes are unaffected (Node
refuses any host there too).

**K34 — four built-in providers' api-key auth still differs from pi's.**
`TestBuiltinAPIKeyAuthNamesMatchPi` (`ai/testdata/builtin-auth`, npm 1.3.0)
compares every built-in provider's api-key auth name and login prompts, and its
`builtinAuthDebt` pins these as still differing: `amazon-bedrock` and
`google-vertex` (pi's api-key logins first ask for an auth method — "Select
Amazon Bedrock authentication method:", "Select Google Vertex AI authentication
method:" — and the port's ambient resolvers have no `Login`; the names match),
`openai-codex` (pi has OAuth auth only; the port keeps an ambient api-key
resolver because its OAuth login is unported and a `ProviderAuth` needs a
method), and `typesafe` (classifier-only; `BuiltinModels` passes over it).
Login acquisition is Scope queue row 1, typesafe row 3; each closes there.

**K35 — the session's auth gates.** pi's `AgentSession.setModel` throws
``No API key for ${provider}/${id}`` when `modelRuntime.checkAuth` finds
nothing, and `prompt` refuses before sending with
`formatNoApiKeyFoundMessage(provider)` when the runtime has no auth for the
model. The port's `Session.SetModel(model)` switches regardless and returns
nothing, and `Run` sends the request, which fails in the stream (`Provider is
not configured: <provider>` through `Models`, the adapter's own error through
compat). `cmd/pi` gates both with `requireProviderAuth`. Fixing it is `SetModel`
returning an error after `Models.CheckAuth` (compat:
`ai.BuiltinModels(nil).CheckAuth`, as `requireProviderAuth`), and the prompt
pre-check with pi's message; an API break the mirror ruling permits.

**K36 — a pi-messages backend's empty or non-string values are dropped.** pi
copies a terminal event's `responseModel` whenever it is present, `""` and
`null` included, and assigns the event's usage whole, so a non-boolean
`totalFromProvider` survives too; the port's `ResponseModel` is an
`omitempty` string and `TotalFromProvider` an `ai.OptBool`, so it keeps only a
non-empty string and a boolean (`26a9f3c`, `f5f39cb`). Only a backend that
sends those values reaches it; pi's own backend does not.

**K30 — a Retry-After that only V8's fallback date parser reads backs off in
Go; pi retries at once.** pi reads a `Retry-After` that `parseFloat` rejects
with `Date.parse`; the port uses `net/http`'s `ParseTime` (IMF-fixdate,
RFC 850, ANSI C). Only a value that does not start with a number gets this far
(an ISO date's year is read as seconds first), and there V8's fallback parser
accepts far more: measured in node v26.4.0, the isomorphic-decoded bytes
`c2 a0 35` (`"\u00c2 5"`) parse as 2001-05-01 local time, so pi computes a
finite, negative delay and retries immediately, where Go now falls back to the
backoff (since `2bbfcca43` an unreadable header dictates nothing). ANSI C dates
are local time in V8 and UTC in `ParseTime`. Neither reaches a real server's
`Retry-After` (seconds or IMF-fixdate), which is why this is debt rather than
a port of V8's `DateParser`. Pinned by `TestJSTrimRetryAfterHeaderBytes`,
which fails the day the `c2 a0 35` row starts matching.

**K20 — a narrowed `maxBytes` resizes to different dimensions than pi.** The
shrink loop tries PNG and then each JPEG quality at every size, and takes the
first candidate under the byte budget — so where it stops depends on how big
each ENCODER's output is. pi encodes with Photon (Rust); the port with Go's
standard library, which produces different byte counts for the same pixels. The
header of `coding/imageresize_parity_test.go` already says the pixels are not
byte-identical, but no row said the DIMENSIONS can diverge. Measured by this
cycle's parity review against pi 0.86.1's own `resizeImageInProcess`, on a
1024x768 noise image: `maxBytes: 200000` gives **576x432 in pi and 768x576 in
Go**, and `maxBytes: 20000` gives 324x243 against 243x182 — so the dimension
note the model reads says "Multiply coordinates by 1.78" in pi and "1.33" here.
12 of 14 profile runs agreed, including the defaults and every width- or
height-only profile. **Not live at 0.86.1:** no catalog model carries
`inputLimits`, and `f5c946480`'s generator stamps the default 4.5 MiB budget,
where real images clear on the first candidate. It becomes live the day a
provider narrows `maxBytes`, which is when to measure it again. Fixing it means
matching Photon's encoder output size, which the port cannot do without
Photon — so it is debt, and pinning the port's own dimensions in a green test
would only lock in the wrong answer.

**K19 — `ai/transcript.go` `GetCurrentSystemMessage` latches the FIRST system
message's timestamp; pi's `??=` keeps looking.** pi does
`timestamp ??= message.timestamp`, so a system message carrying no `timestamp`
key leaves the latch unset and a later message's timestamp wins, and
`getCurrentSystemMessage` returns `undefined` outright when no timestamp was
ever seen and no tools were declared. Go decodes an absent `timestamp` to `0`
and latches unconditionally. Measured: `[{role:system,content:"a"},
{role:system,content:"b",timestamp:1000}, user]` yields a replayed timestamp of
**1000 in pi and 0 in Go**, and `[{role:system,content:"base"}, user]` yields
**`undefined` in pi and `{…,"timestamp":0}` in Go** — which the forced-prompt
projection then reads for its head. **Debt, not a divergence row, because it is
unreachable from pi:** `SystemMessage.timestamp` is REQUIRED in pi's `types.ts`
at `16292398a`, so no pi producer emits a system message without it; it takes a
hand-edited or foreign session file, the same class as D21/K4. Fixable without
guessing — `SystemMessage` already records its own key order, so the replay
could latch on key presence rather than on the first message — and that is the
shape to use if a reachable case ever appears.

**K1 — openai max-token handling: truthiness gate and out-of-union field.**
`ai/providers/openai.go:928` gates on `*opts.MaxTokens > 0`; pi gates on JS
truthiness, where a negative value is truthy. And `:929` writes
`params[compat.MaxTokensField]` under whatever string the compat carries, where
pi's ternary funnels anything outside its union onto `max_completion_tokens`.
Both flip the thinking budget, because the clamp reads the max-tokens field back
out of `params`.

**K2 — `resolveThinkingBudgets` null-vs-absent (LATENT).** A nil `*int` means
"not overridden", but pi's spread copies an explicit `null` over the default and
`Math.min(null, room)` coerces to 0, which pi drops as non-positive. Latent —
Go exposes `*ai.ThinkingBudgets` only as an embedder-set struct field. **Fix
this when a thinking-budget settings decode lands.**

**K3 — `Schema.UnmarshalJSON` decode-boundary flips in strict tool conversion.**
The lenient-decode convention means that for tool schemas decoded from JSON, the
strict probe resolves `strict=true` where pi errors or falls back. Unreachable
through the built-in tools; reachable by a library caller. Fixing it means
strictifying `UnmarshalJSON` — a decision about the decode convention.

**K4 — anthropic native `ToolChoice` guard is `!= nil` where pi is truthy.**
`AnthropicOptions{ToolChoice: ""}` emits `tool_choice:{"type":""}` where pi omits
the key. Unreachable from the ported simple path; reachable through
`AnthropicOptions` directly.

**K6 — no thinking-level clamp on model switch; the anthropic leg turns thinking
ON.** `/think high` then `/model <non-reasoning>` leaves `ThinkingLevel ==
"high"` where pi lands on `"off"`. Mostly display-level because most adapters
re-clamp at request time — **but NOT anthropic: `ai/providers/anthropic.go:303`
gates only on `reasoning == ""` and never consults `model.reasoning`.** The
helper already exists: `ai.ClampThinkingLevel`; `SetModel`/`SetThinkingLevel`
simply do not call it.

**K11 — find-tool nested-repo ignore under-reach.** Only the outer `repoRoot`'s
`.git/info/exclude` is ever read (`coding/glob.go:236`); a nested repo's own
`info/exclude` is never re-rooted. grep path unaffected.

**K12 — `Usage.reasoning` `omitempty`; the code comment's rationale is
circular.** Real pi emits `reasoning:0` unconditionally for openai-completions,
openai-responses and google; the port drops the key. The note at
`ai/types.go:451-458` justifies it "to keep session goldens byte-identical" —
**the goldens are ours, so that is circular.** The fix requires regenerating the
sessparity goldens from the reference build: its own port+parity cycle.

**K13 — `coding/pathutils.go` `normalizePath` is not a drop-in for pi's.**
Since `6140bb3` (no `@`-strip) and `e6a00ca` (no unicode-space folding, 2026-12-14)
it matches pi's tool-path call, but it still omits `normalizeWindowsShellPath`,
which pi applies unconditionally on win32, and places a `file://` URL through
`url.Parse` → `u.Path` (WHATWG differences: a raw tab refused, not stripped; the
host ignored; `%2F` decoded where Node throws). The Windows gap affects every ported tool call site
that resolves a path. **Do not "fix" D6 by reusing this helper — that introduces
a divergence rather than closing one.**

**K14 — the system-prompt goldens do not cover PackageDir-derived bytes.**
`coding/systemprompt_golden_test.go:22-30` passes explicit paths, and the second
golden omits the docs block — so `PackageDir()` is never on that path, though a
live session takes the fallback at `coding/systemprompt.go:138-149`. **A change
to `PackageDir()` moves shipped prompt bytes with the golden suite fully green.**

**K15 — `packages/ai/src/utils/overflow.ts` has no Go home.**
`isContextOverflow`, `isRecoverableLength` and `getOverflowPatterns` are
unported, because their consumer is the unported agent-session runtime. **This
corrects the 2026-06-25 ruling's stated reason** — upstream keeps them in
`packages/ai/src/utils/` and re-exports from `packages/ai/src/index.ts:43`, i.e.
published SDK surface. A commit touching `overflow.ts` is a recorded absence,
not a port obligation, until an auto-retry/compaction loop lands in Go.

**K17 — no `SessionManager`: no label entries, no fork writer, no in-memory
session.** The port's session layer is `SessionRecorder` (append-only writer
keyed to one file) plus `SessionTree` (read-only parser of one file). No `label`
entry type, no `labelsById`/`appendLabelChange`/`getLabel`, no
`createBranchedSession` (writes a NEW file with labels stripped and the retained
path re-chained under `header.parentSession`), no constructor from in-memory
entries. Upstream `2631b25c3` and `2b768ba42` therefore have no Go home and are
carried by **Scope queue entry 12**. Two SDK-shape items ride with it: the
exported variadic-as-optional parameters (`StartSession(cwd, model,
thinkingLevel ...string)`, `Branch(fromID ...string)`, `BuildContext(leafID
...string)`) become an options struct + named variants in one change; and pi's
`uuidv7` is public SDK API (`packages/ai/src/index.ts:47`) where the port keeps
it unexported in `coding/session_store.go` — it moves to `ai.UUIDv7`/`ai.UUIDv7At`
with entry 12.

**K18 — google HTTP-error messages do not match pi's; measured.**
`ai/providers/testdata/httperror/pi-ai-1.3.0.json` (the published build: 52
rows, plus 5 `byteRows` with base64 bodies carrying invalid UTF-8, every
adapter's column recorded) holds all four adapters' `errorMessage` and a
`failFast` section, the retry fail-fast quote, which the port matches
(`TestHTTPErrorFailFastMatchesPi`). For `{"error":{"message":"blocked"}}` at 403
pi's google adapter surfaces the body verbatim with no status — the
`@google/genai` error's message already carries it, so `formatProviderError`
returns it unchanged — where the port says `Google API error 403: blocked`,
capped at 4,000; google hands the retry quote no SDK message, and no google
counterpart of `anthropicSDKErrorMessage` exists. **The anthropic half is
FIXED** (`9c569f5`): a terminal non-2xx is the SDK's message
(`${status} ${JSON.stringify(body)}`, uncapped, over `jstext.DecodeUTF8` text),
the retry quote is uncapped too, and stream-abort's "the connection drops while
an error body is read" now runs for anthropic. Both openai loops follow pi
(Responses `b32a55b`, completions `b9de81e`). **One transport gap remains on the
openai paths:** pi's fetch decodes an error body with the WHATWG UTF-8 decoder
(U+FFFD per maximal subpart) before any client parses it, while the error-body
path in `errors.go` passes the raw bytes; the byte rows' openai columns show
pi's U+FFFD. Fix shape: google's formatter at its call site against the
`google-generative-ai` column, and `jstext.DecodeUTF8` in `errors.go`'s shared
body path; rewrite the tests that pin the Go shape.

**K22 — request headers undici's fetch adds by default.** Measured after
`c231659`: pi's wire carries `accept: */*` when no Accept is present (always on
google, and on the SDK adapters after an accept deletion marker), plus
`accept-language: *`, `sec-fetch-mode: cors` and an `accept-encoding`. The port
sends none of them (google now sends `Accept-Encoding`, D81). Sibling of D12;
fixable by adding them where pi's fetch would.

**K23 — `strings.ToLower` where pi uses `toLowerCase`.** The anthropic tool-name
mapping (`ccToolLookup` and the Claude Code name table) and google's model-id
lowering still use `strings.ToLower`; header-name folds and the two auth gates
moved to `jstext.ToLower` (`b2e6612`). Differs only on the few code points where
Go's simple case mapping and JS's full mapping disagree.

**K24 — `Usage.CacheWrite1h` is `omitempty`.** pi writes `"cacheWrite1h": 0` on
every anthropic message; the port drops the key, and
`anthropic_response_model_test.go` normalizes it away
(`withoutZeroCacheWrite1h`). Same class as K12.

**K25 — anthropic and pi-messages parse failures use encoding/json's wording.**
pi's cause is V8's `JSON.parse` SyntaxError text. `jstext.JSONSyntaxError`
reproduces it exactly (2,244 node rows) and the google loop surfaces it; wire it
into `iterateAnthropicSSE`'s parse failure and pi-messages' unparseable frame,
whose capture tests currently check pi's text only around the cause. The openai
loops no longer surface V8's text: under openai 7.19.0 a data line JSON.parse
rejects fails with the SDK's own `Error reading response: malformed server-sent
event JSON.` (`1660cbe`), and `jstext.JSONSyntaxError` only decides which lines
JSON.parse rejects (`openaiStreamJSON`).

**K26 — request URLs are parsed with net/url; pi's fetch uses the WHATWG URL
parser.** The SDK adapters join the base URL and endpoint path as their SDKs'
`buildURL`/`constructUrl` do, dropping one slash, so a base ending in two sends
an empty path segment (`sdkJoinURL`); pi-messages trims every trailing slash.
Each adapter sends what `requestURL` (`ai/providers/fetch_url.go`) makes of that
string, where pi builds it (after onPayload for the SDK adapters, before it for
pi-messages). `requestURL` applies the WHATWG parser's input handling before
net/url parses: leading and trailing C0 controls and spaces are stripped, every
tab, LF and CR is removed, and other C0 controls and DEL are percent-encoded;
for a special scheme, a run of slashes and backslashes after `scheme:` reads as
`//` and a backslash before the query or fragment as `/`. A special URL is then
held as that parser holds it: ASCII host lowercased, default port and leading
zeros dropped, an empty path as `/`, an empty userinfo dropped. It refuses with
pi's `Invalid URL` a URL net/url cannot parse, one with no scheme, a special one
with no host, or a port past 65535. A URL with credentials is refused at the
send, as undici's fetch refuses it, for the port's own client only: google and
pi-messages fail with `Request cannot be constructed from a URL that includes
credentials: <href>`, anthropic and both openai loops with their SDKs'
`Connection error.`, or `Request timed out.` when the URL passes the SDKs'
`/timed? ?out/i` test of the refusal's text (`sdkFetchError`); a custom client
is handed the URL. Measured in `ai/providers/testdata/base-url` (65 rows, 39
hrefs, 4 custom-fetch rows, 230 requests). Where the parsers still differ, rows
are tagged and guarded by `TestInvalidBaseURLDivergencesStillDiffer`,
`TestRequestURLDivergencesStillDiffer` and
`TestBaseURLRequestDivergencesStillDiffer`. Only net/url refuses a malformed
percent escape (`%zz`, a lone `%`) or a space in the userinfo; pi sends those.
Only the WHATWG parser refuses an IPv4 part past 255 (`256.0.0.1`). The WHATWG
parser also resolves dot segments (`/a/../v1`, `%2e%2e`), reads `127.1` as
`127.0.0.1`, leaves `|` in a path unescaped (the port sends `%7C`), and
percent-decodes a host (`ex%61mple.com`, which net/url refuses). The SDKs
re-serialize a query in the base URL (pi-messages does not), and @google/genai
puts `alt=sse` before a fragment in the base URL, where the port's lands inside
it. Not in the capture, measured ad hoc: pi runs a non-ASCII host through UTS
46, while the port leaves it to net/http, which punycodes the Host header
without that mapping. So `ëxample.com` goes out as pi sends it
(`xn--xample-ova.com`), but `BÜCHER.example` does not (pi
`xn--bcher-kva.example`, the port `xn--bcher-2pa.example`). Path to close: a
WHATWG host parser (percent-decoding, UTS 46 via golang.org/x/net/idna, and IPv4
number parsing) and path serializer (dot segments, the path percent-encode set).
x/net is a new root requirement, so `internal/policy/deps_test.go` must list it
with its reason.

**K27 — an empty anthropic thinking signature is omitted.** pi's anthropic
thinking block always carries `thinkingSignature` (`?? ""`), so pi writes
`"thinkingSignature":""`; the port's field is `omitempty`. Same class as K12
and K24.

**K28 — session files are written with `encoding/json`.** `SessionRecorder`'s
`writeLine` marshals each entry map with `json.Marshal`, so an entry's own keys
come out sorted — `{"cwd","id","timestamp","type","version"}` for the header,
`{"id","message","parentId","timestamp","type"}` for a message — where pi's
`JSON.stringify` keeps insertion order (`{"type","version","id","timestamp",
"cwd"}`, `{"type","id","parentId","timestamp","message"}`), and every string
escapes `<`, `>`, `&`, U+2028 and U+2029 (D9's class), which pi writes
literally; a message's own keys keep pi's order (measured 2026-09-27), though
not the keys of objects nested in it that the port holds as maps — a tool
result's `details` (the shell and grep tools' come out sorted where pi's keep
insertion order; the review of `58ad297` measured it and ruled it this
entry's class, since no model or provider observes it). Nested calls'
`arguments` are raw JSON since the same review, so they keep pi's order.
Values are equal after parsing, and both loaders read either file. Fix shape: write
each entry in pi's key order with JavaScript's escaping
(`internal/jstext.Stringify` is the JSON.stringify port), with a golden from
pi's `SessionManager`.

**K29 — undici's 300s bodyTimeout is not modelled.** pi's fetch fails a response
body that sends nothing for undici's bodyTimeout (300s by default, and pi's CLI
sets it from `httpIdleTimeoutMs`) with `terminated`: measured at `2b0a123de`
with the timeout shortened to 1s, all three SDK adapters fail `terminated` about
1.5s into a stalled stream. `sharedClient` deliberately leaves body reads
uncapped, so the port waits until ctx ends. Fix shape: an idle timer beside
`fetchBody` on the port's own client (reset by every read that returns data)
that cancels the request after `undiciBodyTimeoutMs` of silence, the read then
failing `terminated` since the caller's ctx is live; google and pi-messages read
through fetch too, so they need it as well.

**K37 — stream values pi reads as JSON.parse made them, at the edges.** Found
by the parity review of `f715a15c1`'s port (2026-10-25), left after
`e663054`: (1) a non-string tool-call delta is pushed as `String(value)` in
the event's `Delta`, a Go string, where pi pushes the raw value
(`TestStreamedToolCallArgumentsLikePi` names the four rows); (2) an array
delta is appended as `String(array)` with the credit gone NaN, where pi's
parser reads the array's elements as characters with finite credit; (3) a
Responses item whose `item.arguments` is not a string is dropped by the typed
item decode, and `output_item.added`'s arguments read a lone-surrogate escape
as U+FFFD (only `output_item.done` keeps it); (4) text and thinking deltas
read a lone-surrogate escape as U+FFFD where pi keeps the code unit and a
later delta completes the pair. All need a non-compliant server or a pair
split across SSE events. Fix shape for (4): the WTF-8-keeping decode tool-call
deltas use (`ai.DecodeOrderedValueKeepingSurrogates`) plus code-unit joining
(`jstext.ConcatCodeUnits`) in each adapter's text and thinking builders.

**K38 — schema values `ai.Schema` cannot hold.** A `const` past float64's
range decodes to nil, so the Gemini rewrite leaves `{"const":null}` where pi
(Infinity is a number) sends `{"enum":[null]}`; nested values in
`Schema.Extra` lose their key order, and Gemini's legacy `parameters` path
sorts every key (a separate task is open for those two).

**K39 — a provider-stream observer reads a lone-surrogate escape as U+FFFD.**
Found porting `89c921d8b` (2026-10-28): the value `OnProviderStreamEvent`
receives from the pi-messages reader is decoded with `encoding/json`, so a
`\ud800` escape arrives as U+FFFD where pi's JSON.parse keeps the code unit
(capture row `indexRenderingLoneSurrogate`; `piMessagesObservedLoneSurrogateRows`
asserts the port's text is NOT pi's, so a fix shows up there). Pre-existing.
Fix shape: decode observer values with `ai.DecodeOrderedValueKeepingSurrogates`
in every adapter at once, since it changes what all observers receive. Same
class: a lone surrogate in a pi-messages `type` reaches the `Invalid
contentIndex` text as U+FFFD (not captured).

**K40 — one skill file loads twice under two directory-derived names.**
Found by the 2026-10-30 parity review of `1be312b46`: pi's `loadSkills` keeps a
`realPathSet` across EVERY source (`getResourcePathKey`, realpath then the
platform's case fold), so a file reached twice loads once; the port's
`LoadSkillsWithTrust` dedupes by name, and its realpath set lives inside one
`loadSkillsFromDirMode` call. A skill without a frontmatter `name` is named
after its parent directory (`skills.ts:311-321`), so
`~/.pi/agent/skills/foo/SKILL.md` plus a symlink `~/.agents/skills/bar -> foo`
gives pi `foo` and the port `foo` and `bar`, the same file, both in the system
prompt. Pre-existing (pi keyed the set by `canonicalizePath` before
`1be312b46` too). Fix shape: one set across `LoadSkillsWithTrust`'s sources,
keyed by `pathComparisonKey(canonicalizePath(path))`, checked before the name.
**K41 — schema shapes `ai.Schema`'s typed fields cannot hold.** Found
porting `6536f8012` (2026-11-02), when pi-schema's messages made them
model-visible. `Schema.UnmarshalJSON` rewrites or drops: a `type` array other
than `"T"` or `["T","null"]` (`["string","number"]` keeps its last non-null
member; `["null","string"]` comes back `["string","null"]`; `["integer"]`
becomes `"integer"`; `["null"]` and `[]` vanish); a non-string `required`
entry (read as `""`); `anyOf`/`oneOf: []` (dropped); a non-schema member of
`allOf`/`anyOf`/`oneOf` (dropped); `additionalProperties: null` (read as
false); `items: null` (read as `{}`); `type: 5`; and it cannot decode a
boolean subschema (`"properties":{"a":true}`, `"items":false`) at all, so a
tool with one cannot be declared. **Validation is not affected for a schema
decoded from JSON and left unmodified:** `UnmarshalJSON` keeps the outermost
schema's text and `ai.ValidateToolArguments` compiles that text while the
schema still marshals as it did when decoded (`validatorFor`), so pi's own
schema is enforced. What remains: (a) the WIRE — providers are sent the
rewritten schema, so a model can be shown a schema other than the one
enforced; (b) strict tool conversion reads the typed fields, so
`type: ["object"]` + `properties` is made strict where pi's
`schema.type === "object"` test refuses it, and a non-string `required` must
then refuse with pi's "object required must be a string array" (K3 class);
(c) a schema built in Go or modified after decoding is validated from its
marshaled form. Probes asserting the gap: `TestValidationProbesMatchPi`'s
`undecodableProbes`. Fix shape: lossless `type` (keep the source list beside
`Type`/`Nullable`), a boolean-schema form for subschemas, and presence
tracking for the malformed keywords, with `constrained_sampling.go` reading
them as pi does; gate on difftest, since it changes request bodies.

**K42 — nothing in `coding` calls `ai.CleanupSessionResources`.** pi's
`AgentSession.dispose()` calls `cleanupSessionResources(sessionId)` on
replace, fork and switch (`agent-session.ts` at `a758f3ae4`), freeing the
session's Anthropic thread state; `coding.Session` has no dispose, and `Reset`
keeps the session id. The state is bounded by the store's 10,000-session cap
and is harmless when stale (the prefix hash gates every `continue`). Fix with
Scope queue row 12's session lifecycle.

**K43 — find's fd branch checks for an abort only before its walk.** pi
rejects with "Operation aborted" whenever its signal aborts during the fd run,
and when fd exits; the port checks `ctx` before the walk (`04dcba8`, upstream
`a07f25129`) and then ignores it until the walk ends (its custom-glob branch
checks before and after, `bafaf6e`). A custom `FindOperations`
with `Glob` and a nil `Exists` panics where pi rejects with a TypeError.

**K44 — grep does not split a transcoded UTF-16 file's NULs into lines.** rg's
binary "convert" mode turns each NUL of an explicitly named, transcoded file
into a line break, shifting later line numbers (BOM + UTF-16LE `"hit\0x\n"` with
context 1: pi `:1: hit` then `-2- x`; the port prints `:1: hit\u0000x`). Plain
UTF-8 files keep the NUL in both. Pre-existing beside it: rg sniffs NUL per
~64KB read buffer, the port only in the first 8KB; a `--glob` that overrides
`.gitignore` (a matching whitelist glob searches gitignored files in rg;
`!`-negated globs were ported with `6bf2ab9bb`); a backslash in a Linux file name, which
pi rewrites to `/`; fd's per-component sort order; and
`details.truncation.maxLines` (`MAX_SAFE_INTEGER` in pi, `maxInt` here).

**K45 — the read tool truncates a fractional or huge `offset`/`limit`.** pi
uses the raw number in its slicing and footers (`limit: 1.5` →
`[2.5 more lines in file. Use offset=2.5 to continue.]`, `offset: 2.5` →
`[1.5 more lines … offset=3.5]`); the port's `argInt` truncates to an integer
(`[1 more lines … offset=2]`). An offset past ~9.22e18 wraps negative and reads
from line 1 where pi throws "Offset 10000000000000000000 is beyond end of file
(3 lines total)", and a limit of −1e19 or below prints a different negative
footer. Huge positive limits are clamped and match pi (`81472cd`). Found by the
2026-11-05 parity review of `3a7bb6f48` (4,174 fractional mismatches in 35,090
runs, every other case identical).

**K46 — the read tool's abort reaches only the stream.** pi wraps `execute` in a
promise that rejects "Operation aborted" the moment its signal aborts, wherever
the work is blocked. The port checks `ctx` only in the streamed text path
(between chunks, and by closing the stream): a custom `CreateReadStream` whose
Read does not unblock on Close returns when the Read does; the whole-file path
(custom operations without a stream, `EnvReadOperations`) returns its result
after an abort; an already-cancelled context reports the access error
(`ENOENT`) instead of the abort; and `DetectSupportedImageMimeTypeFromFile`
blocks on a FIFO held open by a writer, where pi fails in ~2 ms with
"ESPIPE: invalid seek, read".

**K47 — read's missing-file error text.** pi: `ENOENT: no such file or
directory, access '<path>'` (ENOTDIR the same shape), from `fs.access`; the
port: Go's `open <path>: no such file or directory`, from `accessReadable`.

**K48 — an empty session id sends no `prompt_cache_key`.** pi's
`clampOpenAIPromptCacheKey("")` returns `""`, so `sessionId: ""` sends
`prompt_cache_key: ""` on openai-completions (when the mode allows a key) and
openai-responses; the port requires `SessionID != ""`, and a Go string cannot
tell `""` from unset. Predates `0f4d5e960`; found by its parity review.

**K49 — grep's glob escapes and `.git`.** rg reads `\` in a glob as an escape
(`src\/a.ts` matches `src/a.ts`); the port's glob matcher does not, and finds
nothing. pi's rg runs with `--hidden`, so it searches `.git/` (a match in
`.git/hooks/pre-commit.sample` is reported); the port always skips `.git`
(`coding/glob.go`, kept deliberately since `08c8ef5`, docs/parity-sweep-2.md
H4; `TestGrepSkipsDotGit`). Both predate `6bf2ab9bb`; found by its parity
review (1,000 generated trees otherwise identical to pi's grep at that sha).

**K50 — edit counts a whitespace-only `oldText`'s occurrences as Go does.**
When `oldText` normalizes to `""` under fuzzy matching, pi counts with
`split(x).length - 1` (UTF-16 length − 1) and the port with `strings.Count`
(rune count + 1): `"a b\nc d\n"` with oldText `" "` reports "Found 7
occurrences" in pi and 9 here, and `"a\t"` with `{"\t" → ""}` succeeds in pi
(`"a"`) where the port reports "Found 2 occurrences" (`countFuzzyOccurrences`,
since `08c8ef5`). Found by the `d448c51e2` parity review: 1,500 generated
mixed-ending edits, written bytes identical wherever both succeed.

**K51 — an empty session id is not remembered for strict tool limits.** pi's
`markStrictToolLimitsExceeded` keys any defined `sessionId`, `""` included, so
a second `sessionId: ""` request after a strict-limit rejection sends its
prefer tools non-strict from the start; the port treats `SessionID == ""` as
no session (`ai/providers/strict_tool_limits.go`), so it tries strict again and
pays one more rejection. Same root as D113(1) and K48: a Go string cannot tell
`""` from unset, and pi's hosts never pass `""`. Found by the `45344bd3a`
parity review.

**K53 — google retries a 429/5xx whose error body the SDK cannot read.** pi's
`retryGoogleRequest` retries only an error `@google/genai` 2.32.0 turned into an
`ApiError`; when a retryable status's body fails mid-read or is not JSON, the SDK
throws something else and pi makes ONE request (maxRetries 2, probed at
`f72f799a4`). Go's `sendWithRetry` retries on the status alone, so it sends extra
requests. The final error message matches, so the stream-abort golden passes
(its "a custom fetch's retryable error body fails mid-body" row takes ~0.4s for
the retry). Fix: a google-specific check of the error body inside the retry loop,
then rebuild the body. Found by the 2026-11-14 review of the `f72f799a4` port.
**Widened 2026-11-25:** since `8a57d42a5` (ported in `6c44229`) each of those
extra attempts also reaches `onResponse` as `{status, headers: {}}`, where pi
makes no `ApiError` and reports nothing: a 503 whose JSON-typed body is not JSON,
or whose body is cut, then a 200 — pi sends 1 request, makes no `onResponse`
call and fails ("Unexpected token…" / "terminated…"); Go sends 2, reports
`[503]` and succeeds (probed at `8a57d42a5` with @google/genai 3.6.1). The
final-response half is fixed: `googleThrowsAPIError` (status 400–599, and a body
that parses under a JSON content type) gates google's last report. The same
check inside the retry loop closes both halves.

**K54 — the reason an output file could not be saved is Go's error text.** pi
(`943a99e3c`, `8209929fb`) puts its write stream's `error.message` in the bash
truncation note ("Could not save the full output: <error>"),
`details.fullOutputError` and the structured `full_output_error`: libuv's
`CODE: message, syscall '<path>'`, e.g. `ENOENT: no such file or directory, open
'/tmp/…/pi-bash-….log'`, `EEXIST: file already exists, open '…'`, `ENOSPC: no
space left on device, write` (no path on write or close). The port gives Go's
`*fs.PathError` text: `open <path>: no such file or directory`, `open <path>:
file exists`, `write <path>: no space left on device`. Same class as K47.
Mapping is not attempted: it would take libuv's strerror table (not Go's; EEXIST
differs), Node's Win32-to-UV translation on Windows and per-syscall path rules,
and Go-only errors (`os.ErrClosed`) have no Node equivalent. The fulloutput
capture does not record the text. Also timing-only: pi opens and writes
asynchronously, so a streamed update sent before the stream's `error` event
still names the path; Go's synchronous open shows the failure from the first
update. The final result is unaffected. Found by the 2026-11-25 parity review of
the `943a99e3c`/`8209929fb` ports.

**K55 — the chat-completions observer sees the wire chunk, not openai 7.59.0's
normalized one.** pi 1.6.0 ships openai 7.59.0, whose `chat.completions.create`
runs every stream chunk through `normalizeChatCompletionStream`
(`lib/chat-completions/streaming.mjs`): a chunk with a `choices` array is
shallow-copied and each choice gets `finish_reason: choice.finish_reason ??
null`, so `onProviderStreamEvent` receives `finish_reason: null` on every choice
without one. The port's `OnProviderStreamEvent` gets the parsed wire value, key
absent — as under openai 7.19.0, which the `openai-stream` golden still pins.
pi's own loop only tests `choice.finish_reason` for truthiness, so only
observers see the difference. Its `capture.mts` no longer runs against the
lockfile's 7.59.0 (its chat-vs-responses self-check fails on exactly this), so
`loadOpenAIStreamCapture` takes the six non-2xx `hooks` rows' values from the
`provider-error-response-8a57d42a5` golden's `hooks` section, itself a pi
capture (at the parent `433c1fd94` it reproduces the 87f9a3641 rows). Fix:
normalize the observed value in `streamOpenAICompletions`' `onEvent` (copy, then
a missing or null `finish_reason` set to null as the last key, matching the
spread), update the self-check and re-capture `openai-stream` against 7.59.0.
Predates this cycle (the 1.6.0 pin, 2026-11-21); found by the 2026-11-25 parity
review.

**K56 — exec can kill a reaped, possibly reused pid (an upstream flaw the port
copies, 6d8fd5377).** Not "port wrong, pi right": both daemons do this, and the
port follows on purpose. An `exec` command's waiter reaps it at once
(`exec.rs`'s `start_waiter(child, None, …)`; `env/daemon/exec.go`'s
`waitInBackground(…, nil, …)`), but its registration is forgotten only after the
output loop ends (the exit-stdio grace, or a descendant holding the pipes). In
that window the command's own kill (timeout, abort, `ctl.killed`, a spill
failure) and the connection-end `kill_all`/`killAll` call
`kill_tree`/`killTree` on the reaped pid, which since `094ba3a69` also SIGKILLs
every process whose session id equals it: with the pid reused, that can reach
unrelated processes. It breaks upstream's own precondition on `kill_tree` ("only
while `pid` is not reaped") and its `Groups` doc. `process` and `pty` are not
affected: their waiter forgets under the lock before reaping, and their kills go
through the registration. The fix, in both: exec reaps only after forgetting
(an `Ending`-style waiter, or wait-for-exit, forget, reap), every exec kill goes
through the registration, and `kill_all` skips stale entries. Port it when
upstream fixes it. Found by the 2026-11-27 pi-go-review; the refute pass
confirmed upstream has the same shape at every point.
2026-12-15 (`0799481f2`, `3d0f76e`): every exec kill now goes through the
registration (groups keyed by token), and on Windows a group holds the
program's handle, so its pid cannot be reused there; on Unix exec still reaps
first and forgets at settle, as upstream, so the window stands.

**K57 — the env differential goldens predate `flushDir` (2026-12-01,
`1e0cc0cc0`; the oracle half closed 2026-12-25).** `env/differential_test.go`
leaves out pi's new random `flushDir` op until
`env/testdata/differential/{linux,darwin}.json` are re-captured from a
NodeExecutionEnv that has it (row 8's durable `flushDir`). The daemon oracles'
`hello` replies had a stale `features` list; both files now carry the full one
(`listFiles` to `stagedWrite`) by substitution, checked against a live x86_64
capture of the Rust daemon at `011a543e56`. Still owed there: fsyncdir rows in
`scenarios_test.go`'s `truncate-fsync-rename`.

**K58 — an empty JSON section reads as `{}` on the client (pre-existing, found 2026-12-03).** A daemon frame whose JSON length is 0 is dispatched as `{}` by `env/connection.go`'s frame parser, where upstream's client runs `JSON.parse("")`, which throws, so the frame is corrupt and the connection ends (`connection.ts` at `492bd42e5`, the `#onData` frame loop). No real daemon sends one (every reply carries at least `{}`); the empty-reads-as-`{}` rule in `env/internal/frame` is the daemon side's. Fix: fail with `lost("Corrupt frame from pi-env")` when the JSON section is empty, test-locked with a hand-built frame.

**K59 — parallel tool calls on one file register with the mutation queue in goroutine order, not request order (pre-existing, found 2026-12-14).** pi's parallel loop calls each tool's `execute` synchronously in order (`agent-loop.ts:646-647, 832-835` at `9a1e8eb23`) and edit and write reach `withFileMutationQueues`' registration before any await, so an edit and a later write of one file run in the order the model issued them. `agent/loop.go` starts one goroutine per call, and `coding/mutationqueue.go`'s `mutationRegistration` orders them by arrival at the lock: a write "before replacement" followed by an edit before→after ended as "after replacement" in 299 of 300 runs. The old per-path mutexes had the same race. Unported oracle: `file-mutation-queue.test.ts` "an edit and a later write of one file stay in request order" (both cases). Fix: a registration-order handshake in the loop (call i+1 starts once call i has registered or returned, e.g. a per-call turn token in ctx that `withFileMutationQueues` releases on registration).

**K60 — editing a directory reads `Error code: EISDIR` where pi surfaces readFile's raw error (pre-existing, found 2026-12-14).** pi's `access(R_OK|W_OK)` passes on a writable directory and `readFile` then rejects with `EISDIR: illegal operation on a directory, read`; Go's `accessReadWritable` (`coding/tooloperations.go`) opens with `O_RDWR`, which fails EISDIR, so edit reports `Could not edit file: d. Error code: EISDIR.` Fix: `syscall.Access(R_OK|W_OK)` on unix, so the default `ReadFile` (`localReadFile`, which already gives Node's EISDIR text) answers.

## Conventions

Standing procedure with no other home. Rules whose authority is a skill file
live there and are not repeated here.

**C1 — the base gate includes a cross-target Windows pass.** Run `GOOS=windows
go build ./...` and `GOOS=windows go vet ./...` as part of **every** base gate,
not only when a `//go:build windows` file changes. The constrained files
(`coding/proc_windows.go`, `coding/execenv_windows.go`,
`coding/shellpath_windows.go`) are called from *unconstrained* code, so a
rename in ordinary `coding/` code breaks `GOOS=windows` while touching no
constrained file. The darwin host gate never sees them.

**C2 — the port's exported Go surface follows pi's package index, not the TS
`export` keyword.** Upstream marks module-internal helpers `export` because its
test files are separate modules; a Go test in the same package reaches them for
free, so mirroring that `export` widens the public API for a reason that does not
exist in Go. The mirror ruling sharpens this rather than voiding it: mirror is
architectural, not lexical.

**C3 — keep upstream's stale names and its inline copies on shared machinery.**
When upstream generalizes a mechanism but keeps its original narrow name, the
port keeps that name too — renaming increases the distance to the stem and makes
every future diff harder to map. Recorded case (`80e62761f`): a finding proposed
renaming the bash-prefixed shared shell machinery once it served powershell;
refuted, because upstream did the same in that exact commit. Same class: do not
extract a repeated string literal into a Go constant where pi holds the same
inline copies at the same structural sites (the three `"Operation aborted"`
literals at `agent/loop.go:572,670,687`). This is about distance to the stem, not
style — it does not license transliterated TypeScript.

**C4 — a "pure rename" can still move the wire.** When a rename touches a
package that serializes errors or protocol payloads, grep the renamed identifier
inside **string literals**, not just as an identifier, and check whether any hit
crosses the protocol boundary. A diffstat that reads mechanical is not evidence:
an unasserted wire string is green both before and after. (`bb6a1cddc`: a renamed
literal was built into a `ProtocolError` with code `invalid_request` and passed
verbatim to the peer.)

**C6 — the port has no compat allowlist.** `ai.Model.Compat` is a bare
`json.RawMessage`. Upstream hunks that only register a compat key in a TypeBox
schema have no Go home and produce no delta. **The trap is the DEFAULT:** pi
writes `model.compat?.<key> ?? <default>` and several keys default to TRUE, where
Go's zero value is false — seed those in the reader's defaults literal rather
than leaving them implicit.

**C7 — a golden whose upstream source is gone is frozen, and its test cannot
pass empty.** When upstream deletes the source of a golden the port still uses,
the golden keeps its section, frozen at the last sha that had the source (so it
can never be regenerated by mistake), its generator says so, and the test
`t.Fatal`s on an empty section. A table-driven test whose table can become
empty is not a test: `TestAssertCompleteFrameMatchesUpstream` passed for a cycle
iterating nothing after the `assertCases` section was dropped (the test went
with `protocol/` in `83a344c`). A golden whose user the port deletes goes with
it; freezing is for goldens the port still uses.
