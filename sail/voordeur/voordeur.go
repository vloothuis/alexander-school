// Package voordeur is de kleine HTTP-server tussen Pratique en rela. Hij
// haalt het login-cookie weg, zet Host goed en laat alleen door wat de
// webclient nodig heeft. Zie sail/VOORTGANG.md, hoofdstuk 3.
package voordeur

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"path"
	"strings"
	"sync/atomic"
	"time"
)

// BewijsPad is het pad waarop de UI het bewijs geeft dat rela luistert.
const BewijsPad = "/__oefentoets/bewijs"

// apiPad is het enige deel van /api dat doorgaat.
const apiPad = "/api/halyard/"

// De standen van de voordeur. Eenmaal gesloten gaat hij niet meer open.
const (
	laadt int32 = iota
	open
	gesloten
)

// Voordeur stuurt verzoeken door naar rela. Maak hem met Nieuw.
type Voordeur struct {
	doel   string // host:poort van rela
	bewijs string
	proxy  *httputil.ReverseProxy
	stand  atomic.Int32
	kijk   *http.Client
}

// Nieuw maakt een dichte voordeur voor rela op doel (host:poort).
func Nieuw(doel string) *Voordeur {
	// Geen proxy uit de omgeving: het token blijft op deze machine.
	tr := &http.Transport{DialContext: (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		MaxIdleConnsPerHost: 32, IdleConnTimeout: 90 * time.Second}
	v := &Voordeur{doel: doel, bewijs: rand.Text(), kijk: &http.Client{Transport: tr, Timeout: 2 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	v.proxy = &httputil.ReverseProxy{
		Transport: tr,
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(&url.URL{Scheme: "http", Host: doel}) // zet ook Host
			r.Out.Header.Del("Cookie")
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if r.Context().Err() == nil { // niet: de browser is weg
				slog.Warn("voordeur: rela geeft geen antwoord", "fout", err)
			}
			dicht(w)
		},
	}
	return v
}

// Bewijs is de waarde die de UI op BewijsPad moet geven.
func (v *Voordeur) Bewijs() string { return v.bewijs }

// WachtOpRela opent de voordeur zodra rela op het doel het bewijs geeft. Tot
// dan kan daar een ander programma luisteren, en dat mag geen token krijgen.
// Hij meldt of de voordeur open ging.
func (v *Voordeur) WachtOpRela(ctx context.Context) bool {
	melden := time.NewTicker(time.Minute)
	defer melden.Stop()
	for !v.bewezen(ctx) {
		select {
		case <-ctx.Done():
			return false
		case <-melden.C:
			slog.Warn("voordeur nog dicht: rela geeft geen bewijs", "adres", v.doel)
		case <-time.After(100 * time.Millisecond):
		}
	}
	if !v.stand.CompareAndSwap(laadt, open) {
		return false
	}
	slog.Info("voordeur open")
	return true
}

func (v *Voordeur) bewezen(ctx context.Context) bool {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+v.doel+BewijsPad, http.NoBody)
	if err != nil {
		return false
	}
	a, err := v.kijk.Do(r)
	if err != nil {
		return false
	}
	defer a.Body.Close()
	b, err := io.ReadAll(io.LimitReader(a.Body, 256))
	return err == nil && a.StatusCode == http.StatusOK && subtle.ConstantTimeCompare(b, []byte(v.bewijs)) == 1
}

// Sluit laat niets meer door, voorgoed.
func (v *Voordeur) Sluit() { v.stand.Store(gesloten) }

func dicht(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	http.Error(w, "De oefentoetsen zijn even niet bereikbaar.", http.StatusBadGateway)
}

// ServeHTTP weigert of stuurt door.
func (v *Voordeur) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	switch {
	case !netPad(r.URL) || p == BewijsPad:
		http.NotFound(w, r)
	case p == "/api" || strings.HasPrefix(p, "/api/"):
		if !strings.HasPrefix(p, apiPad) {
			http.NotFound(w, r)
			return
		}
		v.door(w, r)
	case r.Method != http.MethodGet && r.Method != http.MethodHead:
		http.Error(w, "alleen GET", http.StatusMethodNotAllowed)
	default:
		v.door(w, r)
	}
}

func (v *Voordeur) door(w http.ResponseWriter, r *http.Request) {
	if v.stand.Load() != open {
		dicht(w)
		return
	}
	v.proxy.ServeHTTP(w, r)
}

// netPad meldt of de voordeur en rela het pad hetzelfde lezen: zonder ".",
// "..", "//" en zonder gecodeerde / of \.
func netPad(u *url.URL) bool {
	p := u.Path
	if !strings.HasPrefix(p, "/") || strings.Contains(p, `\`) {
		return false
	}
	if strings.Contains(strings.ToLower(u.EscapedPath()), "%2f") {
		return false
	}
	schoon := path.Clean(p)
	return p == schoon || schoon != "/" && p == schoon+"/"
}
