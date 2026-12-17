package character

import (
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/genes"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// characterGenes are genes as the games write them: a chin that is moved
// forward or back, wrinkles laid as a decal, a pale skin drawn with other
// textures and greying the hair, a hair colour, clothes a DNA gives that the
// game dresses a character in itself, as Europa Universalis 5 makes them, and
// the hair of Crusader Kings 3, a special gene a DNA may leave out.
func characterGenes(t *testing.T) *genes.Genes {
	t.Helper()

	collector := &report.Collector{}
	all := genes.Read(script.Parse(`
morph_genes = {
	gene_chin = {
		chin_forward = { index = 0 male = { setting = { attribute = "chin_forward" value = { min = 0 max = 1 } } } }
		chin_back = { index = 1 male = { setting = { attribute = "chin_back" value = { min = 0 max = 1 } } } }
	}
	gene_wrinkles = {
		wrinkles = {
			index = 0
			male = { decal = { body_part = head textures = { diffuse = "wrinkles.dds" } alpha_curve = { { 0.0 0.0 } { 1.0 1.0 } } } }
		}
	}
	gene_pale = {
		pale = {
			index = 0
			male = {
				texture_override = { weight = 100 diffuse = "pale.dds" }
				hair_hsv_shift_curve = { curve = { { 0.0 { 0.0 -0.5 0.0 } } { 1.0 { 0.0 -0.5 0.0 } } } }
			}
		}
	}
}
color_genes = {
	hair_color = { color = hair }
}
accessory_genes = {
	clothes = {
		shirt = { index = 0 male = { 1 = male_shirt } }
		coat = { index = 1 male = { 1 = male_coat } }
	}
}
special_genes = {
	accessory_genes = {
		clothes = {
			shirt = { index = 0 male = { 1 = male_shirt } }
		}
		hairstyles = {
			group = hair
			short = { index = 0 male = { 1 = male_hair } }
		}
	}
}`), folders.File{Relative: "common/genes/test.txt", Path: "test.txt"}, collector)

	for _, diagnostic := range collector.Diagnostics {
		t.Fatalf("the test's own genes: %s", diagnostic)
	}

	return all
}

// dnaOf is a DNA of genes by key, each at a template and a value.
func dnaOf(alleles map[string]genes.Allele) *genes.DNA {
	dna := &genes.DNA{Enabled: true}

	for key, allele := range alleles {
		dna.Genes = append(dna.Genes, genes.GeneValue{Gene: key, Dominant: allele, Recessive: allele})
	}

	return dna
}

// A character is set as its DNA has it, a gene it does not give neutral at
// its first template, and is the same DNA again, but for a special gene it
// leaves out, which stays out.
func TestCharacterFromDNA(t *testing.T) {
	all := characterGenes(t)
	c := New(all, genes.Male, dnaOf(map[string]genes.Allele{
		"gene_chin":  {Template: "chin_back", Value: 200},
		"hair_color": {Value: 10, Second: 240},
		"clothes":    {Template: "coat", Value: 255},
	}))

	if c.Age != DefaultAge || len(c.Morphs) != 3 || len(c.Colours) != 1 || len(c.Accessories) != 2 {
		t.Fatalf("a character of %d years with %d morphs, %d colours and %d accessories", c.Age, len(c.Morphs), len(c.Colours), len(c.Accessories))
	}

	dna := c.DNA()

	for key, want := range map[string]genes.Allele{
		"gene_chin":     {Template: "chin_back", Value: 200},
		"gene_wrinkles": {Template: "wrinkles", Value: NeutralValue},
		"hair_color":    {Value: 10, Second: 240},
		"clothes":       {Template: "coat", Value: 255},
	} {
		if got, ok := dna.Dominant(key); !ok || got != want {
			t.Errorf("%s = %+v, %v; want %+v", key, got, ok, want)
		}
	}

	if _, ok := dna.Dominant("hairstyles"); ok {
		t.Error("the hair the DNA leaves out is in the character's DNA")
	}

	for _, accessory := range c.Accessories {
		if hidden := accessory.Gene.Key == "clothes"; accessory.Hidden != hidden {
			t.Errorf("%s is hidden: %v", accessory.Gene.Key, accessory.Hidden)
		}

		if absent := accessory.Gene.Key == "hairstyles"; accessory.Absent != absent {
			t.Errorf("%s is absent: %v", accessory.Gene.Key, accessory.Absent)
		}
	}
}

// What is set otherwise than the basis counts as changed, by category, and a
// gene reset goes back to the basis.
func TestChangesAndResetGene(t *testing.T) {
	c := New(characterGenes(t), genes.Male, dnaOf(map[string]genes.Allele{"gene_chin": {Template: "chin_back", Value: 200}}))

	if keys, _ := c.Changes(); len(keys) != 0 {
		t.Fatalf("a character as its basis has changes: %v", keys)
	}

	c.Morphs[0].Value = 10
	c.Colours[0].Value = [2]int{5, 5}
	c.Accessories[0].Template = 1

	keys, counts := c.Changes()
	if !keys["gene_chin"] || !keys["hair_color"] || keys["clothes"] || len(keys) != 2 {
		t.Errorf("changed %v, want the chin and the hair colour, and not the hidden clothes", keys)
	}

	chin, _ := Place("gene_chin")
	if counts[chin] != 1 {
		t.Errorf("counts %v, want one change in the chin's category, %d", counts, chin)
	}

	if !c.ResetGene("gene_chin") || c.Morphs[0].Value != 200 || c.Morphs[0].Template != 1 {
		t.Errorf("the chin reset is %+v, want chin_back at 200", c.Morphs[0])
	}

	if c.ResetGene("gene_unknown") {
		t.Error("a gene the character does not have was reset")
	}
}

// A character draws what its genes set at its strengths, the decals its
// strength leaves opaque, the skin of the heaviest override and the colour it
// shifts, and dressed in a modifier it draws the gene as the modifier leaves
// it.
func TestWhatACharacterDraws(t *testing.T) {
	all := characterGenes(t)
	c := New(all, genes.Male, dnaOf(map[string]genes.Allele{
		"gene_chin":     {Template: "chin_forward", Value: 255},
		"gene_wrinkles": {Template: "wrinkles", Value: 0},
	}))

	if attributes := c.Attributes(); attributes["chin_forward"] != 1 {
		t.Errorf("attributes %v, want the chin all the way forward", attributes)
	}

	if moved := c.AttributesWith([]string{"gene_chin"}, 0); moved["chin_forward"] != 0 {
		t.Errorf("attributes with the chin at nothing %v", moved)
	}

	if decals := c.Decals(); len(decals) != 0 {
		t.Errorf("wrinkles at nothing lay %+v", decals)
	}

	c.Morphs[1].Value = MaxValue

	if decals := c.Decals(); len(decals) != 1 || decals[0].Weight != 1 || decals[0].Textures.Diffuse != "wrinkles.dds" {
		t.Errorf("wrinkles at their strongest lay %+v", decals)
	}

	if override, ok := c.SkinOverride(); !ok || override.Diffuse != "pale.dds" {
		t.Errorf("the skin is drawn with %+v, %v; want the pale one", override, ok)
	}

	if shift := c.ColourShift("hair"); shift[1] >= 0 || c.ColourShift("eye") != [3]float64{} {
		t.Errorf("the hair is shifted by %v, want it less saturated, and the eyes not at all", shift)
	}

	collector := &report.Collector{}
	c.Looks.Groups = GroupsOf(genes.ReadModifiers(script.Parse(`
chins = {
	usage = game
	receding = { dna_modifiers = { morph = { mode = replace gene = gene_chin template = chin_back value = 1 } } }
}`), folders.File{Relative: "test.txt", Path: "test.txt"}, collector))
	c.Looks.Pick("chins", "receding")

	if attributes := c.Attributes(); attributes["chin_back"] != 0 || attributes["chin_forward"] != 1 {
		t.Errorf("undressed, attributes %v, want the chin forward", attributes)
	}

	c.Looks.Dressed = true

	if attributes := c.Attributes(); attributes["chin_back"] != 1 || attributes["chin_forward"] != 0 {
		t.Errorf("dressed, attributes %v, want the chin back", attributes)
	}
}
