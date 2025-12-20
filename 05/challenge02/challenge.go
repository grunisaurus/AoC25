package main

import (
	"AoC25/utils"
	"fmt"
	"strconv"
	"strings"
	"slices"
	"maps"
)

func isNumInRange(numRange string, idRangeMap map[int]int) {
	splittedRange := strings.Split(numRange, "-")
	firstNum, _ := strconv.Atoi(splittedRange[0])
	endNum, _ := strconv.Atoi(splittedRange[1])
	broken := true
	for broken {
		broken = false
		for begin, end := range idRangeMap {
			if begin <= firstNum && end >= endNum {
				return
			} else if begin <= firstNum && end >= firstNum && end < endNum {
				firstNum = end + 1
				fmt.Println("set first num to", firstNum)
				broken = true
				break
			} else if begin > firstNum && begin <= endNum && end >= endNum {
				endNum = begin - 1
				fmt.Println("set end num to",endNum)
				broken = true
				break
			} else if begin > firstNum && end < endNum {
				delete(idRangeMap, begin)
				broken = true
				break
			}
		}
	}
	idRangeMap[firstNum] = endNum
}


func main() {
	//input := utils.ReadFileAsString("../test2.txt")

	input := utils.ReadFileAsString("../challenge2.txt")

	splittedContent := utils.SplitStringAt(input, "\n\n")

	validRanges, idRangeMap := utils.SplitDataInLines(splittedContent[0]), map[int]int{}
	counter := 0

	for _, numRange := range validRanges {
		isNumInRange(numRange, idRangeMap)
	}
	for key, value := range idRangeMap {
		counter += value - key + 1
	}
	theSortedSliceOfKeys := slices.Sorted(maps.Keys(idRangeMap))
	for _, key := range theSortedSliceOfKeys {
		fmt.Println(key, idRangeMap[key])
	}

	fmt.Println(counter)
	//fmt.Println(collectionOfIds)

}
