package formats

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

// TestWHATWGHostnameGolden replays `new URL(value).hostname` as Node v22
// answers it (testdata/golden/capture-hostname.mjs): every value the format
// golden fed the url format, and the host spellings the capture adds.
func TestWHATWGHostnameGolden(t *testing.T) {
	data, err := os.ReadFile("testdata/golden/hostname-v22.24.0.json")
	if err != nil {
		t.Fatal(err)
	}
	var capture struct {
		Node string               `json:"node"`
		Rows [][2]json.RawMessage `json:"rows"`
	}
	if err := json.Unmarshal(data, &capture); err != nil {
		t.Fatal(err)
	}
	var failures []string
	for _, row := range capture.Rows {
		var value string
		var want *string
		if err := json.Unmarshal(row[0], &value); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(row[1], &want); err != nil {
			t.Fatal(err)
		}
		got, ok := WHATWGHostname(value)
		switch {
		case want == nil && ok:
			failures = append(failures, fmt.Sprintf("%s = %q, Node throws", quote(value), got))
		case want != nil && (!ok || got != *want):
			failures = append(failures, fmt.Sprintf("%s = %q, %v, Node %q", quote(value), got, ok, *want))
		}
		// new URL throws exactly where URL.canParse is false.
		if ok != URL(value) {
			failures = append(failures, fmt.Sprintf("%s: WHATWGHostname ok %v, URL %v", quote(value), ok, URL(value)))
		}
	}
	if len(failures) > 0 {
		t.Errorf("%d of %d hostnames differ from Node %s:\n  %s",
			len(failures), len(capture.Rows), capture.Node, strings.Join(failures[:min(len(failures), 20)], "\n  "))
	}
}
