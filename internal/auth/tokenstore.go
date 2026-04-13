package auth

import (
	"context"
	"errors"
	"sync"
	"time"
)

var (
	ErrNoToken       = errors.New("no Slack token configured")
	ErrReadOnlyStore = errors.New("token store is read-only")
)

type Token struct {
	AccessToken  string    `json:"access_token"`
	TokenType    string    `json:"token_type,omitempty"`
	UserID       string    `json:"user_id,omitempty"`
	TeamID       string    `json:"team_id,omitempty"`
	Scopes       []string  `json:"scopes,omitempty"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	ExpiresAt    time.Time `json:"expires_at,omitempty"`
}

func (t *Token) ExpiresSoon(now time.Time, skew time.Duration) bool {
	if t == nil || t.ExpiresAt.IsZero() {
		return false
	}
	return !t.ExpiresAt.After(now.Add(skew))
}

type Store interface {
	Get(context.Context) (*Token, error)
	Put(context.Context, *Token) error
	Delete(context.Context) error
}

type StaticTokenStore struct {
	token *Token
}

func NewStaticTokenStore(accessToken string) *StaticTokenStore {
	if accessToken == "" {
		return &StaticTokenStore{}
	}
	return &StaticTokenStore{
		token: &Token{AccessToken: accessToken},
	}
}

func (s *StaticTokenStore) Get(context.Context) (*Token, error) {
	if s.token == nil || s.token.AccessToken == "" {
		return nil, ErrNoToken
	}
	copy := *s.token
	return &copy, nil
}

func (s *StaticTokenStore) Put(context.Context, *Token) error {
	return ErrReadOnlyStore
}

func (s *StaticTokenStore) Delete(context.Context) error {
	return ErrReadOnlyStore
}

type MemoryTokenStore struct {
	mu    sync.RWMutex
	token *Token
}

func NewMemoryTokenStore() *MemoryTokenStore {
	return &MemoryTokenStore{}
}

func (s *MemoryTokenStore) Get(context.Context) (*Token, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.token == nil || s.token.AccessToken == "" {
		return nil, ErrNoToken
	}

	copy := *s.token
	return &copy, nil
}

func (s *MemoryTokenStore) Put(_ context.Context, token *Token) error {
	if token == nil {
		return ErrNoToken
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	copy := *token
	s.token = &copy
	return nil
}

func (s *MemoryTokenStore) Delete(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.token = nil
	return nil
}

type FallbackStore struct {
	primary  Store
	fallback Store
}

func NewFallbackStore(primary Store, fallback Store) *FallbackStore {
	return &FallbackStore{
		primary:  primary,
		fallback: fallback,
	}
}

func (s *FallbackStore) Get(ctx context.Context) (*Token, error) {
	token, err := s.primary.Get(ctx)
	if err == nil {
		return token, nil
	}

	fallbackToken, fallbackErr := s.fallback.Get(ctx)
	if fallbackErr == nil {
		return fallbackToken, nil
	}
	if errors.Is(err, ErrNoToken) {
		return nil, fallbackErr
	}
	return nil, err
}

func (s *FallbackStore) Put(ctx context.Context, token *Token) error {
	if err := s.primary.Put(ctx, token); err == nil {
		_ = s.fallback.Delete(ctx)
		return nil
	}
	return s.fallback.Put(ctx, token)
}

func (s *FallbackStore) Delete(ctx context.Context) error {
	errPrimary := s.primary.Delete(ctx)
	errFallback := s.fallback.Delete(ctx)

	if errPrimary == nil {
		return errFallback
	}
	if errFallback == nil {
		return errPrimary
	}
	return errors.Join(errPrimary, errFallback)
}
