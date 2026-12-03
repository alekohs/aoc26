package main

import (
	"alekohs/aoc26/day1"
	"alekohs/aoc26/day2"
	"alekohs/aoc26/day3"
	"fmt"
	"os"
)

type Command struct {}

var commands = map[string]func() {
	"day1": day1.Run,
	"day2": day2.Run,
	"day3": day3.Run,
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
