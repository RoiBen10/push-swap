package display

import (
	"fmt"
	"os"
	"strings"
)

// Error affiche Error sur stderr et quitte
func Error() {
	fmt.Fprintln(os.Stderr, "Error")
	os.Exit(1)
}

// Instructions affiche une instruction par ligne
func Instructions(ops []string) {
	if len(ops) == 0 {
		return
	}
	fmt.Println(strings.Join(ops, "\n"))
}

// Result affiche OK ou KO
func Result(sorted bool) {
	if sorted {
		fmt.Println("OK")
		return
	}
	fmt.Println("KO")
}
