package crusaderkings3

import (
	"slices"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/report"
)

// The folders the coat of arms designer of Crusader Kings 3 reads its lists
// from. They are the folders of the pictures themselves: the .txt files beside
// the pictures say which of them the designer offers, and how. The game's own
// coats of arms do not read them; a picture with no entry is still drawn.
var (
	FolderDesignerPatterns = folders.Folder{Path: "gfx/coat_of_arms/patterns"}
	FolderDesignerEmblems  = folders.Folder{Path: "gfx/coat_of_arms/colored_emblems"}
)

// The most colours the designer offers for a pattern and for an emblem, which
// it takes when a file gives none, or more than that.
const (
	MaxPatternColors = 5
	MaxEmblemColors  = 3
)

// The fields of the designer's files.
const (
	keyColors   = "colors"
	keyVisible  = "visible"
	keyCategory = "category"
)

// DesignerPattern is how the coat of arms designer offers a pattern, keyed by
// the file name of its picture:
//
//	pattern_horizontal_split_01.dds = { colors = 2 }
//
// Patterns have no categories: the designer lists them all in one panel.
type DesignerPattern struct {
	database.Definition

	// Colors is how many colours the designer offers for the pattern, 0 to
	// MaxPatternColors.
	Colors int

	// Visible says the designer lists the pattern. An entry that is not
	// visible only gives the number of colours of a pattern a coat of arms
	// can still use.
	Visible bool
}

// DesignerEmblem is how the coat of arms designer offers a colored emblem,
// keyed by the file name of its picture:
//
//	ce_lis.dds = { colors = 1 category = abstract }
type DesignerEmblem struct {
	database.Definition

	// Colors is how many colours the designer offers for the emblem, 0 to
	// MaxEmblemColors.
	Colors int

	// Visible says the designer lists the emblem.
	Visible bool

	// Category is the tab the designer lists the emblem under, such as
	// animals or crosses_and_knots. Any name will do: the categories are
	// whatever the visible emblems name, so a mod can add its own. The game
	// names it through the localization key COA_DESIGNER_CATEGORY_<category>.
	Category string
}

// Designer is what the coat of arms designer of a set of folders offers.
type Designer struct {
	// Sources are the names of the folders that could be read, in load order.
	Sources []string

	// Patterns and Emblems are in the order the designer lists them, which
	// is the order of the files.
	Patterns database.Table[DesignerPattern]
	Emblems  database.Table[DesignerEmblem]

	// Diagnostics are the problems found in the files.
	Diagnostics report.Diagnostics
}

// LoadDesigner reads the lists of the coat of arms designer of a set of
// folders. A later folder's entry for a picture replaces an earlier one's.
//
// Loading never fails. Everything worth knowing about the files is in
// Diagnostics.
func LoadDesigner(set *folders.Set) *Designer {
	collector := &report.Collector{}
	designer := &Designer{Sources: set.Names()}

	designer.Patterns = database.Decode(database.Collect(set, FolderDesignerPatterns, "designer pattern", collector), collector,
		func(r *database.Reader, _ *database.Definition) *DesignerPattern {
			return &DesignerPattern{
				Colors:  designerColors(r, MaxPatternColors),
				Visible: r.FlagOr(keyVisible, true),
			}
		})

	designer.Emblems = database.Decode(database.Collect(set, FolderDesignerEmblems, "designer emblem", collector), collector,
		func(r *database.Reader, _ *database.Definition) *DesignerEmblem {
			emblem := &DesignerEmblem{
				Colors:   designerColors(r, MaxEmblemColors),
				Visible:  r.FlagOr(keyVisible, true),
				Category: r.Text(keyCategory),
			}

			if emblem.Visible && emblem.Category == "" {
				r.Missing(keyCategory, "the designer lists it under no category")
			}

			return emblem
		})

	designer.Diagnostics = collector.Diagnostics

	return designer
}

// designerColors reads how many colours the designer offers, which the game
// takes as the most there can be when it is left out or out of range.
func designerColors(r *database.Reader, most int) int {
	colors := r.Number(keyColors)
	if !colors.Set {
		return most
	}

	if colors.Value < 0 || colors.Value > float64(most) || colors.Value != float64(int(colors.Value)) {
		index, _ := r.Last(keyColors)
		r.Warn(index, r.Fields()[index].Value, "%s should be a whole number from 0 to %d, found %v; taken as %d",
			keyColors, most, colors.Value, most)

		return most
	}

	return int(colors.Value)
}

// EmblemCategories are the categories the designer lists its emblems under:
// every one a visible emblem names, once each, sorted by name as the designer
// sorts its tabs.
func (d *Designer) EmblemCategories() []string {
	var categories []string

	for _, emblem := range d.Emblems.All() {
		if emblem.Visible && emblem.Category != "" && !slices.Contains(categories, emblem.Category) {
			categories = append(categories, emblem.Category)
		}
	}

	slices.Sort(categories)

	return categories
}
