// Command oefentoets is rela-server met de oefentoets-UI. De vlaggen zijn
// een deel van die van rela-server, altijd in de vorm -naam=waarde: zie
// instellingen.go. De server start alleen met -read-only: leerlingen mogen
// niets aan het rela-project veranderen.
//
// Met OEFENTOETS_VOORDEUR draait hij met login: dan luistert naast rela ook
// de voordeur, en daar stuurt Pratique de verzoeken heen. Zie
// sail/VOORTGANG.md, hoofdstuk 3.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Sourcehaven-BV/rela/pkg/relaserver"

	"github.com/vloothuis/alexander-school/sail/leerdata"
	"github.com/vloothuis/alexander-school/sail/ui"
	"github.com/vloothuis/alexander-school/sail/voordeur"
)

func main() { os.Exit(draai(context.Background(), os.Args, os.Environ())) }

func draai(ctx context.Context, args, omgeving []string) int {
	in, err := lees(args[1:], omgeving)
	if err != nil {
		fmt.Fprintln(os.Stderr, "oefentoets:", err)
		return 2
	}
	if in.voordeur == "" {
		return relaserver.Main(ctx, args, relaserver.WithUI(ui.Builder(ui.Opties{})))
	}
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	// Eerst de database: die wist wie op de wislijst staat voordat er iemand
	// binnen kan.
	data, err := leerdata.Open(ctx, in.leerdata, in.project)
	if err != nil {
		slog.Error("leerdata openen", "fout", err)
		return 1
	}
	var bezig sync.WaitGroup
	defer func() {
		stop()
		bezig.Wait()
		if err := data.Sluit(); err != nil {
			slog.Error("leerdata sluiten", "fout", err)
		}
	}()
	bezig.Go(func() { data.Onderhoud(ctx) })
	l, err := net.Listen("tcp", in.voordeur)
	if err != nil {
		slog.Error("voordeur", "fout", err)
		return 1
	}
	return metVoordeur(ctx, l, in.rela, func(ctx context.Context, bewijs string) int {
		return relaserver.Main(ctx, args, relaserver.WithUI(ui.Builder(ui.Opties{Leerdata: data, Bewijs: bewijs})))
	})
}

// uitloop is hoe lang lopende verzoeken bij het stoppen nog mogen duren.
// Korter dan de 5 seconden van rela: breekt de voordeur een verzoek af, dan
// is rela er ook op tijd vanaf.
var uitloop = 4 * time.Second

// metVoordeur draait rela (hoofd) en de voordeur op l samen. Stopt de een,
// dan stopt de ander ook; de voordeur laat dan meteen niets meer door. ctx
// eindigt als het programma moet stoppen.
func metVoordeur(ctx context.Context, l net.Listener, rela string, hoofd func(ctx context.Context, bewijs string) int) int {
	samen, annuleer := context.WithCancel(ctx)
	defer annuleer()
	v := voordeur.Nieuw(rela)
	srv := &http.Server{Handler: v, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute}
	dicht := make(chan struct{})
	context.AfterFunc(samen, func() {
		defer close(dicht)
		v.Sluit()
		klaar, weg := context.WithTimeout(context.Background(), uitloop)
		defer weg()
		if srv.Shutdown(klaar) != nil {
			_ = srv.Close()
		}
	})
	uit := make(chan error, 1)
	go func() {
		err := srv.Serve(l)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		uit <- err
		annuleer()
	}()
	geopend := make(chan bool, 1)
	go func() { geopend <- v.WachtOpRela(samen) }()

	code := hoofd(samen, v.Bewijs())
	annuleer()
	<-dicht
	if err := <-uit; err != nil {
		slog.Error("voordeur gestopt", "fout", err)
		return 1
	}
	if !<-geopend && ctx.Err() != nil {
		return 0 // gestopt tijdens het starten: geen mislukte start
	}
	return code
}
