package main

import (
	"AoC25/utils"
	"fmt"
	"strconv"
	"strings"
)

func turnInputAroud(input []string) string {
	if len(input) == 0 {
		return ""
	}
	lengthLine, lineCount := len(input[0]), len(input)

	returnArray := make([]string, lengthLine)
	for i := 0; i < lengthLine; i++ {
		line := make([]rune, lineCount)
		for j := 0; j < lineCount; j++ {
			line[j] = rune(input[j][i])
		}
		returnArray[i] = strings.Join(strings.Fields(string(line)), "")
	}
	return strings.Join(returnArray, "\n")
}

func main () {
	input := utils.ReadFileAsString("../challenge.txt")

	lines := utils.SplitDataInLines(input)

	length := len(lines)

	numbersWithSpaces, operations := lines[:length - 1], strings.Fields(lines[length - 1])

	turnedNumbers := utils.SplitStringAt(turnInputAroud(numbersWithSpaces), "\n\n")

	result := 0

	for index, operation := range operations {
		operationResult := 0
		if operation == "*" {
			operationResult = 1
		}
		fmt.Println(operation)
		fmt.Println(turnedNumbers[index])
		numbersForCurrentOperation := strings.Split(turnedNumbers[index], "\n")
		fmt.Println(numbersForCurrentOperation)
		for y := 0; y < len(numbersForCurrentOperation); y++ {
			currentNumber, _ := strconv.Atoi(numbersForCurrentOperation[y])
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
