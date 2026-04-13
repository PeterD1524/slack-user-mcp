package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/PeterD1524/slack-user-mcp/internal/auth"
	"github.com/PeterD1524/slack-user-mcp/internal/config"
	"github.com/PeterD1524/slack-user-mcp/internal/logging"
	mcpserver "github.com/PeterD1524/slack-user-mcp/internal/mcp"
	"github.com/PeterD1524/slack-user-mcp/internal/service"
	"github.com/PeterD1524/slack-user-mcp/internal/version"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	logger := logging.New(cfg.LogFormat, cfg.LogLevel)

	if !cfg.HasOAuthConfig() && !cfg.HasStaticUserToken() {
		logger.Warn("Slack auth is not configured yet; set SLACK_USER_TOKEN for bootstrap use or wire OAuth next")
	}

	store := auth.NewPreferredStore(cfg.SlackUserToken, cfg.StateDir, cfg.TokenStoreBackend)
	app := service.New(cfg, store)
	server := mcpserver.New(app, &sdkmcp.Implementation{
		Name:    "slack-mcp",
		Version: version.Version,
	})

	if err := mcpserver.RunStdio(ctx, server); err != nil {
		logger.Error("mcp server exited", "err", err)
		os.Exit(1)
	}
}
