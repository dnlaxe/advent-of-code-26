package main

import (
	"os"
	"testing"
)

func loadInput(t *testing.T, file string) []string {
	t.Helper()

	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := f.Close(); err != nil {
			t.Errorf("close input: %v", err)
		}
	})

	input, err := parse(f)
	if err != nil {
		t.Fatalf("parse() unexpected error: %v", err)
	}
	return input
}

func TestRhythmicFactory(t *testing.T) {
	t.Parallel()

	t.Run("part 1", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			file string
			want int
		}{
			{"testdata/example_4268.txt", 4268},
		}

		for _, tt := range tests {
			t.Run(tt.file, func(t *testing.T) {
				t.Parallel()

				input := loadInput(t, tt.file)
				if got := part1(input); got != tt.want {
					t.Errorf("part1() = %d, want %d", got, tt.want)
				}
			})
		}
	})

	t.Run("part 2", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			file string
			want int
		}{
			{"testdata/example_4268.txt", 35332647},
		}

		for _, tt := range tests {
			t.Run(tt.file, func(t *testing.T) {
				t.Parallel()

				input := loadInput(t, tt.file)
				if got := part2(input); got != tt.want {
					t.Errorf("part2() = %d, want %d", got, tt.want)
				}
			})
		}
	})
}
