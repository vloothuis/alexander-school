// Package toets bevat de toetsen zoals ze uit rela komen, het samenstellen
// van een toets uit een toetscode, en het nakijken van een vraag.
package toets

import (
	"cmp"
	"slices"

	"github.com/vloothuis/alexander-school/sail/nakijken"
)

// Catalogus is alles wat de server uit rela leest.
type Catalogus struct {
	Toetsen []*Toets
	// Waarschuwingen zijn fouten in de vragen die de server bij het laden
	// vond, zoals een som die niet werkt. Die vragen doen niet mee.
	Waarschuwingen []string
}

// Toets zoekt een toets op id.
func (c *Catalogus) Toets(id string) *Toets {
	for _, t := range c.Toetsen {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// Toets is één oefentoets.
type Toets struct {
	ID, Titel, Ondertitel, Periode, Vak, Kleur string
	Spelling                                   nakijken.Spelling
	Script                                     string
	Volgorde                                   int
	Bronnen                                    map[string]string
	Tekens                                     []string // knoppen bij een invulvraag, zoals é
	Onderdelen                                 []*Onderdeel
	Begrippen                                  []*Begrip
}

// BronTekst geeft de tekst van een bron: de tekst bij een sleutel, of de
// sleutel zelf als letterlijke tekst.
func (t *Toets) BronTekst(b string) string {
	if s, ok := t.Bronnen[b]; ok {
		return s
	}
	return b
}

// AantalOnderwerpen telt de onderwerpen van alle onderdelen.
func (t *Toets) AantalOnderwerpen() int {
	n := 0
	for _, o := range t.Onderdelen {
		n += len(o.Onderwerpen)
	}
	return n
}

// Onderdeel is een deel van een toets, met onderwerpen. Elk onderwerp heeft
// een of meer varianten.
type Onderdeel struct {
	ID, Titel, Sleutel string
	Volgorde           int
	Onderwerpen        [][]*Vraag
}

// Soorten vragen.
const (
	MC       = "mc"
	Open     = "open"
	Koppel   = "koppel"
	Volgorde = "volgorde"
	Vervoeg  = "vervoeg"
	Label    = "label"
	Som      = "som"
)

// Vraag is een vraag zoals de docent hem schreef.
type Vraag struct {
	ID, Soort, Tekst, Onderwerp, Bron, Uitleg, Figuur, Hint string
	Spelling                                                nakijken.Spelling
	Volgorde                                                int

	Juist  string   // mc
	Fout   []string // mc
	Aantal int      // mc: aantal opties; koppel: aantal paren

	Groepen []nakijken.Groep // open
	Model   string           // open

	Paren [][2]string // koppel

	Stappen []string // volgorde

	Vakjes []Vakje // vervoeg

	Labels       []LabelDef // label
	Wat          string     // label
	Vraagnummers []int      // label

	Generator string // som
}

// LabelDef is één genummerd deel van een figuur.
type LabelDef struct {
	Nummer       int
	Naam, Uitleg string
}

// Begrip is een flashcard.
type Begrip struct {
	ID, Term, Uitleg, Figuur, Bron string
	Onderdeel                      string // sleutel van het onderdeel, of leeg
	Volgorde                       int
}

// Sorteer zet alles in een vaste volgorde, zodat een toetscode dezelfde
// toets geeft, ongeacht de volgorde waarin rela de entiteiten teruggeeft.
func (c *Catalogus) Sorteer() {
	slices.SortStableFunc(c.Toetsen, func(a, b *Toets) int {
		return cmp.Or(cmp.Compare(a.Volgorde, b.Volgorde), cmp.Compare(a.ID, b.ID))
	})
	for _, t := range c.Toetsen {
		slices.SortStableFunc(t.Onderdelen, func(a, b *Onderdeel) int {
			return cmp.Or(cmp.Compare(a.Volgorde, b.Volgorde), cmp.Compare(a.ID, b.ID))
		})
		slices.SortStableFunc(t.Begrippen, func(a, b *Begrip) int {
			return cmp.Or(cmp.Compare(a.Volgorde, b.Volgorde), cmp.Compare(a.ID, b.ID))
		})
	}
}

// Groepeer maakt onderwerpen van de vragen van een onderdeel: vragen met
// hetzelfde onderwerp zijn varianten, een vraag zonder onderwerp staat alleen.
func Groepeer(vragen []*Vraag) [][]*Vraag {
	slices.SortStableFunc(vragen, func(a, b *Vraag) int {
		return cmp.Or(cmp.Compare(a.Volgorde, b.Volgorde), cmp.Compare(a.ID, b.ID))
	})
	var uit [][]*Vraag
	plek := map[string]int{}
	for _, v := range vragen {
		if v.Onderwerp == "" {
			uit = append(uit, []*Vraag{v})
			continue
		}
		if i, ok := plek[v.Onderwerp]; ok {
			uit[i] = append(uit[i], v)
			continue
		}
		plek[v.Onderwerp] = len(uit)
		uit = append(uit, []*Vraag{v})
	}
	return uit
}
