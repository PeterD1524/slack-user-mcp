package service

import (
	"context"
	"errors"
	"strings"

	"github.com/PeterD1524/slack-user-mcp/internal/normalize"
	"github.com/PeterD1524/slack-user-mcp/internal/slackclient"
)

var ErrNotHuddle = errors.New("message is not a Slack huddle thread")

type ReadHuddleParams struct {
	Channel                  string `json:"channel"`
	ThreadTS                 string `json:"thread_ts"`
	Cursor                   string `json:"cursor,omitempty"`
	Limit                    int    `json:"limit,omitempty"`
	IncludeCanvasContent     bool   `json:"include_canvas_content,omitempty"`
	IncludeTranscriptContent bool   `json:"include_transcript_content,omitempty"`
	IncludeImages            bool   `json:"include_images,omitempty"`
}

type ReadHuddleResult struct {
	Parent       *normalize.Message  `json:"parent,omitempty"`
	Replies      []normalize.Message `json:"replies,omitempty"`
	Channel      normalize.Channel   `json:"channel,omitempty"`
	NextCursor   string              `json:"next_cursor,omitempty"`
	Huddle       normalize.Huddle    `json:"huddle,omitempty"`
	Participants []normalize.User    `json:"participants,omitempty"`
	Canvas       *normalize.File     `json:"canvas,omitempty"`
	Transcript   *normalize.File     `json:"transcript,omitempty"`
	InlineImages []normalize.File    `json:"inline_images,omitempty"`
}

func (a *App) ReadHuddle(ctx context.Context, params ReadHuddleParams) (*ReadHuddleResult, error) {
	client, err := a.slackClient(ctx)
	if err != nil {
		return nil, err
	}
	workspace := workspaceURL(ctx, client)

	channelInfo, err := client.GetConversationInfo(ctx, params.Channel)
	if err != nil {
		return nil, err
	}
	channel := slackclient.NormalizeConversation(channelInfo)
	enrichChannelLinks(&channel, workspace)

	messages, nextCursor, err := client.GetConversationReplies(ctx, params.Channel, params.ThreadTS, params.Cursor, clampLimit(params.Limit, 100, 200))
	if err != nil {
		return nil, err
	}

	result := &ReadHuddleResult{
		Channel:    channel,
		NextCursor: nextCursor,
	}
	if len(messages) == 0 {
		return result, nil
	}

	root := messages[0]
	if root.Subtype != "huddle_thread" && root.Room == nil {
		return nil, ErrNotHuddle
	}

	parent := slackclient.NormalizeMessage(channel, root)
	parent.ThreadTS = firstNonEmpty(parent.ThreadTS, parent.TS)
	enrichMessageLinks(&parent, workspace)
	result.Parent = &parent

	if len(messages) > 1 {
		result.Replies = make([]normalize.Message, 0, len(messages)-1)
		for _, message := range messages[1:] {
			reply := slackclient.NormalizeMessage(channel, message)
			reply.ThreadTS = firstNonEmpty(reply.ThreadTS, params.ThreadTS)
			enrichMessageLinks(&reply, workspace)
			result.Replies = append(result.Replies, reply)
		}
	}
	if params.IncludeImages {
		result.InlineImages = collectInlineImageFiles(result.Parent, result.Replies)
	}

	summaryFileID := huddleSummaryFileID(root)
	var transcriptFileID string

	if summaryFileID != "" {
		canvas, err := a.readHuddleFile(ctx, summaryFileID, params.IncludeCanvasContent)
		if err != nil {
			return nil, err
		}
		result.Canvas = canvas
		if canvas != nil {
			transcriptFileID = strings.TrimSpace(canvas.HuddleTranscriptFileID)
		}
	}

	if transcriptFileID == "" && root.Room != nil {
		candidate := strings.TrimSpace(root.Room.TranscriptFileID)
		if candidate != "" && candidate != summaryFileID {
			transcriptFileID = candidate
		}
	}

	if transcriptFileID != "" {
		transcript, err := a.readHuddleFile(ctx, transcriptFileID, params.IncludeTranscriptContent)
		if err != nil {
			return nil, err
		}
		result.Transcript = transcript
	}

	room := slackclient.NormalizeHuddle(root.Room, summaryFileID, transcriptFileID)
	room.ChannelID = firstNonEmpty(room.ChannelID, channel.ID)
	room.ThreadTS = firstNonEmpty(room.ThreadTS, params.ThreadTS)
	room.ConversationPermalink = channel.Permalink
	if result.Parent != nil {
		room.ThreadPermalink = result.Parent.ThreadPermalink
	}

	userIDs := make([]string, 0, len(room.ParticipantUserIDs)+2)
	userIDs = append(userIDs, room.ParticipantUserIDs...)
	userIDs = append(userIDs, room.CreatedByUserID, room.RecordingUserID)
	usersByID, participants := resolveUsersByID(ctx, client, workspace, userIDs)
	room.CreatedByName = displayNameForUser(usersByID[room.CreatedByUserID], room.CreatedByUserID)
	room.RecordingUserName = displayNameForUser(usersByID[room.RecordingUserID], room.RecordingUserID)

	result.Huddle = room
	result.Participants = participants
	return result, nil
}

func (a *App) readHuddleFile(ctx context.Context, fileID string, includeContent bool) (*normalize.File, error) {
	if strings.TrimSpace(fileID) == "" {
		return nil, nil
	}
	if includeContent {
		return a.GetFileContent(ctx, GetFileParams{FileID: fileID})
	}
	return a.GetFileMetadata(ctx, GetFileParams{FileID: fileID})
}

func huddleSummaryFileID(root slackclient.SlackMessage) string {
	for _, file := range root.Files {
		if file.IsHuddleCanvas || isCanvasFile(file) {
			return strings.TrimSpace(file.ID)
		}
	}
	if root.Room != nil {
		return strings.TrimSpace(root.Room.TranscriptFileID)
	}
	return ""
}

func isCanvasFile(file slackclient.SlackFile) bool {
	return file.FileType == "quip" || file.MimeType == "application/vnd.slack-docs"
}

func resolveUsersByID(ctx context.Context, client *slackclient.Client, workspace string, userIDs []string) (map[string]normalize.User, []normalize.User) {
	seen := make(map[string]struct{})
	users := make(map[string]normalize.User)
	participants := make([]normalize.User, 0, len(userIDs))

	for _, userID := range userIDs {
		userID = strings.TrimSpace(userID)
		if userID == "" {
			continue
		}
		if _, ok := seen[userID]; ok {
			continue
		}
		seen[userID] = struct{}{}

		user, err := client.GetUserInfo(ctx, userID)
		if err != nil {
			users[userID] = normalize.User{ID: userID}
			continue
		}
		normalized := slackclient.NormalizeUser(*user)
		enrichUserLinks(&normalized, workspace)
		users[userID] = normalized
		participants = append(participants, normalized)
	}

	return users, participants
}

func displayNameForUser(user normalize.User, fallback string) string {
	return firstNonEmpty(
		strings.TrimSpace(user.DisplayName),
		strings.TrimSpace(user.RealName),
		strings.TrimSpace(user.Name),
		strings.TrimSpace(fallback),
	)
}
