package service

import (
	"testing"

	"github.com/PeterD1524/slack-user-mcp/internal/normalize"
)

func TestCollectInlineImageFilesDeduplicatesAndFiltersNonImages(t *testing.T) {
	parent := &normalize.Message{
		Files: []normalize.File{
			{ID: "F1", MimeType: "image/png", Name: "one.png"},
			{ID: "F2", MimeType: "text/plain", Name: "notes.txt"},
		},
	}
	replies := []normalize.Message{
		{
			Files: []normalize.File{
				{ID: "F1", MimeType: "image/png", Name: "duplicate.png"},
				{ID: "F3", MimeType: "image/jpeg", Name: "two.jpg"},
			},
		},
	}

	got := collectInlineImageFiles(parent, replies)
	if len(got) != 2 {
		t.Fatalf("collectInlineImageFiles returned %d files, want 2", len(got))
	}
	if got[0].ID != "F1" {
		t.Fatalf("collectInlineImageFiles first ID = %q, want %q", got[0].ID, "F1")
	}
	if got[1].ID != "F3" {
		t.Fatalf("collectInlineImageFiles second ID = %q, want %q", got[1].ID, "F3")
	}
}
