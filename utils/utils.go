package utils

import (
	"os"
	"strconv"
	"strings"
)

// checks if an error occured
func CheckError(err error) {
	if err != nil {
		panic(err)
	}
}

// reads a file by path and return it as a string
func ReadFileAsString(path string) string {
	data, err := os.ReadFile(path)
	CheckError(err)
	return string(data)
}

// split a given input file at line break
func SplitDataInLines(data string) []string {
	lines := strings.Split(data, "\n")
	return lines[:len(lines)-1]
}

func SplitStringAt(str string, split string) []string {
	return strings.Split(str, split)
}

func ConvertToInteger(str string) int {
	convertedInt, err := strconv.Atoi(str)
	CheckError(err)
	return convertedInt
}
