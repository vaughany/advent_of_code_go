package main

import (
	"testing"
)

var day10Sample = []string{
	"[.##.] (3) (1,3) (2) (2,3) (0,2) (0,1) {3,5,4,7}",
	"[...#.] (0,2,3,4) (2,3) (0,4) (0,1,2) (1,2,3,4) {7,5,12,7,2}",
	"[.###.#] (0,1,2,3,4) (0,3,4) (0,1,2,4,5) (1,2) {10,11,11,5,10,5}",
}

func TestParseDay10Instruction(t *testing.T) {
	m := parseDay10Instruction(day10Sample[0])

	if m.lights != ".##." {
		t.Errorf("lights = %q, want %q", m.lights, ".##.")
	}
	if m.lightsBitmask != 0b0110 {
		t.Errorf("lightsBitmask = %04b, want 0110", m.lightsBitmask)
	}
	wantButtons := []uint{0b1000, 0b1010, 0b0100, 0b1100, 0b0101, 0b0011}
	if len(m.buttonsBitmask) != len(wantButtons) {
		t.Fatalf("got %d buttons, want %d", len(m.buttonsBitmask), len(wantButtons))
	}
	for i, want := range wantButtons {
		if m.buttonsBitmask[i] != want {
			t.Errorf("buttonsBitmask[%d] = %04b, want %04b", i, m.buttonsBitmask[i], want)
		}
	}
	wantJoltage := []int{3, 5, 4, 7}
	for i, want := range wantJoltage {
		if m.joltage[i] != want {
			t.Errorf("joltage[%d] = %d, want %d", i, m.joltage[i], want)
		}
	}
}

func TestMinLightPresses(t *testing.T) {
	tests := []struct {
		name    string
		target  uint
		buttons []uint
		want    int
	}{
		{name: "already solved", target: 0, buttons: []uint{0b1}, want: 0},
		{name: "single button", target: 0b11, buttons: []uint{0b11}, want: 1},
		// A pair (0,1) matches, but button 2 alone matches too and must win.
		{name: "single beats earlier pair", target: 0b11, buttons: []uint{0b01, 0b10, 0b11}, want: 1},
		{name: "needs three", target: 0b111, buttons: []uint{0b001, 0b010, 0b100}, want: 3},
		{name: "impossible", target: 0b10, buttons: []uint{0b01}, want: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := minLightPresses(tt.target, tt.buttons); got != tt.want {
				t.Errorf("minLightPresses(%b, %b) = %d, want %d", tt.target, tt.buttons, got, tt.want)
			}
		})
	}
}

func TestDay10Part1(t *testing.T) {
	cfg := &config{}

	tests := []struct {
		name         string
		instructions []string
		want         int
	}{
		{name: "empty input", instructions: []string{}, want: 0},
		{name: "sample machine 1", instructions: day10Sample[0:1], want: 2},
		{name: "sample machine 2", instructions: day10Sample[1:2], want: 3},
		{name: "sample machine 3", instructions: day10Sample[2:3], want: 2},
		{name: "sample input", instructions: day10Sample, want: 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cfg.day10part1(tt.instructions); got != tt.want {
				t.Errorf("day10part1() = %d, want %d", got, tt.want)
			}
		})
	}
}

func BenchmarkMinLightPresses(b *testing.B) {
	m := parseDay10Instruction(day10Sample[1])
	for b.Loop() {
		_ = minLightPresses(m.lightsBitmask, m.buttonsBitmask)
	}
}

func BenchmarkDay10Part1(b *testing.B) {
	cfg := &config{}
	for b.Loop() {
		_ = cfg.day10part1(day10Sample)
	}
}
