package auth

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type FileTokenStore struct {
	path string
}

func NewFileTokenStore(path string) *FileTokenStore {
	return &FileTokenStore{path: path}
}

func NewPreferredStore(staticToken string, stateDir string, backend string) Store {
	if staticToken != "" {
		return NewStaticTokenStore(staticToken)
	}
	return NewPersistentStore(stateDir, backend)
}

func NewPersistentStore(stateDir string, backend string) Store {
	if NormalizeTokenStoreBackend(backend) == TokenStoreBackendFile {
		return NewFileTokenStore(TokenFilePath(stateDir))
	}
	return NewFallbackStore(
		NewKeychainTokenStore(DefaultKeychainService, DefaultKeychainAccount, TokenMetadataPath(stateDir), TokenFilePath(stateDir)),
		NewFileTokenStore(TokenFilePath(stateDir)),
	)
}

func (s *FileTokenStore) Get(context.Context) (*Token, error) {
	payload, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrNoToken
		}
		return nil, err
	}

	token, err := decodeStoredToken(payload)
	if err != nil {
		return nil, err
	}
	if token.AccessToken == "" {
		return nil, ErrNoToken
	}
	return token, nil
}

func (s *FileTokenStore) Put(_ context.Context, token *Token) error {
	if token == nil || token.AccessToken == "" {
		return ErrNoToken
	}

	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}

	payload, err := encodeStoredToken(token)
	if err != nil {
		return err
	}

	return os.WriteFile(s.path, payload, 0o600)
}

func formatExpiry(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}

type storedToken struct {
	AccessToken  string   `json:"access_token"`
	TokenType    string   `json:"token_type,omitempty"`
	UserID       string   `json:"user_id,omitempty"`
	TeamID       string   `json:"team_id,omitempty"`
	Scopes       []string `json:"scopes,omitempty"`
	RefreshToken string   `json:"refresh_token,omitempty"`
	ExpiresAt    string   `json:"expires_at,omitempty"`
}

func encodeStoredToken(token *Token) ([]byte, error) {
	return json.MarshalIndent(storedToken{
		AccessToken:  token.AccessToken,
		TokenType:    token.TokenType,
		UserID:       token.UserID,
		TeamID:       token.TeamID,
		Scopes:       append([]string(nil), token.Scopes...),
		RefreshToken: token.RefreshToken,
		ExpiresAt:    formatExpiry(token.ExpiresAt),
	}, "", "  ")
}

func decodeStoredToken(payload []byte) (*Token, error) {
	var stored storedToken
	if err := json.Unmarshal(payload, &stored); err != nil {
		return nil, err
	}
	if stored.AccessToken == "" {
		return nil, ErrNoToken
	}

	var (
		expiresAt time.Time
		err       error
	)
	if stored.ExpiresAt != "" {
		expiresAt, err = time.Parse(time.RFC3339, stored.ExpiresAt)
		if err != nil {
			return nil, err
		}
	}

	return &Token{
		AccessToken:  stored.AccessToken,
		TokenType:    stored.TokenType,
		UserID:       stored.UserID,
		TeamID:       stored.TeamID,
		Scopes:       append([]string(nil), stored.Scopes...),
		RefreshToken: stored.RefreshToken,
		ExpiresAt:    expiresAt,
	}, nil
}

func (s *FileTokenStore) Delete(context.Context) error {
	if err := os.Remove(s.path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
