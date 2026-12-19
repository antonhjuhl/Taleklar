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
	for _, v := range []string{"ikke", "aldrig", "ingen", "not", "never"} {
		if strings.Contains(out, " "+v+" ") != strings.Contains(in, " "+v+" ") {
			return false
		}
	}
	if language == "da" {
		for _, v := range []string{"the", "with", "will", "should", "before", "after", "from", "and", "are", "must", "please", "meeting", "send the", "you", "mette", "jens", "nøglen", "nøgle", "taske"} {
			if strings.Contains(out, " "+v+" ") && !strings.Contains(in, " "+v+" ") {
				return false
			}
		}
	}
	total, common := 0, 0
	for _, w := range strings.Fields(out) {
		if len(w) > 2 {
			total++
			if strings.Contains(in, " "+w+" ") {
				common++
			}
		}
	}
	return total == 0 || common*3 >= total
}
