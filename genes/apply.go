package genes

import "math"

// Dressed is a portrait as the game draws it once portrait modifiers have
// changed its DNA: the DNA with the genes they replace and modify changed,
// and the genes they add beside it, such as the clothes, which no DNA gives.
type Dressed struct {
	// DNA is a copy of the DNA with the changes made; the DNA the modifiers
	// were applied to is left as it was.
	DNA *DNA

	// Added are the genes the modifiers add beside the DNA's, in the order
	// they were applied: every change of mode add, and every accessory
	// change that names the accessory it draws, which no allele can.
	Added []AddedGene
}

// AddedGene is a gene a portrait modifier adds beside a DNA's.
type AddedGene struct {
	// Kind is the kind of gene: accessory or morph.
	Kind string

	// Gene and Template are the gene and its template, and Strength how
	// strong the template is, from 0 to 1.
	Gene, Template string
	Strength       float64

	// Accessory is the accessory an accessory gene draws, when the modifier
	// names one rather than leaving the strength to pick among the
	// template's.
	Accessory string
}

// The modes of a gene modifier.
const (
	ModifierAdd            = "add"
	ModifierReplace        = "replace"
	ModifierModify         = "modify"
	ModifierModifyMultiply = "modify_multiply"
)

// ApplyModifiers applies portrait modifiers to a DNA for a sex, in the order
// given, as the game does once it has picked one modifier of each group: a
// later change of a gene changes what an earlier one left. The game applies
// the groups by their priority, the highest last, which is for the caller to
// order them by.
//
// Each change is made as its mode says, as Europa Universalis 5's
// portrait_modifiers/example.txt describes them:
//
//   - add adds the gene beside the DNA's, at the template and strength the
//     change gives. An accessory gene is drawn with what the last addition
//     gives in place of the DNA's, as a portrait wears one accessory of a
//     gene; a morph gene adds to what the DNA's sets.
//   - replace puts the template and the strength in place of the DNA's, and
//     adds the gene to the DNA when it has none. A change that gives no
//     strength keeps the DNA's.
//   - modify adds the value to the strength the DNA gives, when the change
//     names the DNA's template or none, and modify_multiply multiplies it.
//   - A colour change puts the colour at x and y in its palette with
//     replace, and moves it by them with modify.
//
// A change for another sex, by its type, is left out, as is a change of a
// mode the package does not know. Strengths are kept from 0 to 1, and a
// change that gives a range takes its middle, as a portrait drawn without
// chance does.
func (g *Genes) ApplyModifiers(dna *DNA, sex Sex, modifiers ...*PortraitModifier) Dressed {
	dressed := Dressed{DNA: copyDNA(dna)}

	for _, modifier := range modifiers {
		if modifier == nil {
			continue
		}

		for _, change := range modifier.Genes {
			if change.Type != "" && change.Type != sex.String() {
				continue
			}

			dressed.apply(change)
		}
	}

	return dressed
}

// apply makes one change.
func (d *Dressed) apply(change GeneModifier) {
	if change.Kind == keyColor {
		d.applyColour(change)

		return
	}

	switch change.Mode {
	case ModifierAdd:
		d.Added = append(d.Added, addedOf(change))

	case ModifierReplace:
		value, ok := d.DNA.Gene(change.Gene)
		if !ok {
			d.DNA.Genes = append(d.DNA.Genes, GeneValue{Gene: change.Gene})
			value = &d.DNA.Genes[len(d.DNA.Genes)-1]
		}

		strength := value.Dominant.Strength()
		if change.Value.Set || change.Range.Set {
			strength = change.Strength()
		}

		allele := Allele{Template: change.Template, Value: alleleOf(strength)}
		value.Dominant, value.Recessive = allele, allele

		if change.Accessory != "" {
			d.Added = append(d.Added, addedOf(change))
		}

	case ModifierModify, ModifierModifyMultiply:
		value, ok := d.DNA.Gene(change.Gene)
		if !ok || change.Template != "" && change.Template != value.Dominant.Template {
			return
		}

		for _, allele := range []*Allele{&value.Dominant, &value.Recessive} {
			strength := allele.Strength() + change.Strength()
			if change.Mode == ModifierModifyMultiply {
				strength = allele.Strength() * change.Strength()
			}

			allele.Value = alleleOf(strength)
		}
	}
}

// applyColour makes a change of a colour gene.
func (d *Dressed) applyColour(change GeneModifier) {
	value, ok := d.DNA.Gene(change.Gene)
	if !ok {
		if change.Mode != ModifierReplace {
			return
		}

		d.DNA.Genes = append(d.DNA.Genes, GeneValue{Gene: change.Gene, Colour: true})
		value = &d.DNA.Genes[len(d.DNA.Genes)-1]
	}

	for _, allele := range []*Allele{&value.Dominant, &value.Recessive} {
		switch change.Mode {
		case ModifierReplace:
			if x, ok := change.X.Get(); ok {
				allele.Value = alleleOf(x)
			}

			if y, ok := change.Y.Get(); ok {
				allele.Second = alleleOf(y)
			}

		case ModifierModify:
			allele.Value = alleleOf(float64(allele.Value)/maxAllele + change.X.Or(0))
			allele.Second = alleleOf(float64(allele.Second)/maxAllele + change.Y.Or(0))
		}
	}
}

// addedOf is the gene a change adds.
func addedOf(change GeneModifier) AddedGene {
	return AddedGene{
		Kind:      change.Kind,
		Gene:      change.Gene,
		Template:  change.Template,
		Strength:  min(max(change.Strength(), 0), 1),
		Accessory: change.Accessory,
	}
}

// alleleOf is a strength from 0 to 1 as the value of an allele, kept from 0
// to 255.
func alleleOf(strength float64) int {
	return int(math.Round(min(max(strength, 0), 1) * maxAllele))
}

// copyDNA copies a DNA deeply enough that changing its genes leaves the
// original as it was. No DNA copies to an empty one.
func copyDNA(dna *DNA) *DNA {
	if dna == nil {
		return &DNA{Enabled: true}
	}

	copied := *dna
	copied.Genes = append([]GeneValue(nil), dna.Genes...)
	copied.Tags = append([]string(nil), dna.Tags...)

	return &copied
}

// Accessory returns the accessory a dressed portrait draws for an accessory
// gene, when a modifier added the gene: the template, the strength and the
// accessory the last addition gives. It reports false when no modifier added
// the gene, and the DNA's allele says what is drawn.
func (d Dressed) Accessory(gene string) (AddedGene, bool) {
	for index := len(d.Added) - 1; index >= 0; index-- {
		if added := d.Added[index]; added.Kind == keyAccessory && added.Gene == gene {
			return added, true
		}
	}

	return AddedGene{}, false
}

// Morphs returns the morph genes the modifiers added, in the order added,
// each to be set beside what the DNA's genes set.
func (d Dressed) Morphs() []AddedGene {
	var morphs []AddedGene

	for _, added := range d.Added {
		if added.Kind == keyMorph {
			morphs = append(morphs, added)
		}
	}

	return morphs
}
