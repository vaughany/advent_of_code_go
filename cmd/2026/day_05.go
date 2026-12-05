package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"vaughany.com/advent_of_code_go/internal/loaders"
	"vaughany.com/advent_of_code_go/internal/runner"
)

func (cfg *config) day05(loader loaders.Loader) error {
	return runner.RunDay(
		cfg.Options,
		loader,
		loaders.GetString,
		cfg.day05part1,
		cfg.day05part2,
	)
}

// 2026-05-1: 22118
func (cfg *config) day05part1(instruction string) int {
	ins := day05ParseInstructions(instruction)
	if cfg.Debug {
		fmt.Println("instructions:", ins)
	}

	digits := 0
	buttons := day05ParseButtons(ins, &digits)

	reachable := map[int]struct{}{} // A set, so each reachable number is stored only once.
	reachable[0] = struct{}{}       // 0 is reachable with no presses! D'oh.

	// Every sequence of *up to* three presses.
	// AI reckons I'd need *15 for loops* to solve part 2 using this method...
	for _, press1 := range buttons {
		digits = 0
		first := press1()
		reachable[first] = struct{}{}

		for _, press2 := range buttons {
			digits = first
			second := press2()
			reachable[second] = struct{}{}

			for _, press3 := range buttons {
				digits = second
				third := press3()
				reachable[third] = struct{}{}
			}
		}
	}

	sum := 0
	for number := range reachable {
		sum += number
	}

	return sum
}

// 2026-05-2: 43595896
func (cfg *config) day05part2(instruction string) int {
	ins := day05ParseInstructions(instruction)
	if cfg.Debug {
		fmt.Println("instructions:", ins)
	}

	digits := 0
	buttons := day05ParseButtons(ins, &digits)

	seen := map[int]struct{}{0: {}} // Set starts with 0.
	queue := []int{0}               // Queue starts on 0 too.

	// Breadth-first search, Paul, not depth-first. FFS.
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, press := range buttons {
			digits = current

			next := press()

			// If we've never reached this number before, add it to the set andqueue so its own button presses get explored later. If we've seen it, skip it.
			if _, ok := seen[next]; !ok {
				seen[next] = struct{}{}
				queue = append(queue, next)
			}
		}
	}

	sum := 0
	for number := range seen {
		sum += number
	}

	return sum
}

func day05ParseInstructions(instruction string) []string {
	// This is much better than what I wrote.
	return strings.FieldsFunc(instruction, func(r rune) bool {
		return r == '[' || r == ']' || unicode.IsSpace(r)
	})
}

func day05ParseButtons(instructions []string, digits *int) []func() int {
	buttons := make([]func() int, 0, len(instructions))

	for _, ins := range instructions {
		switch {
		case ins == "oct":
			buttons = append(buttons, func() int { return day05Octal(*digits) })

		case ins == "bksp":
			buttons = append(buttons, func() int { return day05Backspace(*digits) })

		case strings.Contains(ins, "->"):
			fromStr, toStr, _ := strings.Cut(ins, "->")
			from, to := day05MustAtoi(fromStr), day05MustAtoi(toStr)
			buttons = append(buttons, func() int { return day05Replace(*digits, from, to) })

		case strings.HasPrefix(ins, "*"):
			n := day05MustAtoi(ins[1:])
			buttons = append(buttons, func() int { return day05Multiply(*digits, n) })

		case strings.HasPrefix(ins, "/"):
			n := day05MustAtoi(ins[1:])
			buttons = append(buttons, func() int { return day05Divide(*digits, n) })

		default:
			n := day05MustAtoi(ins)
			buttons = append(buttons, func() int { return day05Append(*digits, n) })
		}
	}

	return buttons
}

// Use this for all string to integer conversion.
func day05MustAtoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(fmt.Sprintf("cannot convert %q to a number: %v", s, err))
	}

	return n
}

func day05Append(digits, append int) int {
	if digits == 0 {
		return day05Limit(digits, append)
	}

	result := day05MustAtoi(strconv.Itoa(digits) + strconv.Itoa(append))

	return day05Limit(digits, result)
}

func day05Multiply(digits, multiply int) int {
	return day05Limit(digits, digits*multiply)
}

func day05Divide(digits, multiply int) int {
	return digits / multiply
}

func day05Replace(digits, from, to int) int {
	s := strings.ReplaceAll(strconv.Itoa(digits), strconv.Itoa(from), strconv.Itoa(to))

	return day05MustAtoi(s)
}

func day05Octal(digits int) int {
	result := day05MustAtoi(strconv.FormatInt(int64(digits), 8))

	return day05Limit(digits, result)
}

func day05Backspace(digits int) int {
	digitsStr := strconv.Itoa(digits)
	if len(digitsStr) == 1 {
		return 0
	}

	return day05MustAtoi(digitsStr[:len(digitsStr)-1])
}

// Returns whichever value is not over 9999, so we can still perform the operations without worrying about bounds.
func day05Limit(original, result int) int {
	if result > 9999 {
		return original
	}

	return result
}
