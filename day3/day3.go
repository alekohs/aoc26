package day3

import (
	"alekohs/aoc26/shared"
	"log"
)

func Run() {
	log.Println("Day 3")
	data := shared.ReadData("day3/data.txt")

	log.Println(part1(data))
	log.Println(part2(data))
}

func part1(data []string) int {
	grid := shared.ConvertTo2D(data, len(data[0]), func(array []string, mArray [][]string) [][]string {
		for r, row := range array {
			for c, column := range row {
				mArray[r][c] = string(column)
			}
		}
		return mArray
	})

	count := 0
	rows := len(grid)
	cols := len(grid[0])

	for row := range rows {
		for col := range cols {
			if grid[row][col] != "#" {
				continue
			}

			for d := 1; row+d < rows && col+d < rows; d++ {
				if grid[row][col+d] == "#" &&
					grid[row+d][col] == "#" &&
					grid[row+d][col+d] == "#" {

					count++
				}
			}
		}
	}

	return count
}

func part2(data []string) int {
	grid := shared.ConvertTo2D(data, len(data[0]), func(array []string, mArray [][]string) [][]string {
		for r, row := range array {
			for c, column := range row {
				mArray[r][c] = string(column)
			}
		}
		return mArray
	})

	count := 0
	rows := len(grid)
	cols := len(grid[0])

	for row := range rows {
		for col := range cols {
			if grid[row][col] != "#" {
				continue
			}

			for dr := range rows {
				for dc := 1; dc < cols; dc++ {

					// Corner 2, 3, 4
					r2, c2, r3, c3, r4, c4 := row+dr, col+dc, row+dr+dc, col+dc-dr, row+dc, col-dr

					if (r2 < 0 || r2 >= rows || c2 < 0 || c2 >= cols) ||
						(r3 < 0 || r3 >= rows || c3 < 0 || c3 >= cols) ||
						(r4 < 0 || r4 >= rows || c4 < 0 || c4 >= cols) {

						continue
					}

					if grid[r2][c2] == "#" &&
						grid[r3][c3] == "#" &&
						grid[r4][c4] == "#" {
						count++
					}
				}
			}
		}
	}

	return count

}
