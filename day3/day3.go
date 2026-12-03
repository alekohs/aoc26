package day3

import (
	"alekohs/aoc26/shared"
	"log"
)

func Run() {
	log.Println("Day 3")
	data := shared.ReadData("day3/data.txt")

	log.Println(part1(data))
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

func part2(rows []string) int {
	return 0
}
