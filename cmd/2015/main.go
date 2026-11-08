package main

import (
	"embed"

	"vaughany.com/advent_of_code_go/internal/runner"
)

//go:embed inputs/*.txt
var embeddedFiles embed.FS

type config struct {
	runner.Options
}

func main() {
	var cfg config

	runner.Main(runner.Year{
		Year:    2015,
		FS:      embeddedFiles,
		Options: &cfg.Options,
		Solutions: map[int]runner.Solution{
			10: cfg.day10,
		},
	})
}
