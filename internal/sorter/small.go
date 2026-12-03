package sorter

import (
	"fmt"

	"push-swap/internal/stack"
)

// un etat et le chemin pour y arriver
type node struct {
	s    *stack.Stacks
	path []string
}

// sortSmall fait un bfs
// le premier chemin qui trie est le plus court
func sortSmall(start *stack.Stacks) []string {
	seen := map[string]bool{key(start): true}
	queue := []node{{s: start}}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for _, op := range stack.Ops {
			next := cur.s.Clone()
			// op est forcement valide ici
			_ = next.Apply(op)

			k := key(next)
			if seen[k] {
				continue
			}
			seen[k] = true

			// copie sinon les branches se melangent
			path := append(append([]string{}, cur.path...), op)
			if next.IsSorted() {
				return path
			}
			queue = append(queue, node{s: next, path: path})
		}
	}
	return nil
}

// key sert a reperer les etats deja vus
func key(s *stack.Stacks) string {
	return fmt.Sprint(s.A, s.B)
}
