package main

import (
	"alekohs/aoc26/day1"
	"alekohs/aoc26/day2"
	"alekohs/aoc26/day3"
	"alekohs/aoc26/day4"
	"alekohs/aoc26/day5"
	"alekohs/aoc26/day6"
	"alekohs/aoc26/day7"
	"alekohs/aoc26/day8"
	"alekohs/aoc26/day9"
	"alekohs/aoc26/day10"
	"alekohs/aoc26/day11"
	"alekohs/aoc26/day12"
	"alekohs/aoc26/day13"
	"alekohs/aoc26/day14"
	"alekohs/aoc26/day15"
	"alekohs/aoc26/day16"
	"alekohs/aoc26/day17"
	"alekohs/aoc26/day18"
	"alekohs/aoc26/day19"
	"alekohs/aoc26/day20"
	"alekohs/aoc26/day21"
	"alekohs/aoc26/day22"
	"alekohs/aoc26/day23"
	"alekohs/aoc26/day24"
	"fmt"
	"os"
)

type Command struct {}

var commands = map[string]func() {
	"day1": day1.Run,
	"day2": day2.Run,
	"day3": day3.Run,
	"day4": day4.Run,
	"day5": day5.Run,
	"day6": day6.Run,
	"day7": day7.Run,
	"day8": day8.Run,
	"day9": day9.Run,
	"day10": day10.Run,
	"day11": day11.Run,
	"day12": day12.Run,
	"day13": day13.Run,
	"day14": day14.Run,
	"day15": day15.Run,
	"day16": day16.Run,
	"day17": day17.Run,
	"day18": day18.Run,
	"day19": day19.Run,
	"day20": day20.Run,
	"day21": day21.Run,
	"day22": day22.Run,
	"day23": day23.Run,
	"day24": day24.Run,
	}

func main() {
	fmt.Println("This is the AOC for 2026")

	if len(os.Args) < 2 {
		fmt.Println("usage: make run <day>")
		os.Exit(1)
	}

	run, ok := commands[os.Args[1]]
	if !ok {
		fmt.Printf("unknown day: %s\n", os.Args[1])
		os.Exit(1)
	}

	run()
}
