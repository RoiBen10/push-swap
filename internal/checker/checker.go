package checker

import "push-swap/internal/stack"

// Check execute les instructions une par une sur les nombres
// et dit si a est triee avec b vide a la fin
func Check(nums []int, ops []string) (bool, error) {
	s := stack.New(nums)
	for _, op := range ops {
		if err := s.Apply(op); err != nil {
			return false, err
		}
	}
	return s.IsSorted(), nil
}
