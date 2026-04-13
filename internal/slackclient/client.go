package slackclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const apiBaseURL = "https://slack.com/api/"

var (
	ErrRateLimited = errors.New("slack api rate limited")
	ErrSlackAPI    = errors.New("slack api error")
)

type Client struct {
	token      string
	httpClient *http.Client
	baseURL    string
}

type APIError struct {
	Method     string
	Code       string
	StatusCode int
	RetryAfter int
}

func (e *APIError) Error() string {
	parts := []string{ErrSlackAPI.Error()}
	if e.Method != "" {
		parts = append(parts, e.Method)
	}
	if e.Code != "" {
		parts = append(parts, e.Code)
	}
	if e.StatusCode != 0 {
		parts = append(parts, fmt.Sprintf("status=%d", e.StatusCode))
	}
	if e.RetryAfter != 0 {
		parts = append(parts, fmt.Sprintf("retry_after=%ds", e.RetryAfter))
	}
	return strings.Join(parts, ": ")
}

func (e *APIError) Unwrap() error {
	if e.RetryAfter > 0 {
		return ErrRateLimited
	}
	return ErrSlackAPI
}

type AuthTestResponse struct {
	OK      bool   `json:"ok"`
	URL     string `json:"url,omitempty"`
	Team    string `json:"team,omitempty"`
	User    string `json:"user,omitempty"`
	TeamID  string `json:"team_id,omitempty"`
	UserID  string `json:"user_id,omitempty"`
	BotID   string `json:"bot_id,omitempty"`
	Error   string `json:"error,omitempty"`
	Warning string `json:"warning,omitempty"`
}

type conversationInfoResponse struct {
	OK      bool              `json:"ok"`
	Channel SlackConversation `json:"channel"`
	Error   string            `json:"error,omitempty"`
	Meta    responseMetadata  `json:"response_metadata,omitempty"`
}

type conversationRepliesResponse struct {
	OK       bool             `json:"ok"`
	Messages []SlackMessage   `json:"messages,omitempty"`
	HasMore  bool             `json:"has_more,omitempty"`
	Meta     responseMetadata `json:"response_metadata,omitempty"`
	Error    string           `json:"error,omitempty"`
}

type conversationHistoryResponse struct {
	OK       bool             `json:"ok"`
	Messages []SlackMessage   `json:"messages,omitempty"`
	HasMore  bool             `json:"has_more,omitempty"`
	Meta     responseMetadata `json:"response_metadata,omitempty"`
	Error    string           `json:"error,omitempty"`
}

type conversationsListResponse struct {
	OK       bool                `json:"ok"`
	Channels []SlackConversation `json:"channels,omitempty"`
	Meta     responseMetadata    `json:"response_metadata,omitempty"`
	Error    string              `json:"error,omitempty"`
}

type filesListResponse struct {
	OK     bool        `json:"ok"`
	Files  []SlackFile `json:"files,omitempty"`
	Paging SlackPaging `json:"paging,omitempty"`
	Error  string      `json:"error,omitempty"`
}

type usersListResponse struct {
	OK      bool             `json:"ok"`
	Members []SlackUser      `json:"members,omitempty"`
	Meta    responseMetadata `json:"response_metadata,omitempty"`
	Error   string           `json:"error,omitempty"`
}

type userInfoResponse struct {
	OK    bool      `json:"ok"`
	User  SlackUser `json:"user"`
	Error string    `json:"error,omitempty"`
}

type searchMessagesResponse struct {
	OK       bool                    `json:"ok"`
	Messages searchMessagesContainer `json:"messages"`
	Error    string                  `json:"error,omitempty"`
}

type searchMessagesContainer struct {
	Matches []SlackSearchMessage `json:"matches,omitempty"`
	Total   int                  `json:"total,omitempty"`
}

type fileInfoResponse struct {
	OK    bool      `json:"ok"`
	File  SlackFile `json:"file"`
	Error string    `json:"error,omitempty"`
}

type GetFileInfoParams struct {
	FileID               string
	IncludeTranscription bool
	Page                 int
	Count                int
	Truncate             *bool
}

type postMessageResponse struct {
	OK      bool         `json:"ok"`
	Channel string       `json:"channel,omitempty"`
	TS      string       `json:"ts,omitempty"`
	Message SlackMessage `json:"message,omitempty"`
	Error   string       `json:"error,omitempty"`
}

type updateMessageResponse struct {
	OK      bool         `json:"ok"`
	Channel string       `json:"channel,omitempty"`
	TS      string       `json:"ts,omitempty"`
	Text    string       `json:"text,omitempty"`
	Message SlackMessage `json:"message,omitempty"`
	Error   string       `json:"error,omitempty"`
}

type deleteMessageResponse struct {
	OK      bool   `json:"ok"`
	Channel string `json:"channel,omitempty"`
	TS      string `json:"ts,omitempty"`
	Error   string `json:"error,omitempty"`
}

type reactionResponse struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

type conversationActionResponse struct {
	OK      bool              `json:"ok"`
	Already bool              `json:"already_open,omitempty"`
	NoOp    bool              `json:"no_op,omitempty"`
	Warning string            `json:"warning,omitempty"`
	Channel SlackConversation `json:"channel"`
	Error   string            `json:"error,omitempty"`
}

type conversationLeaveResponse struct {
	OK            bool   `json:"ok"`
	NotInChannel  bool   `json:"not_in_channel,omitempty"`
	Channel       string `json:"channel,omitempty"`
	Error         string `json:"error,omitempty"`
	ResponseError string `json:"response_metadata,omitempty"`
}

type scheduleMessageResponse struct {
	OK                 bool   `json:"ok"`
	Channel            string `json:"channel,omitempty"`
	TS                 string `json:"ts,omitempty"`
	ScheduledMessageID string `json:"scheduled_message_id,omitempty"`
	PostAt             int64  `json:"post_at,omitempty"`
	Error              string `json:"error,omitempty"`
}

type deleteScheduledMessageResponse struct {
	OK                 bool   `json:"ok"`
	Channel            string `json:"channel,omitempty"`
	ScheduledMessageID string `json:"scheduled_message_id,omitempty"`
	Error              string `json:"error,omitempty"`
}

type profileSetResponse struct {
	OK      bool             `json:"ok"`
	Profile SlackUserProfile `json:"profile"`
	Error   string           `json:"error,omitempty"`
}

type getUploadURLExternalResponse struct {
	OK        bool   `json:"ok"`
	UploadURL string `json:"upload_url,omitempty"`
	FileID    string `json:"file_id,omitempty"`
	Error     string `json:"error,omitempty"`
}

type completeUploadExternalResponse struct {
	OK    bool        `json:"ok"`
	Files []SlackFile `json:"files,omitempty"`
	Error string      `json:"error,omitempty"`
}

type getPermalinkResponse struct {
	OK        bool   `json:"ok"`
	Permalink string `json:"permalink,omitempty"`
	Error     string `json:"error,omitempty"`
}

type responseMetadata struct {
	NextCursor string `json:"next_cursor,omitempty"`
}

type SlackPaging struct {
	Count int `json:"count,omitempty"`
	Page  int `json:"page,omitempty"`
	Pages int `json:"pages,omitempty"`
	Total int `json:"total,omitempty"`
}

type SlackConversation struct {
	ID            string            `json:"id,omitempty"`
	Name          string            `json:"name,omitempty"`
	Creator       string            `json:"creator,omitempty"`
	Created       int64             `json:"created,omitempty"`
	Updated       int64             `json:"updated,omitempty"`
	IsArchived    bool              `json:"is_archived,omitempty"`
	IsChannel     bool              `json:"is_channel,omitempty"`
	IsGroup       bool              `json:"is_group,omitempty"`
	IsIM          bool              `json:"is_im,omitempty"`
	IsMpIM        bool              `json:"is_mpim,omitempty"`
	IsPrivate     bool              `json:"is_private,omitempty"`
	IsShared      bool              `json:"is_shared,omitempty"`
	IsExtShared   bool              `json:"is_ext_shared,omitempty"`
	IsOrgShared   bool              `json:"is_org_shared,omitempty"`
	SharedTeamIDs []string          `json:"shared_team_ids,omitempty"`
	Topic         conversationTopic `json:"topic,omitempty"`
	Purpose       conversationTopic `json:"purpose,omitempty"`
}

type conversationTopic struct {
	Value string `json:"value,omitempty"`
}

type SlackMessage struct {
	Type       string           `json:"type,omitempty"`
	Subtype    string           `json:"subtype,omitempty"`
	User       string           `json:"user,omitempty"`
	BotID      string           `json:"bot_id,omitempty"`
	Text       string           `json:"text,omitempty"`
	TS         string           `json:"ts,omitempty"`
	ThreadTS   string           `json:"thread_ts,omitempty"`
	ReplyCount int              `json:"reply_count,omitempty"`
	Files      []SlackFile      `json:"files,omitempty"`
	Reactions  []SlackReaction  `json:"reactions,omitempty"`
	Room       *SlackHuddleRoom `json:"room,omitempty"`
}

type SlackReaction struct {
	Name  string `json:"name,omitempty"`
	Count int    `json:"count,omitempty"`
}

type SlackFile struct {
	ID                     string                    `json:"id,omitempty"`
	Created                int64                     `json:"created,omitempty"`
	Name                   string                    `json:"name,omitempty"`
	Title                  string                    `json:"title,omitempty"`
	MimeType               string                    `json:"mimetype,omitempty"`
	FileType               string                    `json:"filetype,omitempty"`
	PrettyType             string                    `json:"pretty_type,omitempty"`
	User                   string                    `json:"user,omitempty"`
	Size                   int64                     `json:"size,omitempty"`
	Mode                   string                    `json:"mode,omitempty"`
	IsExternal             bool                      `json:"is_external,omitempty"`
	Preview                string                    `json:"preview,omitempty"`
	Permalink              string                    `json:"permalink,omitempty"`
	Channels               []string                  `json:"channels,omitempty"`
	Groups                 []string                  `json:"groups,omitempty"`
	IMs                    []string                  `json:"ims,omitempty"`
	URLPrivate             string                    `json:"url_private,omitempty"`
	URLPrivateDownload     string                    `json:"url_private_download,omitempty"`
	IsHuddleCanvas         bool                      `json:"is_huddle_canvas,omitempty"`
	HuddleSummaryID        string                    `json:"huddle_summary_id,omitempty"`
	HuddleTranscriptFileID string                    `json:"huddle_transcript_file_id,omitempty"`
	QuipThreadID           string                    `json:"quip_thread_id,omitempty"`
	HuddleTranscription    *SlackHuddleTranscription `json:"huddle_transcription,omitempty"`
}

type SlackHuddleRoom struct {
	ID                 string               `json:"id,omitempty"`
	CreatedBy          string               `json:"created_by,omitempty"`
	DateStart          int64                `json:"date_start,omitempty"`
	DateEnd            int64                `json:"date_end,omitempty"`
	CanvasThreadTS     string               `json:"canvas_thread_ts,omitempty"`
	ThreadRootTS       string               `json:"thread_root_ts,omitempty"`
	Channels           []string             `json:"channels,omitempty"`
	HasEnded           bool                 `json:"has_ended,omitempty"`
	HuddleLink         string               `json:"huddle_link,omitempty"`
	IsDMCall           bool                 `json:"is_dm_call,omitempty"`
	IsScheduled        bool                 `json:"is_scheduled,omitempty"`
	ParticipantHistory []string             `json:"participant_history,omitempty"`
	Recording          SlackHuddleRecording `json:"recording,omitempty"`
	Locale             string               `json:"locale,omitempty"`
	BackgroundID       string               `json:"background_id,omitempty"`
	CanvasBackground   string               `json:"canvas_background,omitempty"`
	TranscriptFileID   string               `json:"transcript_file_id,omitempty"`
	AttachedFileIDs    []string             `json:"attached_file_ids,omitempty"`
	CallFamily         string               `json:"call_family,omitempty"`
}

type SlackHuddleRecording struct {
	Transcript    bool   `json:"transcript,omitempty"`
	Summary       bool   `json:"summary,omitempty"`
	SummaryStatus string `json:"summary_status,omitempty"`
	RecordingUser string `json:"recording_user,omitempty"`
}

type SlackHuddleTranscription struct {
	ChannelID               string                           `json:"channel_id,omitempty"`
	DateStart               int64                            `json:"date_start,omitempty"`
	DateEnd                 int64                            `json:"date_end,omitempty"`
	Lines                   []SlackHuddleTranscriptLine      `json:"lines,omitempty"`
	TranscriptionTimeRanges []SlackHuddleTranscriptionWindow `json:"transcription_time_ranges,omitempty"`
}

type SlackHuddleTranscriptLine struct {
	Contents    string `json:"contents,omitempty"`
	StartTimeMS int64  `json:"start_time_ms,omitempty"`
	LineID      string `json:"line_id,omitempty"`
	UserID      string `json:"user_id,omitempty"`
}

type SlackHuddleTranscriptionWindow struct {
	StartTS string `json:"start_ts,omitempty"`
	StopTS  string `json:"stop_ts,omitempty"`
}

type SlackUser struct {
	ID         string           `json:"id,omitempty"`
	Name       string           `json:"name,omitempty"`
	RealName   string           `json:"real_name,omitempty"`
	TZ         string           `json:"tz,omitempty"`
	Deleted    bool             `json:"deleted,omitempty"`
	IsBot      bool             `json:"is_bot,omitempty"`
	IsStranger bool             `json:"is_stranger,omitempty"`
	Profile    SlackUserProfile `json:"profile,omitempty"`
}

type SlackUserProfile struct {
	RealName         string `json:"real_name,omitempty"`
	DisplayName      string `json:"display_name,omitempty"`
	Email            string `json:"email,omitempty"`
	Title            string `json:"title,omitempty"`
	StatusText       string `json:"status_text,omitempty"`
	StatusEmoji      string `json:"status_emoji,omitempty"`
	StatusExpiration int64  `json:"status_expiration,omitempty"`
	Image72          string `json:"image_72,omitempty"`
	Image192         string `json:"image_192,omitempty"`
	Image512         string `json:"image_512,omitempty"`
}

type SlackSearchMessage struct {
	Type      string            `json:"type,omitempty"`
	Subtype   string            `json:"subtype,omitempty"`
	User      string            `json:"user,omitempty"`
	Username  string            `json:"username,omitempty"`
	Text      string            `json:"text,omitempty"`
	TS        string            `json:"ts,omitempty"`
	ThreadTS  string            `json:"thread_ts,omitempty"`
	Files     []SlackFile       `json:"files,omitempty"`
	Reactions []SlackReaction   `json:"reactions,omitempty"`
	Permalink string            `json:"permalink,omitempty"`
	Channel   SlackConversation `json:"channel,omitempty"`
}

type assistantSearchContextResponse struct {
	OK               bool                   `json:"ok"`
	Results          assistantSearchResults `json:"results"`
	ResponseMetadata responseMetadata       `json:"response_metadata,omitempty"`
	Error            string                 `json:"error,omitempty"`
}

type assistantSearchResults struct {
	Messages []AssistantSearchMessage `json:"messages,omitempty"`
	Channels []AssistantSearchChannel `json:"channels,omitempty"`
	Users    []AssistantSearchUser    `json:"users,omitempty"`
}

type AssistantSearchMessage struct {
	AuthorName   string `json:"author_name,omitempty"`
	AuthorUserID string `json:"author_user_id,omitempty"`
	TeamID       string `json:"team_id,omitempty"`
	ChannelID    string `json:"channel_id,omitempty"`
	ChannelName  string `json:"channel_name,omitempty"`
	MessageTS    string `json:"message_ts,omitempty"`
	Content      string `json:"content,omitempty"`
	IsAuthorBot  bool   `json:"is_author_bot,omitempty"`
	Permalink    string `json:"permalink,omitempty"`
	ReplyCount   int    `json:"reply_count,omitempty"`
}

type AssistantSearchChannel struct {
	TeamID        string `json:"team_id,omitempty"`
	CreatorUserID string `json:"creator_user_id,omitempty"`
	CreatorName   string `json:"creator_name,omitempty"`
	DateCreated   int64  `json:"date_created,omitempty"`
	DateUpdated   int64  `json:"date_updated,omitempty"`
	Name          string `json:"name,omitempty"`
	Topic         string `json:"topic,omitempty"`
	Purpose       string `json:"purpose,omitempty"`
	Permalink     string `json:"permalink,omitempty"`
	IsArchived    bool   `json:"is_archived,omitempty"`
	ChannelType   string `json:"channel_type,omitempty"`
}

type AssistantSearchUser struct {
	UserID              string `json:"user_id,omitempty"`
	Permalink           string `json:"permalink,omitempty"`
	FullName            string `json:"full_name,omitempty"`
	Title               string `json:"title,omitempty"`
	Timezone            string `json:"timezone,omitempty"`
	Email               string `json:"email,omitempty"`
	ProfilePicPermalink string `json:"profile_pic_permalink,omitempty"`
}

type ListFilesParams struct {
	Channel string
	User    string
	Types   []string
	TSFrom  string
	TSTo    string
	Page    int
	Count   int
}

type HistoryParams struct {
	Cursor string
	Limit  int
	Oldest string
	Latest string
}

type ListConversationsParams struct {
	Cursor          string
	Limit           int
	Types           []string
	ExcludeArchived bool
}

type ListUsersParams struct {
	Cursor string
	Limit  int
}

type SearchMessagesParams struct {
	Query string
	Count int
	Page  int
}

type AssistantSearchContextParams struct {
	Query               string
	ContentTypes        []string
	ChannelTypes        []string
	ContextChannelID    string
	Limit               int
	Sort                string
	SortDir             string
	IncludeBots         bool
	IncludeDeletedUsers bool
	Cursor              string
}

type UpdateMessageParams struct {
	Channel string
	TS      string
	Text    string
}

type DeleteMessageParams struct {
	Channel string
	TS      string
}

type ReactionParams struct {
	Channel string
	TS      string
	Name    string
}

type ConversationOpenParams struct {
	Users []string
}

type ConversationCreateParams struct {
	Name      string
	IsPrivate bool
}

type ConversationInviteParams struct {
	Channel string
	UserIDs []string
}

type ScheduleMessageParams struct {
	Channel     string
	Text        string
	PostAt      int64
	ThreadTS    string
	UnfurlLinks *bool
}

type DeleteScheduledMessageParams struct {
	Channel            string
	ScheduledMessageID string
}

type ProfileStatusParams struct {
	StatusText       string
	StatusEmoji      string
	StatusExpiration int64
}

type GetUploadURLExternalParams struct {
	Filename    string
	Length      int64
	AltText     string
	SnippetType string
}

type CompleteUploadExternalFile struct {
	ID    string `json:"id"`
	Title string `json:"title,omitempty"`
}

type CompleteUploadExternalParams struct {
	Files          []CompleteUploadExternalFile
	ChannelID      string
	ThreadTS       string
	InitialComment string
}

func New(token string) *Client {
	return &Client{
		token:      token,
		httpClient: &http.Client{Timeout: 45 * time.Second},
		baseURL:    apiBaseURL,
	}
}

func (c *Client) AuthTest(ctx context.Context) (*AuthTestResponse, error) {
	var out AuthTestResponse
	if err := c.postForm(ctx, "auth.test", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetConversationInfo(ctx context.Context, channelID string) (*SlackConversation, error) {
	values := url.Values{}
	values.Set("channel", channelID)

	var out conversationInfoResponse
	if err := c.postForm(ctx, "conversations.info", values, &out); err != nil {
		return nil, err
	}
	return &out.Channel, nil
}

func (c *Client) GetConversationReplies(ctx context.Context, channelID, threadTS, cursor string, limit int) ([]SlackMessage, string, error) {
	values := url.Values{}
	values.Set("channel", channelID)
	values.Set("ts", threadTS)
	if cursor != "" {
		values.Set("cursor", cursor)
	}
	if limit > 0 {
		values.Set("limit", strconv.Itoa(limit))
	}

	var out conversationRepliesResponse
	if err := c.postForm(ctx, "conversations.replies", values, &out); err != nil {
		return nil, "", err
	}
	return out.Messages, out.Meta.NextCursor, nil
}

func (c *Client) GetConversationHistory(ctx context.Context, channelID string, params HistoryParams) ([]SlackMessage, string, error) {
	values := url.Values{}
	values.Set("channel", channelID)
	if params.Cursor != "" {
		values.Set("cursor", params.Cursor)
	}
	if params.Limit > 0 {
		values.Set("limit", strconv.Itoa(params.Limit))
	}
	if params.Oldest != "" {
		values.Set("oldest", params.Oldest)
	}
	if params.Latest != "" {
		values.Set("latest", params.Latest)
	}

	var out conversationHistoryResponse
	if err := c.postForm(ctx, "conversations.history", values, &out); err != nil {
		return nil, "", err
	}
	return out.Messages, out.Meta.NextCursor, nil
}

func (c *Client) PostMessage(ctx context.Context, channelID, text, threadTS string, replyBroadcast bool, unfurlLinks *bool) (*postMessageResponse, error) {
	payload := map[string]any{
		"channel": channelID,
		"text":    text,
	}
	if threadTS != "" {
		payload["thread_ts"] = threadTS
	}
	if replyBroadcast {
		payload["reply_broadcast"] = true
	}
	if unfurlLinks != nil {
		payload["unfurl_links"] = *unfurlLinks
	}

	var out postMessageResponse
	if err := c.postJSON(ctx, "chat.postMessage", payload, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateMessage(ctx context.Context, params UpdateMessageParams) (*updateMessageResponse, error) {
	payload := map[string]any{
		"channel": params.Channel,
		"ts":      params.TS,
		"text":    params.Text,
	}

	var out updateMessageResponse
	if err := c.postJSON(ctx, "chat.update", payload, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteMessage(ctx context.Context, params DeleteMessageParams) (*deleteMessageResponse, error) {
	payload := map[string]any{
		"channel": params.Channel,
		"ts":      params.TS,
	}

	var out deleteMessageResponse
	if err := c.postJSON(ctx, "chat.delete", payload, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) AddReaction(ctx context.Context, params ReactionParams) error {
	values := url.Values{}
	values.Set("channel", params.Channel)
	values.Set("timestamp", params.TS)
	values.Set("name", params.Name)

	var out reactionResponse
	return c.postForm(ctx, "reactions.add", values, &out)
}

func (c *Client) RemoveReaction(ctx context.Context, params ReactionParams) error {
	values := url.Values{}
	values.Set("channel", params.Channel)
	values.Set("timestamp", params.TS)
	values.Set("name", params.Name)

	var out reactionResponse
	return c.postForm(ctx, "reactions.remove", values, &out)
}

func (c *Client) GetPermalink(ctx context.Context, channelID, messageTS string) (string, error) {
	values := url.Values{}
	values.Set("channel", channelID)
	values.Set("message_ts", messageTS)

	var out getPermalinkResponse
	if err := c.get(ctx, "chat.getPermalink", values, &out); err != nil {
		return "", err
	}
	return out.Permalink, nil
}

func (c *Client) JoinConversation(ctx context.Context, channelID string) (*SlackConversation, error) {
	values := url.Values{}
	values.Set("channel", channelID)

	var out conversationActionResponse
	if err := c.postForm(ctx, "conversations.join", values, &out); err != nil {
		return nil, err
	}
	return &out.Channel, nil
}

func (c *Client) LeaveConversation(ctx context.Context, channelID string) error {
	values := url.Values{}
	values.Set("channel", channelID)

	var out conversationLeaveResponse
	return c.postForm(ctx, "conversations.leave", values, &out)
}

func (c *Client) OpenConversation(ctx context.Context, params ConversationOpenParams) (*SlackConversation, error) {
	payload := map[string]any{
		"users":     strings.Join(params.Users, ","),
		"return_im": true,
	}

	var out conversationActionResponse
	if err := c.postJSON(ctx, "conversations.open", payload, &out); err != nil {
		return nil, err
	}
	return &out.Channel, nil
}

func (c *Client) CreateConversation(ctx context.Context, params ConversationCreateParams) (*SlackConversation, error) {
	payload := map[string]any{
		"name": params.Name,
	}
	if params.IsPrivate {
		payload["is_private"] = true
	}

	var out conversationActionResponse
	if err := c.postJSON(ctx, "conversations.create", payload, &out); err != nil {
		return nil, err
	}
	return &out.Channel, nil
}

func (c *Client) InviteToConversation(ctx context.Context, params ConversationInviteParams) (*SlackConversation, error) {
	payload := map[string]any{
		"channel":  params.Channel,
		"user_ids": strings.Join(params.UserIDs, ","),
	}

	var out conversationActionResponse
	if err := c.postJSON(ctx, "conversations.invite", payload, &out); err != nil {
		return nil, err
	}
	return &out.Channel, nil
}

func (c *Client) ListConversations(ctx context.Context, params ListConversationsParams) ([]SlackConversation, string, error) {
	values := url.Values{}
	if params.Cursor != "" {
		values.Set("cursor", params.Cursor)
	}
	if params.Limit > 0 {
		values.Set("limit", strconv.Itoa(params.Limit))
	}
	if len(params.Types) > 0 {
		values.Set("types", strings.Join(params.Types, ","))
	}
	if params.ExcludeArchived {
		values.Set("exclude_archived", "true")
	}

	var out conversationsListResponse
	if err := c.get(ctx, "conversations.list", values, &out); err != nil {
		return nil, "", err
	}
	return out.Channels, out.Meta.NextCursor, nil
}

func (c *Client) ListUsers(ctx context.Context, params ListUsersParams) ([]SlackUser, string, error) {
	values := url.Values{}
	if params.Cursor != "" {
		values.Set("cursor", params.Cursor)
	}
	if params.Limit > 0 {
		values.Set("limit", strconv.Itoa(params.Limit))
	}

	var out usersListResponse
	if err := c.get(ctx, "users.list", values, &out); err != nil {
		return nil, "", err
	}
	return out.Members, out.Meta.NextCursor, nil
}

func (c *Client) GetUserInfo(ctx context.Context, userID string) (*SlackUser, error) {
	values := url.Values{}
	values.Set("user", userID)

	var out userInfoResponse
	if err := c.get(ctx, "users.info", values, &out); err != nil {
		return nil, err
	}
	return &out.User, nil
}

func (c *Client) SearchMessages(ctx context.Context, params SearchMessagesParams) ([]SlackSearchMessage, int, error) {
	values := url.Values{}
	values.Set("query", params.Query)
	if params.Count > 0 {
		values.Set("count", strconv.Itoa(params.Count))
	}
	if params.Page > 0 {
		values.Set("page", strconv.Itoa(params.Page))
	}

	var out searchMessagesResponse
	if err := c.get(ctx, "search.messages", values, &out); err != nil {
		return nil, 0, err
	}
	return out.Messages.Matches, out.Messages.Total, nil
}

func (c *Client) AssistantSearchContext(ctx context.Context, params AssistantSearchContextParams) (*assistantSearchResults, string, error) {
	payload := map[string]any{
		"query": params.Query,
	}
	if len(params.ContentTypes) > 0 {
		payload["content_types"] = params.ContentTypes
	}
	if len(params.ChannelTypes) > 0 {
		payload["channel_types"] = params.ChannelTypes
	}
	if params.ContextChannelID != "" {
		payload["context_channel_id"] = params.ContextChannelID
	}
	if params.Limit > 0 {
		payload["limit"] = params.Limit
	}
	if params.Sort != "" {
		payload["sort"] = params.Sort
	}
	if params.SortDir != "" {
		payload["sort_dir"] = params.SortDir
	}
	if params.IncludeBots {
		payload["include_bots"] = true
	}
	if params.IncludeDeletedUsers {
		payload["include_deleted_users"] = true
	}
	if params.Cursor != "" {
		payload["cursor"] = params.Cursor
	}

	var out assistantSearchContextResponse
	if err := c.postJSON(ctx, "assistant.search.context", payload, &out); err != nil {
		return nil, "", err
	}
	return &out.Results, out.ResponseMetadata.NextCursor, nil
}

func (c *Client) ListFiles(ctx context.Context, params ListFilesParams) ([]SlackFile, SlackPaging, error) {
	values := url.Values{}
	if params.Channel != "" {
		values.Set("channel", params.Channel)
	}
	if params.User != "" {
		values.Set("user", params.User)
	}
	if len(params.Types) > 0 {
		values.Set("types", strings.Join(params.Types, ","))
	}
	if params.TSFrom != "" {
		values.Set("ts_from", params.TSFrom)
	}
	if params.TSTo != "" {
		values.Set("ts_to", params.TSTo)
	}
	if params.Page > 0 {
		values.Set("page", strconv.Itoa(params.Page))
	}
	if params.Count > 0 {
		values.Set("count", strconv.Itoa(params.Count))
	}

	var out filesListResponse
	if err := c.get(ctx, "files.list", values, &out); err != nil {
		return nil, SlackPaging{}, err
	}
	return out.Files, out.Paging, nil
}

func (c *Client) GetFileInfo(ctx context.Context, fileID string) (*SlackFile, error) {
	return c.GetFileInfoWithOptions(ctx, GetFileInfoParams{FileID: fileID})
}

func (c *Client) GetFileInfoWithOptions(ctx context.Context, params GetFileInfoParams) (*SlackFile, error) {
	values := url.Values{}
	values.Set("file", params.FileID)
	if params.IncludeTranscription {
		values.Set("include_transcription", "true")
		page := params.Page
		if page <= 0 {
			page = 1
		}
		count := params.Count
		if count <= 0 {
			count = 500
		}
		values.Set("page", strconv.Itoa(page))
		values.Set("count", strconv.Itoa(count))
		if params.Truncate != nil {
			values.Set("truncate", strconv.FormatBool(*params.Truncate))
		} else {
			values.Set("truncate", "true")
		}
	}

	var out fileInfoResponse
	if err := c.postForm(ctx, "files.info", values, &out); err != nil {
		return nil, err
	}
	return &out.File, nil
}

func (c *Client) ScheduleMessage(ctx context.Context, params ScheduleMessageParams) (*scheduleMessageResponse, error) {
	payload := map[string]any{
		"channel": params.Channel,
		"text":    params.Text,
		"post_at": params.PostAt,
	}
	if params.ThreadTS != "" {
		payload["thread_ts"] = params.ThreadTS
	}
	if params.UnfurlLinks != nil {
		payload["unfurl_links"] = *params.UnfurlLinks
	}

	var out scheduleMessageResponse
	if err := c.postJSON(ctx, "chat.scheduleMessage", payload, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteScheduledMessage(ctx context.Context, params DeleteScheduledMessageParams) error {
	payload := map[string]any{
		"channel":              params.Channel,
		"scheduled_message_id": params.ScheduledMessageID,
	}

	var out deleteScheduledMessageResponse
	return c.postJSON(ctx, "chat.deleteScheduledMessage", payload, &out)
}

func (c *Client) SetProfileStatus(ctx context.Context, params ProfileStatusParams) (*SlackUserProfile, error) {
	payload := map[string]any{
		"profile": map[string]any{
			"status_text":       params.StatusText,
			"status_emoji":      params.StatusEmoji,
			"status_expiration": params.StatusExpiration,
		},
	}

	var out profileSetResponse
	if err := c.postJSON(ctx, "users.profile.set", payload, &out); err != nil {
		return nil, err
	}
	return &out.Profile, nil
}

func (c *Client) GetUploadURLExternal(ctx context.Context, params GetUploadURLExternalParams) (string, string, error) {
	values := url.Values{}
	values.Set("filename", params.Filename)
	values.Set("length", strconv.FormatInt(params.Length, 10))
	if params.AltText != "" {
		values.Set("alt_txt", params.AltText)
	}
	if params.SnippetType != "" {
		values.Set("snippet_type", params.SnippetType)
	}

	var out getUploadURLExternalResponse
	if err := c.postForm(ctx, "files.getUploadURLExternal", values, &out); err != nil {
		return "", "", err
	}
	return out.UploadURL, out.FileID, nil
}

func (c *Client) UploadExternalFile(ctx context.Context, uploadURL, filename string, body []byte) error {
	var payload bytes.Buffer
	writer := multipart.NewWriter(&payload)

	part, err := writer.CreateFormFile("filename", filename)
	if err != nil {
		return err
	}
	if _, err := part.Write(body); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, &payload)
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())

	response, err := c.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusTooManyRequests {
		retryAfter, _ := strconv.Atoi(response.Header.Get("Retry-After"))
		return &APIError{
			Method:     "files.getUploadURLExternal/upload",
			Code:       "ratelimited",
			StatusCode: response.StatusCode,
			RetryAfter: retryAfter,
		}
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 2048))
		return &APIError{
			Method:     "files.getUploadURLExternal/upload",
			Code:       strings.TrimSpace(string(body)),
			StatusCode: response.StatusCode,
		}
	}

	return nil
}

func (c *Client) CompleteUploadExternal(ctx context.Context, params CompleteUploadExternalParams) (*SlackFile, error) {
	payload := map[string]any{
		"files": params.Files,
	}
	if params.ChannelID != "" {
		payload["channel_id"] = params.ChannelID
	}
	if params.ThreadTS != "" {
		payload["thread_ts"] = params.ThreadTS
	}
	if params.InitialComment != "" {
		payload["initial_comment"] = params.InitialComment
	}

	var out completeUploadExternalResponse
	if err := c.postJSON(ctx, "files.completeUploadExternal", payload, &out); err != nil {
		return nil, err
	}
	if len(out.Files) == 0 {
		return nil, &APIError{
			Method: "files.completeUploadExternal",
			Code:   "missing_file",
		}
	}
	return &out.Files[0], nil
}

func (c *Client) Download(ctx context.Context, downloadURL string, maxBytes int64) ([]byte, string, bool, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return nil, "", false, err
	}
	request.Header.Set("Authorization", "Bearer "+c.token)

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, "", false, err
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusTooManyRequests {
		retryAfter, _ := strconv.Atoi(response.Header.Get("Retry-After"))
		return nil, "", false, &APIError{
			Method:     "download",
			Code:       "ratelimited",
			StatusCode: response.StatusCode,
			RetryAfter: retryAfter,
		}
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, "", false, &APIError{
			Method:     "download",
			StatusCode: response.StatusCode,
		}
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, maxBytes+1))
	if err != nil {
		return nil, "", false, err
	}
	truncated := int64(len(body)) > maxBytes
	if truncated {
		body = body[:maxBytes]
	}

	return body, response.Header.Get("Content-Type"), truncated, nil
}

func (c *Client) get(ctx context.Context, method string, values url.Values, out any) error {
	requestURL := c.baseURL + method
	if len(values) > 0 {
		requestURL += "?" + values.Encode()
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return err
	}
	return c.do(request, method, out)
}

func (c *Client) postForm(ctx context.Context, method string, values url.Values, out any) error {
	body := ""
	if len(values) > 0 {
		body = values.Encode()
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+method, strings.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return c.do(request, method, out)
}

func (c *Client) postJSON(ctx context.Context, method string, payload any, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+method, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	return c.do(request, method, out)
}

func (c *Client) do(request *http.Request, method string, out any) error {
	request.Header.Set("Authorization", "Bearer "+c.token)

	response, err := c.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusTooManyRequests {
		retryAfter, _ := strconv.Atoi(response.Header.Get("Retry-After"))
		return &APIError{
			Method:     method,
			Code:       "ratelimited",
			StatusCode: response.StatusCode,
			RetryAfter: retryAfter,
		}
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return &APIError{
			Method:     method,
			StatusCode: response.StatusCode,
		}
	}

	if err := json.Unmarshal(body, out); err != nil {
		return err
	}

	if errPayload, ok := out.(interface{ slackAPIError() string }); ok {
		if code := errPayload.slackAPIError(); code != "" {
			return &APIError{
				Method:     method,
				Code:       code,
				StatusCode: response.StatusCode,
			}
		}
	}

	return nil
}

func (r *AuthTestResponse) slackAPIError() string            { return slackError(r.OK, r.Error) }
func (r *conversationInfoResponse) slackAPIError() string    { return slackError(r.OK, r.Error) }
func (r *conversationRepliesResponse) slackAPIError() string { return slackError(r.OK, r.Error) }
func (r *conversationHistoryResponse) slackAPIError() string { return slackError(r.OK, r.Error) }
func (r *conversationsListResponse) slackAPIError() string   { return slackError(r.OK, r.Error) }
func (r *filesListResponse) slackAPIError() string           { return slackError(r.OK, r.Error) }
func (r *fileInfoResponse) slackAPIError() string            { return slackError(r.OK, r.Error) }
func (r *postMessageResponse) slackAPIError() string         { return slackError(r.OK, r.Error) }
func (r *updateMessageResponse) slackAPIError() string       { return slackError(r.OK, r.Error) }
func (r *deleteMessageResponse) slackAPIError() string       { return slackError(r.OK, r.Error) }
func (r *reactionResponse) slackAPIError() string            { return slackError(r.OK, r.Error) }
func (r *conversationActionResponse) slackAPIError() string  { return slackError(r.OK, r.Error) }
func (r *conversationLeaveResponse) slackAPIError() string   { return slackError(r.OK, r.Error) }
func (r *scheduleMessageResponse) slackAPIError() string     { return slackError(r.OK, r.Error) }
func (r *deleteScheduledMessageResponse) slackAPIError() string {
	return slackError(r.OK, r.Error)
}
func (r *profileSetResponse) slackAPIError() string { return slackError(r.OK, r.Error) }
func (r *getUploadURLExternalResponse) slackAPIError() string {
	return slackError(r.OK, r.Error)
}
func (r *completeUploadExternalResponse) slackAPIError() string {
	return slackError(r.OK, r.Error)
}
func (r *getPermalinkResponse) slackAPIError() string   { return slackError(r.OK, r.Error) }
func (r *usersListResponse) slackAPIError() string      { return slackError(r.OK, r.Error) }
func (r *searchMessagesResponse) slackAPIError() string { return slackError(r.OK, r.Error) }
func (r *assistantSearchContextResponse) slackAPIError() string {
	return slackError(r.OK, r.Error)
}

func slackError(ok bool, code string) string {
	if ok {
		return ""
	}
	return strings.TrimSpace(code)
}
