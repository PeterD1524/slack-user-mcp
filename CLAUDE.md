# Slack Workflow

Use the project `slack-user-mcp` MCP server as the primary Slack tool in this repo.

When a user provides a Slack permalink:
- start with `slack_read_url`
- set `include_images=true` when screenshots or image attachments matter

When a user wants to write via a Slack permalink:
- prefer `slack_reply_url`
- prefer `slack_react_url`
- prefer `slack_edit_url`
- prefer `slack_delete_url`

Use low-level ID-based Slack tools only when the permalink path is unavailable or the user explicitly gives Slack IDs.

Use `slackctl` only as a debug or operator fallback when MCP behavior needs to be verified outside Claude.

Do not send Slack messages unless the user explicitly asks for a write action.
