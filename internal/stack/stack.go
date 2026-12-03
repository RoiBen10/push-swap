package stack

// Stacks garde les piles a et b
// la case 0 est le haut
type Stacks struct {
	A []int
	B []int
}

// New met les nombres dans a
func New(nums []int) *Stacks {
	a := make([]int, len(nums))
	copy(a, nums)
	return &Stacks{A: a, B: []int{}}
}

// Clone copie les deux piles
func (s *Stacks) Clone() *Stacks {
	return &Stacks{
		A: append([]int{}, s.A...),
		B: append([]int{}, s.B...),
	}
}

// IsSorted dit si a est triee et b vide
func (s *Stacks) IsSorted() bool {
	if len(s.B) != 0 {
		return false
	}
	for i := 1; i < len(s.A); i++ {
		if s.A[i-1] > s.A[i] {
			return false
		}
	}
	return true
}
