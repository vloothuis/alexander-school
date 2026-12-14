// Package ui is de oefentoets-UI als uihost.UI binnen rela-server, op
// dezelfde manier als rela-sail. Hij serveert de Halyard-binding onder
// Prefix, de figuren, en de webclient op /.
package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Sourcehaven-BV/rela/pkg/uihost"
	"github.com/vloothuis-lieuwes/halyard-components/go/vocab"
	"github.com/vloothuis-lieuwes/halyard/go/server"

	"github.com/vloothuis/alexander-school/sail/bron"
	"github.com/vloothuis/alexander-school/sail/leerdata"
	"github.com/vloothuis/alexander-school/sail/leerling"
	"github.com/vloothuis/alexander-school/sail/paginas"
	"github.com/vloothuis/alexander-school/sail/sessie"
	"github.com/vloothuis/alexander-school/sail/sommen"
	"github.com/vloothuis/alexander-school/sail/toets"
)

// Prefix is waar de Halyard-binding staat.
const Prefix = uihost.HalyardPath

// Verversen is hoe lang de toetsen uit rela in de cache blijven.
const Verversen = time.Minute

// Opties zijn de instellingen van de UI.
type Opties struct {
	// Leerdata is gezet met login: dan controleert rela een token per
	// verzoek, en hoort elke sessie bij één leerling.
	Leerdata *leerdata.Opslag
	// Bewijs is de waarde op voordeur.BewijsPad; leeg: geen.
	Bewijs string
}

// Builder geeft de uihost.Builder van de UI.
func Builder(o Opties) uihost.Builder {
	return func(h uihost.Host) uihost.UI {
		u, err := New(h, o)
		if err != nil {
			panic(err)
		}
		return u
	}
}

// UI implementeert uihost.UI.
type UI struct {
	api  http.Handler
	root http.Handler
}

// New bouwt de UI.
func New(h uihost.Host, o Opties) (*UI, error) {
	if h.API == nil || h.Files == nil {
		return nil, errors.New("ui.New: Host.API en Host.Files zijn nodig")
	}
	c := &cache{lezer: bron.Lezer{RT: h.API}, files: h.Files, sommen: sommen.Nieuw()}
	opslag := sessie.NieuweOpslag()
	if o.Leerdata != nil {
		// Met login heeft elke leerling een eigen grens, dus het totaal mag
		// hoger: genoeg voor ruim veertig leerlingen op hun maximum.
		opslag.MaxBytes = 256 << 20
	}
	p := &paginas.Provider{Catalogus: c.haal, Opslag: opslag, Sommen: c.sommen, Leerdata: o.Leerdata}
	labels := vocab.English
	labels.Front, labels.Back = "Voorkant", "Achterkant"
	binding, err := server.Handler(p, server.Options{Catalog: vocab.Catalog, Logger: slog.Default(), MaxBody: 256 << 10,
		Fallbacks: vocab.FallbacksWith(func(context.Context) vocab.Labels { return labels })})
	if err != nil {
		return nil, err
	}
	f := &figuren{files: h.Files, opslag: opslag}
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/figuren/"):
			f.vast(w, r)
		case strings.HasPrefix(r.URL.Path, "/sessie/"):
			f.som(w, r)
		case r.URL.Path == paginas.PadExport && o.Leerdata != nil:
			download(w, r, p.Export)
		default:
			binding.ServeHTTP(w, r)
		}
	})
	w := wie{zet: alsNiemand}
	if o.Leerdata != nil {
		w = wie{zet: ikVan(h.API), limiet: nieuweLimiet()}
	}
	return &UI{api: kopjes(w.voor(http.StripPrefix(Prefix, inner))), root: webRoot(o)}, nil
}

// Mount registreert niets op de buitenste mux: alles staat onder /api/ of /.
func (u *UI) Mount(*http.ServeMux) {}

// MountAPI registreert de binding en de figuren.
func (u *UI) MountAPI(mux *http.ServeMux) { mux.Handle(Prefix+"/", u.api) }

// Root serveert de webclient.
func (u *UI) Root() http.Handler { return u.root }

// EditorBundle: geen.
func (u *UI) EditorBundle() (js, css []byte) { return nil, nil }

func kopjes(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

// cache houdt de catalogus. Host.API werkt alleen met de context van een
// verzoek dat door rela's /api/-poort kwam. Daarom laadt de cache binnen een
// verzoek: de eerste keer wacht dat verzoek, daarna krijgt elk verzoek de
// huidige catalogus en ververst de cache op de achtergrond als hij ouder is
// dan Verversen.
type cache struct {
	lezer  bron.Lezer
	files  uihost.ProjectFiles
	sommen *sommen.Sommen

	eerste sync.Mutex // één eerste lading tegelijk

	mu    sync.Mutex
	cat   *toets.Catalogus
	tijd  time.Time
	bezig bool // een verversing loopt
}

func (c *cache) haal(ctx context.Context) (*toets.Catalogus, error) {
	if cat := c.huidige(ctx); cat != nil {
		return cat, nil
	}
	c.eerste.Lock()
	defer c.eerste.Unlock()
	if cat := c.huidige(ctx); cat != nil {
		return cat, nil
	}
	cat, err := c.laad(ctx)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.cat, c.tijd = cat, time.Now()
	c.mu.Unlock()
	return cat, nil
}

// huidige geeft de catalogus, of nil als er nog geen is. Is hij oud, dan
// start huidige één verversing op de achtergrond.
func (c *cache) huidige(ctx context.Context) *toets.Catalogus {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cat != nil && !c.bezig && time.Since(c.tijd) >= Verversen {
		c.bezig = true
		go c.ververs(context.WithoutCancel(ctx))
	}
	return c.cat
}

func (c *cache) ververs(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	begin := time.Now()
	cat, err := c.laad(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bezig = false
	// Ook na een fout wacht de volgende poging Verversen.
	c.tijd = time.Now()
	if err != nil {
		slog.Warn("toetsen niet ververst; de oude blijven", "fout", err)
		return
	}
	c.cat = cat
	slog.Info("toetsen ververst", "toetsen", len(cat.Toetsen), "duur", time.Since(begin).Round(time.Millisecond))
}

func (c *cache) laad(ctx context.Context) (*toets.Catalogus, error) {
	cat, err := c.lezer.Laad(ctx)
	if err != nil {
		return nil, err
	}
	c.laadSommen(ctx, cat)
	for _, w := range cat.Waarschuwingen {
		slog.Warn("toetsen", "melding", w)
	}
	return cat, nil
}

var scriptNaam = regexp.MustCompile(`^[a-z0-9_-]{1,64}$`)

// laadSommen laadt de sommen-scripts, controleert ze en haalt sommen die
// fout gaan uit de toets.
func (c *cache) laadSommen(ctx context.Context, cat *toets.Catalogus) {
	for _, t := range cat.Toetsen {
		if t.Script == "" {
			continue
		}
		if !scriptNaam.MatchString(t.Script) {
			cat.Waarschuwingen = append(cat.Waarschuwingen, fmt.Sprintf("toets %s: ongeldige naam van het sommen-script", t.ID))
			t.Script = ""
			continue
		}
		bron, err := leesBestand(ctx, c.files, "sommen/"+t.Script+".js", 2<<20)
		if err == nil {
			err = c.sommen.Laad(t.Script, string(bron))
		}
		if err != nil {
			cat.Waarschuwingen = append(cat.Waarschuwingen, fmt.Sprintf("toets %s: %v", t.ID, err))
			t.Script = ""
			continue
		}
		for _, m := range c.sommen.Meldingen(t.Script) {
			cat.Waarschuwingen = append(cat.Waarschuwingen, fmt.Sprintf("toets %s: %s", t.ID, m))
		}
		bekend := c.sommen.Namen(t.Script)
		fout := c.sommen.Controleer(t.Script)
		for naam, err := range fout {
			cat.Waarschuwingen = append(cat.Waarschuwingen, fmt.Sprintf("toets %s, som %s: %v", t.ID, naam, err))
		}
		for _, o := range t.Onderdelen {
			var ow [][]*toets.Vraag
			for _, varianten := range o.Onderwerpen {
				var goed []*toets.Vraag
				for _, q := range varianten {
					if q.Soort == toets.Som && !slices.Contains(bekend, q.Generator) {
						cat.Waarschuwingen = append(cat.Waarschuwingen, fmt.Sprintf("vraag %s: som %q staat niet in het sommen-script", q.ID, q.Generator))
						continue
					}
					if q.Soort != toets.Som || fout[q.Generator] == nil {
						goed = append(goed, q)
					}
				}
				if len(goed) > 0 {
					ow = append(ow, goed)
				}
			}
			o.Onderwerpen = ow
		}
	}
}

func leesBestand(ctx context.Context, files uihost.ProjectFiles, naam string, max int64) ([]byte, error) {
	f, err := files.Open(ctx, naam)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > max {
		return nil, fmt.Errorf("%s is groter dan %d bytes", naam, max)
	}
	return b, nil
}

// download serveert "Mijn gegevens" als bestand.
func download(w http.ResponseWriter, r *http.Request, maak func(context.Context) ([]byte, error)) {
	if r.Method != http.MethodGet {
		http.Error(w, "alleen GET", http.StatusMethodNotAllowed)
		return
	}
	b, err := maak(r.Context())
	if err != nil {
		slog.Error("download mislukt", "fout", err)
		http.Error(w, "Downloaden is niet gelukt. Probeer het opnieuw.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="mijn-gegevens.json"`)
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write(b)
}

// figuren serveert de SVG's.
type figuren struct {
	files  uihost.ProjectFiles
	opslag *sessie.Opslag
}

var figuurNaam = regexp.MustCompile(`^/figuren/([a-z0-9_-]{1,100})\.svg$`)

func svgKopjes(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
}

// vast serveert een figuur uit custom/figuren.
func (f *figuren) vast(w http.ResponseWriter, r *http.Request) {
	m := figuurNaam.FindStringSubmatch(r.URL.Path)
	if r.Method != http.MethodGet || m == nil {
		http.NotFound(w, r)
		return
	}
	b, err := leesBestand(r.Context(), f.files, "figuren/"+m[1]+".svg", 1<<20)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "figuur niet leesbaar", http.StatusInternalServerError)
		return
	}
	svgKopjes(w)
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write(b)
}

var somFiguur = regexp.MustCompile(`^/sessie/([a-z2-7]{26})/figuur/q([0-9]{1,4})\.svg$`)

// som serveert de figuur die een som tekende. Die hoort bij de sessie.
func (f *figuren) som(w http.ResponseWriter, r *http.Request) {
	m := somFiguur.FindStringSubmatch(r.URL.Path)
	if r.Method != http.MethodGet || m == nil {
		http.NotFound(w, r)
		return
	}
	l, err := leerling.Uit(r.Context())
	if err != nil {
		http.Error(w, "figuur niet leesbaar", http.StatusInternalServerError)
		return
	}
	s := f.opslag.Haal(m[1], l.ID)
	if s == nil {
		http.NotFound(w, r)
		return
	}
	n, _ := strconv.Atoi(m[2])
	s.Mu.Lock()
	svg := ""
	switch {
	case s.Modus == sessie.ModusToets && n >= 1 && n <= len(s.Vragen):
		svg = s.Vragen[n-1].Item.Q.SVG
	case s.Modus == sessie.ModusOefen && n >= 1 && n <= len(s.Oefen.Rij):
		svg = s.Oefen.Rij[n-1].Item.Q.SVG
	}
	s.Mu.Unlock()
	if svg == "" {
		http.NotFound(w, r)
		return
	}
	if !strings.Contains(svg, "xmlns=") {
		svg = strings.Replace(svg, "<svg", `<svg xmlns="http://www.w3.org/2000/svg"`, 1)
	}
	svgKopjes(w)
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = io.WriteString(w, svg)
}
