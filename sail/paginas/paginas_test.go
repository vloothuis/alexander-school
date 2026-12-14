package paginas

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/vloothuis-lieuwes/halyard-components/go/vocab"
	halyard "github.com/vloothuis-lieuwes/halyard/go"
	"github.com/vloothuis-lieuwes/halyard/go/domain/manifest"
	"github.com/vloothuis-lieuwes/halyard/go/server"

	"github.com/vloothuis/alexander-school/sail/leerdata"
	"github.com/vloothuis/alexander-school/sail/leerling"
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
	t := &toets.Toets{ID: "TS-1", Titel: "Test", Periode: "Periode 2", Script: "test", Tekens: []string{"é", "ç"}, Onderdelen: []*toets.Onderdeel{o},
		Begrippen: []*toets.Begrip{{ID: "BG-1", Term: "eicel", Uitleg: "Vrouwelijke geslachtscel."},
			{ID: "BG-2", Term: "zaadcel", Uitleg: "Mannelijke geslachtscel.", Figuur: "test-zaad"}}}
	return &toets.Catalogus{Toetsen: []*toets.Toets{t}}
}

// niemand is de context van een verzoek zonder login.
var niemand = leerling.Met(context.Background(), leerling.Leerling{})

func nieuweProvider() *Provider {
	cat := testToets()
	return &Provider{Catalogus: func(context.Context) (*toets.Catalogus, error) { return cat, nil },
		Opslag: sessie.NieuweOpslag(), Sommen: nepSommen{}}
}

// alleCaps zijn de caps van de webclient met halyard-components.
func alleCaps(t *testing.T) manifest.Caps {
	t.Helper()
	names := append(manifest.BaselineNames(), vocab.TypeTextV1, vocab.TypeToneV1, vocab.TypeSurfaceV1, vocab.TypeFlashcardV1, vocab.TypeVerdictV1, halyard.NavCap)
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
	return haalAls(t, niemand, p, caps, path)
}

func haalAls(t *testing.T, ctx context.Context, p *Provider, caps manifest.Caps, path string) *halyard.Page {
	t.Helper()
	pg, err := p.Page(ctx, path, caps)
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
	return doeAls(t, niemand, p, caps, pg, actie, vals)
}

func doeAls(t *testing.T, ctx context.Context, p *Provider, caps manifest.Caps, pg *halyard.Page, actie string, vals map[string]any) *halyard.Outcome {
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
	out, err := p.Submit(ctx, sub, caps)
	if err != nil {
		t.Fatalf("%s %s: %v", pg.Path, actie, err)
	}
	if out.Outcome != halyard.Stored {
		t.Fatalf("%s %s: %+v", pg.Path, actie, out.Refused)
	}
	if out.Frame != nil {
		controleerPagina(t, caps, out.Frame.Page)
		// Alleen een sessie telt door; een andere pagina krijgt een andere positie.
		if out.Frame.Position == pg.Position {
			t.Fatalf("%s %s: de positie blijft %s", pg.Path, actie, pg.Position)
		}
		if n, _ := strconv.Atoi(out.Frame.Position); strings.HasPrefix(pg.Path, "/sessie/") && n <= mustAtoi(pg.Position) {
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
					if strings.HasPrefix(a.ID, "bewaar:") && heeftActie(pg, "controleer:"+strings.TrimPrefix(a.ID, "bewaar:")) {
						pg = doe(t, p, caps, pg, a.ID, nil).Frame.Page
					}
				}
				// Elke meerkeuzevraag twee keer fout: alle oordelen op de pagina.
				for _, b := range radios(pg) {
					for _, l := range fouteLetters(b) {
						pg = kies(t, p, caps, pg, b, l)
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
					if mc := radios(pg); actie == "" && len(mc) == 1 {
						pg = kies(t, p, caps, pg, mc[0], juisteLetter(mc[0]))
						continue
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
		// Een gekozen antwoord bij meerkeuze wordt meteen nagekeken: zie
		// TestMeerkeuzeMeteenNagekeken.
		if !strings.HasPrefix(a.ID, "bewaar:") || !heeftActie(pg, "controleer:"+strings.TrimPrefix(a.ID, "bewaar:")) {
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

// radios geeft de meerkeuzevakjes van een pagina.
func radios(pg *halyard.Page) []halyard.Block {
	var uit []halyard.Block
	for _, b := range pg.Blocks {
		if b.Props["input"] == vocab.InputRadio {
			uit = append(uit, b)
		}
	}
	return uit
}

// radio geeft het vakje met de naam van b op pagina pg.
func radio(t *testing.T, pg *halyard.Page, b halyard.Block) halyard.Block {
	t.Helper()
	for _, x := range radios(pg) {
		if x.Props["name"] == b.Props["name"] {
			return x
		}
	}
	t.Fatalf("geen radio %v op de pagina", b.Props["name"])
	return halyard.Block{}
}

// sleutelVan is de sleutel ("q3") van de vraag van radio b.
func sleutelVan(b halyard.Block) string {
	return strings.TrimSuffix(b.Props["name"].(string), "-"+toets.VeldAntwoord)
}

// juist is de tekst van de goede optie van een meerkeuzevraag in testToets:
// VR-1, of VR-6, die bij een figuur een naam of een nummer vraagt.
func juist(b halyard.Block) string {
	figuur := map[string]string{"linksboven": "1", "rechtsboven": "2", "rechtsonder": "3"}
	for naam, nr := range figuur {
		if strings.Contains(b.Label, naam) {
			return nr
		}
		if strings.Contains(b.Label, "ummer "+nr) || strings.Contains(b.Label, "bij "+nr) {
			return naam
		}
	}
	return "12"
}

func juisteLetter(b halyard.Block) string {
	for _, k := range b.Props["choices"].([]halyard.Choice) {
		if k.Label == juist(b) {
			return k.Value
		}
	}
	return ""
}

// fouteLetters geeft de letters van de twee foute opties van b.
func fouteLetters(b halyard.Block) []string {
	var uit []string
	for _, k := range b.Props["choices"].([]halyard.Choice) {
		if k.Label != juist(b) {
			uit = append(uit, k.Value)
		}
	}
	return uit
}

// optie is de tekst van de optie met letter l.
func optie(b halyard.Block, l string) string {
	for _, k := range b.Props["choices"].([]halyard.Choice) {
		if k.Value == l {
			return k.Label
		}
	}
	return ""
}

func keuze(b halyard.Block, letter string) map[string]any {
	return map[string]any{b.Props["name"].(string): letter}
}

// kies kiest een antwoord bij radio b en geeft de nieuwe pagina.
func kies(t *testing.T, p *Provider, caps manifest.Caps, pg *halyard.Page, b halyard.Block, letter string) *halyard.Page {
	t.Helper()
	return doe(t, p, caps, pg, actieBewaar+":"+sleutelVan(b), keuze(b, letter)).Frame.Page
}

// feedbackVan geeft het feedbackblok van de vraag van radio b, of nil.
func feedbackVan(pg *halyard.Page, b halyard.Block) *halyard.Block {
	for i := range pg.Blocks {
		if pg.Blocks[i].ID == sleutelVan(b)+":fb" {
			return &pg.Blocks[i]
		}
	}
	return nil
}

// oordeelVan geeft het oordeel (verdict@1) van b, per letter.
func oordeelVan(b halyard.Block) map[string]string {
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

func alsJSON(t *testing.T, x any) string {
	t.Helper()
	b, err := json.Marshal(x)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// startMC start een sessie en geeft de pagina met een meerkeuzevraag, in de
// oefenmodus eventueel na andere vragen.
func startMC(t *testing.T, p *Provider, caps manifest.Caps, modus string) (*halyard.Page, halyard.Block) {
	t.Helper()
	pg := start(t, p, caps, modus)
	for range 50 {
		if mc := radios(pg); len(mc) > 0 {
			return pg, mc[0]
		}
		actie := "volgende"
		for _, a := range pg.Actions {
			if strings.HasPrefix(a.ID, "controleer:") {
				actie = a.ID
			}
		}
		pg = doe(t, p, caps, pg, actie, nil).Frame.Page
	}
	t.Fatal("geen meerkeuzevraag")
	return nil, halyard.Block{}
}

// geweigerd eist dat een submit geweigerd is met deze code en dat de pagina
// daarna hetzelfde is als pg: het kostte niets.
func geweigerd(t *testing.T, p *Provider, caps manifest.Caps, pg *halyard.Page, out *halyard.Outcome, code, detail string) {
	t.Helper()
	if out.Outcome != halyard.Refused || out.Refused[0].Code != code || !strings.Contains(out.Refused[0].Detail, detail) {
		t.Errorf("uitkomst %s %+v, verwacht %s %q", out.Outcome, out.Refused, code, detail)
	}
	if nu := haalPagina(t, p, caps, pg.Path); alsJSON(t, nu) != alsJSON(t, pg) {
		t.Errorf("de pagina is veranderd na een geweigerde submit")
	}
}

// Een meerkeuzevraag is een radio met een letter per optie, met de vraag als
// naam. Ze heeft in geen modus een Controleer. Een letter die niet bestaat,
// of een optie als tekst, wordt geweigerd.
func TestMeerkeuzeRadio(t *testing.T) {
	caps := alleCaps(t)
	for _, modus := range []string{"toets", "oefen"} {
		p := nieuweProvider()
		pg, mc := startMC(t, p, caps, modus)
		if heeftActie(pg, actieControleer+":"+sleutelVan(mc)) {
			t.Errorf("%s: meerkeuze heeft een Controleer-knop", modus)
		}
		if !strings.Contains(mc.Label, "?") {
			t.Errorf("%s: radio %s heet %q, verwacht de vraag", modus, mc.ID, mc.Label)
		}
		bewaar := actieBewaar + ":" + sleutelVan(mc)
		for _, slecht := range []string{"z", optie(mc, "a"), "a,b"} {
			geweigerd(t, p, caps, pg, doe0(t, p, caps, pg, bewaar, keuze(mc, slecht)), halyard.CodeInvalid, "Kies een van de antwoorden.")
		}
		// Leeg is geen antwoord: het kost geen poging.
		pg = kies(t, p, caps, pg, mc, "")
		if feedbackVan(pg, mc) != nil {
			t.Errorf("%s: een leeg antwoord is nagekeken", modus)
		}
	}
}

// Kiezen is nakijken, in beide modi: goed is meteen klaar, een tweede goede
// keuze telt voor de helft, en twee keer fout is ook klaar.
func TestMeerkeuzeMeteenNagekeken(t *testing.T) {
	caps := alleCaps(t)
	for _, modus := range []string{"toets", "oefen"} {
		for naam, c := range map[string]struct {
			keuzes func(halyard.Block) []string
			kop    string
			tekst  string
		}{
			"goed":      {func(b halyard.Block) []string { return []string{juisteLetter(b)} }, "✔ Goed!", ""},
			"fout goed": {func(b halyard.Block) []string { return []string{fouteLetters(b)[0], juisteLetter(b)} }, "✔ Goed!", "0,5 van 1 punt"},
			"fout fout": {fouteLetters, "✘ Fout.", "0 van 1 punt"},
		} {
			t.Run(modus+" "+naam, func(t *testing.T) {
				p := nieuweProvider()
				pg, mc := startMC(t, p, caps, modus)
				letters := c.keuzes(mc)
				for i, l := range letters {
					pg = kies(t, p, caps, pg, mc, l)
					b, klaar := radio(t, pg, mc), i == len(letters)-1
					if (b.Props["readonly"] == true) != klaar || heeftActie(pg, actieBewaar+":"+sleutelVan(mc)) == klaar {
						t.Errorf("na keuze %d: readonly %v, verwacht klaar %v", i+1, b.Props["readonly"], klaar)
					}
					if n := len(b.Props["choices"].([]halyard.Choice)); n != 3 {
						t.Errorf("na keuze %d: %d opties in beeld, verwacht 3", i+1, n)
					}
				}
				fb := feedbackVan(pg, mc)
				if fb == nil || fb.Label != c.kop || !strings.Contains(alsJSON(t, fb.Props), c.tekst) {
					t.Errorf("feedback %+v, verwacht %q met %q", fb, c.kop, c.tekst)
				}
				// Een late klik verandert niets.
				sub := &halyard.Submit{Path: pg.Path, Position: pg.Position, Action: actieBewaar + ":" + sleutelVan(mc),
					Subject: sleutelVan(mc) + ":form", Values: keuze(mc, "a")}
				out, err := p.Submit(niemand, sub, caps)
				if err != nil {
					t.Fatal(err)
				}
				geweigerd(t, p, caps, pg, out, halyard.CodeUnknownAction, "Deze vraag is al nagekeken.")
			})
		}
	}
}

// Na de eerste foute keuze staat het juiste antwoord nergens op de pagina:
// niet in het oordeel, niet in tekst en niet in de props. De opties zelf
// zijn alle drie gelijk.
func TestMeerkeuzeVerklaptNiets(t *testing.T) {
	for capsNaam, caps := range map[string]manifest.Caps{"alle": alleCaps(t), "basis": baseCaps(t)} {
		for _, modus := range []string{"toets", "oefen"} {
			t.Run(capsNaam+" "+modus, func(t *testing.T) {
				p := nieuweProvider()
				pg, mc := startMC(t, p, caps, modus)
				fout := fouteLetters(mc)[0]
				pg = kies(t, p, caps, pg, mc, fout)
				b := radio(t, pg, mc)
				if o := oordeelVan(b); capsNaam == "alle" && (len(o) != 1 || o[fout] != vocab.MarkIncorrect) {
					t.Errorf("oordeel %v, verwacht alleen %s fout", o, fout)
				}
				if b.Props["value"] != "" || b.Props["readonly"] == true {
					t.Errorf("waarde %v, readonly %v", b.Props["value"], b.Props["readonly"])
				}
				if alsJSON(t, b.Props["choices"]) != alsJSON(t, mc.Props["choices"]) {
					t.Errorf("opties %v, verwacht %v", b.Props["choices"], mc.Props["choices"])
				}
				fb := feedbackVan(pg, mc)
				if fb == nil || !strings.Contains(alsJSON(t, fb.Props), "Jij koos: "+optie(mc, fout)) {
					t.Fatalf("feedback noemt het gekozen antwoord niet: %+v", fb)
				}
				// Alles van de vraag, zonder de opties.
				delete(b.Props, "choices")
				var alles []string
				for _, x := range pg.Blocks {
					if strings.HasPrefix(x.ID, sleutelVan(mc)+":") {
						alles = append(alles, alsJSON(t, x))
					}
				}
				tekst := strings.Join(alles, "\n")
				for _, lek := range []string{`:"` + juist(mc) + `"`, " " + juist(mc), "*" + juist(mc), "uiste antwoord", "Uitleg", "Twaalf", `"` + vocab.MarkCorrect + `"`,
					`"key":"` + juisteLetter(mc) + `"`} {
					if strings.Contains(strings.ReplaceAll(tekst, alsJSON(t, mc.Label), ""), lek) {
						t.Errorf("%q staat op de pagina: %s", lek, tekst)
					}
				}
			})
		}
	}
}

// Een antwoord dat al fout bleek, wordt geweigerd en kost geen poging.
func TestMeerkeuzeAlGeprobeerd(t *testing.T) {
	caps := alleCaps(t)
	for _, modus := range []string{"toets", "oefen"} {
		p := nieuweProvider()
		pg, mc := startMC(t, p, caps, modus)
		fout := fouteLetters(mc)[0]
		pg = kies(t, p, caps, pg, mc, fout)
		out := doe0(t, p, caps, pg, actieBewaar+":"+sleutelVan(mc), keuze(mc, fout))
		geweigerd(t, p, caps, pg, out, halyard.CodeInvalid, "Dit antwoord heb je al geprobeerd. Kies een ander antwoord.")
		if out.Refused[0].Path != "/values/"+mc.Props["name"].(string) {
			t.Errorf("probleem bij %q", out.Refused[0].Path)
		}
		pg = kies(t, p, caps, pg, mc, juisteLetter(mc))
		if fb := feedbackVan(pg, mc); fb.Label != "✔ Goed!" {
			t.Errorf("%s: de tweede kans is weg: %q", modus, fb.Label)
		}
	}
}

// Een submit van een pagina van voor de eerste poging gebruikt de tweede
// poging niet: een tweede snelle klik, of dezelfde submit nog een keer na
// een verloren antwoord. Andere vragen hoeven niet opnieuw.
func TestMeerkeuzeVerouderd(t *testing.T) {
	caps := alleCaps(t)
	p := nieuweProvider()
	oud := start(t, p, caps, "toets")
	mc := radios(oud)
	bewaar := actieBewaar + ":" + sleutelVan(mc[0])
	fout := fouteLetters(mc[0])
	nu := kies(t, p, caps, oud, mc[0], fout[0])
	for naam, letter := range map[string]string{"zelfde antwoord": fout[0], "ander fout antwoord": fout[1], "goed antwoord": juisteLetter(mc[0]), "leeg": ""} {
		for _, positie := range []string{oud.Position, "", "x", "-1", "1e9"} {
			t.Run(naam+" "+positie, func(t *testing.T) {
				pg := *oud
				pg.Position = positie
				out := doe0(t, p, caps, &pg, bewaar, keuze(mc[0], letter))
				geweigerd(t, p, caps, nu, out, halyard.CodeStale, "Je vorige antwoord is al nagekeken. Kies opnieuw.")
				if out.Refused[0].Path != "/values/"+mc[0].Props["name"].(string) {
					t.Errorf("probleem bij %q", out.Refused[0].Path)
				}
			})
		}
	}
	// Een oude positie mag bij een vraag zonder poging.
	if out := doe0(t, p, caps, oud, actieBewaar+":"+sleutelVan(mc[1]), keuze(mc[1], juisteLetter(mc[1]))); out.Outcome != halyard.Stored {
		t.Errorf("eerste poging van een andere vraag: %+v", out.Refused)
	}
	// De positie vlak na de eerste poging is niet oud, ook niet als de pagina
	// daarna veranderde.
	if out := doe0(t, p, caps, nu, bewaar, keuze(mc[0], fout[1])); out.Outcome != halyard.Stored {
		t.Errorf("tweede poging: %+v", out.Refused)
	}
}

// Als de vraag klaar is, heeft elk geprobeerd antwoord het oordeel fout en
// het juiste goed. Een client zonder verdict@1 krijgt geen oordeel.
func TestMeerkeuzeOordeel(t *testing.T) {
	caps := alleCaps(t)
	p := nieuweProvider()
	pg := start(t, p, caps, "toets")
	mc := radios(pg)
	for _, b := range mc {
		if oordeelVan(b) != nil {
			t.Fatalf("%s heeft een oordeel voor het nakijken", b.ID)
		}
	}
	for _, l := range fouteLetters(mc[0]) {
		pg = kies(t, p, caps, pg, mc[0], l)
	}
	if oordeelVan(radio(t, pg, mc[1])) != nil {
		t.Error("een andere vraag heeft een oordeel")
	}
	pg = doe(t, p, caps, pg, "nakijken", nil).Frame.Page
	f := fouteLetters(mc[0])
	for i, verwacht := range []map[string]string{
		{f[0]: vocab.MarkIncorrect, f[1]: vocab.MarkIncorrect, juisteLetter(mc[0]): vocab.MarkCorrect},
		{juisteLetter(mc[1]): vocab.MarkCorrect}, // niet beantwoord
	} {
		b := radio(t, pg, mc[i])
		if o := oordeelVan(b); !maps.Equal(o, verwacht) || b.Props["readonly"] != true {
			t.Errorf("%s: oordeel %v, readonly %v, verwacht %v", b.ID, o, b.Props["readonly"], verwacht)
		}
	}
	if fb := feedbackVan(pg, mc[1]); fb.Label != "✘ Niet beantwoord." {
		t.Errorf("lege vraag: %q", fb.Label)
	}

	basis := baseCaps(t)
	pg, b := startMC(t, p, basis, "toets")
	pg = kies(t, p, basis, pg, b, fouteLetters(b)[0])
	if oordeelVan(radio(t, pg, b)) != nil {
		t.Error("oordeel zonder verdict@1 in de caps")
	}
}

// Nakijken na één foute keuze: de feedback noemt die keuze. Er was geen
// tweede poging, dus daar staat niets over.
func TestNakijkenNaEenFouteKeuze(t *testing.T) {
	caps := alleCaps(t)
	p := nieuweProvider()
	pg := start(t, p, caps, "toets")
	mc := radios(pg)[0]
	fout := fouteLetters(mc)[0]
	pg = kies(t, p, caps, pg, mc, fout)
	pg = doe(t, p, caps, pg, "nakijken", nil).Frame.Page
	fb := feedbackVan(pg, mc)
	tekst := alsJSON(t, fb.Props)
	if fb.Label != "✘ Fout." || !strings.Contains(tekst, "Jij koos: "+optie(mc, fout)) || strings.Contains(tekst, "Tweede poging") {
		t.Errorf("feedback %q: %s", fb.Label, tekst)
	}
	if o := oordeelVan(radio(t, pg, mc)); !maps.Equal(o, map[string]string{fout: vocab.MarkIncorrect, juisteLetter(mc): vocab.MarkCorrect}) {
		t.Errorf("oordeel %v", o)
	}
}

// Elke vraag is een formulier met de vraag als titel. Een vakje heet naar
// wat erin moet, of naar de vraag. Woorden als "Meerkeuze" en "Jouw
// antwoord" staan er niet.
func TestVraagZonderRuis(t *testing.T) {
	caps := alleCaps(t)
	p := nieuweProvider()
	for _, modus := range []string{"toets", "oefen"} {
		pg := start(t, p, caps, modus)
		titels := map[string]string{}
		for _, m := range pg.Markup {
			if m.Kind == typeForm {
				titels[m.ID] = m.Label
			}
		}
		for _, b := range pg.Blocks {
			sleutel, _, _ := strings.Cut(b.ID, ":")
			soort := b.Props["input"]
			if (soort == vocab.InputRadio || soort == "longtext") && b.Label != titels[sleutel+":form"] {
				t.Errorf("%s: label %q, titel %q", b.ID, b.Label, titels[sleutel+":form"])
			}
		}
		for _, ruis := range []string{"eerkeuze", "Jouw antwoord", `"Antwoord"`, "open vraag", "koppelen"} {
			if strings.Contains(alsJSON(t, pg), ruis) {
				t.Errorf("%s: %q staat op de pagina", modus, ruis)
			}
		}
		if modus == "toets" && !strings.Contains(alsJSON(t, pg), "Gebruik vaktermen.") {
			t.Error("de open vraag zegt niet dat je vaktermen gebruikt")
		}
	}
}

// Het blok over de toetscode staat onderaan, ook na het nakijken, en toont
// nooit een pad. De link zit alleen in de actie "Kopieer link", en alleen
// als de client die actie kent.
func TestToetscodeOnderaan(t *testing.T) {
	// De catalogus van de vastgezette vocab kent copy@1 nog niet, dus deze
	// caps zijn met de hand gemaakt en de pagina's gaan niet door CheckPage.
	metKopie, err := manifest.NewCaps(append(manifest.BaselineNames(), vocab.TypeTextV1, vocab.TypeCopyV1)...)
	if err != nil {
		t.Fatal(err)
	}
	for naam, caps := range map[string]manifest.Caps{"kopie": metKopie, "alle": alleCaps(t), "basis": baseCaps(t)} {
		t.Run(naam, func(t *testing.T) {
			p := nieuweProvider()
			pad := start(t, p, alleCaps(t), "toets").Path
			for _, nagekeken := range []bool{false, true} {
				if nagekeken {
					doe(t, p, alleCaps(t), haalPagina(t, p, alleCaps(t), pad), "nakijken", nil)
				}
				pg, err := p.Page(niemand, pad, caps)
				if err != nil {
					t.Fatal(err)
				}
				info := pg.Blocks[len(pg.Blocks)-1]
				if info.ID != "info" || info.Label != "Probleem met een vraag?" || !strings.Contains(info.Props["text"].(string), "1234") {
					t.Errorf("laatste blok %+v", info)
				}
				if strings.Contains(alsJSON(t, pg.Blocks), "/toets/") {
					t.Error("een pad staat in de tekst")
				}
				var kopie *halyard.Action
				for i := range pg.Actions {
					if pg.Actions[i].Kind == vocab.TypeCopyV1 {
						kopie = &pg.Actions[i]
					}
				}
				if (kopie != nil) != (naam == "kopie") {
					t.Fatalf("actie kopieer: %+v", kopie)
				}
				if kopie == nil {
					continue
				}
				if kopie.Props["path"] != "/toets/TS-1?code=1234" || kopie.Props["text"] != "Test, toetscode 1234" || onderwerp(*kopie) != "info" {
					t.Errorf("actie %+v", kopie)
				}
				// De docent opent de link: de code staat ingevuld.
				st := haalPagina(t, p, alleCaps(t), kopie.Props["path"].(string))
				for _, b := range st.Blocks {
					if b.Props["name"] == "code" && b.Props["value"] != "1234" {
						t.Errorf("toetscode op het startscherm: %v", b.Props["value"])
					}
				}
			}
		})
	}
}

// Stoppen gaat terug naar het startscherm in plaats van er een scherm op te
// zetten. Zonder nav@1 is het een gewone open (core 10.1).
func TestStoppenGaatTerug(t *testing.T) {
	for naam, caps := range map[string]manifest.Caps{"nav": alleCaps(t), "basis": baseCaps(t)} {
		t.Run(naam, func(t *testing.T) {
			p := nieuweProvider()
			controle := func(pg *halyard.Page, id, naar string) {
				t.Helper()
				for _, a := range pg.Actions {
					if a.ID != id {
						continue
					}
					goed := a.Kind == halyard.KindOpen && a.To == naar && a.Until == ""
					if naam == "nav" {
						goed = a.Kind == halyard.KindDismiss && a.Until == naar && a.To == ""
					}
					if !goed {
						t.Errorf("%s %s: %+v", pg.Path, id, a)
					}
					return
				}
				t.Errorf("%s: geen actie %s", pg.Path, id)
			}
			for _, modus := range []string{"toets", "oefen", "kaarten"} {
				controle(start(t, p, caps, modus), "stop", "/toets/TS-1")
			}
			pg := doe(t, p, caps, start(t, p, caps, "toets"), "nakijken", nil).Frame.Page
			controle(pg, "stop", "/toets/TS-1")
			controle(pg, "nieuw", "/toets/TS-1")
			controle(haalPagina(t, p, caps, "/toets/TS-1?code=1234"), "terug", "/")
			controle(haalPagina(t, p, caps, "/sessie/"+strings.Repeat("a", 26)), "naarStart", "/")
		})
	}
}

// doe0 stuurt een submit zoals een vijandige client: zonder de controle van
// de client en zonder te eisen dat hij lukt.
func doe0(t *testing.T, p *Provider, caps manifest.Caps, pg *halyard.Page, actie string, vals map[string]any) *halyard.Outcome {
	t.Helper()
	for _, a := range pg.Actions {
		if a.ID == actie {
			sub := &halyard.Submit{Path: pg.Path, Position: pg.Position, Action: actie, Subject: onderwerp(a), Values: vals}
			out, err := p.Submit(niemand, sub, caps)
			if err != nil {
				t.Fatalf("%s %s: %v", pg.Path, actie, err)
			}
			return out
		}
	}
	t.Fatalf("%s: geen actie %q", pg.Path, actie)
	return nil
}

// Een letter hoort bij de plek in q.Opties. Na een fout antwoord blijven
// alle opties in beeld, maar het geprobeerde antwoord wordt geweigerd.
func TestMeerkeuzeLetters(t *testing.T) {
	q := &toets.Instantie{Soort: toets.MC, Opties: []string{"rood", "groen", "blauw"}}
	v := &sessie.Vraag{Uitgesloten: []string{"groen"}}
	letters, opties := mcKeuzes(q)
	if strings.Join(letters, ",") != "a,b,c" || strings.Join(opties, ",") != "rood,groen,blauw" {
		t.Fatalf("keuzes %v %v", letters, opties)
	}
	if w, err := mcTekst(q, v, "c"); err != nil || w != "blauw" {
		t.Errorf("c: %q %v", w, err)
	}
	if _, err := mcTekst(q, v, "b"); !errors.Is(err, errGeprobeerd) {
		t.Errorf("geprobeerde letter b: %v", err)
	}
	if _, err := mcTekst(q, v, "d"); err == nil || errors.Is(err, errGeprobeerd) {
		t.Errorf("onbekende letter d: %v", err)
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

// Alle manieren van werken staan tegelijk in beeld, ook de flashcards.
func TestStartschermToontAlleModi(t *testing.T) {
	p := nieuweProvider()
	pg := haalPagina(t, p, alleCaps(t), "/toets/TS-1")
	for _, b := range pg.Blocks {
		if b.ID != "in:modus" {
			continue
		}
		if b.Props["input"] != vocab.InputRadio || !strings.Contains(alsJSON(t, pg), "Flashcards: begrippen leren") {
			t.Errorf("in:modus: %v", b.Props)
		}
		return
	}
	t.Error("geen keuze van de modus")
}

// Een tweede tik op dezelfde kaart telt niet: elke beurt heeft een eigen
// blok-id. Ook een kaart die meteen terugkomt, krijgt een nieuw id.
func TestDubbeleTikOpKaart(t *testing.T) {
	for naam, caps := range map[string]manifest.Caps{"alle": alleCaps(t), "basis": baseCaps(t)} {
		for _, actie := range []string{"wist", "niet"} {
			t.Run(naam+" "+actie, func(t *testing.T) {
				p := nieuweProvider()
				pg := start(t, p, caps, "kaarten")
				var oud string
				for _, a := range pg.Actions {
					if a.ID == actie {
						oud = onderwerp(a)
					}
				}
				na := doe(t, p, caps, pg, actie, nil).Frame.Page
				for _, b := range na.Blocks {
					if b.ID == oud {
						t.Errorf("blok %s staat er nog", oud)
					}
				}
				out, err := p.Submit(niemand, &halyard.Submit{Path: pg.Path, Position: pg.Position, Action: actie, Subject: oud}, caps)
				if err != nil {
					t.Fatal(err)
				}
				if out.Outcome != halyard.Refused || out.Refused[0].Code != halyard.CodeUnknownAction {
					t.Errorf("tweede tik: %+v", out)
				}
				if nu := haalPagina(t, p, caps, pg.Path); nu.Position != na.Position {
					t.Errorf("de tweede tik veranderde de sessie: positie %s na %s", nu.Position, na.Position)
				}
			})
		}
	}
}

// Alleen invulvragen krijgen de tekenknoppen van de toets. Een som niet.
func TestTekenknoppen(t *testing.T) {
	pg := start(t, nieuweProvider(), alleCaps(t), "toets")
	n := 0
	for _, b := range pg.Blocks {
		if b.Props["input"] != vocab.InputKeys {
			continue
		}
		n++
		var w []string
		for _, c := range b.Props["choices"].([]halyard.Choice) {
			w = append(w, c.Value)
		}
		if err := vocab.CheckKeys(w); err != nil || strings.Join(w, " ") != "é ç" {
			t.Errorf("%s: %v, %v", b.ID, w, err)
		}
	}
	if n != 2 {
		t.Errorf("%d vakjes met knoppen, verwacht 2", n)
	}
}

// Elke vraag in een sessie kent haar id en dat van het onderdeel, ook in een
// nieuwe sessie met de foute vragen.
func TestVraagKentID(t *testing.T) {
	tt := testToets().Toetsen[0]
	for _, modus := range []sessie.Modus{sessie.ModusToets, sessie.ModusOefen} {
		s := &sessie.Sessie{Modus: modus, Code: 7, Delen: []string{"alles"}}
		if err := vul(s, tt, nepSommen{}); err != nil {
			t.Fatal(err)
		}
		vragen := s.Vragen
		if s.Oefen != nil {
			vragen = s.Oefen.Rij
		}
		gezien := map[string]bool{}
		for _, v := range vragen {
			if v.Item.OnderdeelID != "OD-1" || !strings.HasPrefix(v.Item.VraagID, "VR-") || gezien[v.Item.VraagID] {
				t.Errorf("%s: vraag %q, onderdeel %q", modus, v.Item.VraagID, v.Item.OnderdeelID)
			}
			gezien[v.Item.VraagID] = true
		}
	}
}

// Twee kaarten met dezelfde term hebben elk een eigen bakje.
func TestKaartOpID(t *testing.T) {
	k := &sessie.Kaarten{Stand: map[string]leerdata.Kaart{}, Stapel: []int{0, 1},
		Alle: []toets.Begrip{{ID: "BG-1", Term: "blad"}, {ID: "BG-2", Term: "blad"}}}
	k.Volgende(true, "")
	if k.Stand["BG-1"].Bakje != 1 || k.Stand["BG-2"].Bakje != 0 || k.Open != nil {
		t.Errorf("stand %v", k.Stand)
	}
}
