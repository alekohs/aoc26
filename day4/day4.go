package day4

import (
	"alekohs/aoc26/shared"
	"log"
	"strings"
)

func Run() {
	log.Println("Day 4")
	data := shared.ReadData("day4/data.txt")

	log.Println(part1(data))
	log.Println(part2(data))
}

func part1(barcodes []string) int {
	total := 0
	for _, b := range barcodes {
		for size := 1; size <= len(b); size++ {
			if fits(b, size) {
				total += size
				break
			}
		}
	}

	return total
}

func part2(data []string) int {
	total := 0
	var barcodeBuilder strings.Builder

	for _, s := range data {
		barcodeBuilder.WriteString(s)
	}

str := barcodeBuilder.String()
	for size := 1; size <= len(str); size++ {
		if fits(str, size) {
			total += size
			break
		}
	}

	return total

}

func fits(b string, size int) bool {
	for col := range size {
		var known byte
		for i := col; i < len(b); i += size {
			if b[i] == '?' {
				continue
			}
			if known != 0 && b[i] != known {
				return false
			}
			known = b[i]
		}
	}

	return true
}
