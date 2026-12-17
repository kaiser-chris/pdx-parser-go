package character

import (
	"fmt"
	"slices"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/genes"
	"github.com/kaiser-chris/pdx-parser-go/report"
)

// An accessory gene picks a portrait accessory of gfx/portraits/accessories,
// which draws an entity in one of three ways, as its shared_pose_entity and
// node say: posed with the head, as the eyes, the teeth, the hair and the
// beard are; posed with the torso, as the clothes are; or hung from a joint,
// as a cane is from a hand or a pipe from the lips. Which entity of an
// accessory is drawn the tags of all of them decide, such as a hat's
// hair_covered choosing a hairstyle that draws nothing under it.

// Parts are the entities a portrait draws beside its body and its head, in
// the order of the genes that pick them, and the tags the accessories and
// their templates set, which choose among the entities of an accessory and
// the settings of genes that require them.
type Parts struct {
	Head, Body []string
	Hung       []Prop
	Tags       []string
}

// Prop is an entity hung from a joint of the body or the head.
type Prop struct {
	Entity, Joint string
}

// pickedAccessory is the accessory a gene picks, with the template it picked
// it from.
type pickedAccessory struct {
	gene      string
	template  *genes.AccessoryTemplate
	accessory *genes.Accessory
}

// DrawnParts are the entities a dressed portrait draws: what the accessory
// genes of its DNA pick, and in place of a gene's, or beside them, what its
// portrait modifiers add. A gene the DNA gives of the clothes the game
// dresses a character in itself is left out, as the game leaves it, where no
// modifier adds it. A gene that picks an accessory that draws nothing, such
// as no hair, draws nothing; one that picks an accessory that is not there is
// reported.
//
// Every accessory is picked before any is drawn, since the tags they and
// their templates set decide which entity of each is drawn.
func DrawnParts(all *genes.Genes, accessories database.Table[genes.Accessory], dressed genes.Dressed, sex genes.Sex) (drawn Parts, diagnostics report.Diagnostics) {
	var picked []pickedAccessory

	pick := func(key string, gene *genes.AccessoryGene, templateName string, strength float64, named string) {
		templates := gene.TemplatesByIndex()
		if len(templates) == 0 {
			return
		}

		template := &templates[0]
		if chosen, ok := gene.Template(templateName); ok {
			template = chosen
		}

		// A weight of a template can name several accessories, which are drawn
		// together, as Crusader Kings 3 draws a hood with a coat.
		names := []string{named}
		if named == "" {
			choice, ok := template.For(sex).Pick(strength)
			if !ok {
				return
			}

			names = choice.Accessories()
		}

		for _, name := range names {
			if name == EmptyAccessory {
				continue
			}

			accessory, ok := accessories.Get(name)
			if !ok {
				diagnostics = append(diagnostics, warning(gene.Origin(), "accessory gene "+key, "there is no portrait accessory %s; drawn without it", name))

				continue
			}

			picked = append(picked, pickedAccessory{gene: key, template: template, accessory: accessory})
		}
	}

	for key, gene := range DNAAccessoryGenes(all) {
		if added, ok := dressed.Accessory(key); ok {
			pick(key, gene, added.Template, added.Strength, added.Accessory)

			continue
		}

		if Clothing(all, key) {
			continue
		}

		// A special gene the DNA does not give draws nothing, as the game
		// draws no hair for a Crusader Kings 3 character whose DNA has none.
		allele, given := dressed.DNA.Dominant(key)
		if !given && !all.AccessoryGenes.Has(key) {
			continue
		}

		pick(key, gene, allele.Template, allele.Strength(), "")
	}

	// The genes the modifiers add that no DNA gives, such as the clothes,
	// each once, as its last addition has it.
	var added []string

	for _, gene := range dressed.Added {
		if gene.Kind == "accessory" && !all.AccessoryGenes.Has(gene.Gene) && !slices.Contains(added, gene.Gene) {
			added = append(added, gene.Gene)
		}
	}

	for _, key := range added {
		gene, ok := all.SpecialAccessoryGenes.Get(key)
		if !ok {
			diagnostics = append(diagnostics, warning(database.Origin{}, "accessory gene "+key, "a portrait modifier adds a gene that is not there; drawn without it"))

			continue
		}

		last, _ := dressed.Accessory(key)
		pick(key, gene, last.Template, last.Strength, last.Accessory)
	}

	for _, accessory := range picked {
		drawn.Tags = appendNew(drawn.Tags, accessory.template.SetTags...)
		drawn.Tags = appendNew(drawn.Tags, accessory.accessory.SetTags...)
	}

	for _, accessory := range picked {
		chosen, ok := accessory.accessory.Choose(drawn.Tags)

		switch {
		case !ok || chosen.Entity == "":
		case chosen.Node != "":
			drawn.Hung = append(drawn.Hung, Prop{Entity: chosen.Entity, Joint: chosen.Node})
		case chosen.SharedPoseEntity == HeadPart:
			drawn.Head = append(drawn.Head, chosen.Entity)
		case chosen.SharedPoseEntity == TorsoPart:
			drawn.Body = append(drawn.Body, chosen.Entity)
		}
	}

	return drawn, diagnostics
}

// An animation variant can give the portrait props to hold, such as a sabre
// or a pipe, through the portrait modifiers it names:
//
//	saber_pop_idle = {
//		animation = { head = "idle_head_pop_saber" torso = "idle_body_saber" }
//		portrait_modifier = { animations_props = saber_attachment }
//	}
//
// A modifier sets a template of an accessory gene, props, which picks a
// portrait accessory, which draws an entity hung from a joint or posed with
// the head.

// PropParts are the props the portrait modifiers of an animation variant
// give a sex: those posed with the head, and those hung from a joint. A
// modifier, gene, template or accessory that is not there, and a prop posed
// with anything but the head, are reported and left out.
func PropParts(modifiers database.Table[genes.ModifierGroup], all *genes.Genes, accessories database.Table[genes.Accessory], choices []genes.ModifierChoice, sex genes.Sex) (played Parts, diagnostics report.Diagnostics) {
	problem := func(origin database.Origin, subject, format string, args ...any) {
		diagnostics = append(diagnostics, warning(origin, subject, format+"; drawn without it", args...))
	}

	for _, choice := range choices {
		subject := "portrait modifier " + choice.Group + " " + choice.Modifier

		group, ok := modifiers.Get(choice.Group)
		if !ok {
			problem(database.Origin{}, subject, "there is no portrait modifier group %s", choice.Group)

			continue
		}

		modifier, ok := group.Modifier(choice.Modifier)
		if !ok {
			problem(group.Origin(), subject, "there is no portrait modifier %s in %s", choice.Modifier, choice.Group)

			continue
		}

		for _, change := range modifier.Genes {
			// Only accessories are props; a morph a modifier changes is
			// part of the face rather than something held.
			if change.Kind != "accessory" {
				continue
			}

			names, ok := propAccessories(all, change, sex)
			if !ok {
				problem(group.Origin(), subject, "accessory gene %s has no template %s", change.Gene, change.Template)

				continue
			}

			for _, name := range names {
				if name == "" || name == EmptyAccessory {
					continue
				}

				accessory, ok := accessories.Get(name)
				if !ok {
					problem(group.Origin(), subject, "there is no portrait accessory %s", name)

					continue
				}

				chosen, ok := accessory.Choose(nil)
				switch {
				case !ok || chosen.Entity == "":
					continue
				case chosen.Node != "":
					played.Hung = append(played.Hung, Prop{Entity: chosen.Entity, Joint: chosen.Node})
				case chosen.SharedPoseEntity == HeadPart:
					played.Head = append(played.Head, chosen.Entity)
				default:
					problem(group.Origin(), subject, "%s is posed with the %s, which only the head's parts are", chosen.Entity, chosen.SharedPoseEntity)
				}
			}
		}
	}

	return played, diagnostics
}

// propAccessories are the portrait accessories a modifier of an accessory
// gene draws for a sex: the one it names, or those its template picks at its
// strength, which can be several drawn together.
func propAccessories(all *genes.Genes, change genes.GeneModifier, sex genes.Sex) ([]string, bool) {
	if change.Accessory != "" {
		return []string{change.Accessory}, true
	}

	gene, ok := all.AccessoryGene(change.Gene)
	if !ok {
		return nil, false
	}

	template, ok := gene.Template(change.Template)
	if !ok {
		return nil, false
	}

	choice, ok := template.For(sex).Pick(change.Strength())
	if !ok {
		return nil, true
	}

	return choice.Accessories(), true
}

// appendNew appends the values not in a list already.
func appendNew(list []string, values ...string) []string {
	for _, value := range values {
		if !slices.Contains(list, value) {
			list = append(list, value)
		}
	}

	return list
}

// warning is a problem with what a portrait draws, placed where the
// definition it is found in starts, when there is one.
func warning(origin database.Origin, subject, format string, args ...any) report.Diagnostic {
	return report.Diagnostic{
		Severity: report.SeverityWarning,
		Source:   origin.Source,
		Path:     origin.Path,
		Line:     origin.Line,
		Subject:  subject,
		Message:  fmt.Sprintf(format, args...),
	}
}
