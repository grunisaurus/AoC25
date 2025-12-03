package main

import (
	"AoC25/utils"
	"fmt"
	"strconv"
)

func getBiggestNumInSubstring (sub string) (rune, int) {
	biggest := rune(sub[0])
	idx := 0
	for index, num := range sub {
		if num == '9' {
			return num, index
		} else if num > biggest {
			biggest, idx = num, index
		}
	}
	return biggest, idx
}



func getMaxNum (line string) int {
	beginIdx, endIdx := 0, 0
	res := ""
	for i := 11; i >= 0; i-- {
		endIdx = len(line) - i
		sub := line[beginIdx:endIdx]
		biggestNum, subIdx := getBiggestNumInSubstring(sub)
		beginIdx += subIdx + 1
		res += string(biggestNum)
	}
	intRes, _ := strconv.Atoi(res)
	return intRes
}



func main () {

	input := utils.ReadFileAsString("../challenge.txt")

	//input := utils.ReadFileAsString("../test.txt")

	lines := utils.SplitDataInLines(input)

	counter := 0

	for _, line := range lines {
		lineRes := getMaxNum(line)
		counter += lineRes
		fmt.Println(line, lineRes)
	}
	fmt.Println(counter)
}
