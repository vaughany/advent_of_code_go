package main

import (
	"cmp"
	"fmt"
	"slices"

	"vaughany.com/advent_of_code_go/internal/loaders"
	"vaughany.com/advent_of_code_go/internal/runner"
)

func (cfg *config) day01(loader loaders.Loader) error {
	return runner.RunDay(
		cfg.Options,
		loader,
		loaders.GetInts,
		cfg.day01part1,
		cfg.day01part2,
	)
}

func (cfg *config) commonTallys(instructions []int) (map[int]int, []int) {
	tallys := make(map[int]int)

	for _, i := range instructions {
		tallys[i]++
	}

	keys := make([]int, 0, len(tallys))
	for key := range tallys {
		keys = append(keys, key)
	}

	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Or(cmp.Compare(tallys[b], tallys[a]), cmp.Compare(b, a))
	})

	return tallys, keys
}

// 2026-01-1: 369234600
func (cfg *config) day01part1(instructions []int) int {
	tallys, keys := cfg.commonTallys(instructions)

	if cfg.Debug {
		for j := range 5 {
			fmt.Printf("%d: %d\n", keys[j], tallys[keys[j]])
		}
	}

	return keys[0] * keys[1] * keys[2]
}

// 2026-01-2: 449414595
func (cfg *config) day01part2(instructions []int) int {
	tallys, keys := cfg.commonTallys(instructions)

	if cfg.Debug {
		for j := range 5 {
			fmt.Printf("%d: %d\n", keys[len(keys)-j-1], tallys[keys[len(keys)-j-1]])
		}
	}

	return keys[len(keys)-1] * keys[len(keys)-2] * keys[len(keys)-3]
}
