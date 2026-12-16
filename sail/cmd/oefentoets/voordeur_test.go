package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vloothuis/alexander-school/sail/voordeur"
)

func luister(t *testing.T) net.Listener {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l
}

// Valt de voordeur uit, dan stopt rela en is de code 1, ook als rela netjes
// stopt.
func TestVoordeurValtUit(t *testing.T) {
	l := luister(t)
	code := metVoordeur(context.Background(), l, "127.0.0.1:1", func(ctx context.Context, _ string) int {
		_ = l.Close()
		select {
		case <-ctx.Done():
		case <-time.After(10 * time.Second):
			t.Error("rela draait door zonder voordeur")
		}
		return 0
	})
	if code != 1 {
		t.Errorf("code %d, verwacht 1", code)
	}
}

// Stoppen tijdens het laden is geen mislukte start; een echte fout wel.
func TestStoppenTijdensStart(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	if code := metVoordeur(ctx, luister(t), "127.0.0.1:1", func(context.Context, string) int { stop(); return 1 }); code != 0 {
		t.Errorf("gestopt: code %d, verwacht 0", code)
	}
	if code := metVoordeur(context.Background(), luister(t), "127.0.0.1:1", func(context.Context, string) int { return 1 }); code != 1 {
		t.Errorf("mislukt: code %d, verwacht 1", code)
	}
}

// Bij het stoppen gaat de voordeur dicht terwijl rela nog draait, en houdt
// een half verzoek het stoppen niet langer op dan uitloop.
func TestVoordeurEerstDicht(t *testing.T) {
	oud := uitloop
	uitloop = 300 * time.Millisecond
	defer func() { uitloop = oud }()

	var bewijs atomic.Value
	bewijs.Store("")
	rela := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == voordeur.BewijsPad {
			_, _ = io.WriteString(w, bewijs.Load().(string))
			return
		}
		_, _ = io.Copy(io.Discard, r.Body)
	}))
	defer rela.Close()
	l := luister(t)
	adres := "http://" + l.Addr().String()
	open := func() bool {
		res, err := http.Get(adres + "/")
		if err != nil {
			return false
		}
		res.Body.Close()
		return res.StatusCode == http.StatusOK
	}
	wacht := func(wat string, f func() bool) {
		t.Helper()
		for eind := time.Now().Add(10 * time.Second); !f(); time.Sleep(10 * time.Millisecond) {
			if time.Now().After(eind) {
				t.Fatal(wat)
			}
		}
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	start := make(chan string)
	klaar := make(chan int, 1)
	relaStopt := make(chan struct{})
	go func() {
		klaar <- metVoordeur(ctx, l, strings.TrimPrefix(rela.URL, "http://"), func(_ context.Context, b string) int {
			start <- b
			<-relaStopt
			return 0
		})
	}()
	bewijs.Store(<-start)
	wacht("de voordeur gaat niet open", open)

	half, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer half.Close()
	_, _ = io.WriteString(half, "POST /api/halyard/submit HTTP/1.1\r\nHost: x\r\nContent-Length: 1000\r\n\r\n{")
	time.Sleep(50 * time.Millisecond)

	stop()
	wacht("de voordeur blijft open", func() bool { return !open() })
	close(relaStopt)
	select {
	case code := <-klaar:
		if code != 0 {
			t.Errorf("code %d, verwacht 0", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("een half verzoek houdt het stoppen tegen")
	}
}
