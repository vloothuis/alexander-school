package sommen

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/vloothuis/alexander-school/sail/nakijken"
)

func TestWiskunde(t *testing.T) {
	bron, err := os.ReadFile("../../toetsen/custom/sommen/p2-wiskunde.js")
	if err != nil {
		t.Skip("geen omgezet sommen-script:", err)
	}
	s := Nieuw()
	if err := s.Laad("w", string(bron)); err != nil {
		t.Fatal(err)
	}
	if n := len(s.Namen("w")); n != 26 {
		t.Errorf("%d sommen, want 26", n)
	}
	if fout := s.Controleer("w"); len(fout) > 0 {
		t.Errorf("sommen gaan fout: %v", fout)
	}
	// Dezelfde code geeft dezelfde som.
	naam := s.Namen("w")[0]
	a, _ := s.Maak("w", naam, nakijken.NieuwToeval(7), false)
	b, _ := s.Maak("w", naam, nakijken.NieuwToeval(7), false)
	if a.V != b.V || a.SVG != b.SVG {
		t.Error("zelfde code, andere som")
	}
}

const proef = `Toets.start({ secties: [{ id: "a", onderwerpen: [
  { type: "som", sleutel: "a.1", maak: h => ({ v: "Hoeveel is " + h.getal(1, 9) + "?", vakjes: [{ juist: 3 }] }) },
  { type: "som", sleutel: "a.2", maak: h => { for (;;) {} } },
  { varianten: [ { type: "mc", v: "x" }, { type: "som", sleutel: "a.3.2", maak: h => ({ v: typeof Date + " " + typeof require, vakjes: [{ juist: "x" }] }) } ] }
] }] });`

func TestGrenzen(t *testing.T) {
	s := Nieuw()
	if err := s.Laad("p", proef); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Maak("p", "a.1", nakijken.NieuwToeval(1), false); err != nil {
		t.Fatal(err)
	}
	begin := time.Now()
	_, err := s.Maak("p", "a.2", nakijken.NieuwToeval(1), false)
	if err == nil || time.Since(begin) > time.Second {
		t.Fatalf("oneindige lus: err=%v na %v", err, time.Since(begin))
	}
	// Na een onderbreking werkt het script nog.
	if _, err := s.Maak("p", "a.1", nakijken.NieuwToeval(1), false); err != nil {
		t.Fatal(err)
	}
	_, err = s.Maak("p", "a.3.2", nakijken.NieuwToeval(1), false)
	if err == nil || !strings.Contains(err.Error(), "geen getal") {
		t.Fatalf("vakje zonder getal: %v", err)
	}
	if _, err := s.Maak("p", "a.9", nakijken.NieuwToeval(1), false); err == nil {
		t.Fatal("onbekende som")
	}
}

func TestGeenDateOfRequire(t *testing.T) {
	s := Nieuw()
	if err := s.Laad("p", `Toets.start({ secties: [{ id: "a", onderwerpen: [
  { type: "som", sleutel: "a.1", maak: h => ({ v: typeof Date + " " + typeof require + " " + typeof process, vakjes: [{ juist: 1 }] }) }] }] });`); err != nil {
		t.Fatal(err)
	}
	r, err := s.Maak("p", "a.1", nakijken.NieuwToeval(1), false)
	if err != nil {
		t.Fatal(err)
	}
	if r.V != "undefined undefined undefined" {
		t.Errorf("globals: %q", r.V)
	}
}

// Een som ertussen verandert de andere niet. Een som zonder sleutel, of met
// een dubbele, doet niet mee en geeft een melding.
func TestSleutels(t *testing.T) {
	som := func(kop, v string) string {
		return `{ type: "som", ` + kop + `maak: h => ({ v: "` + v + `", vakjes: [{ juist: 1 }] }) },`
	}
	laad := func(sommen string) *Sommen {
		s := Nieuw()
		if err := s.Laad("p", `Toets.start({ secties: [{ id: "a", onderwerpen: [`+sommen+`] }] });`); err != nil {
			t.Fatal(err)
		}
		return s
	}
	for _, s := range []*Sommen{laad(som(`sleutel: "x", `, "oud")), laad(som(`sleutel: "y", `, "nieuw") + som(`sleutel: "x", `, "oud"))} {
		r, err := s.Maak("p", "x", nakijken.NieuwToeval(1), false)
		if err != nil || r.V != "oud" || len(s.Meldingen("p")) != 0 {
			t.Fatalf("%+v, %v, %v", r, err, s.Meldingen("p"))
		}
	}
	s := laad(som("", "geen") + som(`sleutel: "x", `, "een") + som(`sleutel: "x", `, "twee") + som(`sleutel: "z", `, "goed"))
	if n := s.Namen("p"); len(n) != 1 || n[0] != "z" || len(s.Meldingen("p")) != 2 {
		t.Fatalf("namen %v, meldingen %v", n, s.Meldingen("p"))
	}
}
