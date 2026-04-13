package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/PeterD1524/slack-user-mcp/internal/auth"
	"github.com/PeterD1524/slack-user-mcp/internal/config"
)

func TestEvaluateWritePolicyConfirmMode(t *testing.T) {
	t.Parallel()

	app := New(config.Config{
		EnableWrite: true,
		WriteMode:   "confirm",
	}, auth.NewMemoryTokenStore())

	info, err := app.evaluateWritePolicy("C123", WriteOptions{DryRun: true})
	if err != nil {
		t.Fatalf("evaluateWritePolicy() error = %v", err)
	}
	if !info.RequiresConfirm {
		t.Fatalf("evaluateWritePolicy() RequiresConfirm = false, want true")
	}
	if info.Permitted {
		t.Fatalf("evaluateWritePolicy() Permitted = true, want false")
	}

	_, err = app.evaluateWritePolicy("C123", WriteOptions{})
	if !errors.Is(err, ErrWriteConfirmationRequired) {
		t.Fatalf("evaluateWritePolicy() error = %v, want %v", err, ErrWriteConfirmationRequired)
	}
}

func TestEvaluateWritePolicyDenylistDryRunPreview(t *testing.T) {
	t.Parallel()

	app := New(config.Config{
		EnableWrite:   true,
		WriteMode:     "on",
		WriteDenylist: []string{"C999"},
	}, auth.NewMemoryTokenStore())

	info, err := app.evaluateWritePolicy("C999", WriteOptions{DryRun: true})
	if err != nil {
		t.Fatalf("evaluateWritePolicy() error = %v", err)
	}
	if info.Permitted {
		t.Fatalf("evaluateWritePolicy() Permitted = true, want false")
	}
	if !strings.Contains(info.Reason, "DENYLIST") {
		t.Fatalf("evaluateWritePolicy() Reason = %q, want denylist hint", info.Reason)
	}
}

func TestReplyInThreadDryRunReturnsPreview(t *testing.T) {
	t.Parallel()

	app := New(config.Config{
		EnableWrite: true,
		WriteMode:   "confirm",
	}, auth.NewMemoryTokenStore())

	result, err := app.ReplyInThread(context.Background(), ReplyInThreadParams{
		Channel:      "C123",
		ThreadTS:     "1775994097.960829",
		Text:         "preview",
		WriteOptions: WriteOptions{DryRun: true},
	})
	if err != nil {
		t.Fatalf("ReplyInThread() error = %v", err)
	}
	if result.Channel != "C123" {
		t.Fatalf("ReplyInThread() Channel = %q, want %q", result.Channel, "C123")
	}
	if result.ThreadTS != "1775994097.960829" {
		t.Fatalf("ReplyInThread() ThreadTS = %q, want %q", result.ThreadTS, "1775994097.960829")
	}
	if !result.WritePolicy.DryRun {
		t.Fatalf("ReplyInThread() DryRun = false, want true")
	}
	if !result.WritePolicy.RequiresConfirm {
		t.Fatalf("ReplyInThread() RequiresConfirm = false, want true")
	}
}
