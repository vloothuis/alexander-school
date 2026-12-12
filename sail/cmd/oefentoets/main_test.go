package main

import "testing"

func TestAlleenLezen(t *testing.T) {
	for _, c := range []struct {
		args []string
		aan  bool
	}{
		{nil, false},
		{[]string{"--port=8080"}, false},
		{[]string{"-read-only"}, true},
		{[]string{"--read-only"}, true},
		{[]string{"--read-only=true"}, true},
		{[]string{"-read-only=1"}, true},
		{[]string{"--read-only=false"}, false},
		{[]string{"--read-only=ja"}, false},
		{[]string{"--read-only", "--read-only=false"}, false},
		{[]string{"--read-only=false", "-read-only"}, true},
		{[]string{"--", "--read-only"}, false},
		{[]string{"---read-only"}, false},
		{[]string{"--read-only-x"}, false},
	} {
		if got := alleenLezen(c.args); got != c.aan {
			t.Errorf("alleenLezen(%q) = %v, verwacht %v", c.args, got, c.aan)
		}
	}
}
