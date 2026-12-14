package paginas

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/vloothuis-lieuwes/halyard-components/go/vocab"
	halyard "github.com/vloothuis-lieuwes/halyard/go"
	"github.com/vloothuis-lieuwes/halyard/go/domain/manifest"
	"github.com/vloothuis-lieuwes/halyard/go/server"

	"github.com/vloothuis/alexander-school/sail/leerdata"
	"github.com/vloothuis/alexander-school/sail/leerling"
	"github.com/vloothuis/alexander-school/sail/sessie"
	"github.com/vloothuis/alexander-school/sail/toets"
)

// Catalogus geeft de toetsen. De ui leest ze uit rela, met een cache.
type Catalogus func(ctx context.Context) (*toets.Catalogus, error)

// Provider is de Halyard-provider van de oefentoetsen.
type Provider struct {
	Catalogus Catalogus
	Opslag    *sessie.Opslag
	Sommen    toets.Sommen
	// Leerdata bewaart de voortgang. Nil: zonder login, en dan bewaart de app
	// niets. Anders hoort elke sessie bij de leerling uit de context.
	Leerdata *leerdata.Opslag

	naLaden func() // voor tests: tussen het laden en het bewaren van een sessie
}

// Shell is de shell van de app.
func (p *Provider) Shell(context.Context) (*halyard.Shell, error) {
	s := &halyard.Shell{Halyard: halyard.Version, Title: "Oefentoetsen", Home: "/", Lang: "nl", TimeZone: "Europe/Amsterdam"}
	if p.login() {
		s.Menu = padMenu
	}
	return s, nil
}

// Topics: alle pagina's zijn statisch; ze veranderen alleen door een submit.
func (p *Provider) Topics(context.Context, string, manifest.Caps) ([]string, error) {
	return nil, server.ErrStatic
}

func (p *Provider) indexPagina(_ context.Context, v verzoek) (*halyard.Page, error) {
	return index(v.cat, v.caps, p.login()), nil
}

func (p *Provider) startPagina(_ context.Context, v verzoek) (*halyard.Page, error) {
	t := v.cat.Toets(v.id)
	if t == nil {
		return nil, server.ErrNotFound
	}
	return startscherm(t, v.path, v.q, v.caps), nil
}

func (p *Provider) toonSessie(ctx context.Context, v verzoek) (*halyard.Page, error) {
	s, err := p.sessie(ctx, v.id)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return verlopen(v.path, v.caps), nil
	}
	s.Mu.Lock()
	defer s.Mu.Unlock()
	t := v.cat.Toets(s.ToetsID)
	if t == nil {
		return verlopen(v.path, v.caps), nil
	}
	return sessiePagina(s, t, v.path, v.caps), nil
}

// sessie geeft de sessie als hij van de leerling van dit verzoek is, en
// anders nil: voor een ander bestaat hij niet.
func (p *Provider) sessie(ctx context.Context, id string) (*sessie.Sessie, error) {
	l, err := leerling.Uit(ctx)
	if err != nil {
		return nil, err
	}
	if !sessie.GeldigID(id) {
		return nil, nil
	}
	return p.Opslag.Haal(id, l.ID), nil
}

// bewaar zet een nieuwe sessie op naam van de leerling van dit verzoek, en
// stuurt de client erheen.
func (p *Provider) bewaar(ctx context.Context, s *sessie.Sessie) (*halyard.Outcome, error) {
	l, err := leerling.Uit(ctx)
	if err != nil {
		return nil, err
	}
	if err := p.Opslag.Bewaar(s, l.ID); err != nil {
		return refused(halyard.CodeUnavailable, "", bewaarFout(err)), nil
	}
	return &halyard.Outcome{Outcome: halyard.Stored, To: "/sessie/" + s.ID}, nil
}

func verlopen(path string, caps manifest.Caps) *halyard.Page {
	b := nieuw(caps, path, "Deze toets is niet meer open", "1")
	b.tekst("weg", "Verlopen", "Deze toets bestaat niet meer. Een toets verloopt na 4 uur, of als de server opnieuw start. Kies hieronder een nieuwe toets.",
		"Deze toets bestaat niet meer. Een toets verloopt na 4 uur, of als de server opnieuw start.", "")
	b.terug("naarStart", "Alle toetsen", "/", "main")
	return b.p
}

func index(cat *toets.Catalogus, caps manifest.Caps, login bool) *halyard.Page {
	b := nieuw(caps, "/", "Oefentoetsen", "1")
	intro := "Kies een toets. Je hebt geen account nodig en er wordt niets over jou bewaard."
	if login {
		intro = "Kies een toets. De app bewaart je scores, zodat je bij Voortgang ziet wat je al kent. Bij Mijn gegevens lees je er meer over."
	}
	b.tekst("intro", "", intro, intro, "")
	var periode, eerste, laatste string
	sluit := func() {
		if eerste != "" {
			b.sectie("per:"+eerste, periode, eerste, laatste)
		}
	}
	for _, t := range cat.Toetsen {
		if t.Periode != periode {
			sluit()
			periode, eerste = t.Periode, ""
		}
		id := "t:" + t.ID
		if eerste == "" {
			eerste = id
		}
		laatste = id
		b.blok(halyard.Block{ID: id, Type: typeEntry, Label: t.Titel, Props: halyard.Props{"text": t.Ondertitel}})
		b.actie(halyard.Action{ID: "open:" + t.ID, Kind: halyard.KindOpen, Label: "Open", To: "/toets/" + t.ID, Scope: blokScope(id)})
	}
	sluit()
	return b.p
}

// keuzes van het startscherm
var maxKeuzes = []string{"0", "3", "5", "8"}

func startscherm(t *toets.Toets, path string, q url.Values, caps manifest.Caps) *halyard.Page {
	b := nieuw(caps, path, t.Titel, "1")
	if t.Ondertitel != "" {
		b.tekst("ondertitel", "Over deze toets", md(t.Ondertitel), t.Ondertitel, "")
	}
	modi, labels := []string{"toets", "oefen"}, []string{"Toets: alle vragen op één pagina, nakijken aan het eind",
		"Oefenen: één vraag per keer, direct uitleg, foute vragen komen terug"}
	if len(t.Begrippen) > 0 {
		modi, labels = append(modi, "kaarten"), append(labels, "Flashcards: begrippen leren")
	}
	modus := q.Get("modus")
	if !slices.Contains(modi, modus) {
		modus = "toets"
	}
	b.veld("in:modus", "Wat wil je doen?", halyard.Props{"name": "modus", "input": vocab.InputRadio, "required": true, "value": modus,
		"choices": keuzes(modi, labels)}, "")
	var sl, tl []string
	for _, o := range t.Onderdelen {
		sl = append(sl, o.Sleutel)
		tl = append(tl, fmt.Sprintf("%s (%s)", o.Titel, meervoud(len(o.Onderwerpen), "onderwerp", "onderwerpen")))
	}
	gekozen := sl
	if d := q.Get("delen"); d != "" {
		gekozen = nil
		for _, x := range strings.Split(d, ",") {
			if slices.Contains(sl, x) {
				gekozen = append(gekozen, x)
			}
		}
	}
	b.veld("in:delen", "Onderdelen", halyard.Props{"name": "delen", "input": "multichoice", "required": true, "values": gekozen,
		"choices": keuzes(sl, tl)}, "")
	maxW := q.Get("max")
	if !slices.Contains(maxKeuzes, maxW) {
		maxW = "0"
	}
	b.veld("in:max", "Aantal vragen per onderdeel", halyard.Props{"name": "max", "input": "choice", "required": true, "value": maxW,
		"choices": keuzes(maxKeuzes, []string{fmt.Sprintf("alle onderwerpen (%d vragen)", t.AantalOnderwerpen()), "3 per onderdeel", "5 per onderdeel", "8 per onderdeel"})}, "")
	b.veld("in:code", "Toetscode (optioneel)", halyard.Props{"name": "code", "input": "text", "value": q.Get("code"), "maxLength": 9,
		"pattern": "[0-9]*", "placeholder": "leeg = nieuw", "help": "Met dezelfde code en dezelfde keuzes krijg je precies dezelfde toets."}, "")
	b.formulier("form:start", "Instellingen", "in:modus", "in:code")
	b.actie(halyard.Action{ID: "start", Kind: halyard.KindSubmit, Label: "Start", Weight: "main", Form: "form:start", Scope: markupScope("form:start")})
	b.terug("terug", "Alle toetsen", "/", "")
	return b.p
}

// deelLink is de link die een leerling deelt: het startscherm met de keuzes,
// niet het sessiepad. Zie het dreigingsmodel.
func deelLink(s *sessie.Sessie, t *toets.Toets) string {
	v := url.Values{"code": {strconv.FormatUint(uint64(s.Code), 10)}}
	if len(s.Delen) < len(t.Onderdelen) {
		v.Set("delen", strings.Join(s.Delen, ","))
	}
	if s.Max > 0 {
		v.Set("max", strconv.Itoa(s.Max))
	}
	if s.Modus != sessie.ModusToets {
		v.Set("modus", string(s.Modus))
	}
	return "/toets/" + t.ID + "?" + v.Encode()
}

func refused(code, path, detail string) *halyard.Outcome {
	return &halyard.Outcome{Outcome: halyard.Refused, Refused: []halyard.Problem{{Code: code, Path: path, Detail: detail}}}
}

func tekstWaarde(v any) string { s, _ := v.(string); return s }

func lijstWaarde(v any) []string {
	switch x := v.(type) {
	case []string:
		return x
	case []any:
		var uit []string
		for _, e := range x {
			if s, ok := e.(string); ok {
				uit = append(uit, s)
			}
		}
		return uit
	case string:
		if x == "" {
			return nil
		}
		return strings.Split(x, ",")
	}
	return nil
}

// Submit verwerkt een submit.
func (p *Provider) Submit(ctx context.Context, sub *halyard.Submit, caps manifest.Caps) (*halyard.Outcome, error) {
	u, err := url.Parse(sub.Path)
	if err != nil {
		return refused(halyard.CodeNotFound, "", "Deze pagina bestaat niet."), nil
	}
	delen := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(delen) == 2 && delen[0] == "sessie" {
		return p.sessieSubmit(ctx, delen[1], sub, caps)
	}
	page, err := p.Page(ctx, sub.Path, caps)
	if err != nil {
		if errors.Is(err, server.ErrNotFound) {
			return refused(halyard.CodeNotFound, "", "Deze pagina bestaat niet."), nil
		}
		return nil, err
	}
	a, problem := server.Check(page, sub)
	if problem != nil {
		return &halyard.Outcome{Outcome: halyard.Refused, Refused: []halyard.Problem{*problem}}, nil
	}
	if a.ID == actieWis && u.Path == padGegevens && p.login() {
		return p.wisGegevens(ctx, sub.Path, caps)
	}
	if a.ID != "start" || len(delen) != 2 || delen[0] != "toets" {
		return refused(halyard.CodeUnknownAction, "", "Deze actie bestaat niet."), nil
	}
	cat, err := p.Catalogus(ctx)
	if err != nil {
		return nil, err
	}
	return p.start(ctx, cat.Toets(delen[1]), sub)
}

func (p *Provider) start(ctx context.Context, t *toets.Toets, sub *halyard.Submit) (*halyard.Outcome, error) {
	if t == nil {
		return refused(halyard.CodeNotFound, "", "Deze toets bestaat niet meer."), nil
	}
	modus := sessie.Modus(tekstWaarde(sub.Values["modus"]))
	if modus != sessie.ModusToets && modus != sessie.ModusOefen && !(modus == sessie.ModusKaarten && len(t.Begrippen) > 0) {
		return refused(halyard.CodeInvalid, "/values/modus", "Kies wat je wilt doen."), nil
	}
	var gekozen []string
	for _, o := range t.Onderdelen {
		if slices.Contains(lijstWaarde(sub.Values["delen"]), o.Sleutel) {
			gekozen = append(gekozen, o.Sleutel)
		}
	}
	if len(gekozen) == 0 {
		return refused(halyard.CodeInvalid, "/values/delen", "Kies minstens één onderdeel."), nil
	}
	maxW := tekstWaarde(sub.Values["max"])
	if !slices.Contains(maxKeuzes, maxW) {
		return refused(halyard.CodeInvalid, "/values/max", "Kies hoeveel vragen."), nil
	}
	max, _ := strconv.Atoi(maxW)
	var code uint64
	if c := strings.TrimSpace(tekstWaarde(sub.Values["code"])); c != "" {
		n, err := strconv.ParseUint(c, 10, 32)
		if err != nil || n == 0 {
			return refused(halyard.CodeInvalid, "/values/code", "Een toetscode is een getal, of leeg."), nil
		}
		code = n
	} else {
		code = 1000 + rand.Uint64N(90000)
	}
	s := &sessie.Sessie{ToetsID: t.ID, Modus: modus, Code: uint32(code), Delen: gekozen, Max: max}
	if err := vul(s, t, p.Sommen); err != nil {
		return refused(halyard.CodeInvalid, "", err.Error()), nil
	}
	if !p.login() {
		if s.Kaart != nil {
			nieuweRonde(s.Kaart, "")
		}
		return p.bewaar(ctx, s)
	}
	ik, err := p.ik(ctx)
	if err != nil {
		return nil, err
	}
	// Eerst de telling: wist de leerling tussendoor, dan bewaart deze sessie
	// niets.
	s.Telling = ik.Telling()
	if s.Kaart != nil {
		laadKaarten(ctx, ik, s.Kaart)
		nieuweRonde(s.Kaart, p.vandaag())
	}
	if p.naLaden != nil {
		p.naLaden()
	}
	out, err := p.bewaar(ctx, s)
	if err != nil || ik.Telling() == s.Telling {
		return out, err
	}
	// Er is gewist terwijl de sessie ontstond: VergeetVan zag hem misschien
	// nog niet.
	l, err := leerling.Uit(ctx)
	if err != nil {
		return nil, err
	}
	p.Opslag.VergeetVan(l.ID)
	return refused(halyard.CodeUnavailable, "", "Je gegevens zijn net gewist. Begin opnieuw."), nil
}

// vul stelt de vragen of kaarten van een nieuwe sessie samen.
func vul(s *sessie.Sessie, t *toets.Toets, sommen toets.Sommen) error {
	m := &toets.Maker{Toets: t, Sommen: sommen}
	var items []toets.Item
	var fouten []error
	switch s.Modus {
	case sessie.ModusToets:
		items, fouten = m.StelSamen(s.Code, s.Delen, s.Max)
		for _, it := range items {
			s.Vragen = append(s.Vragen, &sessie.Vraag{Item: it, Antwoord: toets.Antwoorden{}})
		}
	case sessie.ModusOefen:
		items, fouten = m.Oefenlijst(s.Code, s.Delen, s.Max)
		s.Oefen = &sessie.Oefenen{Uniek: len(items)}
		for _, it := range items {
			s.Oefen.Rij = append(s.Oefen.Rij, &sessie.Vraag{Item: it, Antwoord: toets.Antwoorden{}})
		}
	case sessie.ModusKaarten:
		s.Kaart = &sessie.Kaarten{Stand: map[string]leerdata.Kaart{}}
		for _, b := range t.Begrippen {
			if b.Onderdeel == "" || slices.Contains(s.Delen, b.Onderdeel) {
				s.Kaart.Alle = append(s.Kaart.Alle, *b)
			}
		}
		return nil
	}
	for _, f := range fouten {
		s.Meldingen = append(s.Meldingen, f.Error())
	}
	if len(items) == 0 {
		return errors.New("Voor deze keuzes zijn geen vragen. Kies andere onderdelen.")
	}
	return nil
}

// nieuweRonde schudt de kaarten. Wat vandaag nog niet geweest is, gaat voor:
// alleen die kaarten kunnen vandaag stijgen. Daarbinnen eerst de lage bakjes.
func nieuweRonde(k *sessie.Kaarten, vandaag string) {
	geweest := func(s leerdata.Kaart) int {
		if vandaag != "" && s.Gezien >= vandaag {
			return 1
		}
		return 0
	}
	k.Stapel = rand.Perm(len(k.Alle))
	slices.SortStableFunc(k.Stapel, func(a, b int) int {
		x, y := k.Stand[k.Alle[a].ID], k.Stand[k.Alle[b].ID]
		return cmp.Or(geweest(x)-geweest(y), x.Bakje-y.Bakje)
	})
	k.Gedaan = 0
	k.Beurt++
}

// sessieSubmit verwerkt een submit op een sessiepagina, onder het slot van
// de sessie, zodat gelijktijdige verzoeken geen extra poging geven.
func (p *Provider) sessieSubmit(ctx context.Context, id string, sub *halyard.Submit, caps manifest.Caps) (*halyard.Outcome, error) {
	s, err := p.sessie(ctx, id)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return refused(halyard.CodeNotFound, "", "Deze toets is verlopen. Begin een nieuwe."), nil
	}
	cat, err := p.Catalogus(ctx)
	if err != nil {
		return nil, err
	}
	t := cat.Toets(s.ToetsID)
	if t == nil {
		return refused(halyard.CodeNotFound, "", "Deze toets bestaat niet meer."), nil
	}
	s.Mu.Lock()
	defer s.Mu.Unlock()
	page := sessiePagina(s, t, sub.Path, caps)
	naam, sleutel, _ := strings.Cut(sub.Action, ":")
	if _, problem := server.Check(page, sub); problem != nil {
		if problem.Code == halyard.CodeUnknownAction && (naam == actieBewaar || naam == actieControleer) {
			// Een late klik: de vraag is klaar en heeft geen acties meer.
			problem.Detail = "Deze vraag is al nagekeken."
		}
		if problem.Code == halyard.CodeUnknownAction && (naam == "wist" || naam == "niet") {
			// Een tweede tik, of een kaart in een ander tabblad.
			problem.Detail = "Deze kaart heb je al gehad."
		}
		return &halyard.Outcome{Outcome: halyard.Refused, Refused: []halyard.Problem{*problem}}, nil
	}
	var out *halyard.Outcome
	var v *sessie.Vraag
	switch naam {
	case actieBewaar, actieControleer:
		if v = vraagVan(s, sleutel); v == nil {
			return refused(halyard.CodeUnknownAction, "", "Deze vraag bestaat niet."), nil
		}
		mc := v.Item.Q.Soort == toets.MC
		if mc && verouderd(v, sub.Position) {
			return refused(halyard.CodeStale, "/values/"+invoerNaam(sleutel, toets.VeldAntwoord),
				"Je vorige antwoord is al nagekeken. Kies opnieuw."), nil
		}
		if o := bewaar(v, sleutel, sub.Values); o != nil {
			return o, nil
		}
		// Een gekozen antwoord bij meerkeuze wordt meteen nagekeken.
		if naam == actieBewaar && !(mc && v.Antwoord[toets.VeldAntwoord] != "") {
			// Ook een bewaarde waarde geeft een nieuwe positie. Anders houdt
			// de client zijn oude pagina en toont het vakje de oude waarde.
			out = &halyard.Outcome{Outcome: halyard.Stored}
			break
		}
		out = controleer(s, v, sleutel)
	case "nakijken":
		nakijken(s)
		out = &halyard.Outcome{Outcome: halyard.Stored, Focus: "uitslag"}
	case "foutOpnieuw":
		return p.foutOpnieuw(ctx, s)
	case "volgende":
		s.Oefen.I++
		out = &halyard.Outcome{Outcome: halyard.Stored}
	case "wist", "niet":
		s.Kaart.Volgende(naam == "wist", p.vandaag())
		out = &halyard.Outcome{Outcome: halyard.Stored, Focus: kaartID(s.Kaart)}
	case "andersom":
		s.Kaart.Andersom = !s.Kaart.Andersom
		s.Kaart.Beurt++
		out = &halyard.Outcome{Outcome: halyard.Stored}
	case "ronde":
		nieuweRonde(s.Kaart, p.vandaag())
		out = &halyard.Outcome{Outcome: halyard.Stored, Focus: kaartID(s.Kaart)}
	case "wis":
		// Alleen zonder login: kaartPagina toont deze actie anders niet.
		clear(s.Kaart.Stand)
		nieuweRonde(s.Kaart, p.vandaag())
		out = &halyard.Outcome{Outcome: halyard.Stored, Notice: "De voortgang is gewist."}
	default:
		return refused(halyard.CodeUnknownAction, "", "Deze actie bestaat niet."), nil
	}
	if err := p.legVast(ctx, s); err != nil {
		return nil, err
	}
	s.Raak()
	if v != nil && v.Pogingen > 0 && v.PositieNa == 0 {
		v.PositieNa = s.Positie()
	}
	nieuwe := sessiePagina(s, t, sub.Path, caps)
	out.Frame = &halyard.Frame{Position: nieuwe.Position, Page: nieuwe}
	return out, nil
}

// verouderd meldt of een submit komt van een pagina van voor de eerste
// poging. De leerling zag de uitslag dan nog niet: het is een tweede snelle
// klik, een ander tabblad, of een herhaling na een verloren antwoord. Zo'n
// submit mag de tweede poging niet gebruiken. Een positie die geen getal
// is, telt als oud.
func verouderd(v *sessie.Vraag, positie string) bool {
	if v.Pogingen == 0 {
		return false
	}
	n, err := strconv.Atoi(positie)
	return err != nil || n < v.PositieNa
}

// vraagVan zoekt de vraag bij een sleutel: "q3" in een toets, "q0" bij oefenen.
func vraagVan(s *sessie.Sessie, sleutel string) *sessie.Vraag {
	n, err := strconv.Atoi(strings.TrimPrefix(sleutel, "q"))
	if err != nil || !strings.HasPrefix(sleutel, "q") {
		return nil
	}
	switch {
	case s.Modus == sessie.ModusToets && n >= 1 && n <= len(s.Vragen):
		return s.Vragen[n-1]
	case s.Modus == sessie.ModusOefen && s.Oefen.I < len(s.Oefen.Rij) && n == s.Oefen.I+1:
		return s.Oefen.Rij[s.Oefen.I]
	}
	return nil
}

// bewaar zet de waarden van de submit in de sessie. Vakjes die vast staan,
// en namen die niet bij de vraag horen, worden genegeerd. Een te lange
// waarde wordt geweigerd.
func bewaar(v *sessie.Vraag, sleutel string, waarden map[string]any) *halyard.Outcome {
	if v.Klaar {
		return refused(halyard.CodeConflict, "", "Deze vraag is al nagekeken.")
	}
	q := &v.Item.Q
	for _, naam := range q.Namen() {
		x, ok := waarden[invoerNaam(sleutel, naam)]
		if !ok || v.Vast(naam) {
			continue
		}
		w := tekstWaarde(x)
		if q.Soort == toets.MC {
			t, err := mcTekst(q, v, w)
			if err != nil {
				detail := "Kies een van de antwoorden."
				if errors.Is(err, errGeprobeerd) {
					detail = "Dit antwoord heb je al geprobeerd. Kies een ander antwoord."
				}
				return refused(halyard.CodeInvalid, "/values/"+invoerNaam(sleutel, naam), detail)
			}
			v.Antwoord[naam] = t
			continue
		}
		if utf8.RuneCountInString(w) > toets.MaxLengte(q, naam) {
			return refused(halyard.CodeInvalid, "/values/"+invoerNaam(sleutel, naam), fmt.Sprintf("Een antwoord mag hoogstens %d tekens zijn.", toets.MaxLengte(q, naam)))
		}
		v.Antwoord[naam] = w
	}
	return nil
}

func controleer(s *sessie.Sessie, v *sessie.Vraag, sleutel string) *halyard.Outcome {
	q := &v.Item.Q
	if !q.Volledig(v.Antwoord) && v.Pogingen == 0 && s.Modus == sessie.ModusToets {
		return refused(halyard.CodeInvalid, "", "Vul eerst je antwoord in.")
	}
	if v.Poging(false) {
		return &halyard.Outcome{Outcome: halyard.Stored, Focus: sleutel + ":fb"}
	}
	if s.Modus == sessie.ModusOefen {
		o := s.Oefen
		it := v.Item
		if it.Herhaal == 0 && v.Score == 1 {
			if v.Pogingen > 0 {
				o.Tweede++
			} else {
				o.InEen++
			}
		}
		if v.Score < 1 && it.Herhaal < sessie.MaxHerhaal {
			it.Herhaal++
			it.Q = (&toets.Maker{}).SchudOpnieuw(it.Q)
			o.Rij = append(o.Rij, &sessie.Vraag{Item: it, Antwoord: toets.Antwoorden{}})
		}
	}
	return &halyard.Outcome{Outcome: halyard.Stored, Focus: sleutel + ":fb"}
}

func nakijken(s *sessie.Sessie) {
	for _, v := range s.Vragen {
		v.Poging(true)
	}
	s.Nagekeken = true
}

// bewaarFout is de melding bij een fout uit Opslag.Bewaar. Alleen ErrVol is
// voor de leerling; een andere fout is intern.
func bewaarFout(err error) string {
	if errors.Is(err, sessie.ErrVol) {
		return err.Error()
	}
	return "Er ging iets mis. Probeer het opnieuw."
}

// foutOpnieuw maakt een nieuwe sessie met alleen de vragen die niet goed waren.
func (p *Provider) foutOpnieuw(ctx context.Context, s *sessie.Sessie) (*halyard.Outcome, error) {
	if err := p.legVast(ctx, s); err != nil {
		return nil, err
	}
	n := &sessie.Sessie{ToetsID: s.ToetsID, Modus: sessie.ModusToets, Code: s.Code, Delen: s.Delen, Max: s.Max}
	for _, v := range s.Vragen {
		if v.Score < 1 {
			n.Vragen = append(n.Vragen, &sessie.Vraag{Item: v.Item, Antwoord: toets.Antwoorden{}})
		}
	}
	if len(n.Vragen) == 0 {
		return refused(halyard.CodeConflict, "", "Alle vragen waren goed."), nil
	}
	// Anders telt het nieuwe antwoord, na de uitleg, als de eerste poging.
	// De telling blijft de oude: is er intussen gewist, dan bewaart ook de
	// nieuwe sessie niets.
	n.Vorige, _ = openstaand(s)
	n.NietBewaard, n.Telling = s.NietBewaard, s.Telling
	return p.bewaar(ctx, n)
}
