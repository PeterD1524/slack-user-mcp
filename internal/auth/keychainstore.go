package auth

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/zalando/go-keyring"
)

const (
	TokenStoreBackendFile     = "file"
	TokenStoreBackendKeychain = "keychain"

	DefaultKeychainService = "slack-user-mcp.slack"
	DefaultKeychainAccount = "default"
)

type KeychainTokenStore struct {
	service      string
	account      string
	metadataPath string
	legacyPath   string
	client       keychainClient
}

type keychainClient interface {
	Get(service, user string) (string, error)
	Set(service, user, password string) error
	Delete(service, user string) error
}

type systemKeychainClient struct{}

func (systemKeychainClient) Get(service, user string) (string, error) {
	return keyring.Get(service, user)
}

func (systemKeychainClient) Set(service, user, password string) error {
	return keyring.Set(service, user, password)
}

func (systemKeychainClient) Delete(service, user string) error {
	return keyring.Delete(service, user)
}

type storedTokenMetadata struct {
	TokenType string   `json:"token_type,omitempty"`
	UserID    string   `json:"user_id,omitempty"`
	TeamID    string   `json:"team_id,omitempty"`
	Scopes    []string `json:"scopes,omitempty"`
	ExpiresAt string   `json:"expires_at,omitempty"`
}

func NormalizeTokenStoreBackend(raw string) string {
	switch raw {
	case TokenStoreBackendFile:
		return TokenStoreBackendFile
	default:
		return TokenStoreBackendKeychain
	}
}

func TokenFilePath(stateDir string) string {
	return filepath.Join(stateDir, "token.json")
}

func TokenMetadataPath(stateDir string) string {
	return filepath.Join(stateDir, "token-meta.json")
}

func MetadataPathForBackend(stateDir string, backend string) string {
	if NormalizeTokenStoreBackend(backend) != TokenStoreBackendKeychain {
		return ""
	}
	return TokenMetadataPath(stateDir)
}

func EffectiveTokenStoreMode(stateDir string, backend string) string {
	normalized := NormalizeTokenStoreBackend(backend)
	if normalized == TokenStoreBackendFile {
		return TokenStoreBackendFile
	}
	if _, err := os.Stat(TokenMetadataPath(stateDir)); err == nil {
		return TokenStoreBackendKeychain
	}
	if _, err := os.Stat(TokenFilePath(stateDir)); err == nil {
		return "file_fallback"
	}
	return normalized
}

func NewKeychainTokenStore(service string, account string, metadataPath string, legacyPath string) *KeychainTokenStore {
	return &KeychainTokenStore{
		service:      service,
		account:      account,
		metadataPath: metadataPath,
		legacyPath:   legacyPath,
		client:       systemKeychainClient{},
	}
}

func (s *KeychainTokenStore) Get(ctx context.Context) (*Token, error) {
	secret, err := s.client.Get(s.service, s.account)
	if err != nil {
		if errors.Is(err, keyring.ErrNotFound) {
			return s.migrateLegacyIfPresent(ctx)
		}
		return nil, err
	}

	token, err := decodeStoredToken([]byte(secret))
	if err != nil {
		return nil, err
	}

	if metadata, err := s.readMetadata(); err == nil {
		mergeTokenMetadata(token, metadata)
	}

	return token, nil
}

func (s *KeychainTokenStore) Put(_ context.Context, token *Token) error {
	if token == nil || token.AccessToken == "" {
		return ErrNoToken
	}

	secret, err := encodeStoredToken(token)
	if err != nil {
		return err
	}
	if err := s.client.Set(s.service, s.account, string(secret)); err != nil {
		return err
	}
	if err := s.writeMetadata(token); err != nil {
		return err
	}
	if s.legacyPath != "" && s.legacyPath != s.metadataPath {
		if err := os.Remove(s.legacyPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func (s *KeychainTokenStore) Delete(context.Context) error {
	if err := s.client.Delete(s.service, s.account); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return err
	}
	if err := os.Remove(s.metadataPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if s.legacyPath != "" && s.legacyPath != s.metadataPath {
		if err := os.Remove(s.legacyPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func (s *KeychainTokenStore) migrateLegacyIfPresent(ctx context.Context) (*Token, error) {
	if s.legacyPath == "" {
		return nil, ErrNoToken
	}

	legacy := NewFileTokenStore(s.legacyPath)
	token, err := legacy.Get(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.Put(ctx, token); err != nil {
		return nil, err
	}
	return token, nil
}

func (s *KeychainTokenStore) writeMetadata(token *Token) error {
	if err := os.MkdirAll(filepath.Dir(s.metadataPath), 0o700); err != nil {
		return err
	}

	payload, err := json.MarshalIndent(storedTokenMetadata{
		TokenType: token.TokenType,
		UserID:    token.UserID,
		TeamID:    token.TeamID,
		Scopes:    append([]string(nil), token.Scopes...),
		ExpiresAt: formatExpiry(token.ExpiresAt),
	}, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.metadataPath, payload, 0o600)
}

func (s *KeychainTokenStore) readMetadata() (*storedTokenMetadata, error) {
	payload, err := os.ReadFile(s.metadataPath)
	if err != nil {
		return nil, err
	}

	var metadata storedTokenMetadata
	if err := json.Unmarshal(payload, &metadata); err != nil {
		return nil, err
	}
	return &metadata, nil
}

func mergeTokenMetadata(token *Token, metadata *storedTokenMetadata) {
	if token == nil || metadata == nil {
		return
	}
	if token.TokenType == "" {
		token.TokenType = metadata.TokenType
	}
	if token.UserID == "" {
		token.UserID = metadata.UserID
	}
	if token.TeamID == "" {
		token.TeamID = metadata.TeamID
	}
	if len(token.Scopes) == 0 {
		token.Scopes = append([]string(nil), metadata.Scopes...)
	}
}
