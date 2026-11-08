package main

import (
	"sort"

	"vaughany.com/advent_of_code_go/internal/loaders"
	"vaughany.com/advent_of_code_go/internal/output"
)

func (cfg *config) day01(loader loaders.Loader) error {
	// timingStart := time.Now()

	// 'instructions' can vary in type, depending on if we're dealing with ints, strings, bytes etc.
	instructions, err := loaders.GetIntGroups(loader)
	if err != nil {
		return err
	}
	// output.TimeInfo(output.InfoTypeSetup, time.Since(timingStart))

	// timingPartOne := time.Now()
	output.AnswerPart1(cfg.day01part1(instructions))
	// output.TimeInfo(output.InfoTypeOne, time.Since(timingPartOne))

	// timingPartTwo := time.Now()
	output.AnswerPart2(cfg.day01part2(instructions))
	// output.TimeInfo(output.InfoTypeTwo, time.Since(timingPartTwo))

	// output.TimeInfo(output.InfoTypeBoth, time.Since(timingPartOne))
	// output.TimeInfo(output.InfoTypeEverything, time.Since(timingStart))

	return nil
}

// 2022-01-1: 70369
func (cfg *config) day01part1(instructions [][]int) int {
	var calorificElf int

	for _, elf := range instructions {
		calorificElf = max(calorificElf, day01sum(elf))
	}

	return calorificElf
}

// 2022-01-2: 203002
func (cfg *config) day01part2(instructions [][]int) int {
	totals := make([]int, 0, len(instructions))
	for _, elf := range instructions {
		totals = append(totals, day01sum(elf))
	}

	sort.Sort(sort.Reverse(sort.IntSlice(totals)))

	return totals[0] + totals[1] + totals[2]
}

func day01sum(calories []int) (total int) {
	for _, c := range calories {
		total += c
	}

	return total
}
