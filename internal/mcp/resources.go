package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/PeterD1524/slack-user-mcp/internal/service"
)

const jsonMIMEType = "application/json"

func RegisterResources(server *sdkmcp.Server, app *service.App) {
	server.AddResource(&sdkmcp.Resource{
		URI:         "slack://status",
		Name:        "slack_status",
		Title:       "Slack Auth Status",
		Description: "Current auth, workspace, and write-gating status for the custom Slack MCP.",
		MIMEType:    jsonMIMEType,
	}, func(ctx context.Context, req *sdkmcp.ReadResourceRequest) (*sdkmcp.ReadResourceResult, error) {
		return marshalJSONResource(req.Params.URI, app.Status(ctx))
	})

	server.AddResourceTemplate(&sdkmcp.ResourceTemplate{
		URITemplate: "slack://channels/{channel_id}{?limit,cursor,oldest,latest}",
		Name:        "slack_channel_history",
		Title:       "Slack Channel History",
		Description: "Read Slack channel metadata and recent message history by channel ID.",
		MIMEType:    jsonMIMEType,
	}, func(ctx context.Context, req *sdkmcp.ReadResourceRequest) (*sdkmcp.ReadResourceResult, error) {
		params, err := parseReadChannelResource(req.Params.URI)
		if err != nil {
			return nil, err
		}
		result, err := app.ReadChannel(ctx, params)
		if err != nil {
			return nil, err
		}
		return marshalJSONResource(req.Params.URI, result)
	})

	server.AddResourceTemplate(&sdkmcp.ResourceTemplate{
		URITemplate: "slack://threads/{channel_id}/{thread_ts}{?limit,cursor}",
		Name:        "slack_thread",
		Title:       "Slack Thread",
		Description: "Read a Slack thread by channel ID and thread timestamp.",
		MIMEType:    jsonMIMEType,
	}, func(ctx context.Context, req *sdkmcp.ReadResourceRequest) (*sdkmcp.ReadResourceResult, error) {
		params, err := parseReadThreadResource(req.Params.URI)
		if err != nil {
			return nil, err
		}
		result, err := app.ReadThread(ctx, params)
		if err != nil {
			return nil, err
		}
		return marshalJSONResource(req.Params.URI, result)
	})

	server.AddResourceTemplate(&sdkmcp.ResourceTemplate{
		URITemplate: "slack://huddles/{channel_id}/{thread_ts}{?limit,cursor,include_canvas_content,include_transcript_content}",
		Name:        "slack_huddle",
		Title:       "Slack Huddle",
		Description: "Read a Slack huddle by channel ID and thread timestamp, with optional canvas/transcript content.",
		MIMEType:    jsonMIMEType,
	}, func(ctx context.Context, req *sdkmcp.ReadResourceRequest) (*sdkmcp.ReadResourceResult, error) {
		params, err := parseReadHuddleResource(req.Params.URI)
		if err != nil {
			return nil, err
		}
		result, err := app.ReadHuddle(ctx, params)
		if err != nil {
			return nil, err
		}
		return marshalJSONResource(req.Params.URI, result)
	})

	server.AddResourceTemplate(&sdkmcp.ResourceTemplate{
		URITemplate: "slack://users/{user_id}",
		Name:        "slack_user",
		Title:       "Slack User",
		Description: "Read a Slack user profile by user ID.",
		MIMEType:    jsonMIMEType,
	}, func(ctx context.Context, req *sdkmcp.ReadResourceRequest) (*sdkmcp.ReadResourceResult, error) {
		userID, err := parseSingleIDResource(req.Params.URI, "users")
		if err != nil {
			return nil, err
		}
		result, err := app.GetUser(ctx, service.GetUserParams{UserID: userID})
		if err != nil {
			return nil, err
		}
		return marshalJSONResource(req.Params.URI, result)
	})

	server.AddResourceTemplate(&sdkmcp.ResourceTemplate{
		URITemplate: "slack://files/{file_id}",
		Name:        "slack_file_metadata",
		Title:       "Slack File Metadata",
		Description: "Read Slack file metadata by file ID.",
		MIMEType:    jsonMIMEType,
	}, func(ctx context.Context, req *sdkmcp.ReadResourceRequest) (*sdkmcp.ReadResourceResult, error) {
		fileID, err := parseSingleIDResource(req.Params.URI, "files")
		if err != nil {
			return nil, err
		}
		result, err := app.GetFileMetadata(ctx, service.GetFileParams{FileID: fileID})
		if err != nil {
			return nil, err
		}
		return marshalJSONResource(req.Params.URI, result)
	})

	server.AddResourceTemplate(&sdkmcp.ResourceTemplate{
		URITemplate: "slack://files/{file_id}/content{?max_bytes}",
		Name:        "slack_file_content",
		Title:       "Slack File Content",
		Description: "Read Slack file content by file ID. Text-like files are returned as text, other downloadable files as base64, and huddle transcript files as rendered transcript text.",
		MIMEType:    jsonMIMEType,
	}, func(ctx context.Context, req *sdkmcp.ReadResourceRequest) (*sdkmcp.ReadResourceResult, error) {
		params, err := parseFileContentResource(req.Params.URI)
		if err != nil {
			return nil, err
		}
		result, err := app.GetFileContent(ctx, params)
		if err != nil {
			return nil, err
		}
		return marshalJSONResource(req.Params.URI, result)
	})
}

func marshalJSONResource(uri string, value any) (*sdkmcp.ReadResourceResult, error) {
	body, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, err
	}
	return &sdkmcp.ReadResourceResult{
		Contents: []*sdkmcp.ResourceContents{{
			URI:      uri,
			MIMEType: jsonMIMEType,
			Text:     string(body),
		}},
	}, nil
}

func parseReadChannelResource(rawURI string) (service.ReadChannelParams, error) {
	uri, err := url.Parse(rawURI)
	if err != nil {
		return service.ReadChannelParams{}, err
	}
	if uri.Scheme != "slack" || uri.Host != "channels" {
		return service.ReadChannelParams{}, sdkmcp.ResourceNotFoundError(rawURI)
	}

	channelID, err := singlePathSegment(uri, rawURI)
	if err != nil {
		return service.ReadChannelParams{}, err
	}

	limit, err := parseOptionalInt(uri.Query().Get("limit"))
	if err != nil {
		return service.ReadChannelParams{}, err
	}

	return service.ReadChannelParams{
		Channel: channelID,
		Limit:   limit,
		Cursor:  strings.TrimSpace(uri.Query().Get("cursor")),
		Oldest:  strings.TrimSpace(uri.Query().Get("oldest")),
		Latest:  strings.TrimSpace(uri.Query().Get("latest")),
	}, nil
}

func parseReadThreadResource(rawURI string) (service.ReadThreadParams, error) {
	uri, err := url.Parse(rawURI)
	if err != nil {
		return service.ReadThreadParams{}, err
	}
	if uri.Scheme != "slack" || uri.Host != "threads" {
		return service.ReadThreadParams{}, sdkmcp.ResourceNotFoundError(rawURI)
	}

	segments := pathSegments(uri.Path)
	if len(segments) != 2 {
		return service.ReadThreadParams{}, sdkmcp.ResourceNotFoundError(rawURI)
	}

	limit, err := parseOptionalInt(uri.Query().Get("limit"))
	if err != nil {
		return service.ReadThreadParams{}, err
	}

	return service.ReadThreadParams{
		Channel:  segments[0],
		ThreadTS: segments[1],
		Cursor:   strings.TrimSpace(uri.Query().Get("cursor")),
		Limit:    limit,
	}, nil
}

func parseReadHuddleResource(rawURI string) (service.ReadHuddleParams, error) {
	uri, err := url.Parse(rawURI)
	if err != nil {
		return service.ReadHuddleParams{}, err
	}
	if uri.Scheme != "slack" || uri.Host != "huddles" {
		return service.ReadHuddleParams{}, sdkmcp.ResourceNotFoundError(rawURI)
	}

	segments := pathSegments(uri.Path)
	if len(segments) != 2 {
		return service.ReadHuddleParams{}, sdkmcp.ResourceNotFoundError(rawURI)
	}

	limit, err := parseOptionalInt(uri.Query().Get("limit"))
	if err != nil {
		return service.ReadHuddleParams{}, err
	}
	includeCanvasContent, err := parseOptionalBool(uri.Query().Get("include_canvas_content"))
	if err != nil {
		return service.ReadHuddleParams{}, err
	}
	includeTranscriptContent, err := parseOptionalBool(uri.Query().Get("include_transcript_content"))
	if err != nil {
		return service.ReadHuddleParams{}, err
	}

	return service.ReadHuddleParams{
		Channel:                  segments[0],
		ThreadTS:                 segments[1],
		Cursor:                   strings.TrimSpace(uri.Query().Get("cursor")),
		Limit:                    limit,
		IncludeCanvasContent:     includeCanvasContent,
		IncludeTranscriptContent: includeTranscriptContent,
	}, nil
}

func parseSingleIDResource(rawURI, host string) (string, error) {
	uri, err := url.Parse(rawURI)
	if err != nil {
		return "", err
	}
	if uri.Scheme != "slack" || uri.Host != host {
		return "", sdkmcp.ResourceNotFoundError(rawURI)
	}
	return singlePathSegment(uri, rawURI)
}

func parseFileContentResource(rawURI string) (service.GetFileParams, error) {
	uri, err := url.Parse(rawURI)
	if err != nil {
		return service.GetFileParams{}, err
	}
	if uri.Scheme != "slack" || uri.Host != "files" {
		return service.GetFileParams{}, sdkmcp.ResourceNotFoundError(rawURI)
	}

	segments := pathSegments(uri.Path)
	if len(segments) != 2 || segments[1] != "content" {
		return service.GetFileParams{}, sdkmcp.ResourceNotFoundError(rawURI)
	}

	maxBytes, err := parseOptionalInt64(uri.Query().Get("max_bytes"))
	if err != nil {
		return service.GetFileParams{}, err
	}

	return service.GetFileParams{
		FileID:   segments[0],
		MaxBytes: maxBytes,
	}, nil
}

func singlePathSegment(uri *url.URL, rawURI string) (string, error) {
	segments := pathSegments(uri.Path)
	if len(segments) != 1 {
		return "", sdkmcp.ResourceNotFoundError(rawURI)
	}
	return segments[0], nil
}

func pathSegments(path string) []string {
	path = strings.Trim(path, "/")
	if path == "" {
		return nil
	}
	parts := strings.Split(path, "/")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func parseOptionalInt(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid integer %q", raw)
	}
	return value, nil
}

func parseOptionalInt64(raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid int64 %q", raw)
	}
	return value, nil
}

func parseOptionalBool(raw string) (bool, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return false, nil
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("invalid bool %q", raw)
	}
	return value, nil
}
