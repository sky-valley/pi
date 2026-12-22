// Captures how real pi classifies provider error text — the oracle behind
// TestIsRetryableAssistantErrorMatchesPi and TestProviderErrorPatternSourcesMatchPi
// in package ai.
//
//   node --experimental-strip-types capture.mts <extraction> <out.json> <sha>
//   e.g. ... capture.mts <dir> classify-968e93846.json 968e93846
//
// <extraction> holds packages/ai at <sha> (`git archive <sha> packages/ai` from
// the upstream clone) and a node_modules resolving pi-ai's dependencies (the npm
// build's). It is a src capture, checked against the build when a release
// ships the source it read (the BUILD wins): classify-968e93846.json was
// captured from src at the v1.11.0 release commit 968e93846 with the 1.11.0
// build's node_modules, and the 1.11.0 build's dist/utils/retry.js, evaluated
// with the same export appended, gives its two pattern sources, flags "i".
// Between 1a6ac0bd5 and 968e93846 only 0f4cef67b touched retry.ts (its
// "schema_enforcement_failed" alternative). Control: this script before
// 0f4cef67b's rows were added, at 1a6ac0bd5 with the 1.11.0 node_modules,
// reproduced classify-1a6ac0bd5.json byte for byte; with those rows, at
// 1a6ac0bd5, it differs from classify-968e93846.json only in the sha, the
// retryable source and the 2 rows 0f4cef67b's alternative decides
// (retryable false there). classify-1a6ac0bd5.json was
// captured from src at the v1.9.0 release commit 1a6ac0bd5 with the 1.9.0
// build's node_modules, and the 1.9.0 build's dist/utils/retry.js, evaluated
// with the same export appended, gives its two pattern sources, flags "i"
// (the 1.8.0 build's gives classify-84975815b.json's, so every alternative
// below through 84975815b's now ships). Control: this script at 84975815b,
// with the same node_modules, differs from classify-1a6ac0bd5.json only in the
// limit source and in the 10 rows e456b5e5d's three Google AI Ultra
// alternatives decide (retryable true there), and the script before those
// rows were added reproduced classify-84975815b.json byte for byte.
// classify-84975815b.json was
// captured from src at 84975815b with the 1.7.0 build's node_modules, and the
// same capture at 7a534dd19 gives it row for row. The 1.7.0 build (fb0fe8235)
// ships every alternative through 4f3d2be9a: its dist/utils/retry.js,
// evaluated with the same export appended, gives the two pattern sources this
// script captures at 4f3d2be9a, flags "i". It predates e67240c1f's
// "upstream.?sse.?stream.?failed", db5ee1b18's "provider stopped with:
// malformed_response" and 84975815b's "^throttling error:", so re-verify it
// against the first build that ships them. Control: this script at
// 84975815b^1 (19ad9ba80), with the same node_modules, differs from
// classify-84975815b.json only in the retryable source and in the 3 rows
// 84975815b's alternative decides (retryable false), and its sources are
// classify-db5ee1b18.json's. That file's control at db5ee1b18^1 (67349d9db)
// differed from it only in the retryable source and the 3 rows db5ee1b18's
// alternative decides, with classify-e67240c1f.json's sources; that file's
// control at e67240c1f^1 (c9c1899f7) differed from it only in the retryable
// source and the 3 rows e67240c1f's alternative decides; and before
// e67240c1f's rows were added, this script reproduced classify-4f3d2be9a.json
// at 4f3d2be9a byte for byte with the 1.7.0 build's node_modules. That file's
// own controls chain back through 0888fd79a, 8433532f9, a00a5048d, 25190b72c,
// fb62c069b, 30a3e0b1f (whose patterns are bb1a2b354's), 4699b5b26 and
// 9b88b94e2 to 566344046.
//
// Every row records three answers: isRetryableAssistantError on the message
// retry.test.ts would build (fauxAssistantMessage), and RegExp.prototype.test of
// the two module-private patterns it consults. Those constants are read by
// evaluating retry.ts's own text with an export appended, not a copy.
//
// The rows are pi's own retry.test.ts literals, the stop-reason guard, one row
// per pattern alternative that only that alternative matches (checked below:
// the capture fails if deleting any alternative would leave every row's answer
// unchanged), and the inputs where a JavaScript RegExp without the "u" flag
// and Go's RE2 disagree: "." never matches \r, U+2028 or U+2029, and an astral
// character is two UTF-16 code units a single "." cannot span; "i" folds ASCII
// letters only, so U+212A KELVIN SIGN is not "k" and U+017F LONG S is not "s";
// \S excludes \v and the Unicode spaces, where RE2's excludes ASCII space only.
// Rows also pin that "^" without the "m" flag is the start of the text, not of
// a line after \n, \r or U+2028, the reading the Go translation relies on.
import fs from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";

const [extraction, outFile, sha] = process.argv.slice(2);
if (!extraction || !outFile || !sha) {
	console.error("usage: node --experimental-strip-types capture.mts <extraction> <out.json> <sha>");
	process.exit(2);
}
const src = path.join(extraction, "packages/ai/src");
const load = (file: string) => import(pathToFileURL(path.join(src, file)).href);
const { fauxAssistantMessage } = await load("providers/faux.ts");
const { isRetryableAssistantError } = await load("utils/retry.ts");

const retryTs = path.join(src, "utils/retry.ts");
const patternsModule = path.join(src, "utils/.retry-patterns.tmp.mts");
fs.writeFileSync(
	patternsModule,
	fs.readFileSync(retryTs, "utf8") +
		"\nexport { NON_RETRYABLE_PROVIDER_LIMIT_ERROR_PATTERN, RETRYABLE_PROVIDER_ERROR_PATTERN };\n",
);
let limitPattern: RegExp;
let retryablePattern: RegExp;
try {
	({
		NON_RETRYABLE_PROVIDER_LIMIT_ERROR_PATTERN: limitPattern,
		RETRYABLE_PROVIDER_ERROR_PATTERN: retryablePattern,
	} = await import(pathToFileURL(patternsModule).href));
} finally {
	fs.rmSync(patternsModule);
}

type Row = { covers: string; stopReason?: string; errorMessage?: string; content?: string };
const error = (covers: string, errorMessage: string): Row => ({ covers, stopReason: "error", errorMessage });

// retry.test.ts constants at the sha.
const openAIExplicitRetryMessage =
	"An error occurred while processing your request. You can retry your request, or contact us through our help center at help.openai.com if the error persists. Please include the request ID req_******** in your message.";
const bedrockExplicitRetryMessage =
	'{"message":"The system encountered an unexpected error during processing. Try your request again."}';
const nvidiaNIMResourceExhaustedMessage = "ResourceExhausted: Worker local total request limit reached (288/48)";
const bunFetchSocketClosedMessage =
	"The socket connection was closed unexpectedly. For more information, pass `verbose: true` in the second argument to fetch()";
const openAIResponsesEarlyEofMessage = "OpenAI Responses stream ended before a terminal response event";
const wrappedDnsLookupError =
	"The pending stream has been canceled (caused by: getaddrinfo ENOTFOUND bedrock-runtime.us-east-1.amazonaws.com)";
const chatGPTUsageLimitMessage =
	'OpenAI API error (429): {"code":"subscription_sharing_usage_limit_exceeded","message":"Usage limit reached."}';
const chatGPTWorkspaceLimitMessage =
	'OpenAI API error (429): {"code":"subscription_sharing_workplace_individual_usage_limit_exceeded","message":"Usage limit reached."}';
const codexConnectionLimitError =
	"Codex error: Responses websocket connection limit reached (60 minutes). Create a new websocket connection to continue.";
const azurePeakLoadError =
	"The system is currently experiencing high demand and cannot process your request. Your request exceeds the maximum usage size allowed during peak load. For improved capacity reliability, consider switching to Provisioned Throughput.";

// Zhipu/Z.ai's plan usage limit (c719d5b08, #11537), sent as HTTP 429.
const ZHIPU_1308 = '"code"\\s*:\\s*"?1308(?![0-9])';
const zhipuUsageLimitMessage =
	'429 {"error":{"code":"1308","message":"Usage limit reached for 5 hour. Your limit will reset at 2026-10-29 18:00:00"}}';

// The status-code alternative (6e491cfa9): a code must not sit inside a longer word or number.
// fb62c069b added Cloudflare's 525.
const STATUS = "(?<![a-z0-9])(?:429|500|502|503|504|520|524|525)(?![a-z0-9])";

// Bare Node socket error codes (4699b5b26, #12128): a code must not be part of
// a longer identifier, which takes in "_".
const SOCKET = "(?<![a-z0-9_])(?:ECONNRESET|ECONNABORTED|ECONNREFUSED|ETIMEDOUT|EPIPE)(?![a-z0-9_])";

// Anthropic's internal error by its type (a00a5048d), with JavaScript \s around the colon.
const API_ERROR = '"type"\\s*:\\s*"api_error"';

const rows: Row[] = [
	// retry.test.ts "provider retry classification" and retryAssistantCall literals.
	error("pi: OpenAI explicit retry guidance", openAIExplicitRetryMessage),
	error("pi: Bedrock explicit retry guidance", bedrockExplicitRetryMessage),
	error("pi: NVIDIA NIM ResourceExhausted", nvidiaNIMResourceExhaustedMessage),
	error("pi: Bun fetch socket drop", bunFetchSocketClosedMessage),
	error("pi: upstream request buffer exhaustion", "Error: exceeded request buffer limit while retrying upstream"),
	error("pi: wrapped DNS lookup failure", wrappedDnsLookupError),
	error("pi: DNS ENOTFOUND", "connect ENOTFOUND api.example.com"),
	error("pi: DNS EAI_AGAIN", "EAI_AGAIN api.example.com"),
	error("pi: DNS getaddrinfo", "getaddrinfo failed for api.example.com"),
	error("pi: OpenAI Responses early EOF", openAIResponsesEarlyEofMessage),
	error("pi: limit wins over a retryable status", "429 quota exceeded"),
	error("pi: overloaded_error", "overloaded_error"),
	error("pi: Cloudflare 520 (#9627)", "520 status code (no body)"),
	error("pi: Azure peak load (#9669)", azurePeakLoadError),
	error("pi: Cloudflare 524", "524 status code (no body)"),
	error("pi: Cloudflare 525", "525 <!DOCTYPE html><title>SSL handshake failed</title>"),
	{ covers: "pi: not an error", content: "not an error" },
	error("pi: retryAssistantCall non-retryable", "insufficient_quota"),
	error("pi: retryAssistantCall transient", "terminated"),
	error("pi: ChatGPT subscription usage limit", chatGPTUsageLimitMessage),
	error("pi: ChatGPT Business workspace usage limit", chatGPTWorkspaceLimitMessage),
	error("pi: temporary ChatGPT usage error", "subscription_sharing_usage_unavailable: Usage cannot be checked."),
	error("pi: temporary ChatGPT user error", "subscription_sharing_user_unavailable: User cannot be loaded."),
	error("pi: HTTP/2 pending stream cancellation (#10379)", "The pending stream has been canceled"),
	error("pi: HTTP/2 pending stream cancellation (#10379)", "The pending stream has been canceled (caused by: socket closed)"),
	error("pi: service temporarily unavailable (#10965)", "The service is temporarily unavailable. Please retry later."),
	error("pi: Bedrock ServiceUnavailableException", "Service unavailable: The service is temporarily unavailable."),
	error("pi: node-fetch request failure (#10996)", "request to https://oauth2.googleapis.com/token failed, reason:"),
	error(
		"pi: node-fetch request failure (#10996)",
		"request to https://oauth2.googleapis.com/token failed, reason: connect ECONNREFUSED 127.0.0.1:9",
	),
	error("pi: gateway upstream failure (#10920)", "unknown: Unable to forward upstream stream"),
	error("pi: gateway upstream failure (#10920)", "upstream_error: Upstream request failed"),
	error("pi: gateway upstream failure (#10920)", "upstream_stream_read_error: Upstream response stream was interrupted"),
	error("pi: gateway upstream failure (#10920)", "Upstream HTTP/2 stream failed"),
	// retry.test.ts regression for #12605 (e67240c1f): the same gateway's SSE wording.
	error("pi: gateway upstream failure (#12605)", "upstream_error: upstream SSE stream failed"),
	// CHANGELOG wording of the alternatives whose commits added no test.
	error("pi: model at capacity (#10278)", "Selected model is at capacity"),
	error("pi: server busy (#10543)", "server_busy"),
	error("pi: server busy (#10543)", "servers are currently busy"),
	error("pi: upstream provider returned an error (#10842)", "The upstream provider returned an error"),
	// retry.test.ts regression for #11057 (6e491cfa9): status codes inside ids or longer numbers.
	error(
		"pi: status code inside a request id (#11057)",
		'401 {"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"},"request_id":"req_011CU503xyz"}',
	),
	error("pi: status code inside a longer number (#11057)", "400 image exceeds 5 MB maximum: 5316784 bytes > 5242880 bytes"),
	// CHANGELOG wording of 29057ece3, which added no test (#11057).
	error(
		"pi: Codex CLI disconnect relayed by a proxy (#11057)",
		"stream disconnected before completion: stream closed before response.completed",
	),
	// retry.test.ts regression for #11879 (566344046): gateway wording for a stream cut short mid-reply.
	error(
		"pi: stream cut short mid-reply (#11879)",
		"Claude Code's stream from Anthropic was cut short after the reply had begun",
	),
	// retry.test.ts regression for #12064 (9b88b94e2): gateway wording for a closed connection.
	error(
		"pi: gateway closed connection (#12064)",
		'{"type":"error","error":{"type":"api_error","message":"Connection closed."}}',
	),
	// retry.test.ts regression for #12128 (4699b5b26): bare Node socket error codes,
	// and codes inside longer identifiers.
	error("pi: Node socket error code (#12128)", "read ECONNRESET"),
	error("pi: Node socket error code (#12128)", "connect ETIMEDOUT 140.82.113.3:443"),
	error("pi: Node socket error code (#12128)", "write EPIPE"),
	error("pi: Node socket error code (#12128)", "connect ECONNREFUSED 127.0.0.1:443"),
	error("pi: Node socket error code (#12128)", "ECONNABORTED"),
	error("pi: Node socket error code (#12128)", "Connection reset by peer"),
	error("pi: socket code inside an identifier (#12128)", "Invalid value EXECONNRESET"),
	error("pi: socket code inside an identifier (#12128)", "Unknown field ETIMEDOUTX"),
	error("pi: socket code inside an identifier (#12128)", "Invalid key ERR_EPIPE_ID"),
	// retry.test.ts regression for #12124 (bb1a2b354): the Codex WebSocket
	// lifetime limit, as text and as code, and a generic connection limit.
	error("pi: Codex websocket connection limit (#12124)", codexConnectionLimitError),
	error("pi: Codex websocket connection limit (#12124)", "Codex error: websocket_connection_limit_reached"),
	error("pi: generic connection limit (#12124)", "connection limit reached"),
	// retry.test.ts regression for #12227 (25190b72c): gateway mid-stream
	// `event: error` frames without a status code, and lasting "provider
	// unavailable" wording that must not retry.
	error("pi: gateway provider failure (#12227)", "The provider is temporarily unavailable. Retry shortly."),
	error("pi: gateway provider failure (#12227)", "The upstream provider is temporarily unavailable. Try again shortly."),
	error("pi: gateway provider failure (#12227)", "The provider ended the response before it was complete."),
	error("pi: gateway provider failure (#12227)", "The connection to the provider was reset. Retry shortly."),
	error("pi: gateway provider failure (#12227)", "The provider reported a failure while generating the response."),
	error("pi: lasting provider unavailable (#12227)", "Provider unavailable for this model"),
	error("pi: lasting provider unavailable (#12227)", "The provider is unavailable in your region"),
	// retry.test.ts rows of a00a5048d: temporary provider failures, and what
	// must still not retry.
	error("pi: temporary provider failure", "Unable to process request. Repeat the request later."),
	error(
		"pi: temporary provider failure",
		"waited 73.4s in queue, reaching this model's admission ceiling of 60s; retry after the hinted delay",
	),
	error(
		"pi: temporary provider failure",
		'{"type":"error","error":{"details":null,"type":"api_error","message":"Unable to complete this request right now. Please try again."},"request_id":"req_011CgfE1bTgPTDsor4TsApFv"}',
	),
	error("pi: temporary provider failure", "Provider finish_reason: error"),
	error("pi: temporary provider failure", "Provider returned an empty response"),
	error("pi: temporary provider failure", "Upstream error from Relace: The model stopped before completing the response."),
	error("pi: does not retry", "The operation was aborted"),
	error(
		"pi: does not retry",
		'{"type":"error","error":{"type":"invalid_request_error","message":"messages: at least one message is required"}}',
	),
	error("pi: does not retry", "Provider finish_reason: content_filter"),
	error("pi: does not retry", '{"type":"error","error":{"type":"api_error","message":"Monthly quota exceeded"}}'),
	// retry.test.ts regression for #12240 and #2952 (0888fd79a): the request-rate
	// throttle wording of OpenAI's 429 `slow_down` (Codex) and Alibaba Qwen.
	error("pi: request-rate throttle (#12240)", "Your request rate increased too quickly"),
	error(
		"pi: request-rate throttle (#2952)",
		"Request rate increased too quickly. To ensure system stability, please adjust your client logic to scale requests more smoothly over time.",
	),
	// mistral-raw-stop-reason.test.ts (4f3d2be9a, #10487): Mistral's
	// `finish_reason: "error"` now reads like every other unmapped stop reason.
	error("pi: Mistral finish_reason error (#10487)", "Provider stopped with: error"),
	// retry.test.ts regression for #12622 (db5ee1b18): Gemini's transient
	// MALFORMED_RESPONSE on the native Google adapters retries; its other
	// finish reasons do not.
	error("pi: temporary provider failure (#12622)", "Provider stopped with: MALFORMED_RESPONSE"),
	error("pi: does not retry (#12622)", "Provider stopped with: MALFORMED_FUNCTION_CALL"),
	error("pi: does not retry (#12622)", "Provider stopped with: SAFETY"),
	// retry.test.ts regression for #12573 (84975815b): Bedrock's token throttle
	// retries like its request throttle, and the prefix must start the message.
	error("pi: Bedrock throttling (#12573)", "Throttling error: Too many tokens, please wait before trying again."),
	error("pi: Bedrock throttling (#12573)", "Throttling error: Too many requests, please wait before trying again."),
	error("pi: does not retry (#12573)", "Validation error: unexpected Throttling error: prefix"),
	// The error 0f4cef67b's Anthropic adapter makes of Claude 5.6's
	// schema_enforcement_failed stop reason, which retries.
	error(
		"pi: Claude schema_enforcement_failed (0f4cef67b)",
		"Claude's output did not match a strict schema (schema_enforcement_failed); the request can be sent again",
	),

	// isRetryableAssistantError's guard: only stopReason "error" with error text.
	{ covers: "guard: stop", stopReason: "stop", errorMessage: "overloaded" },
	{ covers: "guard: length", stopReason: "length", errorMessage: "overloaded" },
	{ covers: "guard: toolUse", stopReason: "toolUse", errorMessage: "overloaded" },
	{ covers: "guard: aborted", stopReason: "aborted", errorMessage: "overloaded" },
	error("guard: empty error text", ""),
	{ covers: "guard: no error text", stopReason: "error" },

	// One row per retryable alternative that no other alternative matches.
	error("overloaded", "Overloaded"),
	error("server_busy", "Server_Busy"),
	error("servers are currently busy", "The Servers Are Currently Busy"),
	error("currently experiencing high demand", "Currently Experiencing High Demand"),
	error("model is at capacity", "Model Is At Capacity"),
	error("admission ceiling", "Admission Ceiling"),
	error("rate.?limit", "rate_limit_error"),
	error("too many requests", "Too Many Requests"),
	error("^throttling error:", "THROTTLING ERROR: slow down"),
	error("^throttling error:", "throttling error:"),
	error("rate increased too quickly", "RATE INCREASED TOO QUICKLY"),
	error(STATUS, "HTTP 429"),
	error(STATUS, "status 500"),
	error(STATUS, "status 502"),
	error(STATUS, "status 503"),
	error(STATUS, "status 504"),
	error(STATUS, "status 520"),
	error(STATUS, "status 524"),
	error(STATUS, "status 525"),
	error("service.?(?:is.?)?(?:temporarily.?)?unavailable", "Service Unavailable"),
	error("service.?(?:is.?)?(?:temporarily.?)?unavailable", "service is unavailable"),
	error("service.?(?:is.?)?(?:temporarily.?)?unavailable", "Service-Temporarily-Unavailable"),
	error("service.?(?:is.?)?(?:temporarily.?)?unavailable", "serviceistemporarilyunavailable"),
	error("provider.?(?:is.?)?temporarily.?unavailable", "Provider Temporarily Unavailable"),
	error("provider.?(?:is.?)?temporarily.?unavailable", "provider_is_temporarily_unavailable"),
	error("provider.?(?:is.?)?temporarily.?unavailable", "providertemporarilyunavailable"),
	error("server.?error", "server_error"),
	error("internal.?error", "InternalError"),
	error("provider.?returned.?(?:an.?)?error", "Provider returned error"),
	error("provider.?returned.?(?:an.?)?error", "provider_returned_an_error"),
	error("provider.?returned.?(?:an.?)?error", "provider returned anerror"),
	error(API_ERROR, '"TYPE":"API_ERROR"'),
	error(API_ERROR, '"type" : "api_error"'),
	error(API_ERROR, '"type"\t:\n"api_error"'),
	error("unable to forward upstream", "UNABLE TO FORWARD UPSTREAM"),
	error("upstream.?request.?failed", "upstream_request_failed"),
	error("upstream_stream_read_error", "Upstream_Stream_Read_Error"),
	error("stream was interrupted", "Stream Was Interrupted"),
	error("http/?2 stream failed", "http2 stream failed"),
	error("http/?2 stream failed", "HTTP/2 Stream Failed"),
	error("upstream.?sse.?stream.?failed", "UpstreamSSEStreamFailed"),
	error("upstream.?sse.?stream.?failed", "upstream-sse-stream-failed"),
	error("network.?error", "NetworkError when attempting to fetch resource."),
	error("connection.?error", "Connection error."),
	error("connection.?refused", "connection refused"),
	error("connection.?lost", "Connection lost"),
	error("connection.?closed", "connection_closed"),
	error("connection.?closed", "ConnectionClosed"),
	error("other side closed", "SocketError: other side closed"),
	error("fetch failed", "TypeError: fetch failed"),
	error("request to \\S+ failed, reason:", "FetchError: Request to https://x failed, reason: socket hang"),
	error("request to \\S+ failed, reason:", "request to x failed, reason:"),
	error("getaddrinfo", "GETADDRINFO"),
	error(SOCKET, "econnreset"),
	error(SOCKET, "socket: EConnAborted"),
	error(SOCKET, "x-ECONNREFUSED"),
	error(SOCKET, "(ETIMEDOUT)"),
	error(SOCKET, "EPIPE"),
	error("connection reset by peer", "CONNECTION RESET BY PEER"),
	error("ENOTFOUND", "enotfound"),
	error("EAI_AGAIN", "eai_again"),
	error("upstream.?connect", "upstream connect error"),
	error("reset before headers", "reset before headers"),
	error("socket hang up", "Socket Hang Up"),
	error("socket connection was closed", "socket connection was closed"),
	error("timed? out", "Request timed out."),
	error("timed? out", "time out"),
	error("timeout", "Request timeout"),
	error("terminated", "Terminated"),
	error("schema_enforcement_failed", "SCHEMA_ENFORCEMENT_FAILED"),
	error("websocket.?closed", "WebSocket closed"),
	error("websocket.?error", "WebSocket error"),
	error("websocket.?connection.?limit.?reached", "WebSocket-Connection-Limit-Reached"),
	error("ended without", "stream ended without message_stop"),
	error("stream ended before message_stop", "Anthropic stream ended before message_stop"),
	error("http2 request did not get a response", "http2 request did not get a response"),
	error("provider finish_reason: error", "PROVIDER FINISH_REASON: ERROR"),
	error("provider stopped with: error", "PROVIDER STOPPED WITH: ERROR"),
	error("provider stopped with: error", "Provider stopped with: errored"),
	error("provider stopped with: malformed_response", "provider stopped with: malformed_response"),
	error("provider stopped with: malformed_response", "Provider stopped with: Malformed_Responses"),
	error("returned an empty response", "Returned An Empty Response"),
	error("stopped before completing the response", "Stopped Before Completing The Response"),
	error("stream disconnected before completion", "Stream Disconnected Before Completion"),
	error("cut short after the reply had begun", "Cut Short After The Reply Had Begun"),
	error("ended the response before it was complete", "ENDED THE RESPONSE BEFORE IT WAS COMPLETE"),
	error("connection to the provider was reset", "Connection To The Provider Was Reset"),
	error("reported a failure while generating the response", "Reported A Failure While Generating The Response"),
	error("pending stream has been canceled", "PENDING STREAM HAS BEEN CANCELED"),
	error("retry delay", "Retry delay 120000ms exceeds maxRetryDelayMs"),
	error("you can retry your request", "the model is busy; you can retry your request"),
	error("try your request again", "please try your request again shortly"),
	error("please retry your request", "transient failure, please retry your request"),
	error("repeat the request later", "REPEAT THE REQUEST LATER"),
	error("ResourceExhausted", "resourceexhausted"),
	error("subscription_sharing_usage_unavailable", "SUBSCRIPTION_SHARING_USAGE_UNAVAILABLE"),
	error("subscription_sharing_user_unavailable", "Subscription_Sharing_User_Unavailable"),

	// One row per limit alternative, each beside a retryable status it must veto.
	error("GoUsageLimitError", "GoUsageLimitError: 429"),
	error("FreeUsageLimitError", "freeusagelimiterror 503"),
	error("Monthly usage limit reached", "Monthly usage limit reached (429)"),
	error("available balance", "Enable Available Balance usage: 429"),
	error("insufficient_quota", "insufficient_quota (429)"),
	error("out of budget", "out of budget 500"),
	error("quota exceeded", "Quota Exceeded: 429"),
	error("billing", "BILLING 502"),
	error("subscription_sharing_usage_limit_exceeded", "Subscription_Sharing_Usage_Limit_Exceeded (429)"),
	error(
		"subscription_sharing_workplace_individual_usage_limit_exceeded",
		"SUBSCRIPTION_SHARING_WORKPLACE_INDIVIDUAL_USAGE_LIMIT_EXCEEDED (429)",
	),
	error(ZHIPU_1308, zhipuUsageLimitMessage),

	// Zhipu's code 1308 (c719d5b08): optional quotes, JavaScript \s around the
	// colon, and a code that must not run on into another ASCII digit.
	error("1308: unquoted", '429 {"code":1308,"message":"limit"}'),
	error("1308: spaces around the colon", '"code" : "1308" 429'),
	error("1308: tab and newline", '"code"\t:\n1308 429'),
	error("1308: upper-case key", '"CODE":1308 429'),
	error("1308: at the end of the text", '429 "code":1308'),
	error("1308: letter after is not [0-9]", '"code":1308a 429'),
	error("1308: full-width digit after is not [0-9]", '"code":1308\uFF10 429'),
	error("1308: \\s takes \\v", '"code"\v:1308 429'),
	error("1308: \\s takes U+00A0", '"code"\u00a0:1308 429'),
	error("1308: \\s takes U+1680", '"code":\u16801308 429'),
	error("1308: \\s takes U+2000", '"code"\u2000:1308 429'),
	error("1308: \\s takes U+200A", '"code":\u200a1308 429'),
	error("1308: \\s takes U+2028", '"code"\u2028:1308 429'),
	error("1308: \\s takes U+2029", '"code":\u20291308 429'),
	error("1308: \\s takes U+202F", '"code"\u202f:1308 429'),
	error("1308: \\s takes U+205F", '"code":\u205f1308 429'),
	error("1308: \\s takes U+3000", '"code"\u3000:"1308" 429'),
	error("1308: \\s takes U+FEFF", '"code"\ufeff:1308 429'),
	error("1308: U+200B is not \\s", '"code"\u200b:1308 429'),
	error("1308: U+180E is not \\s", '"code":\u180e1308 429'),
	error("1308: U+0085 is not \\s", '"code"\u0085:1308 429'),
	error("1308: an astral character is not \\s", '"code":\u{1F600}1308 429'),

	// The Google AI Ultra plan's limits (e456b5e5d), each beside a retryable
	// status or rate-limit text it must veto, then the lazy ".*?" between
	// "monthly"/"today's" and "allowance"/"limit": unlike a lone ".", a run of
	// "." takes both code units of an astral character, but still no line
	// terminator; it may be empty; and the apostrophe is ASCII only.
	error(
		"reached (?:your monthly|today's) .*?(?:allowance|limit)",
		"429 You have reached your monthly Google AI Ultra allowance. Rate limit exceeded",
	),
	error("reached (?:your monthly|today's) .*?(?:allowance|limit)", "Reached today's request limit (429)"),
	error("Monthly Google AI Ultra allowance reached", "monthly google ai ultra allowance reached: 429"),
	error(
		"is not available on the Google AI Ultra plan",
		"429 rate limit exceeded: gemini-4-argon is not available on the Google AI Ultra plan",
	),
	error("ultra: empty run", "reached your monthly allowance 429"),
	error("ultra: empty run", "REACHED TODAY'S LIMIT 429"),
	error("ultra: no space before the run", "reached your monthlyallowance 429"),
	error("ultra: run of non-ASCII", "reached your monthly é﻿� allowance 429"),
	error("ultra: run takes an astral character", "reached your monthly \u{1F600} allowance 429"),
	error("ultra: run takes an astral character", "reached today's \u{10000}limit 429"),
	error("ultra: run takes tab and U+0085", "reached today's x\t\u0085 limit 429"),
	error("ultra: run excludes \\n", "reached your monthly x\ny allowance 429"),
	error("ultra: run excludes CR", "reached your monthly x\ry allowance 429"),
	error("ultra: run excludes U+2028", "reached today's x y limit 429"),
	error("ultra: run excludes U+2029", "reached today's x y limit 429"),
	error("ultra: U+2019 is not the apostrophe", "reached today’s limit 429"),
	error("ultra: U+017F is not s", "reached today'ſ limit 429"),
	error("ultra: U+0131 is not i", "gemini is not avaılable on the Google AI Ultra plan 429"),
	error("ultra: near-miss", "reached your weekly allowance 429"),
	error("ultra: near-miss", "Monthly Google AI Pro allowance reached 429"),
	error("ultra: near-miss", "is not available on the Google AI Pro plan 429"),

	// The api_error alternative (a00a5048d): JavaScript \s around the colon.
	error("api_error: \\s takes \\v", '"type"\v:"api_error"'),
	error("api_error: \\s takes U+00A0", '"type":\u00a0"api_error"'),
	error("api_error: \\s takes U+2028", '"type"\u2028:"api_error"'),
	error("api_error: \\s takes U+3000", '"type":\u3000"api_error"'),
	error("api_error: \\s takes U+FEFF", '"type"\ufeff:"api_error"'),
	error("api_error: U+200B is not \\s", '"type"\u200b:"api_error"'),
	error("api_error: U+0085 is not \\s", '"type":\u0085"api_error"'),
	error("api_error: an astral character is not \\s", '"type":\u{1F600}"api_error"'),
	error("api_error: U+0131 is not i", '"type":"ap\u0131_error"'),

	// Limit near-misses: the retryable status stands.
	error("near-miss limit", "GoUsageLimit 429"),
	error("near-miss limit", "Monthly usage limit 503"),
	error("near-miss limit", "available-balance 429"),
	error("near-miss limit", "insufficient quota 429"),
	error("near-miss limit", "out-of-budget 500"),
	error("near-miss limit", "quota exceed 429"),
	error("near-miss limit", "bill 502"),
	error("near-miss limit", "subscription sharing usage limit exceeded 429"),
	error("near-miss limit", "subscription_sharing_workplace_usage_limit_exceeded 429"),
	error("near-miss limit", '"code":13080 429'),
	error("near-miss limit", '"code":11308 429'),
	error("near-miss limit", '"code":""1308 429'),
	error("near-miss limit", 'code:1308 429'),
	error("near-miss limit", '"error_code" 1308 429'),
	error("near-miss limit", '"code"=1308 429'),
	error("near-miss limit", '"code":-1308 429'),

	// Retryable near-misses.
	error("near-miss", "model refused to answer"),
	error("near-miss", "status 501"),
	error("near-miss", "status 505"),
	error("near-miss", "status 521"),
	error("near-miss", "status 526"),
	error("near-miss", "42 9"),
	error("near-miss", "status 5200"),
	error("near-miss", "too many request"),
	error("near-miss", "service not available"),
	error("near-miss", "service is temporarily  unavailable"),
	error("near-miss", "service was temporarily unavailable"),
	error("near-miss", "service temporarily is unavailable"),
	error("near-miss", "server busy"),
	error("near-miss", "connection is closed"),
	error("near-miss", "server is currently busy"),
	error("near-miss", "model at capacity"),
	error("near-miss", "unable to forward downstream"),
	error("near-miss", "upstream read error"),
	error("near-miss", "stream interrupted"),
	error("near-miss", "http/1.1 stream failed"),
	error("near-miss", "http//2 stream failed"),
	error("near-miss", "upstream sse stream closed"),
	error("near-miss", "upstream  sse stream failed"),
	error("near-miss", "upstream sse-stream failure"),
	error("near-miss", "pending stream has been cancelled"),
	error("near-miss", "request to  failed, reason:"),
	error("near-miss", "request to a b failed, reason:"),
	error("near-miss", "request to https://x failed reason:"),
	error("near-miss", "request to https://x failed, reason"),
	error("near-miss", "subscription_sharing_usage unavailable"),
	error("near-miss", "server-side error"),
	error("near-miss", "provider returned a error"),
	error("near-miss", "provider returned  an error"),
	error(SOCKET, "ECONNREFUSED 127.0.0.1:443"),
	error("near-miss", "RESOURCE_EXHAUSTED"),
	error("near-miss", "resource exhausted"),
	error("near-miss", "timd out"),
	error("near-miss", "timedout"),
	error(SOCKET, "ETIMEDOUT"),
	error("near-miss", "ECONNRESETTING"),
	error("near-miss", "connection reset by  peer"),
	error("near-miss", "connection-reset-by-peer"),
	error("near-miss", "line1\n520 status code (no body)"),
	error("near-miss", "websocket connection limit"),
	error("near-miss", "websocket  connection limit reached"),
	error("near-miss", "websocketconnection limit exceeded"),
	error("near-miss", "provider was temporarily unavailable"),
	error("near-miss", "provider is temporarily  unavailable"),
	error("near-miss", "provider temporarily is unavailable"),
	error("near-miss", "ended the response before it completed"),
	error("near-miss", "connection to a provider was reset"),
	error("near-miss", "reported a failure while streaming the response"),
	error("near-miss", "admission-ceiling"),
	error("near-miss", '"type":"api error"'),
	error("near-miss", '"type"::"api_error"'),
	error("near-miss", "type: api_error"),
	error("near-miss", '"error_type":api_error'),
	error("near-miss", "provider finish_reason:error"),
	error("near-miss", "finish_reason: error"),
	error("near-miss", "returned empty response"),
	error("near-miss", "stopped before completing a response"),
	error("near-miss", "repeat the request soon"),
	error("near-miss", "rate increased quickly"),
	error("near-miss", "rate increased  too quickly"),
	error("near-miss", "rate-increased-too-quickly"),
	error("near-miss", "Provider stopped with: sensitive"),
	error("near-miss", "Provider stopped with:error"),
	error("near-miss", "provider stopped: error"),
	error("near-miss", "Provider stopped with: MALFORMED RESPONSE"),
	error("near-miss", "Provider stopped with:MALFORMED_RESPONSE"),
	error("near-miss", "Provider finish_reason: MALFORMED_RESPONSE"),
	// "^" without the "m" flag is the start of the text only, not of a line.
	error("near-miss", " Throttling error: slow down"),
	error("near-miss", "x\nThrottling error: slow down"),
	error("near-miss", "\rThrottling error: slow down"),
	error("near-miss", "\u2028Throttling error: slow down"),
	error("near-miss", "\uFEFFThrottling error: slow down"),
	error("near-miss", "Throttling error slow down"),
	error("near-miss", "Throttling-error: slow down"),
	error("near-miss", "ThrottlingException: slow down"),
	error("near-miss", "schema enforcement failed"),
	error("near-miss", "schema_enforcement_error"),

	// The socket-code boundaries: one UTF-16 code unit on each side that is not
	// [a-z0-9_] under "i" (ASCII letters only), or the start or end of the text.
	error("socket: underscore before", "_EPIPE"),
	error("socket: underscore after", "ECONNRESET_X"),
	error("socket: letter before", "XECONNRESET"),
	error("socket: upper-case letter after", "EPIPES"),
	error("socket: lower-case letter after", "EPIPEs"),
	error("socket: digit before", "1ETIMEDOUT"),
	error("socket: digit after", "ECONNABORTED2"),
	error("socket: hyphen after", "ECONNREFUSED-1"),
	error("socket: dot after", "EPIPE."),
	error("socket: newline before", "x\nECONNRESET"),
	error("socket: non-ASCII letter before", "\u00e9EPIPE"),
	error("socket: non-ASCII letter after", "EPIPE\u00e9"),
	error("socket: U+212A after is not k", "EPIPE\u212A"),
	error("socket: U+017F before is not s", "\u017FEPIPE"),
	error("socket: astral before", "\u{1F600}ETIMEDOUT"),
	error("socket: astral after", "ETIMEDOUT\u{1F600}"),
	error("socket: a code inside a code", "EPIPEPIPE"),
	error("socket: the second code bounded", "ECONNRESETX EPIPE"),

	// The status-code boundaries: one UTF-16 code unit on each side that is not
	// [a-z0-9] under "i" (ASCII letters only), or the start or end of the text.
	error("status: whole text", "503"),
	error("status: at the start", "429 Too"),
	error("status: at the end", "got 504"),
	error("status: punctuation", "(500)"),
	error("status: underscore is not [a-z0-9]", "http_502_bad"),
	error("status: newline", "x\n520\n"),
	error("status: letter before", "x429"),
	error("status: letter after", "429x"),
	error("status: upper-case letter before", "X429"),
	error("status: upper-case letter after", "503Z"),
	error("status: digit before", "1500"),
	error("status: digit after", "5024"),
	error("status: two codes, the second bounded", "4290 503"),
	error("status: a code inside a code", "50429"),
	error("status: non-ASCII letter before", "\u00e9429"),
	error("status: non-ASCII letter after", "429\u00e9"),
	error("status: U+212A before is not k", "\u212A503"),
	error("status: U+017F after is not s", "524\u017F"),
	error("status: U+0131 before is not i", "\u0131500"),
	error("status: astral before", "\u{1F600}502"),
	error("status: astral after", "502\u{1F600}"),
	error("status: full-width digit before", "\uFF11429"),

	// "." is one UTF-16 code unit other than a line terminator.
	error("dot", "rate-limit"),
	error("dot", "ratelimit"),
	error("dot", "rate  limit"),
	error("dot", "rate\tlimit"),
	error("dot", "rate\u0000limit"),
	error("dot", "rate\u0085limit"),
	error("dot", "rate\u00e9limit"),
	error("dot", "rate\uFEFFlimit"),
	error("dot", "rate\uFFFDlimit"),
	error("dot", "rate\nlimit"),
	error("dot: JS excludes CR", "rate\rlimit"),
	error("dot: JS excludes U+2028", "rate\u2028limit"),
	error("dot: JS excludes U+2029", "rate\u2029limit"),
	error("dot: astral is two code units", "rate\u{1F600}limit"),
	error("dot: astral is two code units", "rate\u{10000}limit"),
	error("dot: JS excludes CR", "websocket\rclosed"),
	error("dot: JS excludes U+2028", "provider\u2028returned error"),
	error("dot: astral is two code units", "Service\u{1F600}Unavailable"),
	error("dot: astral is two code units", "service is\u{1F600}unavailable"),
	error("dot: JS excludes U+2028", "provider returned an\u2028error"),
	error("dot: JS excludes CR", "service\ris temporarily unavailable"),
	error("dot: in a group", "service\u00e9is\u00e9temporarily\u00e9unavailable"),
	error("dot: in a group", "provider returned an\uFEFFerror"),
	error("dot: JS excludes U+2028", "provider is temporarily\u2028unavailable"),
	error("dot: astral is two code units", "provider\u{1F600}temporarily unavailable"),

	// \S is one UTF-16 code unit that is not JavaScript whitespace: an astral
	// character is two such units, and \v, U+00A0, U+1680, U+2000-U+200A, U+202F,
	// U+205F, U+3000 and U+FEFF are whitespace, which RE2's ASCII \S matches.
	error("\\S: astral", "request to https://\u{1F600}.example failed, reason:"),
	error("\\S: non-ASCII", "request to https://b\u00fccher.example failed, reason:"),
	error("\\S: U+FFFD", "request to \uFFFD failed, reason:"),
	error("\\S: JS excludes \\t", "request to a\tb failed, reason:"),
	error("\\S: JS excludes \\v", "request to a\vb failed, reason:"),
	error("\\S: JS excludes \\f", "request to a\fb failed, reason:"),
	error("\\S: JS excludes U+00A0", "request to a\u00a0b failed, reason:"),
	error("\\S: JS excludes U+1680", "request to a\u1680b failed, reason:"),
	error("\\S: JS excludes U+2000", "request to a\u2000b failed, reason:"),
	error("\\S: JS excludes U+200A", "request to a\u200ab failed, reason:"),
	error("\\S: JS excludes U+2028", "request to a\u2028b failed, reason:"),
	error("\\S: JS excludes U+2029", "request to a\u2029b failed, reason:"),
	error("\\S: JS excludes U+202F", "request to a\u202fb failed, reason:"),
	error("\\S: JS excludes U+205F", "request to a\u205fb failed, reason:"),
	error("\\S: JS excludes U+3000", "request to a\u3000b failed, reason:"),
	error("\\S: JS excludes U+FEFF", "request to a\ufeffb failed, reason:"),
	error("\\S: U+180E is not a space", "request to a\u180eb failed, reason:"),
	error("\\S: U+200B is not a space", "request to a\u200bb failed, reason:"),
	error("\\S: U+0085 is not a space", "request to a\u0085b failed, reason:"),

	// "i" folds ASCII letters only.
	error("fold: U+212A is not k", "soc\u212Aet hang up"),
	error("fold: U+017F is not s", "\u017Focket hang up"),
	error("fold: U+212A is not k", "networ\u212A error"),
	error("fold: U+017F is not s", "too many reque\u017Fts"),
	error("fold: U+017F is not s in a limit", "in\u017Fufficient_quota 429"),
	error("fold: U+0131 is not i", "t\u0131meout"),
	error("fold: U+0130 is not I", "T\u0130MEOUT"),
	error("fold: U+017F is not s", "up\u017Ftream_stream_read_error"),
	error("fold: U+017F is not s", "\u017Ferver_busy"),
	error("fold: U+017F is not s in a group", "service i\u017F temporarily unavailable"),
	error("fold: U+017F is not s before \\S", "Reque\u017Ft to https://x failed, reason:"),
];

// The top-level alternatives of a pattern source: "|" inside a group or a class
// belongs to that alternative (the status-code alternative holds one).
function splitAlternatives(source: string): string[] {
	const alternatives: string[] = [];
	let depth = 0;
	let inClass = false;
	let start = 0;
	for (let i = 0; i < source.length; i++) {
		const c = source[i];
		if (c === "\\") i++;
		else if (inClass) inClass = c !== "]";
		else if (c === "[") inClass = true;
		else if (c === "(") depth++;
		else if (c === ")") depth--;
		else if (c === "|" && depth === 0) {
			alternatives.push(source.slice(start, i));
			start = i + 1;
		}
	}
	alternatives.push(source.slice(start));
	return alternatives;
}

// Every alternative must decide at least one row on its own: for a retryable
// alternative, a row it alone matches that no limit alternative vetoes; for a
// limit alternative, a row it alone matches that a retryable alternative would
// otherwise retry.
function checkCoverage(pattern: RegExp, other: RegExp, wantOther: boolean) {
	const alternatives = splitAlternatives(pattern.source);
	for (const alternative of alternatives) {
		const decides = rows.some((row) => {
			if (row.stopReason !== "error" || !row.errorMessage) return false;
			const matching = alternatives.filter((a) => new RegExp(a, pattern.flags).test(row.errorMessage!));
			return matching.length === 1 && matching[0] === alternative && other.test(row.errorMessage) === wantOther;
		});
		if (!decides) throw new Error(`no row is decided by ${JSON.stringify(alternative)} alone; add one`);
	}
}
checkCoverage(retryablePattern, limitPattern, false);
checkCoverage(limitPattern, retryablePattern, true);

const out = {
	sha,
	patterns: {
		NON_RETRYABLE_PROVIDER_LIMIT_ERROR_PATTERN: { source: limitPattern.source, flags: limitPattern.flags },
		RETRYABLE_PROVIDER_ERROR_PATTERN: { source: retryablePattern.source, flags: retryablePattern.flags },
	},
	rows: rows.map((row) => {
		const options: Record<string, string> = {};
		if (row.stopReason !== undefined) options.stopReason = row.stopReason;
		if (row.errorMessage !== undefined) options.errorMessage = row.errorMessage;
		const message = fauxAssistantMessage(row.content ?? "", options);
		return {
			covers: row.covers,
			stopReason: message.stopReason,
			...(message.errorMessage === undefined
				? {}
				: {
						errorMessage: message.errorMessage,
						limitPattern: limitPattern.test(message.errorMessage),
						retryablePattern: retryablePattern.test(message.errorMessage),
					}),
			retryable: isRetryableAssistantError(message),
		};
	}),
};
fs.writeFileSync(outFile, `${JSON.stringify(out, null, "\t")}\n`);
console.log(`captured ${out.rows.length} rows at ${sha} -> ${outFile}`);
