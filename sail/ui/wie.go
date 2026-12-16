package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/vloothuis/alexander-school/sail/leerling"
)

// errNiemand: het verzoek draagt geen leerling.
var errNiemand = errors.New("geen leerling")

// wie zet de leerling van het verzoek in de context. Alles onder Prefix zit
// erachter.
type wie struct {
	zet    func(ctx context.Context) (leerling.Leerling, error)
	limiet *limiet // nil: geen
}

func (w wie) voor(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		l, err := w.zet(r.Context())
		switch {
		case errors.Is(err, errNiemand):
			http.Error(rw, "Log opnieuw in.", http.StatusUnauthorized)
			return
		case err != nil:
			slog.Error("leerling niet te bepalen", "fout", err)
			http.Error(rw, "Er ging iets mis. Probeer het opnieuw.", http.StatusInternalServerError)
			return
		case w.limiet != nil && !w.limiet.mag(l.ID):
			rw.Header().Set("Retry-After", "5")
			http.Error(rw, "Dat waren te veel verzoeken. Wacht even.", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(rw, r.WithContext(leerling.Met(r.Context(), l)))
	})
}

// alsNiemand is de leerling zonder login.
func alsNiemand(context.Context) (leerling.Leerling, error) { return leerling.Leerling{}, nil }

// ikVan vraagt rela wie het token noemt.
func ikVan(api http.RoundTripper) func(context.Context) (leerling.Leerling, error) {
	return func(ctx context.Context) (leerling.Leerling, error) {
		var geen leerling.Leerling
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://rela/api/v1/_me", http.NoBody)
		if err != nil {
			return geen, err
		}
		res, err := api.RoundTrip(req)
		if err != nil {
			return geen, err
		}
		defer res.Body.Close()
		switch res.StatusCode {
		case http.StatusOK:
		case http.StatusUnauthorized:
			return geen, errNiemand
		default:
			return geen, fmt.Errorf("GET /api/v1/_me: %s", res.Status)
		}
		var ik struct {
			User  string `json:"user"`
			Email string `json:"email"`
		}
		if err := json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&ik); err != nil {
			return geen, fmt.Errorf("GET /api/v1/_me: %w", err)
		}
		if ik.User == "" || ik.User == "unknown" {
			return geen, errNiemand
		}
		return leerling.Leerling{ID: ik.User, Mail: ik.Email}, nil
	}
}

// De limiet per leerling: perMinuut verzoeken, en ineens verzoeken tegelijk.
const (
	perMinuut = 300
	ineens    = 100
)

// limiet telt de verzoeken per leerling. Elke leerling heeft een voorraad
// die met de tijd weer volloopt.
type limiet struct {
	mu   sync.Mutex
	per  map[string]*voorraad
	veeg time.Time
	nu   func() time.Time
}

type voorraad struct {
	over float64
	tijd time.Time
}

func nieuweLimiet() *limiet { return &limiet{per: map[string]*voorraad{}, nu: time.Now} }

func (l *limiet) mag(id string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	nu := l.nu()
	// Na een minuut is een voorraad weer vol; dan hoeft hij niet te blijven.
	if nu.Sub(l.veeg) > time.Minute {
		for k, v := range l.per {
			if nu.Sub(v.tijd) > time.Minute {
				delete(l.per, k)
			}
		}
		l.veeg = nu
	}
	v := l.per[id]
	if v == nil {
		v = &voorraad{over: ineens, tijd: nu}
		l.per[id] = v
	}
	v.over = min(ineens, v.over+nu.Sub(v.tijd).Minutes()*perMinuut)
	v.tijd = nu
	if v.over < 1 {
		return false
	}
	v.over--
	return true
}
