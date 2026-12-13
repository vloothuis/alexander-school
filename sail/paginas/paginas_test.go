package paginas

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/vloothuis-lieuwes/halyard-components/go/vocab"
	halyard "github.com/vloothuis-lieuwes/halyard/go"
	"github.com/vloothuis-lieuwes/halyard/go/domain/manifest"
	"github.com/vloothuis-lieuwes/halyard/go/server"

	nk "github.com/vloothuis/alexander-school/sail/nakijken"
	"github.com/vloothuis/alexander-school/sail/sessie"
	"github.com/vloothuis/alexander-school/sail/toets"
)

// nepSommen maakt één vaste som.
type nepSommen struct{}

func (nepSommen) Maak(_, _ string, _ *nk.Toeval, _ bool) (*toets.SomUit, error) {
	return &toets.SomUit{V: "Bereken 2 + 3.", Vakjes: []toets.Vakje{{Voor: "Antwoord:", Getal: true, Waarde: 5, Toon: "5"}},
		Uitwerking: []string{"2 + 3 = 5"}, SVG: `<svg xmlns="http://www.w3.org/2000/svg"/>`}, nil
}

// testToets heeft een vraag van elke soort en twee begrippen.
func testToets() *toets.Catalogus {
	vragen := []*toets.Vraag{
		{ID: "VR-1", Soort: toets.MC, Tekst: "Hoeveel provincies?", Onderwerp: "a", Juist: "12", Fout: []string{"11", "10"}, Uitleg: "Twaalf."},
		{ID: "VR-2", Soort: toets.Open, Tekst: "Noem twee provincies.", Onderwerp: "b", Model: "Noord-Holland en Utrecht.",
			Groepen: []nk.Groep{{Naam: "provincie", Woorden: []string{"holland", "utrecht"}}}},
		{ID: "VR-3", Soort: toets.Koppel, Tekst: "Koppel.", Onderwerp: "c",
			Paren: [][2]string{{"Haarlem", "Noord-Holland"}, {"Leiden", "Zuid-Holland"}, {"Zwolle", "Overijssel"}}},
		{ID: "VR-4", Soort: toets.Volgorde, Tekst: "Van noord naar zuid.", Onderwerp: "d", Stappen: []string{"IJssel", "Rijn", "Maas"}},
		{ID: "VR-5", Soort: toets.Vervoeg, Tekst: "to bring", Onderwerp: "e",
			Vakjes: []toets.Vakje{{Voor: "past simple:", Juist: []string{"brought"}}, {Voor: "past participle:", Juist: []string{"brought"}}}},
		{ID: "VR-6", Soort: toets.Label, Tekst: "Benoem.", Onderwerp: "f", Figuur: "test-fig", Wat: "hoek",
			Labels: []toets.LabelDef{{Nummer: 1, Naam: "linksboven"}, {Nummer: 2, Naam: "rechtsboven"}, {Nummer: 3, Naam: "rechtsonder"}}},
		{ID: "VR-7", Soort: toets.Som, Tekst: "Som.", Onderwerp: "g", Generator: "som.1"},
	}
	o := &toets.Onderdeel{ID: "OD-1", Titel: "Alles", Sleutel: "alles", Onderwerpen: toets.Groepeer(vragen)}
	t := &toets.Toets{ID: "TS-1", Titel: "Test", Periode: "Periode 2", Script: "test", Onderdelen: []*toets.Onderdeel{o},
		Begrippen: []*toets.Begrip{{ID: "BG-1", Term: "eicel", Uitleg: "Vrouwelijke geslachtscel."},
			{ID: "BG-2", Term: "zaadcel", Uitleg: "Mannelijke geslachtscel.", Figuur: "test-zaad"}}}
	return &toets.Catalogus{Toetsen: []*toets.Toets{t}}
}

func nieuweProvider() *Provider {
	cat := testToets()
	return &Provider{Catalogus: func(context.Context) (*toets.Catalogus, error) { return cat, nil },
		Opslag: sessie.NieuweOpslag(), Sommen: nepSommen{}}
}

// alleCaps zijn de caps van de webclient met halyard-components.
func alleCaps(t *testing.T) manifest.Caps {
	t.Helper()
	names := append(manifest.BaselineNames(), vocab.TypeTextV1, vocab.TypeToneV1, vocab.TypeSurfaceV1, vocab.TypeFlashcardV1, vocab.TypeVerdictV1)
	c, err := manifest.NewCaps(names...)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func baseCaps(t *testing.T) manifest.Caps {
	t.Helper()
	c, err := manifest.NewCaps(manifest.BaselineNames()...)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func controleerPagina(t *testing.T, caps manifest.Caps, p *halyard.Page) {
	t.Helper()
	if fouten := server.CheckPage(vocab.Catalog, caps, p); len(fouten) > 0 {
		t.Fatalf("%s: %s", p.Path, strings.Join(fouten, "; "))
	}
}

func haalPagina(t *testing.T, p *Provider, caps manifest.Caps, path string) *halyard.Page {
	t.Helper()
	pg, err := p.Page(context.Background(), path, caps)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	controleerPagina(t, caps, pg)
	return pg
}

// waarden vult elk invoervak van het formulier van a met een geldige waarde.
func waarden(pg *halyard.Page, a halyard.Action) map[string]any {
	uit := map[string]any{}
	if a.Form == "" {
		return uit
	}
	var m *halyard.Markup
	for i := range pg.Markup {
		if pg.Markup[i].ID == a.Form {
			m = &pg.Markup[i]
		}
	}
	binnen := false
	for _, b := range pg.Blocks {
		if b.ID == m.Start {
			binnen = true
		}
		if binnen && b.Type == typeInput {
			naam, _ := b.Props["name"].(string)
			uit[naam] = invulling(b.Props)
		}
		if b.ID == m.End {
			break
		}
	}
	return uit
}

func invulling(props halyard.Props) any {
	keuzes, _ := props["choices"].([]halyard.Choice)
	var vals []string
	for _, c := range keuzes {
		vals = append(vals, c.Value)
	}
	switch props["input"] {
	case "choice", vocab.InputRadio:
		return vals[0]
	case "multichoice":
		return []any{vals[0]}
	case vocab.InputOrder:
		return strings.Join(vals, ",")
	}
	return "5"
}

func doe(t *testing.T, p *Provider, caps manifest.Caps, pg *halyard.Page, actie string, vals map[string]any) *halyard.Outcome {
	t.Helper()
	var a *halyard.Action
	for i := range pg.Actions {
		if pg.Actions[i].ID == actie {
			a = &pg.Actions[i]
		}
	}
	if a == nil {
		t.Fatalf("%s: geen actie %q", pg.Path, actie)
	}
	if vals == nil {
		vals = waarden(pg, *a)
	}
	sub := &halyard.Submit{Path: pg.Path, Position: pg.Position, Action: actie, Subject: onderwerp(*a), Values: vals}
	if _, problem := server.Check(pg, sub); problem != nil {
		t.Fatalf("%s %s: check: %+v", pg.Path, actie, problem)
	}
	out, err := p.Submit(context.Background(), sub, caps)
	if err != nil {
		t.Fatalf("%s %s: %v", pg.Path, actie, err)
	}
	if out.Outcome != halyard.Stored {
		t.Fatalf("%s %s: %+v", pg.Path, actie, out.Refused)
	}
	if out.Frame != nil {
		controleerPagina(t, caps, out.Frame.Page)
		if n, _ := strconv.Atoi(out.Frame.Position); n <= mustAtoi(pg.Position) {
			t.Fatalf("%s %s: positie %s na %s", pg.Path, actie, out.Frame.Position, pg.Position)
		}
	}
	return out
}

func mustAtoi(s string) int { n, _ := strconv.Atoi(s); return n }

func start(t *testing.T, p *Provider, caps manifest.Caps, modus string) *halyard.Page {
	t.Helper()
	pg := haalPagina(t, p, caps, "/toets/TS-1?code=1234")
	out := doe(t, p, caps, pg, "start", map[string]any{"modus": modus, "delen": []any{"alles"}, "max": "0", "code": "1234"})
	if !strings.HasPrefix(out.To, "/sessie/") {
		t.Fatalf("start %s: naar %q", modus, out.To)
	}
	return haalPagina(t, p, caps, out.To)
}

func heeftActie(pg *halyard.Page, id string) bool {
	for _, a := range pg.Actions {
		if a.ID == id {
			return true
		}
	}
	return false
}

func TestPaginasZijnGeldig(t *testing.T) {
	for naam, caps := range map[string]func(*testing.T) manifest.Caps{"alle": alleCaps, "basis": baseCaps} {
		t.Run(naam, func(t *testing.T) {
			caps := caps(t)
			p := nieuweProvider()
			haalPagina(t, p, caps, "/")
			haalPagina(t, p, caps, "/sessie/"+strings.Repeat("a", 26))

			t.Run("toets", func(t *testing.T) {
				pg := start(t, p, caps, "toets")
				for _, a := range pg.Actions {
					if strings.HasPrefix(a.ID, "bewaar:") {
						pg = doe(t, p, caps, pg, a.ID, nil).Frame.Page
					}
				}
				for i := 0; i < 2; i++ {
					for _, a := range pg.Actions {
						if strings.HasPrefix(a.ID, "controleer:") {
							if out := doe(t, p, caps, pg, a.ID, nil); out.Frame != nil {
								pg = out.Frame.Page
							}
						}
					}
				}
				pg = doe(t, p, caps, pg, "nakijken", nil).Frame.Page
				if heeftActie(pg, "foutOpnieuw") {
					out := doe(t, p, caps, pg, "foutOpnieuw", nil)
					if out.To != "" {
						haalPagina(t, p, caps, out.To)
					}
				}
			})

			t.Run("oefen", func(t *testing.T) {
				pg := start(t, p, caps, "oefen")
				tijdlijn := false
				for stap := 0; stap < 50; stap++ {
					actie := ""
					for _, a := range pg.Actions {
						if strings.HasPrefix(a.ID, "controleer:") || a.ID == "volgende" {
							actie = a.ID
						}
					}
					if actie == "" {
						break
					}
					pg = doe(t, p, caps, pg, actie, nil).Frame.Page
					for _, b := range pg.Blocks {
						tijdlijn = tijdlijn || b.Label == "Jouw volgorde"
					}
				}
				if !tijdlijn {
					t.Error("geen nagekeken tijdlijn gezien")
				}
			})

			t.Run("kaarten", func(t *testing.T) {
				pg := start(t, p, caps, "kaarten")
				for _, actie := range []string{"wist", "niet", "andersom", "wist", "wis"} {
					if !heeftActie(pg, actie) {
						t.Fatalf("geen actie %s", actie)
					}
					pg = doe(t, p, caps, pg, actie, nil).Frame.Page
				}
			})
		})
	}
}

// Een bewaarde waarde staat op de pagina die de server teruggeeft.
func TestBewaarToontWaarde(t *testing.T) {
	caps := alleCaps(t)
	p := nieuweProvider()
	pg := start(t, p, caps, "toets")
	for _, a := range pg.Actions {
		if !strings.HasPrefix(a.ID, "bewaar:") {
			continue
		}
		vals := waarden(pg, a)
		out := doe(t, p, caps, pg, a.ID, vals)
		pg = out.Frame.Page
		gevonden := 0
		for _, b := range pg.Blocks {
			naam, _ := b.Props["name"].(string)
			if w, ok := vals[naam]; ok && b.Type == typeInput {
				gevonden++
				if b.Props["value"] != w {
					t.Errorf("%s: waarde %v, verwacht %v", naam, b.Props["value"], w)
				}
			}
		}
		if gevonden != len(vals) {
			t.Errorf("%s: %d van %d vakjes gevonden", a.ID, gevonden, len(vals))
		}
	}
}

// onderwerp is het subject van een submit van a: het formulier, of het blok
// of de markup van de scope.
func onderwerp(a halyard.Action) string {
	if a.Form != "" {
		return a.Form
	}
	if a.Scope.Target != nil {
		return a.Scope.Target.ID
	}
	return ""
}

func TestMd(t *testing.T) {
	for in, uit := range map[string]string{
		"Niet goed. Kies een ander antwoord!":    "Niet goed. Kies een ander antwoord!",
		"a*b_c [x](/y) <b>":                      `a\*b\_c \[x\](/y) \<b\>`,
		"# kop\n- lijst\n  12. nummer\n> citaat": "\\# kop\n\\- lijst\n  12\\. nummer\n\\> citaat",
		"2.5 cm en 3-4":                          "2.5 cm en 3-4",
		"--- en a <!-- b --> c":                  `\-\-\- en a \<!\-\- b \-\-\> c`,
		"a\r# b\u2028- c\u0085> d\u2029e":        "a\n\\# b\n\\- c\n\\> d\ne",
	} {
		if got := md(in); got != uit {
			t.Errorf("md(%q) = %q, verwacht %q", in, got, uit)
		}
	}
}

// Het langste antwoord (open vraag, 2000 tekens) met alleen escape-tekens:
// md blijft lineair en hoogstens twee keer zo lang.
func TestMdGrootsteInvoer(t *testing.T) {
	for _, in := range []string{strings.Repeat("-", 2000), strings.Repeat("<!--", 500), strings.Repeat(" #", 1000)} {
		start := time.Now()
		uit := md(in)
		if d := time.Since(start); d > 50*time.Millisecond {
			t.Errorf("md van %d tekens duurde %v", len([]rune(in)), d)
		}
		if len(uit) > 2*len(in) {
			t.Errorf("md maakt %d bytes van %d", len(uit), len(in))
		}
	}
}

// Een meerkeuzevraag is een radio met een letter per optie. In een toets
// heeft ze geen Controleer; een letter die niet getoond wordt, of een optie
// als tekst, wordt geweigerd.
func TestMeerkeuzeRadio(t *testing.T) {
	caps := alleCaps(t)
	p := nieuweProvider()
	pg := start(t, p, caps, "toets")
	var mc *halyard.Block
	for i := range pg.Blocks {
		if pg.Blocks[i].Props["input"] == vocab.InputRadio {
			mc = &pg.Blocks[i]
			break
		}
	}
	if mc == nil {
		t.Fatal("geen radio op de toetspagina")
	}
	naam := mc.Props["name"].(string)
	sleutel := strings.TrimSuffix(naam, "-"+toets.VeldAntwoord)
	if heeftActie(pg, actieControleer+":"+sleutel) {
		t.Error("meerkeuze in een toets heeft een Controleer-knop")
	}
	keuzes := mc.Props["choices"].([]halyard.Choice)
	for _, slecht := range []string{"z", keuzes[0].Label, "a,b"} {
		out := doe0(t, p, caps, pg, actieBewaar+":"+sleutel, map[string]any{naam: slecht})
		if out.Outcome != halyard.Refused {
			t.Errorf("%q: %s, verwacht refused", slecht, out.Outcome)
		}
	}
	out := doe(t, p, caps, pg, actieBewaar+":"+sleutel, map[string]any{naam: keuzes[1].Value})
	for _, b := range out.Frame.Page.Blocks {
		if b.Props["name"] == naam && b.Props["value"] != keuzes[1].Value {
			t.Errorf("waarde na bewaren %v, verwacht %q", b.Props["value"], keuzes[1].Value)
		}
	}
}

// Een meerkeuzevraag krijgt pas na het nakijken een oordeel per rondje:
// eerder zou het het antwoord verklappen. Dan staat het juiste rondje als
// goed en een fout gekozen rondje als fout.
func TestMeerkeuzeOordeel(t *testing.T) {
	caps := alleCaps(t)
	p := nieuweProvider()
	pg := start(t, p, caps, "toets")
	radios := func(pg *halyard.Page) []halyard.Block {
		var uit []halyard.Block
		for _, b := range pg.Blocks {
			if b.Props["input"] == vocab.InputRadio {
				uit = append(uit, b)
			}
		}
		return uit
	}
	oordeel := func(b halyard.Block) map[string]string {
		for _, d := range b.Decor {
			if d.Name == vocab.TypeVerdictV1 {
				uit := map[string]string{}
				for _, m := range d.Props["marks"].([]any) {
					m := m.(map[string]any)
					uit[m["key"].(string)] = m["mark"].(string)
				}
				return uit
			}
		}
		return nil
	}
	mc := radios(pg)
	if len(mc) == 0 {
		t.Fatal("geen radio op de toetspagina")
	}
	naam := mc[0].Props["name"].(string)
	sleutel := strings.TrimSuffix(naam, "-"+toets.VeldAntwoord)
	keuzes := mc[0].Props["choices"].([]halyard.Choice)
	pg = doe(t, p, caps, pg, actieBewaar+":"+sleutel, map[string]any{naam: keuzes[0].Value}).Frame.Page
	for _, b := range radios(pg) {
		if oordeel(b) != nil {
			t.Fatalf("%s heeft een oordeel voor het nakijken", b.ID)
		}
	}
	pg = doe(t, p, caps, pg, "nakijken", nil).Frame.Page
	for _, b := range radios(pg) {
		o := oordeel(b)
		goed := 0
		for _, m := range o {
			if m == vocab.MarkCorrect {
				goed++
			}
		}
		if goed != 1 || b.Props["readonly"] != true {
			t.Errorf("%s na nakijken: oordeel %v, readonly %v", b.ID, o, b.Props["readonly"])
		}
		if b.Props["name"] == naam && o[keuzes[0].Value] == "" {
			t.Errorf("gekozen %q heeft geen oordeel: %v", keuzes[0].Value, o)
		}
	}
	for _, b := range radios(start(t, p, baseCaps(t), "toets")) {
		if oordeel(b) != nil {
			t.Errorf("oordeel zonder verdict@1 in de caps")
		}
	}
}

// doe0 stuurt een submit zoals een vijandige client: zonder de controle van
// de client en zonder te eisen dat hij lukt.
func doe0(t *testing.T, p *Provider, caps manifest.Caps, pg *halyard.Page, actie string, vals map[string]any) *halyard.Outcome {
	t.Helper()
	for _, a := range pg.Actions {
		if a.ID == actie {
			sub := &halyard.Submit{Path: pg.Path, Position: pg.Position, Action: actie, Subject: onderwerp(a), Values: vals}
			out, err := p.Submit(context.Background(), sub, caps)
			if err != nil {
				t.Fatalf("%s %s: %v", pg.Path, actie, err)
			}
			return out
		}
	}
	t.Fatalf("%s: geen actie %q", pg.Path, actie)
	return nil
}

// Een letter hoort bij de plek in q.Opties. Na een uitgesloten optie
// wijzen de andere letters nog naar dezelfde optie, en de uitgesloten
// letter wordt geweigerd.
func TestMeerkeuzeLetters(t *testing.T) {
	q := &toets.Instantie{Soort: toets.MC, Opties: []string{"rood", "groen", "blauw"}}
	v := &sessie.Vraag{Uitgesloten: []string{"groen"}}
	letters, opties := mcKeuzes(q, v)
	if strings.Join(letters, ",") != "a,c" || strings.Join(opties, ",") != "rood,blauw" {
		t.Fatalf("keuzes %v %v", letters, opties)
	}
	if w, err := mcTekst(q, v, "c"); err != nil || w != "blauw" {
		t.Errorf("c: %q %v", w, err)
	}
	if _, err := mcTekst(q, v, "b"); err == nil {
		t.Error("uitgesloten letter b geaccepteerd")
	}
	if w, err := mcTekst(q, v, ""); err != nil || w != "" {
		t.Errorf("leeg: %q %v", w, err)
	}
	if mcLetter(q, "blauw") != "c" || mcLetter(q, "paars") != "" || mcLetter(q, "") != "" {
		t.Error("mcLetter")
	}
	if mcCode(25) != "z" || mcCode(26) != "27" {
		t.Error("mcCode")
	}
}
