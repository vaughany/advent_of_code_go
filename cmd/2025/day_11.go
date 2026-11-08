package main

import (
	"fmt"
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

// parseDay11 turns lines like "aaa: bbb ccc" into a map of each device to the devices its outputs are attached to.
func parseDay11(instructions []string) map[string][]string {
	graph := make(map[string][]string, len(instructions))

	for _, instruction := range instructions {
		device, outputs, ok := strings.Cut(instruction, ": ")
		if !ok {
			panic(fmt.Sprintf("day 11: could not parse line %q", instruction))
		}

		graph[device] = strings.Fields(outputs)
	}

	return graph
}

// day11InProgress marks a device whose paths are still being counted, so that reaching it again means the network contains a loop.
const day11InProgress = -1

// day11CountPaths returns the number of distinct paths from node to "out", caching each device's count in memo. It panics if it finds a loop, as the
// number of paths would then be infinite.
func day11CountPaths(node string, graph map[string][]string, memo map[string]int) int {
	if node == "out" {
		return 1
	}

	if value, ok := memo[node]; ok {
		if value == day11InProgress {
			panic(fmt.Sprintf("day 11: loop detected at device %q", node))
		}
		return value
	}

	memo[node] = day11InProgress

	total := 0
	for _, nextNode := range graph[node] {
		total += day11CountPaths(nextNode, graph, memo)
	}

	memo[node] = total

	return total
}

// 2025-11-1: 423
func (cfg *config) day11part1(instructions []string) int {
	graph := parseDay11(instructions)

	return day11CountPaths("you", graph, make(map[string]int))
}

// 2025-11-2:
func (cfg *config) day11part2(instructions []string) int {
	return 0
}
