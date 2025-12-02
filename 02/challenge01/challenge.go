package main

import (
	"AoC25/utils"
	"fmt"
	"strconv"
	"strings"
)

func main() {
	input := utils.ReadFileAsString("../challenge.txt")

	lines := utils.SplitStringAt(input, ",")

	invalidIdCounter := 0

	for _, line := range lines {
		//somehow there was a linebreak :D
		line = strings.Trim(line, "\n")
		numbers := utils.SplitStringAt(line, "-")
		firstNum, _ := strconv.Atoi(numbers[0])
		endNum, _ := strconv.Atoi(numbers[1])
		for i := firstNum; i <= endNum; i++ {
			toStr := strconv.Itoa(i)
			length := len(toStr)
			half := length / 2
			if length%2 == 0 {
				if toStr[:half] == toStr[half:] {
					invalidIdCounter += i
				}
			}
		}
	}

	fmt.Println(invalidIdCounter)
}
