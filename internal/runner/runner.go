package runner

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"time"

	"vaughany.com/advent_of_code_go/internal/aocconfig"
	"vaughany.com/advent_of_code_go/internal/inputs"
	"vaughany.com/advent_of_code_go/internal/loaders"
	"vaughany.com/advent_of_code_go/internal/output"
)

// Options holds the command-line options which a day's solution may use.
type Options struct {
	Debug, Sample, Timing bool
}

// Solution solves both parts of one day's puzzle.
type Solution func(loader loaders.Loader) error

// Year describes one year's puzzles and their solutions.
type Year struct {
	Year int
	// FS holds the year's input files, in an 'inputs' folder.
	FS fs.FS
	// Options is populated from the command-line flags before any Solution is run.
	Options *Options
	// Solutions maps the day number to that day's Solution. Missing days are reported as not yet implemented.
	Solutions map[int]Solution
}

// Main runs the year's command-line program, and exits with a non-zero status on error.
func Main(y Year) {
	err := Run(y)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

// Run parses the command-line flags and runs the requested action or day(s).
func Run(y Year) error {
	startup := time.Now()

	if y.Options == nil {
		y.Options = &Options{}
	}

	var (
		day        = time.Now().Day()
		runAllDays bool
	)

	flag.Usage = func() {
		output.Info(aocconfig.GetVersionInfo(y.Year))
		fmt.Fprintf(flag.CommandLine.Output(), "Usage of %s:\n", os.Args[0])
		flag.PrintDefaults()
	}

	flag.BoolVar(&y.Options.Debug, "d", y.Options.Debug, "display debugging information")
	flag.BoolVar(&y.Options.Sample, "s", y.Options.Sample, "use the sample input file")
	flag.BoolVar(&y.Options.Timing, "t", y.Options.Timing, "display timing information")
	flag.IntVar(&day, "day", day, "run only this day")
	flag.BoolVar(&runAllDays, "all-days", runAllDays, "run all days (overrides '-day')")

	getInput := flag.Bool("get-input", false, "fetches today's input (uses the AOC_SESSION env var, or the cookie stored in '.cookie')")
	getAllInputs := flag.Bool("get-all-inputs", false, "fetches all inputs for all previous years (uses the AOC_SESSION env var, or the cookie stored in '.cookie')")
	webserver := flag.Bool("webserver", false, "launch web server to see input files")
	version := flag.Bool("version", false, "version info")
	listFiles := flag.Bool("list-files", false, "list embedded files")
	flag.Parse()

	output.Title(y.Year)

	switch {
	case *webserver:
		return inputs.ServeInputs(y.FS, "127.0.0.1:8080")

	case *version:
		output.Info(aocconfig.GetVersionInfo(y.Year))

		return nil

	case *listFiles:
		return inputs.PrintAllFilenames(y.FS)

	case *getInput:
		return inputs.GetPuzzleInput(y.Year, day)

	case *getAllInputs:
		return inputs.GetAllPuzzleInputs(2015, y.Year-1, true)

	case runAllDays:
		for d := 1; d <= aocconfig.DaysInYear(y.Year); d++ {
			err := y.runDay(d)
			if err != nil {
				return err
			}
		}

		fmt.Println()
		output.TimeInfo(output.InfoTypeWholeRun, time.Since(startup))

		return nil
	}

	return y.runDay(day)
}

func (y Year) runDay(day int) error {
	output.Subtitle(day)

	solution, ok := y.Solutions[day]
	if !ok {
		output.NotYetImplemented()

		return nil
	}

	return solution(loaders.NewLoader(y.FS, y.Year, day, y.Options.Sample))
}

// RunDay is a generic helper function that handles the common boilerplate
// for running a day's puzzle: loading input, timing, and output formatting.
// T is the input type (e.g., []string, string)
// R1 is the return type for part 1 (e.g., int, int64)
// R2 is the return type for part 2 (e.g., int, int64)
func RunDay[T any, R1 any, R2 any](
	opts Options,
	loader loaders.Loader,
	loadInput func(loaders.Loader) (T, error),
	part1 func(T) R1,
	part2 func(T) R2,
) error {
	return RunDayWithExtra(
		opts,
		loader,
		loadInput,
		func(instructions T) (R1, struct{}) { return part1(instructions), struct{}{} },
		func(instructions T, _ struct{}) R2 { return part2(instructions) },
	)
}

// RunDayWithExtra handles the special case where part1 returns multiple values
// and part2 needs both the input and the extra value(s) from part1.
// T is the input type (e.g., []string)
// R1 is the return type for part 1 (e.g., int)
// E is the extra value type returned by part1 (e.g., []xy)
// R2 is the return type for part 2 (e.g., int)
func RunDayWithExtra[T any, R1 any, E any, R2 any](
	opts Options,
	loader loaders.Loader,
	loadInput func(loaders.Loader) (T, error),
	part1 func(T) (R1, E),
	part2 func(T, E) R2,
) error {
	timingStart := time.Now()

	instructions, err := loadInput(loader)
	if err != nil {
		return err
	}
	if opts.Timing {
		output.TimeInfo(output.InfoTypeSetup, time.Since(timingStart))
	}

	timingPartOne := time.Now()
	answerPt1, extra := part1(instructions)
	output.AnswerPart1(answerPt1)
	if opts.Timing {
		output.TimeInfo(output.InfoTypeOne, time.Since(timingPartOne))
	}

	timingPartTwo := time.Now()
	output.AnswerPart2(part2(instructions, extra))
	if opts.Timing {
		output.TimeInfo(output.InfoTypeTwo, time.Since(timingPartTwo))
	}

	if opts.Timing {
		output.TimeInfo(output.InfoTypeBoth, time.Since(timingPartOne))
		output.TimeInfo(output.InfoTypeEverything, time.Since(timingStart))
	}

	return nil
}
