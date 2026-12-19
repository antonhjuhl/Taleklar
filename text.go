package main

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

var validKey = regexp.MustCompile(`^(Ctrl\+Alt|Ctrl\+Shift|Alt\+Shift)\+(Space|[A-Z]|F(?:[1-9]|1[012]))$`)
var filler = regexp.MustCompile(`(?i)(^|[\s,])(?:ø+h+m*|æ+h+m*|u+h+m*|e+r+m+|u+m{1,3})(?:[,.!?…]+)?([\s]|$)`)
var spaceBefore = regexp.MustCompile(`\s+([,.:;!?])`)
var word = regexp.MustCompile(`[\p{L}\p{N}]+`)
var action = regexp.MustCompile(`(?i)(?:^|\s)(?:skal|vil gerne|aftal\p{L}*|husk|beslut\p{L}*|vigtig\p{L}*|frist\p{L}*|inden|senest|klokken|send\p{L}*|møde\p{L}*|must|please|deadline|before|meeting|need|remember|plan)(?:\s|[.,?!]|$)`)
var digit = regexp.MustCompile(`\d`)
var stopWords = strings.Fields("den det de deres min mit dine vores har havde ville blive jeg du han hun til for med fra der var kan ligger som at hvordan noget eller bare godt hvis have været meget lidt the his her and you for from this was are can with that they would what about there")

func tidy(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	for i := 0; i < 3; i++ {
		s = filler.ReplaceAllString(s, "$1$2")
	}
	s = spaceBefore.ReplaceAllString(strings.Join(strings.Fields(s), " "), "$1")
	s = strings.Trim(s, " ,")
	if s == "" {
		return ""
	}
	r, n := utf8.DecodeRuneInString(s)
	s = string(unicode.ToUpper(r)) + s[n:]
	if l, _ := utf8.DecodeLastRuneInString(s); unicode.IsLetter(l) || unicode.IsDigit(l) {
		s += "."
	}
	return s
}
func sentences(s string) []string {
	var result []string
	start := 0
	for i, r := range s {
		if !strings.ContainsRune(".!?", r) {
			continue
		}
		if i+1 < len(s) && s[i+1] != ' ' {
			continue
		}
		t := strings.TrimSpace(s[start : i+1])
		if r == '.' && i+1 < len(s) {
			w := strings.Fields(strings.ToLower(t))
			if len(w) == 0 {
				continue
			}
			last := w[len(w)-1]
			if strings.Contains(" kl. nr. f.eks. bl.a. fx. ca. osv. mr. dr. dvs. evt. inkl. eks. ", " "+last+" ") || len(last) <= 2 {
				continue
			}
		}
		if t != "" {
			result = append(result, t)
		}
		start = i + 1
	}
	if t := strings.TrimSpace(s[start:]); t != "" {
		result = append(result, t)
	}
	return result
}

// Extract original sentences to keep dates, numbers and negations intact.
func extract(s string, short bool) string {
	ss := sentences(s)
	if len(ss) < 2 {
		return s
	}
	counts := map[string]int{}
	for _, w := range stopWords {
		counts[w] = -1000000
	}
	tokens := make([][]string, len(ss))
	for i, line := range ss {
		tokens[i] = word.FindAllString(strings.ToLower(line), -1)
		for _, w := range tokens[i] {
			if len(w) > 3 {
				counts[w]++
			}
		}
	}
	type rank struct{ index, score int }
	ranks := []rank{}
	seen := map[string]bool{}
	for i, line := range ss {
		key := strings.ToLower(line)
		if seen[key] {
			continue
		}
		seen[key] = true
		score := min(len(tokens[i]), 15)
		if i == 0 {
			score += 3
		}
		if i == len(ss)-1 {
			score += 2
		}
		if action.MatchString(line) {
			score += 18
		}
		if digit.MatchString(line) {
			score += 14
		}
		if strings.HasSuffix(line, "?") {
			score += 6
		}
		for _, w := range tokens[i] {
			if counts[w] > 1 {
				score += min(counts[w], 4)
			}
		}
		ranks = append(ranks, rank{i, score})
	}
	sort.SliceStable(ranks, func(i, j int) bool { return ranks[i].score > ranks[j].score })
	k := (len(ranks)*2 + 1) / 3
	if short {
		k = max(1, (len(ranks)+2)/4)
	}
	keep := map[int]bool{}
	for _, p := range ranks[:k] {
		keep[p.index] = true
	}
	var lines []string
	for i, l := range ss {
		if keep[i] {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, " ")
}
func versions(raw string, c Config) map[string]string {
	clean := tidy(raw)
	if clean == "" {
		clean = raw
	}
	out := map[string]string{}
	for _, m := range append(append([]string{}, c.Save...), c.Mode) {
		switch m {
		case "raw":
			out[m] = raw
		case "clean":
			out[m] = clean
		case "compact":
			out[m] = extract(clean, false)
		case "short":
			out[m] = extract(clean, true)
		}
	}
	return out
}
