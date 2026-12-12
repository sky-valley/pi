// Captures how real pi resolves Cloudflare auth (providers/cloudflare-auth.ts:
// cloudflareWorkersAIAuth / cloudflareAIGatewayAuth, which builtinModels()
// gives the two cloudflare-* providers) and what that does to a request — the
// oracle behind TestCloudflareAuthMatchesPi.
//
//   node capture.mjs <pi npm dir> <out.json>
//   e.g. node capture.mjs ~/.cache/pi-npm/1.10.0 cloudflare-auth-1.10.0.json
//
// Every row runs under one ambient environment (CLOUDFLARE_* in process.env,
// which pi's default auth context reads) and, for the Models rows, one stored
// credential. It records checkAuth and getAuth (bare, and with request
// overrides) for both providers, the api-key login's prompts and credential,
// and for one model per Cloudflare api: what Models.stream and compat's
// stream() do with each request option set — the request's URL and auth
// headers, or the setup error when nothing is sent. Requests never leave the
// process: globalThis.fetch answers 401, which no SDK retries.
import fs from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";

const [npmDir, outFile] = process.argv.slice(2);
if (!npmDir || !outFile) {
	console.error("usage: node capture.mjs <pi npm dir> <out.json>");
	process.exit(2);
}
const pkg = path.join(npmDir, "node_modules/@earendil-works/pi-ai");
const version = JSON.parse(fs.readFileSync(path.join(pkg, "package.json"), "utf8")).version;
const load = (file) => import(pathToFileURL(path.join(pkg, "dist", file)).href);
const { builtinModels } = await load("providers/all.js");
const adapters = {
	"anthropic-messages": await load("api/anthropic-messages.js"),
	"openai-completions": await load("api/openai-completions.js"),
	"openai-responses": await load("api/openai-responses.js"),
};
const { InMemoryCredentialStore } = await load("auth/credential-store.js");
const compat = await load("compat.js");

const CF = ["CLOUDFLARE_API_KEY", "CLOUDFLARE_ACCOUNT_ID", "CLOUDFLARE_GATEWAY_ID"];
for (const name of Object.keys(process.env)) {
	if (name.startsWith("CLOUDFLARE_")) delete process.env[name];
}
function setEnv(env) {
	for (const name of CF) delete process.env[name];
	Object.assign(process.env, env);
}

// The only headers that carry Cloudflare auth.
const AUTH_HEADERS = ["authorization", "x-api-key", "cf-aig-authorization"];
let requests = [];
// What the oauth rows read besides auth: each request's anthropic-beta header
// and its body's first system block.
let details = [];
globalThis.fetch = async (input, init) => {
	const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
	const headers = new Headers(init?.headers ?? (input instanceof Request ? input.headers : undefined));
	const auth = {};
	for (const name of AUTH_HEADERS) {
		if (headers.has(name)) auth[name] = headers.get(name);
	}
	requests.push({ method: init?.method ?? "GET", url, headers: auth });
	let body;
	try {
		body = JSON.parse(typeof init?.body === "string" ? init.body : "");
	} catch {}
	details.push({ beta: headers.get("anthropic-beta"), systemFirst: body?.system?.[0]?.text ?? null });
	return new Response(JSON.stringify({ error: { message: "captured", type: "authentication_error" } }), {
		status: 401,
		headers: { "content-type": "application/json" },
	});
};

const envs = {
	none: {},
	key: { CLOUDFLARE_API_KEY: "env-key" },
	"blank-key": { CLOUDFLARE_API_KEY: "  ", CLOUDFLARE_ACCOUNT_ID: "env-account", CLOUDFLARE_GATEWAY_ID: "env-gateway" },
	"key-account": { CLOUDFLARE_API_KEY: "env-key", CLOUDFLARE_ACCOUNT_ID: "env-account" },
	"key-account-gateway": {
		CLOUDFLARE_API_KEY: "env-key",
		CLOUDFLARE_ACCOUNT_ID: "env-account",
		CLOUDFLARE_GATEWAY_ID: "env-gateway",
	},
	"account-gateway": { CLOUDFLARE_ACCOUNT_ID: "env-account", CLOUDFLARE_GATEWAY_ID: "env-gateway" },
};

const credentials = {
	none: undefined,
	"key-only": { type: "api_key", key: "stored-key" },
	"key-account": { type: "api_key", key: "stored-key", env: { CLOUDFLARE_ACCOUNT_ID: "stored-account" } },
	"key-account-gateway": {
		type: "api_key",
		key: "stored-key",
		env: { CLOUDFLARE_ACCOUNT_ID: "stored-account", CLOUDFLARE_GATEWAY_ID: "stored-gateway" },
	},
	"empty-key": {
		type: "api_key",
		key: "",
		env: { CLOUDFLARE_ACCOUNT_ID: "stored-account", CLOUDFLARE_GATEWAY_ID: "stored-gateway" },
	},
	"empty-account": { type: "api_key", key: "stored-key", env: { CLOUDFLARE_ACCOUNT_ID: "" } },
};

const overrideSets = {
	none: undefined,
	apiKey: { apiKey: "request-key" },
	env: { env: { CLOUDFLARE_ACCOUNT_ID: "request-account", CLOUDFLARE_GATEWAY_ID: "request-gateway" } },
	"apiKey-env": {
		apiKey: "request-key",
		env: { CLOUDFLARE_ACCOUNT_ID: "request-account", CLOUDFLARE_GATEWAY_ID: "request-gateway" },
	},
};

const optionSets = {
	...overrideSets,
	// An env naming the account alone: the gateway placeholder stays.
	"apiKey-account-env": { apiKey: "request-key", env: { CLOUDFLARE_ACCOUNT_ID: "request-account" } },
	"gateway-header": { headers: { "cf-aig-authorization": "Bearer request-header" } },
};

const models = [
	["cloudflare-workers-ai", "@cf/deepseek-ai/deepseek-v4.1-flash-1017"],
	["cloudflare-ai-gateway", "workers-ai/@cf/deepseek-ai/deepseek-v4.1-flash-1017"],
	["cloudflare-ai-gateway", "claude-haiku-4-5"],
	["cloudflare-ai-gateway", "gpt-4.1"],
];

function storeWith(credential) {
	const store = new InMemoryCredentialStore();
	return { store, ready: credential ? Promise.all(["cloudflare-workers-ai", "cloudflare-ai-gateway"].map((id) => store.modify(id, async () => structuredClone(credential)))) : Promise.resolve() };
}

async function outcome(stream) {
	requests = [];
	details = [];
	let result;
	try {
		for await (const _ of stream);
		result = await stream.result();
	} catch (error) {
		return { threw: String(error?.message ?? error) };
	}
	return {
		requests,
		stopReason: result.stopReason,
		// The 401's text is each SDK's own; only a setup error is pi's.
		errorMessage: requests.length === 0 ? (result.errorMessage ?? null) : null,
	};
}

function plain(value) {
	return value === undefined ? null : JSON.parse(JSON.stringify(value));
}

const out = { version, auth: [], login: [], stream: [], direct: [], oauth: [] };
for (const [envName, env] of Object.entries(envs)) {
	setEnv(env);
	for (const [credName, credential] of Object.entries(credentials)) {
		const { store, ready } = storeWith(credential);
		await ready;
		const runtime = builtinModels({ credentials: store });
		for (const provider of ["cloudflare-workers-ai", "cloudflare-ai-gateway"]) {
			const row = { env: envName, credential: credName, provider };
			row.checkAuth = plain(await runtime.checkAuth(provider));
			row.getAuth = {};
			for (const [overrideName, overrides] of Object.entries(overrideSets)) {
				row.getAuth[overrideName] = plain(await runtime.getAuth(provider, overrides));
			}
			out.auth.push(row);
		}
		for (const [provider, modelId] of models) {
			const model = runtime.getModel(provider, modelId);
			if (!model) throw new Error(`${provider}/${modelId} is not in the ${version} catalog`);
			for (const [optionName, options] of Object.entries(optionSets)) {
				const row = { env: envName, credential: credName, provider, modelId, api: model.api, options: optionName, entry: "models" };
				out.stream.push({ ...row, ...(await outcome(runtime.stream(model, { messages: [] }, options))) });
				if (credName === "none") {
					// compat has no credential store: its Cloudflare branch is compatModels.
					out.stream.push({ ...row, entry: "compat", ...(await outcome(compat.stream(model, { messages: [] }, options))) });
				}
			}
		}
	}
}
setEnv({});

for (const provider of ["cloudflare-workers-ai", "cloudflare-ai-gateway"]) {
	const { store } = storeWith(undefined);
	const runtime = builtinModels({ credentials: store });
	const prompts = [];
	const answers = ["login-key", "login-account", "login-gateway"];
	const credential = await runtime.login(provider, "api_key", {
		prompt: async (prompt) => {
			prompts.push(prompt);
			return answers[prompts.length - 1];
		},
		notify: () => {},
	});
	out.login.push({
		provider,
		name: runtime.getProvider(provider).auth.apiKey.name,
		prompts,
		credential,
		stored: await store.read(provider),
	});
}

// The adapters on their own, with a model of no Cloudflare provider: whether
// a request whose auth headers the options own goes out, or the SDK's own
// check of its auth headers (validateHeaders) refuses it.
const directOptions = {
	"gateway-header": { headers: { "cf-aig-authorization": "Bearer request-header" } },
	"gateway-header-no-authorization": { headers: { "cf-aig-authorization": "Bearer request-header", Authorization: null } },
	"gateway-header-no-x-api-key": { headers: { "cf-aig-authorization": "Bearer request-header", "x-api-key": null } },
	"key-empty-x-api-key": { apiKey: "request-key", headers: { "x-api-key": "" } },
	"key-no-x-api-key": { apiKey: "request-key", headers: { "X-Api-Key": null } },
	"key-empty-authorization": { apiKey: "request-key", headers: { Authorization: "" } },
	"key-no-authorization": { apiKey: "request-key", headers: { authorization: null } },
};
for (const [api, adapter] of Object.entries(adapters)) {
	const model = {
		id: "direct-model",
		name: "Direct Model",
		api,
		provider: "direct",
		baseUrl: "https://example.test/v1",
		reasoning: false,
		input: ["text"],
		cost: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0 },
		contextWindow: 10000,
		maxTokens: 1000,
	};
	for (const [optionName, options] of Object.entries(directOptions)) {
		out.direct.push({ api, options: optionName, ...(await outcome(adapter.stream(model, { messages: [] }, options))) });
	}
}

// An Anthropic OAuth token (sk-ant-oat...) as the key of a gateway request.
// compat sends an explicit key to the built-in provider, whose adapter sniffs
// it as for any provider: OAuth auth (Authorization: Bearer), the oauth beta
// and the Claude Code identity block. Through Models the gateway's auth owns
// the request's auth headers and hands the adapter no key, so nothing is
// sniffed whatever the stored key looks like.
setEnv(envs["key-account-gateway"]);
const oauthRows = {
	"compat-oauth-key": { entry: "compat", options: { apiKey: "sk-ant-oat01-capture" } },
	"compat-api-key": { entry: "compat", options: { apiKey: "request-key" } },
	"models-stored-oauth-key": { entry: "models", credential: { type: "api_key", key: "sk-ant-oat01-stored" } },
};
for (const [name, row] of Object.entries(oauthRows)) {
	const { store, ready } = storeWith(row.credential);
	await ready;
	const runtime = builtinModels({ credentials: store });
	const model = runtime.getModel("cloudflare-ai-gateway", "claude-haiku-4-5");
	const stream = row.entry === "compat" ? compat.stream(model, { messages: [] }, row.options) : runtime.stream(model, { messages: [] }, row.options);
	const result = await outcome(stream);
	out.oauth.push({ name, entry: row.entry, provider: model.provider, modelId: model.id, ...result, details });
}
setEnv({});

fs.writeFileSync(outFile, `${JSON.stringify(out, null, "\t")}\n`);
console.log(
	`wrote ${out.auth.length} auth, ${out.login.length} login, ${out.stream.length} stream, ${out.direct.length} direct and ${out.oauth.length} oauth rows to ${outFile}`,
);
