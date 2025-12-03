package main

import (
	"AoC25/utils"
	"fmt"
	"strconv"
)

func convToNum (first int, second int) int {
	s, _  := strconv.Atoi(fmt.Sprintf("%d%d", first, second))
	return s
}

func getMaxNum (line string) int {
	var first int = 0
	var second int = 0
	//largest, secondLargest := 0, 0
	res := 0
	for _, num := range line {
		current, _ := strconv.Atoi(string(num))
		firstRes, secondRes := convToNum(first, current), convToNum(second, current)
		if firstRes >= secondRes && firstRes > res {
			second = current
			res = firstRes
		} else if secondRes >= firstRes && secondRes > res {
			first = second
			second = current
			res = secondRes
		}
	}
		return res
}

func main () {

	input := utils.ReadFileAsString("../challenge.txt")

	lines := utils.SplitDataInLines(input)

	counter := 0

	for _, line := range lines {
		lineRes := getMaxNum(line)
		counter += lineRes
		fmt.Println(line, lineRes)
	}
	fmt.Println(counter)
}
