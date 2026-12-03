package pushswap

import (
	"reflect"
	"testing"
)

// exemple du sujet
func TestSubjectExample(t *testing.T) {
	s := NewStacks([]int{2, 1, 3, 6, 8, 5})
	for _, op := range []string{"sa", "pb", "pb", "pb", "rb", "rra", "rrb", "pa", "pa", "pa"} {
		s.Do(op)
	}
	if !reflect.DeepEqual(s.A, []int{1, 2, 3, 5, 6, 8}) || !s.IsSorted() {
		t.Errorf("on a %v au lieu de 1 2 3 5 6 8", s.A)
	}
}

// chaque instruction toute seule
func TestEachOp(t *testing.T) {
	tests := []struct {
		op   string
		a, b []int
	}{
		{"sa", []int{2, 1, 3}, []int{4, 5, 6}},
		{"sb", []int{1, 2, 3}, []int{5, 4, 6}},
		{"ss", []int{2, 1, 3}, []int{5, 4, 6}},
		{"pa", []int{4, 1, 2, 3}, []int{5, 6}},
		{"pb", []int{2, 3}, []int{1, 4, 5, 6}},
		{"ra", []int{2, 3, 1}, []int{4, 5, 6}},
		{"rb", []int{1, 2, 3}, []int{5, 6, 4}},
		{"rr", []int{2, 3, 1}, []int{5, 6, 4}},
		{"rra", []int{3, 1, 2}, []int{4, 5, 6}},
		{"rrb", []int{1, 2, 3}, []int{6, 4, 5}},
		{"rrr", []int{3, 1, 2}, []int{6, 4, 5}},
	}
	for _, tc := range tests {
		s := &Stacks{A: []int{1, 2, 3}, B: []int{4, 5, 6}}
		s.Do(tc.op)
		if !reflect.DeepEqual(s.A, tc.a) || !reflect.DeepEqual(s.B, tc.b) {
			t.Errorf("%s donne a=%v b=%v", tc.op, s.A, s.B)
		}
	}
}

// pile vide ca doit pas planter
func TestEmpty(t *testing.T) {
	s := NewStacks([]int{})
	for _, op := range []string{"sa", "sb", "ss", "pa", "pb", "ra", "rb", "rr", "rra", "rrb", "rrr"} {
		if !s.Do(op) {
			t.Errorf("%s refusee", op)
		}
	}
}

func TestUnknownOp(t *testing.T) {
	s := NewStacks([]int{1, 2})
	for _, op := range []string{"SA", "sa ", "rrrr", "hello"} {
		if s.Do(op) {
			t.Errorf("%q aurait du etre refusee", op)
		}
	}
}
