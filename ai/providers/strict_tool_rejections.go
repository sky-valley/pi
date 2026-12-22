package providers

import (
	"container/list"
	"slices"
	"strings"
	"sync"

	"github.com/sky-valley/pi/ai"
)

// Port of pi's packages/ai/src/api/strict-tool-rejections.ts (upstream
// 0f4cef67b, which renamed 45344bd3a's strict-tool-limits.ts): why Claude
// refuses a request's strict tools, and which sessions it already refused or
// could not follow them for.

// strictToolRejectionReason is why Claude refused a request's strict tools, as
// recorded in a fallback diagnostic (pi StrictToolRejectionReason).
type strictToolRejectionReason string

const (
	// strictToolLimitsExceeded: the strict tools exceed Claude's limits.
	strictToolLimitsExceeded strictToolRejectionReason = "strict_tool_limits_exceeded"
	// strictToolSchemaUnsupported: a strict tool schema has a keyword that is
	// not part of JSON Schema, which Claude 5.6 and later reject.
	strictToolSchemaUnsupported strictToolRejectionReason = "strict_tool_schema_unsupported"
	// schemaEnforcementFailed: the reply stopped because Claude could not
	// produce output matching a strict schema.
	schemaEnforcementFailed strictToolRejectionReason = "schema_enforcement_failed"
)

// strictToolLimitErrorMessages: Claude rejects (on the Anthropic API and on
// Bedrock) a request whose strict tools exceed its limits with one of these
// messages. Observed limits: 20 strict tools, and 16 optional or union-typed
// parameters across all strict tools. Port of STRICT_TOOL_LIMIT_ERROR_MESSAGES.
var strictToolLimitErrorMessages = []string{
	"The compiled grammar is too large",
	"Too many strict tools (",
	"Schemas contains too many parameters with union types (",
}

// strictToolSchemaErrorMessage: Claude 5.6 and later reject keywords outside
// JSON Schema in strict schemas, such as OpenAPI's `nullable`. Observed:
// "tools.create_ticket.input_schema: property 'x-order' at
// '#/properties/title' is not supported, because it is not a JSON Schema
// keyword. Remove it." Port of STRICT_TOOL_SCHEMA_ERROR_MESSAGE.
const strictToolSchemaErrorMessage = "is not supported, because it is not a JSON Schema keyword"

// strictToolRejectionReasonOf returns why a provider error message rejects the
// request's strict tools, or "" for any other error (pi
// strictToolRejectionReason).
func strictToolRejectionReasonOf(message string) strictToolRejectionReason {
	if slices.ContainsFunc(strictToolLimitErrorMessages, func(limitMessage string) bool {
		return strings.Contains(message, limitMessage)
	}) {
		return strictToolLimitsExceeded
	}
	if strings.Contains(message, strictToolSchemaErrorMessage) {
		return strictToolSchemaUnsupported
	}
	return ""
}

// maxSessionsWithRejectedStrictTools bounds strictToolRejectedSessions (pi
// MAX_SESSIONS_WITH_REJECTED_STRICT_TOOLS). Entries are normally freed by
// ai.CleanupSessionResources when a session ends; the cap bounds memory for
// callers that never call it, and a dropped session just pays one more
// rejection.
const maxSessionsWithRejectedStrictTools = 10_000

// strictToolSessionSet is the sessions whose strict tools Claude rejected or
// could not follow, oldest first. Their later requests send strict:"prefer"
// tools non-strict right away: the tool set rarely changes between turns, so
// trying strict again would only repeat the failure, and switching back to
// strict later would rewrite the tool definitions and miss the prompt cache.
// Like pi's Set, marking a session again keeps its place.
type strictToolSessionSet struct {
	mu    sync.Mutex
	max   int
	order *list.List // of string, first marked first
	ids   map[string]*list.Element
}

func newStrictToolSessionSet(limit int) *strictToolSessionSet {
	return &strictToolSessionSet{max: limit, order: list.New(), ids: map[string]*list.Element{}}
}

// strictToolRejectedSessions is the process-wide set, as pi's module-level
// Set is. Shared by every provider running Claude's checks (pi: Anthropic and
// Bedrock; the port has no Bedrock adapter yet, Scope queue row 9).
var strictToolRejectedSessions = newStrictToolSessionSet(maxSessionsWithRejectedStrictTools)

func init() {
	ai.RegisterSessionResourceCleanup(func(sessionID string) error {
		strictToolRejectedSessions.cleanup(sessionID)
		return nil
	})
}

// markRejected records that Claude rejected a session's strict tools; it does
// nothing without a session (pi markStrictToolsRejected). Past max sessions
// the first marked is dropped.
func (s *strictToolSessionSet) markRejected(sessionID string) {
	if sessionID == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.ids[sessionID]; ok {
		return
	}
	s.ids[sessionID] = s.order.PushBack(sessionID)
	if s.order.Len() > s.max {
		delete(s.ids, s.order.Remove(s.order.Front()).(string))
	}
}

// rejected reports whether Claude rejected the strict tools of an earlier
// request of this session (pi haveStrictToolsBeenRejected).
func (s *strictToolSessionSet) rejected(sessionID string) bool {
	if sessionID == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.ids[sessionID]
	return ok
}

// cleanup forgets one session, or every session when sessionID is empty.
func (s *strictToolSessionSet) cleanup(sessionID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sessionID == "" {
		s.order.Init()
		clear(s.ids)
		return
	}
	if e, ok := s.ids[sessionID]; ok {
		s.order.Remove(e)
		delete(s.ids, sessionID)
	}
}
