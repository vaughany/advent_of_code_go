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

// day11CountPaths returns the number of distinct paths from "from" to "to". It panics if it finds a loop, as the number of paths would then be infinite.
func day11CountPaths(graph map[string][]string, from, to string) int {
	memo := make(map[string]int)

	var count func(node string) int
	count = func(node string) int {
		if node == to {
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
			total += count(nextNode)
		}

		memo[node] = total

		return total
	}

	return count(from)
}

// 2025-11-1: 423
func (cfg *config) day11part1(instructions []string) int {
	graph := parseDay11(instructions)

	return day11CountPaths(graph, "you", "out")
}

// 2025-11-2: 333657640517376
// With no loops, a path through both fft and dac splits into three independent stretches, so the number of such paths is the product of the paths along
// each stretch. Both orders are added; in a loop-free network at least one of them is zero.
func (cfg *config) day11part2(instructions []string) int {
	graph := parseDay11(instructions)

	fftFirst := day11CountPaths(graph, "svr", "fft") * day11CountPaths(graph, "fft", "dac") * day11CountPaths(graph, "dac", "out")
	dacFirst := day11CountPaths(graph, "svr", "dac") * day11CountPaths(graph, "dac", "fft") * day11CountPaths(graph, "fft", "out")

	return fftFirst + dacFirst
}
