package main

import (
	"bufio"
	"fmt"
	"os"

	"push-swap/pushswap"
)

func main() {
	nums, ok := pushswap.ParseArgs(os.Args[1:])
	if !ok {
		fail()
	}
	if len(nums) == 0 {
		return
	}

	// on lit tout avant de jouer
	var ops []string
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		// echo laisse souvent une ligne vide a la fin
		if scanner.Text() != "" {
			ops = append(ops, scanner.Text())
		}
	}

	s := pushswap.NewStacks(nums)
	for _, op := range ops {
		if !s.Do(op) {
			fail()
		}
	}

	if s.IsSorted() {
		fmt.Println("OK")
	} else {
		fmt.Println("KO")
	}
}

// fail affiche Error et quitte
func fail() {
	fmt.Fprintln(os.Stderr, "Error")
	os.Exit(1)
}
