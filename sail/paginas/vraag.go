package paginas

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/vloothuis-lieuwes/halyard-components/go/vocab"
	halyard "github.com/vloothuis-lieuwes/halyard/go"

	nk "github.com/vloothuis/alexander-school/sail/nakijken"
	"github.com/vloothuis/alexander-school/sail/sessie"
	"github.com/vloothuis/alexander-school/sail/toets"
)

// Acties per vraag. De sleutel van de vraag staat erachter: "controleer:q3".
const (
	actieBewaar     = "bewaar"
	actieControleer = "controleer"
)

// invoerNaam is de naam van een vakje op de pagina: per vraag uniek.
func invoerNaam(sleutel, veld string) string { return sleutel + "-" + veld }

// vraagOpties bepalen hoe een vraag getekend wordt.
type vraagOpties struct {
	sleutel string // "q3"
	nr      int
	sid     string   // sessie, voor de figuur van een som
	tekens  []string // knoppen bij een invulvraag, zoals é
}

// vraag tekent één vraag als formulier met de vraag als titel: figuur,
// vakjes en acties. Daaronder staat de feedback.
func (b *pagina) vraag(v *sessie.Vraag, o vraagOpties, bron func(string) string) {
	q := &v.Item.Q
	tekst := q.Tekst
	if q.Som {
		tekst = subscript(tekst)
	}
	kop := fmt.Sprintf("%d. %s", o.nr, tekst)
	eerste := len(b.p.Blocks)
	if q.SVG != "" {
		pad := fmt.Sprintf("/sessie/%s/figuur/%s.svg", o.sid, o.sleutel)
		b.tekst(o.sleutel+":fig", "", fmt.Sprintf("![Figuur bij vraag %d](%s)", o.nr, pad), "Figuur: zie de webversie.", "")
	}
	if q.Figuur != "" {
		pad := "/figuren/" + q.Figuur + ".svg"
		b.tekst(o.sleutel+":fig2", "", fmt.Sprintf("![Figuur bij vraag %d](%s)", o.nr, pad), "Figuur: zie de webversie.", "")
	}
	for i, naam := range q.Namen() {
		id := o.sleutel + ":" + naam
		if q.Tijdlijn && v.Vast(naam) {
			// Een vergrendeld veld tekent Halyard als tekst, en dan zou de
			// leerling de ruwe nummers zien. Toon de stappen zelf.
			b.tijdlijnTekst(id, q, v.Antwoord[naam])
			continue
		}
		label, props := b.invoer(v, i, naam)
		if q.Soort == toets.Vervoeg && len(o.tekens) > 0 {
			props["input"], props["choices"] = vocab.InputKeys, keuzes(o.tekens, o.tekens)
		}
		if label == "" {
			// Het enige vakje van de vraag heet zoals de vraag. De client
			// verbergt een label dat gelijk is aan de titel van het formulier
			// (core 6.5); voor een schermlezer blijft het de naam.
			label = kop
		}
		props["name"] = invoerNaam(o.sleutel, naam)
		props["value"] = v.Antwoord[naam]
		if q.Soort == toets.MC {
			props["value"] = mcLetter(q, v.Antwoord[naam])
		}
		if v.Vast(naam) {
			props["readonly"] = true
		}
		toon := ""
		if l := v.Laatste; l != nil && i < len(l.Delen) && !q.Tijdlijn {
			toon = map[bool]string{true: "success", false: "danger"}[l.Delen[i]]
			if !l.Delen[i] && !v.Klaar {
				voegHulpToe(props, "✘ Niet goed.")
			}
		}
		b.veld(id, label, props, toon, b.oordeel(v)...)
	}
	form := o.sleutel + ":form"
	b.formulier(form, kop, b.p.Blocks[eerste].ID, b.p.Blocks[len(b.p.Blocks)-1].ID)
	if !v.Klaar {
		b.actie(halyard.Action{ID: actieBewaar + ":" + o.sleutel, Kind: halyard.KindSubmit, Label: "Bewaar",
			Commit: "change", Form: form, Scope: markupScope(form)})
		// Meerkeuze heeft geen knop: kiezen is nakijken.
		if q.Soort != toets.MC {
			label := "Controleer"
			if v.Pogingen > 0 {
				label = "Controleer opnieuw"
			}
			b.actie(halyard.Action{ID: actieControleer + ":" + o.sleutel, Kind: halyard.KindSubmit, Label: label,
				Weight: "main", Form: form, Scope: markupScope(form)})
		}
	}
	b.feedback(v, o, bron)
}

// oordeel markeert de rondjes van een meerkeuzevraag: elk antwoord dat de
// leerling al probeerde als fout, en het juiste als goed. Het juiste pas als
// de vraag klaar is: eerder verklapt het het antwoord. De uitslag staat ook
// in de feedback eronder.
func (b *pagina) oordeel(v *sessie.Vraag) []halyard.Decoration {
	q := &v.Item.Q
	if q.Soort != toets.MC || !b.caps.Has(vocab.TypeVerdictV1) {
		return nil
	}
	var marks []vocab.Mark
	for _, x := range v.Uitgesloten {
		marks = append(marks, vocab.Mark{Key: mcLetter(q, x), Mark: vocab.MarkIncorrect})
	}
	if v.Klaar {
		if w := v.Antwoord[toets.VeldAntwoord]; w != q.Juist {
			marks = append(marks, vocab.Mark{Key: mcLetter(q, w), Mark: vocab.MarkIncorrect})
		}
		marks = append(marks, vocab.Mark{Key: mcLetter(q, q.Juist), Mark: vocab.MarkCorrect})
	}
	// Verdict slaat een lege letter over: geen antwoord.
	d, ok := vocab.Verdict(marks)
	if !ok {
		return nil
	}
	return []halyard.Decoration{d}
}

// tijdlijnTekst toont de volgorde die de leerling koos, als genummerde lijst.
func (b *pagina) tijdlijnTekst(id string, q *toets.Instantie, waarde string) {
	var regels, plat []string
	for j, i := range toets.TijdlijnVolgorde(waarde, len(q.Getoond)) {
		stap := q.Getoond[i]
		regels = append(regels, fmt.Sprintf("%d. %s", j+1, md(stap)))
		plat = append(plat, stap)
	}
	if len(plat) == 0 {
		regels, plat = []string{"*niets geplaatst*"}, []string{"niets geplaatst"}
	}
	b.tekst(id, "Jouw volgorde", strings.Join(regels, "\n"), strings.Join(plat, ", "), "")
}

// invoer geeft het label en de props van vakje i. Een leeg label: het vakje
// heeft geen eigen naam en hoort bij de vraag als geheel.
func (b *pagina) invoer(v *sessie.Vraag, i int, naam string) (string, halyard.Props) {
	q := &v.Item.Q
	switch q.Soort {
	case toets.MC:
		// Geen hulptekst met de letters voor een client zonder rondjes:
		// alleen de webclient komt langs de Origin-controle (ONTWERP, 6).
		letters, opties := mcKeuzes(q)
		return "", halyard.Props{"input": vocab.InputRadio, "choices": keuzes(letters, opties),
			"maxLength": len(mcCode(len(q.Opties) - 1))}
	case toets.Open:
		hulp := "Gebruik vaktermen."
		if q.Spelling != nk.Tolerant {
			hulp += " Spelling telt."
		}
		return "", halyard.Props{"input": "longtext", "maxLength": toets.MaxOpen, "help": hulp,
			"placeholder": "Typ hier je antwoord in hele zinnen…"}
	case toets.Koppel:
		return q.Paren[i][0], halyard.Props{"input": "choice", "choices": keuzes(q.Keuzes, q.Keuzes)}
	case toets.Volgorde:
		if q.Tijdlijn {
			waarden := make([]string, len(q.Getoond))
			for j := range q.Getoond {
				waarden[j] = strconv.Itoa(j + 1)
			}
			props := halyard.Props{"input": vocab.InputOrder, "choices": keuzes(waarden, q.Getoond), "maxLength": toets.MaxAnders,
				"help": "Tik de stappen aan in de goede volgorde (eerste of oudste eerst)."}
			return "", props
		}
		n := make([]string, len(q.Stappen))
		for j := range n {
			n[j] = strconv.Itoa(j + 1)
		}
		return q.Getoond[i], halyard.Props{"input": "choice", "choices": keuzes(n, n), "help": "1 = eerst"}
	}
	k := q.Vakjes[i]
	sub := func(s string) string {
		if q.Som {
			return subscript(strings.TrimSpace(s))
		}
		return strings.TrimSpace(s)
	}
	// Bij "y = [a] x + [b]" staat "x +" na het eerste vakje. Dat is het
	// label van het tweede vakje, dat zelf geen tekst ervoor heeft.
	label := sub(k.Voor)
	if label == "" && i > 0 && strings.TrimSpace(q.Vakjes[i-1].Na) != "" {
		label = "… " + sub(q.Vakjes[i-1].Na)
	}
	if label == "" && len(q.Vakjes) > 1 {
		label = fmt.Sprintf("Vakje %d", i+1)
	}
	props := halyard.Props{"input": "text", "maxLength": toets.MaxLengte(q, naam)}
	volgendeLeeg := i+1 < len(q.Vakjes) && strings.TrimSpace(q.Vakjes[i+1].Voor) == ""
	if k.Na != "" && !volgendeLeeg {
		voegHulpToe(props, "… "+sub(k.Na))
	}
	if i == len(q.Vakjes)-1 {
		switch {
		case q.Hint != "":
			voegHulpToe(props, q.Hint)
		case q.Som:
			voegHulpToe(props, "Een komma of een breuk zoals 5/2 mag ook.")
		case q.Soort == toets.Vervoeg:
			voegHulpToe(props, "Hoofdletters tellen niet, spelling wel.")
		}
	}
	return label, props
}

// feedback tekent wat de leerling na een poging ziet.
func (b *pagina) feedback(v *sessie.Vraag, o vraagOpties, bron func(string) string) {
	q, l := &v.Item.Q, v.Laatste
	if l == nil {
		return
	}
	id := o.sleutel + ":fb"
	if !v.Klaar {
		var kop, koos, koosPlat string
		switch {
		case q.Soort == toets.MC:
			// Noem het gekozen antwoord: niet elke client tekent het oordeel.
			kop = "✘ Dat is niet goed. Kies een ander antwoord."
			koos, koosPlat = jijKoos(v)
			koos, koosPlat = koos+"\n\n", koosPlat+". "
		case q.Soort == toets.Open:
			mis := l.M - l.N
			kop = fmt.Sprintf("✘ Er %s nog %d van de %d begrippen. Vul je antwoord aan.", map[bool]string{true: "ontbreekt", false: "ontbreken"}[mis == 1], mis, l.M)
		case l.M == 1:
			kop = "✘ Dat is niet goed. Probeer het nog een keer."
		default:
			kop = fmt.Sprintf("✘ %d van de %d goed. Verbeter de vakjes met ✘.", l.N, l.M)
		}
		uitleg := "Je krijgt nog één kans. Wat je nu nog verbetert, telt voor de helft."
		b.tekst(id, "Nog een kans", "**"+md(kop)+"**\n\n"+koos+md(uitleg), kop+" "+koosPlat+uitleg, "warning")
		return
	}
	var r []string // regels Markdown
	var plat []string
	regel := func(m, p string) { r = append(r, m); plat = append(plat, p) }
	toon := "warning"
	switch {
	case v.Score == 1:
		toon = "success"
	case v.Score == 0:
		toon = "danger"
	}
	kop := ""
	switch q.Soort {
	case toets.MC:
		if v.Score == 1 {
			kop = "✔ Goed!"
		} else {
			kop = "✘ Niet beantwoord."
			if m, p := jijKoos(v); p != "" {
				kop = "✘ Fout."
				regel(m, p)
			}
			regel("Juiste antwoord: **"+md(q.Juist)+"**", "Juiste antwoord: "+q.Juist)
		}
	case toets.Open:
		switch {
		case v.Score == 1:
			kop = "✔ Alle begrippen gevonden!"
		case strings.TrimSpace(v.Antwoord[toets.VeldAntwoord]) == "":
			kop = "✘ Niet beantwoord."
		default:
			kop = fmt.Sprintf("%d van %d begrippen gevonden", l.N, l.M)
		}
		regel("Deze begrippen moeten in je antwoord terugkomen:", "Deze begrippen moeten in je antwoord terugkomen:")
		for i, g := range q.Groepen {
			u := l.Groepen[i]
			teken := map[bool]string{true: "✔", false: "✘"}[u.Gevonden]
			extra := ""
			if u.Spelling != "" {
				extra = " (let op de spelling: " + strings.TrimSpace(u.Spelling) + ")"
			}
			regel("- "+teken+" "+md(g.Naam+extra), teken+" "+g.Naam+extra)
		}
		regel("**Voorbeeldantwoord:** "+md(q.Model), "Voorbeeldantwoord: "+q.Model)
		regel("*De computer controleert alleen of de begrippen erin staan. Lees het voorbeeldantwoord en kijk of jouw uitleg ook klopt.*",
			"De computer controleert alleen of de begrippen erin staan. Lees het voorbeeldantwoord en kijk of jouw uitleg ook klopt.")
	default:
		switch {
		case v.Score == 1:
			kop = "✔ Goed!"
		case l.M > 1:
			kop = fmt.Sprintf("%d van %d goed", l.N, l.M)
		default:
			kop = "✘ Fout."
		}
		r, plat = append(r, juisteRegels(q, v)...), append(plat, juisteRegels(q, v)...)
	}
	if q.Uitleg != "" && q.Soort != toets.Open {
		regel("**Uitleg:** "+md(q.Uitleg), "Uitleg: "+q.Uitleg)
	}
	if len(q.Uitwerking) > 0 {
		var u []string
		for _, w := range q.Uitwerking {
			u = append(u, md(subscript(w)))
		}
		regel("**Uitwerking:**  \n"+strings.Join(u, "  \n"), "Uitwerking: "+strings.Join(q.Uitwerking, " / "))
	}
	if q.Bron != "" {
		regel("📖 Hier vind je de uitleg: "+md(q.Bron), "Hier vind je de uitleg: "+q.Bron)
	}
	if v.Pogingen > 0 && !(q.Soort == toets.MC && v.Antwoord[toets.VeldAntwoord] == "") {
		regel("*Tweede poging: je krijgt "+toets.Komma(v.Punten)+" van 1 punt.*", "Tweede poging: je krijgt "+toets.Komma(v.Punten)+" van 1 punt.")
	}
	b.tekst(id, kop, strings.Join(r, "\n\n"), strings.Join(plat, " "), toon)
}

// jijKoos noemt het laatste meerkeuze-antwoord van de leerling, als Markdown
// en als tekst. Na een eerste foute poging zonder tweede antwoord is dat het
// geprobeerde antwoord. Leeg als er niets gekozen is.
func jijKoos(v *sessie.Vraag) (markdown, plat string) {
	w := v.Antwoord[toets.VeldAntwoord]
	if n := len(v.Uitgesloten); w == "" && n > 0 {
		w = v.Uitgesloten[n-1]
	}
	if w == "" {
		return "", ""
	}
	return "Jij koos: *" + md(w) + "*", "Jij koos: " + w
}

// juisteRegels zegt per paar, stap of vakje wat goed is.
func juisteRegels(q *toets.Instantie, v *sessie.Vraag) []string {
	var r []string
	l := v.Laatste
	if q.Soort == toets.Volgorde {
		r = append(r, "De goede volgorde:")
		for i, st := range q.Stappen {
			r = append(r, fmt.Sprintf("%d\\. %s", i+1, md(st)))
		}
		return []string{strings.Join(r, "  \n")}
	}
	for i := range l.Delen {
		goed := l.Delen[i]
		jij := strings.TrimSpace(v.Antwoord[q.Namen()[i]])
		if jij == "" {
			jij = "niets"
		}
		var links string
		switch q.Soort {
		case toets.Koppel:
			links = q.Paren[i][0] + " →"
		default:
			links = q.Vakjes[i].Voor
		}
		na := ""
		if q.Soort == toets.Vervoeg || q.Soort == toets.Som {
			na = " " + q.Vakjes[i].Na
		}
		s := fmt.Sprintf("%s %s **%s**%s", map[bool]string{true: "✔", false: "✘"}[goed], md(subscript(links)), md(q.JuisteWaarde(i)), md(subscript(na)))
		if !goed {
			s += " *(jij: " + md(jij) + ")*"
		}
		r = append(r, "- "+s)
	}
	return []string{strings.Join(r, "\n")}
}

// voegHulpToe zet tekst achter de hulptekst van een vakje.
func voegHulpToe(props halyard.Props, tekst string) {
	if oud, _ := props["help"].(string); oud != "" {
		tekst = oud + " " + tekst
	}
	props["help"] = tekst
}

// mcKeuzes geeft de letters en teksten van alle opties. De letter hoort bij
// de plek van de optie in q.Opties.
func mcKeuzes(q *toets.Instantie) (letters, opties []string) {
	for i := range q.Opties {
		letters = append(letters, mcCode(i))
	}
	return letters, q.Opties
}

// mcLetter geeft de letter van optie tekst, of "" als die er niet is.
func mcLetter(q *toets.Instantie, tekst string) string {
	if i := slices.Index(q.Opties, tekst); i >= 0 && tekst != "" {
		return mcCode(i)
	}
	return ""
}

// mcCode is de letter van optie i: a tot z, en daarna een getal.
func mcCode(i int) string {
	if i < 26 {
		return string(rune('a' + i))
	}
	return strconv.Itoa(i + 1)
}

// errGeprobeerd: de leerling koos een antwoord dat al fout bleek.
var errGeprobeerd = errors.New("antwoord al geprobeerd")

// mcTekst leest een gekozen letter. Alleen de letters van de opties tellen;
// een andere waarde geeft een fout. Een antwoord dat al fout bleek, geeft
// errGeprobeerd.
func mcTekst(q *toets.Instantie, v *sessie.Vraag, waarde string) (string, error) {
	letters, opties := mcKeuzes(q)
	l, err := vocab.ParseRadio(waarde, letters)
	if err != nil || l == "" {
		return "", err
	}
	w := opties[slices.Index(letters, l)]
	if slices.Contains(v.Uitgesloten, w) {
		return "", errGeprobeerd
	}
	return w, nil
}
