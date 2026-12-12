// Package nakijken kijkt antwoorden na. Het is een port van de regels in
// engine/toets.js: tolerant zoeken bij open vragen, letterlijk vergelijken
// bij invulvragen en getallen lezen bij sommen.
package nakijken

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Spelling is hoe streng de spelling van een begrip telt.
type Spelling string

// De spellingniveaus. Zie de README in de hoofdmap.
const (
	Tolerant Spelling = "tolerant"
	Precies  Spelling = "precies"
	Streng   Spelling = "streng"
)

// Geldig meldt of s een bekend niveau is.
func (s Spelling) Geldig() bool { return s == Tolerant || s == Precies || s == Streng }

// Vondst is de uitkomst van zoeken naar een vakterm.
type Vondst int

// De uitkomsten van Vind.
const (
	NietGevonden Vondst = iota
	Gevonden
	MetTikfout // gevonden, met een kleine tikfout
)

var (
	nietAZ09   = regexp.MustCompile(`[^a-z0-9]+`)
	nietLetter = regexp.MustCompile(`[^\p{L}\p{N}]+`)
	witruimte  = regexp.MustCompile(`\s+`)
)

// zonderAccenten doet wat norm() in toets.js doet: kleine letters, accenten
// weg en witruimte samengevoegd.
func zonderAccenten(s string) string {
	d := norm.NFD.String(strings.ToLower(s))
	var b strings.Builder
	for _, r := range d {
		if r >= 0x300 && r <= 0x36f {
			continue
		}
		b.WriteRune(r)
	}
	return witruimte.ReplaceAllString(b.String(), " ")
}

// kaal maakt van s kleine letters waarin leestekens en streepjes spaties
// zijn. Accenten verdwijnen, behalve als accenten waar is.
func kaal(s string, accenten bool) string {
	if accenten {
		t := norm.NFC.String(strings.ToLower(s))
		return strings.TrimSpace(nietLetter.ReplaceAllString(t, " "))
	}
	return strings.TrimSpace(nietAZ09.ReplaceAllString(zonderAccenten(s), " "))
}

// afstandIn geeft het kleinste aantal tikfouten (letter erbij, eraf, anders
// of twee omgewisseld) tussen w en een stuk van t.
func afstandIn(ws, ts string) int {
	w, t := []rune(ws), []rune(ts)
	var p2 []int
	p := make([]int, len(t)+1)
	for i := 1; i <= len(w); i++ {
		r := make([]int, len(t)+1)
		r[0] = i
		for j := 1; j <= len(t); j++ {
			k := 1
			if w[i-1] == t[j-1] {
				k = 0
			}
			r[j] = min(p[j]+1, r[j-1]+1, p[j-1]+k)
			if p2 != nil && i > 1 && j > 1 && w[i-1] == t[j-2] && w[i-2] == t[j-1] {
				r[j] = min(r[j], p2[j-2]+1)
			}
		}
		p2, p = p, r
	}
	m := len(w)
	for _, v := range p {
		m = min(m, v)
	}
	return m
}

// marge is het aantal tikfouten dat mag: korte woorden moeten precies kloppen.
func marge(w string) int {
	n := len([]rune(w))
	switch {
	case n >= 9:
		return 2
	case n >= 5:
		return 1
	default:
		return 0
	}
}

// Vind zoekt de vakterm woord in het antwoord ruw.
func Vind(ruw, woord string, niveau Spelling) Vondst {
	streng := niveau == Streng
	tekst, w := kaal(ruw, streng), kaal(woord, streng)
	if w == "" || tekst == "" {
		return NietGevonden
	}
	// Een spatie aan het begin of eind van een vakterm betekent: daar moet
	// het woord ophouden. Bij streng moet het hele woord kloppen.
	zoek := w
	if streng || startMetSpatie(woord) {
		zoek = " " + zoek
	}
	if streng || eindMetSpatie(woord) {
		zoek += " "
	}
	if strings.Contains(" "+tekst+" ", zoek) {
		return Gevonden
	}
	if streng {
		return NietGevonden
	}
	delen, tokens := strings.Split(w, " "), strings.Split(tekst, " ")
	for _, d := range delen {
		if len([]rune(d)) < 4 {
			return NietGevonden
		}
	}
	zonder := strings.ReplaceAll(w, " ", "")
	if len([]rune(zonder)) >= 5 && strings.Contains(strings.ReplaceAll(tekst, " ", ""), zonder) {
		return Gevonden
	}
	tikfout := false
	for _, d := range delen {
		if bevatDeel(tokens, d) {
			continue
		}
		m := 0
		if niveau == Tolerant {
			m = marge(d)
		}
		if m > 0 && bijna(tokens, d, m) {
			tikfout = true
			continue
		}
		return NietGevonden
	}
	if tikfout {
		return MetTikfout
	}
	return Gevonden
}

func bevatDeel(tokens []string, d string) bool {
	for _, t := range tokens {
		if strings.Contains(t, d) {
			return true
		}
	}
	return false
}

func bijna(tokens []string, d string, m int) bool {
	for _, t := range tokens {
		if afstandIn(d, t) <= m {
			return true
		}
	}
	return false
}

func startMetSpatie(s string) bool {
	for _, r := range s {
		return unicode.IsSpace(r)
	}
	return false
}

func eindMetSpatie(s string) bool {
	r := []rune(s)
	return len(r) > 0 && unicode.IsSpace(r[len(r)-1])
}

// Groep is één begrip van een open vraag.
type Groep struct {
	Naam     string
	Woorden  []string
	Spelling Spelling // leeg: het niveau van de vraag
}

// GroepUitslag zegt of een begrip gevonden is, en zo ja met welk woord als
// dat met een tikfout was.
type GroepUitslag struct {
	Gevonden bool
	Spelling string // het goede woord, als het met een tikfout gevonden is
}

// VindGroep zoekt een begrip in het antwoord. niveau geldt als de groep
// zelf geen niveau heeft.
func VindGroep(ruw string, g Groep, niveau Spelling) GroepUitslag {
	if g.Spelling != "" {
		niveau = g.Spelling
	}
	uit := GroepUitslag{}
	for _, w := range g.Woorden {
		switch Vind(ruw, w, niveau) {
		case Gevonden:
			return GroepUitslag{Gevonden: true}
		case MetTikfout:
			uit = GroepUitslag{Gevonden: true, Spelling: w}
		}
	}
	return uit
}

var (
	apostrof  = strings.NewReplacer("‘", "'", "’", "'", "`", "'", "´", "'", "′", "'")
	slotteken = regexp.MustCompile(`[.!?]+$`)
	scheiding = regexp.MustCompile(`\s*(?:/|,|\bor\b|\bof\b)\s*`)
)

// vormKaal: hoofdletters, dubbele spaties, soorten apostrof en een punt aan
// het eind tellen niet mee.
func vormKaal(s string) string {
	s = apostrof.Replace(strings.ToLower(norm.NFC.String(s)))
	s = strings.TrimSpace(witruimte.ReplaceAllString(s, " "))
	return strings.TrimSpace(slotteken.ReplaceAllString(s, ""))
}

// VormGoed meldt of waarde een goede vorm is, of meerdere goede vormen met
// "/", een komma, "or" of "of" ertussen.
func VormGoed(juist []string, waarde string) bool {
	goed := map[string]bool{}
	for _, j := range juist {
		goed[vormKaal(j)] = true
	}
	w := vormKaal(waarde)
	if w == "" {
		return false
	}
	if goed[w] {
		return true
	}
	var delen []string
	for _, d := range scheiding.Split(w, -1) {
		if d != "" {
			delen = append(delen, d)
		}
	}
	if len(delen) < 2 {
		return false
	}
	for _, d := range delen {
		if !goed[d] {
			return false
		}
	}
	return true
}
