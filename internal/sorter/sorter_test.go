package sorter

import (
	"math/rand"
	"reflect"
	"testing"

	"push-swap/internal/checker"
)

// verifie que la solution trie vraiment
func mustSort(t *testing.T, nums []int) []string {
	t.Helper()
	ops := Sort(nums)
	ok, err := checker.Check(nums, ops)
	if err != nil || !ok {
		t.Fatalf("%v pas trie avec %v", nums, ops)
	}
	return ops
}

func TestRanks(t *testing.T) {
	got := ranks([]int{42, 7, 100, -3})
	want := []int{2, 1, 3, 0}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("on a %v au lieu de %v", got, want)
	}
}

func TestAlreadySorted(t *testing.T) {
	for _, nums := range [][]int{{}, {5}, {0, 1, 2, 3, 4, 5}, {-10, 3, 99, 1000, 2000, 3000, 4000, 5000, 6000}} {
		if ops := Sort(nums); len(ops) != 0 {
			t.Errorf("%v est deja triee mais on a %d instructions", nums, len(ops))
		}
	}
}

func TestSubjectCases(t *testing.T) {
	if ops := mustSort(t, []int{2, 1, 3, 6, 5, 8}); len(ops) > 7 {
		t.Errorf("2 1 3 6 5 8 en %d coups alors que le sujet en fait 7", len(ops))
	}
	if ops := mustSort(t, []int{4, 67, 3, 87, 23}); len(ops) > 6 {
		t.Errorf("4 67 3 87 23 en %d coups au lieu de 6 max", len(ops))
	}
}

// on teste tous les ordres possibles de 1 a 5 nombres
func TestAllSmallLists(t *testing.T) {
	for n := 1; n <= 5; n++ {
		nums := make([]int, n)
		for i := range nums {
			nums[i] = i
		}
		permute(nums, 0, func(p []int) {
			mustSort(t, append([]int{}, p...))
		})
	}
}

func TestRandomFive(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 200; i++ {
		nums := r.Perm(5)
		if ops := mustSort(t, nums); len(ops) >= 12 {
			t.Errorf("%v en %d coups", nums, len(ops))
		}
	}
}

// pour 6 et 7 ca fait trop de cas donc on en prend au hasard
func TestSixAndSeven(t *testing.T) {
	r := rand.New(rand.NewSource(4))
	for i := 0; i < 15; i++ {
		mustSort(t, r.Perm(6))
		mustSort(t, r.Perm(7))
	}
}

func TestBigLists(t *testing.T) {
	r := rand.New(rand.NewSource(2))
	limits := map[int]int{100: 700, 500: 5500}
	for n, limit := range limits {
		for i := 0; i < 10; i++ {
			nums := r.Perm(n)
			if ops := mustSort(t, nums); len(ops) > limit {
				t.Errorf("%d nombres en %d coups", n, len(ops))
			}
		}
	}
}

func TestMediumLists(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	for n := 7; n <= 30; n++ {
		mustSort(t, r.Perm(n))
	}
}

// permute appelle f sur chaque ordre possible
func permute(a []int, k int, f func([]int)) {
	if k == len(a) {
		f(a)
		return
	}
	for i := k; i < len(a); i++ {
		a[k], a[i] = a[i], a[k]
		permute(a, k+1, f)
		a[k], a[i] = a[i], a[k]
	}
}
