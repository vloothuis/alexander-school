package nakijken

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

var (
	decimaal = regexp.MustCompile(`^(-?)\s?(\d+(?:\.\d+)?|\.\d+)$`)
	breuk    = regexp.MustCompile(`^(-?)\s?(?:(\d+) )?(\d+)/(\d+)$`)
	minnen   = strings.NewReplacer("−", "-", "–", "-", ",", ".", "½", " 1/2")
)

// LeesGetal leest een getal zoals een leerling het typt: -1,5, 12½,
// 12 1/2 of 25/2. Alles wat niet past, geeft NaN. Er wordt nooit code
// uitgevoerd.
func LeesGetal(s string) float64 {
	s = strings.TrimSpace(minnen.Replace(strings.TrimSpace(s)))
	s = witruimte.ReplaceAllString(s, " ")
	teken := func(m string) float64 {
		if m != "" {
			return -1
		}
		return 1
	}
	if m := decimaal.FindStringSubmatch(s); m != nil {
		x, err := strconv.ParseFloat(m[2], 64)
		if err != nil {
			return math.NaN()
		}
		return teken(m[1]) * x
	}
	if m := breuk.FindStringSubmatch(s); m != nil {
		heel, _ := strconv.ParseFloat("0"+m[2], 64)
		t, err1 := strconv.ParseFloat(m[3], 64)
		n, err2 := strconv.ParseFloat(m[4], 64)
		if err1 != nil || err2 != nil || n <= 0 {
			return math.NaN()
		}
		return teken(m[1]) * (heel + t/n)
	}
	return math.NaN()
}

// GetalGoed meldt of het getal dat de leerling typte binnen de marge ligt.
// Een marge van 0 betekent: op een miljoenste na.
func GetalGoed(tekst string, juist, marge float64) bool {
	if marge == 0 {
		marge = 1e-6
	}
	x := LeesGetal(tekst)
	return !math.IsNaN(x) && math.Abs(x-juist) <= marge
}

// ToonGetal schrijft een getal met een komma en een echt minteken.
func ToonGetal(x float64) string {
	x = math.Round(x*1e6) / 1e6
	s := strconv.FormatFloat(x, 'f', -1, 64)
	return strings.Replace(strings.Replace(s, ".", ",", 1), "-", "−", 1)
}

// Toeval is de toevalsgenerator van toets.js (mulberry32). Dezelfde code
// geeft dezelfde reeks.
type Toeval struct{ a uint32 }

// NieuwToeval maakt een generator voor een toetscode.
func NieuwToeval(code uint32) *Toeval { return &Toeval{a: code} }

// Getal geeft een getal in [0, 1).
func (r *Toeval) Getal() float64 {
	r.a += 0x6D2B79F5
	a := r.a
	t := (a ^ a>>15) * (1 | a)
	t = (t + (t^t>>7)*(61|t)) ^ t
	return float64(t^t>>14) / 4294967296
}

// Tussen geeft een geheel getal van a tot en met b.
func (r *Toeval) Tussen(a, b int) int { return a + int(math.Floor(r.Getal()*float64(b-a+1))) }

// Schud geeft een geschudde kopie van lijst.
func Schud[T any](r *Toeval, lijst []T) []T {
	a := append([]T(nil), lijst...)
	for i := len(a) - 1; i > 0; i-- {
		j := int(math.Floor(r.Getal() * float64(i+1)))
		a[i], a[j] = a[j], a[i]
	}
	return a
}

// Kies geeft een willekeurig element van lijst.
func Kies[T any](r *Toeval, lijst []T) T {
	return lijst[int(math.Floor(r.Getal()*float64(len(lijst))))]
}
