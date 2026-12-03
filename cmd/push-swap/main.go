package main

import (
	"os"

	"push-swap/internal/display"
	"push-swap/internal/parser"
	"push-swap/internal/sorter"
)

func main() {
	nums, err := parser.Parse(os.Args[1:])
	if err != nil {
		display.Error()
	}

	// sans argument la liste est vide donc on affiche rien
	display.Instructions(sorter.Sort(nums))
}
