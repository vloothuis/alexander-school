// Package leerdata bewaart de antwoorden van leerlingen in een eigen
// SQLite-bestand, buiten rela en buiten git. Het ontwerp staat in
// sail/VOORTGANG.md, "Stap 3 precies".
package leerdata

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata" // de dag is die in Nederland, ook zonder tzdata op de server

	_ "modernc.org/sqlite" // het stuurprogramma "sqlite"
)

// stappen maken het schema. Stap i brengt de database van versie i naar i+1
// (PRAGMA user_version). Wijzig nooit een oude stap; voeg er een toe.
var stappen = []string{`
CREATE TABLE leerling (id INTEGER PRIMARY KEY,
  sub TEXT NOT NULL UNIQUE, laatst TEXT NOT NULL) STRICT;
CREATE TABLE antwoord (leerling INTEGER NOT NULL REFERENCES leerling(id) ON DELETE CASCADE,
  vraag TEXT NOT NULL, dag TEXT NOT NULL, onderdeel TEXT NOT NULL,
  score INTEGER CHECK (score BETWEEN 0 AND 100),
  PRIMARY KEY (leerling, vraag, dag)) STRICT, WITHOUT ROWID;`, `
CREATE TABLE kaart (leerling INTEGER NOT NULL REFERENCES leerling(id) ON DELETE CASCADE,
  begrip TEXT NOT NULL, bakje INTEGER NOT NULL CHECK (bakje BETWEEN 0 AND 5), gezien TEXT NOT NULL,
  PRIMARY KEY (leerling, begrip)) STRICT, WITHOUT ROWID;`}

// tabellen zijn de namen van de tabellen per versie.
var tabellen = [][]string{1: {"antwoord", "leerling"}, 2: {"antwoord", "kaart", "leerling"}}

// De tijd die een verzoek hoogstens wacht, en een actie die alles herschrijft.
const (
	kort = 3 * time.Second
	lang = 2 * time.Minute
)

var amsterdam = func() *time.Location {
	l, err := time.LoadLocation("Europe/Amsterdam")
	if err != nil {
		panic(err)
	}
	return l
}()

// Dag is de dag van t in Nederland, zoals 2026-12-14.
func Dag(t time.Time) string { return t.In(amsterdam).Format(time.DateOnly) }

// Opslag is de geopende database. Maak hem met Open.
type Opslag struct {
	pad     string
	db      *sql.DB
	slotPad *os.File
	slot    chan struct{} // één lezer of schrijver tegelijk
	nu      func() time.Time
	klaar   string // de dag waarop het onderhoud helemaal lukte

	mu       sync.Mutex
	telling_ map[string]int // per sub: hoe vaak gewist sinds de start
}

// Open opent of maakt de database op pad. project is de map van het
// rela-project; daar mag de database niet in liggen.
func Open(ctx context.Context, pad, project string) (*Opslag, error) {
	return openOp(ctx, pad, project, time.Now)
}

func openOp(ctx context.Context, pad, project string, nu func() time.Time) (_ *Opslag, err error) {
	pad, err = plek(pad, project)
	if err != nil {
		return nil, err
	}
	o := &Opslag{pad: pad, slot: make(chan struct{}, 1), nu: nu, telling_: map[string]int{}}
	if o.slotPad, err = sluitAf(pad + ".slot"); err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = o.Sluit()
		}
	}()
	terug := pad + ".terug"
	nieuw := !bestaat(pad) && !bestaat(terug)
	if !bestaat(o.wislijst()) {
		if !nieuw {
			return nil, fmt.Errorf("%s ontbreekt; zet de laatste kopie terug (zie INSTALLEREN.md)", o.wislijst())
		}
		if err = leegBestand(o.wislijst()); err != nil {
			return nil, err
		}
	}
	// Een verdwenen database is geen nieuwe: leeg beginnen zou de goede
	// back-ups na 14 dagen laten verlopen.
	if nieuw {
		if b, _ := os.ReadDir(o.backups()); len(b) > 0 {
			return nil, fmt.Errorf("%s ontbreekt, maar er zijn back-ups; zet er een terug (zie INSTALLEREN.md)", pad)
		}
	}
	if bestaat(terug) {
		if err = o.zetTerug(ctx, terug); err != nil {
			return nil, fmt.Errorf("back-up terugzetten: %w", err)
		}
	}
	if !bestaat(pad) {
		if err = leegBestand(pad); err != nil {
			return nil, err
		}
	}
	for _, p := range []string{pad, o.wislijst()} {
		if err = os.Chmod(p, 0o600); err != nil {
			return nil, err
		}
	}
	if o.db, err = verbind(pad); err != nil {
		return nil, err
	}
	if err = o.werkBij(ctx); err != nil {
		return nil, err
	}
	o.onderhoud(ctx)
	return o, nil
}

// plek controleert waar de database komt, en maakt zo nodig de map.
func plek(pad, project string) (string, error) {
	if !filepath.IsAbs(pad) {
		return "", fmt.Errorf("%q is geen volledig pad", pad)
	}
	map_ := filepath.Dir(pad)
	if err := os.Mkdir(map_, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", err
	}
	map_, err := filepath.EvalSymlinks(map_)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(map_)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode().Perm()&0o077 != 0 {
		return "", fmt.Errorf("%s moet een map zijn die alleen voor de app leesbaar is (chmod 700)", map_)
	}
	if project, err = filepath.Abs(project); err != nil {
		return "", err
	}
	if project, err = filepath.EvalSymlinks(project); err != nil {
		return "", err
	}
	// rela zoekt vanaf deze map omhoog naar het schema. Eis hier de map zelf,
	// anders vergelijkt de regel hieronder met een te kleine map.
	if !bestaat(filepath.Join(project, "schema.yaml")) {
		return "", fmt.Errorf("%s is niet de map van het rela-project: schema.yaml ontbreekt", project)
	}
	if rel, err := filepath.Rel(project, map_); err != nil || rel == "." || filepath.IsLocal(rel) {
		return "", fmt.Errorf("%s ligt in het rela-project", map_)
	}
	for m := map_; ; m = filepath.Dir(m) {
		if bestaat(filepath.Join(m, ".git")) {
			return "", fmt.Errorf("%s ligt in een git-map (%s)", map_, m)
		}
		if m == filepath.Dir(m) {
			break
		}
	}
	pad = filepath.Join(map_, filepath.Base(pad))
	if i, err := os.Lstat(pad); err == nil && !i.Mode().IsRegular() {
		return "", fmt.Errorf("%s is geen gewoon bestand", pad)
	}
	return pad, nil
}

// bestaat meldt ook true als het pad niet te lezen is: dan is er iets.
func bestaat(pad string) bool {
	_, err := os.Lstat(pad)
	return !errors.Is(err, fs.ErrNotExist)
}

func leegBestand(pad string) error {
	f, err := os.OpenFile(pad, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	return errors.Join(f.Sync(), f.Close(), syncMap(filepath.Dir(pad)))
}

func syncMap(map_ string) error {
	d, err := os.Open(map_)
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}

// sluitAf houdt een tweede proces op dezelfde database tegen.
func sluitAf(pad string) (*os.File, error) {
	f, err := os.OpenFile(pad, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("een ander proces gebruikt de database al: %w", err)
	}
	return f, nil
}

// verbind opent een database met één verbinding. Daardoor loopt code vast die
// binnen een transactie via db leest: gebruik daar tx.
func verbind(pad string) (*sql.DB, error) {
	u := url.URL{Scheme: "file", Path: pad, RawQuery: url.Values{"_txlock": {"immediate"}, "_pragma": {
		"busy_timeout(2000)", "journal_mode(DELETE)", "synchronous(FULL)", "foreign_keys(1)", "secure_delete(1)", "temp_store(MEMORY)"}}.Encode()}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

// zetTerug zet een back-up op de plek van de database.
func (o *Opslag) zetTerug(ctx context.Context, terug string) error {
	if i, err := os.Lstat(terug); err != nil || !i.Mode().IsRegular() {
		return errors.Join(fmt.Errorf("%s is geen gewoon bestand", terug), err)
	}
	if err := controleer(ctx, terug); err != nil {
		return err
	}
	for _, staart := range []string{"", "-wal", "-shm", "-journal"} {
		if err := os.Remove(o.pad + staart); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if err := syncMap(filepath.Dir(o.pad)); err != nil {
		return err
	}
	if err := os.Rename(terug, o.pad); err != nil {
		return err
	}
	slog.Info("leerdata: back-up teruggezet")
	return syncMap(filepath.Dir(o.pad))
}

// controleer meldt een fout als pad geen hele database van deze app is.
func controleer(ctx context.Context, pad string) error {
	db, err := verbind(pad)
	if err != nil {
		return err
	}
	defer db.Close()
	var uit string
	if err := db.QueryRowContext(ctx, "PRAGMA quick_check").Scan(&uit); err != nil {
		return err
	}
	if uit != "ok" {
		return errors.New("quick_check: de database is beschadigd")
	}
	v, err := versieVan(ctx, db)
	if err != nil {
		return err
	}
	if v < 1 || v > len(stappen) {
		return fmt.Errorf("dit is geen database van deze app, of een van een nieuwer programma (versie %d)", v)
	}
	for _, naam := range tabellen[v] {
		var n int
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE type = 'table' AND name = ?", naam).Scan(&n); err != nil {
			return err
		}
		if n != 1 {
			return fmt.Errorf("dit is geen database van deze app: de tabel %s ontbreekt", naam)
		}
	}
	return db.Close()
}

func versieVan(ctx context.Context, db *sql.DB) (v int, err error) {
	err = db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&v)
	return v, err
}

// werkBij brengt het schema naar de laatste versie en past de wislijst toe.
// Bij een fout start de app niet, en blijft het schema zoals het was.
func (o *Opslag) werkBij(ctx context.Context) error {
	v, err := versieVan(ctx, o.db)
	if err != nil {
		return err
	}
	if v > len(stappen) {
		return fmt.Errorf("de database heeft versie %d, dit programma kent %d", v, len(stappen))
	}
	if v == 0 {
		if err := o.migreer(ctx, 0); err != nil {
			return err
		}
	}
	if err := o.pasWislijstToe(ctx); err != nil {
		return fmt.Errorf("wislijst toepassen: %w", err)
	}
	if v == 0 || v == len(stappen) {
		return nil
	}
	// Eerst opruimen en wissen: wie weg moet, komt niet in de back-up.
	nu := o.nu().In(amsterdam)
	if err := o.ruimBackupsOp(grensBackup(nu)); err != nil {
		return err
	}
	if err := o.pasTermijnToe(ctx, grensLeerling(nu)); err != nil {
		return err
	}
	if err := o.maakBackupMap(); err != nil {
		return err
	}
	stam := fmt.Sprintf("%s.v%d", Dag(nu), v)
	naam := o.backupPad(stam)
	for i := 2; ; i++ {
		if _, err := os.Lstat(naam); errors.Is(err, fs.ErrNotExist) {
			break
		} else if err != nil {
			return err
		}
		naam = o.backupPad(fmt.Sprintf("%s.%d", stam, i))
	}
	if err := o.schrijfBackup(ctx, naam); err != nil {
		return fmt.Errorf("back-up voor het bijwerken: %w", err)
	}
	if err := o.migreer(ctx, v); err != nil {
		// Anders vult een app die steeds opnieuw start de schijf.
		return errors.Join(err, os.Remove(naam))
	}
	slog.Info("leerdata: database bijgewerkt", "van", v, "naar", len(stappen))
	return nil
}

// migreer doet alle stappen vanaf versie v in één transactie.
func (o *Opslag) migreer(ctx context.Context, v int) error {
	return o.transactie(ctx, func(tx *sql.Tx) error {
		for _, stap := range stappen[v:] {
			if _, err := tx.ExecContext(ctx, stap); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", len(stappen)))
		return err
	})
}

func (o *Opslag) transactie(ctx context.Context, f func(*sql.Tx) error) error {
	tx, err := o.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := f(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

// neem wacht op het slot; geef het terug met laat.
func (o *Opslag) neem(ctx context.Context) error {
	select {
	case o.slot <- struct{}{}:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("leerdata is bezet: %w", ctx.Err())
	}
}

func (o *Opslag) laat() { <-o.slot }

// Sluit wacht op de lopende actie en sluit de database.
func (o *Opslag) Sluit() error {
	o.slot <- struct{}{} // en houd het: na Sluit kan niemand er meer bij
	var err error
	if o.db != nil {
		err = o.db.Close()
	}
	return errors.Join(err, o.slotPad.Close())
}

func (o *Opslag) wislijst() string {
	return filepath.Join(filepath.Dir(o.pad), "gewist.jsonl")
}

func (o *Opslag) backups() string { return filepath.Join(filepath.Dir(o.pad), "backup") }

// backupPad is het pad van een back-up; naam begint met de dag.
func (o *Opslag) backupPad(naam string) string {
	return filepath.Join(o.backups(), o.stam()+"-"+naam+".db")
}

// stam is de naam van de database zonder uitgang, voor de namen van back-ups.
func (o *Opslag) stam() string {
	return strings.TrimSuffix(filepath.Base(o.pad), filepath.Ext(o.pad))
}
