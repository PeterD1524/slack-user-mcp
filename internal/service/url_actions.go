package service

import (
	"context"
	"fmt"
	"strings"
)

type ReplyURLParams struct {
	URL            string `json:"url"`
	Text           string `json:"text"`
	ReplyBroadcast bool   `json:"reply_broadcast,omitempty"`
	WriteOptions
}

type ReactURLParams struct {
	URL  string `json:"url"`
	Name string `json:"name"`
	WriteOptions
}

type EditURLParams struct {
	URL  string `json:"url"`
	Text string `json:"text"`
	WriteOptions
}

type DeleteURLParams struct {
	URL string `json:"url"`
	WriteOptions
}

type ReplyURLResult struct {
	Resolved ResolveURLResult `json:"resolved"`
	SendResult
}

type ReactURLResult struct {
	Resolved ResolveURLResult `json:"resolved"`
	ReactionResult
}

type EditURLResult struct {
	Resolved ResolveURLResult `json:"resolved"`
	UpdateMessageResult
}

type DeleteURLResult struct {
	Resolved ResolveURLResult `json:"resolved"`
	DeleteMessageResult
}

func (a *App) ReplyURL(ctx context.Context, params ReplyURLParams) (*ReplyURLResult, error) {
	resolved, err := a.resolveMessageURL(ctx, params.URL)
	if err != nil {
		return nil, err
	}

	result, err := a.ReplyInThread(ctx, ReplyInThreadParams{
		Channel:        resolved.ChannelID,
		ThreadTS:       firstNonEmpty(resolved.ThreadTS, resolved.MessageTS),
		Text:           params.Text,
		ReplyBroadcast: params.ReplyBroadcast,
		WriteOptions:   params.WriteOptions,
	})
	if err != nil {
		return nil, err
	}

	return &ReplyURLResult{
		Resolved:   *resolved,
		SendResult: *result,
	}, nil
}

func (a *App) ReactURL(ctx context.Context, params ReactURLParams) (*ReactURLResult, error) {
	resolved, err := a.resolveMessageURL(ctx, params.URL)
	if err != nil {
		return nil, err
	}

	result, err := a.AddReaction(ctx, ReactionParams{
		Channel:      resolved.ChannelID,
		TS:           resolved.MessageTS,
		Name:         params.Name,
		WriteOptions: params.WriteOptions,
	})
	if err != nil {
		return nil, err
	}

	return &ReactURLResult{
		Resolved:       *resolved,
		ReactionResult: *result,
	}, nil
}

func (a *App) EditURL(ctx context.Context, params EditURLParams) (*EditURLResult, error) {
	resolved, err := a.resolveMessageURL(ctx, params.URL)
	if err != nil {
		return nil, err
	}

	result, err := a.UpdateMessage(ctx, UpdateMessageParams{
		Channel:      resolved.ChannelID,
		TS:           resolved.MessageTS,
		Text:         params.Text,
		WriteOptions: params.WriteOptions,
	})
	if err != nil {
		return nil, err
	}

	return &EditURLResult{
		Resolved:            *resolved,
		UpdateMessageResult: *result,
	}, nil
}

func (a *App) DeleteURL(ctx context.Context, params DeleteURLParams) (*DeleteURLResult, error) {
	resolved, err := a.resolveMessageURL(ctx, params.URL)
	if err != nil {
		return nil, err
	}

	result, err := a.DeleteMessage(ctx, DeleteMessageParams{
		Channel:      resolved.ChannelID,
		TS:           resolved.MessageTS,
		WriteOptions: params.WriteOptions,
	})
	if err != nil {
		return nil, err
	}

	return &DeleteURLResult{
		Resolved:            *resolved,
		DeleteMessageResult: *result,
	}, nil
}

func (a *App) resolveMessageURL(ctx context.Context, raw string) (*ResolveURLResult, error) {
	resolved, err := a.ResolveURL(ctx, ResolveURLParams{URL: raw})
	if err != nil {
		return nil, err
	}

	if resolved.Kind != "message" {
		return nil, fmt.Errorf("slack URL kind %q is not a message permalink", strings.TrimSpace(resolved.Kind))
	}
	if strings.TrimSpace(resolved.ChannelID) == "" || strings.TrimSpace(resolved.MessageTS) == "" {
		return nil, fmt.Errorf("slack message permalink did not resolve to channel_id and ts")
	}

	return resolved, nil
}
