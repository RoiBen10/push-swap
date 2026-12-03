package sorter

import "push-swap/internal/stack"

// run garde les piles et les coups joues
type run struct {
	s   *stack.Stacks
	ops []string
}

// do joue op plusieurs fois et la note
func (r *run) do(op string, times int) {
	for i := 0; i < times; i++ {
		_ = r.s.Apply(op)
		r.ops = append(r.ops, op)
	}
}

// move compte les rotations a faire
type move struct {
	ra, rb, rra, rrb int
}

// cost compte rr et rrr comme un seul coup
func (m move) cost() int {
	return max(m.ra, m.rb) + max(m.rra, m.rrb)
}

// sortBig pour plus de 7 nombres
func sortBig(s *stack.Stacks) []string {
	r := &run{s: s}
	r.pushToB()
	r.fixThree()
	for len(r.s.B) > 0 {
		r.apply(r.cheapest())
		r.do("pa", 1)
	}
	r.minToTop()
	return r.ops
}

// pushToB vide a sauf 3 nombres
// les petits vont en bas de b
func (r *run) pushToB() {
	half := len(r.s.A) / 2
	for len(r.s.A) > 3 {
		r.do("pb", 1)
		if r.s.B[0] < half {
			r.do("rb", 1)
		}
	}
}

// fixThree range les 3 nombres de a
// un sa suffit toujours
func (r *run) fixThree() {
	if !inCircleOrder(r.s.A) {
		r.do("sa", 1)
	}
}

// cheapest trouve le nombre de b le moins cher a placer
func (r *run) cheapest() move {
	var best move
	bestCost := -1
	for i, v := range r.s.B {
		j := targetIndex(r.s.A, v)
		m := bestMove(i, j, len(r.s.A), len(r.s.B))
		if bestCost == -1 || m.cost() < bestCost {
			best = m
			bestCost = m.cost()
		}
	}
	return best
}

// bestMove teste les 4 sens de rotation et garde le moins cher
func bestMove(i, j, lenA, lenB int) move {
	options := []move{
		{ra: j, rb: i},
		{rra: lenA - j, rrb: lenB - i},
		{ra: j, rrb: lenB - i},
		{rra: lenA - j, rb: i},
	}
	best := options[0]
	for _, m := range options[1:] {
		if m.cost() < best.cost() {
			best = m
		}
	}
	return best
}

// apply fait les rotations avec rr et rrr si possible
func (r *run) apply(m move) {
	both := min(m.ra, m.rb)
	r.do("rr", both)
	r.do("ra", m.ra-both)
	r.do("rb", m.rb-both)

	both = min(m.rra, m.rrb)
	r.do("rrr", both)
	r.do("rra", m.rra-both)
	r.do("rrb", m.rrb-both)
}

// minToTop remet le minimum en haut par le plus court
func (r *run) minToTop() {
	i := minIndex(r.s.A)
	if i <= len(r.s.A)/2 {
		r.do("ra", i)
	} else {
		r.do("rra", len(r.s.A)-i)
	}
}

// targetIndex donne ou poser v dans a
// au dessus du plus petit nombre plus grand que v
// sinon au dessus du minimum
func targetIndex(a []int, v int) int {
	best := -1
	for j, x := range a {
		if x > v && (best == -1 || x < a[best]) {
			best = j
		}
	}
	if best == -1 {
		return minIndex(a)
	}
	return best
}

// minIndex position du minimum
func minIndex(a []int) int {
	idx := 0
	for i, x := range a {
		if x < a[idx] {
			idx = i
		}
	}
	return idx
}

// inCircleOrder dit si a est triee en boucle
// 2 3 1 est bon il suffit de tourner
func inCircleOrder(a []int) bool {
	drops := 0
	for i := range a {
		if a[i] > a[(i+1)%len(a)] {
			drops++
		}
	}
	return drops <= 1
}
