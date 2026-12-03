package sorter

import "push-swap/internal/stack"

// run garde les piles et toutes les instructions faites
type run struct {
	s   *stack.Stacks
	ops []string
}

// do fait une instruction plusieurs fois et la note
func (r *run) do(op string, times int) {
	for i := 0; i < times; i++ {
		_ = r.s.Apply(op)
		r.ops = append(r.ops, op)
	}
}

// move dit combien de rotations il faut sur chaque pile
type move struct {
	ra, rb, rra, rrb int
}

// cost compte les coups en sachant que rr et rrr bougent les deux piles
func (m move) cost() int {
	return max(m.ra, m.rb) + max(m.rra, m.rrb)
}

// sortBig trie une grande liste en trois etapes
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

// pushToB envoie tout dans b sauf trois nombres
// les petits vont en bas de b et les grands restent en haut
func (r *run) pushToB() {
	half := len(r.s.A) / 2
	for len(r.s.A) > 3 {
		r.do("pb", 1)
		if r.s.B[0] < half {
			r.do("rb", 1)
		}
	}
}

// fixThree range les trois nombres de a en cercle
// si ils sont pas dans le bon ordre un sa suffit
func (r *run) fixThree() {
	if !inCircleOrder(r.s.A) {
		r.do("sa", 1)
	}
}

// cheapest cherche le nombre de b qui coute le moins a remettre dans a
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

// bestMove choisit la facon la moins chere de mettre
// la case i de b et la case j de a en haut en meme temps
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

// apply fait les rotations en mettant rr et rrr quand on peut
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

// minToTop tourne a dans le sens le plus court pour mettre le plus petit en haut
func (r *run) minToTop() {
	i := minIndex(r.s.A)
	if i <= len(r.s.A)/2 {
		r.do("ra", i)
	} else {
		r.do("rra", len(r.s.A)-i)
	}
}

// targetIndex trouve ou poser v dans a
// on le met au dessus du plus petit nombre plus grand que lui
// si v est le plus grand on le pose au dessus du minimum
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

// minIndex donne la position du plus petit nombre
func minIndex(a []int) int {
	idx := 0
	for i, x := range a {
		if x < a[idx] {
			idx = i
		}
	}
	return idx
}

// inCircleOrder dit si la pile est triee quand on la lit en boucle
// par exemple 2 3 1 est bon car il suffit de tourner
func inCircleOrder(a []int) bool {
	drops := 0
	for i := range a {
		if a[i] > a[(i+1)%len(a)] {
			drops++
		}
	}
	return drops <= 1
}
