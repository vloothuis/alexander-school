// Package voortgang rekent uit wat een leerling kent, uit de bewaarde
// antwoorden en de toetsen van nu. Niets hiervan staat in de database.
package voortgang

import (
	"fmt"

	"github.com/vloothuis/alexander-school/sail/leerdata"
	"github.com/vloothuis/alexander-school/sail/toets"
)

// Bekend is het gemiddelde waarmee een onderwerp bekend is.
const Bekend = 80

// Stand is hoe ver een leerling is met een onderwerp.
type Stand int

// De standen.
const (
	NietGemaakt Stand = iota
	Gezien            // alleen leeg gelaten, met de uitleg in beeld
	NogNiet
	WelBekend
)

// Onderwerp is de stand van één onderwerp.
type Onderwerp struct {
	Naam  string
	Stand Stand
	Score int    // bij NogNiet en WelBekend
	Dag   string // van de laatste score, of de laatste keer gezien
}

// Onderdeel is de stand van één onderdeel.
type Onderdeel struct {
	ID, Titel   string
	Bekend      int
	Geoefend    bool // er is een antwoord of "gezien"
	Onderwerpen []Onderwerp
}

// Van geeft de stand van elk onderdeel van t.
func Van(t *toets.Toets, antwoorden []leerdata.Antwoord) []Onderdeel {
	per := map[string][]leerdata.Antwoord{}
	for _, a := range antwoorden {
		per[a.Vraag] = append(per[a.Vraag], a)
	}
	var uit []Onderdeel
	for _, o := range t.Onderdelen {
		d := Onderdeel{ID: o.ID, Titel: o.Titel}
		for i, varianten := range o.Onderwerpen {
			w := stand(varianten, per)
			w.Naam = Naam(varianten[0], i+1)
			if w.Stand == WelBekend {
				d.Bekend++
			}
			if w.Stand != NietGemaakt {
				d.Geoefend = true
			}
			d.Onderwerpen = append(d.Onderwerpen, w)
		}
		uit = append(uit, d)
	}
	return uit
}

// stand telt de laatste dag met een score: het gemiddelde over alle
// varianten van die dag. Een leeg antwoord verlaagt dus nooit iets.
func stand(varianten []*toets.Vraag, per map[string][]leerdata.Antwoord) Onderwerp {
	var w Onderwerp
	som, n := 0, 0
	for _, q := range varianten {
		for _, a := range per[q.ID] {
			switch {
			case a.Score == nil:
				if n == 0 {
					w.Stand, w.Dag = Gezien, max(w.Dag, a.Dag)
				}
			case n == 0 || a.Dag > w.Dag:
				som, n, w.Dag = *a.Score, 1, a.Dag
			case a.Dag == w.Dag:
				som, n = som+*a.Score, n+1
			}
		}
	}
	if n > 0 {
		w.Score, w.Stand = som/n, NogNiet
		if som >= Bekend*n {
			w.Stand = WelBekend
		}
	}
	return w
}

// Naam is hoe een onderwerp heet: de tekst van de vraag, of de soort en de
// plaats als de vraag geen eigen tekst heeft.
func Naam(q *toets.Vraag, plaats int) string {
	switch {
	case q.Tekst != "":
		return q.Tekst
	case q.Soort == toets.Som:
		return fmt.Sprintf("Som %d", plaats)
	case q.Soort == toets.Label:
		return fmt.Sprintf("Figuur %d", plaats)
	}
	return fmt.Sprintf("Vraag %d", plaats)
}
