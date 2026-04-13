package service

import "github.com/PeterD1524/slack-user-mcp/internal/normalize"

func collectInlineImageFiles(parent *normalize.Message, replies []normalize.Message) []normalize.File {
	seen := make(map[string]struct{})
	images := make([]normalize.File, 0)

	appendMessageImages := func(message *normalize.Message) {
		if message == nil {
			return
		}
		for _, file := range message.Files {
			if !isImage(file.MimeType) {
				continue
			}
			key := firstNonEmpty(file.ID, file.Permalink, file.Name, file.Title)
			if key == "" {
				continue
			}
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			images = append(images, file)
		}
	}

	appendMessageImages(parent)
	for i := range replies {
		appendMessageImages(&replies[i])
	}

	return images
}
