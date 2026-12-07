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

func parse(r io.Reader) ([][]byte, error) {
	line, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}
	trimmed := bytes.TrimSpace(line)
	return bytes.Split(trimmed, []byte("\n")), nil
}

func part1(input [][]byte) int {
	var total int
	for _, instruction := range input {
		total += getInstructionLength(instruction)
	}
	return total
}

func getInstructionLength(input []byte) int {

	inputSize := len(input)
	instructionLength := inputSize

	for offset := 1; offset < inputSize; offset++ {
		valid := true

		for start := 0; start < offset; start++ {

			maxSetSize := (inputSize / offset) + 1
			var tempSet = make(map[byte]struct{}, maxSetSize)

			for currentPos := start; currentPos < inputSize; currentPos += offset {

				if input[currentPos] == '?' {
					continue
				}
				tempSet[input[currentPos]] = struct{}{}
			}
			if len(tempSet) > 1 {
				valid = false
				break
			}
		}

		if valid {
			instructionLength = offset
			break
		}
	}

	return instructionLength
}

func part2(input [][]byte) int {
	return getInstructionLength(bytes.Join(input, nil))
}
