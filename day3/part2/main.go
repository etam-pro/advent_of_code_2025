package main

import (
	"math"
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

		digits := make([]int, 12)

		for i, b := range batteries {
			for j := range digits {
				if digits[j] < b && len(batteries)-i >= 12-j {
					digits[j] = b

					for k := j + 1; k < len(digits); k++ {
						digits[k] = 0
					}

					break
				}
			}
		}

		max := 0
		for i, d := range digits {
			max += d * int(math.Pow(float64(10), float64(11.0-i)))
		}

		println(max)

		total += max
	})

	println(total)
}
