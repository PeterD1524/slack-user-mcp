package version

import "strings"

var (
	Version   = "0.1.0-dev"
	Commit    = "unknown"
	BuildDate = "unknown"
)

func String() string {
	parts := []string{Version}
	if Commit != "" && Commit != "unknown" {
		parts = append(parts, Commit)
	}
	if BuildDate != "" && BuildDate != "unknown" {
		parts = append(parts, BuildDate)
	}
	return strings.Join(parts, " ")
}
