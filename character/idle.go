package character

import (
	"fmt"
	"strings"

	"github.com/kaiser-chris/pdx-parser-go/genes"
)

// A morph gene may change nothing of a character's portrait as it is: the
// game's files give it nothing for the character's sex, or nothing at its
// age, or it sets attributes no model of the portrait has. Which attributes
// the models have the files of the genes do not say, but the models' meshes
// do, so the caller tells them; see SetDrawable. Why a gene changes nothing
// is worked out again whenever the sex or the age has changed; see
// RefreshIdle.

// The reasons a morph gene changes nothing that do not depend on the sex or
// the age.
const (
	IdleEmpty      = "Changes nothing: the game's files give it nothing to do"
	IdleAttributes = "Changes nothing: no model has the attributes it sets"
)

// idleStrengths are the strengths a gene is tried at to find whether it does
// anything at an age: its ends and the points between, which the curves of
// the shipped files all bend at or between.
var idleStrengths = []float64{0, 0.25, 0.5, 0.75, 1}

// idleFor is the sex and the age it was last worked out what the morph genes
// do for, so that it is not worked out again until either changes.
type idleFor struct {
	sex   genes.Sex
	age   int
	valid bool
}

// SetDrawable sets the attributes that morph the models of the character's
// portrait, which other models have other ones of, such as clothes, and has
// what the genes do worked out again by the next RefreshIdle.
func (c *Character) SetDrawable(attributes []string) {
	c.drawable = map[string]bool{}

	for _, attribute := range attributes {
		c.drawable[attribute] = true
	}

	c.idleAt = idleFor{}
}

// RefreshIdle works out for every morph gene whether it changes anything of
// the portrait at the character's sex and age, its Drawn, and why not where
// it does not, its Idle, if the sex, the age or the drawable attributes have
// changed since it last did.
func (c *Character) RefreshIdle() {
	now := idleFor{sex: c.Sex, age: c.Age, valid: true}
	if c.idleAt == now {
		return
	}

	c.idleAt = now

	for index := range c.Morphs {
		morph := &c.Morphs[index]
		morph.Drawn = c.does(morph.Gene, c.Sex)
		morph.Idle = c.idleReason(morph.Gene)
	}
}

// does reports whether a gene does anything the portrait draws for a sex, at
// any age: a template of it sets an attribute a model of the portrait has,
// lays a decal, replaces the textures of the skin or shifts a colour.
func (c *Character) does(gene *genes.MorphGene, sex genes.Sex) bool {
	for index := range gene.Templates {
		morph := gene.Templates[index].For(sex)
		if len(morph.Decals) > 0 || len(morph.TextureOverrides) > 0 || len(morph.HSVShifts) > 0 {
			return true
		}

		for _, setting := range morph.Settings {
			if c.drawable[setting.Attribute] {
				return true
			}
		}
	}

	return false
}

// gives reports whether the game's files give a gene anything to do for a
// sex: any setting, decal, override or shift at all. It is what tells the
// sexes a gene is for, whose models may have other attributes than the
// portrait's.
func gives(gene *genes.MorphGene, sex genes.Sex) bool {
	for index := range gene.Templates {
		morph := gene.Templates[index].For(sex)
		if len(morph.Settings) > 0 || len(morph.Decals) > 0 || len(morph.TextureOverrides) > 0 || len(morph.HSVShifts) > 0 {
			return true
		}
	}

	return false
}

// idleReason says why a gene changes nothing of the portrait as it is, or
// nothing where it does: it is for other sexes only, as Victoria 3's stubble
// is for men and boys; its templates set nothing at all, as Europa
// Universalis 5's gene_head_size, whose setting the game's file leaves
// commented out; they set attributes no model of the portrait has; or what
// it does starts or ends at other ages, as the wrinkles of the old.
func (c *Character) idleReason(gene *genes.MorphGene) string {
	if !c.does(gene, c.Sex) {
		var others []string

		for _, sex := range genes.Sexes {
			if sex != c.Sex && gives(gene, sex) {
				others = append(others, Friendly(sex.String()))
			}
		}

		switch {
		case len(others) > 0:
			return "Only applies to " + joinedAnd(others)
		case gives(gene, c.Sex):
			return IdleAttributes
		default:
			return IdleEmpty
		}
	}

	if c.activeAt(gene, c.Age) {
		return ""
	}

	var active []int

	for age := 0; age <= MaxAge; age++ {
		if c.activeAt(gene, age) {
			active = append(active, age)
		}
	}

	if len(active) == 0 {
		return "Changes nothing at any age"
	}

	return fmt.Sprintf("Changes nothing at %d years: only applies %s", c.Age, ageSpans(active))
}

// activeAt reports whether a gene does anything the portrait draws at an
// age in years, at some template and strength: an attribute a model has set
// to other than nothing, a decal not wholly transparent, a colour shifted,
// or the skin's textures replaced, which no age changes.
func (c *Character) activeAt(gene *genes.MorphGene, age int) bool {
	at := float64(age) / MaxAge

	for index := range gene.Templates {
		morph := gene.Templates[index].For(c.Sex)
		if len(morph.TextureOverrides) > 0 {
			return true
		}

		for _, strength := range idleStrengths {
			for decal := range morph.Decals {
				if c.Genes.DecalAlpha(&morph.Decals[decal], strength, at) > 0 {
					return true
				}
			}

			for _, setting := range morph.Settings {
				if c.drawable[setting.Attribute] && c.Genes.AtAge(setting.At(strength), setting.Age, at) != 0 {
					return true
				}
			}

			for _, colour := range []string{"hair", "skin", "eye"} {
				if c.Genes.HSVShift(morph, colour, strength, at) != [3]float64{} {
					return true
				}
			}
		}
	}

	return false
}

// ageSpans says over which ages in years a gene applies, as the runs of the
// ages given, which are in order: from 40 years, up to 12 years, from 3 to
// 12 years.
func ageSpans(ages []int) string {
	var spans []string

	for start := 0; start < len(ages); {
		end := start
		for end+1 < len(ages) && ages[end+1] == ages[end]+1 {
			end++
		}

		first, last := ages[start], ages[end]

		switch {
		case first == 0 && last == MaxAge:
			spans = append(spans, "at every age")
		case last == MaxAge:
			spans = append(spans, fmt.Sprintf("from %d years", first))
		case first == 0:
			spans = append(spans, fmt.Sprintf("up to %d years", last))
		case first == last:
			spans = append(spans, fmt.Sprintf("at %d years", first))
		default:
			spans = append(spans, fmt.Sprintf("from %d to %d years", first, last))
		}

		start = end + 1
	}

	return joinedAnd(spans)
}

// joinedAnd joins words as a sentence lists them: "Male", "Male and Boy",
// "Male, Female and Boy".
func joinedAnd(words []string) string {
	if len(words) <= 1 {
		return strings.Join(words, "")
	}

	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}
