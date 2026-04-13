package service

import (
	"context"
	"net/url"
	"strings"

	"github.com/PeterD1524/slack-user-mcp/internal/normalize"
	"github.com/PeterD1524/slack-user-mcp/internal/slackclient"
)

func workspaceURL(ctx context.Context, client *slackclient.Client) string {
	authStatus, err := client.AuthTest(ctx)
	if err != nil {
		return ""
	}
	return canonicalWorkspaceURL(authStatus.URL)
}

func canonicalWorkspaceURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	return strings.TrimRight(raw, "/")
}

func channelPermalink(workspaceURL, channelID string) string {
	workspaceURL = canonicalWorkspaceURL(workspaceURL)
	channelID = strings.TrimSpace(channelID)
	if workspaceURL == "" || channelID == "" {
		return ""
	}
	return workspaceURL + "/archives/" + channelID
}

func userPermalink(workspaceURL, userID string) string {
	workspaceURL = canonicalWorkspaceURL(workspaceURL)
	userID = strings.TrimSpace(userID)
	if workspaceURL == "" || userID == "" {
		return ""
	}
	return workspaceURL + "/team/" + userID
}

func messagePermalink(workspaceURL, channelID, messageTS string) string {
	workspaceURL = canonicalWorkspaceURL(workspaceURL)
	channelID = strings.TrimSpace(channelID)
	messageTS = strings.TrimSpace(messageTS)
	if workspaceURL == "" || channelID == "" || messageTS == "" {
		return ""
	}
	return workspaceURL + "/archives/" + channelID + "/p" + strings.ReplaceAll(messageTS, ".", "")
}

func threadPermalink(workspaceURL, channelID, threadTS string) string {
	workspaceURL = canonicalWorkspaceURL(workspaceURL)
	channelID = strings.TrimSpace(channelID)
	threadTS = strings.TrimSpace(threadTS)
	if workspaceURL == "" || channelID == "" || threadTS == "" {
		return ""
	}
	return workspaceURL + "/archives/" + channelID + "/p" + strings.ReplaceAll(threadTS, ".", "") +
		"?thread_ts=" + url.QueryEscape(threadTS) + "&cid=" + url.QueryEscape(channelID)
}

func threadPermalinkFromMessageLink(permalink, channelID, threadTS string) string {
	permalink = strings.TrimSpace(permalink)
	if strings.Contains(permalink, "thread_ts=") {
		return permalink
	}
	if permalink == "" {
		return ""
	}
	idx := strings.Index(permalink, "/archives/")
	if idx < 0 {
		return ""
	}
	return threadPermalink(permalink[:idx], channelID, threadTS)
}

func enrichChannelLinks(channel *normalize.Channel, workspaceURL string) {
	if channel == nil {
		return
	}
	if channel.Permalink == "" {
		channel.Permalink = channelPermalink(workspaceURL, channel.ID)
	}
}

func enrichUserLinks(user *normalize.User, workspaceURL string) {
	if user == nil {
		return
	}
	if user.Permalink == "" {
		user.Permalink = userPermalink(workspaceURL, user.ID)
	}
}

func enrichMessageLinks(message *normalize.Message, workspaceURL string) {
	if message == nil {
		return
	}
	if message.ThreadTS == "" && message.ReplyCount > 0 {
		message.ThreadTS = message.TS
	}
	if message.Permalink == "" {
		message.Permalink = messagePermalink(workspaceURL, message.ChannelID, message.TS)
	}
	if message.ThreadPermalink == "" {
		message.ThreadPermalink = threadPermalink(workspaceURL, message.ChannelID, firstNonEmpty(message.ThreadTS, message.TS))
	}
}
