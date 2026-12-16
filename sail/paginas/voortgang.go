package paginas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"log/slog"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/vloothuis-lieuwes/halyard-components/go/vocab"
	halyard "github.com/vloothuis-lieuwes/halyard/go"
	"github.com/vloothuis-lieuwes/halyard/go/domain/manifest"
	"github.com/vloothuis-lieuwes/halyard/go/server"

	"github.com/vloothuis/alexander-school/sail/leerdata"
	"github.com/vloothuis/alexander-school/sail/leerling"
	"github.com/vloothuis/alexander-school/sail/sessie"
	"github.com/vloothuis/alexander-school/sail/voortgang"
)

// De paden van de schermen die alleen met login bestaan.
const (
	padVoortgang = "/voortgang"
	padGegevens  = "/gegevens"
	padMenu      = "/_menu"
	// PadExport is de download, onder het adres van de binding.
	PadExport = "/gegevens.json"
	// padUitloggen is van Pratique, niet van deze app.
	padUitloggen = "/__pratique/auth/logout"
	actieWis     = "wisGegevens"
)

func (p *Provider) login() bool { return p.Leerdata != nil }

// ik geeft de gegevens van de leerling van dit verzoek.
func (p *Provider) ik(ctx context.Context) (*leerdata.Leerling, error) {
	l, err := leerling.Uit(ctx)
	if err != nil {
		return nil, err
	}
	return p.Leerdata.Voor(l.ID)
}

// legVast bewaart de eerste pogingen van s die nog niet bewaard zijn. Een
// fout stopt de toets niet: de pagina meldt hem, en de volgende submit
// probeert het opnieuw. Aanroepen met s.Mu.
func (p *Provider) legVast(ctx context.Context, s *sessie.Sessie) error {
	if !p.login() {
		return nil
	}
	if s.Kaart != nil {
		return p.legKaartenVast(ctx, s)
	}
	open, nieuw := openstaand(s)
	if len(open) == 0 {
		return nil
	}
	ik, err := p.ik(ctx)
	if err != nil {
		return err
	}
	var rijen []leerdata.Antwoord
	for _, v := range open {
		a := leerdata.Antwoord{Vraag: v.VraagID, Onderdeel: v.OnderdeelID, Dag: leerdata.Dag(v.Begin.Tijd)}
		if !v.Begin.Leeg {
			// Naar beneden: alleen een helemaal goed antwoord is 100.
			n := int(math.Floor(v.Begin.Score*100 + 1e-9))
			a.Score = &n
		}
		rijen = append(rijen, a)
	}
	err = ik.Bewaar(ctx, s.Telling, rijen)
	s.NietBewaard = err != nil
	if err != nil {
		if !errors.Is(err, leerdata.ErrGewist) {
			slog.Error("voortgang niet bewaard", "antwoorden", len(rijen), "fout", err)
		}
		return nil
	}
	for _, b := range nieuw {
		b.Bewaard = true
	}
	s.Vorige = nil
	return nil
}

// legKaartenVast bewaart de keuzes van s die nog niet bewaard zijn, en neemt
// de bewaarde stand over, ook die van een ander apparaat.
func (p *Provider) legKaartenVast(ctx context.Context, s *sessie.Sessie) error {
	k := s.Kaart
	if len(k.Open) == 0 {
		return nil
	}
	ik, err := p.ik(ctx)
	if err != nil {
		return err
	}
	stand, err := ik.BewaarKaarten(ctx, s.Telling, k.Open)
	s.NietBewaard = err != nil
	if err != nil {
		if !errors.Is(err, leerdata.ErrGewist) {
			slog.Error("voortgang niet bewaard", "keuzes", len(k.Open), "fout", err)
		}
		return nil
	}
	k.Stand, k.Open, k.NietGeladen = stand, nil, false
	return nil
}

// laadKaarten zet de bewaarde stand in een nieuwe ronde. Lukt dat niet, dan
// begint de ronde leeg, met een melding.
func laadKaarten(ctx context.Context, ik *leerdata.Leerling, k *sessie.Kaarten) {
	k.Bewaart = true
	g, err := ik.Lees(ctx)
	if err != nil {
		k.NietGeladen = true
		slog.Error("flashcards niet geladen", "fout", err)
		return
	}
	if g.Kaarten != nil {
		k.Stand = g.Kaarten
	}
}

// vandaag is de dag van een keuze. Zonder login leeg: dan bewaart de app
// niets, en stijgt een kaart bij elke "Wist ik".
func (p *Provider) vandaag() string {
	if !p.login() {
		return ""
	}
	return leerdata.Dag(time.Now())
}

// openstaand geeft de eerste pogingen die nog niet bewaard zijn, de oudste
// eerst. nieuw zijn die van s zelf. Een herhaling in een oefenronde telt
// niet: de uitleg was net in beeld.
func openstaand(s *sessie.Sessie) (open []sessie.Openstaand, nieuw []*sessie.EerstePoging) {
	open = slices.Clone(s.Vorige)
	vragen := s.Vragen
	if s.Oefen != nil {
		vragen = s.Oefen.Rij
	}
	for _, v := range vragen {
		if v.Begin != nil && !v.Begin.Bewaard && v.Item.Herhaal == 0 {
			open = append(open, sessie.Openstaand{VraagID: v.Item.VraagID, OnderdeelID: v.Item.OnderdeelID, Begin: *v.Begin})
			nieuw = append(nieuw, v.Begin)
		}
	}
	return open, nieuw
}

// positie verandert als er iets bewaard of gewist is, zodat de client een
// oude pagina niet houdt. Een kaart kan veranderen zonder nieuwe rij; daarom
// telt de inhoud van de kaarten mee.
func positie(g *leerdata.Gegevens) string {
	h := fnv.New64a()
	for _, id := range slices.Sorted(maps.Keys(g.Kaarten)) {
		fmt.Fprintln(h, id, g.Kaarten[id])
	}
	return fmt.Sprintf("%d-%s-%x", len(g.Antwoorden), g.Laatst, h.Sum64())
}

func (p *Provider) lees(ctx context.Context) (*leerdata.Gegevens, error) {
	ik, err := p.ik(ctx)
	if err != nil {
		return nil, err
	}
	return ik.Lees(ctx)
}

func (p *Provider) voortgangPagina(ctx context.Context, v verzoek) (*halyard.Page, error) {
	g, err := p.lees(ctx)
	if err != nil {
		return nil, err
	}
	b := nieuw(v.caps, v.path, "Voortgang", positie(g))
	uitleg := fmt.Sprintf("Een onderwerp is bekend als je eerste antwoord van de laatste dag voor minstens %d%% goed was.", voortgang.Bekend)
	b.tekst("uitleg", "", uitleg+"\n\n"+kaartRegel, uitleg+" "+kaartRegel, "")
	leeg := true
	for _, t := range v.cat.Toetsen {
		delen := voortgang.Van(t, g)
		geoefend := false
		for _, d := range delen {
			geoefend = geoefend || d.Geoefend
		}
		if !geoefend {
			continue
		}
		leeg = false
		eerste, laatste := "", ""
		for _, d := range delen {
			if len(d.Onderwerpen)+d.Kaarten == 0 {
				continue
			}
			id := "o:" + d.ID
			if eerste == "" {
				eerste = id
			}
			laatste = id
			b.blok(halyard.Block{ID: id, Type: typeEntry, Label: d.Titel, Props: halyard.Props{"text": strings.Join(standVan(d), " · ")}})
			b.actie(halyard.Action{ID: "open:" + d.ID, Kind: halyard.KindOpen, Label: "Onderwerpen", To: padVoortgang + "/" + t.ID, Scope: blokScope(id)})
		}
		b.sectie("t:"+t.ID, t.Titel, eerste, laatste)
	}
	if leeg {
		tekst := "Je hebt nog geen vragen of flashcards gemaakt. Kies een toets om te beginnen."
		b.tekst("leeg", "Nog niets te zien", tekst, tekst, "")
	}
	b.terug("terug", "Alle toetsen", "/", "")
	return b.p, nil
}

// standVan noemt wat er bekend is: van de vragen en van de flashcards.
func standVan(d voortgang.Onderdeel) []string {
	var uit []string
	if n := len(d.Onderwerpen); n > 0 {
		uit = append(uit, bekendTekst(d))
	}
	if d.Kaarten > 0 {
		uit = append(uit, kaartTekst(d))
	}
	return uit
}

func bekendTekst(d voortgang.Onderdeel) string {
	return fmt.Sprintf("%d van %s bekend", d.Bekend, meervoud(len(d.Onderwerpen), "onderwerp", "onderwerpen"))
}

func kaartTekst(d voortgang.Onderdeel) string {
	return fmt.Sprintf("%d van %s goed gekend", d.Gekend, meervoud(d.Kaarten, "flashcard", "flashcards"))
}

func (p *Provider) voortgangToets(ctx context.Context, v verzoek) (*halyard.Page, error) {
	t := v.cat.Toets(v.id)
	if t == nil {
		return nil, server.ErrNotFound
	}
	g, err := p.lees(ctx)
	if err != nil {
		return nil, err
	}
	b := nieuw(v.caps, v.path, "Voortgang: "+t.Titel, positie(g))
	for _, d := range voortgang.Van(t, g) {
		eerste, laatste := "", ""
		if d.Kaarten > 0 {
			eerste = "k:" + d.ID
			laatste = eerste
			b.blok(halyard.Block{ID: eerste, Type: typeEntry, Label: "Flashcards", Props: halyard.Props{"text": kaartTekst(d)}})
		}
		for i, w := range d.Onderwerpen {
			id := fmt.Sprintf("w:%s:%d", d.ID, i+1)
			if eerste == "" {
				eerste = id
			}
			laatste = id
			x := halyard.Block{ID: id, Type: typeEntry, Label: w.Naam, Props: halyard.Props{"text": standTekst(w)}}
			if toon := map[voortgang.Stand]string{voortgang.WelBekend: "success", voortgang.NogNiet: "warning"}[w.Stand]; toon != "" && v.caps.Has(vocab.TypeToneV1) {
				x.Decor = []halyard.Decoration{{Name: vocab.TypeToneV1, Props: halyard.Props{"tone": toon}}}
			}
			b.blok(x)
		}
		if eerste != "" {
			titel := d.Titel
			if len(d.Onderwerpen) > 0 {
				titel += ": " + bekendTekst(d)
			}
			b.sectie("deel:"+d.ID, titel, eerste, laatste)
		}
	}
	b.actie(open("oefen", "Deze toets maken", "/toets/"+t.ID, "main"))
	b.terug("terug", "Voortgang", padVoortgang, "")
	return b.p, nil
}

func standTekst(w voortgang.Onderwerp) string {
	switch w.Stand {
	case voortgang.WelBekend:
		return fmt.Sprintf("Bekend: %d%% op %s", w.Score, datum(w.Dag))
	case voortgang.NogNiet:
		return fmt.Sprintf("Nog niet bekend: %d%% op %s", w.Score, datum(w.Dag))
	case voortgang.Gezien:
		return "Gezien op " + datum(w.Dag) + ", maar niet gemaakt"
	}
	return "Nog niet gemaakt"
}

var maanden = []string{"januari", "februari", "maart", "april", "mei", "juni", "juli", "augustus", "september", "oktober", "november", "december"}

// datum schrijft een dag als "14 december 2026".
func datum(dag string) string {
	t, err := time.Parse(time.DateOnly, dag)
	if err != nil {
		return dag
	}
	return fmt.Sprintf("%d %s %d", t.Day(), maanden[t.Month()-1], t.Year())
}

func (p *Provider) gegevensPagina(ctx context.Context, v verzoek) (*halyard.Page, error) {
	g, err := p.lees(ctx)
	if err != nil {
		return nil, err
	}
	return gegevens(v.path, g, v.caps), nil
}

func gegevens(path string, g *leerdata.Gegevens, caps manifest.Caps) *halyard.Page {
	b := nieuw(caps, path, "Mijn gegevens", positie(g))
	alinea := func(id, kop string, regels ...string) {
		b.tekst(id, kop, strings.Join(regels, "\n\n"), strings.Join(regels, " "), "")
	}
	alinea("wat", "Wat de app bewaart",
		"Per vraag en per dag bewaart de app één ding: de score van je eerste poging. Liet je de vraag leeg, dan bewaart de app dat je hem zag.",
		"Per flashcard bewaart de app hoe goed je hem kent, en de dag waarop je hem voor het laatst had.",
		"De app bewaart niet wat je typt, niet hoe laat je oefent, en niet je naam of e-mailadres.")
	alinea("wie", "Wie erbij kan",
		"In de app zie alleen jij je voortgang. De beheerder van de server kan de gegevens ook lezen.",
		"Het inloggen gaat via een ander programma, Pratique. Dat bewaart je e-mailadres. Vraag de beheerder als je dat ook weg wilt hebben.")
	alinea("hoelang", "Hoelang",
		"Oefen je een jaar niet, dan wist de app alles vanzelf.",
		"Er zijn back-ups voor als de server stukgaat. Wat je wist, staat daar nog hoogstens 14 dagen in.")
	aantal := "Er is nu niets over jou bewaard."
	if n, k := len(g.Antwoorden), len(g.Kaarten); n+k > 0 {
		aantal = fmt.Sprintf("De app bewaart nu %s en %s van jou. De laatste keer was op %s.",
			meervoud(n, "antwoord", "antwoorden"), meervoud(k, "flashcard", "flashcards"), datum(g.Laatst))
	}
	if caps.Has(vocab.TypeDownloadV1) {
		b.blok(halyard.Block{ID: "bestand", Type: typeEntry, Label: "Mijn gegevens downloaden", Props: halyard.Props{
			"text": aantal + " Je krijgt een bestand met alles wat de app van je bewaart. Gebruik je een computer van iemand anders? Haal het bestand daarna weg."}})
		b.p.Links = append(b.p.Links, halyard.Link{ID: "download", Kind: vocab.TypeDownloadV1, Label: "Downloaden", From: "wat", To: "bestand",
			Props: halyard.Props{"path": PadExport, "name": "mijn-gegevens.json"}})
	} else {
		alinea("bestand", "Mijn gegevens downloaden", aantal, "Downloaden kan in de webversie.")
	}
	alinea("wissen", "Mijn gegevens wissen", "Je voortgang begint dan opnieuw. Wil je iets houden? Download dan eerst je gegevens.")
	// Een client toont een submit bij een blok alleen als de class hem noemt.
	b.p.Blocks[len(b.p.Blocks)-1].Class = "wissen"
	b.p.Classes = map[string]halyard.Class{"wissen": {Actions: []string{actieWis}}}
	b.actie(halyard.Action{ID: actieWis, Kind: halyard.KindSubmit, Label: "Wis mijn gegevens", Scope: blokScope("wissen"),
		Confirm: "Al je voortgang wissen? Ook toetsen die nog open staan, verdwijnen. Dit kan niet ongedaan worden gemaakt."})
	b.terug("terug", "Alle toetsen", "/", "")
	return b.p
}

// wisGegevens wist alles van de leerling en toont de pagina opnieuw.
func (p *Provider) wisGegevens(ctx context.Context, path string, caps manifest.Caps) (*halyard.Outcome, error) {
	l, err := leerling.Uit(ctx)
	if err != nil {
		return nil, err
	}
	ik, err := p.ik(ctx)
	if err != nil {
		return nil, err
	}
	if err := ik.Wis(ctx); err != nil {
		slog.Error("wissen mislukt", "fout", err)
		return refused(halyard.CodeUnavailable, "", "Wissen is niet gelukt. Er is niets gewist. Probeer het later opnieuw."), nil
	}
	p.Opslag.VergeetVan(l.ID)
	// Geen Lees: die kan mislukken, en dan lijkt het wissen mislukt.
	page := gegevens(path, &leerdata.Gegevens{}, caps)
	return &halyard.Outcome{Outcome: halyard.Stored, Notice: "Je gegevens zijn gewist.", Frame: &halyard.Frame{Position: page.Position, Page: page}}, nil
}

// menuPagina is het menu: de schermen, wie is ingelogd en uitloggen.
func (p *Provider) menuPagina(ctx context.Context, v verzoek) (*halyard.Page, error) {
	l, err := leerling.Uit(ctx)
	if err != nil {
		return nil, err
	}
	b := nieuw(v.caps, v.path, "Oefentoetsen", "1")
	rijk := v.caps.Has(vocab.TypeNavV1) && v.caps.Has(vocab.TypeRecordV1)
	soort := typeEntry
	if rijk {
		b.p.Lens, soort = vocab.TypeNavV1, vocab.TypeRecordV1
	}
	for _, x := range [][3]string{{"toetsen", "Toetsen", "/"}, {"voortgang", "Voortgang", padVoortgang}, {"gegevens", "Mijn gegevens", padGegevens}} {
		b.blok(halyard.Block{ID: x[0], Type: soort, Label: x[1]})
		b.actie(halyard.Action{ID: "naar:" + x[0], Kind: halyard.KindOpen, Label: "Open", To: x[2], Weight: "main", Scope: blokScope(x[0])})
	}
	b.sectie("schermen", "Oefenen", "toetsen", "gegevens")
	wie := l.Mail
	if wie == "" {
		wie = "Ingelogd"
	}
	uit := halyard.Block{ID: "uitloggen", Type: soort, Label: "Uitloggen"}
	if rijk {
		uit.Props = halyard.Props{"href": padUitloggen}
	} else {
		uit.Props = halyard.Props{"text": "Open in de browser het adres van de app met daarachter " + padUitloggen + "."}
	}
	b.blok(uit)
	b.sectie("account", wie, "uitloggen", "uitloggen")
	return b.p, nil
}

// export is het bestand van "Mijn gegevens".
type export struct {
	Leerling   string           `json:"leerling"`
	Laatst     string           `json:"laatst,omitempty"`
	Antwoorden []exportAntwoord `json:"antwoorden"`
	Flashcards []exportKaart    `json:"flashcards"`
}

type exportKaart struct {
	Toets    string `json:"toets,omitempty"`
	Begrip   string `json:"begrip,omitempty"`
	Bakje    int    `json:"bakje"` // 0 tot 5; vanaf 3 goed gekend
	Gezien   string `json:"gezien"`
	BegripID string `json:"begripId"`
}

type exportAntwoord struct {
	Dag       string `json:"dag"`
	Toets     string `json:"toets,omitempty"`
	Onderdeel string `json:"onderdeel,omitempty"`
	Vraag     string `json:"vraag,omitempty"`
	Score     *int   `json:"score"` // null: gezien, niet gemaakt
	OnderdID  string `json:"onderdeelId"`
	VraagID   string `json:"vraagId"`
}

// Export geeft alle gegevens van de leerling van dit verzoek als JSON. Een
// vraag of begrip dat niet meer bestaat, staat er met alleen het id in.
func (p *Provider) Export(ctx context.Context) ([]byte, error) {
	g, err := p.lees(ctx)
	if err != nil {
		return nil, err
	}
	cat, err := p.Catalogus(ctx)
	if err != nil {
		return nil, err
	}
	type plek struct{ toets, onderdeel, vraag string }
	vragen, onderdelen := map[string]plek{}, map[string]plek{}
	begrippen := map[string]exportKaart{}
	for _, t := range cat.Toetsen {
		for _, b := range t.Begrippen {
			begrippen[b.ID] = exportKaart{Toets: t.Titel, Begrip: b.Term}
		}
		for _, o := range t.Onderdelen {
			onderdelen[o.ID] = plek{toets: t.Titel, onderdeel: o.Titel}
			for i, varianten := range o.Onderwerpen {
				for _, q := range varianten {
					vragen[q.ID] = plek{t.Titel, o.Titel, voortgang.Naam(q, i+1)}
				}
			}
		}
	}
	uit := export{Leerling: g.Sub, Laatst: g.Laatst, Antwoorden: []exportAntwoord{}, Flashcards: []exportKaart{}}
	for _, a := range g.Antwoorden {
		x, ok := vragen[a.Vraag]
		if !ok {
			x = onderdelen[a.Onderdeel]
		}
		uit.Antwoorden = append(uit.Antwoorden, exportAntwoord{a.Dag, x.toets, x.onderdeel, x.vraag, a.Score, a.Onderdeel, a.Vraag})
	}
	for _, id := range slices.Sorted(maps.Keys(g.Kaarten)) {
		x := begrippen[id]
		x.Bakje, x.Gezien, x.BegripID = g.Kaarten[id].Bakje, g.Kaarten[id].Gezien, id
		uit.Flashcards = append(uit.Flashcards, x)
	}
	return json.MarshalIndent(uit, "", "  ")
}

// nietBewaard meldt op een sessiepagina dat de voortgang niet bewaard is.
func nietBewaard(b *pagina, s *sessie.Sessie) {
	switch {
	case s.NietBewaard:
		tekst := "Je voortgang wordt nu niet bewaard. Je kunt gewoon doorgaan."
		b.tekst("nietBewaard", "Niet bewaard", tekst, tekst, "warning")
	case s.Kaart != nil && s.Kaart.NietGeladen:
		tekst := "Je eerdere voortgang kon niet geladen worden. Je kunt gewoon doorgaan."
		b.tekst("nietBewaard", "Niet geladen", tekst, tekst, "warning")
	}
}
