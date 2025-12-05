package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"advent-of-code-2025/days"
)

func main() {
	for _, name := range days.Registered() {
		strName := strconv.Itoa(name)
		inputPath := filepath.Join("days", strName, "input.txt")
		data, err := os.ReadFile(inputPath)
		if err != nil {
			fmt.Printf("%s: error reading input: %v\n", strName, err)
			continue
		}
		factory, ok := days.GetFactory(name)
		if !ok {
			fmt.Printf("%s: no factory registered\n", strName)
			continue
		}
		solver := factory()
		result := solver.Solve(string(data))
		fmt.Printf("%s: %s\n", strName, result)
	}
}
