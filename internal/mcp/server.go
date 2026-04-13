package mcp

import (
	"context"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/PeterD1524/slack-user-mcp/internal/service"
	"github.com/PeterD1524/slack-user-mcp/internal/version"
)

func New(app *service.App, impl *sdkmcp.Implementation) *sdkmcp.Server {
	if impl == nil {
		impl = &sdkmcp.Implementation{
			Name:    "slack-mcp",
			Version: version.Version,
		}
	}

	server := sdkmcp.NewServer(impl, nil)
	RegisterTools(server, app)
	RegisterResources(server, app)
	return server
}

func RunStdio(ctx context.Context, server *sdkmcp.Server) error {
	return server.Run(ctx, &sdkmcp.StdioTransport{})
}
