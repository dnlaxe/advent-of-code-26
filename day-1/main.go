package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {

	counts := map[int]int{}

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		key, err := strconv.Atoi(line)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		counts[key]++
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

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

	fmt.Println(first.id * second.id * third.id)
}
