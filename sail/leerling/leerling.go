// Package leerling draagt wie het verzoek doet in de context van dat
// verzoek. De ui zet de leerling erin; de pagina's en de figuren lezen hem.
package leerling

import (
	"context"
	"errors"
)

// Leerling is wie het verzoek doet. Zonder login is ID leeg.
type Leerling struct {
	ID   string // de sub uit het token van Pratique
	Mail string // om te tonen wie is ingelogd; nooit bewaren of loggen
}

// ErrGeen: de context kwam niet langs de ui.
var ErrGeen = errors.New("leerling: geen leerling in de context")

type sleutel struct{}

// Met geeft een context met l erin.
func Met(ctx context.Context, l Leerling) context.Context {
	return context.WithValue(ctx, sleutel{}, l)
}

// Uit geeft de leerling uit de context, of ErrGeen. Gebruik bij ErrGeen nooit
// een lege leerling: dat is een sessie zonder eigenaar.
func Uit(ctx context.Context) (Leerling, error) {
	l, ok := ctx.Value(sleutel{}).(Leerling)
	if !ok {
		return Leerling{}, ErrGeen
	}
	return l, nil
}
