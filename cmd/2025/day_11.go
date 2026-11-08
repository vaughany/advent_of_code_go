package main

import (
	"strings"

	"vaughany.com/advent_of_code_go/internal/loaders"
	"vaughany.com/advent_of_code_go/internal/runner"
)

func (cfg *config) day11(loader loaders.Loader) error {
	return runner.RunDay(
		cfg.Options,
		loader,
		loaders.GetStrings,
		cfg.day11part1,
		cfg.day11part2,
	)
}

// 2025-11-1: 423
func (cfg *config) day11part1(instructions []string) int {
	graph := make(map[string][]string, len(instructions))

	for _, instruction := range instructions {
		parts := strings.Split(instruction, ": ")
		device := parts[0]
		outputs := strings.Fields(parts[1])

		graph[device] = outputs
	}

	memo := make(map[string]int)
	answer := cfg.day11CountPaths("you", graph, memo)

	return answer
}

// Implement countPaths(node) with memoization:
func (cfg *config) day11CountPaths(node string, graph map[string][]string, memo map[string]int) int {
	// Done. So odd that this is the first thing... /me shrugs.
	if node == "out" {
		return 1
	}

	// Already computed?
	if value, ok := memo[node]; ok {
		return value
	}

	// Otherwise compute it.
	total := 0
	for _, nextNode := range graph[node] {
		total += cfg.day11CountPaths(nextNode, graph, memo)
	}

	// Store before returning.
	memo[node] = total

	return total
}

// 2025-11-2:
func (cfg *config) day11part2(instructions []string) int {
	return 0
}
