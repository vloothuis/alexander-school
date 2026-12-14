package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/vloothuis-lieuwes/halyard-components/go/vocab"
	"github.com/vloothuis-lieuwes/halyard/go/domain/manifest"

	"github.com/vloothuis/alexander-school/sail/paginas"
)

// TestMain laat het testprogramma ook de server zelf zijn, zodat de test het
// echte programma draait, met zijn eigen logboek.
func TestMain(m *testing.M) {
	if os.Getenv("OEFENTOETS_TEST_SERVER") != "" {
		os.Exit(draai(context.Background(), os.Args, os.Environ()))
	}
	os.Exit(m.Run())
}

const (
	publiek = "https://oefen.test"
	uitgev  = "https://inloggen.test"
	doel    = "oefentoets"
	koekje  = "pratique_sid=geheim-login-cookie"
)

type sleutels struct {
	key *ecdsa.PrivateKey
	url string
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func nieuweKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// nepPratique geeft de publieke sleutel, zoals Pratique dat doet.
func nepPratique(t *testing.T) sleutels {
	k := nieuweKey(t)
	pub, err := k.PublicKey.Bytes() // 4 || x || y
	if err != nil {
		t.Fatal(err)
	}
	jwks, _ := json.Marshal(map[string]any{"keys": []any{map[string]string{"kty": "EC", "crv": "P-256", "use": "sig", "alg": "ES256",
		"kid": "k1", "x": b64(pub[1:33]), "y": b64(pub[33:])}}})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(jwks)
	}))
	t.Cleanup(s.Close)
	return sleutels{key: k, url: s.URL}
}

// token ondertekent de claims; anders past ze aan.
func token(t *testing.T, key *ecdsa.PrivateKey, sub string, anders map[string]any) string {
	t.Helper()
	nu := time.Now()
	c := map[string]any{"iss": uitgev, "aud": doel, "sub": sub, "email": sub + "@mail.test", "iat": nu.Unix(), "exp": nu.Add(9 * time.Minute).Unix()}
	for k, v := range anders {
		c[k] = v
	}
	body, _ := json.Marshal(c)
	tekst := b64([]byte(`{"alg":"ES256","typ":"JWT","kid":"k1"}`)) + "." + b64(body)
	h := sha256.Sum256([]byte(tekst))
	r, s, err := ecdsa.Sign(rand.Reader, key, h[:])
	if err != nil {
		t.Fatal(err)
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return tekst + "." + b64(sig)
}

func vrijePoort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	_, p, _ := net.SplitHostPort(l.Addr().String())
	return p
}

// project kopieert toetsen/ zonder .rela, met een acl.yaml die niemand iets
// geeft. Die hoort geen effect te hebben: -read-only zet hem uit. Zou hij
// gelden, dan kan rela een ander id dan de sub geven, en faalt deze test.
func project(t *testing.T) string {
	t.Helper()
	van, naar := "../../../toetsen", t.TempDir()
	err := filepath.WalkDir(van, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(van, p)
		if d.IsDir() {
			if d.Name() == ".rela" {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(naar, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(naar, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	acl := "user_entity_type: toets\nprincipal_property: titel\nunmatched_principal: reject\n"
	if err := os.WriteFile(filepath.Join(naar, "acl.yaml"), []byte(acl), 0o644); err != nil {
		t.Fatal(err)
	}
	return naar
}

type logboek struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *logboek) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *logboek) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

type server struct {
	t    *testing.T
	map_ string
	data string // map van de database
	deur string // adres van de voordeur
	rela string
	log  *logboek
	cmd  *exec.Cmd
	klr  chan error
}

func startServer(t *testing.T, s sleutels) *server {
	t.Helper()
	deur, rela := "127.0.0.1:"+vrijePoort(t), vrijePoort(t)
	zelf, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	u := &server{t: t, map_: project(t), data: filepath.Join(t.TempDir(), "data"), deur: deur, rela: "127.0.0.1:" + rela, log: &logboek{}, klr: make(chan error, 1)}
	u.cmd = exec.Command(zelf, "--project="+u.map_, "--port="+rela, "--read-only", "--allowed-origin="+publiek,
		"--jwt-issuer="+uitgev, "--jwt-audience="+doel, "--jwt-jwks-url="+s.url, "--jwt-header=Authorization")
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "RELA_") {
			u.cmd.Env = append(u.cmd.Env, e)
		}
	}
	u.cmd.Env = append(u.cmd.Env, "OEFENTOETS_TEST_SERVER=1", VoordeurVar+"="+deur,
		LeerdataVar+"="+filepath.Join(u.data, "leerdata.db"))
	u.cmd.Stdout, u.cmd.Stderr = u.log, u.log
	if err := u.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() { u.klr <- u.cmd.Wait() }()
	t.Cleanup(func() { _ = u.cmd.Process.Kill() })
	for eind := time.Now().Add(60 * time.Second); !strings.Contains(u.log.String(), "voordeur open"); {
		select {
		case err := <-u.klr:
			t.Fatalf("server gestopt: %v\n%s", err, u.log)
		case <-time.After(50 * time.Millisecond):
		}
		if time.Now().After(eind) {
			t.Fatalf("voordeur gaat niet open\n%s", u.log)
		}
	}
	return u
}

// client wacht niet eeuwig: een stroom van rela (/api/events) eindigt nooit.
var client = &http.Client{Timeout: time.Minute}

// vraag stuurt een verzoek zoals Pratique het doorstuurt: publieke Host, het
// login-cookie en een token. tok "" is geen token.
func (u *server) vraag(tok, methode, pad string, body any, anders map[string]string) (int, string) {
	u.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(methode, "http://"+u.deur+pad, r)
	if err != nil {
		u.t.Fatal(err)
	}
	req.Host = "oefen.test"
	req.Header.Set("Cookie", koekje)
	req.Header.Set("Origin", publiek)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	for k, v := range anders {
		if v == "" {
			req.Header.Del(k)
		} else {
			req.Header.Set(k, v)
		}
	}
	res, err := client.Do(req)
	if err != nil {
		u.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

// caps zegt dat de client Markdown toont; anders zijn figuren tekst.
var caps = strings.Join(append(manifest.BaselineNames(), vocab.TypeTextV1), ",")

func paginaPad(p string) string {
	return "/api/halyard/page?caps=" + url.QueryEscape(caps) + "&path=" + url.QueryEscape(p)
}

type pagina struct{ Path, Position string }

func (u *server) pagina(tok, pad string) (pagina, string) {
	u.t.Helper()
	code, b := u.vraag(tok, "GET", paginaPad(pad), nil, nil)
	if code != 200 {
		u.t.Fatalf("%s: %d %s", pad, code, b)
	}
	var p pagina
	if err := json.Unmarshal([]byte(b), &p); err != nil {
		u.t.Fatal(err)
	}
	return p, b
}

func (u *server) submit(tok string, p pagina, actie, over string, waarden map[string]any) (int, string) {
	u.t.Helper()
	return u.vraag(tok, "POST", "/api/halyard/submit", map[string]any{"path": p.Path, "position": p.Position, "action": actie,
		"subject": over, "values": waarden}, nil)
}

var (
	naarSessie = regexp.MustCompile(`"to":"/sessie/([a-z2-7]{26})"`)
	somFiguur  = regexp.MustCompile(`/sessie/[a-z2-7]{26}/figuur/q[0-9]+\.svg`)
)

// TestTweeLeerlingen is de negatieve test uit sail/VOORTGANG.md, hoofdstuk 8.
func TestTweeLeerlingen(t *testing.T) {
	if testing.Short() {
		t.Skip("start de hele server")
	}
	s := nepPratique(t)
	u := startServer(t, s)
	a, b := token(t, s.key, "usr_anna", nil), token(t, s.key, "usr_bram", nil)

	if _, p := u.pagina(a, "/"); !strings.Contains(p, "bewaart je scores") || strings.Contains(p, "geen account nodig") {
		t.Errorf("tekst met login: %.300s", p)
	}

	// Anna begint een toets met sommen.
	start, _ := u.pagina(a, "/toets/TS-ELZMUD?modus=toets")
	_, uit := u.submit(a, start, "start", "form:start", map[string]any{"modus": "toets",
		"delen": []string{"lin", "kwad", "pyth", "toep", "vorm"}, "max": "0", "code": "12"})
	m := naarSessie.FindStringSubmatch(uit)
	if m == nil {
		t.Fatalf("start: %s", uit)
	}
	van, nep := m[1], strings.Repeat("a", 26)
	toets, voor := u.pagina(a, "/sessie/"+van)
	fig := somFiguur.FindString(voor)
	if fig == "" {
		t.Fatal("geen figuur van een som in de toets")
	}
	if code, svg := u.vraag(a, "GET", "/api/halyard"+fig, nil, nil); code != 200 || !strings.Contains(svg, "<svg") {
		t.Fatalf("figuur voor Anna: %d", code)
	}

	// Voor Bram bestaat haar sessie niet, net als een verzonnen id.
	gelijk := func(wat string, c1 int, b1 string, c2 int, b2 string) {
		t.Helper()
		if b2 = strings.ReplaceAll(b2, nep, van); c1 != c2 || b1 != b2 {
			t.Errorf("%s: %d %.200s, bij een verzonnen id %d %.200s", wat, c1, b1, c2, b2)
		}
	}
	c1, b1 := u.vraag(b, "GET", paginaPad("/sessie/"+van), nil, nil)
	c2, b2 := u.vraag(b, "GET", paginaPad("/sessie/"+nep), nil, nil)
	gelijk("pagina", c1, b1, c2, b2)
	if !strings.Contains(b1, "niet meer open") {
		t.Errorf("pagina voor Bram: %.300s", b1)
	}
	c1, b1 = u.submit(b, toets, "nakijken", "", nil)
	c2, b2 = u.submit(b, pagina{"/sessie/" + nep, toets.Position}, "nakijken", "", nil)
	gelijk("submit", c1, b1, c2, b2)
	if !strings.Contains(b1, "refused") {
		t.Errorf("submit van Bram: %s", b1)
	}
	c1, b1 = u.vraag(b, "GET", "/api/halyard"+fig, nil, nil)
	c2, b2 = u.vraag(b, "GET", "/api/halyard"+strings.Replace(fig, van, nep, 1), nil, nil)
	gelijk("figuur", c1, b1, c2, b2)
	if c1 != 404 {
		t.Errorf("figuur voor Bram: %d", c1)
	}
	if _, na := u.pagina(a, "/sessie/"+van); na != voor {
		t.Error("de toets van Anna is veranderd")
	}

	// Anna zelf kan wel nakijken, en houdt haar vervolgsessie.
	if _, uit = u.submit(a, toets, "nakijken", "", nil); !strings.Contains(uit, `"stored"`) {
		t.Fatalf("nakijken: %.300s", uit)
	}
	toets, _ = u.pagina(a, "/sessie/"+van)
	_, uit = u.submit(a, toets, "foutOpnieuw", "", nil)
	if m = naarSessie.FindStringSubmatch(uit); m == nil {
		t.Fatalf("foutOpnieuw: %.300s", uit)
	}
	if _, p := u.pagina(a, "/sessie/"+m[1]); strings.Contains(p, "niet meer open") {
		t.Error("de vervolgsessie is niet van Anna")
	}
	if _, p := u.pagina(b, "/sessie/"+m[1]); !strings.Contains(p, "niet meer open") {
		t.Error("de vervolgsessie is van iedereen")
	}

	// De voortgang van Anna is alleen van haar. Elke pagina staat in deze
	// lijst; een nieuwe pagina laat de test falen tot hij hier ook staat.
	adres := map[string]string{"/": "/", "/toets/{id}": "/toets/TS-ELZMUD", "/sessie/{id}": "/sessie/" + van, "/voortgang": "/voortgang",
		"/voortgang/{id}": "/voortgang/TS-ELZMUD", "/gegevens": "/gegevens", "/_menu": "/_menu"}
	var paden []string
	for _, r := range paginas.Patronen() {
		if adres[r] == "" {
			t.Errorf("pagina %s staat niet in de lijst van deze test", r)
			continue
		}
		paden = append(paden, paginaPad(adres[r]))
	}
	const download = "/api/halyard/gegevens.json"

	// Ook een flashcard van Anna.
	st, _ := u.pagina(a, "/toets/TS-ELZMUD?modus=kaarten")
	_, uit = u.submit(a, st, "start", "form:start", map[string]any{"modus": "kaarten", "delen": []string{"lin", "kwad", "pyth", "toep", "vorm"}, "max": "0", "code": ""})
	if m = naarSessie.FindStringSubmatch(uit); m == nil {
		t.Fatalf("flashcards: %.300s", uit)
	}
	ronde, tekst := u.pagina(a, "/sessie/"+m[1])
	kaart := regexp.MustCompile(`"kaart-\d+"`).FindString(tekst)
	if _, uit = u.submit(b, ronde, "wist", strings.Trim(kaart, `"`), nil); !strings.Contains(uit, "refused") {
		t.Errorf("Bram kiest bij een kaart van Anna: %.300s", uit)
	}
	if _, uit = u.submit(a, ronde, "wist", strings.Trim(kaart, `"`), nil); !strings.Contains(uit, `"stored"`) {
		t.Fatalf("flashcard: %.300s", uit)
	}
	paden = append(paden, "/api/halyard"+fig, "/api/halyard/shell", "/api/halyard/figuren/x.svg", download)

	_, vanAnna := u.vraag(a, "GET", download, nil, nil)
	if n := strings.Count(vanAnna, `"vraagId"`); n < 10 || !strings.Contains(vanAnna, "usr_anna") || strings.Count(vanAnna, `"begripId"`) != 1 {
		t.Fatalf("download van Anna: %d antwoorden: %.300s", n, vanAnna)
	}
	req, _ := http.NewRequest("GET", "http://"+u.deur+download, nil)
	req.Header.Set("Authorization", "Bearer "+a)
	req.Header.Set("Origin", publiek)
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if h := res.Header; h.Get("Cache-Control") != "private, no-store" || !strings.HasPrefix(h.Get("Content-Disposition"), "attachment") || h.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("kopjes van de download: %v", h)
	}
	if _, p := u.pagina(a, "/gegevens"); strings.Contains(p, "niets over jou bewaard") {
		t.Error("Mijn gegevens van Anna is leeg")
	}
	for _, pad := range paden {
		if _, p := u.vraag(b, "GET", pad, nil, nil); strings.Contains(p, "usr_anna") {
			t.Errorf("%s voor Bram noemt Anna", pad)
		}
	}
	// Met een eigen kaart ziet Bram alleen die.
	st, _ = u.pagina(b, "/toets/TS-ELZMUD?modus=kaarten")
	_, uit = u.submit(b, st, "start", "form:start", map[string]any{"modus": "kaarten", "delen": []string{"lin"}, "max": "0", "code": ""})
	if m = naarSessie.FindStringSubmatch(uit); m == nil {
		t.Fatalf("flashcards van Bram: %.300s", uit)
	}
	ronde, tekst = u.pagina(b, "/sessie/"+m[1])
	u.submit(b, ronde, "wist", strings.Trim(regexp.MustCompile(`"kaart-\d+"`).FindString(tekst), `"`), nil)
	if _, d := u.vraag(b, "GET", download, nil, nil); strings.Count(d, `"begripId"`) != 1 || strings.Contains(d, `"vraagId"`) {
		t.Errorf("download van Bram: %.600s", d)
	}
	if _, d := u.vraag(a, "GET", download, nil, nil); d != vanAnna {
		t.Error("de kaart van Bram verandert de download van Anna")
	}
	leeg := func(wie, tok string) bool {
		t.Helper()
		_, d := u.vraag(tok, "GET", download, nil, nil)
		_, p := u.pagina(tok, "/voortgang")
		if !strings.Contains(d, `"antwoorden": []`) || !strings.Contains(d, `"flashcards": []`) {
			return false
		}
		if !strings.Contains(p, "nog geen vragen of flashcards gemaakt") {
			t.Errorf("voortgang van %s past niet bij de download", wie)
		}
		return true
	}
	// Wissen door Bram laat Anna heel, en Anna kan zelf wissen.
	pg, _ := u.pagina(b, "/gegevens")
	if _, uit := u.submit(b, pg, "wisGegevens", "wissen", nil); !strings.Contains(uit, `"stored"`) {
		t.Errorf("wissen door Bram: %.300s", uit)
	}
	if _, d := u.vraag(a, "GET", download, nil, nil); d != vanAnna {
		t.Error("wissen door Bram raakt Anna")
	}

	// Tokens die niet deugen: 401 op elke route.
	nu := time.Now()
	geldig := strings.Split(a, ".")
	for naam, tok := range map[string]string{
		"geen":             "",
		"verlopen":         token(t, s.key, "usr_anna", map[string]any{"exp": nu.Add(-time.Second).Unix()}),
		"nog niet geldig":  token(t, s.key, "usr_anna", map[string]any{"nbf": nu.Add(time.Minute).Unix()}),
		"ander doel":       token(t, s.key, "usr_anna", map[string]any{"aud": "iets-anders"}),
		"andere uitgever":  token(t, s.key, "usr_anna", map[string]any{"iss": "https://kwaad.test"}),
		"andere sleutel":   token(t, nieuweKey(t), "usr_anna", nil),
		"zonder leerling":  token(t, s.key, "", nil),
		"leerling unknown": token(t, s.key, "unknown", nil),
		"alg none":         b64([]byte(`{"alg":"none","typ":"JWT"}`)) + "." + geldig[1] + ".",
	} {
		for _, pad := range paden {
			if code, b := u.vraag(tok, "GET", pad, nil, nil); code != 401 {
				t.Errorf("token %s, %s: %d %.200s", naam, pad, code, b)
			}
		}
		if code, _ := u.submit(tok, toets, "nakijken", "", nil); code != 401 {
			t.Errorf("token %s, submit: %d", naam, code)
		}
		if code, _ := u.submit(tok, pg, "wisGegevens", "wissen", nil); code != 401 {
			t.Errorf("token %s, wissen: %d", naam, code)
		}
	}
	if _, d := u.vraag(a, "GET", download, nil, nil); d != vanAnna {
		t.Error("een token dat niet deugt, veranderde iets")
	}

	// De webclient blijft niet achter op een gedeelde computer.
	res, err = client.Get("http://" + u.deur + "/")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if h := res.Header.Get("Cache-Control"); res.StatusCode == 200 && h != "no-store" {
		t.Errorf("webclient: Cache-Control %q", h)
	}

	// Te veel verzoeken van een leerling raken alleen die leerling.
	druk, code := token(t, s.key, "usr_druk", nil), 200
	for i := 0; i < 2000 && code == 200; i++ {
		code, _ = u.vraag(druk, "GET", "/api/halyard/shell", nil, nil)
	}
	if code != 429 {
		t.Errorf("na 2000 verzoeken: %d, verwacht 429", code)
	}
	if code, _ := u.vraag(b, "GET", "/api/halyard/shell", nil, nil); code != 200 {
		t.Errorf("Bram heeft last van een ander: %d", code)
	}

	// Een andere website.
	for naam, h := range map[string]map[string]string{
		"zonder Origin": {"Origin": ""}, "vreemde Origin": {"Origin": "https://kwaad.test"}} {
		for _, pad := range []string{paginaPad("/"), download} {
			if code, _ := u.vraag(a, "GET", pad, nil, h); code != 403 {
				t.Errorf("%s, %s: %d, verwacht 403", naam, pad, code)
			}
		}
	}

	// De voordeur laat de rest van rela dicht.
	for _, pad := range []string{"/api", "/api/v1/_me", "/api/v1/toetsen", "/api/events", "/./api/v1/_me", "/x/../api/v1/_me",
		"//api/v1/_me", "/api/halyard/../v1/_me", "/api/halyard/%2e%2e/v1/_me", "/api%2fv1/_me", "/__oefentoets/bewijs"} {
		if code, _ := u.vraag(a, "GET", pad, nil, nil); code != 404 {
			t.Errorf("%s: %d, verwacht 404", pad, code)
		}
	}
	if code, _ := u.vraag(a, "POST", "/webhooks/idp", map[string]any{}, nil); code != 405 {
		t.Errorf("webhook: %d, verwacht 405", code)
	}

	pg, _ = u.pagina(a, "/gegevens")
	if _, uit := u.submit(a, pg, "wisGegevens", "wissen", nil); !strings.Contains(uit, `"stored"`) || !leeg("Anna", a) {
		t.Errorf("wissen door Anna: %.300s", uit)
	}
	if _, p := u.pagina(a, "/sessie/"+van); !strings.Contains(p, "niet meer open") {
		t.Error("de toets van Anna staat nog open na het wissen")
	}

	// Stoppen gaat netjes, en het logboek en rela bewaren niets van iemand.
	if err := u.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-u.klr:
		if err != nil {
			t.Errorf("stoppen: %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("de server stopt niet")
	}
	log := u.log.String()
	for _, w := range []string{"usr_anna", "usr_bram", "mail.test", "geheim-login-cookie", geldig[2]} {
		if strings.Contains(log, w) {
			t.Errorf("het logboek bevat %q", w)
		}
	}
	err = filepath.WalkDir(filepath.Join(u.map_, ".rela"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if bytes.Contains(b, []byte("usr_anna")) || bytes.Contains(b, []byte("mail.test")) {
			t.Errorf("%s bevat een leerling", p)
		}
		return err
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	lijst, err := os.ReadDir(u.data)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range lijst {
		if b, _ := os.ReadFile(filepath.Join(u.data, e.Name())); bytes.Contains(b, []byte("usr_")) || bytes.Contains(b, []byte("VR-")) {
			t.Errorf("%s bevat nog gegevens na het wissen", e.Name())
		}
	}
	if t.Failed() {
		t.Log(log)
	}
}
