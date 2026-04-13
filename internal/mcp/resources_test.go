package mcp

import (
	"context"
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/PeterD1524/slack-user-mcp/internal/auth"
	"github.com/PeterD1524/slack-user-mcp/internal/config"
	"github.com/PeterD1524/slack-user-mcp/internal/service"
)

func TestRegisterResourcesStatus(t *testing.T) {
	t.Parallel()

	app := service.New(config.Config{}, auth.NewMemoryTokenStore())
	server := New(app, &sdkmcp.Implementation{Name: "slack-mcp", Version: "test"})
	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "test-client", Version: "test"}, nil)
	ctx := context.Background()

	t1, t2 := sdkmcp.NewInMemoryTransports()
	if _, err := server.Connect(ctx, t1, nil); err != nil {
		t.Fatalf("server.Connect() failed: %v", err)
	}
	cs, err := client.Connect(ctx, t2, nil)
	if err != nil {
		t.Fatalf("client.Connect() failed: %v", err)
	}
	defer cs.Close()

	res, err := cs.ReadResource(ctx, &sdkmcp.ReadResourceParams{URI: "slack://status"})
	if err != nil {
		t.Fatalf("ReadResource(slack://status) failed: %v", err)
	}
	if len(res.Contents) != 1 {
		t.Fatalf("ReadResource(slack://status) returned %d contents, want 1", len(res.Contents))
	}
	if got := res.Contents[0].MIMEType; got != jsonMIMEType {
		t.Fatalf("ReadResource(slack://status) MIME type = %q, want %q", got, jsonMIMEType)
	}
	if got := res.Contents[0].URI; got != "slack://status" {
		t.Fatalf("ReadResource(slack://status) URI = %q, want slack://status", got)
	}
}

func TestParseReadChannelResource(t *testing.T) {
	t.Parallel()

	params, err := parseReadChannelResource("slack://channels/C01NV5NCQ7L?limit=25&cursor=abc&oldest=1.2&latest=3.4")
	if err != nil {
		t.Fatalf("parseReadChannelResource() failed: %v", err)
	}
	if params.Channel != "C01NV5NCQ7L" || params.Limit != 25 || params.Cursor != "abc" || params.Oldest != "1.2" || params.Latest != "3.4" {
		t.Fatalf("parseReadChannelResource() = %#v", params)
	}
}

func TestParseReadThreadResource(t *testing.T) {
	t.Parallel()

	params, err := parseReadThreadResource("slack://threads/C01NV5NCQ7L/1758848458.109259?limit=10&cursor=next")
	if err != nil {
		t.Fatalf("parseReadThreadResource() failed: %v", err)
	}
	if params.Channel != "C01NV5NCQ7L" || params.ThreadTS != "1758848458.109259" || params.Limit != 10 || params.Cursor != "next" {
		t.Fatalf("parseReadThreadResource() = %#v", params)
	}
}

func TestParseReadHuddleResource(t *testing.T) {
	t.Parallel()

	params, err := parseReadHuddleResource("slack://huddles/C068ZP73E6M/1775804352.682839?limit=25&cursor=next&include_canvas_content=true&include_transcript_content=false")
	if err != nil {
		t.Fatalf("parseReadHuddleResource() failed: %v", err)
	}
	if params.Channel != "C068ZP73E6M" ||
		params.ThreadTS != "1775804352.682839" ||
		params.Limit != 25 ||
		params.Cursor != "next" ||
		!params.IncludeCanvasContent ||
		params.IncludeTranscriptContent {
		t.Fatalf("parseReadHuddleResource() = %#v", params)
	}
}

func TestParseFileContentResource(t *testing.T) {
	t.Parallel()

	params, err := parseFileContentResource("slack://files/F0AS7C5R1UZ/content?max_bytes=1234")
	if err != nil {
		t.Fatalf("parseFileContentResource() failed: %v", err)
	}
	if params.FileID != "F0AS7C5R1UZ" || params.MaxBytes != 1234 {
		t.Fatalf("parseFileContentResource() = %#v", params)
	}
}
