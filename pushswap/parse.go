package pushswap

import (
	"strconv"
	"strings"
)

// ParseArgs transforme les arguments en nombres
// renvoie false si un mot est pas un entier ou si il y a un doublon
func ParseArgs(args []string) ([]int, bool) {
	var nums []int
	seen := map[int]bool{}

	for _, word := range strings.Fields(strings.Join(args, " ")) {
		n, err := strconv.Atoi(word)
		if err != nil || seen[n] {
			return nil, false
		}
		seen[n] = true
		nums = append(nums, n)
	}
	return nums, true
}
