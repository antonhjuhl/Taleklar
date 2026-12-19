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
	c.Mode = "clean"
	raw := "Øh, vi havde en god dag i går. Det var hyggeligt at være sammen. Send planen senest fredag kl. 10. Tak for i dag."
	x := versions(raw, c)
	if x["raw"] != raw || strings.HasPrefix(x["clean"], "Øh") || x["short"] != "Send planen senest fredag kl. 10." || len(x["compact"]) >= len(raw) {
		t.Fatal(x)
	}
	c.Mode = "compact"
	x = versions(raw, c)
	if len(x) != 4 || x["raw"] != raw {
		t.Fatal(x)
	}
	if tidy("uhm, hello world") != "Hello world." {
		t.Fatal("English")
	}
	if tidy("vi må ikke sende det") != "Vi må ikke sende det." {
		t.Fatal("negation")
	}
	if tidy("Jeg bor på en ø og er øm i ryggen.") != "Jeg bor på en ø og er øm i ryggen." {
		t.Fatal("Danish words")
	}
}
func TestHistory(t *testing.T) {
	a := sample(t.TempDir())
	a.history = []Entry{{When: time.Now().UnixMilli(), ID: "new"}, {When: 1, ID: "old"}}
	if a.purge() != nil || len(a.history) != 1 {
		t.Fatal(a.history)
	}
	c := defaults()
	c.Days = 0
	if a.configure(c) != nil || len(a.history) != 0 {
		t.Fatal("failed to clear history")
	}
	if err := readJSON(a.path("historik.json"), &a.history); err != nil || len(a.history) > 0 {
		t.Fatal(err)
	}
	c.Hotkey = "Ctrl+F;"
	if c.validate() == nil {
		t.Fatal("invalid shortcut accepted")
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
		t.Fatal("unexpected level")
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
	cfg := defaults()
	cfg.Language = "da"
	a.capture(ctx, cfg, make(chan struct{}), false, false, "", func(_ string, _ <-chan struct{}, feed func([]byte)) error { feed(pcm); return nil })
	if len(a.history) != 1 || len(a.history[0].Texts) != 4 {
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
		v, e := a.rewrite(context.Background(), text, mode, cfg)
		t.Log(mode, v, e)
		if e != nil {
			t.Error(e)
		}
		if !strings.Contains(v, "fredag") || !strings.Contains(v, "10") {
			t.Error("missing date or time")
		}
	}
	if a.s.Ready["deep"] {
		cfg.Summary = "deep"
		source := "Hej, jeg vil lige prøve om det her virker. Vi skal gennemgå kalenderen, indbakken, bilagene, oversigten. Det er det vi skal have lavet."
		out, err := a.rewrite(context.Background(), source, "short", cfg)
		t.Log("4B summary", out, err)
		if err != nil {
			out = versions(source, cfg)["short"]
		}
		for _, w := range []string{"kalenderen", "indbakken", "bilagene", "oversigten"} {
			if !strings.Contains(strings.ToLower(out), w) {
				t.Error("missing item", w)
			}
		}
	}
}

func TestListOverClosingPhrase(t *testing.T) {
	for _, pair := range [][2]string{
		{"Hej, jeg vil lige prøve om det her virker. Lad mig lige liste nogle ting op. Kalenderen, indbakken, bilagene, oversigten. Det er det vi skal have lavet.", "Kalenderen, indbakken, bilagene, oversigten."},
		{"Hi. Just checking if this works. First we need to list a few things. Billing, exports, analytics and reports. That's what we need to do.", "Billing, exports, analytics and reports."},
	} {
		got := extract(pair[0], true)
		if got != pair[1] {
			t.Errorf("list %q", got)
		}
		if plausible(pair[0], "That's it.", "short", "en") {
			t.Error("empty closing accepted")
		}
	}
}
func TestOldVersions(t *testing.T) {
	r := Entry{Texts: map[string]string{"raw": "Øh, vi bestiller kaffe, mælk, te og sukker. Det var det.", "clean": "Vi bestiller kaffe, mælk, te og sukker. Det var det.", "short": "Det var det."}}
	completeEntry(&r)
	completeEntry(&r)
	if len(r.Texts) != 4 || len(r.Rebuilt) != 2 || !strings.Contains(r.Texts["short"], "sukker") || r.PreviousShort != "Det var det." {
		t.Fatal(r)
	}
	for _, m := range modes {
		c := defaults()
		c.Mode = m
		if len(versions("Test.", c)) != 4 {
			t.Fatal(m)
		}
	}
}
func TestDecisionsAndDeadlines(t *testing.T) {
	txt := "Hi. Please send the quote to Sam by Thursday. Do not share the contract. The budget is 900 euros. Thanks."
	v := extract(txt, true)
	for _, w := range []string{"Sam", "Thursday", "not", "900"} {
		if !strings.Contains(v, w) {
			t.Fatal(v)
		}
	}
}

func TestSummaryInput(t *testing.T) {
	raw := "Just testing if this works. Pack keys, gloves, boots and hats. That's what we need to do."
	if v := summaryInput(raw); v != "Pack keys, gloves, boots and hats." {
		t.Fatal(v)
	}
	if plausible(raw, "Pack keys and gloves.", "short", "en") {
		t.Fatal("missing items")
	}
	if plausible("Don't share the contract.", "Share the contract.", "short", "en") {
		t.Fatal("reversed action")
	}
	if got := summaryInput("Check the mic before Friday. Thanks."); got != "Check the mic before Friday." {
		t.Fatal(got)
	}
}

func TestBareList(t *testing.T) {
	if !bareList(summaryInput("Hi. Apples, pears, oranges, lemons. That is all.")) {
		t.Error("could not recognize bare list")
	}
	if bareList("Send notes, budget, estimates.") || bareList("Sam will sign. Photos, charts, lists.") {
		t.Error("dropped context")
	}
}

func TestCustomShortcut(t *testing.T) {
	for _, h := range []string{"Ctrl+Shift+9", "Win+Space", "Ctrl+F8", "F16", "Alt+Numpad7", "Ctrl+ArrowUp", "K", "9", "Å", "Æ", "Ø", "Space", "Escape", "Ctrl", "RightCtrl", "LeftShift", "Mouse4", "Alt+Mouse5", "Numpad2", "IntlBackslash", "MiddleMouse"} {
		if !validShortcut(h) {
			t.Errorf("rejected %q", h)
		}
	}
	for _, h := range []string{"", "AA", "Ctrl+", "Ctrl+RightCtrl", "Mouse1", "F25", "Alt+Alt+J", "Ctrl+F25", "Ctrl+K\nX", "Ctrl+J;", "Ctrl++"} {
		if validShortcut(h) {
			t.Errorf("accepted %q", h)
		}
	}
	if m, v, x := shortcut("Ctrl+Shift+9"); m != 6 || v != 57 || x != "Control + Shift + 9" {
		t.Fatal(m, v, x)
	}
}

func TestModeForOneRecording(t *testing.T) {
	a := sample(t.TempDir())
	if a.pickMode("compact") == nil {
		t.Fatal("idle mode change")
	}
	a.s.State = "recording"
	for _, m := range modes {
		if a.pickMode(m) != nil || a.s.CurrentMode != m || a.s.Config.Mode != defaults().Mode {
			t.Fatal("mode", m)
		}
	}
	if a.pickMode("other") == nil {
		t.Fatal("invalid mode")
	}
}

func TestOutline(t *testing.T) {
	raw := "Jeg vil gerne have en oversigt over alle møder på fredag og så vil jeg gerne have at vi sender planen til teamet inden frokost"
	if out := localOutline(raw); !strings.Contains(out, "\n- ") || !strings.Contains(out, "fredag") || !strings.Contains(out, "frokost") {
		t.Fatal(out)
	}
	c := defaults()
	c.Language = "da"
	if _, list := writingPrompt(raw, "compact", c, "pro"); !list {
		t.Fatal("no list")
	}
	if _, list := writingPrompt(raw, "clean", c, "pro"); list {
		t.Fatal("forced list")
	}
	if out := formatReply("1. One.\n\n• Two.\n- Three.", true); out != "- One.\n- Two.\n- Three." {
		t.Fatal(out)
	}
	if out := formatReply("- Just one.", true); out != "Just one." {
		t.Fatal(out)
	}
}

func TestStreamKeepsSamples(t *testing.T) {
	s := audioStream{ctx: context.Background(), send: make(chan []byte, 8)}
	pcm := make([]byte, 32000*79)
	for i := range pcm {
		pcm[i] = byte(i % 251)
	}
	s.feed(pcm)
	s.close()
	var joined []byte
	for b := range s.send {
		if len(b) < 17*32000 || len(b) > 25*32000 {
			t.Fatal("split", len(b))
		}
		joined = append(joined, b...)
	}
	joined = append(joined, s.pending...)
	if string(joined) != string(pcm) {
		t.Fatal("lost or duplicated audio")
	}
}

func TestButtonTransition(t *testing.T) {
	for _, hold := range []bool{false, true} {
		p := buttonState{down: true}
		for i, step := range []struct{ down, match, trigger, stop bool }{
			{true, true, false, false}, {false, true, false, false},
			{true, false, false, false}, {true, true, false, false}, {false, true, false, false},
			{true, true, true, false}, {true, true, false, false}, {false, false, false, hold},
			{false, true, false, false}, {true, true, true, false},
		} {
			trigger, stop := p.tick(step.down, step.match, hold)
			if trigger != step.trigger || stop != step.stop {
				t.Fatalf("step %d hold %v trigger %v stop %v", i, hold, trigger, stop)
			}
		}
	}
	if !pollingKey("Ctrl+Mouse4") || !pollingKey("RightAlt") || pollingKey("Ctrl+K") || pollingKey("A") {
		t.Fatal("wrong listener")
	}
}
func TestStorage(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a.dll", "b.dll", "tekst-temp.txt"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("12345"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if n := directoryBytes(dir); n != 10 {
		t.Fatal(n)
	}
}
