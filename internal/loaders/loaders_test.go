package loaders

import (
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func loaderFor(contents string) Loader {
	fsys := fstest.MapFS{"inputs/01.txt": {Data: []byte(contents)}}

	return NewLoader(fsys, 2025, 1, false)
}

func TestGetStrings(t *testing.T) {
	tests := []struct {
		name     string
		contents string
		want     []string
	}{
		{"trailing newline", "a\nb\n", []string{"a", "b"}},
		{"no trailing newline", "a\nb", []string{"a", "b"}},
		{"blank line kept", "a\n\nb\n", []string{"a", "", "b"}},
		{"crlf", "a\r\nb\r\n", []string{"a", "b"}},
		{"line longer than 64KB", strings.Repeat("x", 100_000) + "\n", []string{strings.Repeat("x", 100_000)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetStrings(loaderFor(tt.contents))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetStringsEmptyFile(t *testing.T) {
	_, err := GetStrings(loaderFor(""))
	if err == nil {
		t.Fatal("expected an error for an empty file")
	}
}

func TestGetIntsRejectsBlankLines(t *testing.T) {
	_, err := GetInts(loaderFor("1\n\n2\n"))
	if err == nil {
		t.Fatal("expected an error for a blank line")
	}
}

func TestGetIntGroups(t *testing.T) {
	got, err := GetIntGroups(loaderFor("1\n2\n\n3\n\n\n4\n5\n"))
	if err != nil {
		t.Fatal(err)
	}

	want := [][]int{{1, 2}, {3}, {4, 5}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestGet2DIntsMultipleSpaces(t *testing.T) {
	got, err := Get2DInts(loaderFor("1  2   3\n 4 5\n"))
	if err != nil {
		t.Fatal(err)
	}

	want := [][]int{{1, 2, 3}, {4, 5}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestGetCSIntsWithSpaces(t *testing.T) {
	got, err := GetCSInts(loaderFor("1, 2 ,3\n"))
	if err != nil {
		t.Fatal(err)
	}

	want := []int{1, 2, 3}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestGetStringsGridRaggedRows(t *testing.T) {
	_, err := GetStringsGrid(loaderFor("ab\nabc\n"))
	if err == nil {
		t.Fatal("expected an error for a ragged grid")
	}

	got, err := GetStringsGrid(loaderFor("ab\ncd\n"))
	if err != nil {
		t.Fatal(err)
	}

	want := [][]string{{"a", "b"}, {"c", "d"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
