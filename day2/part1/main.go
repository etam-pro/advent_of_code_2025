package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/etam-pro/advent_of_code_2025/utils"
)

func main() {
	total := 0

	utils.ReadLines("day2/input", func(line string) {
		for r := range strings.SplitSeq(line, ",") {
			nums := strings.Split(r, "-")

			start, _ := strconv.Atoi(nums[0])
			end, _ := strconv.Atoi(nums[1])

			for i := start; i <= end; i++ {
				str := fmt.Sprintf("%d", i)

				if len(str)%2 != 0 {
					continue
				}

				chars := strings.Split(str, "")
				valid := false
				for j := range len(str) / 2 {
					if chars[j] != chars[len(str)/2+j] {
						valid = true
						break
					}
				}

				if valid {
					continue
				}

				println(str)
				total += i
			}
		}
	})

	println(total)
}
