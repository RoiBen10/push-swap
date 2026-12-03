package parser

import (
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    []int
		wantErr error
	}{
		{"une seule chaine", []string{"2 1 3 6 5 8"}, []int{2, 1, 3, 6, 5, 8}, nil},
		{"plusieurs arguments", []string{"2", "1", "3"}, []int{2, 1, 3}, nil},
		{"negatifs", []string{"-5 0 +7"}, []int{-5, 0, 7}, nil},
		{"espaces en trop", []string{"  4   2 "}, []int{4, 2}, nil},
		{"rien", []string{}, []int{}, nil},
		{"chaine vide", []string{""}, []int{}, nil},
		{"pas un nombre", []string{"0 one 2 3"}, nil, ErrNotInt},
		{"virgule", []string{"1,2"}, nil, ErrNotInt},
		{"trop grand", []string{"99999999999999999999"}, nil, ErrNotInt},
		{"doublon", []string{"1 2 2 3"}, nil, ErrDuplicate},
		{"doublon cache", []string{"1 +1"}, nil, ErrDuplicate},
	}

	for _, tc := range tests {
		got, err := Parse(tc.args)
		if err != tc.wantErr {
			t.Errorf("%s erreur %v au lieu de %v", tc.name, err, tc.wantErr)
			continue
		}
		if err == nil && !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s donne %v au lieu de %v", tc.name, got, tc.want)
		}
	}
}

func TestReadInstructions(t *testing.T) {
	// comme echo qui rajoute une ligne vide a la fin
	got, err := ReadInstructions(strings.NewReader("rra\npb\nsa\n\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"rra", "pb", "sa"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("on a %v au lieu de %v", got, want)
	}

	// les instructions bizarres sont gardees telles quelles
	// checker les refuse apres
	got, _ = ReadInstructions(strings.NewReader("sa \nfoo"))
	if !reflect.DeepEqual(got, []string{"sa ", "foo"}) {
		t.Errorf("on a %q", got)
	}
}
