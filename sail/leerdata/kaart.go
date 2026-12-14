package leerdata

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"slices"
)

// BakjeGekend is het bakje vanaf waar een begrip goed gekend is.
const BakjeGekend = 3

const hoogsteBakje = 5

// Kaart is de stand van een flashcard. Een nieuwe kaart is Kaart{}.
type Kaart struct {
	Bakje  int    // 0 tot 5
	Gezien string // de dag van de laatste keuze; leeg zonder login
}

// Keuze is "Wist ik" of "Nog niet" bij een begrip.
type Keuze struct {
	Begrip string
	Dag    string
	Wist   bool
}

// Na geeft de stand na een keuze op dag. Een kaart stijgt hoogstens één keer
// per dag, en niet na "Nog niet" op dezelfde dag. Dezelfde keuze nog eens
// geeft dezelfde stand. Zonder login is dag leeg en stijgt de kaart altijd.
func (k Kaart) Na(wist bool, dag string) Kaart {
	if dag < k.Gezien {
		// Een keuze van gisteren die nu pas bewaard wordt. Na "Nog niet"
		// gisteren is het bakje vandaag hoogstens 1.
		if !wist {
			k.Bakje = min(k.Bakje, 1)
		}
		return k
	}
	switch {
	case !wist:
		k.Bakje = 0
	case dag == "" || dag > k.Gezien:
		k.Bakje = min(k.Bakje+1, hoogsteBakje)
	}
	k.Gezien = dag
	return k
}

// BewaarKaarten verwerkt keuzes, allemaal of geen, en geeft de stand van alle
// kaarten van de leerling. Is er gewist sinds telling, dan geeft het ErrGewist.
func (l *Leerling) BewaarKaarten(ctx context.Context, telling int, keuzes []Keuze) (map[string]Kaart, error) {
	if len(keuzes) == 0 {
		return nil, errors.New("leerdata: geen keuzes")
	}
	// De oudste dag eerst: na een nieuwere dag telt een oude niet meer.
	keuzes = slices.Clone(keuzes)
	slices.SortStableFunc(keuzes, func(a, b Keuze) int { return cmp.Compare(a.Dag, b.Dag) })
	var uit map[string]Kaart
	err := l.schrijf(ctx, telling, keuzes[len(keuzes)-1].Dag, func(ctx context.Context, tx *sql.Tx, id int64) error {
		var err error
		if uit, err = leesKaarten(ctx, tx, id); err != nil {
			return err
		}
		for _, c := range keuzes {
			k := uit[c.Begrip].Na(c.Wist, c.Dag)
			uit[c.Begrip] = k
			if _, err := tx.ExecContext(ctx, `INSERT INTO kaart (leerling, begrip, bakje, gezien) VALUES (?, ?, ?, ?)
				ON CONFLICT (leerling, begrip) DO UPDATE SET bakje = excluded.bakje, gezien = excluded.gezien`,
				id, c.Begrip, k.Bakje, k.Gezien); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return uit, nil
}

type lezer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func leesKaarten(ctx context.Context, db lezer, id int64) (map[string]Kaart, error) {
	rijen, err := db.QueryContext(ctx, "SELECT begrip, bakje, gezien FROM kaart WHERE leerling = ?", id)
	if err != nil {
		return nil, err
	}
	defer rijen.Close()
	uit := map[string]Kaart{}
	for rijen.Next() {
		var begrip string
		var k Kaart
		if err := rijen.Scan(&begrip, &k.Bakje, &k.Gezien); err != nil {
			return nil, err
		}
		uit[begrip] = k
	}
	return uit, rijen.Err()
}
