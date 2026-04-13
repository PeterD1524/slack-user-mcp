package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/PeterD1524/slack-user-mcp/internal/auth"
	"github.com/PeterD1524/slack-user-mcp/internal/slackclient"
)

var ErrWriteConfirmationRequired = errors.New("Slack write confirmation required; re-run with confirm=true or dry_run=true")

type WriteOptions struct {
	Confirm bool `json:"confirm,omitempty"`
	DryRun  bool `json:"dry_run,omitempty"`
}

type WritePolicyInfo struct {
	Mode            string `json:"mode,omitempty"`
	DryRun          bool   `json:"dry_run,omitempty"`
	Confirm         bool   `json:"confirm,omitempty"`
	RequiresConfirm bool   `json:"requires_confirm,omitempty"`
	Permitted       bool   `json:"permitted,omitempty"`
	Reason          string `json:"reason,omitempty"`
}

func (a *App) evaluateWritePolicy(channelID string, options WriteOptions) (WritePolicyInfo, error) {
	info := WritePolicyInfo{
		Mode:    a.cfg.EffectiveWriteMode(),
		DryRun:  options.DryRun,
		Confirm: options.Confirm,
	}

	if info.Mode == "off" {
		info.Reason = ErrWriteDisabled.Error()
		if options.DryRun {
			return info, nil
		}
		return info, ErrWriteDisabled
	}

	allowed, reason := a.cfg.ChannelWritePolicy(channelID)
	if !allowed {
		info.Reason = reason
		if options.DryRun {
			return info, nil
		}
		return info, fmt.Errorf("%s", reason)
	}

	if info.Mode == "confirm" && !options.Confirm {
		info.RequiresConfirm = true
		info.Reason = ErrWriteConfirmationRequired.Error()
		if options.DryRun {
			return info, nil
		}
		return info, ErrWriteConfirmationRequired
	}

	info.Permitted = true
	return info, nil
}

func (a *App) prepareWriteClient(ctx context.Context, channelID string, options WriteOptions) (WritePolicyInfo, *slackclient.Client, error) {
	info, err := a.evaluateWritePolicy(channelID, options)
	if err != nil {
		return info, nil, err
	}
	if options.DryRun {
		return info, nil, nil
	}

	token, err := a.token(ctx)
	if err != nil {
		return info, nil, err
	}
	return info, slackclient.New(token.AccessToken), nil
}

func (a *App) prepareWriteToken(ctx context.Context, channelID string, options WriteOptions) (WritePolicyInfo, *auth.Token, error) {
	info, err := a.evaluateWritePolicy(channelID, options)
	if err != nil {
		return info, nil, err
	}
	if options.DryRun {
		return info, nil, nil
	}

	token, err := a.token(ctx)
	if err != nil {
		return info, nil, err
	}
	return info, token, nil
}
