package toets

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/vloothuis/alexander-school/sail/nakijken"
)

// Antwoorden zijn de waarden van de vakjes van één vraag, per naam (zie
// Veld). Een ontbrekende naam is leeg.
type Antwoorden map[string]string

// Namen van de vakjes. Eén plek, zodat pagina's en nakijken dezelfde gebruiken.
const (
	VeldAntwoord = "antwoord" // mc, open
	VeldTijdlijn = "volgorde" // volgorde als tijdlijn
)

// Veld is de naam van vakje i: een paar (koppel), een stap (volgorde) of
// een invulvak (vervoeg, som).
func Veld(soort string, i int) string {
	switch soort {
	case Koppel:
		return "p" + strconv.Itoa(i)
	case Volgorde:
		return "s" + strconv.Itoa(i)
	}
	return "v" + strconv.Itoa(i)
}

// Maximale lengte van een antwoord, per soort vakje.
const (
	MaxOpen    = 2000
	MaxVervoeg = 60
	MaxSom     = 30
	MaxAnders  = 200
)

// MaxLengte is de langste waarde die vakje naam van in mag hebben.
func MaxLengte(in *Instantie, naam string) int {
	switch {
	case in.Soort == Open:
		return MaxOpen
	case in.Soort == Vervoeg:
		return MaxVervoeg
	case in.Soort == Som && strings.HasPrefix(naam, "v"):
		return MaxSom
	}
	return MaxAnders
}

// Namen zijn alle vakjes van een vraag.
func (in *Instantie) Namen() []string {
	switch in.Soort {
	case MC, Open:
		return []string{VeldAntwoord}
	case Volgorde:
		if in.Tijdlijn {
			return []string{VeldTijdlijn}
		}
		return namen(in.Soort, len(in.Getoond))
	case Koppel:
		return namen(in.Soort, len(in.Paren))
	}
	return namen(in.Soort, len(in.Vakjes))
}

func namen(soort string, n int) []string {
	uit := make([]string, n)
	for i := range uit {
		uit[i] = Veld(soort, i)
	}
	return uit
}

// Beoordeling is de uitkomst van nakijken.
type Beoordeling struct {
	Score float64 // van 0 tot 1
	// Delen zegt per paar, stap of vakje of het goed is. Bij een tijdlijn
	// per plek in de gekozen volgorde.
	Delen   []bool
	Groepen []nakijken.GroepUitslag // open
	N, M    int                     // aantal goed van aantal
}

// Volledig meldt of de leerling alles heeft ingevuld.
func (in *Instantie) Volledig(a Antwoorden) bool {
	if in.Soort == Volgorde && in.Tijdlijn {
		return len(TijdlijnVolgorde(a[VeldTijdlijn], len(in.Getoond))) == len(in.Getoond)
	}
	for _, n := range in.Namen() {
		if strings.TrimSpace(a[n]) == "" {
			return false
		}
	}
	return true
}

// TijdlijnVolgorde leest de waarde van een tijdlijn: de nummers (vanaf 1) van
// de getoonde stappen in de gekozen volgorde, gescheiden door komma's. Het
// geeft de indexen (vanaf 0) in Getoond. Onbekende en dubbele nummers vallen
// weg.
func TijdlijnVolgorde(waarde string, n int) []int {
	var uit []int
	gezien := map[int]bool{}
	for _, d := range strings.Split(waarde, ",") {
		i, err := strconv.Atoi(strings.TrimSpace(d))
		if err != nil || i < 1 || i > n || gezien[i] {
			continue
		}
		gezien[i] = true
		uit = append(uit, i-1)
	}
	return uit
}

// Beoordeel kijkt een antwoord na.
func (in *Instantie) Beoordeel(a Antwoorden) Beoordeling {
	var b Beoordeling
	switch in.Soort {
	case MC:
		if a[VeldAntwoord] == in.Juist {
			b.Score = 1
		}
		return b
	case Open:
		for _, g := range in.Groepen {
			u := nakijken.VindGroep(a[VeldAntwoord], g, in.Spelling)
			b.Groepen = append(b.Groepen, u)
			if u.Gevonden {
				b.N++
			}
		}
		b.M = len(in.Groepen)
	case Koppel:
		for i, p := range in.Paren {
			b.Delen = append(b.Delen, a[Veld(Koppel, i)] == p[1])
		}
	case Volgorde:
		if in.Tijdlijn {
			gekozen := TijdlijnVolgorde(a[VeldTijdlijn], len(in.Getoond))
			for plek, i := range gekozen {
				b.Delen = append(b.Delen, in.Stappen[plek] == in.Getoond[i])
			}
			for range len(in.Getoond) - len(gekozen) {
				b.Delen = append(b.Delen, false)
			}
			break
		}
		for i, st := range in.Getoond {
			b.Delen = append(b.Delen, a[Veld(Volgorde, i)] == strconv.Itoa(plaatsVan(in.Stappen, st)))
		}
	case Vervoeg, Som:
		for i, v := range in.Vakjes {
			w := a[Veld(in.Soort, i)]
			if v.Getal {
				b.Delen = append(b.Delen, nakijken.GetalGoed(w, v.Waarde, v.Marge))
			} else {
				b.Delen = append(b.Delen, nakijken.VormGoed(v.Juist, w))
			}
		}
	}
	if in.Soort != Open {
		b.M = len(b.Delen)
		for _, d := range b.Delen {
			if d {
				b.N++
			}
		}
	}
	if b.M > 0 {
		b.Score = float64(b.N) / float64(b.M)
	}
	return b
}

// plaatsVan is de plaats (vanaf 1) van een stap in de goede volgorde.
func plaatsVan(stappen []string, st string) int {
	for i, s := range stappen {
		if s == st {
			return i + 1
		}
	}
	return 0
}

// JuisteWaarde is het goede antwoord voor vakje i, zoals het getoond wordt.
func (in *Instantie) JuisteWaarde(i int) string {
	switch in.Soort {
	case Koppel:
		return in.Paren[i][1]
	case Volgorde:
		return strconv.Itoa(plaatsVan(in.Stappen, in.Getoond[i]))
	}
	v := in.Vakjes[i]
	if v.Getal {
		if v.Toon != "" {
			return v.Toon
		}
		return nakijken.ToonGetal(v.Waarde)
	}
	return strings.Join(v.Juist, " / ")
}

// Typenaam is wat er naast de vraag staat.
func (in *Instantie) Typenaam() string {
	switch in.Soort {
	case Som:
		return "bereken"
	case MC:
		return "meerkeuze"
	case Open:
		if in.Spelling != nakijken.Tolerant {
			return "open vraag – gebruik vaktermen – spelling telt"
		}
		return "open vraag – gebruik vaktermen"
	case Koppel:
		return "koppelen"
	case Volgorde:
		if in.Tijdlijn {
			return "tijdlijn"
		}
		return "volgorde"
	case Vervoeg:
		return "invullen – spelling telt"
	}
	return ""
}

// Komma schrijft een score met een komma: 0,5.
func Komma(x float64) string {
	s := strconv.FormatFloat(float64(int(x*100+0.5))/100, 'f', -1, 64)
	return strings.Replace(s, ".", ",", 1)
}

// Cijfer is het cijfer bij punten van n: 1 + 9 × punten/n, één decimaal.
func Cijfer(punten float64, n int) string {
	if n == 0 {
		return "–"
	}
	c := float64(int((1+9*punten/float64(n))*10+0.5)) / 10
	return strings.Replace(fmt.Sprintf("%.1f", c), ".", ",", 1)
}
