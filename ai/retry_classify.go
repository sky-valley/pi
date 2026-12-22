package ai

import (
	"fmt"
	"regexp"
	"strings"
)

// providerErrorPattern is pi's buildProviderErrorPattern result,
// new RegExp(patterns.join("|"), "i"), matched with that RegExp's semantics
// rather than RE2's. A JavaScript RegExp without the "u" flag differs from RE2
// in three ways these patterns can observe:
//
//   - "i" compares the toUpperCase of each character but never lets a
//     non-ASCII character canonicalize to an ASCII one, so against all-ASCII
//     patterns it folds ASCII letters only. RE2's (?i) folds by Unicode, under
//     which U+212A KELVIN SIGN matches "k" and U+017F LATIN SMALL LETTER LONG S
//     matches "s". The alternatives are therefore compiled lowercased, without
//     (?i), and matched against the input with only A-Z lowercased.
//   - "." matches one UTF-16 code unit other than a line terminator (\n, \r,
//     U+2028, U+2029), where RE2's matches one code point other than \n. Every
//     "." in these lists sits between ASCII literals. A surrogate always has
//     its partner on one side, so it never sits between two ASCII characters,
//     and the code units such a "." can match are exactly the BMP code points:
//     an astral character is excluded, not counted as two. Go strings cannot
//     hold a lone surrogate; an invalid UTF-8 byte decodes as one U+FFFD,
//     which "." matches in both. A run of "." (".*?", the Google AI Ultra
//     allowance) takes both code units of an astral character, so it is the
//     run of code points other than a line terminator.
//   - \S matches one UTF-16 code unit that is not JavaScript whitespace (which
//     takes in \v and the Unicode space separators), where RE2's matches any
//     code point but the ASCII \t\n\f\r and space. The only \S here is \S+
//     between spaces, and a run of non-whitespace code units that holds one
//     surrogate of a pair holds its partner, so it is a run of code points
//     outside JavaScript's whitespace.
//   - \s matches one UTF-16 code unit of JavaScript whitespace, where RE2's
//     matches only the ASCII \t\n\f\r and space. Every JavaScript whitespace
//     code point is in the BMP, so the code units are those code points.
//
// RE2 also has no lookaround, which the status-code alternative uses:
// (?<![a-z0-9]) and (?![a-z0-9]) around the codes, the socket-code one
// (?<![a-z0-9_]) and (?![a-z0-9_]), and Zhipu's 1308 after its code (?![0-9]). A lookaround here only ever tests one neighbouring character
// against an ASCII class, and the pattern is only ever tested for a match,
// never asked where it matched, so each is rewritten as that neighbour or the
// edge of the text: (?:^|[^a-z0-9]) before and (?:[^a-z0-9]|$) after.
// Consuming the neighbour changes no answer, since nothing else in the
// alternative reads it. Under "i" without "u" the class holds ASCII letters
// only (U+017F and U+212A are not in it), which the A-Z-lowercased input
// matches exactly, and an astral neighbour is a surrogate code unit outside
// the class in JavaScript and a code point outside it in RE2.
type providerErrorPattern struct {
	source string // RegExp.prototype.source: the alternatives joined with "|", "/" escaped
	re     *regexp.Regexp
}

// jsDot is "." of a JavaScript RegExp without the "u" flag, as the RE2 class
// matching the same text where every "." is flanked by ASCII literals.
const jsDot = `[^\n\r\x{2028}\x{2029}\x{10000}-\x{10FFFF}]`

// jsNonSpace is \S of a JavaScript RegExp: everything but the WhiteSpace and
// LineTerminator code points.
const jsNonSpace = "[^" + jsSpaceMembers + "]"

// jsDotRun is the class a run of "." of a JavaScript RegExp without the "u"
// flag repeats (".*", and ".*?", which a match test cannot tell from it),
// where the run sits between ASCII literals. Unlike a lone ".", the run takes
// both code units of an astral character, so the code points it can match are
// everything but the line terminators.
const jsDotRun = `[^\n\r\x{2028}\x{2029}]`

// jsSpace is \s of a JavaScript RegExp: the WhiteSpace and LineTerminator
// code points, all in the BMP, where RE2's \s is the ASCII \t\n\f\r and space.
const jsSpace = "[" + jsSpaceMembers + "]"

// jsSpaceMembers are JavaScript's WhiteSpace and LineTerminator code points,
// as the members of an RE2 class.
const jsSpaceMembers = `\t\n\v\f\r \x{A0}\x{1680}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}\x{FEFF}`

func buildProviderErrorPattern(patterns []string) providerErrorPattern {
	alternatives := make([]string, len(patterns))
	for i, pattern := range patterns {
		alternatives[i] = translateProviderErrorPattern(pattern)
	}
	return providerErrorPattern{
		// EscapeRegExpPattern writes "/" as "\/" so the source reads as a literal.
		source: strings.ReplaceAll(strings.Join(patterns, "|"), "/", `\/`),
		re:     regexp.MustCompile(strings.Join(alternatives, "|")),
	}
}

// translateProviderErrorPattern rewrites one alternative into RE2 syntax with
// the JavaScript semantics providerErrorPattern describes. It knows literals,
// ".", ".*" (lazy or not), "?", "+", non-capturing groups (with "|" inside them), \S+, \s*, a
// lookbehind or lookahead of one ASCII class, and a leading "^" (the start of
// the text in both engines without the "m" flag; Bedrock's throttle prefix),
// and panics on anything else:
// lowercasing would corrupt other escapes and classes, and RE2 and JavaScript
// disagree on several of them.
func translateProviderErrorPattern(pattern string) string {
	unsupported := func(what string) {
		panic(fmt.Sprintf("ai: provider error pattern %q uses %s; "+
			"teach translateProviderErrorPattern its JavaScript semantics before adding it", pattern, what))
	}
	var b strings.Builder
	depth := 0 // open (?: groups
	for i := 0; i < len(pattern); i++ {
		switch c := pattern[i]; c {
		case '.':
			if strings.HasPrefix(pattern[i+1:], "*") {
				b.WriteString(jsDotRun + "*")
				i++ // the "*"; a lazy "?" after it follows as written
				break
			}
			b.WriteString(jsDot)
		case '\\':
			switch rest := pattern[i:]; {
			case strings.HasPrefix(rest, `\S+`):
				b.WriteString(jsNonSpace)
				i++ // the "+" follows as a quantifier
			case strings.HasPrefix(rest, `\s*`):
				b.WriteString(jsSpace + "*")
				i += 2 // past the "s*"
			default:
				unsupported("an escape other than \\S+ or \\s*")
			}
		case '(':
			switch rest := pattern[i:]; {
			case strings.HasPrefix(rest, "(?:"):
				b.WriteString("(?:")
				depth++
				i += 2
			case strings.HasPrefix(rest, "(?<!"), strings.HasPrefix(rest, "(?!"):
				behind := strings.HasPrefix(rest, "(?<!")
				open := len("(?!")
				if behind {
					open = len("(?<!")
				}
				end := strings.Index(rest, "])")
				if len(rest) <= open || rest[open] != '[' || end < open {
					unsupported("a lookaround other than of one class")
				}
				class := lookaroundClass(rest[open+1:end], unsupported)
				if behind {
					b.WriteString("(?:^|[^" + class + "])")
				} else {
					b.WriteString("(?:[^" + class + "]|$)")
				}
				i += end + 1 // the "])"
			default:
				unsupported("a group other than (?:...) or a lookaround")
			}
		case ')':
			if depth == 0 {
				unsupported("an unbalanced ')'")
			}
			depth--
			b.WriteByte(c)
		case '|':
			// Inside a group, "|" alternates there in both engines. At the top
			// level it would split the alternative the lists name.
			if depth == 0 {
				unsupported("a top-level '|'")
			}
			b.WriteByte(c)
		case '?', '+':
			b.WriteByte(c)
		case '^':
			// Without "m", JavaScript's "^" is the start of the input only,
			// as RE2's is without (?m): never after a line terminator.
			if i != 0 {
				unsupported("a '^' other than at the start")
			}
			b.WriteByte(c)
		case '$', '*', '[', ']', '{', '}':
			unsupported(fmt.Sprintf("%q", c))
		default:
			if 'A' <= c && c <= 'Z' {
				c += 'a' - 'A'
			}
			b.WriteByte(c)
		}
	}
	return b.String()
}

// lookaroundClass returns the members of a lookaround's class, lowercased.
// It accepts ASCII letters, digits, "_" and ranges between them
// only: the input reaches the pattern with A-Z lowercased, so a lowercased
// class is the "i" class ("_" folds to nothing else under "i" without "u"),
// and anything else would need its JavaScript semantics worked out.
func lookaroundClass(members string, unsupported func(string)) string {
	if members == "" || members[0] == '^' {
		unsupported("a negated or empty lookaround class")
	}
	var b strings.Builder
	for i := 0; i < len(members); i++ {
		c := members[i]
		switch {
		case 'A' <= c && c <= 'Z':
			b.WriteByte(c + 'a' - 'A')
		case 'a' <= c && c <= 'z', '0' <= c && c <= '9', c == '_':
			b.WriteByte(c)
		case c == '-' && i > 0 && i < len(members)-1:
			b.WriteByte(c)
		default:
			unsupported(fmt.Sprintf("%q in a lookaround class", c))
		}
	}
	return b.String()
}

// MatchString is RegExp.prototype.test on s.
func (p providerErrorPattern) MatchString(s string) bool {
	return p.re.MatchString(asciiLower(s))
}

// asciiLower lowercases A-Z and leaves every other byte as it is, so UTF-8
// sequences pass through untouched.
func asciiLower(s string) string {
	for i := 0; i < len(s); i++ {
		if 'A' <= s[i] && s[i] <= 'Z' {
			b := []byte(s)
			for j := i; j < len(b); j++ {
				if 'A' <= b[j] && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return s
}

// nonRetryableProviderLimitErrorPattern matches provider error text that
// indicates a subscription/account/billing limit rather than a transient
// failure. Matches here suppress retries.
var nonRetryableProviderLimitErrorPattern = buildProviderErrorPattern([]string{
	// OpenCode Go/free-tier limits returned as 429 JSON error types by OpenCode's
	// Zen API. These are subscription/account limits, not transient throttles.
	"GoUsageLimitError",
	"FreeUsageLimitError",

	// OpenCode Go subscription-limit text asks users to enable available-balance
	// usage after rolling/weekly/monthly limits are reached.
	"Monthly usage limit reached",
	"available balance",

	// Generic quota/budget/billing exhaustion. `insufficient_quota` is OpenAI's
	// quota/billing error code; the other strings cover common gateway wording.
	"insufficient_quota",
	"out of budget",
	"quota exceeded",
	"billing",

	// Sign in with ChatGPT: the subscription's shared usage limit, which resets
	// after hours rather than seconds.
	"subscription_sharing_usage_limit_exceeded",
	// Sign in with ChatGPT on a ChatGPT Business plan: a usage limit set by the
	// workspace admin. Only the admin can raise it.
	"subscription_sharing_workplace_individual_usage_limit_exceeded",

	// Zhipu/Z.ai (open.bigmodel.cn) error code 1308: the plan's usage limit is
	// reached, sent as HTTP 429. It resets after hours, not seconds (#11537).
	`"code"\s*:\s*"?1308(?![0-9])`,

	// Google AI Ultra plan: the monthly allowance shared by all plan models, and a model the plan does not
	// include (a 429 with a limit of zero). The first is Google's own allowance text; the others are hints
	// api/google-interactions-errors.ts adds to Google's text, which may read "429 ... rate limit exceeded".
	"reached (?:your monthly|today's) .*?(?:allowance|limit)",
	"Monthly Google AI Ultra allowance reached",
	"is not available on the Google AI Ultra plan",
})

// retryableProviderErrorPattern matches provider/transport error text that
// looks like a transient failure worth retrying.
var retryableProviderErrorPattern = buildProviderErrorPattern([]string{
	// Generic provider load, HTTP status, and server-side transient failures.
	"overloaded",
	"server_busy",
	"servers are currently busy",
	// Azure OpenAI's peak-load capacity refusal (#9669): a transient capacity
	// message, not an account limit.
	"currently experiencing high demand",
	"model is at capacity",
	// A request that waited too long in the provider's queue, e.g. sference's "waited 73.4s in
	// queue, reaching this model's admission ceiling of 60s; retry after the hinted delay".
	"admission ceiling",
	"rate.?limit",
	"too many requests",
	// formatBedrockError uses this prefix for ThrottlingException.
	"^throttling error:",
	// OpenAI 429 `slow_down` (Codex) and Alibaba Qwen throttle wording (#12240, #2952).
	"rate increased too quickly",
	// Status codes must not be part of a longer word or number, e.g. a request id
	// or byte count (#11057).
	// 520, 524 and 525 are Cloudflare's: an unknown error (#9627), a timeout (#6239), and a failed TLS
	// handshake between Cloudflare and the provider's origin, usually while it restarts.
	"(?<![a-z0-9])(?:429|500|502|503|504|520|524|525)(?![a-z0-9])",
	// Also matches "The service is temporarily unavailable" (#10965).
	"service.?(?:is.?)?(?:temporarily.?)?unavailable",
	// Gateway wording such as "The provider is temporarily unavailable. Retry shortly." (#12227).
	// "temporarily" is required: a plain "provider unavailable" is often a lasting routing error.
	"provider.?(?:is.?)?temporarily.?unavailable",
	"server.?error",
	"internal.?error",

	// Wrapper/provider text for transient upstream failures, including OpenRouter
	// "Provider returned error" responses (#2264) and gateway wording such as
	// "The upstream provider returned an error" (#10842).
	"provider.?returned.?(?:an.?)?error",
	// Anthropic's internal error, which it sends as HTTP 500 before streaming and as an event
	// without a status once the stream has started, e.g. {"type":"error","error":{"type":
	// "api_error","message":"Unable to complete this request right now. Please try again."}}.
	// Gateways that copy Anthropic's format use it for their own upstream failures as well.
	`"type"\s*:\s*"api_error"`,
	"exceeded request buffer limit while retrying upstream",
	// Gateway failure relaying the upstream response stream, sent as an OpenAI
	// Responses `response.failed` event without an error code (#10920).
	"unable to forward upstream",
	// Other gateway upstream failures relayed as `response.failed` error codes (#10920).
	"upstream.?request.?failed",
	"upstream_stream_read_error",
	"stream was interrupted",
	"http/?2 stream failed",
	// e.g. "upstream_error: upstream SSE stream failed" (#12605).
	"upstream.?sse.?stream.?failed",

	// Network, proxy, and fetch transport failures. This includes OpenAI Codex
	// raw-fetch failures such as "upstream connect", "connection refused", and
	// "reset before headers" (#733), plus OpenRouter connection drops (#3317).
	"network.?error",
	"connection.?error",
	"connection.?refused",
	"connection.?lost",
	// A gateway's mid-stream drop, e.g. "Connection closed." (#12064).
	"connection.?closed",
	"other side closed",
	"fetch failed",
	// node-fetch system errors, e.g. the Google ADC OAuth token refresh used by
	// google-vertex. The reason is often empty (#10996).
	`request to \S+ failed, reason:`,
	// DNS resolution failures surface as node/libuv transport errors (#6904).
	"getaddrinfo",
	// Bare Node socket error codes, e.g. "read ECONNRESET", "write EPIPE", or
	// "connect ETIMEDOUT 1.2.3.4:443" when a transport reports only the code (#12128).
	// The codes must not be part of a longer identifier.
	"(?<![a-z0-9_])(?:ECONNRESET|ECONNABORTED|ECONNREFUSED|ETIMEDOUT|EPIPE)(?![a-z0-9_])",
	"connection reset by peer",
	"ENOTFOUND",
	"EAI_AGAIN",
	"upstream.?connect",
	"reset before headers",
	"socket hang up",
	"socket connection was closed",
	"timed? out",
	"timeout",
	"terminated",

	// Claude 5.6 and later output that never matched a strict schema. The request is valid and a new
	// attempt can succeed; Anthropic's adapter also sends the session's preferred strict tools non-strict.
	"schema_enforcement_failed",

	// WebSocket transports can report close/error text instead of HTTP/fetch text.
	"websocket.?closed",
	"websocket.?error",
	// Codex 60-minute WebSocket lifetime limit, as code `websocket_connection_limit_reached` or as
	// text "Responses websocket connection limit reached". A retry opens a fresh connection (#12124).
	"websocket.?connection.?limit.?reached",

	// Premature stream endings from SDKs and transports. Anthropic can throw
	// "stream ended without ..." and "Anthropic stream ended before message_stop"
	// (#4433); Bedrock/Smithy can throw an HTTP/2 no-response error (#3594).
	"ended without",
	"stream ended before message_stop",
	"stream ended before a terminal response event",
	"http2 request did not get a response",
	// An OpenAI-compatible stream that ended with `finish_reason: "error"`, which OpenRouter
	// sends when its provider fails mid-stream; see `mapStopReason` in openai-completions.ts.
	"provider finish_reason: error",
	// Mistral's `finish_reason: "error"` for a transient server failure; see `mapChatStopReason`
	// in mistral-conversations.ts (#10487).
	"provider stopped with: error",
	// Gemini's transient `MALFORMED_RESPONSE` stop on native google-generative-ai and google-vertex
	// adapters (#12622).
	"provider stopped with: malformed_response",
	// OpenRouter: "Provider returned an empty response", and its wrapper for a provider that
	// gave up, e.g. "Upstream error from Relace: The model stopped before completing the response."
	"returned an empty response",
	"stopped before completing the response",
	// Codex CLI mid-stream disconnect, relayed by proxies that wrap the Codex CLI,
	// e.g. "stream disconnected before completion: stream closed before response.completed" (#11057).
	"stream disconnected before completion",
	// Magpie gateway relaying a dropped upstream Anthropic stream, e.g.
	// "Claude Code's stream from Anthropic was cut short after the reply had begun" (#11879).
	"cut short after the reply had begun",
	// Gateway mid-stream failures relayed as SSE `event: error` frames without a
	// status code, e.g. "The provider ended the response before it was complete." (#12227).
	"ended the response before it was complete",
	"connection to the provider was reset",
	"reported a failure while generating the response",
	// Node ERR_HTTP2_STREAM_CANCEL: the HTTP/2 session died before the request was
	// sent, e.g. after the Bedrock SDK's 5-minute session timeout (#10379).
	"pending stream has been canceled",

	// Provider-requested retry delay cap failures should flow through the outer
	// retry policy so callers can surface/abort the backoff (#1123).
	"retry delay",

	// Explicit retry guidance emitted mid-stream by OpenAI Responses and Bedrock
	// stream exceptions (#6019).
	"you can retry your request",
	"try your request again",
	"please retry your request",
	// recursive: "Unable to process request. Repeat the request later."
	"repeat the request later",

	// gRPC based providers (e.g. NVIDIA NIM) surface transient throttles as a
	// ResourceExhausted status (#6449).
	"ResourceExhausted",

	// Sign in with ChatGPT: usage or user data temporarily unavailable. Usage
	// failures can arrive mid-stream without an HTTP 503 in the message.
	"subscription_sharing_usage_unavailable",
	"subscription_sharing_user_unavailable",
})

// IsRetryableAssistantError classifies whether a failed assistant message looks
// like a transient provider or transport error, so callers can decide if the
// last assistant turn should be restarted.
//
// This does not implement retry policy. Callers should first handle context
// overflow separately, then apply their own retry budget, backoff, and reporting
// before restarting the assistant turn.
func IsRetryableAssistantError(m AssistantMessage) bool {
	if m.StopReason != StopError || m.ErrorMessage == "" {
		return false
	}
	if nonRetryableProviderLimitErrorPattern.MatchString(m.ErrorMessage) {
		return false
	}
	return retryableProviderErrorPattern.MatchString(m.ErrorMessage)
}
