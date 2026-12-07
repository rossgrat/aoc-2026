package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: ./main <input.txt>")
		return
	}

	inputBytes, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	lines := strings.Split(string(inputBytes), "\n")

	bigLine := strings.Join(lines, "")

	instructions := findFewestInstructions([]string{bigLine})
	fmt.Println(instructions)

}

func findFewestInstructions(lines []string) int {
	instructions := 0

	// Iterate over each line
	for _, line := range lines {

		// For smallest size to length of line
		for s := 1; s <= len(line); s++ {

			// Store the first non-question mark rune at the modulo index
			stored := make(map[int]rune)

			// For every character on a line
			pass := true
			for it, c := range line {
				if c == '?' {
					continue
				}

				index := it % s
				val, ok := stored[index]
				if ok {
					if c != val {
						pass = false
						break // Fail
					}
				} else {
					stored[index] = c
				}
			}
			if pass {
				instructions = instructions + s
				fmt.Println(line, s, printBarcode(stored, s))
				break
			}
		}

	}
	return instructions
}

func printBarcode(input map[int]rune, s int) string {
	str := ""
	for i := range s {
		val, ok := input[i]
		if !ok {
			str = fmt.Sprintf("%s?", str)
			continue
		}
		str = fmt.Sprintf("%s%c", str, val)
	}
	return str
}
