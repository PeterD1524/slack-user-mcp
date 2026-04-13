package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/PeterD1524/slack-user-mcp/internal/normalize"
	"github.com/PeterD1524/slack-user-mcp/internal/slackclient"
)

type OpenConversationParams struct {
	Users []string `json:"users"`
	WriteOptions
}

type JoinConversationParams struct {
	Channel string `json:"channel"`
	WriteOptions
}

type LeaveConversationParams struct {
	Channel string `json:"channel"`
	WriteOptions
}

type CreateConversationParams struct {
	Name      string `json:"name"`
	IsPrivate bool   `json:"is_private,omitempty"`
	WriteOptions
}

type InviteToConversationParams struct {
	Channel string   `json:"channel"`
	UserIDs []string `json:"user_ids"`
	WriteOptions
}

type ConversationResult struct {
	Channel     normalize.Channel `json:"channel"`
	WritePolicy WritePolicyInfo   `json:"write_policy,omitempty"`
}

type LeaveConversationResult struct {
	Channel     string          `json:"channel,omitempty"`
	WritePolicy WritePolicyInfo `json:"write_policy,omitempty"`
}

func (a *App) OpenConversation(ctx context.Context, params OpenConversationParams) (*ConversationResult, error) {
	policy, client, err := a.prepareWriteClient(ctx, "", params.WriteOptions)
	if err != nil {
		return nil, err
	}

	userIDs := compactStrings(params.Users)
	if len(userIDs) == 0 {
		return nil, fmt.Errorf("at least one user is required")
	}
	if params.DryRun {
		return &ConversationResult{WritePolicy: policy}, nil
	}

	channel, err := client.OpenConversation(ctx, slackclient.ConversationOpenParams{Users: userIDs})
	if err != nil {
		return nil, err
	}
	return conversationResult(ctx, client, channel, policy), nil
}

func (a *App) JoinConversation(ctx context.Context, params JoinConversationParams) (*ConversationResult, error) {
	policy, client, err := a.prepareWriteClient(ctx, params.Channel, params.WriteOptions)
	if err != nil {
		return nil, err
	}
	if params.DryRun {
		return &ConversationResult{
			Channel:     normalize.Channel{ID: strings.TrimSpace(params.Channel)},
			WritePolicy: policy,
		}, nil
	}

	channel, err := client.JoinConversation(ctx, strings.TrimSpace(params.Channel))
	if err != nil {
		return nil, err
	}
	return conversationResult(ctx, client, channel, policy), nil
}

func (a *App) LeaveConversation(ctx context.Context, params LeaveConversationParams) (*LeaveConversationResult, error) {
	policy, client, err := a.prepareWriteClient(ctx, params.Channel, params.WriteOptions)
	if err != nil {
		return nil, err
	}
	if params.DryRun {
		return &LeaveConversationResult{
			Channel:     strings.TrimSpace(params.Channel),
			WritePolicy: policy,
		}, nil
	}
	if err := client.LeaveConversation(ctx, strings.TrimSpace(params.Channel)); err != nil {
		return nil, err
	}
	return &LeaveConversationResult{
		Channel:     strings.TrimSpace(params.Channel),
		WritePolicy: policy,
	}, nil
}

func (a *App) CreateConversation(ctx context.Context, params CreateConversationParams) (*ConversationResult, error) {
	policy, client, err := a.prepareWriteClient(ctx, "", params.WriteOptions)
	if err != nil {
		return nil, err
	}
	if params.DryRun {
		channel := normalize.Channel{
			Name: strings.TrimSpace(params.Name),
			Kind: map[bool]string{true: "private_channel", false: "public_channel"}[params.IsPrivate],
		}
		return &ConversationResult{Channel: channel, WritePolicy: policy}, nil
	}

	channel, err := client.CreateConversation(ctx, slackclient.ConversationCreateParams{
		Name:      strings.TrimSpace(params.Name),
		IsPrivate: params.IsPrivate,
	})
	if err != nil {
		return nil, err
	}
	return conversationResult(ctx, client, channel, policy), nil
}

func (a *App) InviteToConversation(ctx context.Context, params InviteToConversationParams) (*ConversationResult, error) {
	policy, client, err := a.prepareWriteClient(ctx, params.Channel, params.WriteOptions)
	if err != nil {
		return nil, err
	}
	if params.DryRun {
		return &ConversationResult{
			Channel:     normalize.Channel{ID: strings.TrimSpace(params.Channel)},
			WritePolicy: policy,
		}, nil
	}

	channel, err := client.InviteToConversation(ctx, slackclient.ConversationInviteParams{
		Channel: strings.TrimSpace(params.Channel),
		UserIDs: compactStrings(params.UserIDs),
	})
	if err != nil {
		return nil, err
	}
	return conversationResult(ctx, client, channel, policy), nil
}

func conversationResult(ctx context.Context, client *slackclient.Client, channel *slackclient.SlackConversation, policy WritePolicyInfo) *ConversationResult {
	normalized := slackclient.NormalizeConversation(channel)
	enrichChannelLinks(&normalized, workspaceURL(ctx, client))
	return &ConversationResult{
		Channel:     normalized,
		WritePolicy: policy,
	}
}

func compactStrings(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}
