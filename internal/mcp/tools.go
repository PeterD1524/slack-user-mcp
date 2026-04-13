package mcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/PeterD1524/slack-user-mcp/internal/normalize"
	"github.com/PeterD1524/slack-user-mcp/internal/service"
)

type healthInput struct{}

type searchMessagesOutput struct {
	Messages []normalize.Message `json:"messages,omitempty"`
}

type searchChannelsOutput struct {
	Channels []normalize.Channel `json:"channels,omitempty"`
}

type searchUsersOutput struct {
	Users []normalize.User `json:"users,omitempty"`
}

func RegisterTools(server *sdkmcp.Server, app *service.App) {
	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_health",
		Description: "Report auth/bootstrap status for the custom Slack MCP, including live auth.test details when a token is present.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, _ healthInput) (*sdkmcp.CallToolResult, service.Status, error) {
		return nil, app.Status(ctx), nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_resolve_url",
		Description: "Parse a Slack URL into stable identifiers such as channel ID, thread timestamp, file ID, or user ID.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.ResolveURLParams) (*sdkmcp.CallToolResult, service.ResolveURLResult, error) {
		result, err := app.ResolveURL(ctx, params)
		if err != nil {
			return nil, service.ResolveURLResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_read_url",
		Description: "Read a Slack URL directly. Archives links route to threads/huddles, docs links to canvases, files links to files, and team links to user profiles. Set include_images=true to inline Slack-hosted image attachments as native MCP image content.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.ReadURLParams) (*sdkmcp.CallToolResult, service.ReadURLResult, error) {
		result, err := app.ReadURL(ctx, params)
		if err != nil {
			return nil, service.ReadURLResult{}, err
		}
		callResult, inlined := inlineImageToolResult(ctx, app, params.IncludeImages, params.MaxBytes, result.InlineImages)
		if len(inlined) > 0 {
			result.InlineImages = inlined
			if result.Thread != nil {
				result.Thread.InlineImages = append([]normalize.File(nil), inlined...)
			}
			if result.Huddle != nil {
				result.Huddle.InlineImages = append([]normalize.File(nil), inlined...)
			}
		}
		return callResult, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_reply_url",
		Description: "Reply to a Slack message or thread from its permalink. The permalink may point to a thread root or a reply inside the thread. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.ReplyURLParams) (*sdkmcp.CallToolResult, service.ReplyURLResult, error) {
		result, err := app.ReplyURL(ctx, params)
		if err != nil {
			return nil, service.ReplyURLResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_react_url",
		Description: "Add an emoji reaction to a Slack message from its permalink. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.ReactURLParams) (*sdkmcp.CallToolResult, service.ReactURLResult, error) {
		result, err := app.ReactURL(ctx, params)
		if err != nil {
			return nil, service.ReactURLResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_edit_url",
		Description: "Edit a Slack message from its permalink. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.EditURLParams) (*sdkmcp.CallToolResult, service.EditURLResult, error) {
		result, err := app.EditURL(ctx, params)
		if err != nil {
			return nil, service.EditURLResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_delete_url",
		Description: "Delete a Slack message from its permalink. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.DeleteURLParams) (*sdkmcp.CallToolResult, service.DeleteURLResult, error) {
		result, err := app.DeleteURL(ctx, params)
		if err != nil {
			return nil, service.DeleteURLResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_search_messages",
		Description: "Search messages across accessible conversations using Slack Real-time Search with user-token visibility and optional channel scoping.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.SearchMessagesParams) (*sdkmcp.CallToolResult, searchMessagesOutput, error) {
		messages, err := app.SearchMessages(ctx, params)
		if err != nil {
			return nil, searchMessagesOutput{}, err
		}
		return nil, searchMessagesOutput{Messages: messages}, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_search_channels",
		Description: "Search channels by name, topic, or purpose. Uses Slack Real-time Search when a query is provided and falls back to accessible conversation listing when it is not.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.SearchChannelsParams) (*sdkmcp.CallToolResult, searchChannelsOutput, error) {
		channels, err := app.SearchChannels(ctx, params)
		if err != nil {
			return nil, searchChannelsOutput{}, err
		}
		return nil, searchChannelsOutput{Channels: channels}, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_search_users",
		Description: "Search users by name or email. Uses Slack Real-time Search when a query is provided and falls back to user listing when it is not.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.SearchUsersParams) (*sdkmcp.CallToolResult, searchUsersOutput, error) {
		users, err := app.SearchUsers(ctx, params)
		if err != nil {
			return nil, searchUsersOutput{}, err
		}
		return nil, searchUsersOutput{Users: users}, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_read_channel",
		Description: "Read channel history with conversations.history and conversations.info, including shared-channel metadata and cursor pagination.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.ReadChannelParams) (*sdkmcp.CallToolResult, service.ReadChannelResult, error) {
		result, err := app.ReadChannel(ctx, params)
		if err != nil {
			return nil, service.ReadChannelResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_read_thread",
		Description: "Read a full Slack thread using conversations.replies and conversations.info. Set include_images=true to inline Slack-hosted image attachments as native MCP image content.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.ReadThreadParams) (*sdkmcp.CallToolResult, service.ReadThreadResult, error) {
		result, err := app.ReadThread(ctx, params)
		if err != nil {
			return nil, service.ReadThreadResult{}, err
		}
		callResult, inlined := inlineImageToolResult(ctx, app, params.IncludeImages, 0, result.InlineImages)
		if len(inlined) > 0 {
			result.InlineImages = inlined
		}
		return callResult, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_read_huddle",
		Description: "Read a Slack huddle thread, including room metadata, participant identities, linked huddle canvas, and optional transcript/canvas content. Set include_images=true to inline Slack-hosted image attachments as native MCP image content.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.ReadHuddleParams) (*sdkmcp.CallToolResult, service.ReadHuddleResult, error) {
		result, err := app.ReadHuddle(ctx, params)
		if err != nil {
			return nil, service.ReadHuddleResult{}, err
		}
		callResult, inlined := inlineImageToolResult(ctx, app, params.IncludeImages, 0, result.InlineImages)
		if len(inlined) > 0 {
			result.InlineImages = inlined
		}
		return callResult, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_send_message",
		Description: "Send a top-level Slack message with chat.postMessage. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.SendMessageParams) (*sdkmcp.CallToolResult, service.SendResult, error) {
		result, err := app.SendMessage(ctx, params)
		if err != nil {
			return nil, service.SendResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_reply_in_thread",
		Description: "Reply in a Slack thread, including Slack Connect channels when permitted by the user token and workspace policy. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.ReplyInThreadParams) (*sdkmcp.CallToolResult, service.SendResult, error) {
		result, err := app.ReplyInThread(ctx, params)
		if err != nil {
			return nil, service.SendResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_update_message",
		Description: "Edit an existing Slack message with chat.update. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.UpdateMessageParams) (*sdkmcp.CallToolResult, service.UpdateMessageResult, error) {
		result, err := app.UpdateMessage(ctx, params)
		if err != nil {
			return nil, service.UpdateMessageResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_delete_message",
		Description: "Delete an existing Slack message with chat.delete. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.DeleteMessageParams) (*sdkmcp.CallToolResult, service.DeleteMessageResult, error) {
		result, err := app.DeleteMessage(ctx, params)
		if err != nil {
			return nil, service.DeleteMessageResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_add_reaction",
		Description: "Add an emoji reaction to a Slack message with reactions.add. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.ReactionParams) (*sdkmcp.CallToolResult, service.ReactionResult, error) {
		result, err := app.AddReaction(ctx, params)
		if err != nil {
			return nil, service.ReactionResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_remove_reaction",
		Description: "Remove an emoji reaction from a Slack message with reactions.remove. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.ReactionParams) (*sdkmcp.CallToolResult, service.ReactionResult, error) {
		result, err := app.RemoveReaction(ctx, params)
		if err != nil {
			return nil, service.ReactionResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_open_conversation",
		Description: "Open or resume a direct message or MPIM with conversations.open. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.OpenConversationParams) (*sdkmcp.CallToolResult, service.ConversationResult, error) {
		result, err := app.OpenConversation(ctx, params)
		if err != nil {
			return nil, service.ConversationResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_join_conversation",
		Description: "Join a Slack conversation with conversations.join. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.JoinConversationParams) (*sdkmcp.CallToolResult, service.ConversationResult, error) {
		result, err := app.JoinConversation(ctx, params)
		if err != nil {
			return nil, service.ConversationResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_leave_conversation",
		Description: "Leave a Slack conversation with conversations.leave. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.LeaveConversationParams) (*sdkmcp.CallToolResult, service.LeaveConversationResult, error) {
		result, err := app.LeaveConversation(ctx, params)
		if err != nil {
			return nil, service.LeaveConversationResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_create_conversation",
		Description: "Create a public or private Slack channel with conversations.create. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.CreateConversationParams) (*sdkmcp.CallToolResult, service.ConversationResult, error) {
		result, err := app.CreateConversation(ctx, params)
		if err != nil {
			return nil, service.ConversationResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_invite_to_conversation",
		Description: "Invite users to a Slack conversation with conversations.invite. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.InviteToConversationParams) (*sdkmcp.CallToolResult, service.ConversationResult, error) {
		result, err := app.InviteToConversation(ctx, params)
		if err != nil {
			return nil, service.ConversationResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_schedule_message",
		Description: "Schedule a Slack message with chat.scheduleMessage. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.ScheduleMessageParams) (*sdkmcp.CallToolResult, service.ScheduleMessageResult, error) {
		result, err := app.ScheduleMessage(ctx, params)
		if err != nil {
			return nil, service.ScheduleMessageResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_delete_scheduled_message",
		Description: "Delete a scheduled Slack message with chat.deleteScheduledMessage. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.DeleteScheduledMessageParams) (*sdkmcp.CallToolResult, service.DeleteScheduledMessageResult, error) {
		result, err := app.DeleteScheduledMessage(ctx, params)
		if err != nil {
			return nil, service.DeleteScheduledMessageResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_set_profile_status",
		Description: "Set the authenticated user's custom Slack status with users.profile.set. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.SetProfileStatusParams) (*sdkmcp.CallToolResult, service.SetProfileStatusResult, error) {
		result, err := app.SetProfileStatus(ctx, params)
		if err != nil {
			return nil, service.SetProfileStatusResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_list_files",
		Description: "List accessible Slack files with files.list, including Slack-hosted files and their download capability metadata.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.ListFilesParams) (*sdkmcp.CallToolResult, service.ListFilesResult, error) {
		result, err := app.ListFiles(ctx, params)
		if err != nil {
			return nil, service.ListFilesResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_get_file_metadata",
		Description: "Fetch Slack file metadata with files.info, including MIME type, permalink, preview text, and huddle transcript metadata when available.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.GetFileParams) (*sdkmcp.CallToolResult, normalize.File, error) {
		result, err := app.GetFileMetadata(ctx, params)
		if err != nil {
			return nil, normalize.File{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_upload_file",
		Description: "Upload and optionally share a Slack file using the external upload flow, with support for local paths or inline content. Supports confirm and dry_run write-policy controls.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.UploadFileParams) (*sdkmcp.CallToolResult, service.UploadFileResult, error) {
		result, err := app.UploadFile(ctx, params)
		if err != nil {
			return nil, service.UploadFileResult{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_get_file_content",
		Description: "Read Slack file content. Text-like files are returned as text, other downloadable files as base64, and huddle transcript files as rendered transcript text from files.info include_transcription.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.GetFileParams) (*sdkmcp.CallToolResult, normalize.File, error) {
		result, err := app.GetFileContent(ctx, params)
		if err != nil {
			return nil, normalize.File{}, err
		}
		return nil, *result, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "slack_get_image_content",
		Description: "Download a Slack-hosted image and return native MCP image content plus structured file metadata.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, params service.GetFileParams) (*sdkmcp.CallToolResult, service.ImageContentResult, error) {
		result, err := app.GetImageContent(ctx, params)
		if err != nil {
			return nil, service.ImageContentResult{}, err
		}
		return &sdkmcp.CallToolResult{
			Content: []sdkmcp.Content{
				&sdkmcp.ImageContent{
					MIMEType: result.ContentType,
					Data:     result.Data,
				},
			},
		}, *result, nil
	})
}

const defaultInlineImageMaxBytes int64 = 5 << 20

func inlineImageToolResult(ctx context.Context, app *service.App, includeImages bool, maxBytes int64, files []normalize.File) (*sdkmcp.CallToolResult, []normalize.File) {
	if !includeImages || len(files) == 0 {
		return nil, nil
	}

	if maxBytes <= 0 {
		maxBytes = defaultInlineImageMaxBytes
	}

	contents := make([]sdkmcp.Content, 0, len(files)+1)
	inlined := make([]normalize.File, 0, len(files))
	seen := make(map[string]struct{})

	for _, file := range files {
		if !isInlineImageMIME(file.MimeType) {
			continue
		}
		key := firstNonEmpty(file.ID, file.Permalink, file.Name, file.Title)
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}

		image, err := app.GetImageContent(ctx, service.GetFileParams{
			FileID:   file.ID,
			MaxBytes: maxBytes,
		})
		if err != nil {
			continue
		}

		inlined = append(inlined, image.File)
		contents = append(contents, &sdkmcp.ImageContent{
			MIMEType: image.ContentType,
			Data:     image.Data,
		})
	}

	if len(contents) == 0 {
		return nil, nil
	}

	summary := &sdkmcp.TextContent{
		Text: fmt.Sprintf("Inlined %d Slack image attachment(s) for direct inspection.", len(inlined)),
	}
	contents = append([]sdkmcp.Content{summary}, contents...)

	return &sdkmcp.CallToolResult{
		Content: contents,
	}, inlined
}

func isInlineImageMIME(mimeType string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(mimeType)), "image/")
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
