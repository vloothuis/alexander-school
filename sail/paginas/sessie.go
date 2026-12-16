package paginas

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/vloothuis-lieuwes/halyard-components/go/vocab"
	halyard "github.com/vloothuis-lieuwes/halyard/go"
	"github.com/vloothuis-lieuwes/halyard/go/domain/manifest"

	"github.com/vloothuis/alexander-school/sail/leerdata"
	"github.com/vloothuis/alexander-school/sail/sessie"
	"github.com/vloothuis/alexander-school/sail/toets"
)

// sessiePagina bouwt de pagina van een sessie. Aanroepen met s.Mu.
func sessiePagina(s *sessie.Sessie, t *toets.Toets, path string, caps manifest.Caps) *halyard.Page {
	b := nieuw(caps, path, t.Titel, strconv.Itoa(s.Positie()))
	switch s.Modus {
	case sessie.ModusOefen:
		oefenPagina(b, s, t)
	case sessie.ModusKaarten:
		kaartPagina(b, s, t)
	default:
		toetsPagina(b, s, t)
	}
	nietBewaard(b, s)
	if len(s.Meldingen) > 0 {
		b.tekst("meldingen", "Niet alle vragen werken", md(strings.Join(s.Meldingen, "; ")),
			"Deze vragen konden niet gemaakt worden: "+strings.Join(s.Meldingen, "; "), "warning")
	}
	if s.Modus == sessie.ModusToets {
		info(b, s, t)
	}
	b.terug("stop", "Stoppen", "/toets/"+t.ID, "")
	return b.p
}

// info zegt onderaan hoe een leerling een probleem meldt. De link zelf staat
// nooit in de tekst: daarvoor is de actie "Kopieer". Alleen de webclient
// kopieert een link; een andere client kopieert de titel en de code. Een client zonder
// die actie krijgt alleen de toetscode.
func info(b *pagina, s *sessie.Sessie, t *toets.Toets) {
	link := deelLink(s, t)
	code := strconv.FormatUint(uint64(s.Code), 10)
	tekst := "Geef je docent de toetscode: " + code + "."
	kopieer := b.caps.Has(vocab.TypeCopyV1)
	switch {
	case kopieer:
		tekst = "Stuur deze toets naar je docent. De toetscode is " + code + "."
	case strings.Contains(link, "&"):
		// De code geeft alleen met dezelfde keuzes dezelfde toets. De link
		// vult die keuzes in, de code niet.
		tekst += " Vertel ook welke onderdelen en welk aantal vragen je koos."
	}
	b.tekst("info", "Probleem met een vraag?", tekst, tekst, "")
	if kopieer {
		if a, ok := vocab.Copy("kopieer", "Kopieer", vocab.CopyV1{Text: t.Titel + ", toetscode " + code, Path: link}); ok {
			a.Scope = blokScope("info")
			b.actie(a)
		}
	}
}

func toetsPagina(b *pagina, s *sessie.Sessie, t *toets.Toets) {
	if s.Nagekeken {
		uitslag(b, s, t)
	}
	nr := 0
	for _, o := range t.Onderdelen {
		start, eind := "", ""
		b.ouder = "deel:" + o.Sleutel
		for i, v := range s.Vragen {
			if v.Item.Sectie != o.Sleutel {
				continue
			}
			nr = i + 1
			sleutel := "q" + strconv.Itoa(nr)
			eerste := len(b.p.Blocks)
			b.vraag(v, vraagOpties{sleutel: sleutel, nr: nr, sid: s.ID, tekens: t.Tekens}, t.BronTekst)
			if start == "" {
				start = b.p.Blocks[eerste].ID
			}
			eind = b.p.Blocks[len(b.p.Blocks)-1].ID
		}
		b.ouder = ""
		if start != "" {
			b.sectie("deel:"+o.Sleutel, o.Titel, start, eind)
		}
	}
	if !s.Nagekeken {
		b.actie(halyard.Action{ID: "nakijken", Kind: halyard.KindSubmit, Label: "Nakijken", Weight: "main", Scope: paginaScope(),
			Confirm: nakijkVraag(s)})
		return
	}
	for _, v := range s.Vragen {
		if v.Score < 1 {
			b.actie(submit("foutOpnieuw", "Alleen foute vragen opnieuw", ""))
			break
		}
	}
	b.terug("nieuw", "Nieuwe toets", "/toets/"+t.ID, "main")
}

// nakijkVraag waarschuwt voor vragen zonder antwoord.
func nakijkVraag(s *sessie.Sessie) string {
	leeg := 0
	for _, v := range s.Vragen {
		if !v.Klaar && !v.Item.Q.Volledig(v.Antwoord) {
			leeg++
		}
	}
	if leeg == 0 {
		return ""
	}
	return fmt.Sprintf("Je hebt %s nog niet (helemaal) beantwoord. Toch nakijken?", meervoud(leeg, "vraag", "vragen"))
}

func uitslag(b *pagina, s *sessie.Sessie, t *toets.Toets) {
	n := len(s.Vragen)
	var totaal, eerste float64
	inEen, herkanst := 0, 0
	type deel struct {
		s float64
		n int
	}
	per := map[string]*deel{}
	for _, v := range s.Vragen {
		totaal += v.Punten
		eerste += v.Eerste
		if v.Eerste == 1 {
			inEen++
		}
		if v.Pogingen > 0 && v.Score == 1 {
			herkanst++
		}
		d := per[v.Item.Sectie]
		if d == nil {
			d = &deel{}
			per[v.Item.Sectie] = d
		}
		d.s += v.Punten
		d.n++
	}
	pct := int(totaal/float64(n)*100 + 0.5)
	kop := fmt.Sprintf("%d%% · cijfer %s", pct, toets.Cijfer(totaal, n))
	r := []string{
		fmt.Sprintf("%s van %d punten. Open, koppel-, volgorde- en invulvragen tellen per onderdeel.", toets.Komma(totaal), n),
		fmt.Sprintf("**In één keer goed: %d van %d vragen.** Met alleen je eerste pogingen was je cijfer %s.", inEen, n, toets.Cijfer(eerste, n)),
	}
	if herkanst > 0 {
		r = append(r, fmt.Sprintf("Bij de tweede poging goed: %s. Wat je pas bij de tweede poging goed had, telt voor de helft.", meervoud(herkanst, "vraag", "vragen")))
	}
	var lijst []string
	for _, o := range t.Onderdelen {
		d := per[o.Sleutel]
		if d == nil {
			continue
		}
		p := int(d.s/float64(d.n)*100 + 0.5)
		regel := fmt.Sprintf("- %s %s: %d%%", map[bool]string{true: "✔", false: "✘"}[p >= 70], md(o.Titel), p)
		if p < 70 {
			regel += " – lees dit deel nog eens door"
		}
		lijst = append(lijst, regel)
	}
	r = append(r, strings.Join(lijst, "\n"), "Hieronder staat de uitleg bij elke vraag.")
	toon := "success"
	if pct < 55 {
		toon = "warning"
	}
	b.tekst("uitslag", kop, strings.Join(r, "\n\n"), kop+". "+fmt.Sprintf("In één keer goed: %d van %d.", inEen, n), toon)
}

func oefenPagina(b *pagina, s *sessie.Sessie, t *toets.Toets) {
	o := s.Oefen
	if o.I >= len(o.Rij) {
		r := []string{fmt.Sprintf("**%d van de %d vragen had je in één keer goed.**", o.InEen, o.Uniek)}
		if o.Tweede > 0 {
			r = append(r, fmt.Sprintf("%s je goed bij de tweede poging.", meervoud(o.Tweede, "vraag had", "vragen had")))
		}
		r = append(r, "Kies \"Stoppen\" om terug te gaan naar het startscherm. Daar kun je opnieuw oefenen, of de toets of flashcards kiezen.")
		b.tekst("klaar", "Klaar!", strings.Join(r, "\n\n"), fmt.Sprintf("Klaar! %d van de %d vragen in één keer goed.", o.InEen, o.Uniek), "success")
		return
	}
	v := o.Rij[o.I]
	tel := fmt.Sprintf("Vraag %d van %d · %d in één keer goed", o.I+1, len(o.Rij), o.InEen)
	if v.Item.Herhaal > 0 {
		tel += " · **herhaling**"
	}
	b.tekst("voortgang", "Voortgang", tel, strings.ReplaceAll(tel, "**", ""), "")
	sleutel := "q" + strconv.Itoa(o.I+1)
	b.vraag(v, vraagOpties{sleutel: sleutel, nr: o.I + 1, sid: s.ID, tekens: t.Tekens}, t.BronTekst)
	if v.Klaar {
		if v.Score < 1 && v.Item.Herhaal < 2 {
			b.tekst("terug", "Herhaling", "*Deze vraag komt later in deze ronde nog een keer terug.*", "Deze vraag komt later in deze ronde nog een keer terug.", "")
		}
		b.actie(submit("volgende", "Volgende →", "main"))
	}
}

// kaartID is het blok-id van de kaart van nu. Elke beurt heeft een eigen id:
// zie sessie.Kaarten.
func kaartID(k *sessie.Kaarten) string { return "kaart-" + strconv.Itoa(k.Beurt) }

// kaartRegel legt uit wanneer een kaart goed gekend is (leerdata.Kaart.Na).
var kaartRegel = fmt.Sprintf("Een kaart is goed gekend als je hem op %d dagen meteen wist. "+
	"Na \"Nog niet\" begin je opnieuw, en telt pas een volgende dag weer.", leerdata.BakjeGekend)

func kaartPagina(b *pagina, s *sessie.Sessie, t *toets.Toets) {
	k := s.Kaart
	id := kaartID(k)
	stand := fmt.Sprintf("Nog %d kaarten in deze ronde · %d van %d begrippen goed gekend", len(k.Stapel), k.Gekend(), len(k.Alle))
	plat := fmt.Sprintf("Nog %d kaarten in deze ronde, %d van %d begrippen goed gekend.", len(k.Stapel), k.Gekend(), len(k.Alle))
	// Alleen aan het begin en het eind: bij elke kaart staat het in de weg.
	if k.Bewaart && (k.Gedaan == 0 || len(k.Stapel) == 0) {
		stand, plat = stand+"\n\n"+kaartRegel, plat+" "+kaartRegel
	}
	b.tekst("stand", "Voortgang", stand, plat, "")
	switch {
	case len(k.Alle) == 0:
		b.tekst(id, "Geen kaarten", "Voor deze onderdelen zijn nog geen flashcards.", "Voor deze onderdelen zijn nog geen flashcards.", "")
	case len(k.Stapel) == 0:
		b.tekst(id, "Ronde klaar!", fmt.Sprintf("Je hebt %d kaarten bekeken.", k.Gedaan), fmt.Sprintf("Ronde klaar! Je hebt %d kaarten bekeken.", k.Gedaan), "success")
		b.actie(submit("ronde", "Nog een ronde", "main"))
	default:
		bg := k.Alle[k.Stapel[0]]
		voor, achter := bg.Term, bg.Uitleg
		vraag := "Bedenk eerst zelf wat dit betekent. Draai dan de kaart om."
		if k.Andersom {
			voor, achter = achter, voor
			vraag = "Bedenk eerst zelf welk begrip dit is. Draai dan de kaart om."
		}
		achterMd := md(achter)
		if bg.Bron != "" {
			achterMd += "\n\n📖 " + md(t.BronTekst(bg.Bron))
		}
		label := fmt.Sprintf("Kaart %d van %d", k.Gedaan+1, k.Gedaan+len(k.Stapel))
		if b.caps.Has(vocab.TypeFlashcardV1) {
			props := halyard.Props{"front": md(voor), "back": achterMd, "hint": vraag}
			if bg.Figuur != "" {
				props["image"], props["alt"] = "/figuren/"+bg.Figuur+".svg", "Figuur bij "+bg.Term
			}
			b.blok(halyard.Block{ID: id, Type: vocab.TypeFlashcardV1, Label: label, Props: props, Class: "kaart"})
		} else {
			// Zonder flashcard: de voorkant en de achterkant als tekst. De
			// knoppen staan bij de voorkant, dus die krijgt de class.
			b.tekst(id, label, "**"+md(voor)+"**\n\n"+md(vraag), voor, "")
			b.p.Blocks[len(b.p.Blocks)-1].Class = "kaart"
			b.tekst("achter", "Achterkant", achterMd, achter, "")
		}
		if b.p.Classes == nil {
			b.p.Classes = map[string]halyard.Class{}
		}
		b.p.Classes["kaart"] = halyard.Class{Actions: []string{"niet", "wist"}}
		scope := blokScope(id)
		b.actie(halyard.Action{ID: "niet", Kind: halyard.KindSubmit, Label: "✘ Nog niet", Scope: scope, Key: "n"})
		b.actie(halyard.Action{ID: "wist", Kind: halyard.KindSubmit, Label: "✔ Wist ik", Weight: "main", Scope: scope, Key: "w"})
	}
	label := "Andersom: eerst de uitleg"
	if k.Andersom {
		label = "Gewoon: eerst het begrip"
	}
	b.actie(submit("andersom", label, ""))
	// Met login is er één plek die wist: "Mijn gegevens".
	if !k.Bewaart {
		b.actie(halyard.Action{ID: "wis", Kind: halyard.KindSubmit, Label: "Wis voortgang", Scope: paginaScope(),
			Confirm: "Alle voortgang van de flashcards wissen?"})
	}
}
