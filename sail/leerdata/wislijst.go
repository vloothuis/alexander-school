package leerdata

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

// gewist is een regel van de wislijst.
type gewist struct {
	Dag string `json:"dag"`
	ID  int64  `json:"id"`
}

// leesWislijst leest de wislijst. Een halve laatste regel, van een crash
// tijdens het schrijven, knipt hij af. Een andere fout houdt de start tegen:
// anders komt een gewiste leerling misschien terug.
func (o *Opslag) leesWislijst() ([]gewist, error) {
	b, err := os.ReadFile(o.wislijst())
	if err != nil {
		return nil, err
	}
	var uit []gewist
	regels := bytes.Split(b, []byte("\n"))
	for i, r := range regels {
		if len(bytes.TrimSpace(r)) == 0 {
			continue
		}
		g, ok := leesRegel(r)
		laatste := i == len(regels)-1 // zonder regeleinde
		switch {
		case ok && laatste:
			// Een hele regel, bijvoorbeeld uit een editor.
			if err := o.schrijfWislijst(append(b, '\n')); err != nil {
				return nil, err
			}
		case laatste:
			if err := kap(o.wislijst(), int64(len(b)-len(r))); err != nil {
				return nil, err
			}
			slog.Warn("leerdata: halve regel van de wislijst verwijderd")
			continue
		case !ok:
			return nil, fmt.Errorf("%s: regel %d is onleesbaar", o.wislijst(), i+1)
		}
		uit = append(uit, g)
	}
	return uit, nil
}

func leesRegel(r []byte) (gewist, bool) {
	var g gewist
	if json.Unmarshal(r, &g) != nil || g.ID <= 0 {
		return g, false
	}
	_, err := time.Parse(time.DateOnly, g.Dag)
	return g, err == nil
}

// schrijfWislijst vervangt de hele wislijst in één stap.
func (o *Opslag) schrijfWislijst(b []byte) error {
	tmp := o.wislijst() + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	if err := os.Rename(tmp, o.wislijst()); err != nil {
		return err
	}
	return syncMap(filepath.Dir(o.pad))
}

// kap maakt een bestand korter en schrijft dat naar de schijf.
func kap(pad string, n int64) error {
	f, err := os.OpenFile(pad, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	return errors.Join(f.Truncate(n), f.Sync(), f.Close())
}

// schrijfGewist zet id op de wislijst. terug haalt de regel weer weg.
// Aanroepen met het slot.
func (o *Opslag) schrijfGewist(id int64) (terug func() error, err error) {
	b, err := json.Marshal(gewist{Dag: Dag(o.nu()), ID: id})
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(o.wislijst(), os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		return nil, errors.Join(err, f.Close())
	}
	terug = func() error { return kap(o.wislijst(), info.Size()) }
	_, err = f.Write(append(b, '\n'))
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return nil, errors.Join(err, terug())
	}
	return terug, nil
}

// pasWislijstToe wist wie op de wislijst staat: een teruggezette back-up
// kan hem weer bevatten.
func (o *Opslag) pasWislijstToe(ctx context.Context) error {
	lijst, err := o.leesWislijst()
	if err != nil {
		return err
	}
	var n int64
	err = o.transactie(ctx, func(tx *sql.Tx) error {
		for _, g := range lijst {
			r, err := tx.ExecContext(ctx, "DELETE FROM leerling WHERE id = ?", g.ID)
			if err != nil {
				return err
			}
			k, _ := r.RowsAffected()
			n += k
		}
		return nil
	})
	if err == nil && n > 0 {
		slog.Info("leerdata: gewiste leerlingen uit een back-up opnieuw gewist", "aantal", n)
	}
	return err
}

// snoeiWislijst haalt regels van voor grens weg. Aanroepen met het slot.
func (o *Opslag) snoeiWislijst(grens string) error {
	lijst, err := o.leesWislijst()
	if err != nil {
		return err
	}
	var b bytes.Buffer
	weg := 0
	for _, g := range lijst {
		if g.Dag < grens {
			weg++
			continue
		}
		r, err := json.Marshal(g)
		if err != nil {
			return err
		}
		b.Write(append(r, '\n'))
	}
	if weg == 0 {
		return nil
	}
	return o.schrijfWislijst(b.Bytes())
}
