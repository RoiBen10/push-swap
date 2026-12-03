package checker

import "push-swap/internal/stack"

// Check joue les instructions puis regarde si a est triee
func Check(nums []int, ops []string) (bool, error) {
	s := stack.New(nums)
	for _, op := range ops {
		if err := s.Apply(op); err != nil {
			return false, err
		}
	}
	return s.IsSorted(), nil
}
