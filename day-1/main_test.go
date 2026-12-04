package main

import (
	"os"
	"testing"
)

func loadCounts(t *testing.T, file string) map[int]int {
	t.Helper()

	input, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := input.Close(); err != nil {
			t.Errorf("close input: %v", err)
		}
	})

	counts, err := parse(input)
	if err != nil {
		t.Fatalf("parse() unexpected error: %v", err)
	}
	return counts
}

func TestDustyShed(t *testing.T) {
	t.Parallel()

	t.Run("part 1", func(t *testing.T) {
		t.Parallel()

		counts := loadCounts(t, "testdata/example.txt")
		if got, want := part1(counts), 186276; got != want {
			t.Errorf("part1() = %d, want %d", got, want)
		}
	})

	t.Run("part 2", func(t *testing.T) {
		t.Parallel()

		counts := loadCounts(t, "testdata/example.txt")
		if got, want := part2(counts), 193050; got != want {
			t.Errorf("part2() = %d, want %d", got, want)
		}
	})
}
