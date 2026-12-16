package leerdata

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"math/rand/v2"
)

// ErrGewist: de leerling wiste de gegevens nadat de sessie begon.
var ErrGewist = errors.New("leerdata: gewist sinds het begin van de sessie")

// Antwoord is de eerste poging van een dag op een vraag.
type Antwoord struct {
	Vraag     string
	Onderdeel string
	Dag       string
	Score     *int // 0 tot 100; nil: gezien, niet gemaakt
}

// Leerling geeft toegang tot de gegevens van één leerling.
type Leerling struct {
	o   *Opslag
	sub string
}

// Voor geeft de leerling met deze sub. De sub komt altijd uit het token van
// het verzoek.
func (o *Opslag) Voor(sub string) (*Leerling, error) {
	if sub == "" {
		return nil, errors.New("leerdata: geen leerling")
	}
	return &Leerling{o: o, sub: sub}, nil
}

// Telling is hoe vaak de leerling wiste. Onthoud hem bij het begin van een
// sessie en geef hem mee aan Bewaar.
func (l *Leerling) Telling() int {
	l.o.mu.Lock()
	defer l.o.mu.Unlock()
	return l.o.telling_[l.sub]
}

// Bewaar bewaart eerste pogingen, allemaal of geen. Van een vraag die al een
// antwoord van die dag heeft, blijft het oude staan. Is er gewist sinds
// telling, dan geeft Bewaar ErrGewist.
func (l *Leerling) Bewaar(ctx context.Context, telling int, antwoorden []Antwoord) error {
	if len(antwoorden) == 0 {
		return nil
	}
	laatst := ""
	for _, a := range antwoorden {
		laatst = max(laatst, a.Dag)
	}
	return l.schrijf(ctx, telling, laatst, func(ctx context.Context, tx *sql.Tx, id int64) error {
		for _, a := range antwoorden {
			if _, err := tx.ExecContext(ctx, `INSERT INTO antwoord (leerling, vraag, dag, onderdeel, score) VALUES (?, ?, ?, ?, ?)
				ON CONFLICT (leerling, vraag, dag) DO NOTHING`, id, a.Vraag, a.Dag, a.Onderdeel, a.Score); err != nil {
				return err
			}
		}
		return nil
	})
}

// schrijf doet f in één transactie, met het id van de leerling, en maakt de
// leerling zo nodig aan. Het gaat door als de browser weggaat.
func (l *Leerling) schrijf(ctx context.Context, telling int, laatst string, f func(context.Context, *sql.Tx, int64) error) error {
	ctx, stop := context.WithTimeout(context.WithoutCancel(ctx), kort)
	defer stop()
	if err := l.o.neem(ctx); err != nil {
		return err
	}
	defer l.o.laat()
	if l.Telling() != telling {
		return ErrGewist
	}
	return l.o.transactie(ctx, func(tx *sql.Tx) error {
		var id int64
		err := tx.QueryRowContext(ctx, `INSERT INTO leerling (id, sub, laatst) VALUES (?, ?, ?)
			ON CONFLICT (sub) DO UPDATE SET laatst = max(laatst, excluded.laatst) RETURNING id`,
			rand.Int64N(1<<63-1)+1, l.sub, laatst).Scan(&id)
		if err != nil {
			return err
		}
		return f(ctx, tx, id)
	})
}

// Gegevens is alles wat de app van een leerling bewaart.
type Gegevens struct {
	Sub        string
	Laatst     string // leeg: er is niets bewaard
	Antwoorden []Antwoord
	Kaarten    map[string]Kaart // per id van het begrip
}

// Lees geeft alle gegevens van de leerling, op dag en vraag.
func (l *Leerling) Lees(ctx context.Context) (*Gegevens, error) {
	ctx, stop := context.WithTimeout(ctx, kort)
	defer stop()
	if err := l.o.neem(ctx); err != nil {
		return nil, err
	}
	defer l.o.laat()
	g := &Gegevens{Sub: l.sub}
	var id int64
	err := l.o.db.QueryRowContext(ctx, "SELECT id, laatst FROM leerling WHERE sub = ?", l.sub).Scan(&id, &g.Laatst)
	if errors.Is(err, sql.ErrNoRows) {
		return g, nil
	}
	if err != nil {
		return nil, err
	}
	rijen, err := l.o.db.QueryContext(ctx, "SELECT vraag, onderdeel, dag, score FROM antwoord WHERE leerling = ? ORDER BY dag, vraag", id)
	if err != nil {
		return nil, err
	}
	for rijen.Next() {
		var a Antwoord
		if err := rijen.Scan(&a.Vraag, &a.Onderdeel, &a.Dag, &a.Score); err != nil {
			return nil, errors.Join(err, rijen.Close())
		}
		g.Antwoorden = append(g.Antwoorden, a)
	}
	// Eerst sluiten: er is maar één verbinding.
	if err := errors.Join(rijen.Err(), rijen.Close()); err != nil {
		return nil, err
	}
	g.Kaarten, err = leesKaarten(ctx, l.o.db, id)
	return g, err
}

// Wis verwijdert alles van de leerling. Bij een fout is er niets gewist.
func (l *Leerling) Wis(ctx context.Context) error {
	ctx, stop := context.WithTimeout(context.WithoutCancel(ctx), lang)
	defer stop()
	if err := l.o.neem(ctx); err != nil {
		return err
	}
	defer l.o.laat()
	var id int64
	err := l.o.db.QueryRowContext(ctx, "SELECT id FROM leerling WHERE sub = ?", l.sub).Scan(&id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err == nil {
		terug, err := l.o.schrijfGewist(id)
		if err != nil {
			return err
		}
		if err := l.o.transactie(ctx, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, "DELETE FROM leerling WHERE id = ?", id)
			return err
		}); err != nil {
			return errors.Join(err, terug())
		}
	}
	l.o.mu.Lock()
	l.o.telling_[l.sub]++
	l.o.mu.Unlock()
	// De rijen zijn weg. VACUUM haalt ook de resten uit het bestand; lukt dat
	// nu niet, dan doet het onderhoud het.
	if _, err := l.o.db.ExecContext(ctx, "VACUUM"); err != nil {
		l.o.klaar = ""
		slog.Error("leerdata: VACUUM na wissen mislukt; het onderhoud probeert het opnieuw", "fout", err)
	}
	return nil
}
