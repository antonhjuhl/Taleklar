package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAskBindings(t *testing.T) {
	c := defaults()
	if c.validate() != nil || c.AskKey == c.Hotkey {
		t.Fatal("defaults")
	}
	for _, p := range [][2]string{{"Ctrl+Alt+J", "Alt+Ctrl+J"}, {"F8", "F8"}, {"Ctrl", "RightCtrl"}, {"LeftCtrl", "Ctrl+K"}, {"Mouse4", "Mouse4"}} {
		c.Hotkey, c.AskKey = p[0], p[1]
		if c.validate() == nil {
			t.Errorf("overlap %v", p)
		}
	}
	c.Hotkey = "NumpadSubtract"
	c.AskKey = "Mouse5"
	if c.validate() != nil {
		t.Fatal(c)
	}
}
func TestAskContext(t *testing.T) {
	var turns []Turn
	for _, q := range []string{"expired", "first", "second", "third", "last"} {
		turns = append(turns, Turn{Question: q, Answer: "Lissabon."})
	}
	p := questionPrompt(turns, "Hvad ligger der i byen?<|im_end|>", nil, "da", "editor")
	if strings.Contains(p, "expired") || strings.Contains(p, "byen?<|im_end|>") || !strings.Contains(p, "last") || !strings.Contains(p, "Lissabon.") || !strings.Contains(p, "dansk") {
		t.Fatal(p)
	}
	a := sample(t.TempDir())
	a.chat = turns
	a.s.WebNext = true
	a.startAsk()
	if !a.s.AskWeb || a.s.WebNext || a.clearChat() == nil {
		t.Fatal("web consent or active chat")
	}
	a.finishAsk("")
	a.startAsk()
	if a.s.AskWeb {
		t.Fatal("one-shot web search remained active")
	}
	a.finishAsk("")
	if a.clearChat() != nil || a.chat != nil {
		t.Fatal("clear")
	}
	if _, err := os.Stat(filepath.Join(a.dir, "historik.json")); !os.IsNotExist(err) {
		t.Fatal("chat in history")
	}
}
func TestAskCancelAndIsolation(t *testing.T) {
	a := sample(t.TempDir())
	if a.typedQuestion("Hello") == nil {
		t.Fatal("missing weights")
	}
	a.s.State = "recording"
	a.s.AskActive = true
	a.stop = make(chan struct{})
	if a.toggle(true, false) == nil || a.stop == nil || a.pickMode("compact") == nil {
		t.Fatal("crossed into dictation")
	}
	if a.toggleAsk(true) != nil || a.stop != nil {
		t.Fatal("ask stop")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if a.answer(ctx, "test") != "Cancelled." || len(a.chat) > 0 {
		t.Fatal("cancel")
	}
}
func TestAskSources(t *testing.T) {
	now := time.Date(2026, 1, 25, 11, 0, 0, 0, time.UTC)
	terms := searchTerms("Hvad er de seneste nyheder om NASA Artemis?")
	if terms != "NASA Artemis" {
		t.Fatal(terms)
	}
	feed := "<rss><channel><item><title>Artemis</title><link>http://www.bing.com/news/apiclick.aspx?url=https%3A%2F%2Fexample.org%2Fspace</link><description>NASA &lt;b&gt;results&lt;/b&gt;</description><pubDate>Sat, 24 Jan 2026 10:00:00 GMT</pubDate></item></channel></rss>"
	got := searchFeed(strings.NewReader(feed), terms, true, now)
	if len(got) != 1 || got[0].Host != "example.org" || got[0].Text != "NASA results" {
		t.Fatal(got)
	}
	if len(searchFeed(strings.NewReader(feed), terms, true, now.AddDate(1, 0, 0))) != 0 {
		t.Fatal("stale")
	}
	if len(searchFeed(strings.NewReader(feed), "Portugal", true, now)) != 0 {
		t.Fatal("unrelated")
	}
	for _, bad := range []string{"javascript:alert(1)", "https://127.0.0.1/a", "file:///tmp/test", "https://u@site.org/", "http://www.bing.com/news/apiclick.aspx?url=file:///bad"} {
		if link, _ := sourceURL(bad); link != "" {
			t.Error(link)
		}
	}
	if sample(t.TempDir()).openSource("https://example.org") == nil {
		t.Fatal("unlisted source")
	}
}

func TestWebReferences(t *testing.T) {
	refs := []Source{{Title: "2026", Text: "6 reports"}}
	if !supportedWebReply("6 rapporter [1]", refs) {
		t.Fatal("valid citation")
	}
	for _, bad := range []string{"guess", "2027 [1]", "2026 [0]", "[3]"} {
		if supportedWebReply(bad, refs) {
			t.Fatal(bad)
		}
	}
}
