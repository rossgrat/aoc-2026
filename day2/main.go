package main

import (
	"errors"
	"fmt"
	"os"
)

const (
	RedChar    = 'r'
	OrangeChar = 'o'
	YellowChar = 'y'
	GreenChar  = 'g'
	BlueChar   = 'b'
	VioletChar = 'v'
)

const (
	Red = iota
	Orange
	Yellow
	Green
	Blue
	Violet
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: ./program <input file>")
		return
	}

	inputBytes, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	// input := string(inputBytes)
	input := optimizeDistance(string(inputBytes))

	distance := calcDistance(input)
	fmt.Println(distance)
}

func optimizeDistance(input string) string {
	sortedInstructions := make(map[rune]int)
	for _, instruction := range input {
		sortedInstructions[instruction]++
	}

	newInstructionString := ""
	lastVal := 0
	for range len(input) {
		for i := range 6 {
			farthestVal := (lastVal + (6 - i)) % 6
			farthestInstruction, _ := valToInstruction(farthestVal)
			if left, ok := sortedInstructions[farthestInstruction]; ok && left > 0 {
				newInstructionString += string(farthestInstruction)
				sortedInstructions[farthestInstruction]--
				lastVal = farthestVal
				break
			}
		}
	}
	return newInstructionString
}

func calcDistance(input string) int {
	currentLocation := Red
	nextLocation := -1
	distance := 0
	for _, instruction := range input {

		nextLocation, _ = instructionToVal(instruction)
		distance += calcPointDistance(currentLocation, nextLocation)

		currentLocation = nextLocation
	}
	return distance
}

func instructionToVal(instruction rune) (int, error) {
	switch instruction {
	case RedChar:
		return Red, nil
	case OrangeChar:
		return Orange, nil
	case YellowChar:
		return Yellow, nil
	case GreenChar:
		return Green, nil
	case BlueChar:
		return Blue, nil
	case VioletChar:
		return Violet, nil
	default:
		fmt.Println("unrecognized instruction")
		return -1, errors.New("unrecognized instruction")
	}
}

func valToInstruction(val int) (rune, error) {
	switch val {
	case Red:
		return RedChar, nil
	case Orange:
		return OrangeChar, nil
	case Yellow:
		return YellowChar, nil
	case Green:
		return GreenChar, nil
	case Blue:
		return BlueChar, nil
	case Violet:
		return VioletChar, nil
	default:
		fmt.Println("unrecognized value")
		return 'x', errors.New("unrecognized value")
	}
}

func calcPointDistance(currentLocation, nextLocation int) int {
	if currentLocation == nextLocation {
		return 6
	}
	return (nextLocation + (6 - currentLocation)) % 6
}
