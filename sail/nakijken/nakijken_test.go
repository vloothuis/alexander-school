package nakijken

import (
	"math"
	"testing"
)

// De verwachte waarden komen uit engine/toets.js, zodat beide versies
// hetzelfde nakijken.
func TestVind(t *testing.T) {
	gevallen := []struct {
		antwoord, woord string
		niveau          Spelling
		want            Vondst
	}{
		{"zaatcellen", "zaadcel", Tolerant, MetTikfout},
		{"Noord Holland", "noord-holland", Tolerant, Gevonden},
		{"eicel die bevrucht is", "bevruchte eicel", Tolerant, MetTikfout},
		{"la portes", "la porte", Streng, NietGevonden},
		{"la porte", "la porte", Streng, Gevonden},
		{"zaad cel", "zaadcel", Tolerant, Gevonden},
		{"zaatcel", "zaadcel", Precies, NietGevonden},
		{"de kern", "kern", Tolerant, Gevonden},
		{"kernen", "kern", Tolerant, Gevonden},
		{"voor de deur", "voor de ", Tolerant, Gevonden},
		{"voordedeur", "voor de ", Tolerant, NietGevonden},
		{"la fenêtre", "la fenetre", Streng, NietGevonden},
		{"bevruchtnig", "bevruchting", Tolerant, MetTikfout},
		{"", "kern", Tolerant, NietGevonden},
	}
	for _, g := range gevallen {
		if got := Vind(g.antwoord, g.woord, g.niveau); got != g.want {
			t.Errorf("Vind(%q, %q, %s) = %d, want %d", g.antwoord, g.woord, g.niveau, got, g.want)
		}
	}
}

func TestVindGroep(t *testing.T) {
	g := Groep{Naam: "zaadcel", Woorden: []string{"zaadcel", "spermacel"}}
	if u := VindGroep("de spermacellen", g, Tolerant); !u.Gevonden || u.Spelling != "" {
		t.Errorf("spermacellen: %+v", u)
	}
	if u := VindGroep("zaatcel", g, Tolerant); !u.Gevonden || u.Spelling != "zaadcel" {
		t.Errorf("tikfout: %+v", u)
	}
	g.Spelling = Precies
	if u := VindGroep("zaatcel", g, Tolerant); u.Gevonden {
		t.Errorf("groep precies wint van vraag tolerant: %+v", u)
	}
}

func TestVormGoed(t *testing.T) {
	juist := []string{"burned", "burnt"}
	for _, w := range []string{"burned", "Burnt.", " burnt ", "burnt/burned", "burned or burnt", "burnt, burned"} {
		if !VormGoed(juist, w) {
			t.Errorf("%q moet goed zijn", w)
		}
	}
	for _, w := range []string{"", "burn", "burnt/burn", "burnd"} {
		if VormGoed(juist, w) {
			t.Errorf("%q moet fout zijn", w)
		}
	}
	if !VormGoed([]string{"has lived", "'s lived"}, "’s lived") {
		t.Error("soort apostrof telt niet mee")
	}
}

func TestLeesGetal(t *testing.T) {
	goed := map[string]float64{"-1,5": -1.5, "12½": 12.5, "12 1/2": 12.5, "25/2": 12.5, "− 3": -3, ".5": 0.5}
	for s, want := range goed {
		if got := LeesGetal(s); got != want {
			t.Errorf("LeesGetal(%q) = %v, want %v", s, got, want)
		}
	}
	for _, s := range []string{"1e3", "abc", "5/0", "", "1+1"} {
		if got := LeesGetal(s); !math.IsNaN(got) {
			t.Errorf("LeesGetal(%q) = %v, want NaN", s, got)
		}
	}
	if !GetalGoed("3,14", 3.14159, 0.005) || GetalGoed("3,1", 3.14159, 0.005) {
		t.Error("marge")
	}
}

func TestToeval(t *testing.T) {
	r := NieuwToeval(1234)
	want := []float64{0.07329497812315822, 0.7034119898453355, 0.9028560190927237}
	for i, w := range want {
		if got := r.Getal(); got != w {
			t.Fatalf("getal %d = %v, want %v", i, got, w)
		}
	}
}

func TestToonGetal(t *testing.T) {
	if got := ToonGetal(-1.5); got != "−1,5" {
		t.Errorf("got %q", got)
	}
	if got := ToonGetal(0.1 + 0.2); got != "0,3" {
		t.Errorf("got %q", got)
	}
}
