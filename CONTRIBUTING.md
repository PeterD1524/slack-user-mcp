# Contributing

## Development

Prerequisites:

- Go 1.25+
- a Slack app or token for live testing

Common commands:

```bash
make fmt
make test
make build
make ci
```

## Local Run

Build binaries:

```bash
make build
```

Run health checks:

```bash
./bin/slackctl doctor
./bin/slackctl ready
```

Run the MCP server:

```bash
./bin/slack-mcp
```

## Pull Requests

Please keep changes scoped and include:

- the problem being fixed
- the behavior change
- tests or verification steps
- any Slack API or OAuth assumptions

If a change affects authentication, write policy, or file handling, include explicit manual verification notes.
