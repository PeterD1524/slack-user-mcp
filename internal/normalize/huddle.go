package normalize

type Huddle struct {
	ID                     string   `json:"id,omitempty"`
	ChannelID              string   `json:"channel_id,omitempty"`
	ThreadTS               string   `json:"thread_ts,omitempty"`
	CanvasThreadTS         string   `json:"canvas_thread_ts,omitempty"`
	HuddleLink             string   `json:"huddle_link,omitempty"`
	CallFamily             string   `json:"call_family,omitempty"`
	CreatedByUserID        string   `json:"created_by_user_id,omitempty"`
	CreatedByName          string   `json:"created_by_name,omitempty"`
	StartedAt              int64    `json:"started_at,omitempty"`
	EndedAt                int64    `json:"ended_at,omitempty"`
	HasEnded               bool     `json:"has_ended,omitempty"`
	IsDMCall               bool     `json:"is_dm_call,omitempty"`
	IsScheduled            bool     `json:"is_scheduled,omitempty"`
	ParticipantUserIDs     []string `json:"participant_user_ids,omitempty"`
	ParticipantCount       int      `json:"participant_count,omitempty"`
	RecordingTranscript    bool     `json:"recording_transcript,omitempty"`
	RecordingSummary       bool     `json:"recording_summary,omitempty"`
	RecordingSummaryStatus string   `json:"recording_summary_status,omitempty"`
	RecordingUserID        string   `json:"recording_user_id,omitempty"`
	RecordingUserName      string   `json:"recording_user_name,omitempty"`
	Locale                 string   `json:"locale,omitempty"`
	BackgroundID           string   `json:"background_id,omitempty"`
	CanvasBackground       string   `json:"canvas_background,omitempty"`
	SummaryFileID          string   `json:"summary_file_id,omitempty"`
	TranscriptFileID       string   `json:"transcript_file_id,omitempty"`
	AttachedFileIDs        []string `json:"attached_file_ids,omitempty"`
	ConversationPermalink  string   `json:"conversation_permalink,omitempty"`
	ThreadPermalink        string   `json:"thread_permalink,omitempty"`
}
