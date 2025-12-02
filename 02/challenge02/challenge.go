package main

import (
	"AoC25/utils"
	"fmt"
	"strconv"
	"strings"
)

func main () {
	input := utils.ReadFileAsString("../challenge.txt")

	lines := utils.SplitStringAt(input, ",")

	fmt.Println(lines)


	invalidIdCounter := 0

	for _, line := range lines {
		line = strings.Trim(line, "\n")
		numbers := utils.SplitStringAt(line, "-")
		firstNum, _ := strconv.Atoi(numbers[0])
		endNum, _ := strconv.Atoi(numbers[1])
		for i := firstNum; i <=endNum; i++ {
			toStr := strconv.Itoa(i)
			length := len(toStr)
			for j := length / 2; j >= 1; j-- {
				if length % j == 0 {
					if strings.Repeat(toStr[:j], length/j) == toStr {
						invalidIdCounter += i
						break
					}
				}
			}
		}
	}

	fmt.Println(invalidIdCounter)
}
