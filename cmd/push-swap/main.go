package main

import (
	"fmt"
	"os"

	"push-swap/pushswap"
)

func main() {
	nums, ok := pushswap.ParseArgs(os.Args[1:])
	if !ok {
		fmt.Fprintln(os.Stderr, "Error")
		os.Exit(1)
	}

	// sans argument la boucle fait rien
	for _, op := range pushswap.Sort(nums) {
		fmt.Println(op)
	}
}
