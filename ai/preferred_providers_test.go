package ai

import (
	"slices"
	"testing"
)

// Mirrors packages/ai/test/preferred-providers.test.ts.
func TestCompareProvidersOrdersPreferredFirstThenByName(t *testing.T) {
	providers := []ProviderLabel{
		{ID: "zai", Name: "Z.AI"},
		{ID: "openrouter", Name: "OpenRouter"},
		{ID: "anthropic", Name: "Anthropic"},
		{ID: "radius", Name: "Radius"},
		{ID: "google", Name: "Google"},
	}

	if want := []string{"radius", "openrouter"}; !slices.Equal(PreferredProviderIDs, want) {
		t.Fatalf("PreferredProviderIDs = %q, want %q", PreferredProviderIDs, want)
	}
	slices.SortFunc(providers, CompareProviders)
	got := make([]string, len(providers))
	for i, p := range providers {
		got[i] = p.ID
	}
	if want := []string{"radius", "openrouter", "anthropic", "google", "zai"}; !slices.Equal(got, want) {
		t.Fatalf("sorted ids = %q, want %q", got, want)
	}
}

func TestIsPreferredProviderRecognizesOnlyPartners(t *testing.T) {
	for id, want := range map[string]bool{"radius": true, "openrouter": true, "anthropic": false} {
		if got := IsPreferredProvider(id); got != want {
			t.Errorf("IsPreferredProvider(%q) = %v, want %v", id, got, want)
		}
	}
}
