package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

func main() {
	input, err := parse(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}

func parse(r io.Reader) ([]byte, error) {
	line, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}
	return bytes.TrimSpace(line), nil
}

var waypoints = map[byte]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

func getTotal(input []byte) int {
	currentPos, total := 0, 0

	for _, ch := range input {
		distance := waypoints[ch] - currentPos
		if distance > 0 {
			total += distance
		} else {
			total += (distance + 6)
		}
		currentPos = waypoints[ch]
	}

	return total
}

func part1(input []byte) int {
	return getTotal(input)
}

func part2(input []byte) int {

	points := []byte{'r', 'v', 'b', 'g', 'y', 'o'}
	rearrangedPoints := make([]byte, 0, len(input))

	for _, waypoint := range points {
		for _, ch := range input {
			if waypoint == ch {
				rearrangedPoints = append(rearrangedPoints, ch)
			}
		}
	}

	return getTotal(rearrangedPoints)
}
