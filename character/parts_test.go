package character

import (
	"slices"
	"strings"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/genes"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// The props of a variant are followed from its modifiers through the props
// gene to the accessories: one hung from a joint, one posed with the head,
// one the modifier names outright, and what cannot be found is reported.
func TestPropParts(t *testing.T) {
	file := folders.File{Relative: "test.txt", Path: "test.txt"}
	collector := &report.Collector{}

	all := genes.Read(script.Parse(`
accessory_genes = {
	props = {
		no_prop = { index = 0 male = { 1 = empty } }
		gene_saber = { index = 1 male = { 1 = prop_saber } }
		gene_hat = { index = 2 male = { 1 = prop_top_hat } }
	}
}`), file, collector)

	accessories := genes.ReadAccessories(script.Parse(`
prop_saber = { entity = { required_tags = "" node = "bn_l_prop" entity = "prop_saber_entity" } }
prop_top_hat = { entity = { required_tags = "" shared_pose_entity = head entity = "prop_top_hat_entity" } }
prop_pipe = { entity = { required_tags = "" node = "bn_h_mouth_r_lowerLip" entity = "prop_pipe_entity" } }
prop_apron = { entity = { required_tags = "" shared_pose_entity = torso entity = "prop_apron_entity" } }
`), file, collector)

	modifiers := genes.ReadModifiers(script.Parse(`
animations_props = {
	usage = none
	saber_attachment = { dna_modifiers = { accessory = { mode = add gene = props template = gene_saber value = 1 } } }
	hat_attachment = { dna_modifiers = { accessory = { mode = add gene = props template = gene_hat value = 1 } } }
	pipe_attachment = { dna_modifiers = { accessory = { mode = add gene = props template = no_prop accessory = prop_pipe } } }
	nothing_attachment = { dna_modifiers = { accessory = { mode = add gene = props template = no_prop value = 1 } } }
	apron_attachment = { dna_modifiers = { accessory = { mode = add gene = props template = no_prop accessory = prop_apron } } }
	broken_attachment = { dna_modifiers = { accessory = { mode = add gene = props template = gene_missing value = 1 } } }
}`), file, collector)

	for _, diagnostic := range collector.Diagnostics {
		t.Fatalf("the test's own files: %s", diagnostic)
	}

	choose := func(names ...string) []genes.ModifierChoice {
		var choices []genes.ModifierChoice
		for _, name := range names {
			choices = append(choices, genes.ModifierChoice{Group: "animations_props", Modifier: name})
		}

		return choices
	}

	played, diagnostics := PropParts(modifiers, all, accessories, choose("saber_attachment", "hat_attachment", "pipe_attachment", "nothing_attachment"), genes.Male)

	if !slices.Equal(played.Head, []string{"prop_top_hat_entity"}) {
		t.Errorf("posed with the head: %v, want the top hat", played.Head)
	}

	if want := []Prop{{Entity: "prop_saber_entity", Joint: "bn_l_prop"}, {Entity: "prop_pipe_entity", Joint: "bn_h_mouth_r_lowerLip"}}; !slices.Equal(played.Hung, want) {
		t.Errorf("hung: %v, want %v", played.Hung, want)
	}

	if len(diagnostics) != 0 {
		t.Errorf("diagnostics: %v", diagnostics)
	}

	// A prop posed with the torso, a missing template and a missing
	// modifier are each reported, and drawn without.
	played, diagnostics = PropParts(modifiers, all, accessories, choose("apron_attachment", "broken_attachment", "lost_attachment"), genes.Male)

	if len(played.Head) != 0 || len(played.Hung) != 0 || len(diagnostics) != 3 {
		t.Fatalf("played %+v, diagnostics %v; want nothing, and three reasons", played, diagnostics)
	}

	for index, fragment := range []string{"posed with the torso", "no template gene_missing", "no portrait modifier lost_attachment"} {
		if !strings.Contains(diagnostics[index].Message, fragment) {
			t.Errorf("diagnostic %q, want it to say %q", diagnostics[index].Message, fragment)
		}
	}

	// What is wrong with a modifier is placed at its group, where it is
	// written: the group of the test's file starts on its second line.
	for _, diagnostic := range diagnostics {
		if diagnostic.Line != 2 {
			t.Errorf("%s is placed on line %d, want the group's, 2", diagnostic, diagnostic.Line)
		}
	}
}

// The parts the accessory genes draw follow their tags, leave out the clothes
// a DNA gives, which the game dresses a character in itself, and draw those
// a portrait modifier adds.
func TestDrawnParts(t *testing.T) {
	file := folders.File{Relative: "test.txt", Path: "test.txt"}
	collector := &report.Collector{}

	all := genes.Read(script.Parse(`
accessory_genes = {
	hairstyles = {
		short = { index = 0 male = { 1 = male_hair } }
		bald = { index = 1 male = { 1 = empty } }
		lost = { index = 2 male = { 1 = no_such_hair } }
	}
}
special_genes = {
	accessory_genes = {
		headgear = {
			top_hat = { index = 0 male = { 1 = hat_top } }
		}
	}
}`), file, collector)

	accessories := genes.ReadAccessories(script.Parse(`
male_hair = {
	entity = { required_tags = "hair_covered" shared_pose_entity = head }
	entity = { required_tags = "" shared_pose_entity = head entity = "male_hair_entity" }
}
hat_top = { set_tags = "hair_covered" entity = { required_tags = "" shared_pose_entity = head entity = "top_hat_entity" } }
`), file, collector)

	modifiers := genes.ReadModifiers(script.Parse(`
hats = {
	usage = game
	hat = { dna_modifiers = { accessory = { mode = add gene = headgear template = top_hat value = 0.5 } } }
}`), file, collector)

	for _, diagnostic := range collector.Diagnostics {
		t.Fatalf("the test's own files: %s", diagnostic)
	}

	dna := func(hairstyle string) *genes.DNA {
		return &genes.DNA{Genes: []genes.GeneValue{
			{Gene: "hairstyles", Dominant: genes.Allele{Template: hairstyle}},
			{Gene: "headgear", Dominant: genes.Allele{Template: "top_hat"}},
		}}
	}

	drawn, diagnostics := DrawnParts(all, accessories, genes.Dressed{DNA: dna("short")}, genes.Male)
	if !slices.Equal(drawn.Head, []string{"male_hair_entity"}) || len(drawn.Tags) != 0 || len(diagnostics) != 0 {
		t.Errorf("undressed: %+v, %v; want the hair alone, the DNA's hat left out", drawn, diagnostics)
	}

	if drawn, _ := DrawnParts(all, accessories, genes.Dressed{DNA: dna("bald")}, genes.Male); len(drawn.Head) != 0 {
		t.Errorf("bald: %+v, want nothing drawn", drawn)
	}

	if _, diagnostics := DrawnParts(all, accessories, genes.Dressed{DNA: dna("lost")}, genes.Male); len(diagnostics) != 1 || !strings.Contains(diagnostics[0].Message, "no_such_hair") {
		t.Errorf("an accessory that is not there: %v, want it reported", diagnostics)
	}

	group, _ := modifiers.Get("hats")
	hat, _ := group.Modifier("hat")

	drawn, diagnostics = DrawnParts(all, accessories, all.ApplyModifiers(dna("short"), genes.Male, hat), genes.Male)
	if !slices.Equal(drawn.Head, []string{"top_hat_entity"}) || !slices.Equal(drawn.Tags, []string{"hair_covered"}) || len(diagnostics) != 0 {
		t.Errorf("dressed in a hat: %+v, %v; want the hat alone, the hair covered", drawn, diagnostics)
	}
}
