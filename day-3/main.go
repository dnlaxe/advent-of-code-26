package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func main() {
	f, err := parse(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println("part 1:", f.part1())
	fmt.Println("part 2:", f.part2())

}

type point struct {
	row int
	col int
}

type forest struct {
	points []point
	trees  map[point]struct{}
}

func parse(r io.Reader) (f forest, err error) {
	var rowNum int

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Bytes()
		for col, ch := range line {
			switch ch {
			case '.':
				continue
			case '#':
				p := point{row: rowNum, col: col}
				f.points = append(f.points, p)
			default:
				return forest{}, fmt.Errorf("symbol error %d", ch)
			}
		}
		rowNum++

	}

	if err := scanner.Err(); err != nil {
		return forest{}, fmt.Errorf("scan input: %w", err)
	}

	f.trees = make(map[point]struct{}, len(f.points))
	for _, tree := range f.points {
		f.trees[tree] = struct{}{}
	}

	return f, nil
}

func (f forest) hasTree(p point) bool {
	_, ok := f.trees[p]
	return ok
}

func (f forest) part1() int {
	var total int

	for pos, topLeft := range f.points {

		for topRightPos := pos + 1; topRightPos < len(f.points); topRightPos++ {
			topRight := f.points[topRightPos]

			if topRight.row > topLeft.row {
				break
			}

			rowShift := topRight.col - topLeft.col
			bottomLeft := point{row: topLeft.row + rowShift, col: topLeft.col}
			bottomRight := point{row: topRight.row + rowShift, col: topRight.col}

			if f.hasTree(bottomLeft) && f.hasTree(bottomRight) {
				total++
			}
		}

	}
	return total
}

func (f forest) part2() int {

	var total int

	for pos, topLeft := range f.points {

		for topRightPos := pos + 1; topRightPos < len(f.points); topRightPos++ {
			topRight := f.points[topRightPos]
			if topRight.row >= topLeft.row && topRight.col > topLeft.col {
				colShift := topRight.row - topLeft.row
				rowShift := topRight.col - topLeft.col

				bottomLeft := point{row: topLeft.row + rowShift, col: topLeft.col - colShift}
				bottomRight := point{row: topRight.row + rowShift, col: topRight.col - colShift}

				if f.hasTree(bottomLeft) && f.hasTree(bottomRight) {
					total++
				}

			}
		}
	}
	return total
}
