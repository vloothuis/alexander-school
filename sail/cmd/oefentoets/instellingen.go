package main

import (
	"errors"
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
)

// VoordeurVar noemt het adres van de voordeur. Is hij gezet, dan draait de
// app met login.
const VoordeurVar = "OEFENTOETS_VOORDEUR"

// LeerdataVar noemt de database met de voortgang. Verplicht met login.
const LeerdataVar = "OEFENTOETS_LEERDATA"

// instellingen is wat main nodig heeft naast de vlaggen voor rela.
type instellingen struct {
	voordeur string // adres van de voordeur; leeg: zonder login
	rela     string // adres van rela; alleen met login
	leerdata string // bestand van de database; alleen met login
	project  string // map van het rela-project; alleen met login
}

var (
	zonderWaarde  = []string{"read-only", "quiet", "verbose"}
	altijd        = []string{"project", "port", "read-only", "quiet", "allowed-origin"}
	zonderLogin   = append([]string{"bind", "verbose", "access-log", "query-ceiling"}, altijd...)
	jwtVariabelen = map[string]string{"jwt-issuer": "RELA_JWT_ISSUER", "jwt-audience": "RELA_JWT_AUDIENCE",
		"jwt-jwks-url": "RELA_JWT_JWKS_URL", "jwt-header": "RELA_JWT_HEADER"}
	metLogin = append([]string{"jwt-issuer", "jwt-audience", "jwt-jwks-url", "jwt-header"}, altijd...)
)

// lees controleert args (zonder de programmanaam) en omgeving, en weigert
// alles wat rela anders zou kunnen lezen dan de app. Zie sail/VOORTGANG.md,
// "Stap 2 precies".
func lees(args, omgeving []string) (*instellingen, error) {
	env := map[string]string{}
	for _, e := range omgeving {
		naam, waarde, _ := strings.Cut(e, "=")
		env[naam] = waarde
	}
	voordeur, login := env[VoordeurVar]
	if login && voordeur == "" {
		return nil, fmt.Errorf("%s is leeg; geef een adres of haal hem weg", VoordeurVar)
	}
	mag := zonderLogin
	if login {
		mag = metLogin
	}
	vlag, err := vlaggen(args, mag)
	if err != nil {
		return nil, err
	}
	if aan, err := strconv.ParseBool(vlag["read-only"]); err != nil || !aan {
		return nil, errors.New("start met -read-only")
	}
	if !login {
		if _, er := env[LeerdataVar]; er {
			return nil, fmt.Errorf("%s is gezet, maar %s niet", LeerdataVar, VoordeurVar)
		}
		for _, v := range jwtVariabelen {
			if _, er := env[v]; er {
				return nil, fmt.Errorf("%s is gezet, maar %s niet", v, VoordeurVar)
			}
		}
		return &instellingen{}, nil
	}

	for naam := range env {
		if strings.HasPrefix(naam, "RELA_") && !slices.Contains(waarden(jwtVariabelen), naam) {
			return nil, fmt.Errorf("%s mag niet gezet zijn met login", naam)
		}
	}
	for naam, v := range jwtVariabelen {
		waarde, er := vlag[naam]
		if !er {
			waarde = env[v]
		}
		if waarde == "" {
			return nil, fmt.Errorf("login vraagt om -%s", naam)
		}
		if naam == "jwt-header" && waarde != "Authorization" {
			return nil, errors.New("login vraagt om -jwt-header=Authorization")
		}
	}
	if vlag["allowed-origin"] == "" {
		return nil, errors.New("login vraagt om -allowed-origin met het publieke adres")
	}
	if vlag["project"] == "" {
		return nil, errors.New("login vraagt om -project")
	}
	if env[LeerdataVar] == "" {
		return nil, fmt.Errorf("login vraagt om %s met het bestand van de database", LeerdataVar)
	}
	poort, err := poortNummer(vlag["port"])
	if err != nil {
		return nil, fmt.Errorf("login vraagt om -port: %w", err)
	}
	host, vp, err := net.SplitHostPort(voordeur)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", VoordeurVar, err)
	}
	if host != "127.0.0.1" && host != "::1" {
		return nil, fmt.Errorf("%s: alleen 127.0.0.1 of ::1", VoordeurVar)
	}
	voordeurPoort, err := poortNummer(vp)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", VoordeurVar, err)
	}
	if voordeurPoort == poort {
		return nil, fmt.Errorf("%s en -port moeten verschillen", VoordeurVar)
	}
	return &instellingen{voordeur: voordeur, rela: net.JoinHostPort("127.0.0.1", strconv.Itoa(poort)),
		leerdata: env[LeerdataVar], project: vlag["project"]}, nil
}

// vlaggen leest args in de vorm -naam=waarde. Van allowed-origin, die vaker
// mag voorkomen, geeft hij de laatste waarde.
func vlaggen(args, mag []string) (map[string]string, error) {
	uit := map[string]string{}
	for _, a := range args {
		kaal, ok := strings.CutPrefix(a, "-")
		kaal = strings.TrimPrefix(kaal, "-")
		naam, waarde, metWaarde := strings.Cut(kaal, "=")
		if !ok || !slices.Contains(mag, naam) {
			return nil, fmt.Errorf("%q mag hier niet; toegestaan: -%s", a, strings.Join(mag, ", -"))
		}
		if !metWaarde {
			if !slices.Contains(zonderWaarde, naam) {
				return nil, fmt.Errorf("schrijf -%s=waarde", naam)
			}
			waarde = "true"
		}
		if waarde == "" {
			return nil, fmt.Errorf("-%s heeft geen waarde", naam)
		}
		if _, er := uit[naam]; er && naam != "allowed-origin" {
			return nil, fmt.Errorf("-%s staat er twee keer", naam)
		}
		uit[naam] = waarde
	}
	return uit, nil
}

func waarden(m map[string]string) (uit []string) {
	for _, v := range m {
		uit = append(uit, v)
	}
	return uit
}

func poortNummer(s string) (int, error) {
	n, err := strconv.Atoi(s)
	// rela vergelijkt de tekst, dus 08081 is bij rela een andere poort.
	if err != nil || n < 1 || n > 65535 || strconv.Itoa(n) != s {
		return 0, fmt.Errorf("%q is geen poort van 1 tot 65535", s)
	}
	return n, nil
}
