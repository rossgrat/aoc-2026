package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const commandDepth = 3

func main() {
	fileBytes, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	cleanedFile := strings.TrimSpace(string(fileBytes))
	commands := strings.Split(cleanedFile, " ")

	fmt.Println("Sum:", findSum(commands))
}

func findSum(commands []string) int {
	// Map each input command index to a function
	commandToOp := mapCommandStrsToOps(commands)

	// Generate all permutations of N = input.txt commands, K=3
	numCommands := len(commands)
	commandPerms := generatePermutationsWithRepetition(numCommands, commandDepth)

	// For each permutation, run the commands on display value
	seen := make(map[int]struct{})
	for _, perm := range commandPerms {
		displayVal := 0
		for _, command := range perm {
			displayVal = commandToOp[command](displayVal)

			//Save the display value, determining if it has been seen before or not
			if _, ok := seen[displayVal]; !ok {
				seen[displayVal] = struct{}{}
			}
		}
	}

	// Sum final non-duplicated values
	sum := 0
	for displayVal := range seen {
		sum += displayVal
	}
	return sum
}

// N permute K with repetitions (N choose K is for combinations)
func generatePermutationsWithRepetition(n, k int) [][]int {
	if k == 0 {
		return [][]int{{}}
	}

	smallerPerms := generatePermutationsWithRepetition(n, k-1)

	newPerms := [][]int{}
	for i := range n {
		for _, smallerPerm := range smallerPerms {
			newPerm := append([]int{i}, smallerPerm...)
			newPerms = append(newPerms, newPerm)
		}
	}

	return newPerms
}

func mapCommandStrsToOps(commands []string) map[int]Op {
	commandsToOp := make(map[int]Op)

	for i, command := range commands {
		op := parseOp(command)
		commandsToOp[i] = op
	}

	return commandsToOp
}

func parseOp(command string) Op {
	command = strings.Trim(command, "[]")

	switch {
	case strings.Contains(command, "bksp"):
		return backspace()

	case strings.Contains(command, "oct"):
		return oct()

	case strings.HasPrefix(command, "*"):
		valStr, _ := strings.CutPrefix(command, "*")
		val, _ := strconv.Atoi(valStr)
		return multiplyBy(val)

	case strings.HasPrefix(command, "/"):
		valStr, _ := strings.CutPrefix(command, "/")
		val, _ := strconv.Atoi(valStr)
		return divideBy(val)

	case strings.Contains(command, "->"):
		fromStr, toStr, _ := strings.Cut(command, "->")
		from, _ := strconv.Atoi(fromStr)
		to, _ := strconv.Atoi(toStr)
		return replace(from, to)

	default:
		val, _ := strconv.Atoi(command)
		return appendWith(val)
	}
}

// Attempt to do all ops without converting to string
type Op func(display int) int

func appendWith(val int) Op {
	return func(display int) int {
		display *= 10
		display += val
		return display
	}
}
func multiplyBy(factor int) Op {
	return func(display int) int {
		return display * factor
	}
}
func divideBy(divisor int) Op {
	return func(display int) int {
		return display / divisor
	}
}
func replace(from, to int) Op {
	return func(display int) int {
		new := 0
		place := 1
		for {
			rightmost := display % 10
			if rightmost != from {
				new += (rightmost * place)
			} else {
				new += (to * place)
			}
			place *= 10
			display /= 10

			if display == 0 {
				break
			}
		}
		return new
	}
}
func oct() Op {
	return func(display int) int {
		new := 0
		place := 1
		for display > 0 {
			rightmost := display % 8
			new += rightmost * place
			place *= 10
			display /= 8
		}
		return new
	}
}
func backspace() Op {
	return func(display int) int {
		sub := display % 10
		display -= sub
		display /= 10

		return display
	}
}
