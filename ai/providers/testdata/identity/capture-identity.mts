// Captures the identity headers real pi's adapters send — the oracle behind
// TestIdentityHeadersMatchPi in package providers.
//
//   node --experimental-strip-types capture-identity.mts <pi-ai> <out.json> <label>
//   e.g. ... capture-identity.mts <node_modules>/@earendil-works/pi-ai identity-1.12.0.json 1.12.0
//
// <pi-ai> is either an installed npm build of @earendil-works/pi-ai (its dist
// is loaded) or a src extraction: a directory holding packages/ai at a sha
// (`git archive <sha> packages/ai` from the upstream clone) and a node_modules
// resolving pi-ai's dependencies (an npm build's), whose src is loaded. The
// committed capture is the npm 1.12.0 build's, the same as 1.11.0's but for the
// version; 1.11.0 was the first carrying the client token (ad224e730) and its
// first-party rule (aaf8155f37). The src procedure at ad224e730 with
// 1.10.0's node_modules reproduced an earlier capture (identity-ad224e730.json)
// byte for byte but for node's version, which is how this script was checked
// before the pi.dev rows were added.
//
// Each row is a request, described as data so the Go test replays the same
// one: the api, the model's provider, base URL and headers, the request's api
// key, identity, headers and session id, and how it is sent — the api's own
// stream ("adapter"), or streamSimple through createModels, optionally with a
// Models identity and a withClientIdentity wrapper ("models"). globalThis.fetch
// records the headers each request carries and answers 400, which no adapter
// retries. Only the names identity and attribution touch are recorded, with
// the headers a row's overrides name; a detailed User-Agent's runtime slot
// is node's here, which the Go test swaps for the port's.
import path from "node:path";
import fs from "node:fs";
import { pathToFileURL } from "node:url";

const [extraction, outFile, sha] = process.argv.slice(2);
if (!extraction || !outFile || !sha) {
	console.error("usage: node --experimental-strip-types capture-identity.mts <pi-ai> <out.json> <label>");
	process.exit(2);
}
// An npm build ships dist/*.js where the repository has src/*.ts.
const npm = fs.existsSync(path.join(extraction, "dist/models.js"));
const src = npm ? path.join(extraction, "dist") : path.join(extraction, "packages/ai/src");
const load = (file: string) =>
	import(pathToFileURL(path.join(src, npm ? file.replace(/\.ts$/, ".js") : file)).href);
const { normalizeContext } = await load("utils/transcript.ts");
const { createModels, createProvider } = await load("models.ts");
const {
	withClientIdentity,
	PI_ATTRIBUTION,
	getAttributionHeaders,
	getOpenCodeSessionHeaders,
	mergeClientIdentity,
	formatUserAgent,
	getIdentityHeaders,
} = await load("utils/identity.ts");
const { PI_AI_VERSION } = await load("utils/version.ts");
const apis: Record<string, { stream: Function; streamSimple: Function }> = {
	"openai-completions": await load("api/openai-completions.ts"),
	"openai-responses": await load("api/openai-responses.ts"),
	"anthropic-messages": await load("api/anthropic-messages.ts"),
	"google-generative-ai": await load("api/google-generative-ai.ts"),
	"pi-messages": await load("api/pi-messages.ts"),
};

const RECORDED = [
	"user-agent",
	"http-referer",
	"x-openrouter-title",
	"x-openrouter-categories",
	"x-billing-invoke-origin",
	"x-opencode-client",
	"x-opencode-session",
	"x-app",
];

type Identity = Record<string, unknown> | undefined;
type Row = {
	name: string;
	api: string;
	provider: string;
	baseUrl: string;
	modelHeaders?: Record<string, string>;
	apiKey?: string;
	identity?: Identity;
	headers?: Record<string, string | null>;
	sessionId?: string;
	via?: "adapter" | "models";
	modelsIdentity?: Identity;
	wrapperIdentity?: Identity;
	env?: Record<string, string>;
};

const PI = { name: "pi", url: "https://pi.dev", categories: ["cli-agent"] };
const ACME = { name: "acme", url: "https://acme.example" };
const OPENROUTER = "https://openrouter.ai/api/v1";
const NVIDIA = "https://integrate.api.nvidia.com/v1";
const OPENCODE = "https://opencode.ai/zen/v1";
const OTHER = "https://api.example.test/v1";
const LOCAL = "http://127.0.0.1:9"; // a base URL no host test matches (google's rows)
const PI_DEV = "https://pi.dev/api"; // first-party hosts carry the client token (aaf8155f37)
const RADIUS = "https://radius.pi.dev/v1";

// Every adapter: the defaults, each User-Agent mode, attribution on each target
// kind, null attribution, and the sources that outrank the identity.
const perAdapter = (api: string, baseUrls: { openrouter: string; nvidia: string; opencode: string; other: string }, apiKey = "key") => {
	const r = (name: string, row: Omit<Row, "name" | "api" | "apiKey"> & { apiKey?: string }): Row => ({
		name: `${api}: ${name}`,
		api,
		apiKey,
		...row,
	});
	return [
		r("no identity", { provider: "plain", baseUrl: baseUrls.other }),
		r("empty identity", { provider: "plain", baseUrl: baseUrls.other, identity: {} }),
		r("short", { provider: "plain", baseUrl: baseUrls.other, identity: { userAgent: "short", version: "9.9.9" } }),
		r("custom", { provider: "plain", baseUrl: baseUrls.other, identity: { userAgent: { custom: "acme/1.0" } } }),
		r("detailed version", { provider: "plain", baseUrl: baseUrls.other, identity: { userAgent: "detailed", version: "9.9.9" } }),
		r("client", { provider: "plain", baseUrl: baseUrls.other, identity: { version: "9.9.9", client: "pi-coding-agent" } }),
		r("short client", { provider: "plain", baseUrl: baseUrls.other, identity: { userAgent: "short", client: "pi-durable" } }),
		r("empty client", { provider: "plain", baseUrl: baseUrls.other, identity: { version: "9.9.9", client: "" } }),
		r("short empty client", { provider: "plain", baseUrl: baseUrls.other, identity: { userAgent: "short", client: "" } }),
		r("custom ignores the client", { provider: "plain", baseUrl: baseUrls.other, identity: { userAgent: { custom: "acme/1.0" }, client: "pi-coding-agent" } }),
		r("no attribution by default", { provider: "openrouter", baseUrl: baseUrls.openrouter }),
		r("pi on openrouter", { provider: "openrouter", baseUrl: baseUrls.openrouter, identity: { attribution: PI } }),
		r("acme on openrouter, no categories", { provider: "openrouter", baseUrl: baseUrls.openrouter, identity: { attribution: ACME } }),
		r("acme on openrouter, empty categories", {
			provider: "openrouter",
			baseUrl: baseUrls.openrouter,
			identity: { attribution: { ...ACME, categories: [] } },
		}),
		r("acme on openrouter, two categories", {
			provider: "openrouter",
			baseUrl: baseUrls.openrouter,
			identity: { attribution: { ...ACME, categories: ["cli-agent", "cloud-agent"] } },
		}),
		r("null attribution", { provider: "openrouter", baseUrl: baseUrls.openrouter, identity: { attribution: null } }),
		r("pi on nvidia", { provider: "nvidia", baseUrl: baseUrls.nvidia, identity: { attribution: PI } }),
		r("nvidia capitalizes ß", { provider: "nvidia", baseUrl: baseUrls.nvidia, identity: { attribution: { name: "ßeta", url: "x" } } }),
		r("nvidia keeps a capital", { provider: "nvidia", baseUrl: baseUrls.nvidia, identity: { attribution: { name: "Über", url: "x" } } }),
		r("pi on opencode", { provider: "opencode", baseUrl: baseUrls.opencode, identity: { attribution: PI } }),
		r("pi on another provider", { provider: "plain", baseUrl: baseUrls.other, identity: { attribution: PI } }),
		r("pi on cloudflare", { provider: "cloudflare-workers-ai", baseUrl: baseUrls.other, identity: { attribution: PI } }),
		r("model User-Agent outranks the identity", {
			provider: "plain",
			baseUrl: baseUrls.other,
			modelHeaders: { "User-Agent": "model-agent/1.0" },
			identity: { userAgent: { custom: "acme" } },
		}),
		r("model attribution header outranks the identity", {
			provider: "openrouter",
			baseUrl: baseUrls.openrouter,
			modelHeaders: { "X-OpenRouter-Title": "model-title" },
			identity: { attribution: PI },
		}),
		r("request marker removes the User-Agent", { provider: "plain", baseUrl: baseUrls.other, headers: { "user-agent": null } }),
		r("request marker removes an attribution header", {
			provider: "openrouter",
			baseUrl: baseUrls.openrouter,
			identity: { attribution: PI, userAgent: "short" },
			headers: { "HTTP-Referer": null },
		}),
		r("request header outranks the identity", {
			provider: "openrouter",
			baseUrl: baseUrls.openrouter,
			identity: { attribution: PI },
			headers: { "X-OpenRouter-Title": "request-title", "User-Agent": "request-agent" },
		}),
	];
};

const hosted = { openrouter: OPENROUTER, nvidia: NVIDIA, opencode: OPENCODE, other: OTHER };
const local = { openrouter: LOCAL, nvidia: LOCAL, opencode: LOCAL, other: LOCAL };
const rows: Row[] = [
	...perAdapter("openai-completions", hosted),
	...perAdapter("openai-responses", hosted),
	...perAdapter("anthropic-messages", hosted, "sk-ant-api-test"),
	...perAdapter("pi-messages", hosted),
	...perAdapter("google-generative-ai", local),
	// Host-matched targets under custom provider names.
	{ name: "custom provider on openrouter's host", api: "openai-completions", provider: "my-router", baseUrl: OPENROUTER, apiKey: "key", identity: { attribution: PI } },
	{ name: "custom provider on nvidia's host", api: "openai-completions", provider: "custom-nim", baseUrl: NVIDIA, apiKey: "key", identity: { attribution: ACME } },
	{ name: "custom provider on opencode's host", api: "openai-completions", provider: "custom", baseUrl: OPENCODE, apiKey: "key", identity: { attribution: ACME } },
	{ name: "a subdomain is not nvidia's host", api: "openai-completions", provider: "custom", baseUrl: "https://x.integrate.api.nvidia.com/v1", apiKey: "key", identity: { attribution: PI } },
	{ name: "vercel gateway is not attributed", api: "openai-completions", provider: "vercel-ai-gateway", baseUrl: "https://ai-gateway.vercel.sh/v1", apiKey: "key", identity: { attribution: PI } },
	// Anthropic's other two client branches.
	{ name: "anthropic OAuth sends Claude Code's identity, not the client's", api: "anthropic-messages", provider: "anthropic", baseUrl: OTHER, apiKey: "sk-ant-oat-test", identity: { userAgent: { custom: "acme" }, attribution: PI } },
	{ name: "anthropic OAuth on openrouter is not attributed", api: "anthropic-messages", provider: "openrouter", baseUrl: OPENROUTER, apiKey: "sk-ant-oat-test", identity: { attribution: PI } },
	{ name: "anthropic copilot keeps the identity", api: "anthropic-messages", provider: "github-copilot", baseUrl: OTHER, apiKey: "sk-ant-oat-test", identity: { userAgent: "short" } },
	{ name: "copilot model User-Agent outranks the identity", api: "openai-completions", provider: "github-copilot", baseUrl: OTHER, apiKey: "key", modelHeaders: { "User-Agent": "GitHubCopilotChat/0.35.0" }, identity: { userAgent: { custom: "acme" } } },
	// The OAuth branch has no client User-Agent slot any more, so any spelling of
	// a request's User-Agent lands after Claude Code's and wins.
	...[
		["User-Agent", "custom-client"],
		["user-agent", "custom-client"],
		["USER-AGENT", "custom-client"],
		["User-Agent", null],
		["user-agent", null],
	].map(([name, value]): Row => ({
		name: `anthropic OAuth: request ${name} ${value === null ? "marker" : "value"}`,
		api: "anthropic-messages",
		provider: "anthropic",
		baseUrl: OTHER,
		apiKey: "sk-ant-oat-test",
		headers: { [name as string]: value },
	})),
	// ANTHROPIC_CUSTOM_HEADERS goes under the client's object, where the SDK
	// constructor spreads it.
	...[
		["sk-ant-api-test", "user-agent: env"],
		["sk-ant-api-test", "User-Agent: env"],
		["sk-ant-oat-test", "user-agent: env"],
		["sk-ant-oat-test", "User-Agent: env"],
		["sk-ant-api-test", "HTTP-Referer: env"],
	].map(([apiKey, env]): Row => ({
		name: `anthropic ${apiKey.includes("oat") ? "OAuth" : "api key"}: ANTHROPIC_CUSTOM_HEADERS ${env}`,
		api: "anthropic-messages",
		provider: "openrouter",
		baseUrl: OPENROUTER,
		apiKey,
		identity: { attribution: PI },
		env: { ANTHROPIC_CUSTOM_HEADERS: env },
	})),
	// Cross-source spellings: google and pi-messages fold each source into a
	// record by lowercased name (providerHeadersToRecord), so a later source's
	// entry wins whatever spelling an earlier one used; the SDK adapters spread
	// one object, where a later source spelled like slot 0 writes back into it.
	...["openai-completions", "openai-responses", "anthropic-messages", "google-generative-ai", "pi-messages"].flatMap((api): Row[] => {
		const base = api === "google-generative-ai" ? LOCAL : OTHER;
		const router = api === "google-generative-ai" ? LOCAL : OPENROUTER;
		const key = api === "anthropic-messages" ? "sk-ant-api-test" : "key";
		return [
			{ name: `${api}: request User-Agent over model user-agent`, api, provider: "plain", baseUrl: base, apiKey: key, identity: { userAgent: { custom: "I" } }, modelHeaders: { "user-agent": "M" }, headers: { "User-Agent": "O" } },
			{ name: `${api} models: request User-Agent over model user-agent`, api, provider: "plain", baseUrl: base, apiKey: key, via: "models", identity: { userAgent: { custom: "I" } }, modelHeaders: { "user-agent": "M" }, headers: { "User-Agent": "O" } },
			{ name: `${api}: request User-Agent marker over model user-agent`, api, provider: "plain", baseUrl: base, apiKey: key, modelHeaders: { "user-agent": "M" }, headers: { "User-Agent": null } },
			{ name: `${api}: request attribution spelling over the model's`, api, provider: "openrouter", baseUrl: router, apiKey: key, identity: { attribution: PI }, modelHeaders: { "x-openrouter-title": "M" }, headers: { "X-OpenRouter-Title": "O" } },
			{ name: `${api}: two spellings in one request`, api, provider: "plain", baseUrl: base, apiKey: key, headers: { "USER-AGENT": "x", "User-Agent": "y" } },
		];
	}),
	// The client token reaches first-party hosts only: pi.dev and its
	// subdomains (aaf8155f37). google's rows cannot name a host (see LOCAL).
	...["openai-completions", "openai-responses", "anthropic-messages", "pi-messages"].flatMap((api): Row[] => {
		const key = api === "anthropic-messages" ? "sk-ant-api-test" : "key";
		const r = (name: string, row: Omit<Row, "name" | "api" | "apiKey">): Row => ({ name: `${api}: ${name}`, api, apiKey: key, ...row });
		return [
			r("default client on pi.dev", { provider: "plain", baseUrl: PI_DEV }),
			r("client on pi.dev", { provider: "plain", baseUrl: PI_DEV, identity: { version: "9.9.9", client: "pi-coding-agent" } }),
			r("short client on radius.pi.dev", { provider: "radius", baseUrl: RADIUS, identity: { userAgent: "short", client: "pi-coding-agent" } }),
			r("short empty client on radius.pi.dev", { provider: "radius", baseUrl: RADIUS, identity: { userAgent: "short", client: "" } }),
			r("custom on pi.dev ignores the client", { provider: "plain", baseUrl: PI_DEV, identity: { userAgent: { custom: "acme/1.0" }, client: "pi-coding-agent" } }),
			r("client on a look-alike host", { provider: "plain", baseUrl: "https://pi.dev.example.com/v1", identity: { userAgent: "short", client: "pi-coding-agent" } }),
			r("client on another .dev host", { provider: "plain", baseUrl: "https://notpi.dev/v1", identity: { userAgent: "short", client: "pi-coding-agent" } }),
			r("pi.dev's provider name is not its host", { provider: "pi.dev", baseUrl: OTHER, identity: { userAgent: "short", client: "pi-coding-agent" } }),
			r("openrouter attribution on radius.pi.dev", { provider: "openrouter", baseUrl: RADIUS, identity: { userAgent: "short", attribution: PI } }),
		];
	}),
	// pi-messages' fixed headers are part of its record now.
	{ name: "pi-messages request marker removes accept", api: "pi-messages", provider: "plain", baseUrl: OTHER, apiKey: "key", headers: { accept: null } },
	// Session headers: no adapter adds x-opencode-session itself.
	{ name: "adapter: opencode session is not the adapter's", api: "openai-completions", provider: "opencode", baseUrl: OPENCODE, apiKey: "key", sessionId: "session-1", identity: { attribution: PI } },
	// The Models layer: its identity, a wrapper's, the request's, and the session header.
	...["openai-completions", "anthropic-messages", "google-generative-ai", "pi-messages"].flatMap((api): Row[] => {
		const base = api === "google-generative-ai" ? LOCAL : OPENROUTER;
		const opencode = api === "google-generative-ai" ? LOCAL : OPENCODE;
		const first = api === "google-generative-ai" ? LOCAL : RADIUS;
		const key = api === "anthropic-messages" ? "sk-ant-api-test" : "key";
		return [
			{ name: `${api} models: default identity`, api, provider: "openrouter", baseUrl: base, apiKey: key, via: "models" },
			{ name: `${api} models: Models identity`, api, provider: "openrouter", baseUrl: base, apiKey: key, via: "models", modelsIdentity: { attribution: { name: "models", url: "https://acme.example" }, userAgent: "short" } },
			{ name: `${api} models: wrapper over Models`, api, provider: "openrouter", baseUrl: base, apiKey: key, via: "models", modelsIdentity: { attribution: { name: "models", url: "https://acme.example" }, userAgent: "short" }, wrapperIdentity: { attribution: { name: "wrapper", url: "https://acme.example" } } },
			{ name: `${api} models: request over wrapper`, api, provider: "openrouter", baseUrl: base, apiKey: key, via: "models", modelsIdentity: { userAgent: "short" }, wrapperIdentity: { attribution: PI }, identity: { attribution: null, version: "2.0.0" } },
			{ name: `${api} models: clients by layer`, api, provider: "openrouter", baseUrl: base, apiKey: key, via: "models", modelsIdentity: { userAgent: "short", client: "models" }, wrapperIdentity: { client: "pi-durable" } },
			{ name: `${api} models: request client over wrapper`, api, provider: "openrouter", baseUrl: base, apiKey: key, via: "models", modelsIdentity: { userAgent: "short" }, wrapperIdentity: { client: "pi-durable" }, identity: { attribution: null, client: "pi-coding-agent" } },
			{ name: `${api} models: request empty client over Models`, api, provider: "plain", baseUrl: base, apiKey: key, via: "models", modelsIdentity: { client: "models" }, identity: { client: "" } },
			{ name: `${api} models: clients by layer on radius.pi.dev`, api, provider: "openrouter", baseUrl: first, apiKey: key, via: "models", modelsIdentity: { userAgent: "short", client: "models" }, wrapperIdentity: { client: "pi-durable" } },
			{ name: `${api} models: request client over wrapper on radius.pi.dev`, api, provider: "openrouter", baseUrl: first, apiKey: key, via: "models", modelsIdentity: { userAgent: "short" }, wrapperIdentity: { client: "pi-durable" }, identity: { attribution: null, client: "pi-coding-agent" } },
			{ name: `${api} models: request empty client over Models on pi.dev`, api, provider: "plain", baseUrl: first, apiKey: key, via: "models", modelsIdentity: { client: "models" }, identity: { userAgent: "short", client: "" } },
			{ name: `${api} models: request version over Models`, api, provider: "plain", baseUrl: base, apiKey: key, via: "models", modelsIdentity: { version: "1.0.0" }, identity: { userAgent: "detailed", version: "2.0.0" } },
			{ name: `${api} models: opencode session`, api, provider: "custom-opencode", baseUrl: opencode, apiKey: key, via: "models", sessionId: "session-1" },
			{ name: `${api} models: opencode session by provider name`, api, provider: "opencode", baseUrl: base, apiKey: key, via: "models", sessionId: "session-1" },
			{ name: `${api} models: model header outranks the session`, api, provider: "opencode", baseUrl: opencode, apiKey: key, via: "models", sessionId: "session-1", modelHeaders: { "X-OpenCode-Session": "model" } },
			{ name: `${api} models: request header outranks the session`, api, provider: "opencode", baseUrl: opencode, apiKey: key, via: "models", sessionId: "session-1", headers: { "X-OpenCode-Session": "request" } },
			{ name: `${api} models: request marker removes the session`, api, provider: "opencode", baseUrl: opencode, apiKey: key, via: "models", sessionId: "session-1", headers: { "x-opencode-session": null } },
			{ name: `${api} models: no session on another host`, api, provider: "plain", baseUrl: base, apiKey: key, via: "models", sessionId: "session-1" },
			{ name: `${api} models: opencode attribution with session`, api, provider: "opencode", baseUrl: opencode, apiKey: key, via: "models", sessionId: "session-1", identity: { attribution: PI } },
		];
	}),
];

const model = (row: Row) => ({
	id: "test-model",
	name: "Test Model",
	api: row.api,
	provider: row.provider,
	baseUrl: row.baseUrl,
	reasoning: false,
	input: ["text"],
	cost: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0 },
	contextWindow: 128000,
	maxTokens: 4096,
	...(row.modelHeaders ? { headers: row.modelHeaders } : {}),
});

const context = { messages: [{ role: "user", content: "hello", timestamp: 1 }] };

async function send(row: Row): Promise<Record<string, string>> {
	let captured: Headers | undefined;
	const realFetch = globalThis.fetch;
	const savedEnv: Record<string, string | undefined> = {};
	for (const [name, value] of Object.entries(row.env ?? {})) {
		savedEnv[name] = process.env[name];
		process.env[name] = value;
	}
	globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
		captured = new Request(input, init).headers;
		return new Response(JSON.stringify({ error: { message: "captured" } }), {
			status: 400,
			headers: { "content-type": "application/json" },
		});
	}) as typeof fetch;
	try {
		const m = model(row);
		const options: Record<string, unknown> = {};
		if (row.identity !== undefined) options.identity = row.identity;
		if (row.headers) options.headers = row.headers;
		if (row.sessionId) options.sessionId = row.sessionId;
		const api = apis[row.api];
		if (row.via === "models") {
			const models = createModels(row.modelsIdentity ? { identity: row.modelsIdentity } : undefined);
			models.setProvider(
				createProvider({
					id: row.provider,
					auth: { apiKey: { name: "Test", resolve: async () => ({ auth: { apiKey: row.apiKey } }) } },
					models: [m],
					api: { stream: api.stream, streamSimple: api.streamSimple },
				}),
			);
			const target = row.wrapperIdentity ? withClientIdentity(models, row.wrapperIdentity) : models;
			await target.streamSimple(m, context, options).result();
		} else {
			await api.stream(m, normalizeContext(context), { apiKey: row.apiKey, ...options }).result();
		}
	} finally {
		globalThis.fetch = realFetch;
		for (const [name, value] of Object.entries(savedEnv)) {
			if (value === undefined) delete process.env[name];
			else process.env[name] = value;
		}
	}
	if (!captured) throw new Error(`${row.name}: no request was sent`);
	const names = new Set([...RECORDED, ...Object.keys(row.headers ?? {}).map((n) => n.toLowerCase())]);
	const out: Record<string, string> = {};
	for (const name of [...names].sort()) {
		const value = captured.get(name);
		if (value !== null) out[name] = value;
	}
	return out;
}

// The functions themselves, on targets no request can reach (a base URL that
// is not a URL) and on the merge's edge cases.
const targets = [
	{ provider: "custom", baseUrl: "not-a-url-openrouter.ai" },
	{ provider: "custom", baseUrl: "not a url opencode.ai" },
	{ provider: "custom", baseUrl: "https://OPENCODE.AI/zen" },
	{ provider: "custom", baseUrl: "https://opencode.ai:8443/zen" },
	{ provider: "custom", baseUrl: "https://user@integrate.api.nvidia.com/v1" },
	{ provider: "custom", baseUrl: "HTTPS://INTEGRATE.API.NVIDIA.COM/v1" },
	{ provider: "custom", baseUrl: "foo://OPENCODE.AI/x" },
	{ provider: "custom", baseUrl: "foo://opencode.ai/x" },
	{ provider: "custom", baseUrl: "https://opencode.ai./zen" },
	{ provider: "custom", baseUrl: "integrate.api.nvidia.com/v1" },
	{ provider: "custom", baseUrl: " https://opencode.ai/zen" },
	{ provider: "custom", baseUrl: "https://opencode.ai/zen\n" },
	{ provider: "custom", baseUrl: "https://open\tcode.ai/zen" },
	{ provider: "custom", baseUrl: "https:\\\\opencode.ai\\zen" },
	{ provider: "custom", baseUrl: "HTTPS:\\\\OPENCODE.AI" },
	{ provider: "custom", baseUrl: "foo:\\\\opencode.ai" },
	{ provider: "custom", baseUrl: "\u0000https://opencode.ai/zen" },
	{ provider: "opencode-go", baseUrl: "" },
	{ provider: "", baseUrl: "" },
];
// getIdentityHeaders' first-party test (aaf8155f37) on hosts no request row
// names: pi.dev and its subdomains in any spelling the URL parser accepts.
const firstPartyTargets = [
	...targets,
	{ provider: "custom", baseUrl: "https://pi.dev/api" },
	{ provider: "custom", baseUrl: "https://radius.pi.dev/v1" },
	{ provider: "custom", baseUrl: "http://a.b.pi.dev" },
	{ provider: "custom", baseUrl: "https://PI.DEV/x" },
	{ provider: "custom", baseUrl: "HTTPS://RADIUS.PI.DEV" },
	{ provider: "custom", baseUrl: "https://pi.dev:8443/x" },
	{ provider: "custom", baseUrl: "https://user@pi.dev/x" },
	{ provider: "custom", baseUrl: "https://pi.dev./x" },
	{ provider: "custom", baseUrl: "https://pi.dev@evil.example/x" },
	{ provider: "custom", baseUrl: "https://evil.example/pi.dev" },
	{ provider: "custom", baseUrl: "https://evil.example/?.pi.dev" },
	{ provider: "custom", baseUrl: "https://notpi.dev/v1" },
	{ provider: "custom", baseUrl: "https://pi.dev.example.com/v1" },
	{ provider: "custom", baseUrl: "https://pi.devx/v1" },
	{ provider: "custom", baseUrl: "foo://pi.dev/x" },
	{ provider: "custom", baseUrl: "foo://PI.DEV/x" },
	{ provider: "custom", baseUrl: " https://pi.dev/api" },
	{ provider: "custom", baseUrl: "https://pi.\tdev/api" },
	{ provider: "custom", baseUrl: "https:\\\\radius.pi.dev\\v1" },
	{ provider: "custom", baseUrl: "pi.dev" },
	{ provider: "custom", baseUrl: "not a url" },
	{ provider: "pi.dev", baseUrl: "" },
];
// Hosts only a WHATWG parser reads as pi does: percent-encoded and Unicode
// full stops, ignored code points, a missing "//", a path no other URL
// parser accepts, and the ports and hosts that make new URL throw. These
// feed every host test, after the rows above so those stay as captured.
const whatwgTargets = [
	{ provider: "custom", baseUrl: "https://pi%2Edev/x" },
	{ provider: "custom", baseUrl: "https://pi\uFF0Edev/x" },
	{ provider: "custom", baseUrl: "https://pi\u3002dev/x" },
	{ provider: "custom", baseUrl: "https://pi\u00AD.dev/x" },
	{ provider: "custom", baseUrl: "https:pi.dev" },
	{ provider: "custom", baseUrl: "http://pi.dev/%zz" },
	{ provider: "custom", baseUrl: "https://pi.dev:99999/" },
	{ provider: "custom", baseUrl: "https://evil.com%2Fpi.dev/" },
	{ provider: "custom", baseUrl: "https://RADIUS.PI%2EDEV/v1" },
	{ provider: "custom", baseUrl: "https://\uFF30\uFF29.dev/x" },
	{ provider: "custom", baseUrl: "https://opencode%2Eai/zen" },
	{ provider: "custom", baseUrl: "https://opencode\u3002ai/zen" },
	{ provider: "custom", baseUrl: "https:opencode.ai/zen" },
	{ provider: "custom", baseUrl: "https://opencode.ai:99999/zen" },
	{ provider: "custom", baseUrl: "https://integrate.api.nvidia.com/%zz" },
	{ provider: "custom", baseUrl: "https://evil.com%2Fopencode.ai/" },
	{ provider: "custom", baseUrl: "http://[::1]:9/v1" },
	{ provider: "custom", baseUrl: "http://0x7f.1/v1" },
];
const userAgentIdentities: Identity[] = [
	undefined,
	{ userAgent: "short" },
	{ userAgent: "short", client: "pi-coding-agent" },
	{ userAgent: "short", client: "" },
	{ userAgent: { custom: "acme/1.0" }, client: "pi-coding-agent" },
	{ version: "9.9.9", client: "pi-roam", attribution: PI },
];
const identities: Identity[] = [
	undefined,
	{ attribution: PI },
	{ attribution: { name: "", url: "" } },
	{ attribution: { name: "a", url: "u", categories: [""] } },
];
const merges: Identity[][] = [
	[],
	[undefined, undefined],
	[{}],
	[{ attribution: PI, userAgent: "short" }, { attribution: undefined, version: "1.0.0" }],
	[{ attribution: PI }, { attribution: null }],
	[{ attribution: null }, { attribution: PI }],
	[{ userAgent: { custom: "a" } }, { userAgent: "detailed" }, undefined],
	[{ version: "1.0.0" }, { version: "" }],
	[{ attribution: PI, userAgent: "short", client: "pi-agent-core" }, { attribution: undefined, version: "1.0.0" }],
	[{ client: "pi-agent-core" }, { client: "pi-coding-agent" }],
	[{ client: "pi-agent-core" }, { client: "" }],
	[{ client: "" }, { client: undefined }, {}],
];
const functions = {
	attribution: [...targets, ...whatwgTargets].flatMap((target) =>
		identities.map((identity) => ({ target, identity, headers: getAttributionHeaders(target, identity) })),
	),
	identityHeaders: [...firstPartyTargets, ...whatwgTargets].flatMap((target) =>
		userAgentIdentities.map((identity) => ({ target, identity, headers: getIdentityHeaders(target, identity) })),
	),
	session: [...targets, ...whatwgTargets].map((target) => ({ target, headers: getOpenCodeSessionHeaders(target, "s") ?? null })),
	merge: merges.map((sources) => {
		const merged = mergeClientIdentity(...sources);
		return { sources, merged: merged === undefined ? "undefined" : merged };
	}),
	userAgent: [
		{ identity: { userAgent: { custom: "" } }, value: formatUserAgent({ userAgent: { custom: "" } }) },
		{ identity: { version: "" }, value: formatUserAgent({ version: "" }) },
		...[
			{ userAgent: "short", version: "9.9.9" },
			{ userAgent: "short", client: "pi-durable" },
			{ userAgent: "short", client: "" },
			{ userAgent: { custom: "acme/1.0" }, client: "pi-coding-agent" },
			{ userAgent: { custom: "" }, client: "" },
		].map((identity) => ({ identity, value: formatUserAgent(identity) })),
	],
};

const out = {
	sha,
	runtime: `node/${process.version}`,
	// The detailed User-Agent's default version: the build's own.
	piAiVersion: PI_AI_VERSION,
	piAttribution: PI_ATTRIBUTION,
	functions,
	rows: [] as (Row & { sent: Record<string, string> })[],
};
for (const row of rows) out.rows.push({ ...row, sent: await send(row) });
fs.writeFileSync(outFile, `${JSON.stringify(out, null, "\t")}\n`);
console.log(`captured ${out.rows.length} requests at ${sha} -> ${outFile}`);
