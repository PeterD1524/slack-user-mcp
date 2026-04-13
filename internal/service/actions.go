package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/PeterD1524/slack-user-mcp/internal/slackclient"
)

type UpdateMessageParams struct {
	Channel string `json:"channel"`
	TS      string `json:"ts"`
	Text    string `json:"text"`
	WriteOptions
}

type DeleteMessageParams struct {
	Channel string `json:"channel"`
	TS      string `json:"ts"`
	WriteOptions
}

type ReactionParams struct {
	Channel string `json:"channel"`
	TS      string `json:"ts"`
	Name    string `json:"name"`
	WriteOptions
}

type UpdateMessageResult struct {
	SendResult
	Text string `json:"text,omitempty"`
}

type DeleteMessageResult struct {
	Channel     string          `json:"channel,omitempty"`
	TS          string          `json:"ts,omitempty"`
	WritePolicy WritePolicyInfo `json:"write_policy,omitempty"`
}

type ReactionResult struct {
	Channel     string          `json:"channel,omitempty"`
	TS          string          `json:"ts,omitempty"`
	Name        string          `json:"name,omitempty"`
	Action      string          `json:"action,omitempty"`
	WritePolicy WritePolicyInfo `json:"write_policy,omitempty"`
}

type ScheduleMessageParams struct {
	Channel     string `json:"channel"`
	Text        string `json:"text"`
	PostAt      int64  `json:"post_at"`
	ThreadTS    string `json:"thread_ts,omitempty"`
	UnfurlLinks bool   `json:"unfurl_links,omitempty"`
	WriteOptions
}

type ScheduleMessageResult struct {
	Channel            string          `json:"channel,omitempty"`
	TS                 string          `json:"ts,omitempty"`
	ThreadTS           string          `json:"thread_ts,omitempty"`
	Permalink          string          `json:"permalink,omitempty"`
	ThreadPermalink    string          `json:"thread_permalink,omitempty"`
	ScheduledMessageID string          `json:"scheduled_message_id,omitempty"`
	PostAt             int64           `json:"post_at,omitempty"`
	WritePolicy        WritePolicyInfo `json:"write_policy,omitempty"`
}

type DeleteScheduledMessageParams struct {
	Channel            string `json:"channel"`
	ScheduledMessageID string `json:"scheduled_message_id"`
	WriteOptions
}

type DeleteScheduledMessageResult struct {
	Channel            string          `json:"channel,omitempty"`
	ScheduledMessageID string          `json:"scheduled_message_id,omitempty"`
	WritePolicy        WritePolicyInfo `json:"write_policy,omitempty"`
}

func (a *App) UpdateMessage(ctx context.Context, params UpdateMessageParams) (*UpdateMessageResult, error) {
	policy, client, err := a.prepareWriteClient(ctx, params.Channel, params.WriteOptions)
	if err != nil {
		return nil, err
	}
	if params.DryRun {
		return &UpdateMessageResult{
			SendResult: SendResult{
				TS:          strings.TrimSpace(params.TS),
				ThreadTS:    strings.TrimSpace(params.TS),
				Channel:     strings.TrimSpace(params.Channel),
				WritePolicy: policy,
			},
			Text: params.Text,
		}, nil
	}

	response, err := client.UpdateMessage(ctx, slackclient.UpdateMessageParams{
		Channel: strings.TrimSpace(params.Channel),
		TS:      strings.TrimSpace(params.TS),
		Text:    params.Text,
	})
	if err != nil {
		return nil, err
	}

	permalink, err := client.GetPermalink(ctx, response.Channel, response.TS)
	if err != nil {
		permalink = ""
	}

	threadTS := firstNonEmpty(response.Message.ThreadTS, response.TS)
	return &UpdateMessageResult{
		SendResult: SendResult{
			TS:              response.TS,
			ThreadTS:        threadTS,
			Channel:         response.Channel,
			Permalink:       permalink,
			ThreadPermalink: threadPermalinkFromMessageLink(permalink, response.Channel, threadTS),
			WritePolicy:     policy,
		},
		Text: firstNonEmpty(response.Message.Text, response.Text, params.Text),
	}, nil
}

func (a *App) DeleteMessage(ctx context.Context, params DeleteMessageParams) (*DeleteMessageResult, error) {
	policy, client, err := a.prepareWriteClient(ctx, params.Channel, params.WriteOptions)
	if err != nil {
		return nil, err
	}
	if params.DryRun {
		return &DeleteMessageResult{
			Channel:     strings.TrimSpace(params.Channel),
			TS:          strings.TrimSpace(params.TS),
			WritePolicy: policy,
		}, nil
	}

	response, err := client.DeleteMessage(ctx, slackclient.DeleteMessageParams{
		Channel: strings.TrimSpace(params.Channel),
		TS:      strings.TrimSpace(params.TS),
	})
	if err != nil {
		return nil, err
	}

	return &DeleteMessageResult{
		Channel:     response.Channel,
		TS:          response.TS,
		WritePolicy: policy,
	}, nil
}

func (a *App) AddReaction(ctx context.Context, params ReactionParams) (*ReactionResult, error) {
	policy, err := a.reaction(ctx, params, "add")
	if err != nil {
		return nil, err
	}
	return &ReactionResult{
		Channel:     strings.TrimSpace(params.Channel),
		TS:          strings.TrimSpace(params.TS),
		Name:        normalizeReactionName(params.Name),
		Action:      reactionActionLabel("add", params.DryRun),
		WritePolicy: policy,
	}, nil
}

func (a *App) RemoveReaction(ctx context.Context, params ReactionParams) (*ReactionResult, error) {
	policy, err := a.reaction(ctx, params, "remove")
	if err != nil {
		return nil, err
	}
	return &ReactionResult{
		Channel:     strings.TrimSpace(params.Channel),
		TS:          strings.TrimSpace(params.TS),
		Name:        normalizeReactionName(params.Name),
		Action:      reactionActionLabel("remove", params.DryRun),
		WritePolicy: policy,
	}, nil
}

func (a *App) ScheduleMessage(ctx context.Context, params ScheduleMessageParams) (*ScheduleMessageResult, error) {
	policy, client, err := a.prepareWriteClient(ctx, params.Channel, params.WriteOptions)
	if err != nil {
		return nil, err
	}
	if params.PostAt <= 0 {
		return nil, fmt.Errorf("post_at is required")
	}
	if params.DryRun {
		return &ScheduleMessageResult{
			Channel:     strings.TrimSpace(params.Channel),
			ThreadTS:    strings.TrimSpace(params.ThreadTS),
			PostAt:      params.PostAt,
			WritePolicy: policy,
		}, nil
	}

	unfurl := &params.UnfurlLinks
	response, err := client.ScheduleMessage(ctx, slackclient.ScheduleMessageParams{
		Channel:     strings.TrimSpace(params.Channel),
		Text:        params.Text,
		PostAt:      params.PostAt,
		ThreadTS:    strings.TrimSpace(params.ThreadTS),
		UnfurlLinks: unfurl,
	})
	if err != nil {
		return nil, err
	}

	threadTS := firstNonEmpty(params.ThreadTS, response.TS)
	return &ScheduleMessageResult{
		Channel:            response.Channel,
		TS:                 response.TS,
		ThreadTS:           threadTS,
		Permalink:          messagePermalink(workspaceURL(ctx, client), response.Channel, response.TS),
		ThreadPermalink:    threadPermalink(workspaceURL(ctx, client), response.Channel, threadTS),
		ScheduledMessageID: response.ScheduledMessageID,
		PostAt:             response.PostAt,
		WritePolicy:        policy,
	}, nil
}

func (a *App) DeleteScheduledMessage(ctx context.Context, params DeleteScheduledMessageParams) (*DeleteScheduledMessageResult, error) {
	policy, client, err := a.prepareWriteClient(ctx, params.Channel, params.WriteOptions)
	if err != nil {
		return nil, err
	}
	if params.DryRun {
		return &DeleteScheduledMessageResult{
			Channel:            strings.TrimSpace(params.Channel),
			ScheduledMessageID: strings.TrimSpace(params.ScheduledMessageID),
			WritePolicy:        policy,
		}, nil
	}
	if err := client.DeleteScheduledMessage(ctx, slackclient.DeleteScheduledMessageParams{
		Channel:            strings.TrimSpace(params.Channel),
		ScheduledMessageID: strings.TrimSpace(params.ScheduledMessageID),
	}); err != nil {
		return nil, err
	}
	return &DeleteScheduledMessageResult{
		Channel:            strings.TrimSpace(params.Channel),
		ScheduledMessageID: strings.TrimSpace(params.ScheduledMessageID),
		WritePolicy:        policy,
	}, nil
}

func (a *App) reaction(ctx context.Context, params ReactionParams, action string) (WritePolicyInfo, error) {
	policy, client, err := a.prepareWriteClient(ctx, params.Channel, params.WriteOptions)
	if err != nil {
		return WritePolicyInfo{}, err
	}
	if params.DryRun {
		return policy, nil
	}

	payload := slackclient.ReactionParams{
		Channel: strings.TrimSpace(params.Channel),
		TS:      strings.TrimSpace(params.TS),
		Name:    normalizeReactionName(params.Name),
	}
	switch action {
	case "add":
		return policy, client.AddReaction(ctx, payload)
	case "remove":
		return policy, client.RemoveReaction(ctx, payload)
	default:
		return WritePolicyInfo{}, fmt.Errorf("unsupported reaction action %q", action)
	}
}

func normalizeReactionName(name string) string {
	return strings.Trim(strings.TrimSpace(name), ":")
}

func reactionActionLabel(action string, dryRun bool) string {
	switch {
	case action == "add" && dryRun:
		return "would_add"
	case action == "remove" && dryRun:
		return "would_remove"
	case action == "add":
		return "added"
	default:
		return "removed"
	}
}
