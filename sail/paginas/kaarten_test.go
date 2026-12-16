package paginas

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	halyard "github.com/vloothuis-lieuwes/halyard/go"

	"github.com/vloothuis/alexander-school/sail/leerdata"
	"github.com/vloothuis/alexander-school/sail/sessie"
	"github.com/vloothuis/alexander-school/sail/toets"
)

func kaartenVan(t *testing.T, p *Provider) map[string]leerdata.Kaart {
	t.Helper()
	g, err := p.lees(alsAnna)
	if err != nil {
		t.Fatal(err)
	}
	return g.Kaarten
}

// eerder bewaart een keuze van een aantal dagen geleden.
func eerder(t *testing.T, p *Provider, begrip string, dagen int, wist bool) {
	t.Helper()
	ik, err := p.ik(alsAnna)
	if err != nil {
		t.Fatal(err)
	}
	dag := leerdata.Dag(time.Now().AddDate(0, 0, -dagen))
	if _, err := ik.BewaarKaarten(alsAnna, ik.Telling(), []leerdata.Keuze{{Begrip: begrip, Dag: dag, Wist: wist}}); err != nil {
		t.Fatal(err)
	}
}

func rondeVan(t *testing.T, p *Provider, pad string) *sessie.Sessie {
	t.Helper()
	s := p.Opslag.Haal(strings.TrimPrefix(pad, "/sessie/"), "usr_anna")
	if s == nil {
		t.Fatal("geen sessie")
	}
	return s
}

func TestKaartenMetLogin(t *testing.T) {
	p, _ := metLogin(t)
	caps := webCaps(t)
	for _, d := range []int{3, 2} {
		eerder(t, p, "BG-1", d, true)
	}
	pg := startAls(t, alsAnna, p, caps, "kaarten")
	k := rondeVan(t, p, pg.Path).Kaart
	if k.Stand["BG-1"].Bakje != 2 || k.Alle[k.Stapel[0]].ID != "BG-2" {
		t.Errorf("de ronde begint niet met de bewaarde stand: %+v", k)
	}
	if heeftActie(pg, "wis") || !strings.Contains(alsJSON(t, pg), "telt pas een volgende dag weer") {
		t.Error("de pagina past niet bij login")
	}
	voor := haalAls(t, alsAnna, p, caps, padVoortgang).Position

	// Twee rondes op één dag: elke kaart stijgt één keer.
	for range 2 {
		for range 2 {
			pg = doeAls(t, alsAnna, p, caps, pg, "wist", nil).Frame.Page
		}
		pg = doeAls(t, alsAnna, p, caps, pg, "ronde", nil).Frame.Page
	}
	if b := kaartenVan(t, p); b["BG-1"].Bakje != 3 || b["BG-2"].Bakje != 1 {
		t.Errorf("%+v", b)
	}
	if !strings.Contains(alsJSON(t, pg), "1 van 2 begrippen goed gekend") {
		t.Error("de ronde telt anders dan de opslag")
	}

	// Alleen flashcards: toch staat er iets op elk scherm.
	scherm := alsJSON(t, haalAls(t, alsAnna, p, caps, padVoortgang))
	if !strings.Contains(scherm, "1 van 2 flashcards goed gekend") {
		t.Errorf("voortgang: %s", scherm)
	}
	if s := alsJSON(t, haalAls(t, alsAnna, p, caps, padGegevens)); !strings.Contains(s, "0 antwoorden en 2 flashcards") {
		t.Errorf("gegevens: %s", s)
	}
	var uit export
	b, err := p.Export(alsAnna)
	if err != nil || json.Unmarshal(b, &uit) != nil || len(uit.Flashcards) != 2 || uit.Flashcards[0].Begrip != "eicel" || uit.Flashcards[0].Bakje != 3 {
		t.Errorf("download: %s %v", b, err)
	}

	// "Nog niet" wijzigt alleen een bakje, en toch ook de positie.
	midden := haalAls(t, alsAnna, p, caps, padVoortgang).Position
	doeAls(t, alsAnna, p, caps, pg, "niet", nil)
	if na := haalAls(t, alsAnna, p, caps, padVoortgang).Position; midden == voor || na == midden {
		t.Errorf("posities %s, %s, %s", voor, midden, na)
	}
}

func TestKaartenNaEenFout(t *testing.T) {
	p, pad := metLogin(t)
	caps := webCaps(t)
	eerder(t, p, "BG-1", 1, true)
	db, err := sql.Open("sqlite", pad)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("ALTER TABLE kaart RENAME TO kapot"); err != nil {
		t.Fatal(err)
	}
	pg := startAls(t, alsAnna, p, caps, "kaarten")
	if !strings.Contains(alsJSON(t, pg), "kon niet geladen worden") {
		t.Error("geen melding bij het begin")
	}
	k := rondeVan(t, p, pg.Path).Kaart
	eerste := k.Alle[k.Stapel[0]].ID
	for _, actie := range []string{"wist", "wist", "ronde", "wist", "niet"} {
		pg = doeAls(t, alsAnna, p, caps, pg, actie, nil).Frame.Page
	}
	if !strings.Contains(alsJSON(t, pg), "wordt nu niet bewaard") || len(k.Open) != 2 {
		t.Errorf("melding of open keuzes: %+v", k.Open)
	}
	if _, err := db.Exec("ALTER TABLE kapot RENAME TO kaart"); err != nil {
		t.Fatal(err)
	}
	pg = doeAls(t, alsAnna, p, caps, pg, "andersom", nil).Frame.Page
	if s := alsJSON(t, pg); strings.Contains(s, "niet bewaard") || strings.Contains(s, "niet geladen") || k.Open != nil {
		t.Error("de melding of een keuze blijft staan")
	}
	b, nul := kaartenVan(t, p), 0
	for _, x := range b {
		if x.Bakje == 0 {
			nul++
		}
	}
	if len(b) != 2 || nul != 1 || k.Stand[eerste] != b[eerste] {
		t.Errorf("%s eerst: %+v, sessie %+v", eerste, b, k.Stand)
	}
}

// Een open keuze van voor het wissen komt niet terug, ook niet na "Nog een
// ronde".
func TestWissenTijdensRonde(t *testing.T) {
	p, _ := metLogin(t)
	caps := webCaps(t)
	pg := startAls(t, alsAnna, p, caps, "kaarten")
	s := rondeVan(t, p, pg.Path)
	doeAls(t, alsAnna, p, caps, pg, "wist", nil)
	s.Kaart.Volgende(true, p.vandaag())
	doeAls(t, alsAnna, p, caps, haalAls(t, alsAnna, p, caps, padGegevens), actieWis, nil)
	nieuweRonde(s.Kaart, p.vandaag())
	if err := p.legVast(alsAnna, s); err != nil || len(kaartenVan(t, p)) != 0 || !s.NietBewaard {
		t.Errorf("een oude ronde bewaart na het wissen: %v", err)
	}
}

func TestOpenKeuzes(t *testing.T) {
	k := &sessie.Kaarten{Bewaart: true, Stand: map[string]leerdata.Kaart{}, Alle: []toets.Begrip{{ID: "BG-1"}}}
	for _, c := range []struct {
		dag  string
		wist bool
	}{{"2026-12-14", false}, {"2026-12-14", true}, {"2026-12-15", true}} {
		k.Stapel = []int{0}
		k.Volgende(c.wist, c.dag)
	}
	wil := []leerdata.Keuze{{Begrip: "BG-1", Dag: "2026-12-14"}, {Begrip: "BG-1", Dag: "2026-12-15", Wist: true}}
	if !slices.Equal(k.Open, wil) || k.Stand["BG-1"].Bakje != 1 {
		t.Errorf("%+v %+v", k.Open, k.Stand)
	}
}

func TestVolgordeVanRonde(t *testing.T) {
	k := &sessie.Kaarten{Alle: []toets.Begrip{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}},
		Stand: map[string]leerdata.Kaart{"a": {Bakje: 0, Gezien: "2026-12-15"}, "b": {Bakje: 4, Gezien: "2026-12-14"}, "c": {Bakje: 1, Gezien: "2026-12-14"}, "d": {Bakje: 1, Gezien: "2026-12-15"}}}
	nieuweRonde(k, "2026-12-15")
	if !slices.Equal(k.Stapel, []int{2, 1, 0, 3}) {
		t.Errorf("stapel %v", k.Stapel)
	}
}

// Een begrip hoeft geen onderdeel te hebben. Twee toetsen met zulke
// begrippen geven nog steeds een geldige pagina.
func TestLosseFlashcards(t *testing.T) {
	p, _ := metLogin(t)
	cat := testToets()
	twee := *cat.Toetsen[0]
	twee.ID, twee.Onderdelen = "TS-2", []*toets.Onderdeel{{ID: "OD-9", Titel: "Leeg deel", Sleutel: "leeg"}}
	twee.Begrippen = []*toets.Begrip{{ID: "BG-9", Term: "los"}}
	cat.Toetsen = append(cat.Toetsen, &twee)
	p.Catalogus = func(context.Context) (*toets.Catalogus, error) { return cat, nil }
	eerder(t, p, "BG-1", 1, true)
	eerder(t, p, "BG-9", 1, true)
	s := alsJSON(t, haalAls(t, alsAnna, p, webCaps(t), padVoortgang))
	if strings.Count(s, "Overige flashcards") != 2 || strings.Contains(s, "Leeg deel") {
		t.Errorf("%s", s)
	}
}

// Wist de leerling terwijl een ronde ontstaat, dan blijft die ronde niet
// bestaan.
func TestWissenTijdensStart(t *testing.T) {
	p, _ := metLogin(t)
	caps := webCaps(t)
	eerder(t, p, "BG-1", 1, true)
	cat := testToets()
	start := haalAls(t, alsAnna, p, caps, "/toets/TS-1")
	p.naLaden = func() {
		ik, _ := p.ik(alsAnna)
		if err := ik.Wis(alsAnna); err != nil {
			t.Error(err)
		}
	}
	out, err := p.start(alsAnna, cat.Toetsen[0], &halyard.Submit{Path: start.Path, Position: start.Position, Action: "start",
		Values: map[string]any{"modus": "kaarten", "delen": []any{"alles"}, "max": "0", "code": ""}})
	if err != nil || out.Outcome != halyard.Refused || out.To != "" {
		t.Errorf("%+v %v", out, err)
	}
}
