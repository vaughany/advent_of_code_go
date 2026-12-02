package main

import (
	"fmt"
	"strings"

	"vaughany.com/advent_of_code_go/internal/loaders"
	"vaughany.com/advent_of_code_go/internal/runner"
)

func (cfg *config) day02(loader loaders.Loader) error {
	return runner.RunDay(
		cfg.Options,
		loader,
		loaders.GetString,
		cfg.day02part1,
		cfg.day02part2,
	)
}

const waypoints = "roygbv"

func nextStep(current, next string) int {
	from := strings.Index(waypoints, current)
	to := strings.Index(waypoints, next)

	steps := (to - from + len(waypoints)) % len(waypoints)
	if steps == 0 {
		return len(waypoints)
	}

	return steps
}

// 2026-02-1: 3315
func (cfg *config) day02part1(instructions string) int {
	var (
		steps   = 0
		current = string(waypoints[0])
	)

	for _, ins := range instructions {
		next := string(ins)
		steps += nextStep(current, next)
		current = next
	}

	return steps
}

// 2026-02-2: 5407
func (cfg *config) day02part2(instructions string) int {
	var (
		instructionCounts = make(map[string]int)
		totalSteps        = 0
	)

	for _, ins := range instructions {
		instructionCounts[string(ins)]++
	}

	if cfg.Debug {
		fmt.Println("DEBUGGING:")
		for _, colour := range waypoints {
			fmt.Printf("%s: %d\n", string(colour), instructionCounts[string(colour)])
		}
	}

	for _, colour := range waypoints {
		if instructionCounts[string(colour)] > 0 {
			totalSteps += instructionCounts[string(colour)] * 6
			totalSteps -= 1 // Take one back ~to honor the Hebrew God, whose Ark this is~ 'cos it's only 5 steps to the next colour.
		}
	}

	return totalSteps
}
