package bron

import (
	"slices"
	"strings"
	"testing"
)

func TestTekens(t *testing.T) {
	if got, err := tekens(" é  ç œ "); err != nil || !slices.Equal(got, []string{"é", "ç", "œ"}) {
		t.Errorf("tekens: %v, %v", got, err)
	}
	if got, err := tekens(""); err != nil || len(got) != 0 {
		t.Errorf("leeg: %v, %v", got, err)
	}
	for _, s := range []string{"abc", "é é", "\u202e", "a\u200b", strings.Repeat("é ", 31)} {
		if got, err := tekens(s); err == nil || got != nil {
			t.Errorf("%q: %v, %v", s, got, err)
		}
	}
}
