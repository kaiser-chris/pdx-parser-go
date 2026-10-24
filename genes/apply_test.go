package genes

import (
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/database"
)

// dnaOf is a DNA of genes, each at a template and a value for both alleles.
func dnaOf(genes ...GeneValue) *DNA {
	return &DNA{Enabled: true, Genes: genes}
}

func geneAt(name, template string, value int) GeneValue {
	allele := Allele{Template: template, Value: value}

	return GeneValue{Gene: name, Dominant: allele, Recessive: allele}
}

// Each mode changes the DNA as the games' example says: add adds a gene
// beside the DNA's, replace puts a template and strength in place of the
// DNA's, modify and modify_multiply change the strength the DNA gives where
// the template is the DNA's or none is named, and the DNA given is left as
// it was.
func TestApplyModifiers(t *testing.T) {
	dna := dnaOf(geneAt("beards", "full_beard", 100), geneAt("gene_height", "height", 100), geneAt("gene_bs_body_type", "body", 200))

	clothes := &PortraitModifier{Name: "coat", Genes: []GeneModifier{
		{Kind: "accessory", Mode: ModifierAdd, Gene: "coats", Template: "european_coats", Range: database.Some(Range{Min: 0, Max: 1})},
		{Kind: "accessory", Mode: ModifierAdd, Gene: "legwear", Template: "legwear_colors", Accessory: "male_legwear_european_01_black"},
		{Kind: "morph", Mode: ModifierAdd, Gene: "gene_shrink_body", Template: "shrink_all", Value: database.Some(1.0)},
	}}
	beard := &PortraitModifier{Name: "no_beard", Genes: []GeneModifier{
		{Kind: "accessory", Mode: ModifierReplace, Gene: "beards", Template: "no_beard", Value: database.Some(0.0)},
	}}
	weight := &PortraitModifier{Name: "heavier", Genes: []GeneModifier{
		{Kind: "morph", Mode: ModifierModify, Gene: "gene_bs_body_type", Value: database.Some(0.25)},
		{Kind: "morph", Mode: ModifierModify, Gene: "gene_height", Template: "another", Value: database.Some(0.5)},
		{Kind: "morph", Mode: ModifierModifyMultiply, Gene: "gene_height", Template: "height", Value: database.Some(2.0)},
	}}

	dressed := (&Genes{}).ApplyModifiers(dna, Male, clothes, beard, weight, nil)

	if coat, ok := dressed.Accessory("coats"); !ok || coat.Template != "european_coats" || coat.Strength != 0.5 {
		t.Errorf("the coat = %+v, %v; want european_coats at the middle of its range", coat, ok)
	}

	if legwear, ok := dressed.Accessory("legwear"); !ok || legwear.Accessory != "male_legwear_european_01_black" || legwear.Strength != 0 {
		t.Errorf("the legwear = %+v, %v; want the black trousers named", legwear, ok)
	}

	if morphs := dressed.Morphs(); len(morphs) != 1 || morphs[0].Gene != "gene_shrink_body" || morphs[0].Strength != 1 {
		t.Errorf("the morphs added = %+v", morphs)
	}

	if beards, _ := dressed.DNA.Gene("beards"); beards.Dominant != (Allele{Template: "no_beard"}) || beards.Recessive != beards.Dominant {
		t.Errorf("the beard = %+v, want no_beard in both alleles", beards)
	}

	if body, _ := dressed.DNA.Gene("gene_bs_body_type"); body.Dominant.Value != 255 {
		t.Errorf("the body = %d, want 200 and a quarter more, kept to 255", body.Dominant.Value)
	}

	if height, _ := dressed.DNA.Gene("gene_height"); height.Dominant.Value != 200 {
		t.Errorf("the height = %d, want 100 doubled, and the change of another template left out", height.Dominant.Value)
	}

	if beards, _ := dna.Gene("beards"); beards.Dominant.Template != "full_beard" {
		t.Errorf("the DNA given was changed: beards = %+v", beards)
	}

	if _, ok := dressed.Accessory("beards"); ok {
		t.Error("a replaced gene that names no accessory is reported as added")
	}
}

// A replace adds a gene the DNA does not have, a change without a strength
// keeps the DNA's, a change for another sex is left out, and colours are put
// at or moved by x and y.
func TestApplyModifiersReplacesAndColours(t *testing.T) {
	dna := dnaOf(geneAt("hairstyles", "short", 64))
	dna.Genes = append(dna.Genes, GeneValue{Gene: "hair_color", Colour: true, Dominant: Allele{Value: 100, Second: 100}, Recessive: Allele{Value: 100, Second: 100}})

	modifier := &PortraitModifier{Genes: []GeneModifier{
		{Kind: "accessory", Mode: ModifierReplace, Gene: "hairstyles", Template: "long"},
		{Kind: "accessory", Mode: ModifierReplace, Gene: "headgear", Template: "top_hat", Value: database.Some(1.0)},
		{Kind: "accessory", Mode: ModifierReplace, Gene: "headgear", Template: "bonnet", Type: "female"},
		{Kind: "color", Mode: ModifierModify, Gene: "hair_color", X: database.Some(0.2), Y: database.Some(-1.0)},
		{Kind: "color", Mode: ModifierReplace, Gene: "eye_color", X: database.Some(1.0), Y: database.Some(0.5)},
	}}

	dressed := (&Genes{}).ApplyModifiers(dna, Male, modifier)

	if hair, _ := dressed.DNA.Gene("hairstyles"); hair.Dominant != (Allele{Template: "long", Value: 64}) {
		t.Errorf("the hairstyle = %+v, want long at the DNA's strength", hair.Dominant)
	}

	if hat, ok := dressed.DNA.Gene("headgear"); !ok || hat.Dominant != (Allele{Template: "top_hat", Value: 255}) {
		t.Errorf("the headgear = %+v, %v; want the top hat added, and the bonnet for women left out", hat, ok)
	}

	if colour, _ := dressed.DNA.Gene("hair_color"); colour.Dominant.Value != 151 || colour.Dominant.Second != 0 {
		t.Errorf("the hair colour = %+v, want 100 moved by a fifth and the second kept to 0", colour.Dominant)
	}

	if eyes, ok := dressed.DNA.Gene("eye_color"); !ok || !eyes.Colour || eyes.Dominant.Value != 255 || eyes.Dominant.Second != 128 {
		t.Errorf("the eye colour = %+v, %v", eyes, ok)
	}

	if empty := (&Genes{}).ApplyModifiers(nil, Male); empty.DNA == nil || len(empty.DNA.Genes) != 0 {
		t.Errorf("no DNA = %+v", empty.DNA)
	}
}

// A tagged setting is only made for a portrait with its tags, and with none
// it requires the portrait not to have; SetAttributes makes every setting.
func TestSetAttributesTagged(t *testing.T) {
	morph := &Morph{Settings: []Setting{
		{Attribute: "body_bs_shrink_legs", Value: database.Some(Range{Min: 1, Max: 1}), RequiredTags: []string{"shrink_legs"}},
		{Attribute: "bs_no_clothes", Value: database.Some(Range{Min: 1, Max: 1}), RequiredTags: []string{"not(clothed)"}},
		{Attribute: "body_bs_height", Value: database.Some(Range{Min: 0, Max: 1})},
	}}

	for _, test := range []struct {
		tags []string
		want map[string]float64
	}{
		{nil, map[string]float64{"bs_no_clothes": 1, "body_bs_height": 0.5}},
		{[]string{"shrink_legs", "clothed"}, map[string]float64{"body_bs_shrink_legs": 1, "body_bs_height": 0.5}},
	} {
		got := map[string]float64{}
		(&Genes{}).SetAttributesTagged(morph, 0.5, 0.5, test.tags, got)

		if len(got) != len(test.want) {
			t.Errorf("with %v = %v, want %v", test.tags, got, test.want)

			continue
		}

		for attribute, value := range test.want {
			if got[attribute] != value {
				t.Errorf("with %v = %v, want %v", test.tags, got, test.want)
			}
		}
	}

	every := map[string]float64{}
	(&Genes{}).SetAttributes(morph, 0.5, 0.5, every)

	if len(every) != 3 {
		t.Errorf("SetAttributes = %v, want every setting made", every)
	}
}
