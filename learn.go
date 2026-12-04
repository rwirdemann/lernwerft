package main

import (
	"regexp"
	"strings"
)

var (
	answerHeading = regexp.MustCompile(`(?i)^##\s+(answer|antwort)\s*$`)
	topHeading    = regexp.MustCompile(`^#{1,2}\s`)
)

const answerPlaceholder = "*[Space] show answer*"

// hideAnswer replaces the body of the "## Answer" / "## Antwort" section with
// a placeholder. The section ends at the next H1/H2 heading or at EOF; H3 and
// deeper headings belong to the answer. Lines inside code fences are never
// treated as headings. Reports whether an answer section was found.
func hideAnswer(md string) (string, bool) {
	lines := strings.Split(md, "\n")
	out := make([]string, 0, len(lines))
	inFence, hiding, found := false, false, false
	for _, line := range lines {
		t := strings.TrimSpace(line)
		isFence := strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")
		if !inFence && !isFence {
			if hiding && topHeading.MatchString(t) {
				hiding = false
			}
			if !hiding && answerHeading.MatchString(t) {
				out = append(out, line, "", answerPlaceholder, "")
				hiding, found = true, true
				continue
			}
		}
		if isFence {
			inFence = !inFence
		}
		if !hiding {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n"), found
}
