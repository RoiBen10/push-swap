package checker

import "testing"

func TestCheck(t *testing.T) {
	tests := []struct {
		name    string
		nums    []int
		ops     []string
		want    bool
		wantErr bool
	}{
		{"exemple ok du sujet", []int{3, 2, 1, 0}, []string{"rra", "pb", "sa", "rra", "pa"}, true, false},
		{"exemple ko du sujet", []int{3, 2, 1, 0}, []string{"sa", "rra", "pb"}, false, false},
		{"deja triee sans instruction", []int{1, 2, 3}, nil, true, false},
		{"pas triee sans instruction", []int{2, 1}, nil, false, false},
		{"triee mais b pas vide", []int{1, 2, 3}, []string{"pb"}, false, false},
		{"instruction inconnue", []int{2, 1}, []string{"sa", "hello"}, false, true},
		{"espace en trop", []int{2, 1}, []string{"sa "}, false, true},
	}

	for _, tc := range tests {
		got, err := Check(tc.nums, tc.ops)
		if (err != nil) != tc.wantErr {
			t.Errorf("%s erreur inattendue %v", tc.name, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%s donne %v au lieu de %v", tc.name, got, tc.want)
		}
	}
}
