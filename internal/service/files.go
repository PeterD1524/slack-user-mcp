package service

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/PeterD1524/slack-user-mcp/internal/normalize"
	"github.com/PeterD1524/slack-user-mcp/internal/slackclient"
)

const (
	defaultTextMaxBytes   = 2 << 20
	defaultBinaryMaxBytes = 10 << 20
)

var (
	ErrFileNotDownloadable = errors.New("Slack file is not directly downloadable with the current metadata")
	ErrFileNotImage        = errors.New("Slack file is not an image")
	ErrImageTooLarge       = errors.New("image exceeds max_bytes; increase max_bytes to download the full image")
	ErrUploadInputMissing  = errors.New("provide path, content_text, or content_base64 for upload")
	ErrUploadInputConflict = errors.New("provide only one upload input source: path, content_text, or content_base64")
)

type ListFilesParams struct {
	Channel string   `json:"channel,omitempty"`
	User    string   `json:"user,omitempty"`
	Types   []string `json:"types,omitempty"`
	TSFrom  string   `json:"ts_from,omitempty"`
	TSTo    string   `json:"ts_to,omitempty"`
	Page    int      `json:"page,omitempty"`
	Count   int      `json:"count,omitempty"`
}

type GetFileParams struct {
	FileID   string `json:"file_id"`
	MaxBytes int64  `json:"max_bytes,omitempty"`
}

type UploadFileParams struct {
	Path           string `json:"path,omitempty"`
	Filename       string `json:"filename,omitempty"`
	Title          string `json:"title,omitempty"`
	Channel        string `json:"channel,omitempty"`
	ThreadTS       string `json:"thread_ts,omitempty"`
	InitialComment string `json:"initial_comment,omitempty"`
	AltText        string `json:"alt_text,omitempty"`
	SnippetType    string `json:"snippet_type,omitempty"`
	ContentText    string `json:"content_text,omitempty"`
	ContentBase64  string `json:"content_base64,omitempty"`
	WriteOptions
}

type UploadFileResult struct {
	File        normalize.File  `json:"file"`
	WritePolicy WritePolicyInfo `json:"write_policy,omitempty"`
}

type FilePaging struct {
	Count int `json:"count,omitempty"`
	Page  int `json:"page,omitempty"`
	Pages int `json:"pages,omitempty"`
	Total int `json:"total,omitempty"`
}

type ListFilesResult struct {
	Files  []normalize.File `json:"files,omitempty"`
	Paging FilePaging       `json:"paging,omitempty"`
}

type ImageContentResult struct {
	normalize.File
	Data []byte `json:"-"`
}

func (a *App) ListFiles(ctx context.Context, params ListFilesParams) (*ListFilesResult, error) {
	client, err := a.slackClient(ctx)
	if err != nil {
		return nil, err
	}

	files, paging, err := client.ListFiles(ctx, slackclient.ListFilesParams{
		Channel: params.Channel,
		User:    params.User,
		Types:   append([]string(nil), params.Types...),
		TSFrom:  params.TSFrom,
		TSTo:    params.TSTo,
		Page:    params.Page,
		Count:   params.Count,
	})
	if err != nil {
		return nil, err
	}

	result := &ListFilesResult{
		Files: make([]normalize.File, 0, len(files)),
		Paging: FilePaging{
			Count: paging.Count,
			Page:  paging.Page,
			Pages: paging.Pages,
			Total: paging.Total,
		},
	}
	for _, file := range files {
		result.Files = append(result.Files, slackclient.NormalizeFile(file))
	}
	return result, nil
}

func (a *App) GetFileMetadata(ctx context.Context, params GetFileParams) (*normalize.File, error) {
	file, _, err := a.fileMetadata(ctx, params.FileID, true)
	if err != nil {
		return nil, err
	}
	normalized := slackclient.NormalizeFile(*file)
	return &normalized, nil
}

func (a *App) GetFileContent(ctx context.Context, params GetFileParams) (*normalize.File, error) {
	file, client, err := a.fileMetadata(ctx, params.FileID, true)
	if err != nil {
		return nil, err
	}
	if isHuddleTranscript(file) && file.HuddleTranscription != nil {
		return a.huddleTranscriptContent(ctx, client, file)
	}

	maxBytes := params.MaxBytes
	if maxBytes <= 0 {
		maxBytes = defaultMaxBytes(file)
	}

	body, contentType, truncated, err := a.downloadSlackFile(ctx, client, file, maxBytes)
	if err != nil {
		return nil, err
	}

	normalized := slackclient.NormalizeFile(*file)
	normalized.ContentType = resolvedContentType(contentType, file.MimeType)
	normalized.Truncated = truncated

	if isTextLike(normalized.ContentType, file.FileType) && utf8.Valid(body) {
		normalized.Encoding = "text"
		normalized.Content = string(body)
		return &normalized, nil
	}

	normalized.Encoding = "base64"
	normalized.Content = base64.StdEncoding.EncodeToString(body)
	return &normalized, nil
}

func (a *App) GetImageContent(ctx context.Context, params GetFileParams) (*ImageContentResult, error) {
	file, client, err := a.fileMetadata(ctx, params.FileID, false)
	if err != nil {
		return nil, err
	}
	if !isImage(file.MimeType) {
		return nil, ErrFileNotImage
	}

	maxBytes := params.MaxBytes
	if maxBytes <= 0 {
		maxBytes = defaultBinaryMaxBytes
	}

	body, contentType, truncated, err := a.downloadSlackFile(ctx, client, file, maxBytes)
	if err != nil {
		return nil, err
	}
	if truncated {
		return nil, ErrImageTooLarge
	}

	normalized := slackclient.NormalizeFile(*file)
	normalized.ContentType = resolvedContentType(contentType, file.MimeType)
	if !isImage(normalized.ContentType) {
		return nil, ErrFileNotImage
	}

	return &ImageContentResult{
		File: normalized,
		Data: body,
	}, nil
}

func (a *App) UploadFile(ctx context.Context, params UploadFileParams) (*UploadFileResult, error) {
	policy, client, err := a.uploadClient(ctx, params.Channel, params.WriteOptions)
	if err != nil {
		return nil, err
	}
	if params.DryRun {
		filename, title, err := resolveUploadPreview(params)
		if err != nil {
			return nil, err
		}
		return &UploadFileResult{
			File: normalize.File{
				Name:  filename,
				Title: title,
			},
			WritePolicy: policy,
		}, nil
	}

	filename, title, body, err := resolveUpload(params)
	if err != nil {
		return nil, err
	}

	uploadURL, fileID, err := client.GetUploadURLExternal(ctx, slackclient.GetUploadURLExternalParams{
		Filename:    filename,
		Length:      int64(len(body)),
		AltText:     strings.TrimSpace(params.AltText),
		SnippetType: strings.TrimSpace(params.SnippetType),
	})
	if err != nil {
		return nil, err
	}
	if err := client.UploadExternalFile(ctx, uploadURL, filename, body); err != nil {
		return nil, err
	}

	file, err := client.CompleteUploadExternal(ctx, slackclient.CompleteUploadExternalParams{
		Files: []slackclient.CompleteUploadExternalFile{{
			ID:    fileID,
			Title: title,
		}},
		ChannelID:      strings.TrimSpace(params.Channel),
		ThreadTS:       strings.TrimSpace(params.ThreadTS),
		InitialComment: params.InitialComment,
	})
	if err != nil {
		return nil, err
	}

	return &UploadFileResult{
		File:        slackclient.NormalizeFile(*file),
		WritePolicy: policy,
	}, nil
}

func (a *App) fileMetadata(ctx context.Context, fileID string, includeTranscript bool) (*slackclient.SlackFile, *slackclient.Client, error) {
	client, err := a.slackClient(ctx)
	if err != nil {
		return nil, nil, err
	}

	file, err := client.GetFileInfo(ctx, fileID)
	if err != nil {
		return nil, nil, err
	}
	if includeTranscript && isHuddleTranscript(file) {
		file, err = client.GetFileInfoWithOptions(ctx, slackclient.GetFileInfoParams{
			FileID:               fileID,
			IncludeTranscription: true,
		})
		if err != nil {
			return nil, nil, err
		}
	}
	return file, client, nil
}

func (a *App) downloadSlackFile(ctx context.Context, client *slackclient.Client, file *slackclient.SlackFile, maxBytes int64) ([]byte, string, bool, error) {
	downloadURL := firstNonEmpty(file.URLPrivateDownload, file.URLPrivate)
	if downloadURL == "" {
		return nil, "", false, ErrFileNotDownloadable
	}
	return client.Download(ctx, downloadURL, maxBytes)
}

func defaultMaxBytes(file *slackclient.SlackFile) int64 {
	if isTextLike(file.MimeType, file.FileType) {
		return defaultTextMaxBytes
	}
	return defaultBinaryMaxBytes
}

func isHuddleTranscript(file *slackclient.SlackFile) bool {
	if file == nil {
		return false
	}
	return file.FileType == "huddle_transcript" || file.MimeType == "application/vnd.slack-huddle-transcript"
}

func (a *App) huddleTranscriptContent(ctx context.Context, client *slackclient.Client, file *slackclient.SlackFile) (*normalize.File, error) {
	normalized := slackclient.NormalizeFile(*file)
	normalized.ContentType = "text/plain; charset=utf-8"
	normalized.Encoding = "text"
	normalized.Content = renderHuddleTranscript(ctx, client, file.HuddleTranscription)
	return &normalized, nil
}

func renderHuddleTranscript(ctx context.Context, client *slackclient.Client, transcript *slackclient.SlackHuddleTranscription) string {
	if transcript == nil || len(transcript.Lines) == 0 {
		return ""
	}

	speakerNames := resolveTranscriptSpeakerNames(ctx, client, transcript.Lines)
	lines := make([]string, 0, len(transcript.Lines))
	for _, line := range transcript.Lines {
		speaker := strings.TrimSpace(speakerNames[line.UserID])
		if speaker == "" {
			speaker = strings.TrimSpace(line.UserID)
		}
		if speaker != "" && !strings.HasPrefix(speaker, "@") {
			speaker = "@" + speaker
		}

		offset := formatTranscriptOffset(line.StartTimeMS)
		text := strings.TrimSpace(line.Contents)

		switch {
		case speaker != "" && offset != "" && text != "":
			lines = append(lines, fmt.Sprintf("%s [%s]: %s", speaker, offset, text))
		case speaker != "" && text != "":
			lines = append(lines, fmt.Sprintf("%s: %s", speaker, text))
		case text != "":
			lines = append(lines, text)
		}
	}

	return strings.Join(lines, "\n")
}

func resolveTranscriptSpeakerNames(ctx context.Context, client *slackclient.Client, lines []slackclient.SlackHuddleTranscriptLine) map[string]string {
	names := make(map[string]string)
	if client == nil {
		return names
	}

	for _, line := range lines {
		userID := strings.TrimSpace(line.UserID)
		if userID == "" {
			continue
		}
		if _, ok := names[userID]; ok {
			continue
		}

		user, err := client.GetUserInfo(ctx, userID)
		if err != nil {
			names[userID] = userID
			continue
		}

		normalized := slackclient.NormalizeUser(*user)
		names[userID] = firstNonEmpty(
			strings.TrimSpace(normalized.DisplayName),
			strings.TrimSpace(normalized.RealName),
			strings.TrimSpace(normalized.Name),
			userID,
		)
	}

	return names
}

func formatTranscriptOffset(startTimeMS int64) string {
	if startTimeMS < 0 {
		startTimeMS = 0
	}

	totalSeconds := startTimeMS / 1000
	hours := totalSeconds / 3600
	minutes := (totalSeconds % 3600) / 60
	seconds := totalSeconds % 60

	if hours > 0 {
		return fmt.Sprintf("%d:%02d:%02d", hours, minutes, seconds)
	}
	return fmt.Sprintf("%d:%02d", minutes, seconds)
}

func resolvedContentType(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if idx := strings.Index(value, ";"); idx >= 0 {
			value = value[:idx]
		}
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return "application/octet-stream"
}

func isImage(contentType string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(contentType)), "image/")
}

func isTextLike(contentType, fileType string) bool {
	contentType = strings.ToLower(strings.TrimSpace(contentType))
	fileType = strings.ToLower(strings.TrimSpace(fileType))

	if strings.HasPrefix(contentType, "text/") {
		return true
	}

	switch contentType {
	case "application/json", "application/xml", "application/yaml", "application/x-yaml",
		"application/javascript", "application/x-javascript", "application/typescript",
		"application/sql", "application/x-sh", "application/x-httpd-php":
		return true
	}

	switch fileType {
	case "txt", "text", "md", "markdown", "csv", "tsv", "json", "xml", "yaml", "yml",
		"js", "jsx", "ts", "tsx", "go", "rs", "py", "rb", "java", "kt", "swift",
		"php", "html", "css", "scss", "sql", "sh", "bash", "zsh", "c", "cc", "cpp",
		"h", "hpp", "cs", "dart":
		return true
	}

	return false
}

func (a *App) uploadClient(ctx context.Context, channelID string, options WriteOptions) (WritePolicyInfo, *slackclient.Client, error) {
	if strings.TrimSpace(channelID) == "" {
		return a.prepareWriteClient(ctx, "", options)
	}
	return a.prepareWriteClient(ctx, channelID, options)
}

func resolveUpload(params UploadFileParams) (string, string, []byte, error) {
	provided := 0
	if strings.TrimSpace(params.Path) != "" {
		provided++
	}
	if params.ContentText != "" {
		provided++
	}
	if strings.TrimSpace(params.ContentBase64) != "" {
		provided++
	}
	switch {
	case provided == 0:
		return "", "", nil, ErrUploadInputMissing
	case provided > 1:
		return "", "", nil, ErrUploadInputConflict
	}

	filename := strings.TrimSpace(params.Filename)
	title := strings.TrimSpace(params.Title)

	switch {
	case strings.TrimSpace(params.Path) != "":
		path := strings.TrimSpace(params.Path)
		body, err := os.ReadFile(path)
		if err != nil {
			return "", "", nil, err
		}
		if filename == "" {
			filename = filepath.Base(path)
		}
		if title == "" {
			title = filename
		}
		return filename, title, body, nil
	case params.ContentText != "":
		if filename == "" {
			filename = "upload.txt"
		}
		if title == "" {
			title = filename
		}
		return filename, title, []byte(params.ContentText), nil
	default:
		body, err := base64.StdEncoding.DecodeString(strings.TrimSpace(params.ContentBase64))
		if err != nil {
			return "", "", nil, fmt.Errorf("invalid content_base64: %w", err)
		}
		if filename == "" {
			filename = "upload.bin"
		}
		if title == "" {
			title = filename
		}
		return filename, title, body, nil
	}
}

func resolveUploadPreview(params UploadFileParams) (string, string, error) {
	provided := 0
	if strings.TrimSpace(params.Path) != "" {
		provided++
	}
	if params.ContentText != "" {
		provided++
	}
	if strings.TrimSpace(params.ContentBase64) != "" {
		provided++
	}
	switch {
	case provided == 0:
		return "", "", ErrUploadInputMissing
	case provided > 1:
		return "", "", ErrUploadInputConflict
	}

	filename := strings.TrimSpace(params.Filename)
	title := strings.TrimSpace(params.Title)

	switch {
	case strings.TrimSpace(params.Path) != "":
		if filename == "" {
			filename = filepath.Base(strings.TrimSpace(params.Path))
		}
	case params.ContentText != "":
		if filename == "" {
			filename = "upload.txt"
		}
	default:
		if filename == "" {
			filename = "upload.bin"
		}
	}

	if title == "" {
		title = filename
	}
	return filename, title, nil
}
