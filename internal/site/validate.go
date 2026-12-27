package site

import (
	"errors"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/behaviorengineering/pipeline-sketchbook/internal/errs"
)

var (
	// What a browser does not show, so a breadcrumb inside it does not count.
	unseen = regexp.MustCompile(`(?is)<!--.*?(?:-->|$)|<(script|style|template|title)\b.*?</(?:script|style|template|title)>`)
	links  = regexp.MustCompile(`<a [^>]*href="([^"]+)"`)
)

// drawAll draws every file, and returns the problem with each page at once.
func drawAll(files map[string]file) (map[string][]byte, error) {
	drawn := make(map[string][]byte, len(files))
	var problems []error
	for _, name := range slices.Sorted(maps.Keys(files)) {
		data, err := files[name].draw()
		if err != nil {
			problems = append(problems, errs.Wrap(err, errs.CodeInvalid, "site.drawAll", "draw "+name))
			continue
		}
		drawn[name] = data
		if files[name].kind == htmlType && name != index {
			if missing := wayBack(name, string(data), files); missing != "" {
				problems = append(problems, errs.New(errs.CodeInvalid, "site.drawAll", name+" "+missing))
			}
		}
	}
	return drawn, errors.Join(problems...)
}

// wayBack says what is wrong with a page's way back to the front page, or nothing when it is sound.
// It reads the drawn page, because a benchmark table comes from the record and runs no rules of its own.
func wayBack(name, page string, files map[string]file) string {
	page = unseen.ReplaceAllString(page, "")
	above, _, _ := strings.Cut(page, "<h1")
	trail := nav(above, "way")
	if trail == "" {
		return "has no breadcrumb above its title"
	}
	steps := links.FindAllStringSubmatch(trail, -1)
	if len(steps) == 0 || steps[0][1] != index || !strings.Contains(trail, `aria-current="page"`) {
		return "has a breadcrumb that does not lead from the front page to the page itself"
	}
	near := nav(page, "near")
	if strings.Contains(name, ".board.") && !strings.Contains(near, `class="up"`) {
		return "has no list of the boards beside it"
	}
	for _, l := range links.FindAllStringSubmatch(trail+near, -1) {
		if _, ok := files[path.Clean(l[1])]; !ok {
			return "leads back to " + l[1] + ", which is not in the sketchbook"
		}
	}
	return ""
}

func nav(page, class string) string {
	_, rest, ok := strings.Cut(page, `<nav class="`+class+`"`)
	if !ok {
		return ""
	}
	list, _, _ := strings.Cut(rest, "</nav>")
	return list
}
