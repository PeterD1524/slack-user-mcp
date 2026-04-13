package normalize

type Reaction struct {
	Name  string `json:"name,omitempty"`
	Count int    `json:"count,omitempty"`
}

type Message struct {
	TS                 string     `json:"ts,omitempty"`
	ThreadTS           string     `json:"thread_ts,omitempty"`
	Type               string     `json:"type,omitempty"`
	Subtype            string     `json:"subtype,omitempty"`
	ChannelID          string     `json:"channel_id,omitempty"`
	ChannelName        string     `json:"channel_name,omitempty"`
	ChannelKind        string     `json:"channel_kind,omitempty"`
	ChannelIsExtShared bool       `json:"channel_is_ext_shared,omitempty"`
	TeamID             string     `json:"team_id,omitempty"`
	UserID             string     `json:"user_id,omitempty"`
	UserName           string     `json:"user_name,omitempty"`
	IsAuthorBot        bool       `json:"is_author_bot,omitempty"`
	ReplyCount         int        `json:"reply_count,omitempty"`
	Text               string     `json:"text,omitempty"`
	Files              []File     `json:"files,omitempty"`
	Reactions          []Reaction `json:"reactions,omitempty"`
	Permalink          string     `json:"permalink,omitempty"`
	ThreadPermalink    string     `json:"thread_permalink,omitempty"`
}
