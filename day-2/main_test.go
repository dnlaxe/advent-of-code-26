package main

import (
	"os"
	"testing"
)

func loadInput(t *testing.T, file string) []byte {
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

func TestFulminatingFarmland(t *testing.T) {
	t.Parallel()

	t.Run("part 1", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			file string
			want int
		}{
			{"testdata/example_roygbv.txt", 11},
			{"testdata/example_vbgyor.txt", 30},
			{"testdata/example_vvvvvv.txt", 35},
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
			{"testdata/example_vrvbvg.txt", 33},
			{"testdata/example_groovyyoyo.txt", 55},
			{"testdata/example_roygbvroygbvroygbv.txt", 103},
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
