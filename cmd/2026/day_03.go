package main

import (
	"fmt"
	"strings"

	"vaughany.com/advent_of_code_go/internal/loaders"
	"vaughany.com/advent_of_code_go/internal/runner"
)

func (cfg *config) day03(loader loaders.Loader) error {
	return runner.RunDay(
		cfg.Options,
		loader,
		loaders.GetStringsGrid,
		cfg.day03part1,
		cfg.day03part2,
	)
}

const tree = "#"

// 2026-03-1: 380
func (cfg *config) day03part1(grid [][]string) int {
	if cfg.Debug {
		showGrid(grid)
	}

	var (
		maxX        = len(grid[0]) - 1
		maxY        = len(grid) - 1
		squareCount = 0
	)

	for y := range maxY {
		for x := range maxX {
			if !isTree(grid, x, y) {
				continue
			}

			for sqSize := 1; x+sqSize <= maxX && y+sqSize <= maxY; sqSize++ {
				if isTree(grid, x+sqSize, y) &&
					isTree(grid, x, y+sqSize) &&
					isTree(grid, x+sqSize, y+sqSize) {
					squareCount++

					if cfg.Debug {
						fmt.Println("Found square with corner at", x, y, "size", sqSize, "count:", squareCount)
					}
				}
			}
		}
	}

	return squareCount
}

// 2026-03-2: 1980
func (cfg *config) day03part2(grid [][]string) int {
	if cfg.Debug {
		showGrid(grid)
	}

	var (
		maxX        = len(grid[0]) - 1
		maxY        = len(grid) - 1
		squareCount = 0
	)

	for y := range maxY {
		for x := range maxX {
			if !isTree(grid, x, y) {
				continue
			}

			for dy := 0; dy <= x && y+dy < maxY; dy++ {
				for dx := 1; x+dx <= maxX && y+dx+dy <= maxY; dx++ {
					rx, ry := -dy, dx

					if isTree(grid, x+dx, y+dy) &&
						isTree(grid, x+rx, y+ry) &&
						isTree(grid, x+dx+rx, y+dy+ry) {
						squareCount++

						if cfg.Debug {
							fmt.Println("Found square with corner at", x, y, "size", dx, "count:", squareCount)
						}
					}
				}
			}
		}
	}

	return squareCount
}

func isTree(grid [][]string, x, y int) bool {
	return y >= 0 && y < len(grid) && x >= 0 && x < len(grid[y]) && grid[y][x] == tree
}

func showGrid(grid [][]string) {
	for _, row := range grid {
		fmt.Println(strings.Join(row, ""))
	}
}
