package character

import (
	"slices"

	"github.com/kaiser-chris/pdx-parser-go/genes"
)

// The values a DNA gives a gene run from 0 to MaxValue. NeutralValue is the
// one in the middle that the shipped DNA write for a gene left as it is.
const (
	MaxValue     = 255
	NeutralValue = 127
)

// How old a character is, in years, which the age presets of the genes run
// over from 0 to 1: their curves are written as though 1 were a hundred
// years. DefaultAge is a grown character in the prime of life.
const (
	DefaultAge = 25
	MaxAge     = 100
)

// Character is a character as its genes make it: every morph gene,
// accessory gene and colour gene of the game, each at the template and the
// value it is set to, how old it is and of which sex, and the portrait
// modifiers it is dressed in. Its fields are for the caller to set; what the
// character draws is worked out from them whenever it is asked for.
type Character struct {
	// Genes are the genes of the folders, whose age presets age the morphs.
	Genes *genes.Genes

	Sex genes.Sex

	// Age is how old the character is, in years, from 0 to MaxAge.
	Age int

	Morphs      []Morph
	Accessories []Accessory
	Colours     []Colour

	// Basis is the DNA the character started from, which Reset goes back to
	// and Changes counts the changes from.
	Basis *genes.DNA

	// Looks are the portrait modifiers the character is dressed in.
	Looks Looks

	// Tags are the tags what the character is drawn with sets, such as
	// shrink_legs under trousers, which settings of genes require: those of
	// the parts DrawnParts works out.
	Tags []string

	// drawable are the attributes that morph the portrait's models, and
	// idleAt the sex and the age the morph genes were last found to do
	// something or nothing at; see idle.go.
	drawable map[string]bool
	idleAt   idleFor
}

// Morph is a morph gene as a character has it: which of its templates is
// chosen, and how strong it is, as a DNA writes them.
type Morph struct {
	Gene     *genes.MorphGene
	Template int
	Value    int

	// Category and Name are where the catalogue lists the gene and what it
	// calls it; see Place.
	Category int
	Name     string

	// Drawn says whether any template of the gene does anything the portrait
	// draws for the character's sex: sets an attribute that morphs its
	// models, lays a decal over its skin, replaces the skin's textures or
	// shifts a colour. Idle says why the gene changes nothing at the
	// character's sex and age, and is empty where it does. Both are worked
	// out by RefreshIdle.
	Drawn bool
	Idle  string
}

// Accessory is an accessory gene as a character has it: which of its
// templates is chosen, in the order of their index, and the strength that
// picks one of its accessories.
type Accessory struct {
	Gene      *genes.AccessoryGene
	Templates []genes.AccessoryTemplate
	Template  int
	Value     int

	Category int
	Name     string

	// Hidden is set for the genes a character is not made with: the parts of
	// the head every character has alike, and the clothes the game dresses
	// a character in itself; see FixedPart and Clothing.
	Hidden bool

	// Absent is set for a special gene the DNA does not give, such as
	// Crusader Kings 3's hair for a character whose DNA has none: the game
	// draws nothing for it, where an ordinary gene left out is drawn at its
	// first template, so it draws nothing and is left out of the DNA until it
	// is set.
	Absent bool
}

// Colour is a colour gene as a character has it: the place in its palette,
// from 0 to MaxValue across and down.
type Colour struct {
	Gene  *genes.ColorGene
	Value [2]int

	Category int
	Name     string
}

// New makes a character of a sex at DefaultAge with every gene of the
// folders, set as a DNA has them; no DNA sets every gene neutral, at its
// first template.
func New(all *genes.Genes, sex genes.Sex, dna *genes.DNA) *Character {
	c := &Character{Genes: all, Sex: sex, Age: DefaultAge}

	for _, gene := range all.ColorGenes.All() {
		category, name := Place(gene.Key)
		c.Colours = append(c.Colours, Colour{Gene: gene, Category: category, Name: name})
	}

	for _, gene := range all.MorphGenes.All() {
		if len(gene.Templates) == 0 {
			continue
		}

		category, name := Place(gene.Key)
		c.Morphs = append(c.Morphs, Morph{Gene: gene, Value: NeutralValue, Category: category, Name: name})
	}

	for _, gene := range DNAAccessoryGenes(all) {
		if len(gene.Templates) == 0 {
			continue
		}

		category, name := Place(gene.Key)

		c.Accessories = append(c.Accessories, Accessory{
			Gene:      gene,
			Templates: gene.TemplatesByIndex(),
			Category:  category,
			Name:      name,
			Hidden:    FixedPart(gene) || Clothing(all, gene.Key),
		})
	}

	c.Reset(dna)

	return c
}

// Reset sets every gene as a DNA has it, its dominant allele, and keeps the
// DNA as the Basis. A gene the DNA does not give, or that names a template
// the gene does not have, is at its first template and neutral, as is every
// gene for no DNA at all.
func (c *Character) Reset(dna *genes.DNA) {
	c.Basis = dna

	for index := range c.Morphs {
		morph := &c.Morphs[index]
		morph.Template, morph.Value = 0, NeutralValue

		if allele, ok := dna.Dominant(morph.Gene.Key); ok {
			if position := slices.IndexFunc(morph.Gene.Templates, func(t genes.MorphTemplate) bool { return t.Name == allele.Template }); position >= 0 {
				morph.Template, morph.Value = position, allele.Value
			}
		}
	}

	for index := range c.Accessories {
		accessory := &c.Accessories[index]
		accessory.Template, accessory.Value = 0, 0

		allele, given := dna.Dominant(accessory.Gene.Key)
		accessory.Absent = !given && !c.Genes.AccessoryGenes.Has(accessory.Gene.Key)

		if given {
			if position := slices.IndexFunc(accessory.Templates, func(t genes.AccessoryTemplate) bool { return t.Name == allele.Template }); position >= 0 {
				accessory.Template, accessory.Value = position, allele.Value
			}
		}
	}

	for index := range c.Colours {
		colour := &c.Colours[index]
		colour.Value = [2]int{}

		if allele, ok := dna.Dominant(colour.Gene.Key); ok {
			colour.Value = [2]int{allele.Value, allele.Second}
		}
	}
}

// ResetGene sets one gene, by its key, back to what the Basis gives it, or
// neutral where it does not give it. It reports whether the character has
// the gene.
func (c *Character) ResetGene(key string) bool {
	basis := c.basisCopy()
	found := false

	for index := range c.Morphs {
		if c.Morphs[index].Gene.Key == key {
			c.Morphs[index].Template, c.Morphs[index].Value = basis.Morphs[index].Template, basis.Morphs[index].Value
			found = true
		}
	}

	for index := range c.Accessories {
		if c.Accessories[index].Gene.Key == key {
			c.Accessories[index].Template, c.Accessories[index].Value = basis.Accessories[index].Template, basis.Accessories[index].Value
			c.Accessories[index].Absent = basis.Accessories[index].Absent
			found = true
		}
	}

	for index := range c.Colours {
		if c.Colours[index].Gene.Key == key {
			c.Colours[index].Value = basis.Colours[index].Value
			found = true
		}
	}

	return found
}

// basisCopy is the character's genes as the Basis sets them, in a copy that
// shares nothing the character's own genes are changed through.
func (c *Character) basisCopy() *Character {
	reset := &Character{
		Genes:       c.Genes,
		Sex:         c.Sex,
		Morphs:      slices.Clone(c.Morphs),
		Accessories: slices.Clone(c.Accessories),
		Colours:     slices.Clone(c.Colours),
	}
	reset.Reset(c.Basis)

	return reset
}

// DNA is the character as a DNA, every gene's dominant and recessive allele
// alike, which is enabled: what a portrait of it is drawn from and what is
// saved of it. It leaves out the genes that are Absent.
func (c *Character) DNA() *genes.DNA {
	dna := &genes.DNA{Enabled: true}

	add := func(key string, allele genes.Allele) {
		dna.Genes = append(dna.Genes, genes.GeneValue{Gene: key, Dominant: allele, Recessive: allele})
	}

	for _, colour := range c.Colours {
		allele := genes.Allele{Value: colour.Value[0], Second: colour.Value[1]}
		dna.Genes = append(dna.Genes, genes.GeneValue{Gene: colour.Gene.Key, Colour: true, Dominant: allele, Recessive: allele})
	}

	for _, morph := range c.Morphs {
		add(morph.Gene.Key, genes.Allele{Template: morph.Gene.Templates[morph.Template].Name, Value: morph.Value})
	}

	for _, accessory := range c.Accessories {
		if accessory.Absent {
			continue
		}

		add(accessory.Gene.Key, genes.Allele{Template: accessory.Templates[accessory.Template].Name, Value: accessory.Value})
	}

	return dna
}

// Changes are the genes that are set otherwise than the Basis sets them, by
// key, and how many of them each category holds, by its position. A gene the
// Basis does not give counts as changed only once it is moved from neutral.
// The Hidden genes are not counted.
func (c *Character) Changes() (keys map[string]bool, counts map[int]int) {
	now, basis := c.DNA(), c.basisCopy().DNA()
	keys, counts = map[string]bool{}, map[int]int{}

	count := func(key string, category int) {
		if !sameAllele(now, basis, key) {
			keys[key] = true
			counts[category]++
		}
	}

	for _, morph := range c.Morphs {
		count(morph.Gene.Key, morph.Category)
	}

	for _, accessory := range c.Accessories {
		if !accessory.Hidden {
			count(accessory.Gene.Key, accessory.Category)
		}
	}

	for _, colour := range c.Colours {
		count(colour.Gene.Key, colour.Category)
	}

	return keys, counts
}

// sameAllele reports whether two DNA give a gene the same dominant allele,
// or both none.
func sameAllele(first, second *genes.DNA, key string) bool {
	one, inFirst := first.Dominant(key)
	other, inSecond := second.Dominant(key)

	return inFirst == inSecond && one == other
}

// Colour returns the colour gene that colours one of hair, skin or eye.
func (c *Character) Colour(what string) (*Colour, bool) {
	for index := range c.Colours {
		if c.Colours[index].Gene.Color == what {
			return &c.Colours[index], true
		}
	}

	return nil, false
}

// At is how far through a life the character is, from 0 to 1, as the age
// presets take it.
func (c *Character) At() float64 {
	return float64(c.Age) / MaxAge
}

// AgeOf is the age in years of an age a DNA writes, from 0 to 1.
func AgeOf(age float64) int {
	return int(min(max(age, 0), 1) * MaxAge)
}

// Picked is the accessory an accessory gene picks as it is set, and false
// where it picks none, as for a gene that is Absent.
func (c *Character) Picked(accessory *Accessory) (string, bool) {
	if accessory.Absent {
		return "", false
	}

	choice, ok := accessory.Templates[accessory.Template].For(c.Sex).Pick(float64(accessory.Value) / MaxValue)
	if !ok {
		return "", false
	}

	return choice.Accessory, true
}
