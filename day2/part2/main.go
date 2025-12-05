package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/etam-pro/advent_of_code_2025/utils"
)

func isValid(num int) bool {
	str := fmt.Sprintf("%d", num)

	for ts := 1; ts <= len(str)/2; ts++ {
		if len(str)%ts != 0 {
			continue
		}

		if isRepeated(str, ts) {
			return false
		}

	}

	return true
}

func isRepeated(str string, size int) bool {
	chars := strings.Split(str, "")

	for i := 0; i < size; i++ {
		for j := i + size; j < len(chars); j += size {
			if chars[i] != chars[j] {
				return false
			}
		}
	}

	return true
}

func main() {
	total := 0

	utils.ReadLines("day2/input", func(line string) {
		for r := range strings.SplitSeq(line, ",") {
			nums := strings.Split(r, "-")

			start, _ := strconv.Atoi(nums[0])
			end, _ := strconv.Atoi(nums[1])

			for i := start; i <= end; i++ {
				valid := isValid(i)

				if valid {
					continue
				}

				println(i)
				total += i
			}
		}
	})

	println(total)
}
