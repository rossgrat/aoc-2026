package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type NumFreq struct {
	Num  int
	Freq int
}

func main() {
	inputBytes, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	inputs := string(inputBytes)
	vals := strings.Fields(inputs)

	freq := make(map[int]int)
	for _, v := range vals {
		i, _ := strconv.Atoi(v)
		freq[i]++
	}

	numFreqs := []NumFreq{}
	for k, v := range freq {
		numFreqs = append(numFreqs, NumFreq{Num: k, Freq: v})
	}

	slices.SortFunc(numFreqs, func(a NumFreq, b NumFreq) int {
		return cmp.Compare(a.Freq, b.Freq)
	})

	fmt.Println(numFreqs)

	const top = 3
	mult := 1
	for i := range top {
		mult = mult * numFreqs[i].Num
	}

	fmt.Println(mult)
}
