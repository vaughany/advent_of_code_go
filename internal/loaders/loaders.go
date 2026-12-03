package loaders

import (
	"fmt"
	"io/fs"
	"strconv"
	"strings"
)

type Loader struct {
	fs        fs.FS
	year, day int
	sample    bool
	filename  string
}

func NewLoader(fsys fs.FS, year, day int, sample bool) Loader {
	suffix := ""
	if sample {
		suffix = "-sample"
	}

	filename := fmt.Sprintf("inputs/%02d%s.txt", day, suffix)

	return Loader{
		fs:       fsys,
		year:     year,
		day:      day,
		sample:   sample,
		filename: filename,
	}
}

// loadFile reads a file from the file system with one or more lines and returns a slice of strings.
// Unlike bufio.Scanner, there is no limit on line length.
func (l *Loader) loadFile() ([]string, error) {
	data, err := fs.ReadFile(l.fs, l.filename)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return nil, fmt.Errorf("input file '%s' has no lines", l.filename)
	}

	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, "\r")
	}

	return lines, nil
}

// GetStrings2 takes a file where every line is a string, and returns a slice of strings.
func (l *Loader) GetStrings() ([]string, error) {
	return l.loadFile()
}

// GetString takes a one-line file and returns a string.
func (l *Loader) GetString() (string, error) {
	lines, err := l.GetStrings()
	if err != nil {
		return "", err
	}

	return lines[0], nil
}

// GetStringsGrid returns a 2D slice of strings where the width is the length of the first string and the height is the number of rows.
// Every row must be the same width as the first.
func (l *Loader) GetStringsGrid() ([][]string, error) {
	data, err := l.GetStrings()
	if err != nil {
		return nil, err
	}

	width := len(data[0])
	height := len(data)

	result := make([][]string, height)
	for i, d := range data {
		if len(d) != width {
			return nil, fmt.Errorf("grid row %d has width %d, expected %d", i+1, len(d), width)
		}

		row := make([]string, width)
		for j := 0; j < len(d); j++ {
			row[j] = string(d[j])
		}
		result[i] = row
	}

	return result, nil
}

//

//

// Older functions, to be deprecated eventually.

// GetStrings takes a file where every line is a string, and returns a slice of strings.
func GetStrings(loader Loader) ([]string, error) {
	return loader.loadFile()
}

// GetString takes a one-line file and returns a string.
func GetString(loader Loader) (string, error) {
	lines, err := GetStrings(loader)
	if err != nil {
		return "", err
	}

	return lines[0], nil
}

// GetInts takes a file where every line is an int, and returns a slice of ints.
// A blank line is an error: use GetIntGroups for blank-line-separated groups of ints.
func GetInts(loader Loader) ([]int, error) {
	data, err := GetStrings(loader)
	if err != nil {
		return nil, err
	}

	result := make([]int, 0, len(data))
	for i, line := range data {
		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}

		result = append(result, num)
	}

	return result, nil
}

// GetIntGroups takes a file of ints, one per line, in groups separated by blank lines, and returns a slice of groups.
func GetIntGroups(loader Loader) ([][]int, error) {
	data, err := GetStrings(loader)
	if err != nil {
		return nil, err
	}

	var (
		result [][]int
		group  []int
	)
	for i, line := range data {
		if line == "" {
			if len(group) > 0 {
				result = append(result, group)
				group = nil
			}

			continue
		}

		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}

		group = append(group, num)
	}

	if len(group) > 0 {
		result = append(result, group)
	}

	return result, nil
}

// GetInt takes a one-line file and returns an int.
func GetInt(loader Loader) (int, error) {
	nums, err := GetInts(loader)
	if err != nil {
		return 0, err
	}

	return nums[0], nil
}

// Get2DInts takes a file where every line is multiple ints separated by whitespace, and returns [][]int (2D slice of ints).
func Get2DInts(loader Loader) ([][]int, error) {
	input, err := GetStrings(loader)
	if err != nil {
		return nil, err
	}

	result := make([][]int, 0, len(input))
	for _, lineStr := range input {
		lineSlice := strings.Fields(lineStr)

		intSlice := make([]int, 0, len(lineSlice))
		for _, ls := range lineSlice {
			thisInt, err := strconv.Atoi(ls)
			if err != nil {
				return nil, err
			}

			intSlice = append(intSlice, thisInt)
		}

		result = append(result, intSlice)
	}

	return result, nil
}

// GetBytes takes a one-line file and returns a slice of bytes.
func GetBytes(loader Loader) ([]byte, error) {
	line, err := GetString(loader)
	if err != nil {
		return []byte{}, err
	}

	return []byte(line), nil
}

// GetCSInts takes a one-line file where each data point is a comma-separated int, and returns a slice of ints.
func GetCSInts(loader Loader) ([]int, error) {
	data, err := GetString(loader)
	if err != nil {
		return nil, err
	}

	split := strings.Split(data, ",")
	result := make([]int, 0, len(split))
	for _, s := range split {
		num, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			return nil, err
		}

		result = append(result, num)
	}

	return result, nil
}

// GetStringsGrid returns a 2D slice of strings where the width is the length of the first string and the height is the number of rows.
// Every row must be the same width as the first.
func GetStringsGrid(loader Loader) ([][]string, error) {
	data, err := GetStrings(loader)
	if err != nil {
		return nil, err
	}

	width := len(data[0])
	height := len(data)

	result := make([][]string, height)
	for i, d := range data {
		if len(d) != width {
			return nil, fmt.Errorf("grid row %d has width %d, expected %d", i+1, len(d), width)
		}

		row := make([]string, width)
		for j := 0; j < len(d); j++ {
			row[j] = string(d[j])
		}
		result[i] = row
	}

	return result, nil
}
