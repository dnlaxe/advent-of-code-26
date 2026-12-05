package main

import (
	"os"
	"testing"
)

func loadInput(t *testing.T, file string) forest {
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

func TestFoggyForest(t *testing.T) {
	t.Parallel()

	t.Run("part 1", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			file string
			want int
		}{
			{"testdata/example_1_a.txt", 1},
			{"testdata/example_1_b.txt", 1},
			{"testdata/example_1_c.txt", 1},
			{"testdata/example_1_d.txt", 1},
			{"testdata/example_2_a.txt", 2},
			{"testdata/example_2_b.txt", 2},
			{"testdata/example_2_c.txt", 2},
			{"testdata/example_2_d.txt", 2},
			{"testdata/example_5.txt", 5},
			{"testdata/example_30.txt", 30},
		}

		for _, tt := range tests {
			t.Run(tt.file, func(t *testing.T) {
				t.Parallel()

				input := loadInput(t, tt.file)
				if got := input.part1(); got != tt.want {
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
			{"testdata/example_p2_1_a.txt", 1},
			{"testdata/example_p2_1_b.txt", 1},
			{"testdata/example_p2_1_c.txt", 1},
			{"testdata/example_p2_1_d.txt", 1},
			{"testdata/example_p2_6_a.txt", 6},
			{"testdata/example_p2_6_b.txt", 6},
			{"testdata/example_p2_5.txt", 5},
			{"testdata/example_p2_196.txt", 196},
		}

		for _, tt := range tests {
			t.Run(tt.file, func(t *testing.T) {
				t.Parallel()

				input := loadInput(t, tt.file)
				if got := input.part2(); got != tt.want {
					t.Errorf("part2() = %d, want %d", got, tt.want)
				}
			})
		}
	})
}
