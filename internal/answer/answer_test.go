package answer

import "testing"

type point struct{ x, y int }

func (p point) String() string { return "P" }

func TestFormat(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want string
	}{
		{"nil", nil, Unsolved},
		{"int", 42, "42"},
		{"string", "ABC", "ABC"},
		{"stringer", point{1, 2}, "P"},
		{"slice", []int{1, 2, 3}, "1,2,3"},
		{"array", [2]string{"a", "b"}, "a,b"},
		{"bytes", []byte("hey"), "hey"},
		{"tuple", Tuple{1, "a", point{}}, "1,a,P"},
		{"tuple imbriqué", Tuple{[]int{1, 2}, 3}, "1,2,3"},
		{"struct", struct{ A int }{7}, "{7}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Format(tt.in); got != tt.want {
				t.Errorf("Format(%#v) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
