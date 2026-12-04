package main

import (
	"alekohs/aoc26/day1"
	"alekohs/aoc26/day2"
	"alekohs/aoc26/day3"
	"alekohs/aoc26/day4"
	// "alekohs/aoc26/day5"
	// "alekohs/aoc26/day6"
	// "alekohs/aoc26/day7"
	// "alekohs/aoc26/day8"
	// "alekohs/aoc26/day9"
	// "alekohs/aoc26/day10"
	// "alekohs/aoc26/day11"
	// "alekohs/aoc26/day12"
	"fmt"
	"os"
)

type Command struct {}

var commands = map[string]func() {
	"day1": day1.Run,
	"day2": day2.Run,
	"day3": day3.Run,
	"day4": day4.Run,
	// "day5": day5.Run,
	// "day6": day6.Run,
	// "day7": day7.Run,
	// "day8": day8.Run,
	// "day9": day9.Run,
	// "day10": day10.Run,
	// "day11": day11.Run,
	// "day12": day12.Run,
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
