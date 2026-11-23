package tablist_test

import (
	"testing"

	"github.com/cardok/golib/text/color"
	"github.com/cardok/golib/text/tablist"

	"github.com/stretchr/testify/assert"
)

func TestTableColor(t *testing.T) {
	tablist.GroupColor = color.FgRed
	// Create a table with some columns.
	lf := tablist.NewFormater(
		tablist.NewColRight(0, "column 0"),
	)
	lf.AddGroup(0, "group")

	assert.Equal(t, 1, lf.Count(), "Count")
	groupColor := color.FgRed + "group" + color.Reset
	output := `┌column ┐
├` + groupColor + `──┤
└───────┘`
	assert.Equal(t, output, lf.Sprint(), "Count")
}
