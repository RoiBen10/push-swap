package pushswap

import (
	"reflect"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		args []string
		want []int
		ok   bool
	}{
		{[]string{"2 1 3"}, []int{2, 1, 3}, true},
		{[]string{"2", "1", "3"}, []int{2, 1, 3}, true},
		{[]string{"-5 0 +7"}, []int{-5, 0, 7}, true},
		{[]string{}, nil, true},
		{[]string{"0 one 2 3"}, nil, false},
		{[]string{"1,2"}, nil, false},
		{[]string{"1 2 2 3"}, nil, false},
		{[]string{"1 +1"}, nil, false},
	}
	for _, tc := range tests {
		got, ok := ParseArgs(tc.args)
		if ok != tc.ok || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q donne %v %v", tc.args, got, ok)
		}
	}
}
