package site

import "testing"

func TestJoinAnd(t *testing.T) {
	for in, want := range map[int]string{0: "", 1: "a", 2: "a and b", 3: "a, b and c"} {
		if got := joinAnd([]string{"a", "b", "c"}[:in]); got != want {
			t.Errorf("joinAnd(%d words) = %q, want %q", in, got, want)
		}
	}
}
