package voordeur

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// achter is een nep-rela die de verzoeken onthoudt.
func achter(t *testing.T) (*Voordeur, *[]*http.Request, *string) {
	t.Helper()
	var gezien []*http.Request
	antwoord := ""
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == BewijsPad {
			_, _ = io.WriteString(w, antwoord)
			return
		}
		gezien = append(gezien, r)
	}))
	t.Cleanup(s.Close)
	return Nieuw(strings.TrimPrefix(s.URL, "http://")), &gezien, &antwoord
}

func vraag(v *Voordeur, methode, pad string) int {
	r := httptest.NewRequest(methode, "http://oefen.test"+pad, http.NoBody)
	r.Header.Set("Cookie", "pratique_sid=geheim")
	r.Header.Set("Authorization", "Bearer token")
	r.Header.Set("Origin", "https://oefen.test")
	w := httptest.NewRecorder()
	v.ServeHTTP(w, r)
	return w.Code
}

func TestDichtTotHetBewijs(t *testing.T) {
	v, gezien, antwoord := achter(t)
	// Een ander programma op de poort van rela krijgt niets.
	ctx, stop := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer stop()
	*antwoord = "iets anders"
	v.WachtOpRela(ctx)
	if c := vraag(v, "GET", "/"); c != http.StatusBadGateway || len(*gezien) != 0 {
		t.Fatalf("zonder bewijs: %d, %d verzoeken door", c, len(*gezien))
	}
	*antwoord = v.Bewijs()
	v.WachtOpRela(context.Background())
	if c := vraag(v, "GET", "/"); c != http.StatusOK {
		t.Fatalf("met bewijs: %d", c)
	}
	v.Sluit()
	v.WachtOpRela(context.Background())
	if c := vraag(v, "GET", "/"); c != http.StatusBadGateway || len(*gezien) != 1 {
		t.Fatalf("na sluiten: %d, %d verzoeken door", c, len(*gezien))
	}
}

func TestDoorsturen(t *testing.T) {
	v, gezien, antwoord := achter(t)
	*antwoord = v.Bewijs()
	v.WachtOpRela(context.Background())
	for _, c := range []struct {
		methode, pad string
		code         int
	}{
		{"GET", "/", 200},
		{"HEAD", "/toets/TS-1", 200},
		{"GET", "/toets/TS-1/", 200},
		{"GET", "/assets/a.js", 200},
		{"GET", "/api/halyard/page?path=%2Fsessie%2Fx", 200},
		{"POST", "/api/halyard/submit", 200},
		{"POST", "/webhooks/idp", 405},
		{"GET", "/api", 404},
		{"GET", "/api/halyard", 404},
		{"GET", "/api/halyardx/y", 404},
		{"GET", "/api/v1/_me", 404},
		{"GET", "/api/halyard/../v1/_me", 404},
		{"GET", "/api/halyard/%2e%2e/v1/_me", 404},
		{"GET", "/./api/v1/_me", 404},
		{"GET", "//api/v1/_me", 404},
		{"GET", "//", 404},
		{"GET", "/api%2Fv1/_me", 404},
		{"GET", "/api%5cv1/_me", 404},
		{"GET", BewijsPad, 404},
	} {
		*gezien = nil
		if got := vraag(v, c.methode, c.pad); got != c.code {
			t.Errorf("%s %s: %d, verwacht %d", c.methode, c.pad, got, c.code)
		}
		if door := len(*gezien) == 1; door != (c.code == 200) {
			t.Errorf("%s %s: doorgestuurd = %v", c.methode, c.pad, door)
		}
		for _, r := range *gezien {
			if r.Header.Get("Cookie") != "" || r.Host != v.doel || r.Header.Get("Authorization") != "Bearer token" || r.Header.Get("Origin") == "" {
				t.Errorf("%s %s: kopjes bij rela: Host %q, %v", c.methode, c.pad, r.Host, r.Header)
			}
		}
	}
}
