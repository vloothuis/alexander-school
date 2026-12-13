package ui

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/vloothuis/alexander-school/sail/leerling"
)

type nepAPI struct {
	code int
	body string
	err  error
}

func (n nepAPI) RoundTrip(*http.Request) (*http.Response, error) {
	if n.err != nil {
		return nil, n.err
	}
	return &http.Response{StatusCode: n.code, Status: http.StatusText(n.code), Body: io.NopCloser(strings.NewReader(n.body))}, nil
}

func TestWie(t *testing.T) {
	for naam, c := range map[string]struct {
		api  nepAPI
		code int
		id   string
	}{
		"leerling":     {nepAPI{200, `{"user":"usr_anna"}`, nil}, 200, "usr_anna"},
		"leeg":         {nepAPI{200, `{}`, nil}, 401, ""},
		"unknown":      {nepAPI{200, `{"user":"unknown"}`, nil}, 401, ""},
		"geweigerd":    {nepAPI{401, ``, nil}, 401, ""},
		"fout":         {nepAPI{500, ``, nil}, 500, ""},
		"geen json":    {nepAPI{200, `<`, nil}, 500, ""},
		"onbereikbaar": {nepAPI{0, ``, errors.New("weg")}, 500, ""},
	} {
		id := ""
		h := wie{zet: ikVan(c.api)}.voor(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			l, err := leerling.Uit(r.Context())
			if err != nil {
				t.Error(err)
			}
			id = l.ID
		}))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/", http.NoBody))
		if w.Code != c.code || id != c.id {
			t.Errorf("%s: %d %q, verwacht %d %q", naam, w.Code, id, c.code, c.id)
		}
	}
}

func TestLimiet(t *testing.T) {
	nu := time.Unix(1000, 0)
	l := nieuweLimiet()
	l.nu = func() time.Time { return nu }
	tel := func(id string) (n int) {
		for l.mag(id) {
			n++
		}
		return n
	}
	if n := tel("a"); n != ineens {
		t.Errorf("ineens %d, verwacht %d", n, ineens)
	}
	if !l.mag("b") {
		t.Error("b heeft last van a")
	}
	nu = nu.Add(10 * time.Second)
	if n := tel("a"); n != perMinuut/6 {
		t.Errorf("na 10 seconden %d, verwacht %d", n, perMinuut/6)
	}
	nu = nu.Add(2 * time.Minute)
	if l.mag("c"); len(l.per) != 1 {
		t.Errorf("oude leerlingen blijven staan: %d", len(l.per))
	}
}
