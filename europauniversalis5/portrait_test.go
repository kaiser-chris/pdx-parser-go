package europauniversalis5

import (
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/genes"
	"github.com/kaiser-chris/pdx-parser-go/internal/gametest"
	"github.com/kaiser-chris/pdx-parser-go/portrait"
)

// Europa Universalis 5 keeps its assembly in its main_menu layer, gives a boy
// a body of his own, attaches the head at the base of the neck, and colours
// it from sRGB palettes.
func TestLoadAssembly(t *testing.T) {
	assembly, diagnostics := LoadAssembly(folders.Open([]folders.Source{{Name: "Europa Universalis 5", Path: "testdata/game"}}))

	for _, diagnostic := range diagnostics {
		t.Errorf("unexpected diagnostic: %s", diagnostic)
	}

	if boy, ok := assembly.For("boy"); !ok || boy.Torso != "boy_body_entity" {
		t.Errorf("a boy is drawn with %+v", boy)
	}

	if infant, ok := assembly.For("infant"); !ok || infant.Head != "infant_head_base_entity" {
		t.Errorf("an infant is drawn with %+v", infant)
	}

	head, ok := assembly.Attachment("head", assembly.RootEntity())
	if !ok || len(head.Joints) != 1 || head.Joints[0].Parent != "bn_neck_base" {
		t.Errorf("the head is attached by %+v", head)
	}

	if !assembly.SRGBColorPalettes || assembly.Properties != portrait.DefaultProperties {
		t.Errorf("palettes %+v, sRGB %v", assembly.Properties, assembly.SRGBColorPalettes)
	}
}

// shippedPortraitProblems are what the packages report about Europa
// Universalis 5's portrait files that is no gap in them.
var shippedPortraitProblems = []gametest.Known{
	// Some characters of the persistent DNA give their eyes, eyelashes and
	// hair a strength beyond a byte, such as eyes = { "all_eyes" 65535 ... }.
	// What the game makes of it is not known; it is read as 255 and reported.
	{File: "custom_characters.txt", Fragment: "should be a whole number from 0 to 255"},

	// The decal atlases of the morph genes, which package genes does not
	// read yet.
	{File: "01_genes_morph.txt", Fragment: "decal_atlases is no kind of gene this package reads"},
}

// TestLoadInstalledPortraits reads everything a portrait of a real Europa
// Universalis 5 is made of, which loads without a warning or a field the
// packages do not read, but for what is known of its files, and puts a
// portrait together.
func TestLoadInstalledPortraits(t *testing.T) {
	sources := gametest.Sources(t, gametest.EuropaUniversalis5)
	set := folders.Open(sources)

	assembly, diagnostics := LoadAssembly(set)

	for _, group := range AssemblyGroups {
		if entities, ok := assembly.For(group); !ok || entities.Head == "" || entities.Torso == "" {
			t.Errorf("%s is drawn with %+v", group, entities)
		}
	}

	if head, ok := assembly.Attachment("head", assembly.RootEntity()); !ok || len(head.Joints) == 0 || !assembly.SRGBColorPalettes {
		t.Errorf("the head is attached to the %s by %+v, sRGB %v", assembly.Root, head, assembly.SRGBColorPalettes)
	}

	_, more := portrait.LoadEnvironments(set)
	diagnostics = append(diagnostics, more...)
	_, more = portrait.LoadCameras(set)
	diagnostics = append(diagnostics, more...)
	_, more = portrait.LoadSettings(set)
	diagnostics = append(diagnostics, more...)

	loaded := genes.Load(set)
	diagnostics = append(diagnostics, loaded.Diagnostics...)
	dna, more := genes.LoadDNA(set)
	diagnostics = append(diagnostics, more...)
	_, more = genes.LoadAccessories(set)
	diagnostics = append(diagnostics, more...)
	animations, more := genes.LoadAnimations(set)
	diagnostics = append(diagnostics, more...)
	_, more = genes.LoadModifiers(set)
	diagnostics = append(diagnostics, more...)
	_, more = genes.LoadEthnicities(set)
	diagnostics = append(diagnostics, more...)

	gametest.CheckClean(t, len(sources) == 1, diagnostics, shippedPortraitProblems)

	// The characters are in common/persistent_dna, with the tags of those
	// they are for.
	tagged := 0

	for _, character := range dna.All() {
		if len(character.Tags) > 0 {
			tagged++
		}
	}

	if dna.Len() == 0 || tagged == 0 {
		t.Errorf("%d DNA, %d of them tagged", dna.Len(), tagged)
	}

	// The sets dress the portrait beside the default, with the expressions
	// of their moods.
	dressed := 0

	for _, set := range animations.All() {
		for _, sex := range genes.Sexes {
			dressed += len(set.For(sex).Modifiers)
		}
	}

	if dressed == 0 {
		t.Error("no animation set dresses its portrait beside the default")
	}
}
