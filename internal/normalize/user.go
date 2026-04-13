package normalize

type User struct {
	ID              string `json:"id,omitempty"`
	Name            string `json:"name,omitempty"`
	RealName        string `json:"real_name,omitempty"`
	DisplayName     string `json:"display_name,omitempty"`
	Email           string `json:"email,omitempty"`
	Title           string `json:"title,omitempty"`
	Timezone        string `json:"timezone,omitempty"`
	StatusText      string `json:"status_text,omitempty"`
	StatusEmoji     string `json:"status_emoji,omitempty"`
	StatusExpiresAt int64  `json:"status_expires_at,omitempty"`
	Permalink       string `json:"permalink,omitempty"`
	ProfileImageURL string `json:"profile_image_url,omitempty"`
	IsBot           bool   `json:"is_bot,omitempty"`
	IsDeleted       bool   `json:"is_deleted,omitempty"`
	IsStranger      bool   `json:"is_stranger,omitempty"`
}
