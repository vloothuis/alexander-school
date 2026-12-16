package toets

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/vloothuis/alexander-school/sail/nakijken"
)

// Vakje is één invulvak: tekst bij een invulvraag, een getal bij een som.
type Vakje struct {
	Voor, Na string
	Juist    []string // invulvraag: alle goede vormen; de eerste wordt getoond
	Getal    bool     // som
	Waarde   float64  // som
	Marge    float64  // som; 0 is op een miljoenste na
	Toon     string   // som: hoe het goede antwoord wordt geschreven
}

// Instantie is een vraag zoals de leerling hem krijgt: met de gekozen
// variant, de geschudde opties en de getallen van een som. De sessie bewaart
// hem, zodat een wijziging in rela een lopende toets niet verandert.
type Instantie struct {
	Soort string
	Tekst string
	Som   bool // tekst, vakjes en uitwerking mogen x_top bevatten

	Opties []string // mc
	Juist  string   // mc

	Groepen  []nakijken.Groep // open
	Model    string           // open
	Spelling nakijken.Spelling

	Paren  [][2]string // koppel
	Keuzes []string    // koppel

	Stappen  []string // volgorde, in de goede volgorde
	Getoond  []string // volgorde, geschud
	Tijdlijn bool     // volgorde: aantikken in de goede volgorde

	Vakjes []Vakje // vervoeg en som

	Uitleg     string
	Uitwerking []string
	Bron       string // de tekst van de bron
	Figuur     string // bestand in custom/figuren, zonder .svg
	SVG        string // figuur die een som zelf tekent
	Hint       string
}

// SomUit is wat een som teruggeeft (zie README, "Sommen").
type SomUit struct {
	Type       string // "" of "mc"
	V          string
	Vakjes     []Vakje
	Uitwerking []string
	SVG        string
	Hint       string
	Juist      string   // mc
	Fout       []string // mc
	Uitleg     string   // mc
}

// Sommen voert sommen uit. Het pakket sommen levert de echte; tests een nep.
type Sommen interface {
	Maak(script, naam string, r *nakijken.Toeval, oefen bool) (*SomUit, error)
}

// Maker maakt instanties voor één toets.
type Maker struct {
	Toets  *Toets
	Sommen Sommen
	r      *nakijken.Toeval
	oefen  bool
}

var lidwoord = regexp.MustCompile(`^(de|het) `)

func kaal(v string) string { return lidwoord.ReplaceAllString(v, "") }

func metLidwoord(v string) string {
	if lidwoord.MatchString(v) {
		return v
	}
	return "de " + v
}

func hoofdletter(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	return strings.ToUpper(string(r[0])) + string(r[1:])
}

func (m *Maker) basis(q *Vraag) Instantie {
	spelling := q.Spelling
	if spelling == "" {
		spelling = m.Toets.Spelling
	}
	if spelling == "" {
		spelling = nakijken.Tolerant
	}
	bron := ""
	if q.Bron != "" {
		bron = m.Toets.BronTekst(q.Bron)
	}
	return Instantie{Soort: q.Soort, Tekst: q.Tekst, Uitleg: q.Uitleg, Bron: bron, Figuur: q.Figuur, Hint: q.Hint, Spelling: spelling}
}

func (m *Maker) mc(in Instantie, juist string, fout []string, aantal int) Instantie {
	if aantal == 0 {
		aantal = 4
	}
	aantal = min(aantal, len(fout)+1)
	gekozen := nakijken.Schud(m.r, fout)[:aantal-1]
	in.Soort, in.Juist = MC, juist
	in.Opties = nakijken.Schud(m.r, append([]string{juist}, gekozen...))
	return in
}

// maak is maak() uit toets.js.
func (m *Maker) maak(q *Vraag) (Instantie, error) {
	in := m.basis(q)
	switch q.Soort {
	case Label:
		return m.label(q, in), nil
	case MC:
		return m.mc(in, q.Juist, q.Fout, q.Aantal), nil
	case Koppel:
		paren := nakijken.Schud(m.r, q.Paren)
		if q.Aantal > 0 && q.Aantal < len(paren) {
			paren = paren[:q.Aantal]
		}
		in.Paren, in.Keuzes = paren, keuzesVan(m.r, paren)
		return in, nil
	case Volgorde:
		in.Stappen, in.Getoond = q.Stappen, nakijken.Schud(m.r, q.Stappen)
		return in, nil
	case Vervoeg:
		in.Vakjes = q.Vakjes
		return in, nil
	case Open:
		in.Groepen, in.Model = q.Groepen, q.Model
		return in, nil
	case Som:
		return m.som(q, in)
	}
	return in, fmt.Errorf("onbekende soort %q", q.Soort)
}

// keuzesVan: de rechterkant van de paren, uniek; getallen op volgorde, anders geschud.
func keuzesVan(r *nakijken.Toeval, paren [][2]string) []string {
	var k []string
	for _, p := range paren {
		if !slices.Contains(k, p[1]) {
			k = append(k, p[1])
		}
	}
	allemaalGetal := true
	for _, x := range k {
		if _, err := strconv.Atoi(x); err != nil {
			allemaalGetal = false
		}
	}
	if allemaalGetal {
		sort.Slice(k, func(i, j int) bool { a, _ := strconv.Atoi(k[i]); b, _ := strconv.Atoi(k[j]); return a < b })
		return k
	}
	return nakijken.Schud(r, k)
}

func (m *Maker) label(q *Vraag, in Instantie) Instantie {
	naamVan := map[int]string{}
	uitlegVan := map[string]string{}
	for _, l := range q.Labels {
		naamVan[l.Nummer] = l.Naam
		if l.Uitleg != "" {
			uitlegVan[kaal(l.Naam)] = l.Uitleg
		}
	}
	nummers := q.Vraagnummers
	if len(nummers) == 0 {
		for _, l := range q.Labels {
			nummers = append(nummers, l.Nummer)
		}
	}
	n := nakijken.Kies(m.r, nummers)
	vol, naam := metLidwoord(naamVan[n]), kaal(naamVan[n])
	var anderen []LabelDef
	for _, l := range q.Labels {
		if l.Nummer != n {
			anderen = append(anderen, l)
		}
	}
	omgekeerd := m.r.Getal() < 0.5
	afl := nakijken.Schud(m.r, anderen)
	afl = afl[:min(3, len(afl))]
	wat := q.Wat
	if wat == "" {
		wat = "orgaan"
	}
	in.Soort = MC
	in.Uitleg = uitlegVan[naam]
	if omgekeerd {
		opties := []string{strconv.Itoa(n)}
		for _, a := range afl {
			opties = append(opties, strconv.Itoa(a.Nummer))
		}
		opties = nakijken.Schud(m.r, opties)
		sort.Slice(opties, func(i, j int) bool { a, _ := strconv.Atoi(opties[i]); b, _ := strconv.Atoi(opties[j]); return a < b })
		in.Tekst, in.Juist, in.Opties = fmt.Sprintf("Welk nummer is %s?", vol), strconv.Itoa(n), opties
		if in.Uitleg == "" {
			in.Uitleg = fmt.Sprintf("%s is nummer %d.", hoofdletter(vol), n)
		}
		return in
	}
	opties := []string{naam}
	for _, a := range afl {
		opties = append(opties, kaal(a.Naam))
	}
	in.Tekst, in.Juist, in.Opties = fmt.Sprintf("Welk %s is nummer %d in de tekening?", wat, n), naam, nakijken.Schud(m.r, opties)
	if in.Uitleg == "" {
		in.Uitleg = fmt.Sprintf("Nummer %d is %s.", n, vol)
	}
	return in
}

// plaat: in de oefenmodus wordt een labelvraag een koppelvraag over de hele figuur.
func (m *Maker) plaat(q *Vraag) Instantie {
	in := m.basis(q)
	in.Soort, in.Tekst = Koppel, "Zet bij elk nummer in de figuur het juiste begrip."
	var namen, uitleg []string
	for _, l := range q.Labels {
		in.Paren = append(in.Paren, [2]string{fmt.Sprintf("Nummer %d", l.Nummer), kaal(l.Naam)})
		namen = append(namen, kaal(l.Naam))
		uitleg = append(uitleg, fmt.Sprintf("%d = %s", l.Nummer, kaal(l.Naam)))
	}
	in.Keuzes = nakijken.Schud(m.r, namen)
	in.Uitleg = strings.Join(uitleg, ", ") + "."
	return in
}

func (m *Maker) som(q *Vraag, in Instantie) (Instantie, error) {
	if m.Sommen == nil || m.Toets.Script == "" {
		return in, fmt.Errorf("som %q: de toets heeft geen sommen-script", q.Generator)
	}
	r, err := m.Sommen.Maak(m.Toets.Script, q.Generator, m.r, m.oefen)
	if err != nil {
		return in, err
	}
	in.Tekst, in.Som, in.Uitwerking, in.SVG, in.Hint = r.V, true, r.Uitwerking, r.SVG, r.Hint
	if r.Type == MC {
		var fout []string
		for _, f := range r.Fout {
			if f != r.Juist && !slices.Contains(fout, f) {
				fout = append(fout, f)
			}
		}
		in.Uitleg = r.Uitleg
		if len(fout) == 0 {
			return in, fmt.Errorf("som %q: te weinig verschillende antwoorden", q.Generator)
		}
		return m.mc(in, r.Juist, fout, 0), nil
	}
	if len(r.Vakjes) == 0 {
		return in, fmt.Errorf("som %q: vakjes ontbreken", q.Generator)
	}
	in.Vakjes = r.Vakjes
	return in, nil
}

// Item is een vraag in een sessie, met het onderdeel waar hij bij hoort.
type Item struct {
	Q      Instantie
	Sectie string // sleutel van het onderdeel
	// VraagID en OnderdeelID zijn de id's in rela. Ze blijven gelijk als een
	// vraag van plaats of tekst verandert.
	VraagID, OnderdeelID string
	Herhaal              int // oefenen: hoe vaak de vraag al terugkwam
}

func (o *Onderdeel) item(q *Vraag, in Instantie) Item {
	return Item{Q: in, Sectie: o.Sleutel, VraagID: q.ID, OnderdeelID: o.ID}
}

func (m *Maker) onderdelen(delen []string) []*Onderdeel {
	var uit []*Onderdeel
	for _, o := range m.Toets.Onderdelen {
		if slices.Contains(delen, o.Sleutel) {
			uit = append(uit, o)
		}
	}
	return uit
}

// StelSamen maakt een toets: per onderdeel max onderwerpen (0 is alle), van
// elk onderwerp één variant. Een vraag die niet te maken is, wordt
// overgeslagen en gemeld.
func (m *Maker) StelSamen(code uint32, delen []string, max int) ([]Item, []error) {
	m.r, m.oefen = nakijken.NieuwToeval(code), false
	var lijst []Item
	var fouten []error
	for _, o := range m.onderdelen(delen) {
		ow := nakijken.Schud(m.r, o.Onderwerpen)
		if max > 0 && max < len(ow) {
			ow = ow[:max]
		}
		for _, varianten := range ow {
			q := nakijken.Kies(m.r, varianten)
			in, err := m.maak(q)
			if err != nil {
				fouten = append(fouten, fmt.Errorf("%s: %w", q.ID, err))
				continue
			}
			lijst = append(lijst, o.item(q, in))
		}
	}
	return lijst, fouten
}

// Oefenlijst maakt een oefenronde: alle varianten, zonder open vragen, een
// labelvraag als plaat en een volgordevraag als tijdlijn.
func (m *Maker) Oefenlijst(code uint32, delen []string, max int) ([]Item, []error) {
	m.r, m.oefen = nakijken.NieuwToeval(code), true
	var lijst []Item
	var fouten []error
	for _, o := range m.onderdelen(delen) {
		ow := nakijken.Schud(m.r, o.Onderwerpen)
		if max > 0 && max < len(ow) {
			ow = ow[:max]
		}
		var deel []Item
		for _, varianten := range ow {
			for _, q := range varianten {
				if q.Soort == Open {
					continue
				}
				if q.Soort == Label {
					deel = append(deel, o.item(q, m.plaat(q)))
					continue
				}
				in, err := m.maak(q)
				if err != nil {
					fouten = append(fouten, fmt.Errorf("%s: %w", q.ID, err))
					continue
				}
				in.Tijdlijn = q.Soort == Volgorde
				deel = append(deel, o.item(q, in))
			}
		}
		lijst = append(lijst, nakijken.Schud(m.r, deel)...)
	}
	return lijst, fouten
}

// SchudOpnieuw schudt de opties van een vraag die in de oefenmodus terugkomt.
func (m *Maker) SchudOpnieuw(in Instantie) Instantie {
	if m.r == nil {
		m.r = nakijken.NieuwToeval(1)
	}
	switch in.Soort {
	case MC:
		in.Opties = nakijken.Schud(m.r, in.Opties)
	case Volgorde:
		in.Getoond = nakijken.Schud(m.r, in.Stappen)
	}
	return in
}
