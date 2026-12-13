// Package sessie bewaart de toetsen die leerlingen maken, in het geheugen.
// Een sessie bevat geen naam of andere persoonsgegevens, alleen de vragen,
// de antwoorden en de pogingen. Zie sail/ONTWERP.md, hoofdstuk 4 en 6.
package sessie

import (
	"crypto/rand"
	"encoding/base32"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/vloothuis/alexander-school/sail/toets"
)

// Modus is wat de leerling doet.
type Modus string

// De modi.
const (
	ModusToets   Modus = "toets"
	ModusOefen   Modus = "oefen"
	ModusKaarten Modus = "kaarten"
)

// Vraag is de stand van één vraag.
type Vraag struct {
	Item     toets.Item
	Antwoord toets.Antwoorden
	Pogingen int // 1 na een eerste poging die niet goed was
	Eerste   float64
	Klaar    bool
	Score    float64
	Punten   float64
	// Laatste is de beoordeling van de laatste poging: na een eerste poging
	// voor het markeren, daarna voor de feedback.
	Laatste *toets.Beoordeling
	// Uitgesloten: meerkeuze-opties die de leerling al fout koos.
	Uitgesloten []string
	// PositieNa is de positie van de sessiepagina vlak na de eerste poging.
	// Een oudere positie komt van een pagina zonder de uitslag daarvan.
	PositieNa int
}

// Vast meldt of vakje naam niet meer mag veranderen: de vraag is klaar, of
// het vakje was bij de eerste poging al goed.
func (v *Vraag) Vast(naam string) bool {
	if v.Klaar {
		return true
	}
	if v.Pogingen == 0 || v.Laatste == nil || len(v.Laatste.Delen) == 0 || v.Item.Q.Tijdlijn {
		return false
	}
	for i, n := range v.Item.Q.Namen() {
		if n == naam && i < len(v.Laatste.Delen) {
			return v.Laatste.Delen[i]
		}
	}
	return false
}

// Poging kijkt de vraag na. Bij een eerste poging die niet goed is, krijgt
// de leerling nog een kans: Poging geeft dan true. laatste: geen herkansing
// meer, zoals bij "Nakijken".
func (v *Vraag) Poging(laatste bool) (herkans bool) {
	if v.Klaar {
		return false
	}
	b := v.Item.Q.Beoordeel(v.Antwoord)
	v.Laatste = &b
	if v.Pogingen == 0 && !laatste && b.Score < 1 {
		v.Pogingen, v.Eerste = 1, b.Score
		if v.Item.Q.Soort == toets.MC && v.Antwoord[toets.VeldAntwoord] != "" {
			v.Uitgesloten = append(v.Uitgesloten, v.Antwoord[toets.VeldAntwoord])
			delete(v.Antwoord, toets.VeldAntwoord)
		}
		return true
	}
	v.Klaar, v.Score = true, b.Score
	if v.Pogingen == 0 {
		v.Eerste, v.Punten = b.Score, b.Score
	} else {
		v.Punten = v.Eerste + max(0, b.Score-v.Eerste)/2
	}
	return false
}

// Oefenen is de stand van een oefenronde.
type Oefenen struct {
	Rij    []*Vraag
	I      int
	InEen  int
	Tweede int
	Uniek  int
}

// Kaarten is de stand van een flashcardronde.
type Kaarten struct {
	Alle     []toets.Begrip
	Stapel   []int          // plekken in Alle; de eerste is de kaart van nu
	Bakjes   map[string]int // per term: 0 tot 5
	Gedaan   int
	Andersom bool
	// Beurt telt elke getoonde kaart in de sessie. Het blok-id van de kaart
	// bevat hem, dus een tweede tik op een oude kaart wordt geweigerd, en de
	// volgende kaart begint altijd op de voorkant.
	Beurt int
}

// Bakje geeft het bakje van een term.
func (k *Kaarten) Bakje(term string) int { return k.Bakjes[term] }

// Gekend telt de begrippen in bakje 3 of hoger.
func (k *Kaarten) Gekend() int {
	n := 0
	for _, b := range k.Alle {
		if k.Bakjes[b.Term] >= 3 {
			n++
		}
	}
	return n
}

// Volgende verwerkt "Wist ik" (wist) of "Nog niet".
func (k *Kaarten) Volgende(wist bool) {
	if len(k.Stapel) == 0 {
		return
	}
	nu := k.Stapel[0]
	term := k.Alle[nu].Term
	if wist {
		k.Bakjes[term] = min(5, k.Bakjes[term]+1)
	} else {
		k.Bakjes[term] = 0
	}
	k.Stapel = k.Stapel[1:]
	k.Gedaan++
	k.Beurt++
	if !wist {
		plek := min(3, len(k.Stapel))
		k.Stapel = append(k.Stapel[:plek], append([]int{nu}, k.Stapel[plek:]...)...)
	}
}

// Sessie is één toets, oefenronde of flashcardronde.
type Sessie struct {
	Mu sync.Mutex // bewaakt alles hieronder

	ID      string
	ToetsID string
	Modus   Modus
	Code    uint32
	Delen   []string
	Max     int

	Vragen    []*Vraag // toets
	Nagekeken bool
	Oefen     *Oefenen
	Kaart     *Kaarten
	Meldingen []string // vragen die niet gemaakt konden worden

	// Versie telt elke wijziging; het is de positie van de pagina.
	Versie int

	begin   time.Time
	laatst  time.Time
	grootte int
}

// Raak markeert de sessie als gebruikt en hoogt de versie op.
func (s *Sessie) Raak() { s.Versie++ }

// Positie is de positie van de sessiepagina zoals hij nu is.
func (s *Sessie) Positie() int { return s.Versie + 1 }

// Fouten in de opslag.
var (
	ErrVol = errors.New("er zijn te veel toetsen tegelijk bezig; probeer het over een paar minuten opnieuw")
)

// Opslag houdt de sessies.
type Opslag struct {
	mu        sync.Mutex
	sessies   map[string]*Sessie
	totaal    int
	MaxAantal int
	MaxBytes  int
	Verloop   time.Duration // zonder gebruik
	MaxDuur   time.Duration // ook bij gebruik
	nu        func() time.Time
}

// NieuweOpslag maakt een opslag met de limieten uit het dreigingsmodel.
func NieuweOpslag() *Opslag {
	return &Opslag{sessies: map[string]*Sessie{}, MaxAantal: 5000, MaxBytes: 64 << 20, Verloop: 4 * time.Hour,
		MaxDuur: 12 * time.Hour, nu: time.Now}
}

// MaxHerhaal is hoe vaak een vraag bij oefenen hoogstens terugkomt.
const MaxHerhaal = 2

// Grootte schat het geheugen van een sessie, met elk vakje op zijn maximum.
func Grootte(s *Sessie) int {
	n := 512
	tel := func(v *Vraag) {
		q := &v.Item.Q
		n += 256 + len(q.Tekst) + len(q.SVG) + len(q.Uitleg) + len(q.Model)
		for _, o := range q.Opties {
			n += len(o)
		}
		for _, w := range q.Uitwerking {
			n += len(w)
		}
		for _, naam := range q.Namen() {
			n += toets.MaxLengte(q, naam)
		}
	}
	for _, v := range s.Vragen {
		tel(v)
	}
	if s.Oefen != nil {
		// Een fout beantwoorde vraag komt tot twee keer terug in de rij
		// (paginas, controleer). Reken die herhalingen nu al mee.
		for _, v := range s.Oefen.Rij {
			for range MaxHerhaal + 1 - v.Item.Herhaal {
				tel(v)
			}
		}
	}
	if s.Kaart != nil {
		for _, b := range s.Kaart.Alle {
			n += 64 + len(b.Term) + len(b.Uitleg)
		}
	}
	return n
}

// Bewaar zet een nieuwe sessie in de opslag en geeft hem een id. Is de
// opslag vol, dan geeft Bewaar ErrVol; lopende sessies blijven bestaan.
func (o *Opslag) Bewaar(s *Sessie) error {
	id, err := nieuwID()
	if err != nil {
		return err
	}
	g := Grootte(s)
	o.mu.Lock()
	defer o.mu.Unlock()
	o.ruimOp()
	if len(o.sessies) >= o.MaxAantal || o.totaal+g > o.MaxBytes {
		return ErrVol
	}
	s.ID, s.begin, s.laatst, s.grootte = id, o.nu(), o.nu(), g
	o.sessies[id] = s
	o.totaal += g
	return nil
}

// Haal geeft een sessie, of nil als hij niet bestaat of verlopen is.
func (o *Opslag) Haal(id string) *Sessie {
	o.mu.Lock()
	defer o.mu.Unlock()
	s := o.sessies[id]
	if s == nil {
		return nil
	}
	if o.verlopen(s) {
		o.verwijder(id)
		return nil
	}
	s.laatst = o.nu()
	return s
}

// Aantal geeft het aantal sessies.
func (o *Opslag) Aantal() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(o.sessies)
}

func (o *Opslag) verwijder(id string) {
	o.totaal -= o.sessies[id].grootte
	delete(o.sessies, id)
}

// verlopen meldt of s te lang niet gebruikt is of te oud is.
func (o *Opslag) verlopen(s *Sessie) bool {
	nu := o.nu()
	return nu.Sub(s.laatst) > o.Verloop || nu.Sub(s.begin) > o.MaxDuur
}

// ruimOp gooit verlopen sessies weg. Aanroepen met o.mu.
func (o *Opslag) ruimOp() {
	for id, s := range o.sessies {
		if o.verlopen(s) {
			o.verwijder(id)
		}
	}
}

var codering = base32.StdEncoding.WithPadding(base32.NoPadding)

// nieuwID maakt een id van 128 bits uit crypto/rand.
func nieuwID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return strings.ToLower(codering.EncodeToString(b)), nil
}

// GeldigID meldt of id de vorm van een sessie-id heeft.
func GeldigID(id string) bool {
	if len(id) != 26 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= '2' && r <= '7') {
			return false
		}
	}
	return true
}
