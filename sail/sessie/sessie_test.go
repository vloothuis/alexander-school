package sessie

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/vloothuis/alexander-school/sail/toets"
)

type klok struct{ t time.Time }

func (k *klok) nu() time.Time { return k.t }

func opslag(k *klok) *Opslag {
	o := NieuweOpslag()
	o.nu = k.nu
	return o
}

func TestVolWeigertNieuweSessies(t *testing.T) {
	k := &klok{time.Unix(0, 0)}
	o := opslag(k)
	o.MaxAantal = 2
	for range 2 {
		if err := o.Bewaar(&Sessie{}, ""); err != nil {
			t.Fatal(err)
		}
	}
	if err := o.Bewaar(&Sessie{}, ""); !errors.Is(err, ErrVol) {
		t.Fatalf("derde sessie: %v, verwacht ErrVol", err)
	}
	if o.Aantal() != 2 {
		t.Fatalf("lopende sessies weg: %d", o.Aantal())
	}

	o = opslag(k)
	groot := &Sessie{Vragen: []*Vraag{{Item: toets.Item{Q: toets.Instantie{Tekst: strings.Repeat("x", 1000)}}}}}
	o.MaxBytes = Grootte(groot) + 10
	if err := o.Bewaar(groot, ""); err != nil {
		t.Fatal(err)
	}
	if err := o.Bewaar(&Sessie{Vragen: groot.Vragen}, ""); !errors.Is(err, ErrVol) {
		t.Fatalf("over MaxBytes: %v, verwacht ErrVol", err)
	}
}

func TestVerloop(t *testing.T) {
	k := &klok{time.Unix(0, 0)}
	o := opslag(k)
	s := &Sessie{}
	if err := o.Bewaar(s, ""); err != nil {
		t.Fatal(err)
	}
	// Gebruik houdt de sessie in leven, tot MaxDuur.
	for k.t.Sub(time.Unix(0, 0)) < o.MaxDuur-o.Verloop {
		k.t = k.t.Add(o.Verloop - time.Minute)
		if o.Haal(s.ID, "") == nil {
			t.Fatalf("na %v weg terwijl hij gebruikt werd", k.t.Sub(time.Unix(0, 0)))
		}
	}
	k.t = time.Unix(0, 0).Add(o.MaxDuur + time.Second)
	if o.Haal(s.ID, "") != nil {
		t.Fatal("sessie leeft langer dan MaxDuur")
	}

	s2 := &Sessie{}
	if err := o.Bewaar(s2, ""); err != nil {
		t.Fatal(err)
	}
	k.t = k.t.Add(o.Verloop + time.Second)
	if o.Haal(s2.ID, "") != nil {
		t.Fatal("ongebruikte sessie niet verlopen")
	}
	if o.Aantal() != 0 || o.totaal != 0 {
		t.Fatalf("na verloop: %d sessies, %d bytes", o.Aantal(), o.totaal)
	}
}

// Een oefenrij groeit met herhalingen; Grootte rekent die vooraf mee.
func TestGrootteOefenenMetHerhalingen(t *testing.T) {
	v := &Vraag{Item: toets.Item{Q: toets.Instantie{Tekst: strings.Repeat("x", 1000)}}}
	begin := Grootte(&Sessie{Oefen: &Oefenen{Rij: []*Vraag{v}}})
	// De rij als hij helemaal gegroeid is, elke vraag één keer geteld.
	var rij []*Vraag
	for h := range MaxHerhaal + 1 {
		w := *v
		w.Item.Herhaal = h
		rij = append(rij, &w)
	}
	echt := Grootte(&Sessie{Vragen: rij})
	if echt > begin {
		t.Fatalf("gegroeide rij %d > gereserveerd %d", echt, begin)
	}
}

func TestEigenaar(t *testing.T) {
	k := &klok{time.Unix(0, 0)}
	o := opslag(k)
	o.MaxEigen = 2
	maak := func(wie string) *Sessie {
		t.Helper()
		k.t = k.t.Add(time.Second)
		s := &Sessie{}
		if err := o.Bewaar(s, wie); err != nil {
			t.Fatal(err)
		}
		return s
	}
	a1, a2, b1 := maak("a"), maak("a"), maak("b")
	for _, wie := range []string{"b", ""} {
		if o.Haal(a1.ID, wie) != nil {
			t.Errorf("%q krijgt de sessie van a", wie)
		}
	}
	// a1 is nu het laatst gebruikt. Dat b hem probeerde, telt niet voor a2.
	k.t = k.t.Add(time.Second)
	o.Haal(a1.ID, "a")
	k.t = k.t.Add(time.Second)
	o.Haal(a2.ID, "b")
	a3 := maak("a")
	if o.Haal(a2.ID, "a") != nil || o.Haal(a1.ID, "a") == nil || o.Haal(a3.ID, "a") == nil || o.Haal(b1.ID, "b") == nil {
		t.Error("de verkeerde sessie is vervallen")
	}
	// De opslag is vol, maar de eigen oude sessie maakt plaats. Een ander
	// krijgt ErrVol, en verliest dan niets.
	o.MaxAantal = 3
	maak("a")
	if err := o.Bewaar(&Sessie{}, "b"); !errors.Is(err, ErrVol) || o.Haal(b1.ID, "b") == nil || o.Aantal() != 3 {
		t.Errorf("vol: %v, %d sessies", err, o.Aantal())
	}
	// Te groot: ook dan blijft de oude sessie.
	o.MaxBytes = o.totaal
	groot := &Sessie{Vragen: []*Vraag{{Item: toets.Item{Q: toets.Instantie{Tekst: strings.Repeat("x", 1000)}}}}}
	if err := o.Bewaar(groot, "a"); !errors.Is(err, ErrVol) || o.Aantal() != 3 {
		t.Errorf("te groot: %v, %d sessies", err, o.Aantal())
	}
	// Per leerling geldt ook een grens in bytes: de oudste wijken.
	o.MaxAantal, o.MaxBytes, o.MaxEigen = 100, 1<<20, 20
	b2 := maak("b")
	o.MaxEigenBytes = Grootte(groot) + Grootte(b2)
	if err := o.Bewaar(groot, "b"); err != nil || o.Haal(b1.ID, "b") != nil || o.Haal(b2.ID, "b") == nil || o.Aantal() != 4 {
		t.Errorf("bytes per leerling: %v, %d sessies", err, o.Aantal())
	}
	// Zonder login gelden de grenzen per leerling niet.
	o.MaxEigen, o.MaxEigenBytes = 1, 1
	for range 5 {
		maak("")
	}
	if o.Aantal() != 9 {
		t.Errorf("%d sessies, verwacht 9", o.Aantal())
	}
}
