package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
)

func main() {
	counts, err := parse(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("part 1:", part1(counts))
	fmt.Println("part 2:", part2(counts))
}

func parse(r io.Reader) (map[int]int, error) {
	counts := map[int]int{}

	scanner := bufio.NewScanner(r)
	for lineNum := 1; scanner.Scan(); lineNum++ {
		line := scanner.Text()
		key, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("parse line %d: %w", lineNum, err)
		}
		counts[key]++
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan input: %w", err)
	}

	return counts, nil
}

func part1(counts map[int]int) int {
	type top struct {
		id, count int
	}
	var first, second, third top

	for id, count := range counts {
		if count <= third.count {
			continue
		}
		current := top{id, count}
		switch {
		case count > first.count:
			first, second, third = current, first, second
		case count > second.count:
			second, third = current, second
		default:
			third = current
		}
	}

	return first.id * second.id * third.id
}

func part2(counts map[int]int) int {
	type bottom struct {
		id, count int
	}
	var last, oneFromLast, secondFromLast = bottom{count: math.MaxInt}, bottom{count: math.MaxInt}, bottom{count: math.MaxInt}

	for id, count := range counts {
		if count >= secondFromLast.count {
			continue
		}
		current := bottom{id, count}
		switch {
		case count < last.count:
			last, oneFromLast, secondFromLast = current, last, oneFromLast
		case count < oneFromLast.count:
			oneFromLast, secondFromLast = current, oneFromLast
		default:
			secondFromLast = current
		}
	}

	return last.id * oneFromLast.id * secondFromLast.id
}
