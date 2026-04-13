package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/PeterD1524/slack-user-mcp/internal/auth"
	"github.com/PeterD1524/slack-user-mcp/internal/config"
	"github.com/PeterD1524/slack-user-mcp/internal/service"
	"github.com/PeterD1524/slack-user-mcp/internal/slackclient"
	"github.com/PeterD1524/slack-user-mcp/internal/version"

	"golang.org/x/term"
)

func main() {
	command := "doctor"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	switch command {
	case "doctor":
		runDoctor()
	case "add-reaction":
		runAddReaction()
	case "auth-url":
		runAuthURL()
	case "create-conversation":
		runCreateConversation()
	case "delete-url":
		runDeleteURL()
	case "delete-message":
		runDeleteMessage()
	case "delete-scheduled-message":
		runDeleteScheduledMessage()
	case "file-content":
		runFileContent()
	case "file-meta":
		runFileMeta()
	case "invite-conversation":
		runInviteConversation()
	case "image-info":
		runImageInfo()
	case "import-token":
		runImportToken()
	case "join-conversation":
		runJoinConversation()
	case "leave-conversation":
		runLeaveConversation()
	case "login":
		runLogin()
	case "open-conversation":
		runOpenConversation()
	case "ready":
		runReady()
	case "read-channel":
		runReadChannel()
	case "read-huddle":
		runReadHuddle()
	case "read-thread":
		runReadThread()
	case "read-url":
		runReadURL()
	case "react-url":
		runReactURL()
	case "remove-reaction":
		runRemoveReaction()
	case "reply-url":
		runReplyURL()
	case "resolve-url":
		runResolveURL()
	case "schedule-message":
		runScheduleMessage()
	case "search-channels":
		runSearchChannels()
	case "search-messages":
		runSearchMessages()
	case "search-users":
		runSearchUsers()
	case "set-status":
		runSetStatus()
	case "reply-thread":
		runReplyThread()
	case "edit-url":
		runEditURL()
	case "update-message":
		runUpdateMessage()
	case "upload-file":
		runUploadFile()
	case "version":
		fmt.Println(version.String())
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", command)
		fmt.Fprintln(os.Stderr, "usage: slackctl [add-reaction|auth-url|create-conversation|delete-message|delete-scheduled-message|delete-url|doctor|edit-url|file-content|file-meta|image-info|import-token|invite-conversation|join-conversation|leave-conversation|login|open-conversation|read-channel|read-huddle|read-thread|read-url|react-url|ready|remove-reaction|reply-thread|reply-url|resolve-url|schedule-message|search-channels|search-messages|search-users|set-status|update-message|upload-file|version]")
		os.Exit(1)
	}
}

func runDoctor() {
	app := newApp()

	mustPrintJSON("failed to encode status", app.Status(context.Background()))
}

func runReady() {
	app := newApp()
	status := app.Status(context.Background())
	mustPrintJSON("failed to encode status", status)
	if !status.Ready {
		os.Exit(1)
	}
}

func runReadThread() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: slackctl read-thread <channel_id> <thread_ts> [include_images]")
		os.Exit(1)
	}

	includeImages := false
	if len(os.Args) > 4 && strings.TrimSpace(os.Args[4]) != "" {
		value, err := strconv.ParseBool(strings.TrimSpace(os.Args[4]))
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid include_images: %v\n", err)
			os.Exit(1)
		}
		includeImages = value
	}

	app := newApp()
	result, err := app.ReadThread(context.Background(), service.ReadThreadParams{
		Channel:       strings.TrimSpace(os.Args[2]),
		ThreadTS:      strings.TrimSpace(os.Args[3]),
		Limit:         100,
		IncludeImages: includeImages,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "read-thread failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode thread result", result)
}

func runReadHuddle() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: slackctl read-huddle <channel_id> <thread_ts> [include_canvas_content] [include_transcript_content] [include_images]")
		os.Exit(1)
	}

	includeCanvasContent := false
	includeTranscriptContent := true
	includeImages := false
	if len(os.Args) > 4 && strings.TrimSpace(os.Args[4]) != "" {
		value, err := strconv.ParseBool(strings.TrimSpace(os.Args[4]))
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid include_canvas_content: %v\n", err)
			os.Exit(1)
		}
		includeCanvasContent = value
	}
	if len(os.Args) > 5 && strings.TrimSpace(os.Args[5]) != "" {
		value, err := strconv.ParseBool(strings.TrimSpace(os.Args[5]))
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid include_transcript_content: %v\n", err)
			os.Exit(1)
		}
		includeTranscriptContent = value
	}
	if len(os.Args) > 6 && strings.TrimSpace(os.Args[6]) != "" {
		value, err := strconv.ParseBool(strings.TrimSpace(os.Args[6]))
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid include_images: %v\n", err)
			os.Exit(1)
		}
		includeImages = value
	}

	app := newApp()
	result, err := app.ReadHuddle(context.Background(), service.ReadHuddleParams{
		Channel:                  strings.TrimSpace(os.Args[2]),
		ThreadTS:                 strings.TrimSpace(os.Args[3]),
		IncludeCanvasContent:     includeCanvasContent,
		IncludeTranscriptContent: includeTranscriptContent,
		IncludeImages:            includeImages,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "read-huddle failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode huddle result", result)
}

func runResolveURL() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: slackctl resolve-url <slack_url>")
		os.Exit(1)
	}

	app := newApp()
	result, err := app.ResolveURL(context.Background(), service.ResolveURLParams{
		URL: strings.TrimSpace(os.Args[2]),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "resolve-url failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode resolved URL", result)
}

func runReadURL() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: slackctl read-url <slack_url> [include_file_content] [include_canvas_content] [include_transcript_content] [include_images]")
		os.Exit(1)
	}

	includeFileContent := false
	includeCanvasContent := false
	includeTranscriptContent := true
	includeImages := false

	if len(os.Args) > 3 && strings.TrimSpace(os.Args[3]) != "" {
		value, err := strconv.ParseBool(strings.TrimSpace(os.Args[3]))
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid include_file_content: %v\n", err)
			os.Exit(1)
		}
		includeFileContent = value
	}
	if len(os.Args) > 4 && strings.TrimSpace(os.Args[4]) != "" {
		value, err := strconv.ParseBool(strings.TrimSpace(os.Args[4]))
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid include_canvas_content: %v\n", err)
			os.Exit(1)
		}
		includeCanvasContent = value
	}
	if len(os.Args) > 5 && strings.TrimSpace(os.Args[5]) != "" {
		value, err := strconv.ParseBool(strings.TrimSpace(os.Args[5]))
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid include_transcript_content: %v\n", err)
			os.Exit(1)
		}
		includeTranscriptContent = value
	}
	if len(os.Args) > 6 && strings.TrimSpace(os.Args[6]) != "" {
		value, err := strconv.ParseBool(strings.TrimSpace(os.Args[6]))
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid include_images: %v\n", err)
			os.Exit(1)
		}
		includeImages = value
	}

	app := newApp()
	result, err := app.ReadURL(context.Background(), service.ReadURLParams{
		URL:                      strings.TrimSpace(os.Args[2]),
		IncludeFileContent:       includeFileContent,
		IncludeCanvasContent:     includeCanvasContent,
		IncludeTranscriptContent: includeTranscriptContent,
		IncludeImages:            includeImages,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "read-url failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode read URL result", result)
}

func runReplyURL() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: slackctl reply-url <slack_message_url> <text>")
		os.Exit(1)
	}

	app := newApp()
	writeOptions := cliWriteOptions()
	result, err := app.ReplyURL(context.Background(), service.ReplyURLParams{
		URL:          strings.TrimSpace(os.Args[2]),
		Text:         strings.TrimSpace(strings.Join(os.Args[3:], " ")),
		WriteOptions: writeOptions,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "reply-url failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode reply URL result", result)
}

func runReactURL() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: slackctl react-url <slack_message_url> <emoji_name>")
		os.Exit(1)
	}

	app := newApp()
	writeOptions := cliWriteOptions()
	result, err := app.ReactURL(context.Background(), service.ReactURLParams{
		URL:          strings.TrimSpace(os.Args[2]),
		Name:         strings.TrimSpace(os.Args[3]),
		WriteOptions: writeOptions,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "react-url failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode react URL result", result)
}

func runEditURL() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: slackctl edit-url <slack_message_url> <text>")
		os.Exit(1)
	}

	app := newApp()
	writeOptions := cliWriteOptions()
	result, err := app.EditURL(context.Background(), service.EditURLParams{
		URL:          strings.TrimSpace(os.Args[2]),
		Text:         strings.TrimSpace(strings.Join(os.Args[3:], " ")),
		WriteOptions: writeOptions,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "edit-url failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode edit URL result", result)
}

func runDeleteURL() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: slackctl delete-url <slack_message_url>")
		os.Exit(1)
	}

	app := newApp()
	writeOptions := cliWriteOptions()
	result, err := app.DeleteURL(context.Background(), service.DeleteURLParams{
		URL:          strings.TrimSpace(os.Args[2]),
		WriteOptions: writeOptions,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "delete-url failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode delete URL result", result)
}

func runReadChannel() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: slackctl read-channel <channel_id> [limit]")
		os.Exit(1)
	}

	limit := 50
	if len(os.Args) > 3 && strings.TrimSpace(os.Args[3]) != "" {
		value, err := strconv.Atoi(strings.TrimSpace(os.Args[3]))
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid limit: %v\n", err)
			os.Exit(1)
		}
		limit = value
	}

	app := newApp()
	result, err := app.ReadChannel(context.Background(), service.ReadChannelParams{
		Channel: strings.TrimSpace(os.Args[2]),
		Limit:   limit,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "read-channel failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode channel result", result)
}

func runReplyThread() {
	if len(os.Args) < 5 {
		fmt.Fprintln(os.Stderr, "usage: slackctl reply-thread <channel_id> <thread_ts> <text>")
		os.Exit(1)
	}

	app := newApp()
	writeOptions := cliWriteOptions()
	result, err := app.ReplyInThread(context.Background(), service.ReplyInThreadParams{
		Channel:      strings.TrimSpace(os.Args[2]),
		ThreadTS:     strings.TrimSpace(os.Args[3]),
		Text:         strings.TrimSpace(strings.Join(os.Args[4:], " ")),
		WriteOptions: writeOptions,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "reply-thread failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode reply result", result)
}

func runSearchMessages() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: slackctl search-messages <query> [channel_id] [limit]")
		os.Exit(1)
	}

	channelID := ""
	limit := 20
	if len(os.Args) > 3 {
		channelID = strings.TrimSpace(os.Args[3])
	}
	if len(os.Args) > 4 && strings.TrimSpace(os.Args[4]) != "" {
		value, err := strconv.Atoi(strings.TrimSpace(os.Args[4]))
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid limit: %v\n", err)
			os.Exit(1)
		}
		limit = value
	}

	app := newApp()
	result, err := app.SearchMessages(context.Background(), service.SearchMessagesParams{
		Query:   strings.TrimSpace(os.Args[2]),
		Channel: channelID,
		Limit:   limit,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "search-messages failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode message search result", result)
}

func runSearchChannels() {
	query := ""
	limit := 20
	if len(os.Args) > 2 {
		query = strings.TrimSpace(os.Args[2])
	}
	if len(os.Args) > 3 && strings.TrimSpace(os.Args[3]) != "" {
		value, err := strconv.Atoi(strings.TrimSpace(os.Args[3]))
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid limit: %v\n", err)
			os.Exit(1)
		}
		limit = value
	}

	app := newApp()
	result, err := app.SearchChannels(context.Background(), service.SearchChannelsParams{
		Query: query,
		Limit: limit,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "search-channels failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode channel search result", result)
}

func runSearchUsers() {
	query := ""
	limit := 20
	if len(os.Args) > 2 {
		query = strings.TrimSpace(os.Args[2])
	}
	if len(os.Args) > 3 && strings.TrimSpace(os.Args[3]) != "" {
		value, err := strconv.Atoi(strings.TrimSpace(os.Args[3]))
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid limit: %v\n", err)
			os.Exit(1)
		}
		limit = value
	}

	app := newApp()
	result, err := app.SearchUsers(context.Background(), service.SearchUsersParams{
		Query: query,
		Limit: limit,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "search-users failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode user search result", result)
}

func runFileMeta() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: slackctl file-meta <file_id>")
		os.Exit(1)
	}

	app := newApp()
	result, err := app.GetFileMetadata(context.Background(), service.GetFileParams{
		FileID: strings.TrimSpace(os.Args[2]),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "file-meta failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode file metadata", result)
}

func runFileContent() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: slackctl file-content <file_id> [max_bytes]")
		os.Exit(1)
	}

	maxBytes := int64(0)
	if len(os.Args) > 3 && strings.TrimSpace(os.Args[3]) != "" {
		value, err := strconv.ParseInt(strings.TrimSpace(os.Args[3]), 10, 64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid max_bytes: %v\n", err)
			os.Exit(1)
		}
		maxBytes = value
	}

	app := newApp()
	result, err := app.GetFileContent(context.Background(), service.GetFileParams{
		FileID:   strings.TrimSpace(os.Args[2]),
		MaxBytes: maxBytes,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "file-content failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode file content", result)
}

func runImageInfo() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: slackctl image-info <file_id> [max_bytes]")
		os.Exit(1)
	}

	maxBytes := int64(0)
	if len(os.Args) > 3 && strings.TrimSpace(os.Args[3]) != "" {
		value, err := strconv.ParseInt(strings.TrimSpace(os.Args[3]), 10, 64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid max_bytes: %v\n", err)
			os.Exit(1)
		}
		maxBytes = value
	}

	app := newApp()
	result, err := app.GetImageContent(context.Background(), service.GetFileParams{
		FileID:   strings.TrimSpace(os.Args[2]),
		MaxBytes: maxBytes,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "image-info failed: %v\n", err)
		os.Exit(1)
	}

	payload, err := json.MarshalIndent(struct {
		ID          string `json:"id,omitempty"`
		Name        string `json:"name,omitempty"`
		Title       string `json:"title,omitempty"`
		MimeType    string `json:"mimetype,omitempty"`
		Size        int64  `json:"size,omitempty"`
		ContentType string `json:"content_type,omitempty"`
		ByteLength  int    `json:"byte_length,omitempty"`
		Permalink   string `json:"permalink,omitempty"`
	}{
		ID:          result.ID,
		Name:        result.Name,
		Title:       result.Title,
		MimeType:    result.MimeType,
		Size:        result.Size,
		ContentType: result.ContentType,
		ByteLength:  len(result.Data),
		Permalink:   result.Permalink,
	}, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to encode image info: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(payload))
}

func runUpdateMessage() {
	if len(os.Args) < 5 {
		fmt.Fprintln(os.Stderr, "usage: slackctl update-message <channel_id> <ts> <text>")
		os.Exit(1)
	}

	app := newApp()
	writeOptions := cliWriteOptions()
	result, err := app.UpdateMessage(context.Background(), service.UpdateMessageParams{
		Channel:      strings.TrimSpace(os.Args[2]),
		TS:           strings.TrimSpace(os.Args[3]),
		Text:         strings.TrimSpace(strings.Join(os.Args[4:], " ")),
		WriteOptions: writeOptions,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "update-message failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode update result", result)
}

func runDeleteMessage() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: slackctl delete-message <channel_id> <ts>")
		os.Exit(1)
	}

	app := newApp()
	writeOptions := cliWriteOptions()
	result, err := app.DeleteMessage(context.Background(), service.DeleteMessageParams{
		Channel:      strings.TrimSpace(os.Args[2]),
		TS:           strings.TrimSpace(os.Args[3]),
		WriteOptions: writeOptions,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "delete-message failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode delete result", result)
}

func runAddReaction() {
	runReaction("add")
}

func runRemoveReaction() {
	runReaction("remove")
}

func runReaction(action string) {
	if len(os.Args) < 5 {
		fmt.Fprintf(os.Stderr, "usage: slackctl %s-reaction <channel_id> <ts> <emoji>\n", action)
		os.Exit(1)
	}

	app := newApp()
	writeOptions := cliWriteOptions()
	params := service.ReactionParams{
		Channel:      strings.TrimSpace(os.Args[2]),
		TS:           strings.TrimSpace(os.Args[3]),
		Name:         strings.TrimSpace(os.Args[4]),
		WriteOptions: writeOptions,
	}

	var (
		result any
		err    error
	)
	if action == "add" {
		result, err = app.AddReaction(context.Background(), params)
	} else {
		result, err = app.RemoveReaction(context.Background(), params)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s-reaction failed: %v\n", action, err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode reaction result", result)
}

func runOpenConversation() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: slackctl open-conversation <user_id[,user_id...]>")
		os.Exit(1)
	}

	app := newApp()
	writeOptions := cliWriteOptions()
	result, err := app.OpenConversation(context.Background(), service.OpenConversationParams{
		Users:        parseCSVArgs(os.Args[2]),
		WriteOptions: writeOptions,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "open-conversation failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode open-conversation result", result)
}

func runJoinConversation() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: slackctl join-conversation <channel_id>")
		os.Exit(1)
	}

	app := newApp()
	writeOptions := cliWriteOptions()
	result, err := app.JoinConversation(context.Background(), service.JoinConversationParams{
		Channel:      strings.TrimSpace(os.Args[2]),
		WriteOptions: writeOptions,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "join-conversation failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode join-conversation result", result)
}

func runLeaveConversation() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: slackctl leave-conversation <channel_id>")
		os.Exit(1)
	}

	app := newApp()
	writeOptions := cliWriteOptions()
	result, err := app.LeaveConversation(context.Background(), service.LeaveConversationParams{
		Channel:      strings.TrimSpace(os.Args[2]),
		WriteOptions: writeOptions,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "leave-conversation failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode leave-conversation result", result)
}

func runCreateConversation() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: slackctl create-conversation <name> [--private]")
		os.Exit(1)
	}

	name := strings.TrimSpace(os.Args[2])
	isPrivate := false
	for _, arg := range os.Args[3:] {
		if strings.TrimSpace(arg) == "--private" {
			isPrivate = true
		}
	}

	app := newApp()
	writeOptions := cliWriteOptions()
	result, err := app.CreateConversation(context.Background(), service.CreateConversationParams{
		Name:         name,
		IsPrivate:    isPrivate,
		WriteOptions: writeOptions,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "create-conversation failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode create-conversation result", result)
}

func runInviteConversation() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: slackctl invite-conversation <channel_id> <user_id[,user_id...]>")
		os.Exit(1)
	}

	app := newApp()
	writeOptions := cliWriteOptions()
	result, err := app.InviteToConversation(context.Background(), service.InviteToConversationParams{
		Channel:      strings.TrimSpace(os.Args[2]),
		UserIDs:      parseCSVArgs(os.Args[3]),
		WriteOptions: writeOptions,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "invite-conversation failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode invite-conversation result", result)
}

func runScheduleMessage() {
	if len(os.Args) < 5 {
		fmt.Fprintln(os.Stderr, "usage: slackctl schedule-message <channel_id> <post_at_unix> <text> [thread_ts]")
		os.Exit(1)
	}

	postAt, err := strconv.ParseInt(strings.TrimSpace(os.Args[3]), 10, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid post_at_unix: %v\n", err)
		os.Exit(1)
	}
	threadTS := ""
	textArgs := os.Args[4:]
	if len(textArgs) > 1 && looksLikeTimestamp(textArgs[len(textArgs)-1]) {
		threadTS = strings.TrimSpace(textArgs[len(textArgs)-1])
		textArgs = textArgs[:len(textArgs)-1]
	}

	app := newApp()
	writeOptions := cliWriteOptions()
	result, err := app.ScheduleMessage(context.Background(), service.ScheduleMessageParams{
		Channel:      strings.TrimSpace(os.Args[2]),
		PostAt:       postAt,
		Text:         strings.TrimSpace(strings.Join(textArgs, " ")),
		ThreadTS:     threadTS,
		WriteOptions: writeOptions,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "schedule-message failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode schedule-message result", result)
}

func runDeleteScheduledMessage() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: slackctl delete-scheduled-message <channel_id> <scheduled_message_id>")
		os.Exit(1)
	}

	app := newApp()
	writeOptions := cliWriteOptions()
	result, err := app.DeleteScheduledMessage(context.Background(), service.DeleteScheduledMessageParams{
		Channel:            strings.TrimSpace(os.Args[2]),
		ScheduledMessageID: strings.TrimSpace(os.Args[3]),
		WriteOptions:       writeOptions,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "delete-scheduled-message failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode delete-scheduled-message result", result)
}

func runSetStatus() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: slackctl set-status <emoji> <text> [expiration_unix]")
		os.Exit(1)
	}

	expiration := int64(0)
	if len(os.Args) > 4 {
		value, err := strconv.ParseInt(strings.TrimSpace(os.Args[4]), 10, 64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid expiration_unix: %v\n", err)
			os.Exit(1)
		}
		expiration = value
	}

	app := newApp()
	writeOptions := cliWriteOptions()
	result, err := app.SetProfileStatus(context.Background(), service.SetProfileStatusParams{
		StatusEmoji:      strings.TrimSpace(os.Args[2]),
		StatusText:       strings.TrimSpace(os.Args[3]),
		StatusExpiration: expiration,
		WriteOptions:     writeOptions,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "set-status failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode set-status result", result)
}

func runUploadFile() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: slackctl upload-file <path> [channel_id] [thread_ts] [initial_comment]")
		os.Exit(1)
	}

	channel := ""
	threadTS := ""
	initialComment := ""
	if len(os.Args) > 3 {
		channel = strings.TrimSpace(os.Args[3])
	}
	if len(os.Args) > 4 {
		threadTS = strings.TrimSpace(os.Args[4])
	}
	if len(os.Args) > 5 {
		initialComment = strings.TrimSpace(strings.Join(os.Args[5:], " "))
	}

	app := newApp()
	writeOptions := cliWriteOptions()
	result, err := app.UploadFile(context.Background(), service.UploadFileParams{
		Path:           strings.TrimSpace(os.Args[2]),
		Channel:        channel,
		ThreadTS:       threadTS,
		InitialComment: initialComment,
		WriteOptions:   writeOptions,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "upload-file failed: %v\n", err)
		os.Exit(1)
	}
	mustPrintJSON("failed to encode upload-file result", result)
}

func runAuthURL() {
	cfg := config.Load()
	if cfg.SlackClientID == "" {
		fmt.Fprintln(os.Stderr, "SLACK_CLIENT_ID is required for auth-url")
		os.Exit(1)
	}

	state := randomState()
	if len(os.Args) > 2 && os.Args[2] != "" {
		state = os.Args[2]
	}

	flow := auth.NewOAuthFlow(
		cfg.SlackClientID,
		cfg.SlackClientSecret,
		cfg.SlackRedirectURL,
		cfg.SlackUserScopes,
		cfg.UsePKCE,
	)

	request := auth.AuthorizationRequest{State: state}
	if cfg.UsePKCE {
		codeVerifier, err := auth.NewCodeVerifier()
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to generate PKCE code verifier: %v\n", err)
			os.Exit(1)
		}
		request.CodeChallenge = auth.S256CodeChallenge(codeVerifier)
		request.CodeChallengeMethod = "S256"

		payload, err := json.MarshalIndent(struct {
			URL          string `json:"url"`
			State        string `json:"state"`
			CodeVerifier string `json:"code_verifier"`
		}{
			URL:          flow.AuthorizationURL(request),
			State:        state,
			CodeVerifier: codeVerifier,
		}, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to encode PKCE auth payload: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(payload))
		return
	}

	fmt.Println(flow.AuthorizationURL(request))
}

func runLogin() {
	cfg := config.Load()
	if cfg.SlackClientID == "" {
		fmt.Fprintln(os.Stderr, "SLACK_CLIENT_ID is required for login")
		os.Exit(1)
	}
	if !cfg.UsePKCE && cfg.SlackClientSecret == "" {
		fmt.Fprintln(os.Stderr, "SLACK_CLIENT_SECRET is required for login unless SLACK_OAUTH_USE_PKCE=true")
		os.Exit(1)
	}
	if cfg.SlackRedirectURL == "" {
		fmt.Fprintln(os.Stderr, "SLACK_REDIRECT_URL is required for login")
		os.Exit(1)
	}

	redirectURL, err := url.Parse(cfg.SlackRedirectURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid SLACK_REDIRECT_URL: %v\n", err)
		os.Exit(1)
	}

	listenAddr := cfg.CallbackListenAddr
	if cfg.UsePKCE {
		if err := validatePKCERedirect(redirectURL); err != nil {
			fmt.Fprintf(os.Stderr, "invalid PKCE SLACK_REDIRECT_URL: %v\n", err)
			os.Exit(1)
		}
		listenAddr = redirectURL.Host
	} else {
		if redirectURL.Scheme != "https" || redirectURL.Host == "" || redirectURL.Path == "" {
			fmt.Fprintln(os.Stderr, "SLACK_REDIRECT_URL must be a complete https callback URL, for example https://example.com/oauth/callback")
			os.Exit(1)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store := auth.NewPersistentStore(cfg.StateDir, cfg.TokenStoreBackend)
	certPath := filepath.Join(cfg.StateDir, "localhost.crt")
	keyPath := filepath.Join(cfg.StateDir, "localhost.key")
	results := make(chan auth.CallbackResult, 1)
	mux := http.NewServeMux()
	mux.Handle(redirectURL.Path, auth.NewCallbackHandler(results))
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = fmt.Fprintln(w, "slack-user-mcp oauth callback listener")
	})
	server := &http.Server{
		Addr:              listenAddr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		var err error
		switch {
		case cfg.UsePKCE && redirectURL.Scheme == "https":
			if ensureErr := auth.EnsureLocalhostCertificate(certPath, keyPath); ensureErr != nil {
				fmt.Fprintf(os.Stderr, "failed to prepare localhost TLS certificate: %v\n", ensureErr)
				return
			}
			err = server.ListenAndServeTLS(certPath, keyPath)
		default:
			err = server.ListenAndServe()
		}
		if err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "callback server error: %v\n", err)
		}
	}()
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	state := randomState()
	flow := auth.NewOAuthFlow(
		cfg.SlackClientID,
		cfg.SlackClientSecret,
		cfg.SlackRedirectURL,
		cfg.SlackUserScopes,
		cfg.UsePKCE,
	)

	request := auth.AuthorizationRequest{State: state}
	codeVerifier := ""
	if cfg.UsePKCE {
		codeVerifier, err = auth.NewCodeVerifier()
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to generate PKCE code verifier: %v\n", err)
			os.Exit(1)
		}
		request.CodeChallenge = auth.S256CodeChallenge(codeVerifier)
		request.CodeChallengeMethod = "S256"
	}

	fmt.Printf("Open this URL in your browser and complete Slack auth:\n\n%s\n\n", flow.AuthorizationURL(request))
	if cfg.UsePKCE {
		fmt.Fprintf(os.Stderr, "Waiting for localhost callback on %s\n", cfg.SlackRedirectURL)
		if redirectURL.Scheme == "https" {
			fmt.Fprintf(os.Stderr, "Using self-signed localhost TLS cert at %s\n", certPath)
			fmt.Fprintln(os.Stderr, "For development, you can bypass the browser warning once and continue.")
		}
	} else {
		fmt.Fprintf(os.Stderr, "Waiting for public callback on %s\n", cfg.SlackRedirectURL)
		fmt.Fprintf(os.Stderr, "Listening locally on http://%s%s\n", listenAddr, redirectURL.Path)
	}

	select {
	case <-ctx.Done():
		fmt.Fprintln(os.Stderr, "login cancelled")
		os.Exit(1)
	case result := <-results:
		if result.Error != "" {
			fmt.Fprintf(os.Stderr, "Slack OAuth returned an error: %s\n", result.Error)
			os.Exit(1)
		}
		if result.State != state {
			fmt.Fprintf(os.Stderr, "state mismatch in Slack OAuth callback (expected %q, got %q)\n", state, result.State)
			os.Exit(1)
		}

		token, err := flow.ExchangeCode(ctx, result.Code, codeVerifier)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to exchange OAuth code: %v\n", err)
			os.Exit(1)
		}
		if err := store.Put(ctx, token); err != nil {
			fmt.Fprintf(os.Stderr, "failed to persist token: %v\n", err)
			os.Exit(1)
		}

		mode := auth.EffectiveTokenStoreMode(cfg.StateDir, cfg.TokenStoreBackend)
		metadataPath := ""
		if mode == auth.TokenStoreBackendKeychain {
			metadataPath = auth.TokenMetadataPath(cfg.StateDir)
		}

		payload, err := json.MarshalIndent(struct {
			TeamID              string   `json:"team_id,omitempty"`
			UserID              string   `json:"user_id,omitempty"`
			TokenType           string   `json:"token_type,omitempty"`
			Scopes              []string `json:"scopes,omitempty"`
			RefreshTokenPresent bool     `json:"refresh_token_present,omitempty"`
			ExpiresAt           string   `json:"expires_at,omitempty"`
			Backend             string   `json:"backend,omitempty"`
			Mode                string   `json:"mode,omitempty"`
			MetadataPath        string   `json:"metadata_path,omitempty"`
			Path                string   `json:"path,omitempty"`
		}{
			TeamID:              token.TeamID,
			UserID:              token.UserID,
			TokenType:           token.TokenType,
			Scopes:              token.Scopes,
			RefreshTokenPresent: token.RefreshToken != "",
			ExpiresAt:           formatExpiry(token.ExpiresAt),
			Backend:             cfg.TokenStoreBackend,
			Mode:                mode,
			MetadataPath:        metadataPath,
			Path:                auth.TokenFilePath(cfg.StateDir),
		}, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to encode login result: %v\n", err)
			os.Exit(1)
		}

		fmt.Println(string(payload))
	}
}

func runImportToken() {
	cfg := config.Load()
	tokenValue, err := resolveImportToken()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read token: %v\n", err)
		os.Exit(1)
	}
	if tokenValue == "" {
		fmt.Fprintln(os.Stderr, "no token provided")
		os.Exit(1)
	}

	ctx := context.Background()
	authStatus, err := slackclient.New(tokenValue).AuthTest(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Slack auth.test failed: %v\n", err)
		os.Exit(1)
	}
	if authStatus.BotID != "" {
		fmt.Fprintln(os.Stderr, "refusing to import a bot token; this tool needs a user token with user scopes")
		os.Exit(1)
	}

	store := auth.NewPersistentStore(cfg.StateDir, cfg.TokenStoreBackend)
	token := &auth.Token{
		AccessToken: tokenValue,
		TokenType:   "user",
		UserID:      authStatus.UserID,
		TeamID:      authStatus.TeamID,
	}
	if err := store.Put(ctx, token); err != nil {
		fmt.Fprintf(os.Stderr, "failed to persist token: %v\n", err)
		os.Exit(1)
	}

	mode := auth.EffectiveTokenStoreMode(cfg.StateDir, cfg.TokenStoreBackend)
	metadataPath := ""
	if mode == auth.TokenStoreBackendKeychain {
		metadataPath = auth.TokenMetadataPath(cfg.StateDir)
	}

	payload, err := json.MarshalIndent(struct {
		TeamID       string `json:"team_id,omitempty"`
		TeamName     string `json:"team_name,omitempty"`
		UserID       string `json:"user_id,omitempty"`
		UserName     string `json:"user_name,omitempty"`
		WorkspaceURL string `json:"workspace_url,omitempty"`
		Backend      string `json:"backend,omitempty"`
		Mode         string `json:"mode,omitempty"`
		MetadataPath string `json:"metadata_path,omitempty"`
		Path         string `json:"path,omitempty"`
	}{
		TeamID:       authStatus.TeamID,
		TeamName:     authStatus.Team,
		UserID:       authStatus.UserID,
		UserName:     authStatus.User,
		WorkspaceURL: authStatus.URL,
		Backend:      cfg.TokenStoreBackend,
		Mode:         mode,
		MetadataPath: metadataPath,
		Path:         auth.TokenFilePath(cfg.StateDir),
	}, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to encode import result: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(string(payload))
}

func resolveImportToken() (string, error) {
	if len(os.Args) > 2 {
		return strings.TrimSpace(os.Args[2]), nil
	}
	if value := strings.TrimSpace(os.Getenv("SLACK_USER_TOKEN")); value != "" {
		return value, nil
	}

	stat, err := os.Stdin.Stat()
	if err != nil {
		return "", err
	}
	if (stat.Mode() & os.ModeCharDevice) == 0 {
		payload, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(payload)), nil
	}

	fmt.Fprint(os.Stderr, "Paste Slack user token: ")
	payload, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(payload)), nil
}

func cliWriteOptions() service.WriteOptions {
	return service.WriteOptions{
		Confirm: parseBoolEnv("SLACK_MCP_CONFIRM_WRITE"),
		DryRun:  parseBoolEnv("SLACK_MCP_DRY_RUN"),
	}
}

func parseBoolEnv(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func mustPrintJSON(label string, value any) {
	payload, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", label, err)
		os.Exit(1)
	}
	fmt.Println(string(payload))
}

func newApp() *service.App {
	cfg := config.Load()
	store := auth.NewPreferredStore(cfg.SlackUserToken, cfg.StateDir, cfg.TokenStoreBackend)
	return service.New(cfg, store)
}

func validatePKCERedirect(redirectURL *url.URL) error {
	if redirectURL == nil {
		return fmt.Errorf("redirect URL is required")
	}
	if redirectURL.Scheme != "http" && redirectURL.Scheme != "https" {
		return fmt.Errorf("PKCE localhost redirects currently require http://localhost or https://localhost")
	}
	if redirectURL.Host == "" || redirectURL.Path == "" {
		return fmt.Errorf("redirect URL must include host, port, and path")
	}
	if redirectURL.Port() == "" {
		return fmt.Errorf("redirect URL must include an explicit port")
	}
	if !isLoopbackHost(redirectURL.Hostname()) {
		return fmt.Errorf("redirect host must be localhost or a loopback IP")
	}
	return nil
}

func isLoopbackHost(host string) bool {
	switch host {
	case "localhost":
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func formatExpiry(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}

func randomState() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "slack-user-mcp-bootstrap-state"
	}
	return fmt.Sprintf("%x", buf[:])
}

func parseCSVArgs(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func looksLikeTimestamp(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	_, err := strconv.ParseFloat(value, 64)
	return err == nil && strings.Contains(value, ".")
}
