// Package sommen voert de sommen uit de sommen-scripts uit, met goja.
//
// Een sommen-script is het vragenbestand van de statische versie, met de
// hulpfuncties ervoor. Het roept Toets.start aan; dit pakket registreert
// daarbij elke vraag van type "som" onder zijn eigen sleutel. De plaats van
// een som telt niet, dus een som ertussen verandert de andere niet.
//
// Een script heeft geen toegang tot bestanden, netwerk of tijd. Math.random
// en de hulpfuncties h.getal, h.kies en h.schud gebruiken de
// toevalsgenerator van de sessie, zodat een toetscode dezelfde getallen
// geeft. Elke som mag hoogstens Tijdslimiet duren.
package sommen

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/dop251/goja"

	"github.com/vloothuis/alexander-school/sail/nakijken"
	"github.com/vloothuis/alexander-school/sail/toets"
)

// Tijdslimiet is de langste tijd die één som mag duren.
const Tijdslimiet = 200 * time.Millisecond

// Gelijktijdig is het aantal sommen dat tegelijk mag draaien.
const Gelijktijdig = 4

// prelude bootst de engine na. Toets.start registreert de sommen.
const prelude = `"use strict";
var __sommen = Object.create(null);
var __meldingen = [];
var __rng = function () { return 0.5; };
Math.random = function () { return __rng(); };
var Date = undefined;
var Toets = {
  figuur: function () {},
  marker: function (n, x, y, lx, ly) {
    return '<line x1="' + x + '" y1="' + y + '" x2="' + lx + '" y2="' + ly + '" stroke="#222" stroke-width="1.2"/>' +
      '<circle cx="' + x + '" cy="' + y + '" r="2.5" fill="#222"/>' +
      '<circle cx="' + lx + '" cy="' + ly + '" r="11" fill="#fff" stroke="#222" stroke-width="1.5"/>' +
      '<text x="' + lx + '" y="' + (ly + 4.5) + '" font-size="13" font-weight="bold" text-anchor="middle" font-family="sans-serif">' + n + '</text>';
  },
  start: function (def) {
    var dubbel = Object.create(null);
    (def.secties || []).forEach(function (s) {
      (s.onderwerpen || []).forEach(function (o, oi) {
        var varianten = o.varianten || [o];
        varianten.forEach(function (q) {
          if (q.type !== "som") return;
          if (typeof q.sleutel !== "string" || !q.sleutel) {
            __meldingen.push("som in onderdeel " + s.id + ", onderwerp " + (oi + 1) + ", heeft geen sleutel");
          } else if (q.sleutel in __sommen) {
            dubbel[q.sleutel] = true;
          } else {
            __sommen[q.sleutel] = q.maak;
          }
        });
      });
    });
    Object.keys(dubbel).forEach(function (k) {
      delete __sommen[k];
      __meldingen.push("sleutel " + k + " hoort bij meer dan een som");
    });
  }
};
function __h(oefen) {
  var kies = function (a) { return a[Math.floor(__rng() * a.length)]; };
  var schud = function (a) {
    a = a.slice();
    for (var i = a.length - 1; i > 0; i--) { var j = Math.floor(__rng() * (i + 1)); var t = a[i]; a[i] = a[j]; a[j] = t; }
    return a;
  };
  return { getal: function (a, b) { return a + Math.floor(__rng() * (b - a + 1)); }, kies: kies, schud: schud, oefen: oefen };
}
`

type script struct {
	mu    sync.Mutex
	vm    *goja.Runtime
	maak  map[string]goja.Callable
	maakH goja.Callable
	rng   *nakijken.Toeval
	// meldingen zijn de sommen die niet meedoen: zonder sleutel, of met een
	// sleutel die twee keer voorkomt.
	meldingen []string
}

// Sommen houdt de geladen scripts. Het is veilig voor gelijktijdig gebruik.
type Sommen struct {
	mu      sync.RWMutex
	scripts map[string]*script
	slots   chan struct{}
}

// Nieuw maakt een lege verzameling.
func Nieuw() *Sommen {
	return &Sommen{scripts: map[string]*script{}, slots: make(chan struct{}, Gelijktijdig)}
}

// Laad compileert en draait een script, en vervangt een eerder script met
// dezelfde naam.
func (s *Sommen) Laad(naam, bron string) error {
	prog, err := goja.Compile(naam+".js", prelude+"\n;\n"+bron, true)
	if err != nil {
		return fmt.Errorf("sommen-script %s: %w", naam, err)
	}
	sc := &script{vm: goja.New(), maak: map[string]goja.Callable{}}
	sc.vm.SetFieldNameMapper(goja.UncapFieldNameMapper())
	if err := sc.vm.Set("__rngGo", func() float64 {
		if sc.rng == nil {
			return 0.5
		}
		return sc.rng.Getal()
	}); err != nil {
		return err
	}
	if _, err := sc.run(func() (goja.Value, error) { return sc.vm.RunProgram(prog) }); err != nil {
		return fmt.Errorf("sommen-script %s: %w", naam, err)
	}
	if _, err := sc.vm.RunString(`__rng = __rngGo;`); err != nil {
		return err
	}
	h, ok := goja.AssertFunction(sc.vm.Get("__h"))
	if !ok {
		return errors.New("prelude zonder __h")
	}
	sc.maakH = h
	obj := sc.vm.Get("__sommen").ToObject(sc.vm)
	for _, k := range obj.Keys() {
		if f, ok := goja.AssertFunction(obj.Get(k)); ok {
			sc.maak[k] = f
		}
	}
	for _, m := range lijst(sc.vm.Get("__meldingen").Export()) {
		sc.meldingen = append(sc.meldingen, tekst(m))
	}
	s.mu.Lock()
	s.scripts[naam] = sc
	s.mu.Unlock()
	return nil
}

// Meldingen geeft de fouten in de sleutels van een script.
func (s *Sommen) Meldingen(script string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if sc := s.scripts[script]; sc != nil {
		return sc.meldingen
	}
	return nil
}

// Namen geeft de sommen van een script.
func (s *Sommen) Namen(script string) []string {
	s.mu.RLock()
	sc := s.scripts[script]
	s.mu.RUnlock()
	if sc == nil {
		return nil
	}
	var uit []string
	for k := range sc.maak {
		uit = append(uit, k)
	}
	return uit
}

// run voert f uit met de tijdslimiet. Een panic in goja wordt een fout.
func (sc *script) run(f func() (goja.Value, error)) (v goja.Value, err error) {
	t := time.AfterFunc(Tijdslimiet, func() { sc.vm.Interrupt("tijdslimiet") })
	defer func() {
		t.Stop()
		sc.vm.ClearInterrupt()
		if r := recover(); r != nil {
			err = fmt.Errorf("som crashte: %v", r)
		}
	}()
	return f()
}

// Maak voert som naam uit script uit. Zie toets.Sommen.
func (s *Sommen) Maak(scriptNaam, naam string, r *nakijken.Toeval, oefen bool) (*toets.SomUit, error) {
	s.mu.RLock()
	sc := s.scripts[scriptNaam]
	s.mu.RUnlock()
	if sc == nil {
		return nil, fmt.Errorf("sommen-script %q is niet geladen", scriptNaam)
	}
	f := sc.maak[naam]
	if f == nil {
		return nil, fmt.Errorf("som %q staat niet in sommen-script %q", naam, scriptNaam)
	}
	s.slots <- struct{}{}
	defer func() { <-s.slots }()
	sc.mu.Lock()
	defer sc.mu.Unlock()
	sc.rng = r
	defer func() { sc.rng = nil }()
	v, err := sc.run(func() (goja.Value, error) {
		h, err := sc.maakH(goja.Undefined(), sc.vm.ToValue(oefen))
		if err != nil {
			return nil, err
		}
		return f(goja.Undefined(), h)
	})
	if err != nil {
		return nil, fmt.Errorf("som %q: %w", naam, err)
	}
	return lees(naam, v.Export())
}

func lees(naam string, x any) (*toets.SomUit, error) {
	m, ok := x.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("som %q geeft geen object terug", naam)
	}
	uit := &toets.SomUit{Type: tekst(m["type"]), V: tekst(m["v"]), SVG: tekst(m["svg"]), Hint: tekst(m["hint"]),
		Juist: tekst(m["juist"]), Uitleg: tekst(m["uitleg"])}
	if uit.V == "" {
		return nil, fmt.Errorf("som %q: tekst van de vraag (v) ontbreekt", naam)
	}
	for _, r := range lijst(m["uitwerking"]) {
		uit.Uitwerking = append(uit.Uitwerking, tekst(r))
	}
	if uit.Type == toets.MC {
		for _, f := range lijst(m["fout"]) {
			uit.Fout = append(uit.Fout, tekst(f))
		}
		return uit, nil
	}
	for _, k := range lijst(m["vakjes"]) {
		km, _ := k.(map[string]any)
		w, ok := getal(km["juist"])
		if !ok {
			return nil, fmt.Errorf("som %q: vakje %q heeft geen getal als antwoord", naam, tekst(km["voor"]))
		}
		marge, _ := getal(km["marge"])
		uit.Vakjes = append(uit.Vakjes, toets.Vakje{Voor: tekst(km["voor"]), Na: tekst(km["na"]), Getal: true, Waarde: w, Marge: marge, Toon: tekst(km["toon"])})
	}
	if len(uit.Vakjes) == 0 {
		return nil, fmt.Errorf("som %q: vakjes ontbreken", naam)
	}
	return uit, nil
}

// tekst zet een waarde om zoals String() in JavaScript doet; niets wordt "".
func tekst(x any) string {
	switch v := x.(type) {
	case nil:
		return ""
	case string:
		return v
	case int64:
		return fmt.Sprint(v)
	case float64:
		return goja.New().ToValue(v).String()
	}
	return fmt.Sprint(x)
}

func getal(x any) (float64, bool) {
	switch v := x.(type) {
	case int64:
		return float64(v), true
	case float64:
		return v, !math.IsNaN(v) && !math.IsInf(v, 0)
	}
	return 0, false
}

func lijst(x any) []any {
	l, _ := x.([]any)
	return l
}

// Controleer draait elke som van een script 40 keer, de helft in de
// oefenmodus, zoals toets.js doet. Het geeft de sommen die fout gaan.
func (s *Sommen) Controleer(script string) map[string]error {
	fout := map[string]error{}
	for _, naam := range s.Namen(script) {
		for i := uint32(1); i <= 40; i++ {
			r, err := s.Maak(script, naam, nakijken.NieuwToeval(i), i%2 == 0)
			if err == nil && r.Type == toets.MC && len(r.Fout) == 0 {
				err = fmt.Errorf("som %q: te weinig verschillende antwoorden", naam)
			}
			if err != nil {
				fout[naam] = err
				break
			}
		}
	}
	return fout
}
