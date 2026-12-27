package board

// Layers stacks the boards so that every board sits below the ones that led to it.
// When the links run in a circle, it returns the id of a board on that circle.
func (m *Mission) Layers() (layers [][]*Board, loop string) {
	order, depth := m.walk()
	for _, b := range m.Boards {
		if _, reached := depth[b.ID]; !reached {
			return nil, b.ID
		}
	}
	m.sink(order, depth)
	for _, b := range m.Boards {
		for len(layers) <= depth[b.ID] {
			layers = append(layers, nil)
		}
		layers[depth[b.ID]] = append(layers[depth[b.ID]], b)
	}
	return layers, ""
}

// walk visits each board after all the boards that led to it, and gives each one its depth.
// A board on a circle is never visited, so it gets no depth.
func (m *Mission) walk() (order []*Board, depth map[string]int) {
	waiting, below := map[string]int{}, map[string]int{}
	for _, b := range m.Boards {
		for _, l := range b.LeadsTo {
			waiting[l.Board]++
		}
	}
	var queue []*Board
	for _, b := range m.Boards {
		if waiting[b.ID] == 0 {
			queue = append(queue, b)
		}
	}
	depth = map[string]int{}
	for ; len(queue) > 0; queue = queue[1:] {
		b := queue[0]
		order = append(order, b)
		depth[b.ID] = below[b.ID]
		for _, l := range b.LeadsTo {
			below[l.Board] = max(below[l.Board], depth[b.ID]+1)
			waiting[l.Board]--
			if waiting[l.Board] == 0 {
				queue = append(queue, m.Board(l.Board))
			}
		}
	}
	return order, depth
}

// sink drops each board as low as the boards after it allow, so an arrow does not run past a whole row.
func (m *Mission) sink(order []*Board, depth map[string]int) {
	for i := len(order) - 1; i >= 0; i-- {
		b := order[i]
		if len(b.LeadsTo) == 0 {
			continue
		}
		lowest := depth[b.LeadsTo[0].Board]
		for _, l := range b.LeadsTo {
			lowest = min(lowest, depth[l.Board])
		}
		depth[b.ID] = lowest - 1
	}
}
