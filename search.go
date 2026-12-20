package main

import (
	"context"
	"encoding/xml"
	"errors"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Source struct{ Title, Text, URL, Host, Date string }
type searchItem struct {
	Title     string `xml:"title"`
	Link      string `xml:"link"`
	Text      string `xml:"description"`
	Published string `xml:"pubDate"`
}

var markup = regexp.MustCompile(`<[^>]+>`)

func plain(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(markup.ReplaceAllString(s, " "))), " ")
}
func searchTerms(q string) string {
	skip := " hvad ved der er var på om i hvordan hvornår hvorfor hvilke hvilken hvilket hvor hvem kan du man det den de en et og af at så noget mig lige fortælle fortæl find vis for seneste nyheder nyeste senest sidste nye fra med gerne søg nettet internettet hvad's what who how when about the is are a an for latest news please tell me "
	var words []string
	for _, w := range strings.Fields(q) {
		w = strings.Trim(w, ".,:!?()\"'’")
		if w == "" || strings.Contains(skip, " "+strings.ToLower(w)+" ") {
			continue
		}
		words = append(words, w)
		if len(words) == 14 {
			break
		}
	}
	return shorten(strings.Join(words, " "), 220)
}
func sourceURL(link string) (string, string) {
	u, e := url.Parse(link)
	if e != nil {
		return "", ""
	}
	if strings.EqualFold(u.Hostname(), "www.bing.com") && u.Path == "/news/apiclick.aspx" {
		u, e = url.Parse(u.Query().Get("url"))
	}
	if e != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || !strings.Contains(u.Hostname(), ".") || net.ParseIP(u.Hostname()) != nil || strings.ContainsAny(u.Host, "\\\" ") || len(u.String()) > 2048 {
		return "", ""
	}
	return u.String(), strings.TrimPrefix(u.Hostname(), "www.")
}
func searchFeed(body io.Reader, terms string, news bool, now time.Time) []Source {
	var feed struct {
		Items []searchItem `xml:"channel>item"`
	}
	if xml.NewDecoder(io.LimitReader(body, 384<<10)).Decode(&feed) != nil {
		return nil
	}
	var out []Source
	for _, item := range feed.Items {
		link, host := sourceURL(item.Link)
		title, snippet := plain(item.Title), plain(item.Text)
		if link == "" || title == "" || snippet == "" {
			continue
		}
		content := strings.ToLower(title + " " + snippet)
		matches := 0
		for _, w := range strings.Fields(strings.ToLower(terms)) {
			if strings.Contains(content, w) {
				matches++
			}
		}
		if matches == 0 {
			continue
		}
		date := ""
		if news {
			t, e := http.ParseTime(item.Published)
			if e != nil || t.Before(now.AddDate(0, 0, -31)) || t.After(now.Add(time.Hour)) {
				continue
			}
			date = t.Format("2006-01-02")
		}
		out = append(out, Source{shorten(title, 140), shorten(snippet, 350), link, host, date})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date > out[j].Date })
	return out
}
func webSearch(ctx context.Context, q, lang string) []Source {
	// Only keywords from the current question leave the device.
	terms := searchTerms(q)
	if terms == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	market := "da-DK"
	if lang == "en" {
		market = "en-US"
	}
	type batch struct {
		kind  int
		items []Source
	}
	ch := make(chan batch, 2)
	for i, path := range []string{"news/search", "search"} {
		go func() {
			b := batch{kind: i}
			defer func() { ch <- b }()
			query := url.Values{"format": {"rss"}, "mkt": {market}, "q": {terms}}
			req, e := http.NewRequestWithContext(ctx, "GET", "https://www.bing.com/"+path+"?"+query.Encode(), nil)
			if e != nil {
				return
			}
			req.Header.Set("User-Agent", "Taleklar/0.4 (+https://github.com/antonhjuhl/Taleklar)")
			resp, e := client.Do(req)
			if e != nil {
				return
			}
			defer resp.Body.Close()
			if resp.StatusCode == 200 {
				b.items = searchFeed(resp.Body, terms, i == 0, time.Now())
			}
		}()
	}
	var groups [2][]Source
	for range 2 {
		select {
		case b := <-ch:
			groups[b.kind] = b.items
		case <-ctx.Done():
		}
	}
	var out []Source
	seen := map[string]bool{}
	for i := 0; i < max(len(groups[0]), len(groups[1])) && len(out) < 5; i++ {
		for _, group := range groups {
			if i >= len(group) || len(out) == 5 {
				continue
			}
			item := group[i]
			if !seen[item.URL] {
				out = append(out, item)
				seen[item.URL] = true
			}
		}
	}
	return out
}
func (a *App) openSource(link string) error {
	for _, t := range a.chat {
		for _, src := range t.Sources {
			if link == src.URL && link != "" {
				go launchSource(link)
				return nil
			}
		}
	}
	return errors.New("That source is no longer available.")
}

// A cheap check for non-existent source numbers and invented dates or
// figures. Factual accuracy still requires checking the linked sources.
var citeRef = regexp.MustCompile(`\[([0-9]+)\]`)
var digits = regexp.MustCompile(`[0-9]+`)

func supportedWebReply(answer string, sources []Source) bool {
	refs := citeRef.FindAllStringSubmatch(answer, -1)
	if len(refs) == 0 {
		return false
	}
	allowed := map[string]bool{}
	for _, ref := range refs {
		n, e := strconv.Atoi(ref[1])
		if e != nil || n < 1 || n > len(sources) {
			return false
		}
		src := sources[n-1]
		for _, v := range digits.FindAllString(src.Title+" "+src.Text+" "+src.Date, -1) {
			allowed[strings.TrimLeft(v, "0")] = true
		}
	}
	for _, v := range digits.FindAllString(citeRef.ReplaceAllString(answer, ""), -1) {
		if !allowed[strings.TrimLeft(v, "0")] {
			return false
		}
	}
	return true
}
