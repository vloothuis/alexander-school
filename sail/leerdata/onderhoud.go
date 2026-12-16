package leerdata

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// De termijnen uit sail/VOORTGANG.md.
const (
	dagenBackup     = 14
	maandenLeerling = 12
	maandenWislijst = 13
	uurOnderhoud    = 3
)

func grensBackup(nu time.Time) string   { return Dag(nu.AddDate(0, 0, -dagenBackup)) }
func grensLeerling(nu time.Time) string { return Dag(nu.AddDate(0, -maandenLeerling, 0)) }

// Onderhoud doet elke nacht het onderhoud, tot ctx eindigt. Na een fout
// probeert hij het een uur later opnieuw.
func (o *Opslag) Onderhoud(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Hour):
		}
		if o.aanDeBeurt() {
			o.onderhoud(ctx)
		}
	}
}

// aanDeBeurt meldt of het onderhoud van vandaag nog moet.
func (o *Opslag) aanDeBeurt() bool {
	o.slot <- struct{}{}
	defer o.laat()
	nu := o.nu().In(amsterdam)
	return o.klaar != Dag(nu) && nu.Hour() >= uurOnderhoud
}

// onderhoud doet elk onderdeel, ook als een ander mislukt. Opruimen gaat
// voor: dat maakt plaats op een volle schijf.
func (o *Opslag) onderhoud(ctx context.Context) {
	ctx, stop := context.WithTimeout(ctx, lang)
	defer stop()
	if err := o.neem(ctx); err != nil {
		slog.Error("leerdata: onderhoud mislukt", "fout", err)
		return
	}
	defer o.laat()
	nu := o.nu().In(amsterdam)
	goed := true
	for _, x := range []struct {
		wat string
		doe func() error
	}{
		{"oude back-ups weghalen", func() error { return o.ruimBackupsOp(grensBackup(nu)) }},
		{"wislijst inkorten", func() error { return o.snoeiWislijst(Dag(nu.AddDate(0, -maandenWislijst, 0))) }},
		{"termijn toepassen", func() error { return o.pasTermijnToe(ctx, grensLeerling(nu)) }},
		{"VACUUM", func() error { _, err := o.db.ExecContext(ctx, "VACUUM"); return err }},
		{"back-up maken", func() error { return o.maakBackup(ctx, Dag(nu)) }},
	} {
		if err := x.doe(); err != nil {
			goed = false
			slog.Error("leerdata: onderhoud mislukt", "onderdeel", x.wat, "fout", err)
		}
	}
	if goed {
		o.klaar = Dag(nu)
	}
}

// pasTermijnToe wist leerlingen die sinds grens niets bewaarden.
func (o *Opslag) pasTermijnToe(ctx context.Context, grens string) error {
	r, err := o.db.ExecContext(ctx, "DELETE FROM leerling WHERE laatst < ?", grens)
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n > 0 {
		slog.Info("leerdata: termijn voorbij, leerlingen gewist", "aantal", n)
	}
	return nil
}

// ruimBackupsOp verwijdert back-ups tot en met de dag grens, en halve back-ups. De
// datum in de naam telt, want een kopie heeft een ander tijdstip op schijf.
func (o *Opslag) ruimBackupsOp(grens string) error {
	lijst, err := os.ReadDir(o.backups())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range lijst {
		rest, ok := strings.CutPrefix(e.Name(), o.stam()+"-")
		if !ok {
			continue
		}
		dag, _, _ := strings.Cut(rest, ".")
		_, fout := time.Parse(time.DateOnly, dag)
		half := strings.HasSuffix(rest, ".tmp") || strings.HasSuffix(rest, ".tmp-journal")
		if half || fout == nil && dag <= grens {
			err = errors.Join(err, os.Remove(filepath.Join(o.backups(), e.Name())))
		}
	}
	return err
}

// maakBackup maakt de back-up van dag, als die er nog niet is.
func (o *Opslag) maakBackup(ctx context.Context, dag string) error {
	if err := o.maakBackupMap(); err != nil {
		return err
	}
	if naam := o.backupPad(dag); !bestaat(naam) {
		return o.schrijfBackup(ctx, naam)
	}
	return nil
}

// maakBackupMap maakt de map voor back-ups, alleen leesbaar voor de app.
func (o *Opslag) maakBackupMap() error {
	if err := os.Mkdir(o.backups(), 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	return os.Chmod(o.backups(), 0o700)
}

// schrijfBackup schrijft en controleert een back-up, en geeft hem pas daarna
// zijn naam.
func (o *Opslag) schrijfBackup(ctx context.Context, naam string) error {
	// VACUUM INTO houdt de rechten van een leeg bestand; anders wordt het 0644.
	tmp := naam + ".tmp"
	if err := leegBestand(tmp); err != nil {
		return err
	}
	if _, err := o.db.ExecContext(ctx, "VACUUM INTO ?", tmp); err != nil {
		return errors.Join(err, os.Remove(tmp))
	}
	err := controleer(ctx, tmp)
	if err == nil {
		// SQLite schrijft het resultaat niet zeker naar de schijf.
		var f *os.File
		if f, err = os.OpenFile(tmp, os.O_RDWR, 0); err == nil {
			err = errors.Join(f.Sync(), f.Close())
		}
	}
	if err == nil {
		err = os.Rename(tmp, naam)
	}
	if err != nil {
		return errors.Join(err, os.Remove(tmp))
	}
	return syncMap(o.backups())
}
