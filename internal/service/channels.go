package service

import (
	"context"
	"strings"

	"github.com/PeterD1524/slack-user-mcp/internal/normalize"
	"github.com/PeterD1524/slack-user-mcp/internal/slackclient"
)

type SearchChannelsParams struct {
	Query string `json:"query"`
	Limit int    `json:"limit,omitempty"`
}

type ReadChannelParams struct {
	Channel               string `json:"channel"`
	Limit                 int    `json:"limit,omitempty"`
	Cursor                string `json:"cursor,omitempty"`
	Oldest                string `json:"oldest,omitempty"`
	Latest                string `json:"latest,omitempty"`
	IncludeThreadsSummary bool   `json:"include_threads_summary,omitempty"`
}

type ReadThreadParams struct {
	Channel       string `json:"channel"`
	ThreadTS      string `json:"thread_ts"`
	Cursor        string `json:"cursor,omitempty"`
	Limit         int    `json:"limit,omitempty"`
	IncludeImages bool   `json:"include_images,omitempty"`
}

type ReadChannelResult struct {
	Messages   []normalize.Message `json:"messages,omitempty"`
	Channel    normalize.Channel   `json:"channel,omitempty"`
	NextCursor string              `json:"next_cursor,omitempty"`
}

type ReadThreadResult struct {
	Parent       *normalize.Message  `json:"parent,omitempty"`
	Replies      []normalize.Message `json:"replies,omitempty"`
	Channel      normalize.Channel   `json:"channel,omitempty"`
	NextCursor   string              `json:"next_cursor,omitempty"`
	InlineImages []normalize.File    `json:"inline_images,omitempty"`
}

func (a *App) SearchChannels(ctx context.Context, params SearchChannelsParams) ([]normalize.Channel, error) {
	client, err := a.slackClient(ctx)
	if err != nil {
		return nil, err
	}
	workspaceURL := workspaceURL(ctx, client)

	query := strings.TrimSpace(params.Query)
	if query != "" {
		results, _, err := client.AssistantSearchContext(ctx, slackclient.AssistantSearchContextParams{
			Query:        query,
			ContentTypes: []string{"channels"},
			Limit:        clampLimit(params.Limit, 20, 20),
		})
		if err != nil {
			return nil, err
		}
		out := make([]normalize.Channel, 0, len(results.Channels))
		for _, channel := range results.Channels {
			normalized := slackclient.NormalizeAssistantSearchChannel(channel)
			enrichChannelLinks(&normalized, workspaceURL)
			out = append(out, normalized)
		}
		return out, nil
	}

	limit := clampLimit(params.Limit, 20, 200)
	cursor := ""
	results := make([]normalize.Channel, 0, limit)
	seen := map[string]struct{}{}

	for len(results) < limit {
		channels, nextCursor, err := client.ListConversations(ctx, slackclient.ListConversationsParams{
			Cursor: cursor,
			Limit:  minInt(200, limit*4),
			Types:  []string{"public_channel", "private_channel", "mpim", "im"},
		})
		if err != nil {
			return nil, err
		}

		for _, channel := range channels {
			normalized := slackclient.NormalizeConversation(&channel)
			enrichChannelLinks(&normalized, workspaceURL)
			if _, ok := seen[normalized.ID]; ok {
				continue
			}
			if !matchesChannelQuery(normalized, "") {
				continue
			}
			seen[normalized.ID] = struct{}{}
			results = append(results, normalized)
			if len(results) >= limit {
				break
			}
		}

		if nextCursor == "" {
			break
		}
		cursor = nextCursor
	}

	return results, nil
}

func (a *App) ReadChannel(ctx context.Context, params ReadChannelParams) (*ReadChannelResult, error) {
	client, err := a.slackClient(ctx)
	if err != nil {
		return nil, err
	}
	workspaceURL := workspaceURL(ctx, client)

	channelInfo, err := client.GetConversationInfo(ctx, params.Channel)
	if err != nil {
		return nil, err
	}

	messages, nextCursor, err := client.GetConversationHistory(ctx, params.Channel, slackclient.HistoryParams{
		Cursor: params.Cursor,
		Limit:  clampLimit(params.Limit, 50, 200),
		Oldest: strings.TrimSpace(params.Oldest),
		Latest: strings.TrimSpace(params.Latest),
	})
	if err != nil {
		return nil, err
	}

	channel := slackclient.NormalizeConversation(channelInfo)
	enrichChannelLinks(&channel, workspaceURL)
	result := &ReadChannelResult{
		Messages:   make([]normalize.Message, 0, len(messages)),
		Channel:    channel,
		NextCursor: nextCursor,
	}
	for _, message := range messages {
		normalized := slackclient.NormalizeMessage(channel, message)
		enrichMessageLinks(&normalized, workspaceURL)
		result.Messages = append(result.Messages, normalized)
	}
	return result, nil
}

func (a *App) ReadThread(ctx context.Context, params ReadThreadParams) (*ReadThreadResult, error) {
	return a.readThread(ctx, params)
}

func (a *App) readThread(ctx context.Context, params ReadThreadParams) (*ReadThreadResult, error) {
	client, err := a.slackClient(ctx)
	if err != nil {
		return nil, err
	}
	workspaceURL := workspaceURL(ctx, client)

	channelInfo, err := client.GetConversationInfo(ctx, params.Channel)
	if err != nil {
		return nil, err
	}

	messages, nextCursor, err := client.GetConversationReplies(ctx, params.Channel, params.ThreadTS, params.Cursor, params.Limit)
	if err != nil {
		return nil, err
	}

	channel := slackclient.NormalizeConversation(channelInfo)
	enrichChannelLinks(&channel, workspaceURL)
	result := &ReadThreadResult{
		Channel:    channel,
		NextCursor: nextCursor,
	}

	if len(messages) == 0 {
		return result, nil
	}

	parent := slackclient.NormalizeMessage(channel, messages[0])
	parent.ThreadTS = firstNonEmpty(parent.ThreadTS, parent.TS)
	enrichMessageLinks(&parent, workspaceURL)
	result.Parent = &parent

	if len(messages) == 1 {
		if params.IncludeImages {
			result.InlineImages = collectInlineImageFiles(result.Parent, nil)
		}
		return result, nil
	}

	replies := make([]normalize.Message, 0, len(messages)-1)
	for _, message := range messages[1:] {
		reply := slackclient.NormalizeMessage(channel, message)
		reply.ThreadTS = firstNonEmpty(reply.ThreadTS, params.ThreadTS)
		enrichMessageLinks(&reply, workspaceURL)
		replies = append(replies, reply)
	}
	result.Replies = replies
	if params.IncludeImages {
		result.InlineImages = collectInlineImageFiles(result.Parent, result.Replies)
	}
	return result, nil
}

func matchesChannelQuery(channel normalize.Channel, query string) bool {
	if query == "" {
		return true
	}
	return strings.Contains(strings.ToLower(channel.Name), query) ||
		strings.Contains(strings.ToLower(channel.Topic), query) ||
		strings.Contains(strings.ToLower(channel.Purpose), query) ||
		strings.Contains(strings.ToLower(channel.Kind), query)
}
