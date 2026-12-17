package character

import (
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/genes"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// lookGroups are groups of portrait modifiers as the games write them: clothes
// with a fallback, a group the game always applies at a weight no condition
// changes, a group of conditional modifiers, and one only animations use.
func lookGroups(t *testing.T) database.Table[genes.ModifierGroup] {
	t.Helper()

	collector := &report.Collector{}
	table := genes.ReadModifiers(script.Parse(`
clothes = {
	usage = game
	fallback = default_clothes
	priority = 1
	default_clothes = { dna_modifiers = { accessory = { mode = add gene = outfits template = peasant_outfits value = 0.5 } } weight = { base = 1 } }
	coat = { dna_modifiers = { accessory = { mode = add gene = coats template = european_coats value = 1 } } weight = { base = 0 modifier = { add = 10 is_ruler = yes } } }
}
special_shrink_body = {
	usage = game
	shrink_body = { dna_modifiers = { morph = { mode = add gene = gene_shrink_body template = shrink_all value = 1 } } weight = { base = 10 } }
}
headgear = {
	usage = game
	priority = 3
	top_hat = { dna_modifiers = { accessory = { mode = add gene = headgear template = top_hats value = 1 } } weight = { base = 0 modifier = { add = 10 is_ruler = yes } } }
}
animations_props = {
	usage = none
	saber = { dna_modifiers = { accessory = { mode = add gene = props template = sabers value = 1 } } }
}
`), folders.File{Relative: "gfx/portraits/portrait_modifiers/test.txt", Path: "test.txt", Source: "test"}, collector)

	for _, diagnostic := range collector.Diagnostics {
		t.Errorf("unexpected: %s", diagnostic)
	}

	return table
}

// names are the names of modifiers.
func names(modifiers []*genes.PortraitModifier) []string {
	var found []string
	for _, modifier := range modifiers {
		found = append(found, modifier.Name)
	}

	return found
}

// Until dressing is turned on the portrait is not dressed, whatever is
// picked; once it is, every group the game picks from on its own dresses it
// in the look picked, or the modifier it always applies, in the order of
// their priorities. A group nothing is picked of draws nothing, even one
// with a fallback, which is drawn only where it is picked.
func TestLooksDressInThePicked(t *testing.T) {
	l := Looks{Groups: GroupsOf(lookGroups(t))}

	l.Pick("headgear", "top_hat")

	if l.Dressed || len(l.Modifiers()) != 0 {
		t.Fatalf("looks not turned on give %v", names(l.Modifiers()))
	}

	l.Dressed = true

	if got := names(l.Modifiers()); len(got) != 2 || got[0] != "shrink_body" || got[1] != "top_hat" {
		t.Errorf("with a hat = %v, want the body shrunk and the hat, by priority, and no fallback clothes", got)
	}

	l.Pick("clothes", "coat")
	l.Pick("special_shrink_body", "")
	l.Pick("headgear", "")

	if got := names(l.Modifiers()); len(got) != 1 || got[0] != "coat" {
		t.Errorf("with a coat and nothing else = %v, want the coat alone", got)
	}

	l.Pick("clothes", "")

	if got := names(l.Modifiers()); len(got) != 0 {
		t.Errorf("with no clothes picked = %v, want nothing", got)
	}

	l.Pick("clothes", "default_clothes")

	if got := names(l.Modifiers()); len(got) != 1 || got[0] != "default_clothes" {
		t.Errorf("with the fallback picked = %v, want the fallback", got)
	}
}

// A strength picked within the range an element gives a gene takes the place
// of the range, for that element alone, and the element as the game reads it
// keeps its range.
func TestLooksPickAStrengthWithinARange(t *testing.T) {
	collector := &report.Collector{}
	table := genes.ReadModifiers(script.Parse(`
clothes = {
	usage = game
	coat = { dna_modifiers = { accessory = { mode = add gene = outfits template = coats range = { 0 1 } } } }
	cape = { dna_modifiers = { accessory = { mode = add gene = outfits template = capes range = { 0 1 } } } }
}
`), folders.File{Relative: "gfx/portraits/portrait_modifiers/test.txt", Path: "test.txt", Source: "test"}, collector)

	l := Looks{Groups: GroupsOf(table), Dressed: true}
	l.Pick("clothes", "coat")
	l.SetStrength("clothes", "coat", 0, 0.9)
	l.SetStrength("clothes", "cape", 0, 0.1)

	drawn := l.Modifiers()
	if len(drawn) != 1 || drawn[0].Genes[0].Value != database.Some(0.9) || drawn[0].Genes[0].Range.Set {
		t.Fatalf("the coat is drawn with %+v, want the strength 0.9 in the place of its range", drawn)
	}

	if clothes, _ := table.Get("clothes"); !clothes.Modifiers[0].Genes[0].Range.Set {
		t.Error("the coat as the game reads it lost its range")
	}

	// A range changed so as to leave the strength picked out draws its
	// middle again, as though none were picked.
	clothes, _ := table.Get("clothes")
	clothes.Modifiers[0].Genes[0].Range = database.Some(genes.Range{Min: 0, Max: 0.5})

	if _, ok := l.Strength("clothes", "coat", 0, clothes.Modifiers[0].Genes[0].Range.Value); ok {
		t.Error("a strength the range no longer covers is still picked")
	}

	if drawn := l.Modifiers(); !drawn[0].Genes[0].Range.Set {
		t.Errorf("with the range narrowed, the coat is drawn with %+v, want its range", drawn[0].Genes[0])
	}

	clothes.Modifiers[0].Genes[0].Range = database.Some(genes.Range{Min: 0, Max: 1})
	l.UnsetStrength("clothes", "coat", 0)

	if drawn := l.Modifiers(); !drawn[0].Genes[0].Range.Set {
		t.Errorf("unset, the coat is drawn with %+v, want its range again", drawn[0].Genes[0])
	}
}
