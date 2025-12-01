package main

import (
	"regexp"

	"github.com/etam-pro/advent_of_code_2025/utils"
)

type Instruction struct {
	RL   string
	Dist int
}

func main() {
	instructions := []Instruction{}

	re := regexp.MustCompile(`([A-Za-z]+)([0-9]+)`)

	utils.ReadLines("day1/input", func(line string) {
		matches := re.FindStringSubmatch(line)
		instructions = append(instructions, Instruction{
			RL:   matches[1],
			Dist: utils.ParseLineInts(matches[2])[0],
		})
	})

	pointer := 50
	count := 0

	for _, instr := range instructions {
		var new int = pointer

		full := instr.Dist / 100
		count += full

		if instr.RL == "R" {
			new += instr.Dist % 100
		} else {
			new -= instr.Dist % 100
		}

		if pointer != 0 && (new <= 0 || new >= 100) {
			count++
		}

		pointer = (new + 100) % 100
	}

	println(count)
}
