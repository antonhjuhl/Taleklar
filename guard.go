package main

import (
	"regexp"
	"slices"
	"strings"
)

var numbers = regexp.MustCompile(`\d+(?:[.,:]\d+)*`)

// Reject conspicuous changes. These checks cannot guarantee semantic accuracy.
func plausible(raw, result, mode, language string) bool {
	a, b := strings.ToLower(raw), strings.ToLower(result)
	if mode != "clean" {
		if generic.MatchString(b) {
			return false
		}
		resultWords := word.FindAllString(b, -1)
		for _, line := range sentences(a) {
			if generic.MatchString(line) {
				continue
			}
			if len(strings.Fields(line)) < 32 {
				for _, w := range listWords(line) {
					if !slices.Contains(resultWords, w) {
						return false
					}
				}
			}
			for _, v := range numbers.FindAllString(line, -1) {
				if !slices.Contains(numbers.FindAllString(b, -1), v) {
					return false
				}
			}
			for _, v := range timeWord.FindAllString(line, -1) {
				if !strings.Contains(b, strings.Trim(v, " .,?!")) {
					return false
				}
			}
		}
	}
	in, out := " "+strings.Join(word.FindAllString(a, -1), " ")+" ", " "+strings.Join(word.FindAllString(b, -1), " ")+" "
	inputNumbers := numbers.FindAllString(a, -1)
	for _, v := range numbers.FindAllString(b, -1) {
		if !slices.Contains(inputNumbers, v) {
			return false
		}
	}
	if mode == "clean" && strings.Join(numbers.FindAllString(a, -1), " ") != strings.Join(numbers.FindAllString(b, -1), " ") {
		return false
	}
	for _, v := range strings.Fields("mandag tirsdag onsdag torsdag fredag lørdag søndag morgen overmorgen går frokost aften tomorrow yesterday monday tuesday wednesday thursday friday saturday sunday tonight breakfast lunch dinner") {
		if strings.Contains(out, " "+v+" ") && !strings.Contains(in, " "+v+" ") {
			return false
		}
	}
	soft := multiple(raw) && !strings.Contains(a, "må ikke") && !strings.Contains(a, "skal ikke") && !strings.Contains(a, "vil ikke") && !strings.Contains(a, "send ikke") && !strings.Contains(a, "ikke sende") && (strings.Contains(a, "så det ikke") || strings.Contains(a, "så den ikke") || strings.Contains(a, "ikke kun"))
	if !soft && negative.MatchString(a) != negative.MatchString(b) {
		return false
	}
	for _, v := range []string{"ikke", "aldrig", "ingen", "not", "never", "without", "unless", "except"} {
		if v == "ikke" && soft && strings.Contains(in, " ikke ") {
			continue
		}
		if strings.Contains(out, " "+v+" ") != strings.Contains(in, " "+v+" ") {
			return false
		}
	}
	if language == "da" {
		for _, v := range []string{"the", "with", "will", "should", "before", "after", "from", "are", "must", "please", "meeting", "send the", "you", "mette", "jens", "nøglen", "nøgle", "taske"} {
			if strings.Contains(out, " "+v+" ") && !strings.Contains(in, " "+v+" ") {
				return false
			}
		}
	}
	total, common := 0, 0
	for _, w := range strings.Fields(out) {
		if len(w) > 2 {
			total++
			if strings.Contains(in, " "+w+" ") || (len([]rune(w)) >= 5 && strings.Contains(in, string([]rune(w)[:4]))) {
				common++
			}
		}
	}
	if mode == "short" {
		return common > 0 && common*2 >= total
	}
	return total == 0 || common*3 >= total
}

func removeEmptyBullets(out string) string {
	var keep []string
	for _, line := range strings.Split(out, "\n") {
		value := strings.TrimLeft(line, " -*•\t")
		if value != "" && !generic.MatchString(value) {
			keep = append(keep, line)
		}
	}
	return strings.TrimSpace(strings.Join(keep, "\n"))
}
