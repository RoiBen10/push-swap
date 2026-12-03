package display

import (
	"fmt"
	"os"
	"strings"
)

// Error ecrit Error sur la sortie erreur et quitte le programme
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

// Result affiche OK si a est triee sinon KO
func Result(sorted bool) {
	if sorted {
		fmt.Println("OK")
		return
	}
	fmt.Println("KO")
}
