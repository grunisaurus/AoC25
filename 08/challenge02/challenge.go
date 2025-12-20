package main

import (
	"AoC25/utils"
	"fmt"
	"math"
	"sort"
	"strings"
)

var empty struct{}

type Vec3 struct {
	x, y, z int
}

type Distance struct {
	firstVec3, secondVec3 *Vec3
	distance              float64
}

func (current *Vec3) EuclideanDistance(compareTo *Vec3) float64 {
	if current == compareTo {
		return math.MaxInt
	}
	actualCurrent, actualCompareTo := *current, *compareTo
	distanceX := actualCurrent.x - actualCompareTo.x
	distanceY := actualCurrent.y - actualCompareTo.y
	distanceZ := actualCurrent.z - actualCompareTo.z
	return math.Sqrt(float64((distanceX * distanceX) + (distanceY * distanceY) + (distanceZ * distanceZ)))
}

func MakeCircuits(distances []*Distance, lenVecs int) int {
	circuits := make([]map[*Vec3]struct{}, 0)
	var found bool
	for _, distance := range distances {
		actualDistance := *distance
		found = false
		indices := make([]int, 0)
		for index, circuit := range circuits {
			if _, ok := circuit[actualDistance.firstVec3]; ok {
				circuit[actualDistance.secondVec3] = empty
				found = true
				indices = append(indices, index)
				continue
			} else if _, ok := circuit[actualDistance.secondVec3]; ok {
				circuit[actualDistance.firstVec3] = empty
				found = true
				indices = append(indices, index)
			}
		}
		if !found {
			newCircuit := make(map[*Vec3]struct{})
			newCircuit[actualDistance.secondVec3] = empty
			newCircuit[actualDistance.firstVec3] = empty
			circuits = append(circuits, newCircuit)
		} else if len(indices) > 1 {
			newCircuit := make(map[*Vec3]struct{})
			for _, index := range indices {
				for vecPtr := range circuits[index] {
					newCircuit[vecPtr] = empty
				}
			}
			for i, index := range indices {
				index -= i
				circuits = append(circuits[:index], circuits[index+1:]...)
			}
			circuits = append(circuits, newCircuit)
		}
		for _, circuit := range circuits {
			if len(circuit) == lenVecs {
				return actualDistance.secondVec3.x * actualDistance.firstVec3.x
			}
		}
	}
	return 0
}

func main() {
	input := utils.ReadFileAsString("../challenge.txt")

	lines := utils.SplitDataInLines(input)

	vectorCount := len(lines)

	vectors := make([]*Vec3, vectorCount)

	for index, line := range lines {
		coordinates := strings.Split(line, ",")
		x, y, z := utils.ConvertToInteger(coordinates[0]), utils.ConvertToInteger(coordinates[1]), utils.ConvertToInteger(coordinates[2])
		vector := Vec3{x, y, z}
		vectors[index] = &vector
	}

	distancesCount := int((float64(vectorCount-1) / 2) * float64(vectorCount))

	distances := make([]*Distance, distancesCount)

	counter := 0

	for index, vector := range vectors {
		for i := index + 1; i < vectorCount; i++ {
			distance := vector.EuclideanDistance(vectors[i])
			distances[counter] = &Distance{firstVec3: vector, secondVec3: vectors[i], distance: distance}
			counter++
		}
	}

	sort.Slice(distances, func(i, j int) bool {
		firstDistance, secondDistance := *distances[i], *distances[j]
		first, sec := firstDistance.distance, secondDistance.distance
		return first <= sec
	})

	distance := MakeCircuits(distances, vectorCount)

	fmt.Println(distance)
}
