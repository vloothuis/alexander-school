// Package bron leest de toetsen uit rela, via de REST-API die
// uihost.Host.API in hetzelfde proces aanbiedt.
package bron

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/sync/errgroup"

	"github.com/vloothuis/alexander-school/sail/nakijken"
	"github.com/vloothuis/alexander-school/sail/toets"
)

// perPagina is het grootste aantal rijen dat rela per verzoek geeft.
const perPagina = 100

// maxPaginas begrenst het lezen van één type: 200 × 100 rijen.
const maxPaginas = 200

type rij struct {
	ID         string                     `json:"id"`
	Properties map[string]json.RawMessage `json:"properties"`
	Relations  map[string][]string        `json:"relations"`
}

func (r rij) tekst(k string) string {
	var s string
	_ = json.Unmarshal(r.Properties[k], &s)
	return s
}

func (r rij) getal(k string) int {
	var n json.Number
	if json.Unmarshal(r.Properties[k], &n) != nil {
		return 0
	}
	i, _ := n.Int64()
	return int(i)
}

func (r rij) rijen(k string) []map[string]any {
	var uit []map[string]any
	_ = json.Unmarshal(r.Properties[k], &uit)
	return uit
}

func (r rij) een(rel string) string {
	if l := r.Relations[rel]; len(l) > 0 {
		return l[0]
	}
	return ""
}

func cel(m map[string]any, k string) string {
	switch v := m[k].(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return ""
}

// Lezer leest met rt, die verzoeken in het proces afhandelt.
type Lezer struct {
	RT http.RoundTripper
}

// pagina is één antwoord van de lijst-API van rela.
type pagina struct {
	Data []rij `json:"data"`
	Meta struct {
		Total int `json:"total"`
	} `json:"meta"`
}

func (l Lezer) pagina(ctx context.Context, meervoud string, nr int) (*pagina, error) {
	u := "http://rela/api/v1/" + meervoud + "?" + url.Values{"page": {strconv.Itoa(nr)}, "per_page": {strconv.Itoa(perPagina)}}.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	res, err := l.RT.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET /api/v1/%s: %s", meervoud, res.Status)
	}
	var p pagina
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, fmt.Errorf("GET /api/v1/%s: %w", meervoud, err)
	}
	return &p, nil
}

// lijst leest alle rijen van een type. Elk verzoek aan rela kost een vaste
// tijd, ook bij weinig rijen. Daarom leest lijst eerst pagina 1 voor het
// totaal, en daarna de andere pagina's tegelijk.
func (l Lezer) lijst(ctx context.Context, meervoud string) ([]rij, error) {
	eerste, err := l.pagina(ctx, meervoud, 1)
	if err != nil {
		return nil, err
	}
	n := (eerste.Meta.Total + perPagina - 1) / perPagina
	if n > maxPaginas {
		return nil, fmt.Errorf("GET /api/v1/%s: meer dan %d rijen", meervoud, maxPaginas*perPagina)
	}
	paginas := make([][]rij, max(n, 1))
	paginas[0] = eerste.Data
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(gelijktijdig)
	for nr := 2; nr <= n; nr++ {
		g.Go(func() error {
			p, err := l.pagina(gctx, meervoud, nr)
			if err != nil {
				return err
			}
			paginas[nr-1] = p.Data
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	// Verandert de lijst tijdens het lezen, dan kan een rij op twee
	// pagina's staan. Die telt één keer.
	gezien := map[string]bool{}
	var alle []rij
	for _, p := range paginas {
		for _, r := range p {
			if !gezien[r.ID] {
				gezien[r.ID] = true
				alle = append(alle, r)
			}
		}
	}
	return alle, nil
}

// gelijktijdig is het grootste aantal verzoeken dat Laad tegelijk doet.
const gelijktijdig = 8

// Laad leest alle toetsen. Fouten in losse vragen komen in
// Catalogus.Waarschuwingen; die vragen doen niet mee.
func (l Lezer) Laad(ctx context.Context) (*toets.Catalogus, error) {
	soorten := []string{"toetsen", "onderdelen", "vragen", "begrippen"}
	rijen := make([][]rij, len(soorten))
	g, gctx := errgroup.WithContext(ctx)
	for i, m := range soorten {
		g.Go(func() error {
			r, err := l.lijst(gctx, m)
			rijen[i] = r
			return err
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return bouw(rijen[0], rijen[1], rijen[2], rijen[3]), nil
}

func spelling(s string) nakijken.Spelling { return nakijken.Spelling(s) }

func bouw(ts, ods, vrs, bgs []rij) *toets.Catalogus {
	c := &toets.Catalogus{}
	toetsen := map[string]*toets.Toets{}
	for _, r := range ts {
		t := &toets.Toets{ID: r.ID, Titel: r.tekst("titel"), Ondertitel: r.tekst("ondertitel"), Periode: r.tekst("periode"),
			Vak: r.tekst("vak"), Kleur: r.tekst("kleur"), Spelling: spelling(r.tekst("spelling")), Script: r.tekst("script"),
			Volgorde: r.getal("volgorde"), Bronnen: map[string]string{}}
		for _, b := range r.rijen("bronnen") {
			t.Bronnen[cel(b, "sleutel")] = cel(b, "tekst")
		}
		var err error
		if t.Tekens, err = tekens(r.tekst("tekens")); err != nil {
			c.Waarschuwingen = append(c.Waarschuwingen, fmt.Sprintf("toets %s: %v", r.ID, err))
		}
		toetsen[r.ID] = t
		c.Toetsen = append(c.Toetsen, t)
	}
	onderdelen := map[string]*toets.Onderdeel{}
	vanToets := map[string]*toets.Toets{}
	for _, r := range ods {
		t := toetsen[r.een("in_toets")]
		if t == nil {
			c.Waarschuwingen = append(c.Waarschuwingen, fmt.Sprintf("onderdeel %s hoort bij geen toets", r.ID))
			continue
		}
		o := &toets.Onderdeel{ID: r.ID, Titel: r.tekst("titel"), Sleutel: r.tekst("sleutel"), Volgorde: r.getal("volgorde")}
		onderdelen[r.ID], vanToets[r.ID] = o, t
		t.Onderdelen = append(t.Onderdelen, o)
	}
	perOnderdeel := map[string][]*toets.Vraag{}
	for _, r := range vrs {
		od := r.een("in_onderdeel")
		if onderdelen[od] == nil {
			c.Waarschuwingen = append(c.Waarschuwingen, fmt.Sprintf("vraag %s hoort bij geen onderdeel", r.ID))
			continue
		}
		q, err := vraag(r)
		if err != nil {
			c.Waarschuwingen = append(c.Waarschuwingen, fmt.Sprintf("vraag %s: %v", r.ID, err))
			continue
		}
		perOnderdeel[od] = append(perOnderdeel[od], q)
	}
	for id, o := range onderdelen {
		o.Onderwerpen = toets.Groepeer(perOnderdeel[id])
	}
	for _, r := range bgs {
		t := toetsen[r.een("begrip_van")]
		if t == nil {
			continue
		}
		b := &toets.Begrip{ID: r.ID, Term: r.tekst("term"), Uitleg: r.tekst("uitleg"), Figuur: r.tekst("figuur"),
			Bron: r.tekst("bron"), Volgorde: r.getal("volgorde")}
		if o := onderdelen[r.een("bij_onderdeel")]; o != nil {
			b.Onderdeel = o.Sleutel
		}
		t.Begrippen = append(t.Begrippen, b)
	}
	c.Sorteer()
	return c
}

// woord leest een woord van een open vraag: een _ aan het begin of eind is
// een woordgrens (een spatie).
func woord(w string) string {
	if strings.HasPrefix(w, "_") {
		w = " " + w[1:]
	}
	if strings.HasSuffix(w, "_") {
		w = w[:len(w)-1] + " "
	}
	return w
}

// maxTekens is het aantal tekenknoppen dat een toets mag hebben.
const maxTekens = 30

// tekens leest de tekens waarvoor een invulvraag een knop krijgt: gescheiden
// door spaties, elk één of twee letters. Bij een fout krijgt de toets geen
// knoppen.
func tekens(s string) ([]string, error) {
	uit := strings.Fields(s)
	if len(uit) > maxTekens {
		return nil, fmt.Errorf("meer dan %d tekens", maxTekens)
	}
	gezien := map[string]bool{}
	for _, t := range uit {
		if utf8.RuneCountInString(t) > 2 || strings.ContainsFunc(t, func(r rune) bool { return !unicode.IsPrint(r) }) {
			return nil, fmt.Errorf("teken %q is geen teken van één of twee letters", t)
		}
		if gezien[t] {
			return nil, fmt.Errorf("teken %q staat er twee keer", t)
		}
		gezien[t] = true
	}
	return uit, nil
}

func splits(s string) []string {
	var uit []string
	for _, d := range strings.Split(s, "|") {
		if strings.TrimSpace(d) != "" {
			uit = append(uit, d)
		}
	}
	return uit
}

func vraag(r rij) (*toets.Vraag, error) {
	q := &toets.Vraag{ID: r.ID, Soort: r.tekst("soort"), Tekst: r.tekst("tekst"), Onderwerp: r.tekst("onderwerp"),
		Bron: r.tekst("bron"), Uitleg: r.tekst("uitleg"), Figuur: r.tekst("figuur"), Hint: r.tekst("hint"),
		Spelling: spelling(r.tekst("spelling")), Volgorde: r.getal("volgorde"), Juist: r.tekst("juist"),
		Aantal: r.getal("aantal"), Model: r.tekst("model"), Wat: r.tekst("wat"), Generator: r.tekst("generator")}
	for _, f := range r.rijen("fout") {
		q.Fout = append(q.Fout, cel(f, "tekst"))
	}
	for _, g := range r.rijen("groepen") {
		gr := nakijken.Groep{Naam: cel(g, "naam"), Spelling: spelling(cel(g, "spelling"))}
		for _, w := range splits(cel(g, "woorden")) {
			gr.Woorden = append(gr.Woorden, woord(w))
		}
		q.Groepen = append(q.Groepen, gr)
	}
	for _, p := range r.rijen("paren") {
		q.Paren = append(q.Paren, [2]string{cel(p, "links"), cel(p, "rechts")})
	}
	for _, s := range r.rijen("stappen") {
		q.Stappen = append(q.Stappen, cel(s, "tekst"))
	}
	for _, v := range r.rijen("vakjes") {
		q.Vakjes = append(q.Vakjes, toets.Vakje{Voor: cel(v, "voor"), Na: cel(v, "na"), Juist: splits(cel(v, "juist"))})
	}
	for _, l := range r.rijen("labels") {
		n, _ := strconv.Atoi(cel(l, "nummer"))
		q.Labels = append(q.Labels, toets.LabelDef{Nummer: n, Naam: cel(l, "naam"), Uitleg: cel(l, "uitleg")})
	}
	for _, d := range strings.Split(r.tekst("vraagnummers"), ",") {
		if n, err := strconv.Atoi(strings.TrimSpace(d)); err == nil {
			q.Vraagnummers = append(q.Vraagnummers, n)
		}
	}
	return q, controleer(q)
}

// controleer doet wat controleer() in toets.js doet, voor één vraag.
func controleer(q *toets.Vraag) error {
	if q.Spelling != "" && !q.Spelling.Geldig() {
		return fmt.Errorf("spelling moet tolerant, precies of streng zijn")
	}
	switch q.Soort {
	case toets.MC:
		if q.Tekst == "" || q.Juist == "" || len(q.Fout) == 0 {
			return fmt.Errorf("meerkeuze zonder vraag, juist antwoord of foute antwoorden")
		}
	case toets.Open:
		if q.Tekst == "" || len(q.Groepen) == 0 || q.Model == "" {
			return fmt.Errorf("open vraag zonder vraag, begrippen of voorbeeldantwoord")
		}
		for _, g := range q.Groepen {
			if len(g.Woorden) == 0 {
				return fmt.Errorf("begrip %q zonder woorden", g.Naam)
			}
			if g.Spelling != "" && !g.Spelling.Geldig() {
				return fmt.Errorf("spelling van %q moet tolerant, precies of streng zijn", g.Naam)
			}
		}
	case toets.Koppel:
		if q.Tekst == "" || len(q.Paren) < 2 {
			return fmt.Errorf("koppelvraag zonder vraag of met minder dan 2 paren")
		}
	case toets.Volgorde:
		if q.Tekst == "" || len(q.Stappen) < 2 {
			return fmt.Errorf("volgordevraag zonder vraag of met minder dan 2 stappen")
		}
	case toets.Vervoeg:
		if q.Tekst == "" || len(q.Vakjes) == 0 {
			return fmt.Errorf("invulvraag zonder vraag of vakjes")
		}
		for i, v := range q.Vakjes {
			if len(v.Juist) == 0 {
				return fmt.Errorf("vakje %d heeft geen goed antwoord", i+1)
			}
		}
	case toets.Label:
		if q.Figuur == "" || len(q.Labels) < 4 {
			return fmt.Errorf("labelvraag zonder figuur of met minder dan 4 labels")
		}
	case toets.Som:
		if q.Generator == "" {
			return fmt.Errorf("som zonder naam")
		}
	default:
		return fmt.Errorf("onbekende soort %q", q.Soort)
	}
	return nil
}
