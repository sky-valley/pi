package ai

// Display order for provider lists, independent of provider factories and
// model catalogs. Ported from packages/ai/src/providers/preferred.ts.

import (
	"slices"
	"sync"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// PreferredProviderIDs holds the ids of the preferred partner providers, most
// preferred first. Callers must not modify it.
var PreferredProviderIDs = []string{"radius", "openrouter"}

// ProviderLabel is the minimal provider shape CompareProviders orders: the
// provider id and its display name.
type ProviderLabel struct {
	ID   string
	Name string
}

// IsPreferredProvider reports whether the provider is a preferred partner.
func IsPreferredProvider(providerID string) bool {
	return slices.Contains(PreferredProviderIDs, providerID)
}

// CompareProviders orders providers: preferred partners first, in their
// order, then all others alphabetically by name. It has the shape
// slices.SortFunc expects.
func CompareProviders(a, b ProviderLabel) int {
	if rankA, rankB := preferredRank(a.ID), preferredRank(b.ID); rankA != rankB {
		return rankA - rankB
	}
	// pi uses a.name.localeCompare(b.name), which a root-locale collator
	// approximates. Collators are not safe for concurrent use, hence the pool.
	c := collatorPool.Get().(*collate.Collator)
	defer collatorPool.Put(c)
	return c.CompareString(a.Name, b.Name)
}

var collatorPool = sync.Pool{New: func() any { return collate.New(language.Und) }}

func preferredRank(providerID string) int {
	if i := slices.Index(PreferredProviderIDs, providerID); i >= 0 {
		return i
	}
	return len(PreferredProviderIDs)
}
