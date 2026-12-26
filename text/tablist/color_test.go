package tablist_test

import (
	"testing"

	"github.com/cardok/golib/text/color"
	"github.com/cardok/golib/text/tablist"

	"go-simpler.org/assert"
	. "go-simpler.org/assert/EF"
)

func TestTableColor(t *testing.T) {
	tablist.GroupColor = color.FgRed
	// Create a table with some columns.
	lf := tablist.NewFormater(
		tablist.NewColRight(0, "column 0"),
	)
	lf.AddGroup(0, "group")

	assert.Equal[E](t, lf.Count(), 1, "Count")
	groupColor := color.FgRed + "group" + color.Reset
	output := `┌column ┐
├` + groupColor + `──┤
└───────┘`
	assert.Equal[E](t, lf.Sprint(), output, "Count")
}
