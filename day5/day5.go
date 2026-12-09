package day5

import (
	"alekohs/aoc26/shared"
	"log"
	"regexp"
	"strconv"
	"strings"
)

func Run() {
	log.Println("Day 5")
	data := shared.ReadData("day5/data.txt")
	clicks := strings.Split(data[0], " ")

	log.Println("Part1", part1(clicks))
	log.Println("Part2", part2(clicks))
}

func part1(clicks []string) int {
	result := 0
	mapped := map[int]([]string){}

	for x := range clicks {
		for i := range clicks {
			for j := range clicks {
				cc := []string{clicks[x], clicks[i], clicks[j]}
				d := calc(cc, nil)

				if mapped[d] != nil {
					continue
				}

				mapped[d] = cc
				result += d
			}
		}
	}

	return result
}

func part2(clicks []string) int {
	result := 0
	found := map[int]bool{0: true}
	todo := []int{0}

	for len(todo) > 0 {
		x := todo[0]

		for _, click := range clicks {
			cc := []string{click}
			d := calc(cc, &x)

			_, exists := found[d]
			if exists {
				continue
			}

			result += d
			found[d] = true
			todo = append(todo, d)
		}
		todo = todo[1:]
	}

	return result
}

func calc(clicks []string, startValue *int) int {
	result := 0

	if startValue != nil {
		result = *startValue
	}

	replacer := strings.NewReplacer("[", "", "]", "")
	for _, c := range clicks {
		val := replacer.Replace(c)
		numbers, _ := regexp.MatchString(`^[0-9]+$`, val)
		operators, _ := regexp.MatchString(`^[*/]\d$`, val)
		switcharo, _ := regexp.MatchString(`^[\d]->[\d]$`, val)

		if val == "oct" {
			x := strconv.FormatInt(int64(result), 8)
			y, e := strconv.Atoi(x)
			if e != nil {
				log.Fatal("Could not parse number", e)
				continue
			}

			result = validate(y, result)
		}

		if val == "bksp" {
			if result == 0 {
				continue
			}

			t := strconv.Itoa(result)
			x := t[0 : len(t)-1]

			if len(x) == 0 {
				result = 0
			} else {
				y, e := strconv.Atoi(x)
				if e != nil {
					log.Fatal("Could not parse number", e)
					continue
				}

				result = validate(y, result)
			}

		}

		if numbers {
			if result == 0 {
				x, e := strconv.Atoi(val)
				if e != nil {
					log.Fatal("Could not parse number", e)
					continue
				}

				result = x
			} else {
				t := strconv.Itoa(result)
				t1 := t + val

				x, e := strconv.Atoi(t1)
				if e != nil {
					log.Fatal("Could not parse number", e)
					continue
				}

				result = validate(x, result)
			}
			continue
		}

		if operators {
			op := val[0]
			x, e := strconv.Atoi(string(val[1]))

			if e != nil {
				log.Fatal("Could not parse number", e)
				continue
			}

			switch op {
			case '*':
				result = validate(result*x, result)
			case '/':
				result = validate(result/x, result)
			}

			continue
		}

		if switcharo {
			n := strings.ReplaceAll(val, "->", "")
			// log.Println("Time for a switchup", val)
			t := strconv.Itoa(result)
			t = strings.ReplaceAll(t, string(n[0]), string(n[1]))

			x, e := strconv.Atoi(t)

			if e != nil {
				log.Fatal("Could not parse number", e)
				continue
			}

			result = validate(x, result)
		}

	}

	return result
}

func validate(new int, org int) int {
	if len(strconv.Itoa(new)) > 4 {
		return org
	}

	return new
}
