package main

import (
	"AoC25/utils"
	"fmt"
	"strconv"
	"strings"
)

func main () {
	input := utils.ReadFileAsString("../challenge.txt")

	lines := utils.SplitDataInLines(input)

	length := len(lines)

	numbersWithSpaces, operations := lines[:length - 1], strings.Fields(lines[length - 1])

	numbers := make([][]string, len(numbersWithSpaces))

	for index, lineOfNumbers := range numbersWithSpaces {
		numbers[index] = strings.Fields(lineOfNumbers)
	}

	result := 0

	for index, operation := range operations {
		operationResult := 0
		if operation == "*" {
			operationResult = 1
		}
		for y := 0; y < len(numbers); y++ {
			currentNumber, _ := strconv.Atoi(numbers[y][index])
			if operation == "+" {
				operationResult += currentNumber
			} else if operation == "*" {
				operationResult *= currentNumber

		}
		}
		result += operationResult
	}

	fmt.Println(result)
}
