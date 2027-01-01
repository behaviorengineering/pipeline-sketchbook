package board

import (
	"fmt"
	"os"
	"regexp"
)

// benchmarkRows is what a benchmark table has to say when it compares two or more versions, and how its page says it.
var benchmarkRows = []struct {
	says string
	how  *regexp.Regexp
}{
	{"which version is the one to beat", regexp.MustCompile(`The one to beat`)},
	{"the model tested", regexp.MustCompile(`<th scope="row">Model tested`)},
	{"the passes over each piece", regexp.MustCompile(`<th scope="row">` + conditionPasses)},
	{"the price, or why there is none", regexp.MustCompile(`<th scope="row">[^<]*([Pp]rice|[Cc]ost)|No price is shown`)},
}

// benchmark checks that the table a board names says how each version was tested and what it cost.
func (c *checker) benchmark(b *Board, at func(string) string) {
	root, err := os.OpenRoot(c.record)
	if err != nil {
		c.need(false, at("the record cannot be opened: "+err.Error()))
		return
	}
	defer func() { _ = root.Close() }()
	page, err := root.ReadFile(b.Table)
	if err != nil {
		c.need(false, at("table cannot be read: "+b.Table))
		return
	}
	for _, row := range benchmarkRows {
		c.need(row.how.Match(page), at("its table does not say "+row.says+": make "+b.Table+" again"))
	}
}

// price checks that a board's own table gives a price for every version, or says why it has none.
func (c *checker) price(b *Board, at func(string) string) {
	priced := 0
	for _, e := range b.Experiments {
		if e.Price != "" {
			priced++
		}
	}
	switch {
	case len(b.Experiments) < 2:
	case b.NoPrice != "":
		c.need(b.Price == "" && priced == 0, at("gives a price and a reason for having none. Keep one"))
	case b.Price == "":
		c.need(false, at("gives no price: name what is priced in price and give each experiment its own, or say why there is none in no_price"))
	default:
		c.need(priced == len(b.Experiments), at(fmt.Sprintf("prices %d of its %d experiments", priced, len(b.Experiments))))
	}
}

// sameKind refuses a plain table on a board whose parent or sibling shows a benchmark table, so boards read together look alike.
func (c *checker) sameKind(b *Board, at func(string) string) {
	if b.Parent == "" || len(b.Experiments) < 2 {
		return
	}
	for _, o := range c.mission.Boards {
		if o.Table != "" && len(o.Experiments) > 0 && (o.ID == b.Parent || o.Parent == b.Parent) {
			c.need(false, at("shows a plain table, but "+o.ID+" beside it shows a benchmark table: make one for this board and name it in table"))
			return
		}
	}
}
