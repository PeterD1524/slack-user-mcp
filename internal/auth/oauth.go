package auth

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	SlackAuthorizeURL     = "https://slack.com/oauth/v2/authorize"
	SlackUserAuthorizeURL = "https://slack.com/oauth/v2_user/authorize"
	SlackTokenURL         = "https://slack.com/api/oauth.v2.access"
	SlackUserTokenURL     = "https://slack.com/api/oauth.v2.user.access"
)

type OAuthFlow struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
	UsePKCE      bool
	HTTPClient   *http.Client
}

type AuthorizationRequest struct {
	State               string
	CodeChallenge       string
	CodeChallengeMethod string
}

type OAuthExchangeResponse struct {
	OK           bool     `json:"ok"`
	AccessToken  string   `json:"access_token,omitempty"`
	TokenType    string   `json:"token_type,omitempty"`
	Scope        string   `json:"scope,omitempty"`
	RefreshToken string   `json:"refresh_token,omitempty"`
	ExpiresIn    int      `json:"expires_in,omitempty"`
	Team         TeamInfo `json:"team,omitempty"`
	AuthedUser   UserInfo `json:"authed_user,omitempty"`
	Error        string   `json:"error,omitempty"`
}

type TeamInfo struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type UserInfo struct {
	ID           string `json:"id,omitempty"`
	AccessToken  string `json:"access_token,omitempty"`
	Scope        string `json:"scope,omitempty"`
	TokenType    string `json:"token_type,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	ExpiresIn    int    `json:"expires_in,omitempty"`
}

func NewOAuthFlow(clientID, clientSecret, redirectURL string, scopes []string, usePKCE bool) *OAuthFlow {
	return &OAuthFlow{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       append([]string(nil), scopes...),
		UsePKCE:      usePKCE,
	}
}

func (f *OAuthFlow) AuthorizationURL(request AuthorizationRequest) string {
	values := url.Values{}
	values.Set("client_id", f.ClientID)

	if f.RedirectURL != "" {
		values.Set("redirect_uri", f.RedirectURL)
	}
	if request.State != "" {
		values.Set("state", request.State)
	}
	if len(f.Scopes) > 0 {
		if f.UsePKCE {
			values.Set("user_scope", strings.Join(f.Scopes, ","))
		} else {
			values.Set("scope", strings.Join(f.Scopes, ","))
		}
	}
	if request.CodeChallenge != "" {
		values.Set("code_challenge", request.CodeChallenge)
	}
	if request.CodeChallengeMethod != "" {
		values.Set("code_challenge_method", request.CodeChallengeMethod)
	}

	endpoint := SlackUserAuthorizeURL
	if f.UsePKCE {
		endpoint = SlackAuthorizeURL
	}

	return endpoint + "?" + values.Encode()
}

func (f *OAuthFlow) ExchangeCode(ctx context.Context, code, codeVerifier string) (*Token, error) {
	values := url.Values{}
	values.Set("client_id", f.ClientID)
	values.Set("code", code)
	if f.RedirectURL != "" {
		values.Set("redirect_uri", f.RedirectURL)
	}
	if f.UsePKCE {
		values.Set("grant_type", "authorization_code")
		values.Set("code_verifier", codeVerifier)
	} else {
		values.Set("client_secret", f.ClientSecret)
	}

	return f.exchange(ctx, tokenEndpoint(f.UsePKCE), values)
}

func (f *OAuthFlow) RefreshAccessToken(ctx context.Context, refreshToken string) (*Token, error) {
	values := url.Values{}
	values.Set("client_id", f.ClientID)
	values.Set("grant_type", "refresh_token")
	values.Set("refresh_token", refreshToken)
	if !f.UsePKCE && f.ClientSecret != "" {
		values.Set("client_secret", f.ClientSecret)
	}

	return f.exchange(ctx, SlackTokenURL, values)
}

func (f *OAuthFlow) exchange(ctx context.Context, endpoint string, values url.Values) (*Token, error) {
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		bytes.NewBufferString(values.Encode()),
	)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := f.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}

	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	var payload OAuthExchangeResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	if !payload.OK {
		if payload.Error == "" {
			payload.Error = fmt.Sprintf("slack oauth request failed with status %d", response.StatusCode)
		}
		return nil, errors.New(payload.Error)
	}

	accessToken := firstNonEmpty(payload.AuthedUser.AccessToken, payload.AccessToken)
	scope := firstNonEmpty(payload.AuthedUser.Scope, payload.Scope)
	tokenType := firstNonEmpty(payload.AuthedUser.TokenType, payload.TokenType)
	refreshToken := firstNonEmpty(payload.AuthedUser.RefreshToken, payload.RefreshToken)
	expiresIn := firstPositive(payload.AuthedUser.ExpiresIn, payload.ExpiresIn)
	if accessToken == "" {
		return nil, errors.New("slack oauth response did not include a user access token")
	}

	token := &Token{
		AccessToken:  accessToken,
		TokenType:    tokenType,
		UserID:       payload.AuthedUser.ID,
		TeamID:       payload.Team.ID,
		Scopes:       splitScope(scope),
		RefreshToken: refreshToken,
	}
	if expiresIn > 0 {
		token.ExpiresAt = time.Now().Add(time.Duration(expiresIn) * time.Second).UTC()
	}
	return token, nil
}

func NewCodeVerifier() (string, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw[:]), nil
}

func S256CodeChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func tokenEndpoint(usePKCE bool) string {
	if usePKCE {
		return SlackTokenURL
	}
	return SlackUserTokenURL
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return ""
}

func firstPositive(values ...int) int {
	for _, value := range values {
		if value > 0 {
			return value
		}
	}
	return 0
}

func splitScope(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
