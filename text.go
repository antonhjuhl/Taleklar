package main

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

var filler = regexp.MustCompile(`(?i)(^|[\s,])(?:ø+h+m*|æ+h+m*|u+h+m*|e+r+m+|u+m{1,3})(?:[,.!?…]+)?([\s]|$)`)
var spaceBefore = regexp.MustCompile(`\s+([,.:;!?])`)
var word = regexp.MustCompile(`[\p{L}\p{N}]+`)
var localAddress = regexp.MustCompile(`^http://127\.0\.0\.1:[0-9]{1,5}/#[0-9a-f]{48}$`)
var action = regexp.MustCompile(`(?i)(?:^|\s)(?:skal|vil gerne|aftal\p{L}*|husk|beslut\p{L}*|vigtig\p{L}*|frist\p{L}*|inden|senest|klokken|send\p{L}*|møde\p{L}*|must|please|deadline|before|meeting|need|remember|plan|finish|deliver|submit|fix|review|release|due|decision|decided|agreed|schedule|confirm|cancel|book|update|pay|call|buy|færdig|bestil|ret|opdater|ring|køb|lever|bekræft|aflys|lav|gennemgå|bet[ae]l)(?:\s|[.,?!]|$)`)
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

// Summarize specific information and keep enumerations together.
var timeWord = regexp.MustCompile(`(?i)(?:^|\s)(?:mandag|tirsdag|onsdag|torsdag|fredag|lørdag|søndag|i morgen|i dag|monday|tuesday|wednesday|thursday|friday|saturday|sunday|tomorrow|today|tonight|asap|noon)(?:\s|[.,?!]|$)`)
var generic = regexp.MustCompile(`(?i)^(?:hi|hello|hej|okay|ok|thanks(?: for today)?|tak(?: for i dag)?|that's it|that is all|det var det|det er alt|(?:(?:og |så )?det (?:er|var) (?:det|alt)[, ]*(?:(?:som )?vi (?:skal|må|vil) (?:have )?(?:gøre|lave|lavet|gjort))?)|(?:så )?det (?:skal|må) vi (?:gøre|lave)|(?:have )?det hele (?:lavet|gjort)|that(?:'s| is) (?:all|what)(?: we (?:need|have) to (?:do|finish))?|(?:we|you) (?:need to|should) do (?:that|this)|those are (?:all|the items|the things)|that needs to be done)[.!?, ]*$`)
var leadIn = regexp.MustCompile(`(?i)(?:\b(?:try|trying|check|testing|test)\b.{0,42}\b(?:works?|mic|hear|testing|recording)\b|(?:virker|høre mig|lige prøve|prøve at se|nogle ting op|liste nogle ting|et par ting|list a few things|a couple of things|if you can hear))`)
var negative = regexp.MustCompile(`(?i)(?:^|\s)(?:ikke|aldrig|ingen|uden|not|never|don't|cannot|can't|except|unless|avoid)(?:\s|[.,?!]|$)`)

type fact struct {
	index, score int
	important    bool
}

func listWords(line string) []string {
	raw := strings.Trim(line, " .!?")
	if j := strings.LastIndex(raw, ":"); j >= 0 && strings.Contains(raw[j+1:], ",") {
		raw = raw[j+1:]
	}
	parts := strings.Split(raw, ",")
	if len(parts) < 3 {
		if len(parts) != 2 {
			return nil
		}
		for _, sep := range []string{" and ", " og ", " or ", " eller "} {
			if a, b, ok := strings.Cut(parts[1], sep); ok {
				parts = []string{parts[0], a, b}
				break
			}
		}
	}
	if len(parts) < 3 {
		return nil
	}
	result := []string{}
	for i, part := range parts {
		words := word.FindAllString(strings.ToLower(part), -1)
		if len(words) == 0 || (i > 0 && len(words) > 9) {
			return nil
		}
		if i == 0 && len(words) > 12 {
			return nil
		}
		last := words[len(words)-1]
		if strings.Contains(" and og or eller okay ok så jeg just like lige also well hej yes no ", " "+last+" ") {
			continue
		}
		result = append(result, last)
	}
	if len(result) < 3 {
		return nil
	}
	return result
}

// Remove standalone mic checks and empty sign-offs before asking a small
// writing model to summarize. Keep concrete details even in informal speech.
func summaryInput(raw string) string {
	var keep []string
	for _, line := range sentences(tidy(raw)) {
		if generic.MatchString(line) {
			continue
		}
		if leadIn.MatchString(line) && !digit.MatchString(line) && !timeWord.MatchString(line) && len(listWords(line)) == 0 && !negative.MatchString(line) && !action.MatchString(line) {
			continue
		}
		keep = append(keep, line)
	}
	if len(keep) == 0 {
		return raw
	}
	return strings.Join(keep, " ")
}

// A short enumeration already is a summary. Avoid letting a generative
// model invent a status, deadline or action for a bare list of names.
func bareList(s string) bool {
	if len(sentences(s)) != 1 || len(listWords(s)) < 3 || negative.MatchString(s) || action.MatchString(s) || strings.ContainsAny(s, ":?!") {
		return false
	}
	for _, part := range strings.Split(s, ",") {
		if len(word.FindAllString(part, -1)) > 3 {
			return false
		}
	}
	return true
}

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
	ranks := []fact{}
	seen := map[string]bool{}
	for i, line := range ss {
		key := strings.ToLower(line)
		if seen[key] {
			continue
		}
		seen[key] = true
		listing := len(listWords(line)) >= 3
		concrete := !generic.MatchString(line) && (timeWord.MatchString(line) || digit.MatchString(line))
		task := action.MatchString(line)
		vague := generic.MatchString(line) || leadIn.MatchString(line)
		score := min(len(tokens[i]), 12)
		if listing {
			score += 58
		}
		if concrete {
			score += 26
		}
		if task {
			score += 18
		}
		if negative.MatchString(line) {
			score += 12
		}
		if strings.HasSuffix(line, "?") {
			score += 4
		}
		for _, w := range tokens[i] {
			if counts[w] > 1 {
				score += min(counts[w], 3)
			}
		}
		if vague && !concrete && !listing {
			score -= 70
		}
		if len(tokens[i]) <= 2 && !listing && !concrete {
			score -= 10
		}
		ranks = append(ranks, fact{i, score, listing || concrete || task && !vague || negative.MatchString(line) && !vague})
	}
	sort.SliceStable(ranks, func(i, j int) bool { return ranks[i].score > ranks[j].score })
	k := max(1, (len(ranks)*2+1)/3)
	if short {
		k = max(1, (len(ranks)+2)/4)
	}
	keep := map[int]bool{}
	for n, p := range ranks {
		if n == 0 || (n < k && p.score > 0) || (p.important && len(keep) < max(3, (len(ranks)+1)/2)) {
			keep[p.index] = true
		}
	}
	var lines []string
	for i, l := range ss {
		if keep[i] {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, " ")
}

// Keep long, unpunctuated speech readable even without a writing model.
var topicBreak = regexp.MustCompile(`(?i)\s+(?:(?:og |men )?så (?:(?:vil|skal|kan) (?:jeg|vi|du)|også)|(?:og )?(?:derudover|desuden|dernæst|for det andet|for det tredje|til sidst|secondly|finally|next up|in addition)|(?:og |and )(?:jeg vil også|jeg vil gerne|jeg har også|i also|i want|please|then we|also we))\b`)
var speechHesitation = regexp.MustCompile(`(?i)(^|[ ,])(?:hvad hedder det|altså|du ved|you know|i mean)(?:,? +)`)

func localOutline(s string) string {
	if !multiple(s) {
		return s
	}
	var lines []string
	start := 0
	for _, span := range topicBreak.FindAllStringIndex(s, -1) {
		if len(strings.Fields(s[start:span[0]])) < 7 || len(strings.Fields(s[span[0]:])) < 4 {
			continue
		}
		lines = append(lines, s[start:span[0]])
		start = span[0]
	}
	if start == 0 {
		lines = sentences(s)
	} else {
		lines = append(lines, s[start:])
	}
	if len(lines) < 2 {
		return s
	}
	var out []string
	for _, line := range lines {
		t := tidy(speechHesitation.ReplaceAllString(strings.TrimSpace(line), "$1"))
		if t != "" && !generic.MatchString(t) {
			out = append(out, "- "+t)
		}
	}
	if len(out) < 2 {
		return s
	}
	return strings.Join(out, "\n")
}
func versions(raw string, c Config) map[string]string {
	clean := tidy(raw)
	if clean == "" {
		clean = raw
	}
	return map[string]string{"raw": raw, "clean": clean, "compact": localOutline(extract(clean, false)), "short": localOutline(extract(clean, true))}
}

// Old history only stored selected versions. Do not lose genuine saved text.
func completeEntry(r *Entry) {
	if len(r.Texts) == 0 {
		return
	}
	base := ""
	for _, mode := range modes {
		if r.Texts[mode] != "" {
			base = r.Texts[mode]
			break
		}
	}
	if base == "" {
		return
	}
	computed := versions(base, defaults())
	for _, m := range modes {
		existing := r.Texts[m]
		if existing == "" || (r.Edition < 2 && m == "short" && generic.MatchString(existing) && existing != computed[m]) {
			if existing != "" {
				r.PreviousShort = existing
			}
			r.Texts[m] = computed[m]
			r.Rebuilt = append(r.Rebuilt, m)
		}
	}
	r.Edition = 2
}
