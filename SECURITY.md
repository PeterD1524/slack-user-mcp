# Security Policy

## Reporting a Vulnerability

Please do not open public issues for credential, token, or auth bypass vulnerabilities.

Instead, report security issues privately to the maintainer before disclosure.

When reporting, include:

- affected version or commit
- impact
- reproduction steps
- any required environment variables or token types

## Scope

The most sensitive areas of this project are:

- Slack OAuth and token storage
- write-policy enforcement
- file download and upload flows
- any handling of local certificates or localhost callbacks
