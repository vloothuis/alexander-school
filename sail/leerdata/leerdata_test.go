package leerdata

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var ctx = context.Background()

// klok is een klok die de test zet.
type klok struct {
	mu sync.Mutex
	t  time.Time
}

func (k *klok) nu() time.Time { k.mu.Lock(); defer k.mu.Unlock(); return k.t }
func (k *klok) zet(dag string) {
	t, err := time.ParseInLocation(time.DateOnly+" 15:04", dag+" 12:00", amsterdam)
	if err != nil {
		panic(err)
	}
	k.mu.Lock()
	k.t = t
	k.mu.Unlock()
}

func klokOp(dag string) *klok { k := &klok{}; k.zet(dag); return k }

// map_ is een map voor de database, met een spatie en een % in het pad.
func map_(t *testing.T) string { return filepath.Join(t.TempDir(), "leer data%20") }

func opent(t *testing.T, m string, k *klok) *Opslag {
	t.Helper()
	o, err := openOp(ctx, filepath.Join(m, "leerdata.db"), project(t), k.nu)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

// project is een map met een rela-schema.
func project(t *testing.T) string {
	t.Helper()
	p := t.TempDir()
	if err := os.WriteFile(filepath.Join(p, "schema.yaml"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func sluit(t *testing.T, o *Opslag) {
	t.Helper()
	if err := o.Sluit(); err != nil {
		t.Fatal(err)
	}
}

func voor(t *testing.T, o *Opslag, sub string) *Leerling {
	t.Helper()
	l, err := o.Voor(sub)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func pt(n int) *int { return &n }

func bewaar(t *testing.T, l *Leerling, a ...Antwoord) {
	t.Helper()
	if err := l.Bewaar(ctx, l.Telling(), a); err != nil {
		t.Fatal(err)
	}
}

func lees(t *testing.T, l *Leerling) *Gegevens {
	t.Helper()
	g, err := l.Lees(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestEersteAntwoordTelt(t *testing.T) {
	o := opent(t, map_(t), klokOp("2026-12-14"))
	defer sluit(t, o)
	anna, bram := voor(t, o, "usr_anna"), voor(t, o, "usr_bram")
	if g := lees(t, anna); g.Laatst != "" || len(g.Antwoorden) != 0 {
		t.Errorf("nieuwe leerling: %+v", g)
	}
	bewaar(t, anna, Antwoord{"VR-1", "OD-1", "2026-12-14", pt(40)}, Antwoord{"VR-2", "OD-1", "2026-12-14", nil})
	bewaar(t, anna, Antwoord{"VR-1", "OD-1", "2026-12-14", pt(100)}, Antwoord{"VR-1", "OD-1", "2026-12-13", pt(0)})
	g := lees(t, anna)
	var uit []string
	for _, a := range g.Antwoorden {
		s := "leeg"
		if a.Score != nil {
			s = fmt.Sprint(*a.Score)
		}
		uit = append(uit, a.Dag+" "+a.Vraag+" "+s)
	}
	if s := strings.Join(uit, ", "); s != "2026-12-13 VR-1 0, 2026-12-14 VR-1 40, 2026-12-14 VR-2 leeg" {
		t.Errorf("antwoorden: %s", s)
	}
	if g.Laatst != "2026-12-14" {
		t.Errorf("laatst gaat terug: %s", g.Laatst)
	}
	if g := lees(t, bram); len(g.Antwoorden) != 0 {
		t.Errorf("Bram ziet: %+v", g)
	}
	if _, err := o.Voor(""); err == nil {
		t.Error("een lege sub mag")
	}
}

func TestTegelijkGeeftEenRij(t *testing.T) {
	o := opent(t, map_(t), klokOp("2026-12-14"))
	defer sluit(t, o)
	var wg sync.WaitGroup
	weg, annuleer := context.WithCancel(ctx) // de browser is weg
	annuleer()
	for i := range 20 {
		wg.Go(func() {
			l, _ := o.Voor("usr_anna")
			if err := l.Bewaar(weg, 0, []Antwoord{{"VR-1", "OD-1", "2026-12-14", pt(i)}}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if g := lees(t, voor(t, o, "usr_anna")); len(g.Antwoorden) != 1 {
		t.Errorf("%d rijen", len(g.Antwoorden))
	}
	if err := voor(t, o, "usr_anna").Wis(weg); err != nil {
		t.Errorf("wissen stopt als de browser weggaat: %v", err)
	}
}

// TestWissenLaatNietsAchter zoekt na het wissen naar resten in alle
// bestanden, ook van de antwoorden zelf.
func TestWissenLaatNietsAchter(t *testing.T) {
	for ronde := range 12 {
		m := map_(t)
		o := opent(t, m, klokOp("2026-12-14"))
		anna, bram := voor(t, o, "usr_anna"), voor(t, o, "usr_bram")
		for d := range 10 + 7*ronde {
			dag := Dag(time.Date(2026, 1, 1+d, 12, 0, 0, 0, time.UTC))
			var a, b []Antwoord
			for v := range 5 {
				a = append(a, Antwoord{fmt.Sprintf("GEHEIM-%d", v), "GEHEIM-OD", dag, pt(v)})
				b = append(b, Antwoord{fmt.Sprintf("VR-%d", v), "OD-1", dag, pt(v)})
			}
			bewaar(t, anna, a...)
			bewaar(t, bram, b...)
			kies(t, anna, Keuze{fmt.Sprintf("GEHEIM-BG-%d", d), dag, true})
			kies(t, bram, Keuze{"BG-1", dag, true})
		}
		n := len(lees(t, bram).Antwoorden)
		telling := anna.Telling()
		if err := anna.Wis(ctx); err != nil {
			t.Fatal(err)
		}
		if g := lees(t, anna); len(g.Antwoorden)+len(g.Kaarten) != 0 || len(lees(t, bram).Antwoorden) != n || len(lees(t, bram).Kaarten) != 1 {
			t.Error("wissen raakt de verkeerde rijen")
		}
		if err := anna.Bewaar(ctx, telling, []Antwoord{{"GEHEIM-1", "GEHEIM-OD", "2026-12-14", pt(1)}}); !errors.Is(err, ErrGewist) {
			t.Errorf("een oude sessie bewaart nog: %v", err)
		}
		if _, err := anna.BewaarKaarten(ctx, telling, []Keuze{{"GEHEIM-BG-1", "2026-12-14", true}}); !errors.Is(err, ErrGewist) {
			t.Errorf("een oude ronde bewaart nog: %v", err)
		}
		sluit(t, o)
		_ = filepath.WalkDir(m, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, _ := os.ReadFile(p)
			if bytes.Contains(b, []byte("usr_anna")) || bytes.Contains(b, []byte("GEHEIM")) {
				t.Errorf("ronde %d: rest van de leerling in %s", ronde, d.Name())
			}
			return nil
		})
	}
}

func TestTerugzettenBrengtNiemandTerug(t *testing.T) {
	m, k := map_(t), klokOp("2026-12-14")
	o := opent(t, m, k)
	for _, s := range []string{"usr_anna", "usr_bram", "usr_cas"} {
		bewaar(t, voor(t, o, s), Antwoord{"VR-1", "OD-1", "2026-12-14", pt(50)})
	}
	k.zet("2026-12-15")
	o.onderhoud(ctx)
	// Anna wist en stopt. Bram wist en begint opnieuw.
	if err := errors.Join(voor(t, o, "usr_anna").Wis(ctx), voor(t, o, "usr_bram").Wis(ctx)); err != nil {
		t.Fatal(err)
	}
	bewaar(t, voor(t, o, "usr_bram"), Antwoord{"VR-9", "OD-1", "2026-12-15", pt(90)})
	k.zet("2026-12-16")
	o.onderhoud(ctx)
	sluit(t, o)

	aantal := func(o *Opslag, sub string) int { return len(lees(t, voor(t, o, sub)).Antwoorden) }
	// terugzetten gaat naast een achtergebleven WAL van een andere database.
	terug := func(dag string) *Opslag {
		b, err := os.ReadFile(filepath.Join(m, "backup", "leerdata-"+dag+".db"))
		if err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(os.WriteFile(filepath.Join(m, "leerdata.db.terug"), b, 0o600),
			os.WriteFile(filepath.Join(m, "leerdata.db-wal"), []byte("oud"), 0o600)); err != nil {
			t.Fatal(err)
		}
		return opent(t, m, k)
	}
	o = terug("2026-12-15")
	if a, b, c := aantal(o, "usr_anna"), aantal(o, "usr_bram"), aantal(o, "usr_cas"); a != 0 || b != 0 || c != 1 {
		t.Errorf("na terugzetten: anna %d, bram %d, cas %d", a, b, c)
	}
	sluit(t, o)
	// De back-up van daarna bevat de nieuwe Bram, en die blijft, ook na nog
	// een start.
	sluit(t, terug("2026-12-16"))
	o = opent(t, m, k)
	if a, b := aantal(o, "usr_anna"), aantal(o, "usr_bram"); a != 0 || b != 1 {
		t.Errorf("na de tweede back-up: anna %d, bram %d", a, b)
	}
	sluit(t, o)

	// Ook een back-up van een nieuwer programma laat de database heel.
	nieuwer := filepath.Join(m, "leerdata.db.terug")
	db, err := verbind(nieuwer)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(strings.Join(stappen, "") + "PRAGMA user_version = 99;"); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	if _, err := openOp(ctx, filepath.Join(m, "leerdata.db"), project(t), k.nu); err == nil {
		t.Error("een back-up van een nieuwer programma wordt teruggezet")
	}
	// Terugzetten ruimt alle hulpbestanden op.
	los := filepath.Join(map_(t), "leerdata.db")
	_ = os.Mkdir(filepath.Dir(los), 0o700)
	b, _ := os.ReadFile(filepath.Join(m, "backup", "leerdata-2026-12-16.db"))
	for _, s := range []string{"", "-wal", "-shm", "-journal"} {
		_ = os.WriteFile(los+s, []byte("oud"), 0o600)
	}
	_ = os.WriteFile(los+".terug", b, 0o600)
	if err := (&Opslag{pad: los}).zetTerug(ctx, los+".terug"); err != nil {
		t.Error(err)
	}
	if l, _ := os.ReadDir(filepath.Dir(los)); len(l) != 1 {
		t.Errorf("na terugzetten staan er nog %d bestanden", len(l))
	}

	// Een kapotte back-up laat de database heel.
	if err := os.WriteFile(filepath.Join(m, "leerdata.db.terug"), []byte("geen database"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := openOp(ctx, filepath.Join(m, "leerdata.db"), project(t), k.nu); err == nil {
		t.Error("een kapotte back-up wordt teruggezet")
	}
	_ = os.Remove(filepath.Join(m, "leerdata.db.terug"))
	o = opent(t, m, k)
	if aantal(o, "usr_cas") != 1 {
		t.Error("de database is weg na een kapotte back-up")
	}
	sluit(t, o)
}

func TestWislijst(t *testing.T) {
	m, k := map_(t), klokOp("2026-12-14")
	o := opent(t, m, k)
	lijst := o.wislijst()
	l := voor(t, o, "usr_anna")
	if err := l.Wis(ctx); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(lijst); len(b) != 0 {
		t.Errorf("wissen zonder gegevens schrijft een regel: %s", b)
	}
	bewaar(t, l, Antwoord{"VR-1", "OD-1", "2026-12-14", pt(50)})
	// Mislukt de database, dan verdwijnt de regel weer.
	if _, err := o.db.Exec("CREATE TRIGGER nee BEFORE DELETE ON leerling BEGIN SELECT RAISE(ABORT, 'nee'); END"); err != nil {
		t.Fatal(err)
	}
	if err := l.Wis(ctx); err == nil {
		t.Error("geen fout")
	}
	if b, _ := os.ReadFile(lijst); len(b) != 0 || len(lees(t, l).Antwoorden) != 1 {
		t.Errorf("na een mislukte wisactie: %s", b)
	}
	if _, err := o.db.Exec("DROP TRIGGER nee"); err != nil {
		t.Fatal(err)
	}
	if err := l.Wis(ctx); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(lijst)
	if bytes.Count(b, []byte("\n")) != 1 || bytes.Contains(b, []byte("anna")) {
		t.Errorf("wislijst: %s", b)
	}
	sluit(t, o)

	open := func(inhoud string) error {
		if err := os.WriteFile(lijst, []byte(inhoud), 0o600); err != nil {
			t.Fatal(err)
		}
		o, err := openOp(ctx, filepath.Join(m, "leerdata.db"), project(t), k.nu)
		if err == nil {
			sluit(t, o)
		}
		return err
	}
	if err := open(string(b) + `{"dag":"2026-`); err != nil {
		t.Errorf("halve regel: %v", err)
	}
	if na, _ := os.ReadFile(lijst); !bytes.Equal(na, b) {
		t.Errorf("halve regel blijft staan: %s", na)
	}
	if err := open(strings.TrimSuffix(string(b), "\n")); err != nil {
		t.Errorf("zonder laatste regeleinde: %v", err)
	}
	if na, _ := os.ReadFile(lijst); !bytes.Equal(na, b) {
		t.Errorf("een hele regel zonder regeleinde verdwijnt: %s", na)
	}
	if err := open("rommel\n" + string(b)); err == nil {
		t.Error("een onleesbare regel houdt de start niet tegen")
	}
	if err := open(`{"dag":"2025-10-01","id":5}` + "\n" + string(b)); err != nil {
		t.Error(err)
	}
	if na, _ := os.ReadFile(lijst); !bytes.Equal(na, b) {
		t.Errorf("oude regel blijft staan: %s", na)
	}
	// Een verdwenen database begint niet stil opnieuw.
	db := filepath.Join(m, "leerdata.db")
	if err := os.Rename(db, db+".weg"); err != nil {
		t.Fatal(err)
	}
	if o, err := openOp(ctx, db, project(t), k.nu); err == nil {
		t.Error("een verdwenen database begint leeg")
		sluit(t, o)
	}
	_ = os.Rename(db+".weg", db)
	_ = os.Remove(lijst)
	if _, err := openOp(ctx, filepath.Join(m, "leerdata.db"), project(t), k.nu); err == nil || !strings.Contains(err.Error(), "ontbreekt") {
		t.Errorf("zonder wislijst: %v", err)
	}
}

func TestOnderhoud(t *testing.T) {
	m, k := map_(t), klokOp("2026-01-10")
	o := opent(t, m, k)
	defer func() { sluit(t, o) }()
	bewaar(t, voor(t, o, "usr_oud"), Antwoord{"VR-1", "OD-1", "2026-01-10", pt(50)})
	k.zet("2026-03-01")
	bewaar(t, voor(t, o, "usr_nieuw"), Antwoord{"VR-1", "OD-1", "2026-03-01", pt(50)})
	k.zet("2027-01-10")
	o.onderhoud(ctx)
	if len(lees(t, voor(t, o, "usr_oud")).Antwoorden) != 1 {
		t.Error("te vroeg gewist")
	}
	if err := os.WriteFile(filepath.Join(m, "backup", "leerdata-2027-01-10.db.tmp"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	k.zet("2027-01-11")
	if !o.aanDeBeurt() {
		t.Error("het onderhoud is niet aan de beurt")
	}
	o.onderhoud(ctx)
	if o.aanDeBeurt() {
		t.Error("het onderhoud blijft aan de beurt")
	}
	if len(lees(t, voor(t, o, "usr_oud")).Antwoorden) != 0 || len(lees(t, voor(t, o, "usr_nieuw")).Antwoorden) != 1 {
		t.Error("de termijn werkt niet")
	}
	namen := func() string {
		l, _ := os.ReadDir(filepath.Join(m, "backup"))
		var n []string
		for _, e := range l {
			n = append(n, e.Name())
		}
		return strings.Join(n, " ")
	}
	if n := namen(); n != "leerdata-2027-01-10.db leerdata-2027-01-11.db" {
		t.Errorf("back-ups: %s", n)
	}
	k.zet("2027-01-25")
	o.onderhoud(ctx)
	if n := namen(); n != "leerdata-2027-01-25.db" {
		t.Errorf("back-ups na 14 dagen: %s", n)
	}
	_ = filepath.WalkDir(m, func(p string, d fs.DirEntry, err error) error {
		if i, e := d.Info(); e == nil && i.Mode().Perm()&0o077 != 0 {
			t.Errorf("%s is leesbaar voor anderen: %v", p, i.Mode())
		}
		return err
	})
}

func TestPlek(t *testing.T) {
	basis := t.TempDir()
	maak := func(rechten os.FileMode, delen ...string) string {
		p := filepath.Join(append([]string{basis}, delen...)...)
		if err := errors.Join(os.MkdirAll(p, 0o700), os.Chmod(p, rechten)); err != nil {
			t.Fatal(err)
		}
		return p
	}
	project := maak(0o700, "project")
	if err := os.WriteFile(filepath.Join(project, "schema.yaml"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	maak(0o700, "repo", ".git")
	link := filepath.Join(basis, "link")
	if err := os.Symlink(maak(0o700, "project", "data"), link); err != nil {
		t.Fatal(err)
	}
	for naam, m := range map[string]string{
		"in het project": project, "onder het project": maak(0o700, "project", "x"), "via een link": link,
		"in git": maak(0o700, "repo", "a", "b"), "open map": maak(0o755, "open"), "niet volledig": "x",
	} {
		if o, err := Open(ctx, filepath.Join(m, "leerdata.db"), project); err == nil {
			t.Errorf("%s mag", naam)
			sluit(t, o)
		}
	}
	goed := filepath.Join(basis, "goed", "leerdata.db")
	if o, err := Open(ctx, goed, maak(0o700, "project", "entities")); err == nil {
		t.Error("een map in het project mag als project")
		sluit(t, o)
	}
	o, err := Open(ctx, goed, project)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open(ctx, goed, project); err == nil {
		t.Error("twee keer open mag")
	}
	if _, err := o.db.Exec("PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	sluit(t, o)
	if _, err := Open(ctx, goed, project); err == nil {
		t.Error("een nieuwere versie mag")
	}
}

func TestBezetWachtNietEeuwig(t *testing.T) {
	o := opent(t, map_(t), klokOp("2026-12-14"))
	if err := o.neem(ctx); err != nil {
		t.Fatal(err)
	}
	begin := time.Now()
	err := voor(t, o, "usr_anna").Bewaar(ctx, 0, []Antwoord{{"VR-1", "OD-1", "2026-12-14", pt(1)}})
	if err == nil || time.Since(begin) > 2*kort {
		t.Errorf("fout %v na %v", err, time.Since(begin))
	}
	o.laat()
	sluit(t, o)
}

func TestDag(t *testing.T) {
	for tijd, dag := range map[string]string{"2026-12-14T22:59:00Z": "2026-12-14", "2026-12-14T23:00:00Z": "2026-12-15", "2026-07-14T22:00:00Z": "2026-07-15"} {
		x, _ := time.Parse(time.RFC3339, tijd)
		if d := Dag(x); d != dag {
			t.Errorf("%s: %s, verwacht %s", tijd, d, dag)
		}
	}
}
