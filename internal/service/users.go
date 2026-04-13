package service

import (
	"context"
	"strings"

	"github.com/PeterD1524/slack-user-mcp/internal/normalize"
	"github.com/PeterD1524/slack-user-mcp/internal/slackclient"
)

type SearchUsersParams struct {
	Query string `json:"query"`
	Limit int    `json:"limit,omitempty"`
}

type GetUserParams struct {
	UserID string `json:"user_id"`
}

func (a *App) SearchUsers(ctx context.Context, params SearchUsersParams) ([]normalize.User, error) {
	client, err := a.slackClient(ctx)
	if err != nil {
		return nil, err
	}
	workspaceURL := workspaceURL(ctx, client)

	query := strings.TrimSpace(params.Query)
	if query != "" {
		results, _, err := client.AssistantSearchContext(ctx, slackclient.AssistantSearchContextParams{
			Query:               query,
			ContentTypes:        []string{"users"},
			Limit:               clampLimit(params.Limit, 20, 20),
			IncludeBots:         false,
			IncludeDeletedUsers: false,
		})
		if err != nil {
			return nil, err
		}
		out := make([]normalize.User, 0, len(results.Users))
		for _, user := range results.Users {
			normalized := slackclient.NormalizeAssistantSearchUser(user)
			enrichUserLinks(&normalized, workspaceURL)
			out = append(out, normalized)
		}
		return out, nil
	}

	limit := clampLimit(params.Limit, 20, 200)
	cursor := ""
	results := make([]normalize.User, 0, limit)

	for len(results) < limit {
		users, nextCursor, err := client.ListUsers(ctx, slackclient.ListUsersParams{
			Cursor: cursor,
			Limit:  minInt(200, limit*4),
		})
		if err != nil {
			return nil, err
		}

		for _, user := range users {
			if user.Deleted {
				continue
			}
			normalized := slackclient.NormalizeUser(user)
			enrichUserLinks(&normalized, workspaceURL)
			if !matchesUserQuery(normalized, "") {
				continue
			}
			results = append(results, normalized)
			if len(results) >= limit {
				break
			}
		}

		if nextCursor == "" {
			break
		}
		cursor = nextCursor
	}

	return results, nil
}

func (a *App) GetUser(ctx context.Context, params GetUserParams) (*normalize.User, error) {
	client, err := a.slackClient(ctx)
	if err != nil {
		return nil, err
	}

	user, err := client.GetUserInfo(ctx, params.UserID)
	if err != nil {
		return nil, err
	}

	normalized := slackclient.NormalizeUser(*user)
	enrichUserLinks(&normalized, workspaceURL(ctx, client))
	return &normalized, nil
}

func matchesUserQuery(user normalize.User, query string) bool {
	if query == "" {
		return true
	}
	return strings.Contains(strings.ToLower(user.ID), query) ||
		strings.Contains(strings.ToLower(user.Name), query) ||
		strings.Contains(strings.ToLower(user.RealName), query) ||
		strings.Contains(strings.ToLower(user.DisplayName), query) ||
		strings.Contains(strings.ToLower(user.Email), query)
}
