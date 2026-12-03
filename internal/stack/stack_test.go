package stack

import (
	"reflect"
	"testing"
)

// on refait le meme exemple que dans le sujet
func TestSubjectExample(t *testing.T) {
	s := New([]int{2, 1, 3, 6, 8, 5})
	steps := []struct {
		ops  []string
		a, b []int
	}{
		{[]string{"sa"}, []int{1, 2, 3, 6, 8, 5}, []int{}},
		{[]string{"pb", "pb", "pb"}, []int{6, 8, 5}, []int{3, 2, 1}},
		{[]string{"rb"}, []int{6, 8, 5}, []int{2, 1, 3}},
		{[]string{"rrr"}, []int{5, 6, 8}, []int{3, 2, 1}},
		{[]string{"pa", "pa", "pa"}, []int{1, 2, 3, 5, 6, 8}, []int{}},
	}

	for _, step := range steps {
		for _, op := range step.ops {
			if err := s.Apply(op); err != nil {
				t.Fatalf("%s a renvoye une erreur", op)
			}
		}
		if !reflect.DeepEqual(s.A, step.a) || !reflect.DeepEqual(s.B, step.b) {
			t.Fatalf("apres %v on a a=%v b=%v au lieu de a=%v b=%v", step.ops, s.A, s.B, step.a, step.b)
		}
	}
	if !s.IsSorted() {
		t.Fatal("a devrait etre triee")
	}
}

// chaque instruction toute seule
func TestEachOp(t *testing.T) {
	tests := []struct {
		op           string
		wantA, wantB []int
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
		if err := s.Apply(tc.op); err != nil {
			t.Fatalf("%s a renvoye une erreur", tc.op)
		}
		if !reflect.DeepEqual(s.A, tc.wantA) || !reflect.DeepEqual(s.B, tc.wantB) {
			t.Errorf("%s donne a=%v b=%v au lieu de a=%v b=%v", tc.op, s.A, s.B, tc.wantA, tc.wantB)
		}
	}
}

// sur une pile vide ou avec un seul nombre ca doit pas planter
func TestEmptyStacks(t *testing.T) {
	for _, op := range Ops {
		s := New([]int{})
		if err := s.Apply(op); err != nil {
			t.Errorf("%s sur pile vide a renvoye une erreur", op)
		}
		one := New([]int{7})
		if err := one.Apply(op); err != nil {
			t.Errorf("%s sur un seul nombre a renvoye une erreur", op)
		}
	}
}

func TestUnknownOp(t *testing.T) {
	s := New([]int{1, 2})
	for _, op := range []string{"", "SA", "sa ", "rrrr", "p a", "push"} {
		if err := s.Apply(op); err == nil {
			t.Errorf("%q aurait du etre refusee", op)
		}
	}
}

func TestIsSorted(t *testing.T) {
	if !New([]int{}).IsSorted() {
		t.Error("une pile vide est triee")
	}
	if !New([]int{-3, 0, 8}).IsSorted() {
		t.Error("-3 0 8 est triee")
	}
	if New([]int{2, 1}).IsSorted() {
		t.Error("2 1 est pas triee")
	}
	s := &Stacks{A: []int{1, 2}, B: []int{3}}
	if s.IsSorted() {
		t.Error("b est pas vide donc ca doit etre faux")
	}
}

// modifier la copie doit pas changer la pile de depart
func TestClone(t *testing.T) {
	s := New([]int{1, 2, 3})
	c := s.Clone()
	_ = c.Apply("sa")
	if s.A[0] != 1 {
		t.Error("la pile de depart a change")
	}
}
