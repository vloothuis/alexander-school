package leerdata

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func kies(t *testing.T, l *Leerling, k ...Keuze) map[string]Kaart {
	t.Helper()
	uit, err := l.BewaarKaarten(ctx, l.Telling(), k)
	if err != nil {
		t.Fatal(err)
	}
	return uit
}

func TestKaartNa(t *testing.T) {
	const gisteren, vandaag, morgen = "2026-12-14", "2026-12-15", "2026-12-16"
	for naam, x := range map[string]struct {
		van  Kaart
		wist bool
		dag  string
		naar Kaart
	}{
		"nieuw, wist ik":              {Kaart{}, true, vandaag, Kaart{1, vandaag}},
		"nieuw, nog niet":             {Kaart{}, false, vandaag, Kaart{0, vandaag}},
		"volgende dag":                {Kaart{2, vandaag}, true, morgen, Kaart{3, morgen}},
		"zelfde dag":                  {Kaart{2, vandaag}, true, vandaag, Kaart{2, vandaag}},
		"na nog niet, zelfde dag":     {Kaart{0, vandaag}, true, vandaag, Kaart{0, vandaag}},
		"nog niet, zelfde dag":        {Kaart{4, vandaag}, false, vandaag, Kaart{0, vandaag}},
		"hoogstens 5":                 {Kaart{5, vandaag}, true, morgen, Kaart{5, morgen}},
		"wist ik van gisteren":        {Kaart{2, vandaag}, true, gisteren, Kaart{2, vandaag}},
		"nog niet van gisteren":       {Kaart{5, vandaag}, false, gisteren, Kaart{1, vandaag}},
		"nog niet van gisteren, op 0": {Kaart{0, vandaag}, false, gisteren, Kaart{0, vandaag}},
		"zonder login":                {Kaart{2, ""}, true, "", Kaart{3, ""}},
	} {
		if k := x.van.Na(x.wist, x.dag); k != x.naar {
			t.Errorf("%s: %+v, wil %+v", naam, k, x.naar)
		}
	}
}

func TestKaartenBewaren(t *testing.T) {
	o := opent(t, map_(t), klokOp("2026-12-15"))
	defer sluit(t, o)
	anna := voor(t, o, "usr_anna")
	// Door elkaar, met twee dagen: de oudste dag gaat voor.
	reeks := []Keuze{{"BG-1", "2026-12-15", true}, {"BG-1", "2026-12-14", false}, {"BG-2", "2026-12-15", true}, {"BG-2", "2026-12-14", true}}
	wil := map[string]Kaart{"BG-1": {1, "2026-12-15"}, "BG-2": {2, "2026-12-15"}}
	// Twee keer: de eerste keer lukte, maar de app kreeg een fout.
	for range 2 {
		k := kies(t, anna, reeks...)
		if len(k) != 2 || k["BG-1"] != wil["BG-1"] || k["BG-2"] != wil["BG-2"] {
			t.Errorf("%+v", k)
		}
	}
	if reeks[0].Dag != "2026-12-15" {
		t.Error("BewaarKaarten verandert de lijst van de aanroeper")
	}
	if g := lees(t, anna); g.Laatst != "2026-12-15" || len(g.Kaarten) != 2 || g.Kaarten["BG-2"] != wil["BG-2"] {
		t.Errorf("%+v", g)
	}
	// Twee apparaten tegelijk, terwijl de browser weggaat: één stap omhoog.
	weg, annuleer := context.WithCancel(ctx)
	annuleer()
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := anna.BewaarKaarten(weg, 0, []Keuze{{"BG-2", "2026-12-16", true}}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if g := lees(t, anna); g.Kaarten["BG-2"].Bakje != 3 || g.Laatst != "2026-12-16" {
		t.Errorf("%+v", g)
	}
	// Bram heeft een eigen stand voor hetzelfde begrip, en ziet alleen die.
	bram, eigen := voor(t, o, "usr_bram"), Kaart{1, "2026-12-15"}
	for wat, k := range map[string]map[string]Kaart{"bewaren": kies(t, bram, Keuze{"BG-2", "2026-12-15", true}), "lezen": lees(t, bram).Kaarten} {
		if len(k) != 1 || k["BG-2"] != eigen {
			t.Errorf("%s: bram ziet %+v", wat, k)
		}
	}
	if g := lees(t, anna); len(g.Kaarten) != 2 || g.Kaarten["BG-2"].Bakje != 3 {
		t.Errorf("bram verandert anna: %+v", g)
	}
}

// versie1 zet een database van voor de flashcards klaar op pad, met de
// leerlingen 1 tot en met 3. De laatste oefende al twee jaar niet.
func versie1(t *testing.T, pad string) {
	t.Helper()
	db, err := verbind(pad)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(stappen[0] + `PRAGMA user_version = 1;
		INSERT INTO leerling VALUES (1, 'usr_anna', '2026-12-14'), (2, 'usr_weg', '2026-12-14'), (3, 'usr_oud', '2024-12-14');
		INSERT INTO antwoord VALUES (1, 'VR-1', '2026-12-14', 'OD-1', 100);`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
}

func backups(t *testing.T, m string) string {
	t.Helper()
	l, err := os.ReadDir(filepath.Join(m, "backup"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var n []string
	for _, e := range l {
		n = append(n, e.Name())
	}
	return strings.Join(n, " ")
}

func TestMigratie(t *testing.T) {
	m, k := map_(t), klokOp("2026-12-15")
	pad := filepath.Join(m, "leerdata.db")
	if err := os.MkdirAll(m, 0o700); err != nil {
		t.Fatal(err)
	}
	lijst := `{"dag":"2026-12-14","id":2}` + "\n"
	if err := os.WriteFile(filepath.Join(m, "gewist.jsonl"), []byte(lijst), 0o600); err != nil {
		t.Fatal(err)
	}
	versie1(t, pad)

	// Mislukt de back-up of de stap, dan blijft het versie 1.
	prj := project(t)
	faalt := func(wat string) {
		t.Helper()
		if o, err := openOp(ctx, pad, prj, k.nu); err == nil {
			t.Errorf("%s: de app start", wat)
			sluit(t, o)
		}
		if err := controleer(ctx, pad); err != nil {
			t.Errorf("%s: %v", wat, err)
		}
		db, _ := verbind(pad)
		defer db.Close()
		if v, err := versieVan(ctx, db); v != 1 || err != nil {
			t.Errorf("%s: versie %d %v", wat, v, err)
		}
	}
	if err := os.WriteFile(filepath.Join(m, "backup"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	faalt("back-up")
	if err := os.Remove(filepath.Join(m, "backup")); err != nil {
		t.Fatal(err)
	}
	goed := stappen[1]
	stappen[1] = goed + "CREATE TABLE leerling (x);"
	faalt("stap")
	stappen[1] = goed
	if b := backups(t, m); b != "" {
		t.Errorf("na een mislukte stap blijft %s staan", b)
	}

	// Een back-up van versie 2 zonder de tabel kaart is niet goed.
	half := filepath.Join(m, "half.db")
	versie1(t, half)
	db, _ := verbind(half)
	_, err := db.Exec("PRAGMA user_version = 2")
	_ = db.Close()
	if err != nil || controleer(ctx, half) == nil {
		t.Errorf("een database zonder tabel kaart lijkt goed: %v", err)
	}

	// Een onleesbare back-upmap houdt de start niet op.
	if err := os.Chmod(filepath.Join(m, "backup"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Twee keer op één dag: ook met een teruggezette versie 1.
	for _, wil := range []string{
		"leerdata-2026-12-15.db leerdata-2026-12-15.v1.db",
		"leerdata-2026-12-15.db leerdata-2026-12-15.v1.2.db leerdata-2026-12-15.v1.db",
	} {
		o := opent(t, m, k)
		if g := lees(t, voor(t, o, "usr_anna")); len(g.Antwoorden) != 1 {
			t.Error("een antwoord is weg")
		}
		kies(t, voor(t, o, "usr_anna"), Keuze{"BG-1", "2026-12-15", true})
		sluit(t, o)
		if b := backups(t, m); b != wil {
			t.Errorf("back-ups: %s", b)
		}
		for _, naam := range strings.Fields(wil) {
			b, _ := os.ReadFile(filepath.Join(m, "backup", naam))
			if s := string(b); !strings.Contains(s, "usr_anna") || strings.Contains(s, "usr_weg") || strings.Contains(s, "usr_oud") {
				t.Errorf("%s bevat de verkeerde leerlingen", naam)
			}
		}
		versie1(t, pad+".terug")
	}
	if err := os.Remove(pad + ".terug"); err != nil {
		t.Fatal(err)
	}
	k.zet("2026-12-29")
	sluit(t, opent(t, m, k))
	if b := backups(t, m); b != "leerdata-2026-12-29.db" {
		t.Errorf("na 14 dagen: %s", b)
	}
}

// TestNieuwGeeftLaatsteVersie: een nieuwe database heeft geen back-up van een
// oude versie.
func TestNieuwGeeftLaatsteVersie(t *testing.T) {
	m := map_(t)
	o := opent(t, m, klokOp("2026-12-15"))
	defer sluit(t, o)
	if v, err := versieVan(ctx, o.db); v != len(stappen) || len(tabellen) != len(stappen)+1 || err != nil {
		t.Errorf("versie %d %v", v, err)
	}
	if b := backups(t, m); b != "leerdata-2026-12-15.db" {
		t.Errorf("back-ups: %s", b)
	}
}
