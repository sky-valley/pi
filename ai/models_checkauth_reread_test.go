package ai

import (
	"context"
	"sync/atomic"
	"testing"
)

// secondReadStore misses on its first Read, as when an OAuth credential is
// written between two reads, and answers from the wrapped store after.
type secondReadStore struct {
	CredentialStore
	reads atomic.Int32
}

func (s *secondReadStore) Read(ctx context.Context, providerID string) (*Credential, error) {
	if s.reads.Add(1) == 1 {
		return nil, nil
	}
	return s.CredentialStore.Read(ctx, providerID)
}

// TestModelsCheckAuthResolvesWithTheCredentialItRead mirrors pi "checks API
// key auth with the credential it read, without reading it again" (upstream
// 7df308e0b, #11692): a second read inside the check could find an expired
// OAuth credential written after the first and refresh it.
func TestModelsCheckAuthResolvesWithTheCredentialItRead(t *testing.T) {
	stored := NewInMemoryCredentialStore()
	_, _ = stored.Modify(context.Background(), "both", func(*Credential) (*Credential, error) {
		return &Credential{Type: CredentialOAuth, Access: "expired", Refresh: "refresh", Expires: 0}, nil
	})
	credentials := &secondReadStore{CredentialStore: stored}
	m := modelsWithEnv(map[string]string{"ENV_KEY": "env"}, &CreateModelsOptions{Credentials: credentials})

	var refreshes atomic.Int32
	m.SetProvider(CreateProvider(CreateProviderOptions{
		ID: "both",
		Auth: ProviderAuth{
			APIKey: EnvAPIKeyAuth("both", "ENV_KEY"),
			OAuth: &OAuthAuth{
				Name: "both",
				Refresh: func(_ context.Context, c OAuthCredentials) (OAuthCredentials, error) {
					refreshes.Add(1)
					return c, nil
				},
				ToAuth: func(c OAuthCredentials) (ModelAuth, error) { return ModelAuth{APIKey: c.Access}, nil },
			},
		},
		Models: []*Model{{Provider: "both", ID: "m"}},
		API:    stubAPI(),
	}))

	check, err := m.CheckAuth(context.Background(), "both")
	if err != nil {
		t.Fatalf("checkAuth: %v", err)
	}
	if check == nil || check.Source != "ENV_KEY" || check.Type != CredentialAPIKey {
		t.Fatalf("checkAuth = %+v, want {Source: ENV_KEY, Type: api_key}", check)
	}
	if got := credentials.reads.Load(); got != 1 {
		t.Errorf("credential store read %d times, want 1", got)
	}
	if got := refreshes.Load(); got != 0 {
		t.Errorf("checkAuth refreshed OAuth %d times, want 0", got)
	}
}
