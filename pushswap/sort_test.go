package pushswap

import (
	"math/rand"
	"testing"
)

// check rejoue la solution et regarde si ca trie
func check(t *testing.T, nums []int) int {
	ops := Sort(nums)
	s := NewStacks(nums)
	for _, op := range ops {
		s.Do(op)
	}
	if !s.IsSorted() {
		t.Fatalf("%v pas trie", nums)
	}
	return len(ops)
}

func TestSorted(t *testing.T) {
	if n := check(t, []int{1, 2, 3, 4, 5}); n != 0 {
		t.Errorf("deja trie mais %d coups", n)
	}
	check(t, []int{})
	check(t, []int{42})
}

func TestSubject(t *testing.T) {
	check(t, []int{2, 1, 3, 6, 5, 8})
	check(t, []int{4, 67, 3, 87, 23})
}

func TestSmall(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for n := 2; n <= 6; n++ {
		for i := 0; i < 200; i++ {
			if c := check(t, r.Perm(n)); n == 5 && c >= 12 {
				t.Errorf("5 nombres en %d coups", c)
			}
		}
	}
}

func TestBig(t *testing.T) {
	r := rand.New(rand.NewSource(2))
	for i := 0; i < 10; i++ {
		if c := check(t, r.Perm(100)); c > 700 {
			t.Errorf("100 nombres en %d coups", c)
		}
		check(t, r.Perm(500))
	}
	for n := 7; n <= 30; n++ {
		check(t, r.Perm(n))
	}
}
