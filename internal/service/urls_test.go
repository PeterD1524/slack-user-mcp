package service

import "testing"

func TestParseSlackURLWorkspaceMessage(t *testing.T) {
	t.Parallel()

	result, err := parseSlackURL("https://example-workspace.slack.com/archives/C12345678/p1758848458109259?thread_ts=1758848458.109259&cid=C12345678")
	if err != nil {
		t.Fatalf("parseSlackURL() failed: %v", err)
	}
	if result.Kind != "message" || result.ChannelID != "C12345678" || result.MessageTS != "1758848458.109259" || result.ThreadTS != "1758848458.109259" {
		t.Fatalf("parseSlackURL() = %#v", result)
	}
}

func TestParseSlackURLDocs(t *testing.T) {
	t.Parallel()

	result, err := parseSlackURL("https://example-workspace.slack.com/docs/T12345678/F12345678")
	if err != nil {
		t.Fatalf("parseSlackURL() failed: %v", err)
	}
	if result.Kind != "canvas" || result.TeamID != "T12345678" || result.FileID != "F12345678" {
		t.Fatalf("parseSlackURL() = %#v", result)
	}
}

func TestParseSlackURLAppUnifiedFilesDoc(t *testing.T) {
	t.Parallel()

	result, err := parseSlackURL("https://app.slack.com/client/T12345678/unified-files/doc/F12345678")
	if err != nil {
		t.Fatalf("parseSlackURL() failed: %v", err)
	}
	if result.Kind != "canvas" || result.TeamID != "T12345678" || result.FileID != "F12345678" {
		t.Fatalf("parseSlackURL() = %#v", result)
	}
}

func TestParseSlackURLFile(t *testing.T) {
	t.Parallel()

	result, err := parseSlackURL("https://example-workspace.slack.com/files/U12345678/F12345679/example.txt")
	if err != nil {
		t.Fatalf("parseSlackURL() failed: %v", err)
	}
	if result.Kind != "file" || result.FileID != "F12345679" {
		t.Fatalf("parseSlackURL() = %#v", result)
	}
}

func TestParseSlackURLUser(t *testing.T) {
	t.Parallel()

	result, err := parseSlackURL("https://example-workspace.slack.com/team/U12345678")
	if err != nil {
		t.Fatalf("parseSlackURL() failed: %v", err)
	}
	if result.Kind != "user" || result.UserID != "U12345678" {
		t.Fatalf("parseSlackURL() = %#v", result)
	}
}
