package main

import (
	"os"

	"push-swap/internal/checker"
	"push-swap/internal/display"
	"push-swap/internal/parser"
)

func main() {
	nums, err := parser.Parse(os.Args[1:])
	if err != nil {
		display.Error()
	}

	// pas de nombres donc on quitte sans rien afficher
	if len(nums) == 0 {
		return
	}

	ops, err := parser.ReadInstructions(os.Stdin)
	if err != nil {
		display.Error()
	}

	sorted, err := checker.Check(nums, ops)
	if err != nil {
		display.Error()
	}
	display.Result(sorted)
}
