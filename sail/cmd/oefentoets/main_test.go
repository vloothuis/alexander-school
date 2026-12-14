package main

import (
	"strings"
	"testing"
)

func TestLeesZonderLogin(t *testing.T) {
	for _, c := range []struct {
		args string
		env  []string
		mag  bool
	}{
		{"", nil, false},
		{"--port=8080", nil, false},
		{"-read-only", nil, true},
		{"--read-only --port=8080 --project=../toetsen", nil, true},
		{"--read-only=1 --quiet --bind=0.0.0.0", nil, true},
		{"--read-only --allowed-origin=http://a --allowed-origin=http://b", nil, true},
		{"--read-only=false", nil, false},
		{"--read-only=ja", nil, false},
		{"--read-only --read-only=false", nil, false},
		{"-- --read-only", nil, false},
		{"---read-only", nil, false},
		{"tenant --read-only", nil, false},
		// rela leest -read-only hier als de naam van een header.
		{"-principal-header -read-only", nil, false},
		{"-project -- -read-only", nil, false},
		{"--port 8080 --read-only", nil, false},
		{"--read-only --jwt-issuer=x", nil, false},
		{"--read-only", []string{"RELA_JWT_ISSUER=x"}, false},
		{"--read-only", []string{"RELA_DATAENTRY_USER=demo"}, true},
		{"--read-only", []string{LeerdataVar + "=/x/y.db"}, false},
	} {
		in, err := lees(strings.Fields(c.args), c.env)
		if (err == nil) != c.mag {
			t.Errorf("%q %v: %v, mag = %v", c.args, c.env, err, c.mag)
		}
		if err == nil && in.voordeur != "" {
			t.Errorf("%q: login aan", c.args)
		}
	}
}

func TestLeesMetLogin(t *testing.T) {
	const goed = "--project=../toetsen --read-only --port=8081 --allowed-origin=https://oefen.test --jwt-issuer=https://in.test --jwt-audience=oefen --jwt-jwks-url=https://in.test/jwks --jwt-header=Authorization"
	data := LeerdataVar + "=/var/lib/oefentoets/leerdata.db"
	deur := []string{VoordeurVar + "=127.0.0.1:8090", data}
	zonder := func(naam string) string {
		var uit []string
		for _, f := range strings.Fields(goed) {
			if !strings.HasPrefix(f, "--"+naam) {
				uit = append(uit, f)
			}
		}
		return strings.Join(uit, " ")
	}
	in, err := lees(strings.Fields(goed), deur)
	if err != nil || in.voordeur != "127.0.0.1:8090" || in.rela != "127.0.0.1:8081" {
		t.Fatalf("%+v %v", in, err)
	}
	uitEnv := append([]string{"RELA_JWT_ISSUER=https://in.test", "RELA_JWT_AUDIENCE=oefen",
		"RELA_JWT_JWKS_URL=https://in.test/jwks", "RELA_JWT_HEADER=Authorization"}, deur...)
	if _, err := lees(strings.Fields(zonder("jwt-")), uitEnv); err != nil {
		t.Errorf("JWT uit de omgeving: %v", err)
	}
	for naam, c := range map[string]struct {
		args string
		env  []string
	}{
		"zonder read-only":        {zonder("read-only"), deur},
		"zonder poort":            {zonder("port"), deur},
		"zonder project":          {zonder("project"), deur},
		"zonder leerdata":         {goed, deur[:1]},
		"leerdata leeg":           {goed, []string{deur[0], LeerdataVar + "="}},
		"zonder origin":           {zonder("allowed-origin"), deur},
		"zonder uitgever":         {zonder("jwt-issuer"), deur},
		"zonder doel":             {zonder("jwt-audience"), deur},
		"zonder sleutels":         {zonder("jwt-jwks-url"), deur},
		"zonder header":           {zonder("jwt-header"), deur},
		"andere header":           {zonder("jwt-header") + " --jwt-header=X-Auth", deur},
		"lege vlag over env":      {zonder("jwt-") + " --jwt-issuer=", uitEnv},
		"dubbel":                  {goed + " --jwt-issuer=b", deur},
		"bind":                    {goed + " --bind=127.0.0.1", deur},
		"verbose":                 {goed + " --verbose", deur},
		"principal-header":        {goed + " --principal-header=X", deur},
		"mcp":                     {goed + " --mcp", deur},
		"poort met nul":           {zonder("port") + " --port=08081", deur},
		"poort met plus":          {zonder("port") + " --port=+8081", deur},
		"poort 0":                 {zonder("port") + " --port=0", deur},
		"voordeur leeg":           {goed, []string{VoordeurVar + "=", data}},
		"voordeur overal":         {goed, []string{VoordeurVar + "=0.0.0.0:8090", data}},
		"voordeur zonder adres":   {goed, []string{VoordeurVar + "=:8090", data}},
		"voordeur localhost":      {goed, []string{VoordeurVar + "=localhost:8090", data}},
		"voordeur poort 0":        {goed, []string{VoordeurVar + "=127.0.0.1:0", data}},
		"zelfde poort":            {goed, []string{VoordeurVar + "=127.0.0.1:8081", data}},
		"andere RELA-variabele":   {goed, append([]string{"RELA_MCP=1"}, deur...)},
		"vaste gebruiker":         {goed, append([]string{"RELA_DATAENTRY_USER=demo"}, deur...)},
		"login zonder voordeur":   {goed, nil},
		"lege RELA-jwt in de env": {zonder("jwt-issuer"), append([]string{"RELA_JWT_ISSUER="}, deur...)},
	} {
		if _, err := lees(strings.Fields(c.args), c.env); err == nil {
			t.Errorf("%s: geaccepteerd", naam)
		}
	}
}
