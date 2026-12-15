package crusaderkings3

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/internal/gametest"
	"github.com/kaiser-chris/pdx-parser-go/report"
)

func writeFile(t *testing.T, path, contents string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestLoadDesigner reads the patterns and the emblems the designer offers,
// with the defaults the game takes, and lets a mod move an emblem to a
// category of its own.
func TestLoadDesigner(t *testing.T) {
	game, mod := t.TempDir(), t.TempDir()

	writeFile(t, filepath.Join(game, "gfx", "coat_of_arms", "patterns", "50_patterns.txt"), `
pattern__solid_designer.dds = { colors = 1 }
pattern_solid.dds = { colors = 1 visible = no }
pattern_plain.dds = { }
`)
	writeFile(t, filepath.Join(game, "gfx", "coat_of_arms", "colored_emblems", "50_emblems.txt"), `
ce_lion.dds = { colors = 2 category = animals }
ce_lis.dds = { colors = 1 category = abstract }
ce_hidden.dds = { colors = 2 visible = no }
ce_eagle.dds = { category = animals }
`)
	writeFile(t, filepath.Join(mod, "gfx", "coat_of_arms", "colored_emblems", "60_mod.txt"), `
ce_lis.dds = { colors = 1 category = royal_symbols }
`)

	designer := LoadDesigner(folders.Open([]folders.Source{{Name: "game", Path: game}, {Name: "mod", Path: mod}}))

	for _, diagnostic := range designer.Diagnostics.Filter(report.SeverityWarning) {
		t.Errorf("unexpected diagnostic: %s", diagnostic)
	}

	if got, want := strings.Join(designer.Patterns.Keys(), " "), "pattern__solid_designer.dds pattern_solid.dds pattern_plain.dds"; got != want {
		t.Errorf("patterns = %s, want %s, in the order of the file", got, want)
	}

	if plain, _ := designer.Patterns.Get("pattern_plain.dds"); plain.Colors != MaxPatternColors || !plain.Visible {
		t.Errorf("pattern_plain.dds = %+v, want every colour and listed", plain)
	}

	if solid, _ := designer.Patterns.Get("pattern_solid.dds"); solid.Colors != 1 || solid.Visible {
		t.Errorf("pattern_solid.dds = %+v, want one colour and not listed", solid)
	}

	if eagle, _ := designer.Emblems.Get("ce_eagle.dds"); eagle.Colors != MaxEmblemColors || eagle.Category != "animals" {
		t.Errorf("ce_eagle.dds = %+v, want every colour, among the animals", eagle)
	}

	if lis, _ := designer.Emblems.Get("ce_lis.dds"); lis.Category != "royal_symbols" {
		t.Errorf("ce_lis.dds = %+v, want the mod's category", lis)
	}

	// The hidden emblem names no category, and the one the mod moved its
	// emblem out of has none left.
	if got, want := strings.Join(designer.EmblemCategories(), " "), "animals royal_symbols"; got != want {
		t.Errorf("categories = %s, want %s", got, want)
	}
}

// TestLoadDesignerReportsWhatTheGameReports warns of a visible emblem with no
// category and of a number of colours out of range, which the game takes as
// the most there can be.
func TestLoadDesignerReportsWhatTheGameReports(t *testing.T) {
	game := t.TempDir()

	writeFile(t, filepath.Join(game, "gfx", "coat_of_arms", "colored_emblems", "50_emblems.txt"), `
ce_lost.dds = { colors = 1 }
ce_bright.dds = { colors = 7 category = abstract }
`)

	designer := LoadDesigner(folders.Open([]folders.Source{{Name: "game", Path: game}}))

	warnings := designer.Diagnostics.Filter(report.SeverityWarning)
	if len(warnings) != 2 {
		t.Fatalf("warnings = %v, want two", warnings)
	}

	if !strings.Contains(warnings[0].Message, "has no category") || !strings.Contains(warnings[1].Message, "taken as 3") {
		t.Errorf("warnings = %v, want the missing category and the colours out of range", warnings)
	}

	if bright, _ := designer.Emblems.Get("ce_bright.dds"); bright.Colors != MaxEmblemColors {
		t.Errorf("ce_bright.dds colours = %d, want %d", bright.Colors, MaxEmblemColors)
	}
}

// TestLoadInstalledDesigner reads the designer's lists of a real Crusader
// Kings 3, named by PDX_CK3_DIR, which must load without a warning.
func TestLoadInstalledDesigner(t *testing.T) {
	game := gametest.Sources(t, gametest.CrusaderKings3)[0].Path

	designer := LoadDesigner(folders.Open([]folders.Source{{Name: "Crusader Kings 3", Path: game}}))

	t.Logf("patterns %d, emblems %d, categories %v",
		designer.Patterns.Len(), designer.Emblems.Len(), designer.EmblemCategories())

	if designer.Patterns.Len() == 0 || len(designer.EmblemCategories()) == 0 {
		t.Error("read no patterns or no categories, want those the game ships")
	}

	for _, diagnostic := range designer.Diagnostics.Filter(report.SeverityWarning) {
		t.Errorf("vanilla should load cleanly: %s", diagnostic)
	}
}
