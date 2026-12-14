package voortgang

import (
	"testing"

	"github.com/vloothuis/alexander-school/sail/leerdata"
	"github.com/vloothuis/alexander-school/sail/toets"
)

func TestVan(t *testing.T) {
	a := func(vraag, dag string, score int) leerdata.Antwoord {
		x := leerdata.Antwoord{Vraag: vraag, Onderdeel: "OD", Dag: dag}
		if score >= 0 {
			x.Score = &score
		}
		return x
	}
	tt := &toets.Toets{Onderdelen: []*toets.Onderdeel{{ID: "OD", Titel: "Deel", Onderwerpen: [][]*toets.Vraag{
		{{ID: "V1", Tekst: "Wat is dit?"}, {ID: "V2"}}, {{ID: "V3", Soort: toets.Som}}}}}}
	for naam, c := range map[string]struct {
		in    []leerdata.Antwoord
		stand Stand
		score int
		dag   string
	}{
		"niets":                    {nil, NietGemaakt, 0, ""},
		"andere vraag":             {[]leerdata.Antwoord{a("WEG", "2026-01-01", 100)}, NietGemaakt, 0, ""},
		"goed":                     {[]leerdata.Antwoord{a("V1", "2026-01-01", 100)}, WelBekend, 100, "2026-01-01"},
		"precies 80":               {[]leerdata.Antwoord{a("V1", "2026-01-01", 60), a("V2", "2026-01-01", 100)}, WelBekend, 80, "2026-01-01"},
		"net geen 80":              {[]leerdata.Antwoord{a("V1", "2026-01-01", 59), a("V2", "2026-01-01", 100)}, NogNiet, 79, "2026-01-01"},
		"later fout":               {[]leerdata.Antwoord{a("V1", "2026-01-01", 100), a("V2", "2026-01-02", 0)}, NogNiet, 0, "2026-01-02"},
		"later fout, andersom":     {[]leerdata.Antwoord{a("V2", "2026-01-01", 100), a("V1", "2026-01-02", 0)}, NogNiet, 0, "2026-01-02"},
		"later leeg":               {[]leerdata.Antwoord{a("V1", "2026-01-01", 100), a("V1", "2026-01-02", -1)}, WelBekend, 100, "2026-01-01"},
		"alleen leeg":              {[]leerdata.Antwoord{a("V1", "2026-01-01", -1), a("V2", "2026-01-03", -1)}, Gezien, 0, "2026-01-03"},
		"eerst leeg, later gedaan": {[]leerdata.Antwoord{a("V1", "2026-01-05", -1), a("V2", "2026-01-03", 100)}, WelBekend, 100, "2026-01-03"},
	} {
		d := Van(tt, &leerdata.Gegevens{Antwoorden: c.in})[0]
		w := d.Onderwerpen[0]
		if w.Stand != c.stand || w.Score != c.score || w.Dag != c.dag {
			t.Errorf("%s: %+v", naam, w)
		}
		if (d.Bekend == 1) != (c.stand == WelBekend) || d.Geoefend != (c.stand != NietGemaakt) {
			t.Errorf("%s: %+v", naam, d)
		}
		if w.Naam != "Wat is dit?" || d.Onderwerpen[1].Naam != "Som 2" {
			t.Errorf("namen: %q %q", w.Naam, d.Onderwerpen[1].Naam)
		}
	}
}

func TestVanKaarten(t *testing.T) {
	tt := &toets.Toets{Onderdelen: []*toets.Onderdeel{{ID: "OD-1", Sleutel: "een"}, {ID: "OD-2", Sleutel: "twee"}},
		Begrippen: []*toets.Begrip{{ID: "BG-1", Onderdeel: "een"}, {ID: "BG-2", Onderdeel: "een"}, {ID: "BG-3", Onderdeel: "twee"}}}
	g := &leerdata.Gegevens{Kaarten: map[string]leerdata.Kaart{"BG-1": {Bakje: 3}, "BG-2": {Bakje: 2}, "BG-WEG": {Bakje: 5}}}
	d := Van(tt, g)
	if len(d) != 2 || d[0].Kaarten != 2 || d[0].Gekend != 1 || !d[0].Geoefend || d[1].Kaarten != 1 || d[1].Gekend != 0 || d[1].Geoefend {
		t.Errorf("%+v", d)
	}
	tt.Begrippen = append(tt.Begrippen, &toets.Begrip{ID: "BG-4"})
	if d = Van(tt, g); len(d) != 3 || d[2].Kaarten != 1 || d[2].Geoefend {
		t.Errorf("zonder onderdeel: %+v", d)
	}
}
