package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func main() {
	input, err := parse(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(input)
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}

func parse(r io.Reader) ([]string, error) {

	scanner := bufio.NewScanner(r)
	scanner.Split(bufio.ScanWords)

	var tokens []string

	for scanner.Scan() {
		token := scanner.Text()

		if len(token) > 2 && token[0] == '[' && token[len(token)-1] == ']' {
			tokens = append(tokens, token[1:len(token)-1])
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}

	return tokens, nil
}

func appendDigit(back string) func(int) int {
	return func(x int) int {
		front := strconv.Itoa(x)
		complete, _ := strconv.Atoi(front + back)
		return complete
	}
}

func popDigit() func(int) int {
	return func(x int) int {
		return x / 10

	}
}

func multiply(multiple string) func(int) int {
	return func(x int) int {
		num, _ := strconv.Atoi(multiple)
		return num * x
	}
}

func divide(divisor string) func(int) int {
	return func(x int) int {
		num, _ := strconv.Atoi(divisor)
		return x / num
	}
}

func replaceAll(dead, replacement string) func(int) int {
	return func(x int) int {
		s := strconv.Itoa(x)
		num, _ := strconv.Atoi(strings.ReplaceAll(s, dead, replacement))
		return num
	}
}

func showOctal() func(int) int {
	return func(x int) int {
		s := strconv.FormatInt(int64(x), 8)
		octalValue, _ := strconv.Atoi(s)
		return octalValue
	}
}

func createOps(input []string) []func(int) int {
	ops := make([]func(int) int, 0, len(input))

	for _, button := range input {
		switch {
		case button[0] == '*':
			ops = append(ops, multiply(button[1:]))

		case button[0] == '/':
			ops = append(ops, divide(button[1:]))

		case button == "oct":
			ops = append(ops, showOctal())

		case button == "bksp":
			ops = append(ops, popDigit())

		case strings.Contains(button, "->"):
			dead, replacement, _ := strings.Cut(button, "->")
			ops = append(ops, replaceAll(dead, replacement))

		default:
			ops = append(ops, appendDigit(button))
		}
	}
	return ops
}

func part1(input []string) int {
	instructions := createOps(input)

	seen := map[int]struct{}{0: {}}
	displays := []int{0}

	for range 3 {
		var nextDisplays []int
		for _, val := range displays {
			for _, op := range instructions {
				num := op(val)
				if _, ok := seen[num]; !ok {
					seen[num] = struct{}{}
					nextDisplays = append(nextDisplays, num)
				}
			}
		}
		displays = nextDisplays
	}

	total := 0
	for t := range seen {
		total += t
	}
	return total
}

func part2(input []string) int {
	instructions := createOps(input)

	seen := map[int]struct{}{0: {}}
	displays := []int{0}

	for len(displays) > 0 {
		var nextDisplays []int
		for _, val := range displays {
			for _, op := range instructions {
				num := op(val)
				if num > 9999 {
					continue
				}
				if _, ok := seen[num]; !ok {
					seen[num] = struct{}{}
					nextDisplays = append(nextDisplays, num)
				}
			}
		}
		displays = nextDisplays
	}

	total := 0
	for t := range seen {
		total += t
	}
	return total
}
