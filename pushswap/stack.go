package pushswap

// Stacks garde les piles a et b
// la case 0 est le haut
// Ops garde les coups joues
type Stacks struct {
	A   []int
	B   []int
	Ops []string
}

// NewStacks met les nombres dans a
func NewStacks(nums []int) *Stacks {
	a := make([]int, len(nums))
	copy(a, nums)
	return &Stacks{A: a}
}

// Do joue une instruction et la note
// renvoie false si elle existe pas
func (s *Stacks) Do(op string) bool {
	switch op {
	case "sa":
		swap(s.A)
	case "sb":
		swap(s.B)
	case "ss":
		swap(s.A)
		swap(s.B)
	case "pa":
		if len(s.B) > 0 {
			s.A = append([]int{s.B[0]}, s.A...)
			s.B = s.B[1:]
		}
	case "pb":
		if len(s.A) > 0 {
			s.B = append([]int{s.A[0]}, s.B...)
			s.A = s.A[1:]
		}
	case "ra":
		rotate(s.A)
	case "rb":
		rotate(s.B)
	case "rr":
		rotate(s.A)
		rotate(s.B)
	case "rra":
		reverseRotate(s.A)
	case "rrb":
		reverseRotate(s.B)
	case "rrr":
		reverseRotate(s.A)
		reverseRotate(s.B)
	default:
		return false
	}
	s.Ops = append(s.Ops, op)
	return true
}

// IsSorted dit si a est triee et b vide
func (s *Stacks) IsSorted() bool {
	if len(s.B) > 0 {
		return false
	}
	for i := 1; i < len(s.A); i++ {
		if s.A[i-1] > s.A[i] {
			return false
		}
	}
	return true
}

// swap echange les deux premiers
func swap(p []int) {
	if len(p) > 1 {
		p[0], p[1] = p[1], p[0]
	}
}

// rotate envoie le premier en bas
func rotate(p []int) {
	if len(p) > 1 {
		first := p[0]
		copy(p, p[1:])
		p[len(p)-1] = first
	}
}

// reverseRotate remonte le dernier en haut
func reverseRotate(p []int) {
	if len(p) > 1 {
		last := p[len(p)-1]
		copy(p[1:], p[:len(p)-1])
		p[0] = last
	}
}
