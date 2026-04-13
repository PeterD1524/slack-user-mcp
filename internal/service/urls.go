package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/PeterD1524/slack-user-mcp/internal/normalize"
)

var ErrUnsupportedSlackURL = errors.New("unsupported Slack URL")

type ResolveURLParams struct {
	URL string `json:"url"`
}

type ResolveURLResult struct {
	URL          string `json:"url"`
	CanonicalURL string `json:"canonical_url,omitempty"`
	Kind         string `json:"kind,omitempty"`
	Host         string `json:"host,omitempty"`
	TeamID       string `json:"team_id,omitempty"`
	ChannelID    string `json:"channel_id,omitempty"`
	MessageTS    string `json:"message_ts,omitempty"`
	ThreadTS     string `json:"thread_ts,omitempty"`
	FileID       string `json:"file_id,omitempty"`
	UserID       string `json:"user_id,omitempty"`
}

type ReadURLParams struct {
	URL                      string `json:"url"`
	Limit                    int    `json:"limit,omitempty"`
	IncludeFileContent       bool   `json:"include_file_content,omitempty"`
	IncludeCanvasContent     bool   `json:"include_canvas_content,omitempty"`
	IncludeTranscriptContent bool   `json:"include_transcript_content,omitempty"`
	IncludeImages            bool   `json:"include_images,omitempty"`
	MaxBytes                 int64  `json:"max_bytes,omitempty"`
}

type ReadURLResult struct {
	Kind         string             `json:"kind,omitempty"`
	Resolved     ResolveURLResult   `json:"resolved"`
	Channel      *ReadChannelResult `json:"channel,omitempty"`
	Thread       *ReadThreadResult  `json:"thread,omitempty"`
	Huddle       *ReadHuddleResult  `json:"huddle,omitempty"`
	User         *normalize.User    `json:"user,omitempty"`
	File         *normalize.File    `json:"file,omitempty"`
	Canvas       *normalize.File    `json:"canvas,omitempty"`
	Transcript   *normalize.File    `json:"transcript,omitempty"`
	InlineImages []normalize.File   `json:"inline_images,omitempty"`
}

func (a *App) ResolveURL(_ context.Context, params ResolveURLParams) (*ResolveURLResult, error) {
	return parseSlackURL(params.URL)
}

func (a *App) ReadURL(ctx context.Context, params ReadURLParams) (*ReadURLResult, error) {
	resolved, err := a.ResolveURL(ctx, ResolveURLParams{URL: params.URL})
	if err != nil {
		return nil, err
	}

	switch resolved.Kind {
	case "channel":
		result, err := a.ReadChannel(ctx, ReadChannelParams{
			Channel: resolved.ChannelID,
			Limit:   clampLimit(params.Limit, 50, 200),
		})
		if err != nil {
			return nil, err
		}
		return &ReadURLResult{
			Kind:     "channel",
			Resolved: *resolved,
			Channel:  result,
		}, nil
	case "message":
		threadTS := firstNonEmpty(resolved.ThreadTS, resolved.MessageTS)
		huddle, err := a.ReadHuddle(ctx, ReadHuddleParams{
			Channel:                  resolved.ChannelID,
			ThreadTS:                 threadTS,
			Limit:                    clampLimit(params.Limit, 100, 200),
			IncludeCanvasContent:     params.IncludeCanvasContent,
			IncludeTranscriptContent: params.IncludeTranscriptContent,
			IncludeImages:            params.IncludeImages,
		})
		if err == nil {
			return &ReadURLResult{
				Kind:         "huddle",
				Resolved:     *resolved,
				Huddle:       huddle,
				InlineImages: append([]normalize.File(nil), huddle.InlineImages...),
			}, nil
		}
		if !errors.Is(err, ErrNotHuddle) {
			return nil, err
		}

		thread, err := a.ReadThread(ctx, ReadThreadParams{
			Channel:       resolved.ChannelID,
			ThreadTS:      threadTS,
			Limit:         clampLimit(params.Limit, 100, 200),
			IncludeImages: params.IncludeImages,
		})
		if err != nil {
			return nil, err
		}
		return &ReadURLResult{
			Kind:         "thread",
			Resolved:     *resolved,
			Thread:       thread,
			InlineImages: append([]normalize.File(nil), thread.InlineImages...),
		}, nil
	case "canvas":
		canvas, transcript, err := a.readURLCanvas(ctx, resolved.FileID, params)
		if err != nil {
			return nil, err
		}
		return &ReadURLResult{
			Kind:       "canvas",
			Resolved:   *resolved,
			Canvas:     canvas,
			Transcript: transcript,
		}, nil
	case "file":
		file, err := a.readURLFile(ctx, resolved.FileID, params)
		if err != nil {
			return nil, err
		}
		inlineImages := make([]normalize.File, 0, 1)
		if params.IncludeImages && file != nil && isImage(file.MimeType) {
			inlineImages = append(inlineImages, *file)
		}
		return &ReadURLResult{
			Kind:         "file",
			Resolved:     *resolved,
			File:         file,
			InlineImages: inlineImages,
		}, nil
	case "user":
		user, err := a.GetUser(ctx, GetUserParams{UserID: resolved.UserID})
		if err != nil {
			return nil, err
		}
		return &ReadURLResult{
			Kind:     "user",
			Resolved: *resolved,
			User:     user,
		}, nil
	default:
		return nil, ErrUnsupportedSlackURL
	}
}

func (a *App) readURLCanvas(ctx context.Context, fileID string, params ReadURLParams) (*normalize.File, *normalize.File, error) {
	canvas, err := a.GetFileMetadata(ctx, GetFileParams{FileID: fileID})
	if err != nil {
		return nil, nil, err
	}
	if params.IncludeCanvasContent {
		canvas, err = a.GetFileContent(ctx, GetFileParams{FileID: fileID, MaxBytes: params.MaxBytes})
		if err != nil {
			return nil, nil, err
		}
	}

	var transcript *normalize.File
	if params.IncludeTranscriptContent && strings.TrimSpace(canvas.HuddleTranscriptFileID) != "" {
		transcript, err = a.GetFileContent(ctx, GetFileParams{
			FileID:   canvas.HuddleTranscriptFileID,
			MaxBytes: params.MaxBytes,
		})
		if err != nil {
			return nil, nil, err
		}
	}

	return canvas, transcript, nil
}

func (a *App) readURLFile(ctx context.Context, fileID string, params ReadURLParams) (*normalize.File, error) {
	file, err := a.GetFileMetadata(ctx, GetFileParams{FileID: fileID})
	if err != nil {
		return nil, err
	}

	shouldReadContent := params.IncludeFileContent
	if file.IsHuddleTranscript && params.IncludeTranscriptContent {
		shouldReadContent = true
	}
	if !shouldReadContent {
		return file, nil
	}

	return a.GetFileContent(ctx, GetFileParams{
		FileID:   fileID,
		MaxBytes: params.MaxBytes,
	})
}

func parseSlackURL(raw string) (*ResolveURLResult, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("%w: empty URL", ErrUnsupportedSlackURL)
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}

	host := strings.ToLower(strings.TrimSpace(parsed.Hostname()))
	result := &ResolveURLResult{
		URL:          raw,
		CanonicalURL: canonicalParsedURL(parsed),
		Host:         host,
	}

	switch {
	case host == "app.slack.com":
		if err := parseAppSlackURL(parsed, result); err != nil {
			return nil, err
		}
		return result, nil
	case strings.HasSuffix(host, ".slack.com"):
		if err := parseWorkspaceSlackURL(parsed, result); err != nil {
			return nil, err
		}
		return result, nil
	default:
		return nil, fmt.Errorf("%w: host %q", ErrUnsupportedSlackURL, host)
	}
}

func parseWorkspaceSlackURL(parsed *url.URL, result *ResolveURLResult) error {
	segments := pathSegments(parsed.Path)
	if len(segments) == 0 {
		return ErrUnsupportedSlackURL
	}

	query := parsed.Query()
	switch segments[0] {
	case "archives":
		if len(segments) == 2 {
			result.Kind = "channel"
			result.ChannelID = strings.TrimSpace(segments[1])
			return nil
		}
		if len(segments) >= 3 {
			messageTS, err := canonicalSlackTS(segments[2])
			if err != nil {
				return err
			}
			result.Kind = "message"
			result.ChannelID = firstNonEmpty(strings.TrimSpace(query.Get("cid")), strings.TrimSpace(segments[1]))
			result.MessageTS = messageTS
			result.ThreadTS = canonicalSlackTSOrEmpty(query.Get("thread_ts"))
			return nil
		}
	case "docs":
		if len(segments) >= 3 {
			result.Kind = "canvas"
			result.TeamID = strings.TrimSpace(segments[1])
			result.FileID = strings.TrimSpace(segments[2])
			return nil
		}
	case "files":
		if len(segments) >= 3 {
			result.Kind = "file"
			result.FileID = strings.TrimSpace(segments[2])
			return nil
		}
	case "team":
		if len(segments) >= 2 {
			result.Kind = "user"
			result.UserID = strings.TrimSpace(segments[1])
			return nil
		}
	}

	return ErrUnsupportedSlackURL
}

func parseAppSlackURL(parsed *url.URL, result *ResolveURLResult) error {
	segments := pathSegments(parsed.Path)
	if len(segments) == 0 {
		return ErrUnsupportedSlackURL
	}

	if len(segments) >= 5 && segments[0] == "client" && segments[2] == "unified-files" && segments[3] == "doc" {
		result.Kind = "canvas"
		result.TeamID = strings.TrimSpace(segments[1])
		result.FileID = strings.TrimSpace(segments[4])
		return nil
	}

	if len(segments) >= 3 && segments[0] == "client" {
		result.TeamID = strings.TrimSpace(segments[1])
		channelID := strings.TrimSpace(segments[2])
		if !looksLikeChannelID(channelID) {
			return ErrUnsupportedSlackURL
		}
		if len(segments) >= 5 && segments[3] == "thread" {
			threadTS, err := canonicalSlackTS(segments[4])
			if err != nil {
				return err
			}
			result.Kind = "message"
			result.ChannelID = channelID
			result.MessageTS = threadTS
			result.ThreadTS = threadTS
			return nil
		}

		result.Kind = "channel"
		result.ChannelID = channelID
		return nil
	}

	return ErrUnsupportedSlackURL
}

func canonicalParsedURL(parsed *url.URL) string {
	if parsed == nil {
		return ""
	}
	copyURL := *parsed
	copyURL.Fragment = ""
	return copyURL.String()
}

func canonicalSlackTS(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "p")
	if raw == "" {
		return "", fmt.Errorf("%w: missing timestamp", ErrUnsupportedSlackURL)
	}
	if strings.Contains(raw, ".") {
		parts := strings.Split(raw, ".")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return "", fmt.Errorf("%w: invalid timestamp %q", ErrUnsupportedSlackURL, raw)
		}
		return raw, nil
	}
	if idx := strings.LastIndex(raw, "-"); idx >= 0 {
		raw = raw[idx+1:]
	}
	for _, r := range raw {
		if r < '0' || r > '9' {
			return "", fmt.Errorf("%w: invalid timestamp %q", ErrUnsupportedSlackURL, raw)
		}
	}
	if len(raw) <= 6 {
		return "", fmt.Errorf("%w: invalid timestamp %q", ErrUnsupportedSlackURL, raw)
	}
	return raw[:len(raw)-6] + "." + raw[len(raw)-6:], nil
}

func canonicalSlackTSOrEmpty(raw string) string {
	value, err := canonicalSlackTS(raw)
	if err != nil {
		return ""
	}
	return value
}

func looksLikeChannelID(value string) bool {
	if value == "" {
		return false
	}
	switch value[0] {
	case 'C', 'G', 'D':
		return true
	default:
		return false
	}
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
