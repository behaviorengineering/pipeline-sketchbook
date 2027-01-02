package board

import (
	"fmt"
	"html/template"
	"regexp"
	"strings"
)

// The writing rules that code can check, so nobody has to ask for them: a skim finds the ideas in bold,
// the voice is plain, and each thing is said once.
const (
	longestSentence = 28 // Words.
	longestBold     = 9  // Words.
	mostBold        = 4  // Phrases in one paragraph.
	shortText       = 10 // Words. A text this short needs no bold.
	sameShare       = 0.8
	fewestWords     = 4 // Two lines with fewer telling words than this are not compared.
)

var (
	boldWords = regexp.MustCompile(`\*\*(.+?)\*\*`)
	sentence  = regexp.MustCompile(`[^.?!]+(?:[.?!]+(?:\S[^.?!]*)?)*`)
	word      = regexp.MustCompile(`[a-z0-9']+`)
	filler    = regexp.MustCompile(`(?i)\b(leverage|robust|seamless(?:ly)?|streamline|holistic|delve|unlock|empower|landscape|crucially|importantly|ultimately|worth noting|at its core|in short)\b`)
	small     = regexp.MustCompile(`^(a|an|and|as|at|be|but|by|did|do|does|for|from|had|has|have|in|is|it|its|not|of|on|or|so|than|that|the|their|them|then|they|this|to|was|we|were|when|where|which|with)$`)
)

// told is one text on a board, and where it came from.
type told struct {
	field, text string
	lead        bool // A paragraph that a skim has to catch, so it needs bold.
}

type line struct {
	field, text string
	words       map[string]bool
}

// Wording says what is wrong with the words a mission's boards show. A sketchbook still draws with such a
// problem, because older boards were written before the rules. Only a check refuses it.
func (m *Mission) Wording() []string {
	var problems []string
	for _, b := range m.Boards {
		at := func(s string) { problems = append(problems, "board "+b.ID+": "+s) }
		var said []line
		for _, t := range m.told(b) {
			if t.lead {
				skims(t, at)
			}
			plain(t, at)
			said = once(t, said, at)
		}
	}
	return problems
}

// WhyRun is why a board was run: its own words, or else the findings on the arrows that lead to it.
// An arrow ends by asking the board's question, which the page asks itself, so its questions are left out.
func (m *Mission) WhyRun(b *Board) string {
	if b.Because != "" {
		return b.Because
	}
	var findings []string
	for _, from := range m.Boards {
		for _, l := range from.LeadsTo {
			if l.Board != b.ID {
				continue
			}
			for _, s := range sentence.FindAllString(l.Why, -1) {
				if s = strings.TrimSpace(s); s != "" && !strings.HasSuffix(Plain(s), "?") {
					findings = append(findings, s)
				}
			}
		}
	}
	return strings.Join(findings, " ")
}

// told lists the texts a reader meets on a board, in the order the page shows them.
func (m *Mission) told(b *Board) []told {
	out := []told{{"because", m.WhyRun(b), b.Because != ""}, {"title", b.Title, false}}
	if b.Question != b.Title {
		out = append(out, told{"question", b.Question, false})
	}
	out = append(out, told{"lesson", b.Lesson, true})
	for i, l := range b.Limits {
		out = append(out, told{fmt.Sprintf("limit %d", i+1), l, false})
	}
	return out
}

// Rich draws the words between ** marks in bold, and escapes everything else.
func Rich(text string) template.HTML {
	return template.HTML(boldWords.ReplaceAllString(template.HTMLEscapeString(text), "<b>$1</b>")) //nolint:gosec // The text is escaped first.
}

// Plain takes the ** marks out, for a place that is already loud, already quiet or cannot draw bold.
func Plain(text string) string { return boldWords.ReplaceAllString(text, "$1") }

func skims(t told, at func(string)) {
	spans := boldWords.FindAllStringSubmatch(t.text, -1)
	if len(spans) == 0 && len(strings.Fields(t.text)) > shortText || len(spans) > mostBold {
		at(fmt.Sprintf("%s has %d phrases in **bold**: mark the one to %d ideas a reader should catch in a skim", t.field, len(spans), mostBold))
	}
	for _, s := range spans {
		if len(strings.Fields(s[1])) > longestBold || strings.HasSuffix(s[1], ".") {
			at(t.field + " has a whole sentence in bold: mark only the idea")
		}
	}
}

func plain(t told, at func(string)) {
	if strings.Contains(t.text, "\u2014") {
		at(t.field + " has an em dash: use a comma, a colon or two sentences")
	}
	if f := filler.FindString(t.text); f != "" {
		at(fmt.Sprintf("%s says %q: use a plain word, or cut it", t.field, f))
	}
	for _, s := range sentences(t.text) {
		if n := len(strings.Fields(s)); n > longestSentence {
			at(fmt.Sprintf("%s has a sentence of %d words: keep each to %d or fewer", t.field, n, longestSentence))
		}
	}
}

// once looks for a sentence that says again what an earlier text on the board said.
func once(t told, said []line, at func(string)) []line {
	for _, s := range sentences(t.text) {
		now := line{field: t.field, text: s, words: map[string]bool{}}
		for _, w := range word.FindAllString(strings.ToLower(s), -1) {
			if !small.MatchString(w) {
				now.words[w] = true
			}
		}
		for _, before := range said {
			if same(now.words, before.words) {
				at(fmt.Sprintf("%s says again what %s says: %q", t.field, before.field, s))
			}
		}
		said = append(said, now)
	}
	return said
}

func same(a, b map[string]bool) bool {
	fewest := min(len(a), len(b))
	if fewest < fewestWords {
		return false
	}
	shared := 0
	for w := range a {
		if b[w] {
			shared++
		}
	}
	return float64(shared) >= sameShare*float64(fewest)
}

// sentences splits a text after each full stop, question mark or exclamation mark that ends a word.
func sentences(text string) []string {
	var out []string
	for _, s := range sentence.FindAllString(Plain(text), -1) {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}
