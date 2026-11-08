package aocconfig

import (
	"fmt"
	"runtime/debug"
)

const (
	Name        = "Advent of Code"
	Description = `Every year, for the period of Advent, there are 25 two-part Christmassy puzzles to solve (12 from 2025 onwards): https://adventofcode.com/. This is my attempt, in Go.`
	Author      = "Paul Vaughan"
	RepoURL     = "https://github.com/vaughany/advent_of_code_go"

	// UserAgent identifies this tool to adventofcode.com, as requested by its creator for automated tools.
	UserAgent = "github.com/vaughany/advent_of_code_go by " + Author
)

// Version can be overridden at build time, e.g.:
// go build -ldflags "-X vaughany.com/advent_of_code_go/internal/aocconfig.Version=1.2.3" ./cmd/2025/
var Version = "0.0.2"

// DaysInYear returns the number of puzzles in the given year: 25 until 2024, 12 from 2025 onwards.
func DaysInYear(year int) int {
	if year >= 2025 {
		return 12
	}

	return 25
}

// buildInfo returns the commit and commit time stamped into the binary by `go build`.
// Neither is available when using `go run`, so sensible fallbacks are returned instead.
func buildInfo() (revision, buildDate string) {
	revision, buildDate = "unknown", "unknown"

	info, ok := debug.ReadBuildInfo()
	if !ok {
		return revision, buildDate
	}

	var modified bool
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
			if len(revision) > 7 {
				revision = revision[:7]
			}
		case "vcs.time":
			buildDate = setting.Value
		case "vcs.modified":
			modified = setting.Value == "true"
		}
	}

	if modified {
		revision += " (modified)"
	}

	return revision, buildDate
}

func GetNameWithYear(year int) string {
	return fmt.Sprintf("%s %d", Name, year)
}

func GetVersionInfo(year int) string {
	name := Name
	if year > 0 {
		name = GetNameWithYear(year)
	}

	revision, buildDate := buildInfo()

	return fmt.Sprintf(
		`%s by %s. %s
Version %s, commit %s, built %s.

%s`,
		name, Author, RepoURL, Version, revision, buildDate, Description,
	)
}
