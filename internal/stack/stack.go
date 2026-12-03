package stack

// Stacks contient les deux piles a et b
// la case 0 de chaque slice est le haut de la pile
type Stacks struct {
	A []int
	B []int
}

// New cree les piles avec les nombres dans a et b vide
func New(nums []int) *Stacks {
	a := make([]int, len(nums))
	copy(a, nums)
	return &Stacks{A: a, B: []int{}}
}

// Clone fait une vraie copie des deux piles
func (s *Stacks) Clone() *Stacks {
	return &Stacks{
		A: append([]int{}, s.A...),
		B: append([]int{}, s.B...),
	}
}

// IsSorted dit si a est rangee du plus petit au plus grand et b vide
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
