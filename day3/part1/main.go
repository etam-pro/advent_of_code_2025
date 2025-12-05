package main

import (
	"strconv"
	"strings"

	"github.com/etam-pro/advent_of_code_2025/utils"
)

func main() {
	total := 0

	utils.ReadLines("day3/input", func(line string) {
		chars := strings.Split(line, "")

		batteries := make([]int, 0)
		for _, c := range chars {
			num, _ := strconv.Atoi(c)
			batteries = append(batteries, num)
		}

		h1, h2 := 0, 0

		for i, b := range batteries {

			if h1 < b && i < len(batteries)-1 {
				h1 = b
				h2 = 0
				continue
			}

			if h2 < b {
				h2 = b
			}
		}

		max := h1*10 + h2
		println(max)

		total += max
	})

	println(total)
}
