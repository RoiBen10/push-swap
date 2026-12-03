package sorter

import (
	"sort"

	"push-swap/internal/stack"
)

// au dessus de cette taille la recherche complete devient trop lente
const smallLimit = 7

// Sort renvoie la liste des instructions qui trie les nombres
func Sort(nums []int) []string {
	s := stack.New(ranks(nums))
	if s.IsSorted() {
		return nil
	}
	if len(nums) <= smallLimit {
		return sortSmall(s)
	}
	return sortBig(s)
}

// ranks remplace chaque nombre par sa place dans la liste triee
// par exemple 42 7 100 devient 1 0 2
func ranks(nums []int) []int {
	sorted := append([]int{}, nums...)
	sort.Ints(sorted)

	place := make(map[int]int, len(sorted))
	for i, v := range sorted {
		place[v] = i
	}

	out := make([]int, len(nums))
	for i, v := range nums {
		out[i] = place[v]
	}
	return out
}
