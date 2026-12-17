package genes

import (
	"strconv"
	"strings"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// AccessoryGene picks an accessory of the portrait, such as a hairstyle, by
// weighted chance.
//
//	hairstyles = {
//		inheritable = yes
//		european_hairstyles = {
//			index = 1
//			male = {
//				1 = male_hair_european_01
//				2 = male_hair_european_03
//			}
//			female = { 1 = female_hair_european_02 }
//			boy = male
//			girl = female
//		}
//	}
//
// The accessories are named as the portrait accessories of gfx/portraits
// name them. A DNA picks a template, european_hairstyles here, and its
// strength picks among the accessories by their weights.
type AccessoryGene struct {
	database.Definition

	// Inheritable says whether a child inherits the gene from its parents,
	// when the file says.
	Inheritable database.Opt[bool]

	// Group is the group of genes the gene belongs to, when the file says.
	Group string

	// Templates are what a DNA picks from, in the order written.
	Templates []AccessoryTemplate
}

// Template returns a template of the gene by name.
func (g *AccessoryGene) Template(name string) (*AccessoryTemplate, bool) {
	for index := range g.Templates {
		if g.Templates[index].Name == name {
			return &g.Templates[index], true
		}
	}

	return nil, false
}

// TemplatesByIndex returns a copy of the templates of the gene in the order
// of their index, which is the order the values of a DNA string count them
// in, and the first of which the game draws for a gene a DNA does not give.
func (g *AccessoryGene) TemplatesByIndex() []AccessoryTemplate {
	return byIndex(g.Templates)
}

// AccessoryTemplate is one of the choices of an accessory gene.
type AccessoryTemplate struct {
	Name string

	// Index is the number the template goes by in a DNA string.
	Index int

	// SetTags are the tags a character the template is picked for is given,
	// such as no_clothes, when the file says. They are written as one string,
	// which may name several, separated by commas.
	SetTags []string

	// Sexes is what the template picks from for each sex, by Sex.
	Sexes [len(sexKeys)]Accessories
}

// For returns what the template picks from for a sex.
func (t *AccessoryTemplate) For(sex Sex) *Accessories {
	if sex < Male || sex > Girl {
		return &Accessories{}
	}

	return &t.Sexes[sex]
}

// Accessories is what a template of an accessory gene picks from for one
// sex.
type Accessories struct {
	// SameAs is the sex this one is written as being the same as, after any
	// chain of them. What follows is then that sex's.
	SameAs string

	// Choices are the accessories, in the order written.
	Choices []Choice
}

// Choice is one accessory a template can pick.
type Choice struct {
	// Weight is the chance of the accessory against the others.
	Weight int

	// Accessory is the name of the portrait accessory. The shipped files
	// write empty for none.
	Accessory string

	// With are the accessories drawn together with Accessory, for a weight
	// that names several, as Crusader Kings 3 draws a hood with a coat:
	//
	//	2 = { m_clothes_khanty_com_01 m_clothes_khanty_com_01_hood }
	//
	// They are written apart by spaces, as in the file, rather than kept in
	// a list, so that a choice can still be compared with ==. Accessories
	// lists them all.
	With string
}

// Accessories returns every accessory the choice draws: Accessory, and those
// drawn with it.
func (c Choice) Accessories() []string {
	return append([]string{c.Accessory}, strings.Fields(c.With)...)
}

// Pick returns the accessory a strength from 0 to 1 picks: the weights are
// laid end to end, and the strength falls on one of them. That is how the
// engine is taken to pick, which the files do not say for certain. It reports
// false when there is nothing to pick from.
func (a *Accessories) Pick(strength float64) (Choice, bool) {
	total := 0

	for _, choice := range a.Choices {
		total += max(choice.Weight, 0)
	}

	if total == 0 {
		return Choice{}, false
	}

	point := min(max(strength, 0), 1) * float64(total)
	reached := 0

	var last Choice

	for _, choice := range a.Choices {
		if choice.Weight <= 0 {
			continue
		}

		reached += choice.Weight
		last = choice

		if point < float64(reached) {
			return choice, true
		}
	}

	// The strongest strength falls on the end of the last span, which is the
	// last choice that has one, not one of no weight written after it.
	return last, true
}

// Picked is an accessory the strengths of a range pick, and the part of the
// range that picks it.
type Picked struct {
	Choice
	Range
}

// Picks returns the accessories the strengths of a range pick, in the order
// written, each with the part of the range that picks it: what a portrait
// modifier that gives an accessory gene a range, such as range = { 0 1 },
// may dress a character in. A choice of no weight is never picked. There is
// none for a template of nothing to pick from.
func (a *Accessories) Picks(within Range) []Picked {
	total := 0

	for _, choice := range a.Choices {
		total += max(choice.Weight, 0)
	}

	if total == 0 {
		return nil
	}

	low, high := min(max(within.Min, 0), 1), min(max(within.Max, 0), 1)
	if low > high {
		low, high = high, low
	}

	var picks []Picked

	reached := 0

	for _, choice := range a.Choices {
		weight := max(choice.Weight, 0)
		if weight == 0 {
			continue
		}

		from, to := float64(reached)/float64(total), float64(reached+weight)/float64(total)
		reached += weight

		// A range of one strength picks what Pick does for it, which is the
		// choice whose span holds it, its end the start of the next.
		switch {
		case low == high && (low < from || low >= to) && !(low == 1 && to == 1):
			continue
		case low != high && (high <= from || low >= to):
			continue
		}

		picks = append(picks, Picked{Choice: choice, Range: Range{Min: max(from, low), Max: min(to, high)}})
	}

	return picks
}

// The keys of an accessory gene.
const keyInheritable = "inheritable"

// decodeAccessoryGene reads one accessory gene.
func decodeAccessoryGene(r *database.Reader) *AccessoryGene {
	gene := &AccessoryGene{Inheritable: r.Flag(keyInheritable), Group: r.Text(keyGroup)}

	templates(r, accessoryGeneFields, func(index int, field script.Field) {
		child := r.Child(index, field.Value, "template "+field.Key)
		template := AccessoryTemplate{Name: field.Key, Index: integer(child, keyIndex, 0), SetTags: tags(child, keySetTags)}

		if !child.Has(keyIndex) {
			child.Missing(keyIndex, "it is taken as 0")
		}

		choices, sameAs := sexes(child, decodeAccessories)
		for sex := range choices {
			template.Sexes[sex] = choices[sex]
			template.Sexes[sex].SameAs = sameAs[sex]
		}

		child.Finish()
		gene.Templates = append(gene.Templates, template)
	})

	return gene
}

// decodeAccessories reads the weighted accessories of one sex, written as
// weight = accessory.
func decodeAccessories(r *database.Reader) Accessories {
	accessories := Accessories{}

	for index, field := range r.Fields() {
		weight, err := strconv.Atoi(field.Key)
		if err != nil {
			// Left for Finish to report as unknown.
			continue
		}

		r.Known(field.Key)

		// An accessory is a name, but a name of digits alone is read as a
		// number, whose spelling is the name.
		name, ok := field.Value.Str()
		if !ok && field.Value.Kind == script.KindNumber {
			name, ok = field.Value.Text, true
		}

		// A weight can name several accessories, drawn together, as a list
		// of names. The engine reads accessory templates the same for every
		// game, so this is read for all of them, though only Crusader Kings 3
		// writes it.
		if names, listed := field.Value.Strings(); listed && len(names) > 0 {
			accessories.Choices = append(accessories.Choices, Choice{Weight: weight, Accessory: names[0], With: strings.Join(names[1:], " ")})

			continue
		}

		if !ok {
			r.Warn(index, field.Value, "the accessory of weight %d should be a name, found %s; left out", weight, field.Value.Describe())

			continue
		}

		accessories.Choices = append(accessories.Choices, Choice{Weight: weight, Accessory: name})
	}

	return accessories
}
