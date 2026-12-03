package parser

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"
)

// erreurs de lecture
var (
	ErrNotInt    = errors.New("un argument est pas un entier")
	ErrDuplicate = errors.New("il y a un doublon")
)

// Parse transforme les arguments en nombres
func Parse(args []string) ([]int, error) {
	words := strings.Fields(strings.Join(args, " "))
	nums := make([]int, 0, len(words))
	seen := make(map[int]bool)

	for _, w := range words {
		n, err := strconv.Atoi(w)
		if err != nil {
			return nil, ErrNotInt
		}
		if seen[n] {
			return nil, ErrDuplicate
		}
		seen[n] = true
		nums = append(nums, n)
	}
	return nums, nil
}

// ReadInstructions lit une instruction par ligne
func ReadInstructions(r io.Reader) ([]string, error) {
	var ops []string
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line := scanner.Text()
		// on saute les lignes vides
		if line == "" {
			continue
		}
		ops = append(ops, line)
	}
	return ops, scanner.Err()
}
