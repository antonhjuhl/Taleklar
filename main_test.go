package main

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func sample(dir string) *App {
	return &App{dir: dir, url: "127.0.0.1:38600", token: id(), quit: make(chan struct{}), s: Status{State: "idle", Config: defaults(), Ready: map[string]bool{}}}
}
func TestVersions(t *testing.T) {
	c := defaults()
	c.Save = modes
	raw := "Øh, vi havde en god dag i går. Det var hyggeligt at være sammen. Send planen senest fredag kl. 10. Tak for i dag."
	x := versions(raw, c)
	if x["raw"] != raw || strings.HasPrefix(x["clean"], "Øh") || x["short"] != "Send planen senest fredag kl. 10." || len(x["compact"]) >= len(raw) {
		t.Fatal(x)
	}
	c.Save = []string{"clean"}
	x = versions(raw, c)
	if len(x) != 1 || x["raw"] != "" {
		t.Fatal(x)
	}
	if tidy("uhm, hello world") != "Hello world." {
		t.Fatal("engelsk")
	}
	if tidy("vi må ikke sende det") != "Vi må ikke sende det." {
		t.Fatal("negation")
	}
	if tidy("Jeg bor på en ø og er øm i ryggen.") != "Jeg bor på en ø og er øm i ryggen." {
		t.Fatal("danske ord")
	}
}
func TestHistory(t *testing.T) {
	a := sample(t.TempDir())
	a.history = []Entry{{When: time.Now().UnixMilli(), ID: "ny"}, {When: 1, ID: "gammel"}}
	if a.purge() != nil || len(a.history) != 1 {
		t.Fatal(a.history)
	}
	c := defaults()
	c.Days = 0
	if a.configure(c) != nil || len(a.history) != 0 {
		t.Fatal("ryddede ikke")
	}
	if err := readJSON(a.path("historik.json"), &a.history); err != nil || len(a.history) > 0 {
		t.Fatal(err)
	}
	c.Hotkey = "Ctrl+F;"
	if c.validate() == nil {
		t.Fatal("genvej burde afvises")
	}
}
func TestLocalOnly(t *testing.T) {
	a := sample(t.TempDir())
	for _, tc := range []struct {
		host, token, origin string
		code                int
	}{{a.url, a.token, "", 200}, {a.url, "", "", 403}, {"example.net", a.token, "", 403}, {a.url, a.token, "https://example.net", 403}} {
		r := httptest.NewRequest("POST", "http://"+tc.host+"/api/status", nil)
		r.Header.Set("X-Taleklar", tc.token)
		r.Header.Set("Origin", tc.origin)
		w := httptest.NewRecorder()
		a.handler().ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Fatal(w.Code)
		}
	}
}
func TestSignal(t *testing.T) {
	if meter(make([]byte, 1600)) != 0 || meter([]byte{0, 32, 1, 16}) < 70 {
		t.Fatal("uventet niveau")
	}
}
func TestPlausible(t *testing.T) {
	raw := "Vi må ikke sende planen fredag kl. 10."
	for _, bad := range []string{"Vi må sende planen fredag kl. 10.", "Vi må ikke sende planen fredag kl. 1.", "We will send it tomorrow.", "Vi må ikke sende planen tirsdag kl. 10."} {
		if plausible(raw, bad, "short", "da") {
			t.Errorf("accepted %q", bad)
		}
	}
	if !plausible(raw, "Send ikke planen fredag kl. 10.", "short", "da") {
		t.Error("valid summary rejected")
	}
}
func TestOffline(t *testing.T) {
	dir := os.Getenv("TALEKLAR_FIXTURES")
	if dir == "" {
		t.Skip("requires models and 16 kHz PCM in test directory")
	}
	a := sample(dir)
	if err := a.setupEngine(); err != nil {
		t.Fatal(err)
	}
	pcm, err := os.ReadFile(filepath.Join(dir, "sample.pcm"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	defer cancel()
	a.workers.Add(1)
	a.capture(ctx, defaults(), make(chan struct{}), false, false, "", func(_ string, _ <-chan struct{}, feed func([]byte)) error { feed(pcm); return nil })
	if len(a.history) != 1 || len(a.history[0].Texts) != 3 {
		t.Fatal("missing history", a.s.Message)
	}
	text := a.history[0].Texts["raw"]
	t.Log("Versions", a.history[0].Texts)
	t.Log("Transcription", text)
	if !strings.Contains(text, "fredag") {
		t.Fatal("missing word")
	}
	if os.Getenv("TALEKLAR_TEST_AI") != "yes" {
		return
	}
	if err = unpack(a.path("llama.zip"), a.path(llamaDir), true); err != nil {
		t.Fatal(err)
	}
	a.checkModels()
	if !a.s.Ready["ai"] {
		t.Fatal("AI not ready")
	}
	for _, mode := range []string{"clean", "short", "compact"} {
		v, e := a.rewrite(context.Background(), text, mode, defaults())
		t.Log(mode, v, e)
		if e != nil {
			t.Error(e)
		}
		if !strings.Contains(v, "fredag") || !strings.Contains(v, "10") {
			t.Error("missing date or time")
		}
	}
}
