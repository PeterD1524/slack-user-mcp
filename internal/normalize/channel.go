package normalize

type Channel struct {
	TeamID        string   `json:"team_id,omitempty"`
	ID            string   `json:"id,omitempty"`
	Name          string   `json:"name,omitempty"`
	Topic         string   `json:"topic,omitempty"`
	Purpose       string   `json:"purpose,omitempty"`
	Kind          string   `json:"kind,omitempty"`
	Permalink     string   `json:"permalink,omitempty"`
	CreatorUserID string   `json:"creator_user_id,omitempty"`
	CreatorName   string   `json:"creator_name,omitempty"`
	Created       int64    `json:"created,omitempty"`
	Updated       int64    `json:"updated,omitempty"`
	IsArchived    bool     `json:"is_archived,omitempty"`
	IsShared      bool     `json:"is_shared,omitempty"`
	IsExtShared   bool     `json:"is_ext_shared,omitempty"`
	IsOrgShared   bool     `json:"is_org_shared,omitempty"`
	SharedTeamIDs []string `json:"shared_team_ids,omitempty"`
}
