package providers

import (
	"fmt"
	"testing"

	"github.com/sky-valley/pi/ai"
)

// Port of upstream 0f4cef67b's strict-tool-rejections.test.ts: which provider
// messages reject strict tools and why; marked sessions are remembered until
// ai.CleanupSessionResources frees them (one session, or all for ""), marking
// no session does nothing, and past 10,000 sessions the first marked is
// dropped.

func TestStrictToolRejectionReason(t *testing.T) {
	for _, tc := range []struct {
		message string
		want    strictToolRejectionReason
	}{
		{"The compiled grammar is too large, which would cause performance issues.", strictToolLimitsExceeded},
		{"Too many strict tools (32). The maximum number of strict tools supported is 20.", strictToolLimitsExceeded},
		{
			"Schemas contains too many parameters with union types (480 parameters with type arrays or anyOf).",
			strictToolLimitsExceeded,
		},
		{
			"tools.create_ticket.input_schema: property 'x-order' at '#/properties/title' is not supported, because it is not a JSON Schema keyword. Remove it.",
			strictToolSchemaUnsupported,
		},
		{"Invalid tool schema", ""},
		// Each limit is a case-sensitive substring, and the parenthesis is part
		// of it.
		{"too many strict tools (21)", ""},
		{"Too many strict tools", ""},
		{"Schemas contains too many parameters with union types", ""},
		{"The compiled grammar is too big", ""},
		{"", ""},
	} {
		if got := strictToolRejectionReasonOf(tc.message); got != tc.want {
			t.Errorf("strictToolRejectionReasonOf(%q) = %q, want %q", tc.message, got, tc.want)
		}
	}
}

func TestStrictToolRejectedSessionsRememberUntilCleanup(t *testing.T) {
	t.Cleanup(func() { _ = ai.CleanupSessionResources("") })
	s := strictToolRejectedSessions
	s.markRejected("a")
	s.markRejected("b")
	s.markRejected("")
	if !s.rejected("a") || s.rejected("c") || s.rejected("") {
		t.Fatalf(`rejected a=%v c=%v ""=%v, want true false false`, s.rejected("a"), s.rejected("c"), s.rejected(""))
	}
	if err := ai.CleanupSessionResources("a"); err != nil {
		t.Fatal(err)
	}
	if s.rejected("a") || !s.rejected("b") {
		t.Fatalf("after cleanup of a: a=%v b=%v, want false true", s.rejected("a"), s.rejected("b"))
	}
	if err := ai.CleanupSessionResources(""); err != nil {
		t.Fatal(err)
	}
	if s.rejected("b") {
		t.Fatal("b survived the cleanup of every session")
	}
}

func TestStrictToolRejectedSessionsDropTheOldestPastTheCap(t *testing.T) {
	s := newStrictToolSessionSet(maxSessionsWithRejectedStrictTools)
	for i := 0; i <= maxSessionsWithRejectedStrictTools; i++ {
		s.markRejected(fmt.Sprintf("session-%d", i))
	}
	if s.rejected("session-0") || !s.rejected("session-1") || !s.rejected("session-10000") {
		t.Fatalf("session-0=%v session-1=%v session-10000=%v, want false true true",
			s.rejected("session-0"), s.rejected("session-1"), s.rejected("session-10000"))
	}
}

// Marking a remembered session again keeps its place, as re-adding to pi's Set
// does, so it is still the first dropped.
func TestStrictToolRejectedSessionsRemarkKeepsOrder(t *testing.T) {
	s := newStrictToolSessionSet(2)
	s.markRejected("a")
	s.markRejected("b")
	s.markRejected("a")
	s.markRejected("c")
	if s.rejected("a") || !s.rejected("b") || !s.rejected("c") {
		t.Fatalf("a=%v b=%v c=%v, want false true true", s.rejected("a"), s.rejected("b"), s.rejected("c"))
	}
}
