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

	commands := strings.Split(string(fileBytes), " ")

	fmt.Println("Sum:", findSum(commands))
}

func findSum(commands []string) int {
	// Map each input command index to a function
	commandToOp := mapCommandStrsToOps(commands)

	// Generate all permutations of N = input.txt commands, K=3
	numCommands := len(commands)
	commandPerms := generatePermutations(numCommands, commandDepth)

	// For each permutation, run the commands on display value
	seen := make(map[int]struct{})
	for _, perm := range commandPerms {
		displayVal := 0
		for _, command := range perm {
			displayVal = commandToOp[command](displayVal)
		}

		// Save the final display value, determining if it has been seen before or not
		if _, ok := seen[displayVal]; !ok {
			seen[displayVal] = struct{}{}
		}
	}

	// Sum final non-duplicated values
	sum := 0
	for displayVal := range seen {
		sum += displayVal
	}
	return sum
}

func generatePermutations(n, k int) [][]Command {
	perms := [][]Command{}

	// TODO

	return perms
}

func mapCommandStrsToOps(commands []string) map[Command]Op {
	commandsToOp := make(map[Command]Op)

	for i, command := range commands {
		op := parseOp(command)
		commandsToOp[Command(i)] = op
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

type Command int

type Op func(display int) int

// Attempt to do all ops without converting to string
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

		return -1 // TODO
	}
}
func oct() Op {
	return func(display int) int {
		octalStr := strconv.FormatInt(int64(display), 8)
		decimal, _ := strconv.Atoi(octalStr)
		return decimal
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
