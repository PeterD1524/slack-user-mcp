package config

import (
	"os"
	"path/filepath"
	"strings"
)

const defaultCallbackListenAddr = "127.0.0.1:8787"

var DefaultUserScopes = []string{
	"channels:history",
	"channels:read",
	"channels:write",
	"channels:write.invites",
	"groups:history",
	"groups:read",
	"groups:write",
	"groups:write.invites",
	"im:history",
	"im:read",
	"im:write",
	"mpim:history",
	"mpim:read",
	"mpim:write",
	"files:read",
	"files:write",
	"reactions:write",
	"users:read",
	"users:read.email",
	"users.profile:write",
	"search:read.public",
	"search:read.private",
	"search:read.im",
	"search:read.mpim",
	"search:read.files",
	"search:read.users",
	"chat:write",
}

type Config struct {
	SlackClientID      string
	SlackClientSecret  string
	SlackRedirectURL   string
	CallbackListenAddr string
	UsePKCE            bool
	SlackUserToken     string
	SlackUserScopes    []string
	TokenStoreBackend  string
	EnableWrite        bool
	WriteMode          string
	WriteAllowlist     []string
	WriteDenylist      []string
	StateDir           string
	LogLevel           string
	LogFormat          string
}

func Load() Config {
	return Config{
		SlackClientID:      strings.TrimSpace(os.Getenv("SLACK_CLIENT_ID")),
		SlackClientSecret:  strings.TrimSpace(os.Getenv("SLACK_CLIENT_SECRET")),
		SlackRedirectURL:   strings.TrimSpace(os.Getenv("SLACK_REDIRECT_URL")),
		CallbackListenAddr: firstNonEmpty(strings.TrimSpace(os.Getenv("SLACK_CALLBACK_LISTEN_ADDR")), defaultCallbackListenAddr),
		UsePKCE:            parseBool(os.Getenv("SLACK_OAUTH_USE_PKCE")),
		SlackUserToken:     strings.TrimSpace(os.Getenv("SLACK_USER_TOKEN")),
		SlackUserScopes:    parseCSV(os.Getenv("SLACK_USER_SCOPES"), DefaultUserScopes),
		TokenStoreBackend:  normalizeTokenStoreBackend(os.Getenv("SLACK_MCP_TOKEN_STORE")),
		EnableWrite:        parseBool(os.Getenv("SLACK_MCP_ENABLE_WRITE")),
		WriteMode:          normalizeWriteMode(os.Getenv("SLACK_MCP_WRITE_MODE")),
		WriteAllowlist:     parseCSV(os.Getenv("SLACK_MCP_WRITE_ALLOWLIST"), nil),
		WriteDenylist:      parseCSV(os.Getenv("SLACK_MCP_WRITE_DENYLIST"), nil),
		StateDir:           firstNonEmpty(strings.TrimSpace(os.Getenv("SLACK_MCP_STATE_DIR")), defaultStateDir()),
		LogLevel:           firstNonEmpty(strings.TrimSpace(os.Getenv("SLACK_MCP_LOG_LEVEL")), "info"),
		LogFormat:          normalizeLogFormat(os.Getenv("SLACK_MCP_LOG_FORMAT")),
	}
}

func (c Config) HasOAuthConfig() bool {
	if c.SlackClientID == "" {
		return false
	}
	return c.UsePKCE || c.SlackClientSecret != ""
}

func (c Config) HasStaticUserToken() bool {
	return c.SlackUserToken != ""
}

func (c Config) WriteAllowed(channelID string) bool {
	allowed, _ := c.ChannelWritePolicy(channelID)
	return allowed
}

func (c Config) EffectiveWriteMode() string {
	if !c.EnableWrite {
		return "off"
	}
	switch c.WriteMode {
	case "confirm":
		return "confirm"
	case "on":
		return "on"
	default:
		return "on"
	}
}

func (c Config) ChannelWritePolicy(channelID string) (bool, string) {
	channelID = strings.TrimSpace(channelID)
	if channelID == "" {
		return true, ""
	}

	for _, denied := range c.WriteDenylist {
		if denied == channelID {
			return false, "channel is blocked by SLACK_MCP_WRITE_DENYLIST"
		}
	}
	if len(c.WriteAllowlist) == 0 {
		return true, ""
	}
	for _, allowed := range c.WriteAllowlist {
		if allowed == channelID {
			return true, ""
		}
	}
	return false, "channel is not permitted by SLACK_MCP_WRITE_ALLOWLIST"
}

func defaultStateDir() string {
	configDir, err := os.UserConfigDir()
	if err != nil || configDir == "" {
		return ".slack-user-mcp"
	}
	return filepath.Join(configDir, "slack-user-mcp")
}

func parseCSV(raw string, fallback []string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return append([]string(nil), fallback...)
	}

	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}

	if len(out) == 0 {
		return append([]string(nil), fallback...)
	}
	return out
}

func parseBool(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func normalizeTokenStoreBackend(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "file":
		return "file"
	case "keychain", "":
		return "keychain"
	default:
		return "keychain"
	}
}

func normalizeWriteMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "confirm":
		return "confirm"
	case "on":
		return "on"
	case "off":
		return "off"
	default:
		return ""
	}
}

func normalizeLogFormat(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "json":
		return "json"
	default:
		return "text"
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
