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
		Year:    2026,
		FS:      embeddedFiles,
		Options: &cfg.Options,
		Solutions: map[int]runner.Solution{
			1: cfg.day01,
			// 2:  cfg.day02,
			// 3:  cfg.day03,
			// 4:  cfg.day04,
			// 5:  cfg.day05,
			// 6:  cfg.day06,
			// 7:  cfg.day07,
			// 8:  cfg.day08,
			// 9:  cfg.day09,
			// 10: cfg.day10,
			// 11: cfg.day11,
			// 12: cfg.day12,
		},
	})
}
