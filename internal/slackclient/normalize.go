package slackclient

import (
	"strings"

	"github.com/PeterD1524/slack-user-mcp/internal/normalize"
)

func NormalizeConversation(channel *SlackConversation) normalize.Channel {
	if channel == nil {
		return normalize.Channel{}
	}

	kind := "public_channel"
	switch {
	case channel.IsIM:
		kind = "im"
	case channel.IsMpIM:
		kind = "mpim"
	case channel.IsPrivate || channel.IsGroup:
		kind = "private_channel"
	}

	return normalize.Channel{
		TeamID:        "",
		ID:            channel.ID,
		Name:          channel.Name,
		Topic:         channel.Topic.Value,
		Purpose:       channel.Purpose.Value,
		Kind:          kind,
		CreatorUserID: channel.Creator,
		Created:       channel.Created,
		Updated:       channel.Updated,
		IsArchived:    channel.IsArchived,
		IsShared:      channel.IsShared,
		IsExtShared:   channel.IsExtShared,
		IsOrgShared:   channel.IsOrgShared,
		SharedTeamIDs: append([]string(nil), channel.SharedTeamIDs...),
	}
}

func NormalizeMessage(channel normalize.Channel, message SlackMessage) normalize.Message {
	return normalize.Message{
		Type:               message.Type,
		Subtype:            message.Subtype,
		TS:                 message.TS,
		ThreadTS:           message.ThreadTS,
		ChannelID:          channel.ID,
		ChannelName:        channel.Name,
		ChannelKind:        channel.Kind,
		ChannelIsExtShared: channel.IsExtShared,
		UserID:             firstNonEmpty(message.User, message.BotID),
		IsAuthorBot:        message.BotID != "",
		ReplyCount:         message.ReplyCount,
		Text:               message.Text,
		Files:              normalizeFiles(message.Files),
		Reactions:          normalizeReactions(message.Reactions),
	}
}

func NormalizeHuddle(room *SlackHuddleRoom, summaryFileID, transcriptFileID string) normalize.Huddle {
	if room == nil {
		return normalize.Huddle{
			SummaryFileID:    strings.TrimSpace(summaryFileID),
			TranscriptFileID: strings.TrimSpace(transcriptFileID),
		}
	}

	participantUserIDs := append([]string(nil), room.ParticipantHistory...)
	return normalize.Huddle{
		ID:                     room.ID,
		ChannelID:              firstNonEmpty(firstNonEmptySlice(room.Channels...), ""),
		ThreadTS:               room.ThreadRootTS,
		CanvasThreadTS:         room.CanvasThreadTS,
		HuddleLink:             room.HuddleLink,
		CallFamily:             room.CallFamily,
		CreatedByUserID:        room.CreatedBy,
		StartedAt:              room.DateStart,
		EndedAt:                room.DateEnd,
		HasEnded:               room.HasEnded,
		IsDMCall:               room.IsDMCall,
		IsScheduled:            room.IsScheduled,
		ParticipantUserIDs:     participantUserIDs,
		ParticipantCount:       len(participantUserIDs),
		RecordingTranscript:    room.Recording.Transcript,
		RecordingSummary:       room.Recording.Summary,
		RecordingSummaryStatus: room.Recording.SummaryStatus,
		RecordingUserID:        room.Recording.RecordingUser,
		Locale:                 room.Locale,
		BackgroundID:           room.BackgroundID,
		CanvasBackground:       room.CanvasBackground,
		SummaryFileID:          strings.TrimSpace(summaryFileID),
		TranscriptFileID:       strings.TrimSpace(transcriptFileID),
		AttachedFileIDs:        append([]string(nil), room.AttachedFileIDs...),
	}
}

func NormalizeSearchMessage(match SlackSearchMessage) normalize.Message {
	channel := NormalizeConversation(&match.Channel)
	return normalize.Message{
		Type:               match.Type,
		Subtype:            match.Subtype,
		TS:                 match.TS,
		ThreadTS:           firstNonEmpty(match.ThreadTS, match.TS),
		ChannelID:          channel.ID,
		ChannelName:        channel.Name,
		ChannelKind:        channel.Kind,
		ChannelIsExtShared: channel.IsExtShared,
		UserID:             match.User,
		UserName:           match.Username,
		Text:               match.Text,
		Files:              normalizeFiles(match.Files),
		Reactions:          normalizeReactions(match.Reactions),
		Permalink:          match.Permalink,
	}
}

func normalizeFiles(files []SlackFile) []normalize.File {
	if len(files) == 0 {
		return nil
	}
	out := make([]normalize.File, 0, len(files))
	for _, file := range files {
		out = append(out, NormalizeFile(file))
	}
	return out
}

func NormalizeFile(file SlackFile) normalize.File {
	transcriptLineCount := 0
	transcriptChannelID := ""
	transcriptStart := int64(0)
	transcriptEnd := int64(0)
	if file.HuddleTranscription != nil {
		transcriptLineCount = len(file.HuddleTranscription.Lines)
		transcriptChannelID = file.HuddleTranscription.ChannelID
		transcriptStart = file.HuddleTranscription.DateStart
		transcriptEnd = file.HuddleTranscription.DateEnd
	}

	return normalize.File{
		ID:                     file.ID,
		Name:                   file.Name,
		Title:                  file.Title,
		MimeType:               file.MimeType,
		FileType:               file.FileType,
		PrettyType:             file.PrettyType,
		Size:                   file.Size,
		Created:                file.Created,
		Uploader:               file.User,
		Mode:                   file.Mode,
		IsExternal:             file.IsExternal,
		Permalink:              file.Permalink,
		Preview:                file.Preview,
		HasPrivateURL:          file.URLPrivate != "" || file.URLPrivateDownload != "",
		IsHuddleCanvas:         file.IsHuddleCanvas,
		IsHuddleTranscript:     file.HuddleTranscription != nil || file.FileType == "huddle_transcript",
		HuddleSummaryID:        file.HuddleSummaryID,
		HuddleTranscriptFileID: file.HuddleTranscriptFileID,
		QuipThreadID:           file.QuipThreadID,
		TranscriptChannelID:    transcriptChannelID,
		TranscriptStart:        transcriptStart,
		TranscriptEnd:          transcriptEnd,
		TranscriptLineCount:    transcriptLineCount,
		Channels:               append([]string(nil), file.Channels...),
		Groups:                 append([]string(nil), file.Groups...),
		IMs:                    append([]string(nil), file.IMs...),
	}
}

func NormalizeUser(user SlackUser) normalize.User {
	return normalize.User{
		ID:              user.ID,
		Name:            user.Name,
		RealName:        firstNonEmpty(user.Profile.RealName, user.RealName),
		DisplayName:     user.Profile.DisplayName,
		Email:           user.Profile.Email,
		Title:           user.Profile.Title,
		Timezone:        user.TZ,
		StatusText:      user.Profile.StatusText,
		StatusEmoji:     user.Profile.StatusEmoji,
		StatusExpiresAt: user.Profile.StatusExpiration,
		ProfileImageURL: firstNonEmpty(user.Profile.Image512, user.Profile.Image192, user.Profile.Image72),
		IsBot:           user.IsBot,
		IsDeleted:       user.Deleted,
		IsStranger:      user.IsStranger,
	}
}

func NormalizeAssistantSearchMessage(match AssistantSearchMessage) normalize.Message {
	threadTS := firstNonEmpty(threadTSFromPermalink(match.Permalink), match.MessageTS)
	return normalize.Message{
		TS:              match.MessageTS,
		ThreadTS:        threadTS,
		ChannelID:       match.ChannelID,
		ChannelName:     match.ChannelName,
		TeamID:          match.TeamID,
		UserID:          match.AuthorUserID,
		UserName:        match.AuthorName,
		IsAuthorBot:     match.IsAuthorBot,
		ReplyCount:      match.ReplyCount,
		Text:            match.Content,
		Permalink:       match.Permalink,
		ThreadPermalink: threadPermalinkFromSearchPermalink(match.Permalink, match.ChannelID, threadTS),
	}
}

func NormalizeAssistantSearchChannel(channel AssistantSearchChannel) normalize.Channel {
	return normalize.Channel{
		TeamID:        channel.TeamID,
		ID:            channelIDFromPermalink(channel.Permalink),
		Name:          channel.Name,
		Topic:         channel.Topic,
		Purpose:       channel.Purpose,
		Kind:          channel.ChannelType,
		Permalink:     channel.Permalink,
		CreatorUserID: channel.CreatorUserID,
		CreatorName:   channel.CreatorName,
		Created:       channel.DateCreated,
		Updated:       channel.DateUpdated,
		IsArchived:    channel.IsArchived,
	}
}

func NormalizeAssistantSearchUser(user AssistantSearchUser) normalize.User {
	return normalize.User{
		ID:              user.UserID,
		Name:            user.FullName,
		RealName:        user.FullName,
		Email:           user.Email,
		Title:           user.Title,
		Timezone:        user.Timezone,
		Permalink:       user.Permalink,
		ProfileImageURL: user.ProfilePicPermalink,
	}
}

func normalizeReactions(reactions []SlackReaction) []normalize.Reaction {
	if len(reactions) == 0 {
		return nil
	}
	out := make([]normalize.Reaction, 0, len(reactions))
	for _, reaction := range reactions {
		out = append(out, normalize.Reaction{
			Name:  reaction.Name,
			Count: reaction.Count,
		})
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func firstNonEmptySlice(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return ""
}

func channelIDFromPermalink(permalink string) string {
	permalink = strings.TrimSpace(permalink)
	if permalink == "" {
		return ""
	}

	const marker = "/archives/"
	idx := strings.Index(permalink, marker)
	if idx < 0 {
		return ""
	}
	rest := permalink[idx+len(marker):]
	slash := strings.Index(rest, "/")
	if slash >= 0 {
		rest = rest[:slash]
	}
	return strings.TrimSpace(rest)
}

func threadTSFromPermalink(permalink string) string {
	permalink = strings.TrimSpace(permalink)
	if permalink == "" {
		return ""
	}

	marker := "thread_ts="
	idx := strings.Index(permalink, marker)
	if idx < 0 {
		return ""
	}
	rest := permalink[idx+len(marker):]
	if amp := strings.Index(rest, "&"); amp >= 0 {
		rest = rest[:amp]
	}
	return strings.TrimSpace(rest)
}

func threadPermalinkFromSearchPermalink(permalink, channelID, threadTS string) string {
	if strings.Contains(permalink, "thread_ts=") {
		return permalink
	}
	if permalink == "" || channelID == "" || threadTS == "" {
		return ""
	}
	idx := strings.Index(permalink, "/archives/")
	if idx < 0 {
		return ""
	}
	base := strings.TrimSuffix(permalink[:idx], "/")
	return buildThreadPermalink(base, channelID, threadTS)
}

func buildThreadPermalink(workspaceURL, channelID, threadTS string) string {
	workspaceURL = strings.TrimRight(strings.TrimSpace(workspaceURL), "/")
	channelID = strings.TrimSpace(channelID)
	threadTS = strings.TrimSpace(threadTS)
	if workspaceURL == "" || channelID == "" || threadTS == "" {
		return ""
	}
	return workspaceURL + "/archives/" + channelID + "/p" + strings.ReplaceAll(threadTS, ".", "") + "?thread_ts=" + threadTS + "&cid=" + channelID
}
