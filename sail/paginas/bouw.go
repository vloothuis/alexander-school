// Package paginas bouwt de Halyard-pagina's van de oefentoetsen en verwerkt
// de submits. Zie sail/ONTWERP.md, hoofdstuk 4.
package paginas

import (
	"fmt"
	"strings"

	"github.com/vloothuis-lieuwes/halyard-components/go/vocab"
	halyard "github.com/vloothuis-lieuwes/halyard/go"
	"github.com/vloothuis-lieuwes/halyard/go/domain/manifest"
)

// Typen van blokken en markup.
const (
	typeEntry   = "halyard.entry@1"
	typeInput   = "halyard.input@1"
	typeSection = "halyard.section@1"
	typeForm    = "halyard.form@1"
)

// pagina is een pagina in opbouw.
type pagina struct {
	caps manifest.Caps
	p    *halyard.Page
	// ouder is de sectie waarin nieuwe formulieren vallen. Halyard nest
	// markup alleen via een expliciete parent.
	ouder string
}

func nieuw(caps manifest.Caps, path, titel, positie string) *pagina {
	return &pagina{caps: caps, p: &halyard.Page{Halyard: halyard.Version, Path: path, Title: titel, Position: positie,
		Blocks: []halyard.Block{}}}
}

func (b *pagina) blok(x halyard.Block) { b.p.Blocks = append(b.p.Blocks, x) }

func (b *pagina) actie(a halyard.Action) { b.p.Actions = append(b.p.Actions, a) }

func (b *pagina) sectie(id, label, start, end string) {
	b.p.Markup = append(b.p.Markup, halyard.Markup{ID: id, Kind: typeSection, Label: label, Start: start, End: end})
}

// tekst voegt een blok tekst toe: Markdown voor een client met text@1,
// anders platte tekst in een entry. Markdown toont nooit ruwe HTML.
func (b *pagina) tekst(id, label, markdown, plat string, toon string) {
	x := halyard.Block{ID: id, Label: label}
	if b.caps.Has(vocab.TypeTextV1) {
		x.Type, x.Props = vocab.TypeTextV1, halyard.Props{"text": plat, "markdown": markdown}
	} else {
		x.Type, x.Props = typeEntry, halyard.Props{"text": plat}
	}
	switch {
	case toon == "":
	case b.caps.Has(vocab.TypeSurfaceV1):
		// Een gekleurd vlak om de feedback, zoals in de statische versie. De
		// ✔ of ✘ in de titel zegt de uitslag zonder kleur.
		x.Decor = []halyard.Decoration{{Name: vocab.TypeSurfaceV1,
			Props: halyard.Props{"variant": "well", "tone": toon, "inset": "lg"}}}
	case b.caps.Has(vocab.TypeToneV1):
		// De client tekent het icoon van de toon; een ✔ of ✘ in de titel
		// zou dubbel zijn. De titel zegt de uitslag nog in woorden.
		x.Decor = []halyard.Decoration{{Name: vocab.TypeToneV1, Props: halyard.Props{"tone": toon}}}
		x.Label = strings.TrimPrefix(strings.TrimPrefix(label, "✔ "), "✘ ")
	}
	b.blok(x)
}

// veld voegt een invoervak toe, met extra decoraties zoals een oordeel per
// keuze.
func (b *pagina) veld(id, label string, props halyard.Props, toon string, extra ...halyard.Decoration) {
	x := halyard.Block{ID: id, Type: typeInput, Label: label, Props: props}
	if toon != "" && b.caps.Has(vocab.TypeToneV1) {
		x.Decor = []halyard.Decoration{{Name: vocab.TypeToneV1, Props: halyard.Props{"tone": toon}}}
	}
	x.Decor = append(x.Decor, extra...)
	b.blok(x)
}

func (b *pagina) formulier(id, label, start, end string) {
	b.p.Markup = append(b.p.Markup, halyard.Markup{ID: id, Kind: typeForm, Label: label, Start: start, End: end,
		Parent: b.ouder})
}

func paginaScope() halyard.Scope { return halyard.Scope{Level: halyard.LevelPage} }

func markupScope(id string) halyard.Scope {
	return halyard.Scope{Level: halyard.LevelMarkup, Target: &halyard.Target{ID: id}}
}

func blokScope(id string) halyard.Scope {
	return halyard.Scope{Level: halyard.LevelBlock, Target: &halyard.Target{ID: id}}
}

func open(id, label, naar, gewicht string) halyard.Action {
	return halyard.Action{ID: id, Kind: halyard.KindOpen, Label: label, To: naar, Weight: gewicht, Scope: paginaScope()}
}

// terug gaat terug naar pagina naar, en haalt de schermen daarboven weg.
// Zo komt "terug" in de client niet opnieuw in een gestopte toets. Een
// client zonder nav@1 krijgt de terugval van core 10.1: een gewone open.
func (b *pagina) terug(id, label, naar, gewicht string) {
	a := open(id, label, naar, gewicht)
	if b.caps.Has(halyard.NavCap) {
		a.Kind, a.To, a.Until = halyard.KindDismiss, "", naar
	}
	b.actie(a)
}

func submit(id, label, gewicht string) halyard.Action {
	return halyard.Action{ID: id, Kind: halyard.KindSubmit, Label: label, Weight: gewicht, Scope: paginaScope()}
}

func keuzes(waarden, labels []string) []halyard.Choice {
	uit := make([]halyard.Choice, len(waarden))
	for i, w := range waarden {
		uit[i] = halyard.Choice{Value: w, Label: labels[i]}
	}
	return uit
}

// regeleinden zijn alle tekens die een Markdown-client als nieuwe regel kan
// lezen. md maakt er "\n" van, zodat elke regel zijn eigen escape krijgt.
var regeleinden = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\u0085", "\n", "\u2028", "\n", "\u2029", "\n")

// md maakt tekst veilig voor Markdown: tekens die opmaak beginnen, krijgen
// een backslash. Zo wordt een vraag of antwoord nooit opmaak of een link.
// Tekens die alleen aan het begin van een regel opmaak zijn (kop, lijst),
// krijgen alleen daar een backslash. Zo blijft de tekst ook leesbaar
// in een client die geen escapes kent.
func md(s string) string {
	var sb strings.Builder
	regels := strings.Split(regeleinden.Replace(s), "\n")
	for i, r := range regels {
		if i > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString(mdRegel(r))
	}
	return sb.String()
}

func mdRegel(s string) string {
	var sb strings.Builder
	inhoud := strings.TrimLeft(s, " \t")
	sb.WriteString(s[:len(s)-len(inhoud)])
	if inhoud != "" && strings.ContainsRune("#+-", rune(inhoud[0])) && !strings.HasPrefix(inhoud, "--") {
		sb.WriteByte('\\')
	} else if n := len(inhoud) - len(strings.TrimLeft(inhoud, "0123456789")); n > 0 && n < len(inhoud) &&
		(inhoud[n] == '.' || inhoud[n] == ')') && (n+1 == len(inhoud) || inhoud[n+1] == ' ' || inhoud[n+1] == '\t') {
		// "1. tekst" zou een genummerde lijst worden.
		sb.WriteString(inhoud[:n])
		sb.WriteByte('\\')
		inhoud = inhoud[n:]
	}
	rs := []rune(inhoud)
	for i, r := range rs {
		// Twee of meer "-" achter elkaar krijgen allemaal een backslash:
		// anders blijft "<!--" het begin van een HTML-commentaar dat de rest
		// van de tekst verbergt.
		streep := r == '-' && (i > 0 && rs[i-1] == '-' || i+1 < len(rs) && rs[i+1] == '-')
		if streep || strings.ContainsRune("\\`*_[]<>~|", r) {
			sb.WriteByte('\\')
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

// subscript schrijft x_top als x met top eronder, met Unicode-subscripts
// waar die bestaan.
var sub = map[rune]rune{'a': 'ₐ', 'e': 'ₑ', 'h': 'ₕ', 'i': 'ᵢ', 'j': 'ⱼ', 'k': 'ₖ', 'l': 'ₗ', 'm': 'ₘ', 'n': 'ₙ', 'o': 'ₒ',
	'p': 'ₚ', 'r': 'ᵣ', 's': 'ₛ', 't': 'ₜ', 'u': 'ᵤ', 'v': 'ᵥ', 'x': 'ₓ', '0': '₀', '1': '₁', '2': '₂', '3': '₃', '4': '₄',
	'5': '₅', '6': '₆', '7': '₇', '8': '₈', '9': '₉'}

func subscript(s string) string {
	var sb strings.Builder
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		if rs[i] != '_' || i+1 >= len(rs) {
			sb.WriteRune(rs[i])
			continue
		}
		j, ok := i+1, true
		for j < len(rs) && (rs[j] >= 'a' && rs[j] <= 'z' || rs[j] >= 'A' && rs[j] <= 'Z') {
			if _, bestaat := sub[rs[j]|0x20]; !bestaat {
				ok = false
			}
			j++
		}
		if j == i+1 || !ok {
			sb.WriteRune(rs[i])
			continue
		}
		for _, r := range rs[i+1 : j] {
			sb.WriteRune(sub[r|0x20])
		}
		i = j - 1
	}
	return sb.String()
}

func meervoud(n int, een, meer string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, een)
	}
	return fmt.Sprintf("%d %s", n, meer)
}
