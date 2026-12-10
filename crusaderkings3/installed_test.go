package crusaderkings3

import (
	"os"
	"strings"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/report"
)

// TestLoadInstalledCoatsOfArms loads the coats of arms of a real Crusader
// Kings 3, named by PDX_CK3_DIR, the game folder that holds common/. Vanilla
// must load without a warning the loader is to blame for, and every alias
// must lead somewhere.
func TestLoadInstalledCoatsOfArms(t *testing.T) {
	game := os.Getenv("PDX_CK3_DIR")
	if game == "" {
		t.Skip("set PDX_CK3_DIR to the game folder of Crusader Kings 3 to run this test")
	}

	coats := LoadCoatsOfArms(folders.Open([]folders.Source{{Name: "Crusader Kings 3", Path: game}}))

	aliases, deep := 0, 0

	for key, arms := range coats.CoatOfArms.All() {
		if arms.AliasOf != "" {
			aliases++

			if !arms.Pattern.Set() && len(arms.Layers) == 0 {
				t.Errorf("%s: the alias of %s draws nothing", key, arms.AliasOf)
			}
		}

		for _, layer := range arms.Layers {
			if sub, ok := layer.(*SubCoatOfArms); ok && !coats.CoatOfArms.Has(sub.Parent) {
				t.Errorf("%s: sub coat of arms %s is not defined", key, sub.Parent)
			}

			for _, placement := range layer.Placements() {
				if placement.Depth != 0 {
					deep++
				}
			}
		}
	}

	t.Logf("coats of arms %d, aliases %d, placements with a depth %d, templates %d",
		coats.CoatOfArms.Len(), aliases, deep, coats.Templates.Len())

	if aliases == 0 || deep == 0 {
		t.Errorf("read %d aliases and %d placements with a depth, want the hundreds the game ships", aliases, deep)
	}

	for _, diagnostic := range coats.Diagnostics.Filter(report.SeverityWarning) {
		// The game's own typos, such as a scale written 0.6600s00, which the
		// game reads past and so does this.
		if strings.Contains(diagnostic.Message, "should be a pair of numbers") {
			continue
		}

		t.Errorf("vanilla should load cleanly: %s", diagnostic)
	}
}
