package day6

import (
	"alekohs/aoc26/shared"
	"log"
	"slices"
	"strconv"
	"strings"
)

func Run() {
	log.Println("Day 6")
	instructions := shared.ReadData("day6/data.txt")

	log.Println(part1(instructions))
	log.Println(part2(instructions))
}

func part1(instructions []string) int {
	n := map[int][]int{}

	for _, y := range instructions {
		splitted := strings.Split(y, "-")
		id, _ := strconv.Atoi(splitted[0])
		arr := strings.SplitSeq(splitted[1], ",")

		for l := range arr {
			i, _ := strconv.Atoi(l)
			n[id] = append(n[id], i)
			n[i] = append(n[i], id)
		}

	}

	middle := 0

	for middle == 0 {
		if len(n) == 1 {
			for k := range n {
				middle = k
			}

			continue
		}

		removal := []int{}
		for i := range n {
			if len(n[i]) < 4 {
				removal = append(removal, i)
			}
		}

		for _, k := range removal {
			arr := n[k]
			delete(n, k)

			for _, d := range arr {
				indx := slices.Index(n[d], k)
				if indx >= 0 {
					n[d] = slices.Delete(n[d], indx, indx+1)
				}
			}
		}
	}

	return middle
}

func part2(instructions []string) int {
	return 0
}
