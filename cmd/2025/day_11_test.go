package main

import (
	"testing"
)

var day11Sample = []string{
	"aaa: you hhh",
	"you: bbb ccc",
	"bbb: ddd eee",
	"ccc: ddd eee fff",
	"ddd: ggg",
	"eee: out",
	"fff: out",
	"ggg: out",
	"hhh: ccc fff iii",
	"iii: out",
}

func TestParseDay11(t *testing.T) {
	graph := parseDay11([]string{"aaa: bbb ccc", "bbb: out"})

	if len(graph) != 2 {
		t.Fatalf("got %d devices, want 2", len(graph))
	}
	if got := graph["aaa"]; len(got) != 2 || got[0] != "bbb" || got[1] != "ccc" {
		t.Errorf(`graph["aaa"] = %v, want [bbb ccc]`, got)
	}
	if got := graph["bbb"]; len(got) != 1 || got[0] != "out" {
		t.Errorf(`graph["bbb"] = %v, want [out]`, got)
	}
}

func TestParseDay11BadLine(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected a panic for a line with no \": \"")
		}
	}()
	parseDay11([]string{"aaa bbb"})
}

func TestDay11CountPaths(t *testing.T) {
	tests := []struct {
		name  string
		graph map[string][]string
		start string
		want  int
	}{
		{name: "start is out", graph: map[string][]string{}, start: "out", want: 1},
		{name: "straight chain", graph: map[string][]string{"you": {"aaa"}, "aaa": {"out"}}, start: "you", want: 1},
		{name: "dead end", graph: map[string][]string{"you": {"aaa"}, "aaa": {}}, start: "you", want: 0},
		{name: "unknown device", graph: map[string][]string{"you": {"zzz"}}, start: "you", want: 0},
		{name: "diamond", graph: map[string][]string{"you": {"aaa", "bbb"}, "aaa": {"out"}, "bbb": {"out"}}, start: "you", want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := day11CountPaths(tt.start, tt.graph, make(map[string]int)); got != tt.want {
				t.Errorf("day11CountPaths(%q) = %d, want %d", tt.start, got, tt.want)
			}
		})
	}
}

func TestDay11CountPathsLoop(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected a panic for a looping network")
		}
	}()
	graph := map[string][]string{"you": {"aaa"}, "aaa": {"bbb"}, "bbb": {"aaa", "out"}}
	day11CountPaths("you", graph, make(map[string]int))
}

func TestDay11Part1(t *testing.T) {
	cfg := &config{}

	tests := []struct {
		name         string
		instructions []string
		want         int
	}{
		{name: "no you device", instructions: []string{}, want: 0},
		{name: "you straight to out", instructions: []string{"you: out"}, want: 1},
		{name: "sample input", instructions: day11Sample, want: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cfg.day11part1(tt.instructions); got != tt.want {
				t.Errorf("day11part1() = %d, want %d", got, tt.want)
			}
		})
	}
}

func BenchmarkParseDay11(b *testing.B) {
	for b.Loop() {
		_ = parseDay11(day11Sample)
	}
}

func BenchmarkDay11CountPaths(b *testing.B) {
	graph := parseDay11(day11Sample)
	for b.Loop() {
		_ = day11CountPaths("you", graph, make(map[string]int))
	}
}

func BenchmarkDay11Part1(b *testing.B) {
	cfg := &config{}
	for b.Loop() {
		_ = cfg.day11part1(day11Sample)
	}
}
