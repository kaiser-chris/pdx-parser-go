package character

import (
	"slices"

	"github.com/kaiser-chris/pdx-parser-go/genes"
)

// What a character's morph genes draw is worked out from the templates they
// are at for its sex, their strengths and its age: the attributes that morph
// the models of its portrait, the decals laid over its skin, the textures the
// skin is drawn with in the place of its own, and how far the colours of its
// hair, skin and eyes are shifted, as the games grey the hair of the old. The
// genes are taken as the portrait modifiers the character is dressed in leave
// them, with those they add beside them.

// DrawnMorph is a morph gene as a character is drawn with it: its template
// and its strength from 0 to 1, and whether a portrait modifier added it
// beside the DNA's genes.
type DrawnMorph struct {
	Gene     *genes.MorphGene
	Template *genes.MorphTemplate
	Strength float64
	Added    bool
}

// DrawnMorphs are the morph genes the character is drawn with: its own, as
// the portrait modifiers it is dressed in leave them, and the genes they add
// beside them, special genes among them, such as the decals of a wound.
func (c *Character) DrawnMorphs() []DrawnMorph {
	drawn := make([]DrawnMorph, 0, len(c.Morphs))

	var dressed genes.Dressed
	if c.Looks.Dressed {
		dressed = c.Dressed()
	}

	for _, morph := range c.Morphs {
		template, strength := &morph.Gene.Templates[morph.Template], float64(morph.Value)/MaxValue

		if allele, ok := dressed.DNA.Dominant(morph.Gene.Key); ok {
			if changed, ok := morph.Gene.Template(allele.Template); ok {
				template, strength = changed, float64(allele.Value)/MaxValue
			}
		}

		drawn = append(drawn, DrawnMorph{Gene: morph.Gene, Template: template, Strength: strength})
	}

	for _, added := range dressed.Morphs() {
		gene, ok := c.Genes.MorphGene(added.Gene)
		if !ok {
			continue
		}

		if template, ok := gene.Template(added.Template); ok {
			drawn = append(drawn, DrawnMorph{Gene: gene, Template: template, Strength: added.Strength, Added: true})
		}
	}

	return drawn
}

// Attributes are the values the genes give the attributes of the models,
// by name, at the character's age: the age presets of the genes grow a
// child's features into an adult's and age the face. A setting that requires
// a tag the character does not have is not made: Crusader Kings 3's hair
// type flattens the hair under a hat, a helmet or a hood only where one of
// them is worn, which made every setting would squash a bare head.
func (c *Character) Attributes() map[string]float64 {
	return c.AttributesWith(nil, 0)
}

// AttributesWith are the Attributes with some of the character's own morph
// genes, by their keys, at another value than they are set to, which is how
// a portrait is morphed to find what a gene moves.
func (c *Character) AttributesWith(keys []string, value int) map[string]float64 {
	attributes := map[string]float64{}
	at := c.At()

	for _, morph := range c.DrawnMorphs() {
		strength := morph.Strength
		if !morph.Added && slices.Contains(keys, morph.Gene.Key) {
			strength = float64(value) / MaxValue
		}

		c.Genes.SetAttributesTagged(morph.Template.For(c.Sex), strength, at, c.Tags, attributes)
	}

	return attributes
}

// SkinOverride is the texture override the genes draw the skin of the head
// with: of the overrides the templates they are at give the sex, the one of
// the greatest weight, the first of them where several weigh the same. The
// games pick one by its weight at random where a DNA gives several, which the
// shipped genes never do, so that a portrait keeps one face rather than
// another each time it is drawn. It reports false where the skin is drawn
// with its own textures.
func (c *Character) SkinOverride() (*genes.TextureOverride, bool) {
	var chosen *genes.TextureOverride

	for _, morph := range c.DrawnMorphs() {
		overrides := morph.Template.For(c.Sex).TextureOverrides

		for index := range overrides {
			if chosen == nil || overrides[index].Weight > chosen.Weight {
				chosen = &overrides[index]
			}
		}
	}

	return chosen, chosen != nil
}

// ColourShift is how far the genes shift the hue, saturation and value of a
// colour of the character, hair, skin or eye, at its age.
func (c *Character) ColourShift(colour string) [3]float64 {
	var total [3]float64

	at := c.At()

	for _, morph := range c.DrawnMorphs() {
		shift := c.Genes.HSVShift(morph.Template.For(c.Sex), colour, morph.Strength, at)

		for channel := range total {
			total[channel] += shift[channel]
		}
	}

	return total
}

// LaidDecal is a decal the genes lay over a character's skin, and how
// opaque it is laid, from 0 to 1.
type LaidDecal struct {
	*genes.Decal
	Weight float64
}

// Decals are the decals the genes lay over the character at its age, in the
// order of the genes: how opaque each is is its alpha curve at the gene's
// strength, changed by its age. Those the age or the strength leave
// transparent are left out.
func (c *Character) Decals() []LaidDecal {
	var laid []LaidDecal

	at := c.At()

	for _, morph := range c.DrawnMorphs() {
		decals := morph.Template.For(c.Sex).Decals

		for index := range decals {
			weight := c.Genes.DecalAlpha(&decals[index], morph.Strength, at)
			if weight > 0 {
				laid = append(laid, LaidDecal{Decal: &decals[index], Weight: weight})
			}
		}
	}

	return laid
}
