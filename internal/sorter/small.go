package sorter

import (
	"fmt"

	"push-swap/internal/stack"
)

// un etat des piles avec le chemin pour y arriver
type node struct {
	s    *stack.Stacks
	path []string
}

// sortSmall teste toutes les instructions niveau par niveau
// le premier chemin qui trie est forcement le plus court
func sortSmall(start *stack.Stacks) []string {
	seen := map[string]bool{key(start): true}
	queue := []node{{s: start}}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for _, op := range stack.Ops {
			next := cur.s.Clone()
			// op vient de la liste du sujet donc elle est forcement valide
			_ = next.Apply(op)

			k := key(next)
			if seen[k] {
				continue
			}
			seen[k] = true

			// on copie le chemin pour pas melanger les branches
			path := append(append([]string{}, cur.path...), op)
			if next.IsSorted() {
				return path
			}
			queue = append(queue, node{s: next, path: path})
		}
	}
	return nil
}

// key transforme les piles en texte pour savoir si on a deja vu cet etat
func key(s *stack.Stacks) string {
	return fmt.Sprint(s.A, s.B)
}
