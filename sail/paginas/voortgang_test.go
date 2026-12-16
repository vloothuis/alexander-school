package paginas

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vloothuis-lieuwes/halyard-components/go/vocab"
	halyard "github.com/vloothuis-lieuwes/halyard/go"
	"github.com/vloothuis-lieuwes/halyard/go/domain/manifest"
	"github.com/vloothuis-lieuwes/halyard/go/server"

	"github.com/vloothuis/alexander-school/sail/leerdata"
	"github.com/vloothuis/alexander-school/sail/leerling"
	"github.com/vloothuis/alexander-school/sail/sessie"
	"github.com/vloothuis/alexander-school/sail/toets"
)

var (
	alsAnna = leerling.Met(context.Background(), leerling.Leerling{ID: "usr_anna", Mail: "anna@mail.test"})
	alsBram = leerling.Met(context.Background(), leerling.Leerling{ID: "usr_bram"})
)

// metLogin geeft een provider die bewaart, en het bestand van de database.
func metLogin(t *testing.T) (*Provider, string) {
	t.Helper()
	p, pad, project := nieuweProvider(), filepath.Join(t.TempDir(), "data", "leerdata.db"), t.TempDir()
	err := os.WriteFile(filepath.Join(project, "schema.yaml"), nil, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if p.Leerdata, err = leerdata.Open(context.Background(), pad, project); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.Leerdata.Sluit() })
	return p, pad
}

// webCaps zijn alleCaps met de caps van de nieuwe schermen.
func webCaps(t *testing.T) manifest.Caps {
	t.Helper()
	c, err := manifest.NewCaps(append(manifest.BaselineNames(), vocab.TypeTextV1, vocab.TypeToneV1, vocab.TypeSurfaceV1, vocab.TypeFlashcardV1,
		vocab.TypeVerdictV1, halyard.NavCap, vocab.TypeNavV1, vocab.TypeRecordV1, vocab.TypeDownloadV1)...)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func startAls(t *testing.T, ctx context.Context, p *Provider, caps manifest.Caps, modus string) *halyard.Page {
	t.Helper()
	out := doeAls(t, ctx, p, caps, haalAls(t, ctx, p, caps, "/toets/TS-1"), "start",
		map[string]any{"modus": modus, "delen": []any{"alles"}, "max": "0", "code": "1234"})
	if out.To == "" {
		t.Fatalf("start: %+v", out)
	}
	return haalAls(t, ctx, p, caps, out.To)
}

func rijen(t *testing.T, ctx context.Context, p *Provider) map[string]string {
	t.Helper()
	g, err := p.lees(ctx)
	if err != nil {
		t.Fatal(err)
	}
	uit := map[string]string{}
	for _, a := range g.Antwoorden {
		s := "leeg"
		if a.Score != nil {
			s = map[bool]string{true: "goed", false: "fout"}[*a.Score == 100]
		}
		uit[a.Vraag] = s
	}
	return uit
}

func TestPaginasMetLogin(t *testing.T) {
	for naam, caps := range map[string]func(*testing.T) manifest.Caps{"web": webCaps, "basis": baseCaps} {
		t.Run(naam, func(t *testing.T) {
			caps := caps(t)
			p, _ := metLogin(t)
			alles := func() string {
				var uit []string
				for _, pad := range []string{"/", padVoortgang, padVoortgang + "/TS-1", padGegevens, padMenu} {
					uit = append(uit, alsJSON(t, haalAls(t, alsAnna, p, caps, pad)))
				}
				return strings.Join(uit, "\n")
			}
			voor := alles()
			pg := startAls(t, alsAnna, p, caps, "toets")
			if g, _ := p.lees(alsAnna); g.Laatst != "" {
				t.Error("kijken en starten bewaart al iets")
			}
			doeAls(t, alsAnna, p, caps, pg, "nakijken", nil)
			na := alles()
			for _, w := range []string{"nog geen vragen of flashcards gemaakt", "Nog niet gemaakt", "niets over jou bewaard", "anna@mail.test", padUitloggen} {
				if !strings.Contains(voor, w) {
					t.Errorf("voor de toets ontbreekt %q", w)
				}
			}
			for _, w := range []string{"0 van 7 onderwerpen bekend", "maar niet gemaakt", "7 antwoorden en 0 flashcards", "0 van 2 flashcards goed gekend"} {
				if !strings.Contains(na, w) {
					t.Errorf("na de toets ontbreekt %q", w)
				}
			}
			if strings.Contains(na, "niets over jou bewaard") {
				t.Error("de pagina zegt dat er niets bewaard is")
			}
			if _, err := p.Page(alsAnna, padVoortgang+"/TS-WEG", caps); err != server.ErrNotFound {
				t.Errorf("onbekende toets: %v", err)
			}
		})
	}
	p := nieuweProvider()
	for _, pad := range []string{padVoortgang, padVoortgang + "/TS-1", padGegevens, padMenu} {
		if _, err := p.Page(niemand, pad, webCaps(t)); err != server.ErrNotFound {
			t.Errorf("%s zonder login: %v", pad, err)
		}
	}
	if s, _ := p.Shell(niemand); s.Menu != "" {
		t.Error("menu zonder login")
	}
}

// TestEerstePogingWordtBewaard: een foute keuze blijft fout, ook als de
// tweede goed is, en een lege vraag krijgt geen score.
func TestEerstePogingWordtBewaard(t *testing.T) {
	p, _ := metLogin(t)
	caps := webCaps(t)
	pg := startAls(t, alsAnna, p, caps, "toets")
	b := radios(pg)[0]
	s := p.Opslag.Haal(strings.TrimPrefix(pg.Path, "/sessie/"), "usr_anna")
	id := vraagVan(s, sleutelVan(b)).Item.VraagID
	pg = doeAls(t, alsAnna, p, caps, pg, actieBewaar+":"+sleutelVan(b), keuze(b, fouteLetters(b)[0])).Frame.Page
	if r := rijen(t, alsAnna, p); len(r) != 1 || r[id] != "fout" {
		t.Fatalf("na een foute keuze: %v", r)
	}
	b = radio(t, pg, b)
	pg = doeAls(t, alsAnna, p, caps, pg, actieBewaar+":"+sleutelVan(b), keuze(b, juisteLetter(b))).Frame.Page
	doeAls(t, alsAnna, p, caps, pg, "nakijken", nil)
	r := rijen(t, alsAnna, p)
	leeg := 0
	for _, x := range r {
		if x == "leeg" {
			leeg++
		}
	}
	if r[id] != "fout" || len(r) != 7 || leeg != 6 {
		t.Errorf("na nakijken: %v", r)
	}
	if r := rijen(t, alsBram, p); len(r) != 0 {
		t.Errorf("Bram: %v", r)
	}
}

// TestKapotteDatabase: de toets gaat door, en wat niet bewaard is, komt
// later alsnog, ook via "Alleen foute vragen opnieuw".
func TestKapotteDatabase(t *testing.T) {
	p, pad := metLogin(t)
	caps := webCaps(t)
	pg := startAls(t, alsAnna, p, caps, "toets")
	var log bytes.Buffer
	oud := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	defer slog.SetDefault(oud)
	db, err := sql.Open("sqlite", pad)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("BEGIN EXCLUSIVE"); err != nil {
		t.Fatal(err)
	}
	pg = doeAls(t, alsAnna, p, caps, pg, "nakijken", nil).Frame.Page
	if !strings.Contains(alsJSON(t, pg), "nu niet bewaard") || !strings.Contains(alsJSON(t, pg), "cijfer") {
		t.Errorf("pagina bij een kapotte database: %.400s", alsJSON(t, pg))
	}
	out := doeAls(t, alsAnna, p, caps, pg, "foutOpnieuw", nil)
	if out.To == "" {
		t.Fatalf("foutOpnieuw: %+v", out)
	}
	if _, err := db.Exec("ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	pg = haalAls(t, alsAnna, p, caps, out.To)
	b := radios(pg)[0]
	pg = doeAls(t, alsAnna, p, caps, pg, actieBewaar+":"+sleutelVan(b), keuze(b, juisteLetter(b))).Frame.Page
	if strings.Contains(alsJSON(t, pg), "nu niet bewaard") {
		t.Error("de melding blijft staan")
	}
	r := rijen(t, alsAnna, p)
	for id, x := range r {
		if x != "leeg" {
			t.Errorf("%s: %s, verwacht leeg van de eerste poging", id, x)
		}
	}
	if len(r) != 7 {
		t.Errorf("%d rijen", len(r))
	}
	if l := log.String(); !strings.Contains(l, "niet bewaard") || strings.Contains(l, "usr_") || strings.Contains(l, "VR-") {
		t.Errorf("logboek: %s", l)
	}
}

// TestDagEnScore: de dag van de poging telt, niet die van het bewaren, en de
// score gaat naar beneden.
func TestDagEnScore(t *testing.T) {
	p, _ := metLogin(t)
	tijd := time.Date(2026, 12, 10, 22, 59, 0, 0, time.UTC) // 23:59 in Nederland
	s := &sessie.Sessie{Vragen: []*sessie.Vraag{{Item: toets.Item{VraagID: "VR-1", OnderdeelID: "OD-1"},
		Begin: &sessie.EerstePoging{Tijd: tijd, Score: 0.999}}}}
	if err := p.legVast(alsAnna, s); err != nil {
		t.Fatal(err)
	}
	g, err := p.lees(alsAnna)
	if err != nil || len(g.Antwoorden) != 1 || g.Antwoorden[0].Dag != "2026-12-10" || *g.Antwoorden[0].Score != 99 {
		t.Errorf("%+v %v", g, err)
	}
}

func TestHerhalingTeltNiet(t *testing.T) {
	v := func(herhaal int, begin, bewaard bool) *sessie.Vraag {
		x := &sessie.Vraag{Item: toets.Item{Herhaal: herhaal}}
		if begin {
			x.Begin = &sessie.EerstePoging{Bewaard: bewaard}
		}
		return x
	}
	goed := v(0, true, false)
	s := &sessie.Sessie{Oefen: &sessie.Oefenen{Rij: []*sessie.Vraag{v(0, true, true), goed, v(1, true, false), v(0, false, false)}}}
	if o, nieuw := openstaand(s); len(o) != 1 || !slices.Equal(nieuw, []*sessie.EerstePoging{goed.Begin}) {
		t.Errorf("openstaand: %d", len(o))
	}
}

func TestWissenEnDownloaden(t *testing.T) {
	p, _ := metLogin(t)
	caps := webCaps(t)
	doeAls(t, alsBram, p, caps, startAls(t, alsBram, p, caps, "toets"), "nakijken", nil)
	doeAls(t, alsAnna, p, caps, startAls(t, alsAnna, p, caps, "toets"), "nakijken", nil)
	open := startAls(t, alsAnna, p, caps, "toets")
	vast := p.Opslag.Haal(strings.TrimPrefix(open.Path, "/sessie/"), "usr_anna")

	// Een vraag verdwijnt uit de toets; de download houdt hem.
	cat, _ := p.Catalogus(alsAnna)
	o := cat.Toetsen[0].Onderdelen[0]
	weg := o.Onderwerpen[0][0].ID
	o.Onderwerpen = o.Onderwerpen[1:]
	b, err := p.Export(alsAnna)
	if err != nil {
		t.Fatal(err)
	}
	var e export
	if err := json.Unmarshal(b, &e); err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(e.Antwoorden, func(a exportAntwoord) bool { return a.VraagID == weg })
	if e.Leerling != "usr_anna" || len(e.Antwoorden) != 7 || i < 0 || e.Antwoorden[i].Vraag != "" || e.Antwoorden[i].Onderdeel != "Alles" {
		t.Errorf("download: %s", b)
	}

	pg := haalAls(t, alsAnna, p, caps, padGegevens)
	if k := pg.Blocks[len(pg.Blocks)-1]; k.ID != "wissen" || !slices.Contains(pg.Classes[k.Class].Actions, actieWis) {
		t.Error("de client toont de wisknop niet")
	}
	out := doeAls(t, alsAnna, p, caps, pg, actieWis, nil)
	if out.Outcome != halyard.Stored || out.Frame.Position == pg.Position {
		t.Errorf("wissen: %+v", out)
	}
	if len(rijen(t, alsAnna, p)) != 0 || len(rijen(t, alsBram, p)) != 7 {
		t.Error("wissen raakt de verkeerde leerling")
	}
	if !strings.Contains(alsJSON(t, haalAls(t, alsAnna, p, caps, open.Path)), "niet meer open") {
		t.Error("een open toets blijft na het wissen")
	}
	// Een verzoek dat al bezig was, bewaart niets meer, ook niet via een
	// vervolgsessie.
	nakijken(vast)
	if out, err := p.foutOpnieuw(alsAnna, vast); err != nil || out.To == "" {
		t.Fatalf("foutOpnieuw: %+v %v", out, err)
	} else {
		v := p.Opslag.Haal(strings.TrimPrefix(out.To, "/sessie/"), "usr_anna")
		if err := p.legVast(alsAnna, v); err != nil || len(v.Vorige) != 7 || len(rijen(t, alsAnna, p)) != 0 {
			t.Errorf("een vervolgsessie brengt gewiste antwoorden terug: %v", err)
		}
	}
	if err := p.legVast(alsAnna, vast); err != nil || !vast.NietBewaard || len(rijen(t, alsAnna, p)) != 0 {
		t.Errorf("een oude sessie bewaart na het wissen: %v", err)
	}
}
