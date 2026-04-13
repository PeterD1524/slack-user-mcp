package auth

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zalando/go-keyring"
)

type stubKeychainClient struct {
	values map[string]string
}

func newStubKeychainClient() *stubKeychainClient {
	return &stubKeychainClient{values: make(map[string]string)}
}

func (s *stubKeychainClient) Get(service, user string) (string, error) {
	value, ok := s.values[service+"|"+user]
	if !ok {
		return "", keyring.ErrNotFound
	}
	return value, nil
}

func (s *stubKeychainClient) Set(service, user, password string) error {
	s.values[service+"|"+user] = password
	return nil
}

func (s *stubKeychainClient) Delete(service, user string) error {
	key := service + "|" + user
	if _, ok := s.values[key]; !ok {
		return keyring.ErrNotFound
	}
	delete(s.values, key)
	return nil
}

func TestKeychainTokenStorePutWritesMetadataWithoutSecrets(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	client := newStubKeychainClient()
	store := &KeychainTokenStore{
		service:      "svc",
		account:      "acct",
		metadataPath: filepath.Join(tmpDir, "token-meta.json"),
		legacyPath:   filepath.Join(tmpDir, "token.json"),
		client:       client,
	}

	token := &Token{
		AccessToken:  "xoxp-access",
		TokenType:    "user",
		UserID:       "U123",
		TeamID:       "T123",
		Scopes:       []string{"chat:write", "files:read"},
		RefreshToken: "refresh-secret",
		ExpiresAt:    time.Date(2026, 4, 13, 12, 0, 0, 0, time.UTC),
	}

	if err := store.Put(context.Background(), token); err != nil {
		t.Fatalf("Put() error = %v", err)
	}

	payload, err := os.ReadFile(store.metadataPath)
	if err != nil {
		t.Fatalf("ReadFile(metadata) error = %v", err)
	}
	text := string(payload)
	if strings.Contains(text, token.AccessToken) {
		t.Fatalf("metadata unexpectedly contains access token")
	}
	if strings.Contains(text, token.RefreshToken) {
		t.Fatalf("metadata unexpectedly contains refresh token")
	}

	got, err := store.Get(context.Background())
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.AccessToken != token.AccessToken {
		t.Fatalf("Get().AccessToken = %q, want %q", got.AccessToken, token.AccessToken)
	}
	if got.RefreshToken != token.RefreshToken {
		t.Fatalf("Get().RefreshToken = %q, want %q", got.RefreshToken, token.RefreshToken)
	}
	if got.TeamID != token.TeamID || got.UserID != token.UserID {
		t.Fatalf("Get() identity = (%q,%q), want (%q,%q)", got.TeamID, got.UserID, token.TeamID, token.UserID)
	}
}

func TestKeychainTokenStoreMigratesLegacyFile(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	legacyPath := filepath.Join(tmpDir, "token.json")
	token := &Token{
		AccessToken:  "legacy-access",
		TokenType:    "user",
		UserID:       "U456",
		TeamID:       "T456",
		Scopes:       []string{"search:read.private"},
		RefreshToken: "legacy-refresh",
	}
	if err := NewFileTokenStore(legacyPath).Put(context.Background(), token); err != nil {
		t.Fatalf("legacy Put() error = %v", err)
	}

	client := newStubKeychainClient()
	store := &KeychainTokenStore{
		service:      "svc",
		account:      "acct",
		metadataPath: filepath.Join(tmpDir, "token-meta.json"),
		legacyPath:   legacyPath,
		client:       client,
	}

	got, err := store.Get(context.Background())
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.AccessToken != token.AccessToken {
		t.Fatalf("Get().AccessToken = %q, want %q", got.AccessToken, token.AccessToken)
	}
	if _, err := os.Stat(legacyPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("legacy token file still exists after migration")
	}
	if _, err := os.Stat(store.metadataPath); err != nil {
		t.Fatalf("metadata file missing after migration: %v", err)
	}
	if _, ok := client.values["svc|acct"]; !ok {
		t.Fatalf("keychain secret missing after migration")
	}
}
