package main

import (
	"fmt"
	"math/bits"
	"regexp"
	"strconv"
	"strings"

	"vaughany.com/advent_of_code_go/internal/loaders"
	"vaughany.com/advent_of_code_go/internal/runner"
)

func (cfg *config) day10(loader loaders.Loader) error {
	return runner.RunDay(
		cfg.Options,
		loader,
		loaders.GetStrings,
		cfg.day10part1,
		cfg.day10part2,
	)
}

type machine struct {
	lights         string
	lightsBitmask  uint
	buttons        [][]int
	buttonsBitmask []uint
	joltage        []int
}

var day10Re = regexp.MustCompile(`^\[(?P<lights>[.#]+)\]\s+(?P<buttons>(?:\(\d+(?:,\d+)*\)\s*)+)\{(?P<joltage>\d+(?:,\d+)*)\}$`)

func parseDay10Instruction(line string) machine {
	matches := day10Re.FindStringSubmatch(line)
	if matches == nil {
		panic(fmt.Sprintf("day 10: could not parse line %q", line))
	}

	// Lights.
	lightsStr := matches[day10Re.SubexpIndex("lights")]

	var lightsBitmask uint
	for i, light := range lightsStr {
		if light == '#' {
			lightsBitmask |= 1 << i
		}
	}

	// Buttons.
	buttonStrs := strings.Fields(matches[day10Re.SubexpIndex("buttons")])
	buttons := make([][]int, 0, len(buttonStrs))
	buttonsBitmask := make([]uint, 0, len(buttonStrs))
	for _, b := range buttonStrs {
		lightStrs := strings.Split(strings.Trim(b, "()"), ",")
		button := make([]int, 0, len(lightStrs))
		var buttonBitmask uint
		for _, l := range lightStrs {
			n, err := strconv.Atoi(l)
			if err != nil {
				panic(err)
			}
			button = append(button, n)
			buttonBitmask |= 1 << n
		}
		buttons = append(buttons, button)
		buttonsBitmask = append(buttonsBitmask, buttonBitmask)
	}

	// Joltage.
	joltageStrs := strings.Split(matches[day10Re.SubexpIndex("joltage")], ",")
	joltage := make([]int, 0, len(joltageStrs))
	for _, j := range joltageStrs {
		n, err := strconv.Atoi(j)
		if err != nil {
			panic(err)
		}
		joltage = append(joltage, n)
	}

	return machine{
		lights:         lightsStr,
		lightsBitmask:  lightsBitmask,
		buttons:        buttons,
		buttonsBitmask: buttonsBitmask,
		joltage:        joltage,
	}
}

// minLightPresses returns the fewest button presses that turn the lights (all initially off) into the target pattern, or -1 if no combination works.
// Pressing a button twice cancels out, so each button is pressed at most once and it is enough to try every subset of buttons.
// bitmask enumeration / exhaustive subset enumeration.
func minLightPresses(target uint, buttons []uint) int {
	best := -1
	for subset := uint(0); subset < 1<<len(buttons); subset++ {
		var state uint
		for s := subset; s != 0; s &= s - 1 { // Each set bit is a pressed button.
			state ^= buttons[bits.TrailingZeros(s)]
		}

		if state == target {
			if c := bits.OnesCount(subset); best < 0 || c < best {
				best = c
			}
		}
	}

	return best
}

// 2025-10-1: 488
func (cfg *config) day10part1(instructions []string) int {
	minPresses := 0

	for i, instruction := range instructions {
		ins := parseDay10Instruction(instruction)

		presses := minLightPresses(ins.lightsBitmask, ins.buttonsBitmask)
		if presses < 0 {
			panic(fmt.Sprintf("day 10: no button combination solves machine %d: %q", i, instruction))
		}

		if cfg.Debug {
			fmt.Printf("%v: lights=%q lightsBitmask=%0*b buttons=%v buttonsBitmask=%0*b joltage=%v presses=%d\n", i, ins.lights, len(ins.lights), ins.lightsBitmask, ins.buttons, len(ins.buttons), ins.buttonsBitmask, ins.joltage, presses)
		}

		minPresses += presses
	}

	return minPresses
}

// 2025-10-2:
func (cfg *config) day10part2(instructions []string) int {
	return 0
}
