package main

// The game draws quest text as written, line by line: GU's description lines run 30 to 40 characters (a proportional
// font), at most 7 lines; titles up to about 30 characters, the client about 26. A line over 40 characters is broken
// at spaces into lines of at most 36.

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const descWidth, descMax = 36, 40

// each line of s longer than descMax broken at spaces into lines of at most width (shorter lines are kept)
func wrapText(s string, width int) string {
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		line = strings.TrimRight(line, " ")
		if utf8.RuneCountInString(line) <= descMax {
			out = append(out, line)
			continue
		}
		for utf8.RuneCountInString(line) > width {
			r := []rune(line)
			cut := -1
			for i := width; i > width/2; i-- {
				if r[i] == ' ' {
					cut = i
					break
				}
			}
			if cut < 0 {
				cut = width
				out = append(out, string(r[:cut]))
				line = string(r[cut:])
				continue
			}
			out = append(out, string(r[:cut]))
			line = strings.TrimLeft(string(r[cut:]), " ")
		}
		out = append(out, line)
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return strings.Join(out, "\n")
}

func textWarnings(s *Spec) []string {
	var w []string
	if n := utf8.RuneCountInString(s.Title); n > 30 {
		w = append(w, fmt.Sprintf("the title is %d characters: the game's are at most about 30", n))
	}
	if n := utf8.RuneCountInString(s.Client); n > 26 {
		w = append(w, fmt.Sprintf("the client is %d characters: the game's are at most about 26", n))
	}
	if n := len(strings.Split(s.Description, "\n")); n > 7 {
		w = append(w, fmt.Sprintf("the description has %d lines: the game shows 7", n))
	}
	return w
}
