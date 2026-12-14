package paginas

import (
	"context"
	"net/url"
	"strings"

	halyard "github.com/vloothuis-lieuwes/halyard/go"
	"github.com/vloothuis-lieuwes/halyard/go/domain/manifest"
	"github.com/vloothuis-lieuwes/halyard/go/server"

	"github.com/vloothuis/alexander-school/sail/toets"
)

// verzoek is het verzoek om een pagina.
type verzoek struct {
	path string // zoals de client hem vroeg, met query
	q    url.Values
	id   string // het variabele deel van het pad
	cat  *toets.Catalogus
	caps manifest.Caps
}

// route is één soort pagina. {id} staat voor één deel van het pad.
type route struct {
	patroon string
	login   bool // bestaat alleen met login
	bouw    func(*Provider, context.Context, verzoek) (*halyard.Page, error)
}

// routes zijn alle pagina's. De test met twee leerlingen (cmd/oefentoets)
// moet elke route kennen.
var routes = []route{
	{"/", false, (*Provider).indexPagina},
	{"/toets/{id}", false, (*Provider).startPagina},
	{"/sessie/{id}", false, (*Provider).toonSessie},
	{padVoortgang, true, (*Provider).voortgangPagina},
	{padVoortgang + "/{id}", true, (*Provider).voortgangToets},
	{padGegevens, true, (*Provider).gegevensPagina},
	{padMenu, true, (*Provider).menuPagina},
}

// Patronen geeft de patronen van alle pagina's.
func Patronen() []string {
	var uit []string
	for _, r := range routes {
		uit = append(uit, r.patroon)
	}
	return uit
}

// zoek geeft de route bij een pad, met het variabele deel.
func zoek(pad string, login bool) (*route, string) {
	delen := strings.Split(strings.Trim(pad, "/"), "/")
volgende:
	for i := range routes {
		r := &routes[i]
		p := strings.Split(strings.Trim(r.patroon, "/"), "/")
		if r.login && !login || len(p) != len(delen) {
			continue
		}
		id := ""
		for j := range p {
			switch {
			case p[j] == "{id}" && delen[j] != "":
				id = delen[j]
			case p[j] != delen[j]:
				continue volgende
			}
		}
		return r, id
	}
	return nil, ""
}

// Page bouwt een pagina.
func (p *Provider) Page(ctx context.Context, path string, caps manifest.Caps) (*halyard.Page, error) {
	u, err := url.Parse(path)
	if err != nil || !strings.HasPrefix(u.Path, "/") {
		return nil, server.ErrNotFound
	}
	r, id := zoek(u.Path, p.login())
	if r == nil {
		return nil, server.ErrNotFound
	}
	cat, err := p.Catalogus(ctx)
	if err != nil {
		return nil, err
	}
	return r.bouw(p, ctx, verzoek{path: path, q: u.Query(), id: id, cat: cat, caps: caps})
}
