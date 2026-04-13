package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/PeterD1524/slack-user-mcp/internal/normalize"
	"github.com/PeterD1524/slack-user-mcp/internal/slackclient"
)

type SearchMessagesParams struct {
	Query   string `json:"query"`
	Limit   int    `json:"limit,omitempty"`
	Channel string `json:"channel,omitempty"`
}

type SendMessageParams struct {
	Channel        string `json:"channel"`
	Text           string `json:"text"`
	BlocksMarkdown string `json:"blocks_markdown,omitempty"`
	UnfurlLinks    bool   `json:"unfurl_links,omitempty"`
	WriteOptions
}

type ReplyInThreadParams struct {
	Channel        string `json:"channel"`
	ThreadTS       string `json:"thread_ts"`
	Text           string `json:"text"`
	ReplyBroadcast bool   `json:"reply_broadcast,omitempty"`
	WriteOptions
}

type SendResult struct {
	TS              string          `json:"ts,omitempty"`
	ThreadTS        string          `json:"thread_ts,omitempty"`
	Channel         string          `json:"channel,omitempty"`
	Permalink       string          `json:"permalink,omitempty"`
	ThreadPermalink string          `json:"thread_permalink,omitempty"`
	WritePolicy     WritePolicyInfo `json:"write_policy,omitempty"`
}

func (a *App) SearchMessages(ctx context.Context, params SearchMessagesParams) ([]normalize.Message, error) {
	client, err := a.slackClient(ctx)
	if err != nil {
		return nil, err
	}
	workspaceURL := workspaceURL(ctx, client)

	query := strings.TrimSpace(params.Query)
	if query == "" {
		return nil, fmt.Errorf("query is required")
	}

	limit := clampLimit(params.Limit, 20, 20)
	results, _, err := client.AssistantSearchContext(ctx, slackclient.AssistantSearchContextParams{
		Query:            query,
		ContentTypes:     []string{"messages"},
		ChannelTypes:     []string{"public_channel", "private_channel", "mpim", "im"},
		ContextChannelID: strings.TrimSpace(params.Channel),
		Limit:            limit,
		Sort:             "timestamp",
		SortDir:          "desc",
	})
	if err != nil {
		return nil, err
	}

	out := make([]normalize.Message, 0, len(results.Messages))
	for _, match := range results.Messages {
		normalized := slackclient.NormalizeAssistantSearchMessage(match)
		enrichMessageLinks(&normalized, workspaceURL)
		out = append(out, normalized)
	}

	return out, nil
}

func (a *App) SendMessage(ctx context.Context, params SendMessageParams) (*SendResult, error) {
	policy, client, err := a.prepareWriteClient(ctx, params.Channel, params.WriteOptions)
	if err != nil {
		return nil, err
	}
	if params.DryRun {
		return &SendResult{
			Channel:     strings.TrimSpace(params.Channel),
			WritePolicy: policy,
		}, nil
	}

	var unfurl *bool
	unfurl = &params.UnfurlLinks

	response, err := client.PostMessage(ctx, params.Channel, params.Text, "", false, unfurl)
	if err != nil {
		return nil, err
	}

	permalink, err := client.GetPermalink(ctx, response.Channel, response.TS)
	if err != nil {
		permalink = ""
	}

	return &SendResult{
		TS:              response.TS,
		ThreadTS:        firstNonEmpty(response.Message.ThreadTS, response.TS),
		Channel:         response.Channel,
		Permalink:       permalink,
		ThreadPermalink: permalink,
		WritePolicy:     policy,
	}, nil
}

func (a *App) ReplyInThread(ctx context.Context, params ReplyInThreadParams) (*SendResult, error) {
	policy, client, err := a.prepareWriteClient(ctx, params.Channel, params.WriteOptions)
	if err != nil {
		return nil, err
	}
	if params.DryRun {
		return &SendResult{
			ThreadTS:    strings.TrimSpace(params.ThreadTS),
			Channel:     strings.TrimSpace(params.Channel),
			WritePolicy: policy,
		}, nil
	}

	response, err := client.PostMessage(ctx, params.Channel, params.Text, params.ThreadTS, params.ReplyBroadcast, nil)
	if err != nil {
		return nil, err
	}

	permalink, err := client.GetPermalink(ctx, response.Channel, response.TS)
	if err != nil {
		permalink = ""
	}

	return &SendResult{
		TS:              response.TS,
		ThreadTS:        firstNonEmpty(response.Message.ThreadTS, params.ThreadTS),
		Channel:         response.Channel,
		Permalink:       permalink,
		ThreadPermalink: threadPermalinkFromMessageLink(permalink, response.Channel, firstNonEmpty(response.Message.ThreadTS, params.ThreadTS)),
		WritePolicy:     policy,
	}, nil
}
