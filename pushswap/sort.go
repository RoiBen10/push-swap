package pushswap

import "sort"

// Sort renvoie les instructions pour trier nums
func Sort(nums []int) []string {
	s := NewStacks(nums)
	if s.IsSorted() {
		return nil
	}

	if len(s.A) == 2 {
		s.Do("sa")
	} else if len(s.A) == 3 {
		sortThree(s)
	} else if len(s.A) <= 6 {
		sortSmall(s)
	} else {
		sortBig(s)
	}
	return s.Ops
}

// sortThree met le plus grand en bas puis swap si besoin
func sortThree(s *Stacks) {
	a := s.A
	if a[0] > a[1] && a[0] > a[2] {
		s.Do("ra")
	} else if a[1] > a[0] && a[1] > a[2] {
		s.Do("rra")
	}
	if s.A[0] > s.A[1] {
		s.Do("sa")
	}
}

// sortSmall pousse le plus petit dans b tant que a a plus de 3 nombres
// puis trie les 3 et ramene tout
func sortSmall(s *Stacks) {
	for len(s.A) > 3 {
		minToTop(s)
		s.Do("pb")
	}
	sortThree(s)
	for len(s.B) > 0 {
		s.Do("pa")
	}
}

// sortBig vide a dans b sauf 3 nombres
// puis remet a chaque fois le nombre de b le moins cher a placer
func sortBig(s *Stacks) {
	mid := middle(s.A)
	for len(s.A) > 3 {
		s.Do("pb")
		// les petits vont en bas de b
		if s.B[0] < mid {
			s.Do("rb")
		}
	}
	sortThree(s)

	for len(s.B) > 0 {
		best := 0
		for i := range s.B {
			if cost(s, i) < cost(s, best) {
				best = i
			}
		}
		place(s, best)
	}
	minToTop(s)
}

// cost compte les coups pour placer la case i de b
// si a et b tournent dans le meme sens rr ou rrr fait les deux
func cost(s *Stacks, i int) int {
	na, upA := moves(target(s.A, s.B[i]), len(s.A))
	nb, upB := moves(i, len(s.B))
	if upA == upB {
		return max(na, nb)
	}
	return na + nb
}

// place monte la case i de b et sa place dans a puis fait pa
func place(s *Stacks, i int) {
	na, upA := moves(target(s.A, s.B[i]), len(s.A))
	nb, upB := moves(i, len(s.B))

	// meme sens donc on tourne les deux en un coup
	for upA == upB && na > 0 && nb > 0 {
		if upA {
			s.Do("rr")
		} else {
			s.Do("rrr")
		}
		na--
		nb--
	}
	turn(s, na, upA, "ra", "rra")
	turn(s, nb, upB, "rb", "rrb")
	s.Do("pa")
}

// target donne ou poser v dans a
// au dessus du plus petit nombre plus grand que v
// sinon au dessus du minimum
func target(a []int, v int) int {
	best := -1
	for i, x := range a {
		if x > v && (best == -1 || x < a[best]) {
			best = i
		}
	}
	if best == -1 {
		return minIndex(a)
	}
	return best
}

// moves dit combien de rotations pour monter la case i
// et si on tourne vers le haut ou vers le bas
func moves(i, size int) (int, bool) {
	if i <= size/2 {
		return i, true
	}
	return size - i, false
}

// turn fait n rotations dans le sens choisi
func turn(s *Stacks, n int, up bool, upOp, downOp string) {
	for k := 0; k < n; k++ {
		if up {
			s.Do(upOp)
		} else {
			s.Do(downOp)
		}
	}
}

// minToTop monte le plus petit de a en haut
func minToTop(s *Stacks) {
	n, up := moves(minIndex(s.A), len(s.A))
	turn(s, n, up, "ra", "rra")
}

// minIndex donne la position du plus petit
func minIndex(a []int) int {
	idx := 0
	for i := range a {
		if a[i] < a[idx] {
			idx = i
		}
	}
	return idx
}

// middle donne la valeur du milieu une fois trie
func middle(a []int) int {
	c := append([]int{}, a...)
	sort.Ints(c)
	return c[len(c)/2]
}
