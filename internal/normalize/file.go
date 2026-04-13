package normalize

type File struct {
	ID                     string   `json:"id,omitempty"`
	Name                   string   `json:"name,omitempty"`
	Title                  string   `json:"title,omitempty"`
	MimeType               string   `json:"mimetype,omitempty"`
	FileType               string   `json:"filetype,omitempty"`
	PrettyType             string   `json:"pretty_type,omitempty"`
	Size                   int64    `json:"size,omitempty"`
	Created                int64    `json:"created,omitempty"`
	Uploader               string   `json:"uploader,omitempty"`
	Mode                   string   `json:"mode,omitempty"`
	IsExternal             bool     `json:"is_external,omitempty"`
	Permalink              string   `json:"permalink,omitempty"`
	Preview                string   `json:"preview,omitempty"`
	Encoding               string   `json:"encoding,omitempty"`
	Content                string   `json:"content,omitempty"`
	ContentType            string   `json:"content_type,omitempty"`
	Truncated              bool     `json:"truncated,omitempty"`
	HasPrivateURL          bool     `json:"has_private_url,omitempty"`
	IsHuddleCanvas         bool     `json:"is_huddle_canvas,omitempty"`
	IsHuddleTranscript     bool     `json:"is_huddle_transcript,omitempty"`
	HuddleSummaryID        string   `json:"huddle_summary_id,omitempty"`
	HuddleTranscriptFileID string   `json:"huddle_transcript_file_id,omitempty"`
	QuipThreadID           string   `json:"quip_thread_id,omitempty"`
	TranscriptChannelID    string   `json:"transcript_channel_id,omitempty"`
	TranscriptStart        int64    `json:"transcript_start,omitempty"`
	TranscriptEnd          int64    `json:"transcript_end,omitempty"`
	TranscriptLineCount    int      `json:"transcript_line_count,omitempty"`
	Channels               []string `json:"channels,omitempty"`
	Groups                 []string `json:"groups,omitempty"`
	IMs                    []string `json:"ims,omitempty"`
}
