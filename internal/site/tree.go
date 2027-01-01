package site

import (
	"fmt"

	"github.com/behaviorengineering/pipeline-sketchbook/internal/board"
)

const (
	// A stack lists planned boards with nothing below them, one under another beside a shared line.
	stackIndent = 24
	stackHeight = 180
	stackGap    = 20
	corner      = 10 // How far an arrow's corner is rounded.
)

// span is the stretch of one row that a branch fills, in pixels.
type span struct{ left, right int }

// spot is where a card goes, and whether it sits in a stack.
type spot struct {
	x, y    int
	stacked bool
}

// branch is a board with everything below it, or a stack of planned boards.
type branch struct {
	top    string // The board, or the first of the stack, that the branch starts with.
	boards []*board.Board
	middle int
	rows   map[int]span
}

// tree lays out the map so that each board sits over the boards it led to, and no other branch comes between them.
type tree struct {
	mission *board.Mission
	row     map[string]int
	above   map[string]string
	spots   map[string]*spot
	middle  int // Where the tree starts, which the page puts in the middle of the window.
}

func newTree(m *board.Mission) *tree {
	t := &tree{mission: m, row: map[string]int{}, above: map[string]string{}, spots: map[string]*spot{}}
	layers, _ := m.Layers()
	for row, l := range layers {
		for _, b := range l {
			t.row[b.ID] = row
		}
	}
	for _, b := range m.Boards {
		for _, l := range b.LeadsTo {
			next := m.Board(l.Board)
			if t.above[next.ID] == "" || next.Parent == b.ID {
				t.above[next.ID] = b.ID
			}
		}
	}
	t.settle(t.side(""))
	return t
}

// settle moves the whole drawing so that its left edge is at zero.
func (t *tree) settle(all branch) {
	left := 0
	for _, s := range all.rows {
		left = min(left, s.left)
	}
	for _, s := range t.spots {
		s.x -= left
	}
	t.middle = all.middle - left
}

// size is the width and height that hold every card.
func (t *tree) size() (width, height int) {
	for _, s := range t.spots {
		tall := cardHeight
		if s.stacked {
			tall = stackHeight
		}
		width, height = max(width, s.x+cardWidth), max(height, s.y+tall)
	}
	return width, height
}

// side sets the branches below one board side by side, with more air wherever boards from two branches meet.
func (t *tree) side(id string) branch {
	all := branch{rows: map[int]span{}}
	var middles []int
	for _, next := range t.below(id) {
		shift, home := 0, t.row[next.top]
		for row, s := range next.rows {
			gap := gapBranch
			if row == home {
				gap = gapAcross
			}
			if placed, ok := all.rows[row]; ok {
				shift = max(shift, placed.right+gap-s.left)
			}
		}
		for _, b := range next.boards {
			t.spots[b.ID].x += shift
		}
		for row, s := range next.rows {
			s = span{s.left + shift, s.right + shift}
			if placed, ok := all.rows[row]; ok {
				s.left = min(s.left, placed.left)
			}
			all.rows[row] = s
		}
		all.boards = append(all.boards, next.boards...)
		middles = append(middles, next.middle+shift)
	}
	if len(middles) > 0 {
		all.middle = (middles[0] + middles[len(middles)-1]) / 2
	}
	return all
}

// below lists the branches under a board, with its waiting boards gathered into one stack at the end.
func (t *tree) below(id string) []branch {
	var out []branch
	var waiting []*board.Board
	for _, b := range t.mission.Boards {
		switch {
		case t.above[b.ID] != id:
		case id != "" && b.Status == board.StatusPlanned && len(b.LeadsTo) == 0:
			waiting = append(waiting, b)
		default:
			out = append(out, t.grow(b))
		}
	}
	switch {
	case len(waiting) == 1:
		out = append(out, t.grow(waiting[0]))
	case len(waiting) > 1:
		out = append(out, t.stack(waiting))
	}
	return out
}

// grow puts a board over the middle of what it led to.
func (t *tree) grow(b *board.Board) branch {
	all := t.side(b.ID)
	x, row := all.middle-cardWidth/2, t.row[b.ID]
	t.spots[b.ID] = &spot{x: x, y: row * (cardHeight + gapDown)}
	all.top, all.boards = b.ID, append(all.boards, b)
	all.rows[row] = span{x, x + cardWidth}
	return all
}

func (t *tree) stack(waiting []*board.Board) branch {
	all := branch{top: waiting[0].ID, boards: waiting, middle: stackIndent + cardWidth/2, rows: map[int]span{}}
	top := t.row[waiting[0].ID] * (cardHeight + gapDown)
	for i, b := range waiting {
		y := top + i*(stackHeight+stackGap)
		t.spots[b.ID] = &spot{x: stackIndent, y: y, stacked: true}
		for _, edge := range []int{y, y + stackHeight} {
			all.rows[edge/(cardHeight+gapDown)] = span{0, stackIndent + cardWidth}
		}
	}
	return all
}

// path draws the arrow between two boards in straight lines with rounded corners, so its head points the way its line runs.
// A stacked board is reached from the line down its stack's left side.
func (t *tree) path(from, to string) string {
	a, b := t.spots[from], t.spots[to]
	x, y, end := a.x+cardWidth/2, a.y+cardHeight, b.x+cardWidth/2
	turn := b.y - gapDown/2
	if b.stacked {
		end, turn = b.x-stackIndent/2-2, a.y+cardHeight+gapDown/2
	}
	way, round := 1, corner
	if end < x {
		way = -1
	}
	if reach := (end - x) * way; reach < 2*corner {
		round = reach / 2
	}
	line := fmt.Sprintf("M%d %dV%dQ%d %d %d %dH%dQ%d %d %d %d", x, y, turn-round, x, turn, x+way*round, turn, end-way*round, end, turn, end, turn+round)
	if b.stacked {
		return line + fmt.Sprintf("V%dH%d", b.y+stackHeight/2, b.x-3)
	}
	return line + fmt.Sprintf("V%d", b.y-3)
}
