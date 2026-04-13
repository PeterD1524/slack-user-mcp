package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/PeterD1524/slack-user-mcp/internal/auth"
	"github.com/PeterD1524/slack-user-mcp/internal/config"
	"github.com/PeterD1524/slack-user-mcp/internal/slackclient"
	"github.com/PeterD1524/slack-user-mcp/internal/version"
)

var (
	ErrNotImplemented = errors.New("Slack operation is scaffolded but not implemented yet")
	ErrWriteDisabled  = errors.New("Slack write tools are disabled; set SLACK_MCP_ENABLE_WRITE=true")
)

type App struct {
	cfg        config.Config
	tokenStore auth.Store
}

type Status struct {
	Version               string   `json:"version,omitempty"`
	Ready                 bool     `json:"ready"`
	OAuthConfigured       bool     `json:"oauth_configured"`
	OAuthUsePKCE          bool     `json:"oauth_use_pkce,omitempty"`
	StaticTokenConfigured bool     `json:"static_token_configured"`
	HasToken              bool     `json:"has_token"`
	WriteEnabled          bool     `json:"write_enabled"`
	WriteMode             string   `json:"write_mode,omitempty"`
	WriteAllowlist        []string `json:"write_allowlist,omitempty"`
	WriteDenylist         []string `json:"write_denylist,omitempty"`
	TokenStoreBackend     string   `json:"token_store_backend,omitempty"`
	TokenStoreMode        string   `json:"token_store_mode,omitempty"`
	TokenMetadataPath     string   `json:"token_metadata_path,omitempty"`
	RedirectURL           string   `json:"redirect_url,omitempty"`
	CallbackListenAddr    string   `json:"callback_listen_addr,omitempty"`
	StateDir              string   `json:"state_dir,omitempty"`
	Scopes                []string `json:"scopes,omitempty"`
	TeamID                string   `json:"team_id,omitempty"`
	TeamName              string   `json:"team_name,omitempty"`
	UserID                string   `json:"user_id,omitempty"`
	UserName              string   `json:"user_name,omitempty"`
	WorkspaceURL          string   `json:"workspace_url,omitempty"`
	TokenError            string   `json:"token_error,omitempty"`
	AuthError             string   `json:"auth_error,omitempty"`
	Warnings              []string `json:"warnings,omitempty"`
}

func New(cfg config.Config, tokenStore auth.Store) *App {
	return &App{
		cfg:        cfg,
		tokenStore: tokenStore,
	}
}

func (a *App) Status(ctx context.Context) Status {
	token, err := a.token(ctx)
	status := Status{
		Version:               version.String(),
		OAuthConfigured:       a.cfg.HasOAuthConfig(),
		OAuthUsePKCE:          a.cfg.UsePKCE,
		StaticTokenConfigured: a.cfg.HasStaticUserToken(),
		HasToken:              err == nil,
		WriteEnabled:          a.cfg.EnableWrite,
		WriteMode:             a.cfg.EffectiveWriteMode(),
		WriteAllowlist:        append([]string(nil), a.cfg.WriteAllowlist...),
		WriteDenylist:         append([]string(nil), a.cfg.WriteDenylist...),
		TokenStoreBackend:     a.cfg.TokenStoreBackend,
		TokenStoreMode:        auth.EffectiveTokenStoreMode(a.cfg.StateDir, a.cfg.TokenStoreBackend),
		TokenMetadataPath:     auth.MetadataPathForBackend(a.cfg.StateDir, a.cfg.TokenStoreBackend),
		RedirectURL:           a.cfg.SlackRedirectURL,
		CallbackListenAddr:    a.cfg.CallbackListenAddr,
		StateDir:              a.cfg.StateDir,
		Scopes:                append([]string(nil), a.cfg.SlackUserScopes...),
	}
	if status.TokenStoreMode != auth.TokenStoreBackendKeychain {
		status.TokenMetadataPath = ""
	}
	if err != nil {
		status.TokenError = err.Error()
		status.Warnings = a.statusWarnings(status)
		return status
	}

	authStatus, authErr := slackclient.New(token.AccessToken).AuthTest(ctx)
	if authErr != nil {
		status.AuthError = authErr.Error()
		status.Warnings = a.statusWarnings(status)
		return status
	}

	status.TeamID = firstNonEmpty(token.TeamID, authStatus.TeamID)
	status.TeamName = authStatus.Team
	status.UserID = firstNonEmpty(token.UserID, authStatus.UserID)
	status.UserName = authStatus.User
	status.WorkspaceURL = authStatus.URL
	status.Ready = true
	status.Warnings = a.statusWarnings(status)
	return status
}

func (a *App) statusWarnings(status Status) []string {
	warnings := make([]string, 0, 4)

	if !status.OAuthConfigured && !status.StaticTokenConfigured {
		warnings = append(warnings, "no OAuth bootstrap or static token is configured yet")
	}
	if mode := status.TokenStoreMode; mode == auth.TokenStoreBackendFile || mode == "file_fallback" {
		warnings = append(warnings, fmt.Sprintf("token storage is using %s; keychain storage is preferred for production", mode))
	}
	if status.WriteMode == "on" && len(status.WriteAllowlist) == 0 && len(status.WriteDenylist) == 0 {
		warnings = append(warnings, "writes are enabled without channel allowlist or denylist restrictions")
	}
	if a.cfg.UsePKCE && a.cfg.SlackRedirectURL != "" {
		warnings = appendUniqueWarning(warnings, "PKCE localhost login depends on a local HTTPS callback and browser trust setup")
	}
	return warnings
}

func appendUniqueWarning(warnings []string, warning string) []string {
	for _, existing := range warnings {
		if existing == warning {
			return warnings
		}
	}
	return append(warnings, warning)
}

func (a *App) token(ctx context.Context) (*auth.Token, error) {
	token, err := a.tokenStore.Get(ctx)
	if err != nil {
		return nil, err
	}
	if !token.ExpiresSoon(time.Now().UTC(), 2*time.Minute) || token.RefreshToken == "" {
		return token, nil
	}

	flow := auth.NewOAuthFlow(
		a.cfg.SlackClientID,
		a.cfg.SlackClientSecret,
		a.cfg.SlackRedirectURL,
		a.cfg.SlackUserScopes,
		a.cfg.UsePKCE,
	)
	refreshed, err := flow.RefreshAccessToken(ctx, token.RefreshToken)
	if err != nil {
		return nil, err
	}
	if refreshed.UserID == "" {
		refreshed.UserID = token.UserID
	}
	if refreshed.TeamID == "" {
		refreshed.TeamID = token.TeamID
	}
	if len(refreshed.Scopes) == 0 {
		refreshed.Scopes = append([]string(nil), token.Scopes...)
	}
	if err := a.tokenStore.Put(ctx, refreshed); err != nil {
		return nil, err
	}
	return refreshed, nil
}

func (a *App) ensureRead(ctx context.Context) (*auth.Token, error) {
	return a.token(ctx)
}

func (a *App) slackClient(ctx context.Context) (*slackclient.Client, error) {
	token, err := a.ensureRead(ctx)
	if err != nil {
		return nil, err
	}
	return slackclient.New(token.AccessToken), nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
