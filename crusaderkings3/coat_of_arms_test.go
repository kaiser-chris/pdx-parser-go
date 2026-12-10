package crusaderkings3

import (
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// readArms reads coats of arms from script, without any folder to read it
// from.
func readArms(input string) (database.Table[CoatOfArms], report.Diagnostics) {
	collector := &report.Collector{}

	arms, _ := ReadCoatOfArms(script.Parse(input),
		folders.File{Relative: "common/test.txt", Path: "test.txt", Source: "test"}, collector)

	return arms, collector.Diagnostics
}

func TestPlacementsHaveADepth(t *testing.T) {
	table, diagnostics := readArms(`
c_test = {
	colored_emblem = {
		texture = "ce_lion.dds"
		instance = { position = { 0.25 0.5 } depth = 3.5 }
		instance = { position = { 0.75 0.5 } }
	}
	colored_emblem = { texture = "ce_cross.dds" }
}
`)

	for _, diagnostic := range diagnostics.Filter(report.SeverityInfo) {
		t.Errorf("unexpected diagnostic: %s", diagnostic)
	}

	arms, _ := table.Get("c_test")

	placed := arms.Layers[0].(*ColoredEmblem).Instances
	if placed[0].Depth != 3.5 || placed[0].Position.X != 0.25 || placed[1].Depth != 0 {
		t.Errorf("instances = %+v, want the first at depth 3.5 and the second at none", placed)
	}

	// The default placement of a layer that gives none is at no depth.
	if got := arms.Layers[1].Placements(); len(got) != 1 || got[0].Depth != 0 || got[0].Scale.X != 1 {
		t.Errorf("placements = %+v, want the one default placement", got)
	}

	if arms.AliasOf != "" {
		t.Errorf("AliasOf = %q, want none for a coat of arms of its own", arms.AliasOf)
	}
}
