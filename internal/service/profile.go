package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/PeterD1524/slack-user-mcp/internal/normalize"
	"github.com/PeterD1524/slack-user-mcp/internal/slackclient"
)

type SetProfileStatusParams struct {
	StatusText       string `json:"status_text,omitempty"`
	StatusEmoji      string `json:"status_emoji,omitempty"`
	StatusExpiration int64  `json:"status_expiration,omitempty"`
	WriteOptions
}

type SetProfileStatusResult struct {
	User        normalize.User  `json:"user"`
	WritePolicy WritePolicyInfo `json:"write_policy,omitempty"`
}

func (a *App) SetProfileStatus(ctx context.Context, params SetProfileStatusParams) (*SetProfileStatusResult, error) {
	policy, client, err := a.prepareWriteClient(ctx, "", params.WriteOptions)
	if err != nil {
		return nil, err
	}

	statusEmoji := strings.TrimSpace(params.StatusEmoji)
	if statusEmoji == "" && strings.TrimSpace(params.StatusText) == "" && params.StatusExpiration == 0 {
		statusEmoji = ""
	}
	if statusEmoji == "" && strings.TrimSpace(params.StatusText) != "" {
		return nil, fmt.Errorf("status_emoji is required when setting a non-empty status_text")
	}
	if params.DryRun {
		return &SetProfileStatusResult{
			User: normalize.User{
				StatusText:      strings.TrimSpace(params.StatusText),
				StatusEmoji:     statusEmoji,
				StatusExpiresAt: params.StatusExpiration,
			},
			WritePolicy: policy,
		}, nil
	}

	profile, err := client.SetProfileStatus(ctx, slackclient.ProfileStatusParams{
		StatusText:       strings.TrimSpace(params.StatusText),
		StatusEmoji:      statusEmoji,
		StatusExpiration: params.StatusExpiration,
	})
	if err != nil {
		return nil, err
	}

	user := normalize.User{
		StatusText:      profile.StatusText,
		StatusEmoji:     profile.StatusEmoji,
		StatusExpiresAt: profile.StatusExpiration,
	}
	return &SetProfileStatusResult{
		User:        user,
		WritePolicy: policy,
	}, nil
}
