package inputs

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"vaughany.com/advent_of_code_go/internal/aocconfig"
	"vaughany.com/advent_of_code_go/internal/output"
)

// ErrNotFound is returned when a puzzle input is not (yet) available.
var ErrNotFound = errors.New("puzzle input not found")

// PrintAllFilenames prints the name and size of every file in the supplied file system.
// https://gist.github.com/clarkmcc/1fdab4472283bb68464d066d6b4169bc?permalink_comment_id=4405804#gistcomment-4405804
func PrintAllFilenames(fsys fs.FS) error {
	var files []string

	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}

		files = append(files, fmt.Sprintf("%s\t%d", strings.TrimPrefix(path, "inputs/"), info.Size()))

		return nil
	})
	if err != nil {
		return err
	}

	fmt.Println("Files:", len(files))

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
	for _, file := range files {
		fmt.Fprintln(tw, file)
	}
	tw.Flush()

	return nil
}

// loadCookie returns the adventofcode.com session cookie from the AOC_SESSION environment variable if it is set,
// otherwise from a .cookie file in the current directory.
func loadCookie() (string, error) {
	if cookie := strings.TrimSpace(os.Getenv("AOC_SESSION")); cookie != "" {
		return cookie, nil
	}

	cookieBytes, err := os.ReadFile(".cookie")
	if err != nil {
		return "", fmt.Errorf("AOC_SESSION is not set and failed to read .cookie file: %w", err)
	}

	cookie := strings.TrimSpace(string(cookieBytes))
	if cookie == "" {
		return "", errors.New("session cookie in .cookie file is empty")
	}

	return cookie, nil
}

// GetPuzzleInput downloads a puzzle input file for the given year and day.
// It reads the session cookie from the AOC_SESSION environment variable, or a .cookie file in the current directory.
// If the input is not available, the returned error wraps ErrNotFound.
func GetPuzzleInput(year, day int) error {
	// Load that cookie.
	cookie, err := loadCookie()
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 10 * time.Second}

	url := fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", year, day)
	output.Infof("Fetching %s...", url)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("User-Agent", aocconfig.UserAgent)
	req.AddCookie(&http.Cookie{
		Name:  "session",
		Value: cookie,
	})

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("%d day %02d: %w", year, day, ErrNotFound)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("expected 200 OK, received %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	// Make the inputs folder for the specified year, if it doesn't exist.
	err = os.MkdirAll(fmt.Sprintf("./cmd/%d/inputs", year), os.ModePerm)
	if err != nil {
		return err
	}

	// This path references the path within the code repository and will not work if using a compiled binary.
	filename := fmt.Sprintf("./cmd/%d/inputs/%02d.txt", year, day)
	err = os.WriteFile(filename, bodyBytes, 0664)
	if err != nil {
		return err
	}

	output.Infof("%d bytes written to %s.", len(bodyBytes), filename)

	return nil
}

// ServeInputs creates a http web server on the supplied address, and serves the inputs from the supplied file system.
func ServeInputs(fsys fs.FS, address string) error {
	serverRoot, err := fs.Sub(fsys, "inputs")
	if err != nil {
		return err
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(serverRoot)))

	output.Info("Running web server on http://" + address)

	err = http.ListenAndServe(address, mux)
	if err != nil {
		return err
	}

	return nil
}

// GetAllPuzzleInputs downloads Advent of Code input files for a range of years and days.
// It reads the session cookie from the AOC_SESSION environment variable, or a .cookie file in the current directory.
// startYear and endYear define the range of years to download (inclusive).
// skipExisting will skip files that already exist if true.
func GetAllPuzzleInputs(startYear, endYear int, skipExisting bool) error {
	failedDownloads := 0

	for year := startYear; year <= endYear; year++ {
		output.Infof("Year %d", year)

		for day := 1; day <= aocconfig.DaysInYear(year); day++ {
			filename := fmt.Sprintf("./cmd/%d/inputs/%02d.txt", year, day)

			// Skip if file exists and skipExisting is true
			if skipExisting {
				if fi, err := os.Stat(filename); err == nil && fi.Size() > 0 {
					output.Infof("skipping %d day %02d (already exists and is not empty)", year, day)
					continue
				}
			}

			output.Infof("Downloading %d day %02d", year, day)
			err := GetPuzzleInput(year, day)
			switch {
			case errors.Is(err, ErrNotFound):
				output.Infof("day %02d not available (404)", day)
			case err != nil:
				// For other errors, log and count as failure
				output.Infof("failed to download: %v", err)
				failedDownloads++
			}

			// Rate limiting delay, after every request whether it succeeded or not.
			sleepSeconds := 5 + rand.IntN(6)
			output.Infof("sleeping for %d seconds", sleepSeconds)
			time.Sleep(time.Second * time.Duration(sleepSeconds))
		}
	}

	if failedDownloads > 0 {
		return fmt.Errorf("completed with %d failed download(s)", failedDownloads)
	}

	output.Info("all downloads completed successfully!")
	return nil
}
