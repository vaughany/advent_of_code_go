package main

import (
	"fmt"
	"strings"

	"vaughany.com/advent_of_code_go/internal/loaders"
	"vaughany.com/advent_of_code_go/internal/runner"
)

func (cfg *config) day04(loader loaders.Loader) error {
	return runner.RunDay(
		cfg.Options,
		loader,
		loaders.GetStrings,
		cfg.day04part1,
		cfg.day04part2,
	)
}

// 2026-04-1: 8144
func (cfg *config) day04part1(barcodes []string) int {
	total := 0

	for _, barcode := range barcodes {
		for period := 1; period <= len(barcode); period++ {
			if day04fitsPeriod(barcode, period) {
				if cfg.Debug {
					fmt.Println(barcode, "needs", period, "instructions")
				}

				total += period
				break
			}
		}
	}

	return total
}

// 2026-04-2: 1932
func (cfg *config) day04part2(barcodes []string) int {
	total := 0

	var uberBarcode strings.Builder

	for _, barcode := range barcodes {
		uberBarcode.WriteString(barcode)
	}

	for period := 1; period <= len(uberBarcode.String()); period++ {
		if day04fitsPeriod(uberBarcode.String(), period) {
			if cfg.Debug {
				fmt.Println(uberBarcode.String(), "needs", period, "instructions")
			}

			total += period
			break
		}
	}

	return total
}

func day04fitsPeriod(barcode string, period int) bool {
	slot := make([]byte, period)

	for i := 0; i < len(barcode); i++ {
		colour := barcode[i]
		if colour == '?' {
			continue // Wildcard.
		}

		s := i % period
		switch slot[s] {
		case 0:
			slot[s] = colour // First known colour for this instruction, so keep it.
		case colour:
			// Same colour as before, which is fine.
		default:
			return false // Nothing doing.
		}
	}

	return true
}
