package site

import (
	"bytes"
	"slices"

	"github.com/behaviorengineering/pipeline-sketchbook/internal/board"
	"github.com/behaviorengineering/pipeline-sketchbook/internal/errs"
)

// lock stops a page from running a script or loading anything from elsewhere.
const lock = `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; img-src data:">`

// beside keeps the list of siblings next to the answer, and gives the table the full width below it.
const beside = `:root{--soft:#4a5463;--line:#d5dae2}.topline{margin-bottom:20px}.near{position:static;float:right;width:250px;max-height:260px;margin:0 0 16px 28px}.scroll,table{clear:right}@media(max-width:700px){.near{float:none;width:auto;margin:0 0 16px}}`

// style is the page's own style and the style of the way back, which benchmark tables share.
func style() ([]byte, error) {
	page, err := assets.ReadFile("assets/style.css")
	if err != nil {
		return nil, errs.Wrap(err, errs.CodeInternal, "site.style", "read the style")
	}
	way, err := assets.ReadFile("assets/way.css")
	if err != nil {
		return nil, errs.Wrap(err, errs.CodeInternal, "site.style", "read the style of the way back")
	}
	return slices.Concat(page, way), nil
}

// board is the benchmark table itself when the board names one, and a plain table of its own when it does not.
func (s *Site) board(m *board.Mission, b *board.Board, record string) file {
	v := viewBoard(m, b)
	if b.Table == "" {
		return s.page("board.html", v)
	}
	top, answer, files := s.page("tabletop", v), s.page("answer", v), s.page("tablefiles", v)
	return file{kind: htmlType, draw: func() ([]byte, error) {
		page, err := readEvidence(record, b.Table)
		if err != nil {
			return nil, err
		}
		after := answer.draw
		if bytes.Contains(page, []byte(`id="answer"`)) {
			after = nil // The page opens with its own answer, and two would compete.
		}
		way, err := assets.ReadFile("assets/way.css")
		if err != nil {
			return nil, errs.Wrap(err, errs.CodeInternal, "site.board", "read the style of the way back")
		}
		style := func() ([]byte, error) {
			return slices.Concat([]byte(lock+"<style>"), way, []byte(beside+"</style>")), nil
		}
		return fill(b.Table, page, []slot{
			{tag: "<head>", after: style},
			{tag: "<h1", before: top.draw},
			{tag: "</h1>", after: after},
			{tag: "</main>", before: files.draw},
		})
	}}
}

// slot is a tag of a benchmark page, and what goes on either side of it.
type slot struct {
	tag           string
	before, after func() ([]byte, error)
}

// fill adds to a page around each tag, in order. The first is the head, and no script may come before its lock.
func fill(name string, page []byte, slots []slot) ([]byte, error) {
	var out bytes.Buffer
	for i, s := range slots {
		head, rest, ok := bytes.Cut(page, []byte(s.tag))
		if !ok || i == 0 && bytes.Contains(bytes.ToLower(head), []byte("<script")) {
			return nil, errs.New(errs.CodeInvalid, "site.fill", name+" needs a <head> before any script, then an <h1> inside a <main>")
		}
		_, _ = out.Write(head)
		for _, part := range []func() ([]byte, error){s.before, func() ([]byte, error) { return []byte(s.tag), nil }, s.after} {
			if part == nil {
				continue
			}
			text, err := part()
			if err != nil {
				return nil, err
			}
			_, _ = out.Write(text)
		}
		page = rest
	}
	_, _ = out.Write(page)
	return out.Bytes(), nil
}
