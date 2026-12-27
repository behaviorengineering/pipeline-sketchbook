package site

import (
	"slices"
	"strings"

	"github.com/behaviorengineering/pipeline-sketchbook/internal/board"
)

// step is one place a reader can go back to.
type step struct{ Name, Href string }

// trail is the way down from the front page. Here is the page itself, so it has no link.
type trail struct {
	Steps []step
	Here  string
}

// near is the list beside a board: its siblings, and the way up out of them.
type near struct {
	Up     step
	Boards []*board.Board
}

func boardPage(m *board.Mission, id string) string { return m.ID + ".board." + id + ".html" }

// wayTo leads from the front page to a page of the mission, through the boards it sits inside.
// The from path is the file the links are on, because a table sits in folders of its own.
func wayTo(m *board.Mission, inside *board.Board, here, from string) trail {
	var boards []*board.Board
	for b := inside; b != nil && !slices.Contains(boards, b); b = m.Board(b.Parent) {
		boards = append(boards, b)
	}
	slices.Reverse(boards)
	base := strings.Repeat("../", strings.Count(from, "/"))
	t := trail{Steps: []step{{"All missions", base + index}, {m.Title, base + m.ID + ".html"}}, Here: here}
	for _, b := range boards {
		t.Steps = append(t.Steps, step{b.Title, base + boardPage(m, b.ID)})
	}
	return t
}

func nearTo(m *board.Mission, b *board.Board) near {
	n := near{Up: step{"the map of all boards", m.ID + ".html"}, Boards: m.Children(b.Parent)}
	if p := m.Board(b.Parent); p != nil {
		n.Up = step{p.Title, boardPage(m, p.ID)}
	}
	return n
}
