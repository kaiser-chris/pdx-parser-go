package genes

import (
	"strconv"
	"strings"

	"github.com/kaiser-chris/pdx-parser-go/database"
)

// WriteDNA writes a DNA under a key the way the files of common/dna_data hold
// one, which ReadDNA reads back as the same genes:
//
//	dna_abraham_lincoln = {
//	    portrait_info = {
//	        genes = {
//	            hair_color = { 3 248 3 248 }
//	            gene_cheek_fat = { "cheek_fat" 155 "cheek_fat" 139 }
//	        }
//	    }
//	    enabled = yes
//	}
//
// The genes are written in the order the DNA has them, each with its dominant
// allele and then its recessive one: two numbers for a colour gene, which
// names no template, and a template and a strength for any other. The DNA
// string of a DNA given as one is not written, nor what only a DNA the game
// writes out has, such as its age; the genes are what a definition of
// common/dna_data holds.
//
// A DNA with a priority or tags is written as Europa Universalis 5's
// common/persistent_dna holds one: the priority and the tags first, and no
// enabled, which its files never write:
//
//	magnus_eriksson = {
//	    priority = 1
//	    tags = { swe_magnus_eriksson }
//	    portrait_info = { ... }
//	}
//
// lineBreak ends every line, "\n" or "\r\n", so that a definition put into a
// file matches the lines around it. The definition ends with its closing
// brace, without a line break after it.
func WriteDNA(key string, dna *DNA, lineBreak string) string {
	var out strings.Builder

	line := func(depth int, text string) {
		out.WriteString(strings.Repeat("    ", depth))
		out.WriteString(text)
		out.WriteString(lineBreak)
	}

	line(0, key+" = {")

	persistent := dna != nil && (dna.Priority.Set || len(dna.Tags) > 0)
	if persistent {
		if dna.Priority.Set {
			line(1, keyPriority+" = "+strconv.FormatFloat(dna.Priority.Value, 'f', -1, 64))
		}

		if len(dna.Tags) > 0 {
			line(1, keyTags+" = { "+strings.Join(dna.Tags, " ")+" }")
		}
	}

	line(1, keyPortraitInfo+" = {")
	line(2, keyGenes+" = {")

	if dna != nil {
		for _, gene := range dna.Genes {
			line(3, gene.Gene+" = { "+writeAllele(gene.Dominant, gene.Colour)+" "+writeAllele(gene.Recessive, gene.Colour)+" }")
		}
	}

	line(2, "}")
	line(1, "}")

	if !persistent {
		enabled := "yes"
		if dna != nil && !dna.Enabled {
			enabled = "no"
		}

		line(1, keyEnabled+" = "+enabled)
	}
	out.WriteString("}")

	return out.String()
}

// WritePersistentDNA writes a DNA under a key the way the game writes one out,
// as its portrait editor's persistent DNA, which ReadDNA reads back as the
// same genes, sex, age and numbers:
//
//	dna_identifier={
//	    type=male
//	    id=0
//	    age=0.355000
//	    genes={
//	        hair_color={ 3 248 3 248 }
//	        gene_cheek_fat={ "cheek_fat" 155 "cheek_fat" 139 }
//	    }
//	    entity={ 0 0 }
//	}
//
// It is written as the game writes it, without spaces around the equals
// signs. A DNA that does not say its sex is written as male, the first the
// game knows, one without an ID as 0, and one without an age as 0, which the
// game takes as the youngest; the age has six decimals, as the game gives
// it. The random seed is written only when the DNA has one. The entity is
// always { 0 0 }, the default, as the game's own files have it.
//
// lineBreak ends every line, as for WriteDNA.
func WritePersistentDNA(key string, dna *DNA, lineBreak string) string {
	var out strings.Builder

	line := func(depth int, text string) {
		out.WriteString(strings.Repeat("    ", depth))
		out.WriteString(text)
		out.WriteString(lineBreak)
	}

	if dna == nil {
		dna = &DNA{}
	}

	sex := dna.Sex
	if sex == "" {
		sex = sexKeys[Male]
	}

	id := dna.ID
	if id == "" {
		id = "0"
	}

	line(0, key+"={")
	line(1, keyType+"="+sex)
	line(1, keyID+"="+id)

	if dna.RandomSeed != "" {
		line(1, keyRandomSeed+"="+dna.RandomSeed)
	}

	line(1, keyAge+"="+strconv.FormatFloat(dna.Age.Value, 'f', 6, 64))
	line(1, keyGenes+"={")

	for _, gene := range dna.Genes {
		line(2, gene.Gene+"={ "+writeAllele(gene.Dominant, gene.Colour)+" "+writeAllele(gene.Recessive, gene.Colour)+" }")
	}

	line(1, "}")
	line(1, keyEntity+"={ 0 0 }")
	out.WriteString("}")

	return out.String()
}

// writeAllele writes one allele: a place in a palette for a colour gene, or a
// template and its strength for any other, as GeneValue.Colour says; the
// game writes an allele of no template beside one that has a template as an
// empty one, "" 0.
func writeAllele(a Allele, colour bool) string {
	if colour {
		return strconv.Itoa(a.Value) + " " + strconv.Itoa(a.Second)
	}

	return `"` + a.Template + `" ` + strconv.Itoa(a.Value)
}

// WriteModifier writes a portrait modifier the way the files of
// gfx/portraits/portrait_modifiers hold one, which ReadModifiers reads back as
// the same changes of the genes, written at the top, as a member of no group
// yet:
//
//	european_agitator_clothes = {
//		dna_modifiers = {
//			accessory = {
//				mode = add
//				gene = outfits
//				template = european_outfits_agitator
//				range = { 0 1 }
//			}
//		}
//		weight = {
//			base = 0
//		}
//	}
//
// weight is the weight as script, from its key to its closing brace, such as
// the text of the modifier's Weight.Source, which the package keeps as it is
// written rather than reading; it is written as it is, its lines indented as
// they were below its first, and nothing is written for none. Lines end with
// "\n" and are indented by tabs, which script.PutMember turns into the line
// breaks and the indentation of the file the modifier is put into.
func WriteModifier(modifier *PortraitModifier, weight string) string {
	var out strings.Builder

	line := func(depth int, text string) {
		out.WriteString(strings.Repeat("\t", depth))
		out.WriteString(text)
		out.WriteString("\n")
	}

	line(0, modifier.Name+" = {")

	if len(modifier.Genes) > 0 {
		line(1, keyDNAModifiers+" = {")

		for _, gene := range modifier.Genes {
			line(2, gene.Kind+" = {")

			for _, field := range geneModifierFields(gene) {
				line(3, field)
			}

			line(2, "}")
		}

		line(1, "}")
	}

	if len(modifier.OutfitTags) > 0 {
		line(1, keyOutfitTags+" = { "+strings.Join(modifier.OutfitTags, " ")+" }")
	}

	if flag, ok := modifier.RequireOutfitTags.Get(); ok {
		line(1, keyRequireOutfitTags+" = "+yesNo(flag))
	}

	if flag, ok := modifier.IgnoreOutfitTags.Get(); ok {
		line(1, keyIgnoreOutfitTags+" = "+yesNo(flag))
	}

	if weight = strings.TrimSpace(strings.ReplaceAll(weight, "\r\n", "\n")); weight != "" {
		for _, text := range strings.Split(dedented(weight), "\n") {
			if strings.TrimSpace(text) == "" {
				out.WriteString("\n")
			} else {
				line(1, text)
			}
		}
	}

	out.WriteString("}")

	return out.String()
}

// WriteModifierGroup writes a group of portrait modifiers the way the files of
// gfx/portraits/portrait_modifiers hold one, which ReadModifiers reads back as
// the same group: its settings, those the group gives, and then its
// modifiers, a blank line apart, each written by WriteModifier with the
// weight weights gives it. It ends with its closing brace, as WriteModifier.
func WriteModifierGroup(group *ModifierGroup, weights func(*PortraitModifier) string) string {
	var out strings.Builder

	out.WriteString(group.Key + " = {\n")

	setting := func(key, value string) {
		if value != "" {
			out.WriteString("\t" + key + " = " + value + "\n")
		}
	}

	setting(keyUsage, group.Usage)
	setting(keySelectionBehavior, group.SelectionBehavior)
	setting(keyFallback, group.Fallback)

	if priority, ok := group.Priority.Get(); ok {
		setting(keyPriority, strconv.FormatFloat(priority, 'f', -1, 64))
	}

	if gruesome, ok := group.Gruesome.Get(); ok {
		setting(keyGruesome, yesNo(gruesome))
	}

	if position, ok := group.InterfacePosition.Get(); ok {
		setting(keyInterfacePosition, strconv.FormatFloat(position, 'f', -1, 64))
	}

	for index := range group.Modifiers {
		modifier := &group.Modifiers[index]

		out.WriteString("\n")

		for _, text := range strings.Split(WriteModifier(modifier, weights(modifier)), "\n") {
			if text != "" {
				out.WriteString("\t" + text)
			}

			out.WriteString("\n")
		}
	}

	out.WriteString("}")

	return out.String()
}

// geneModifierFields are the fields of a change of a gene, in the order the
// games' files write them.
func geneModifierFields(gene GeneModifier) []string {
	var fields []string

	text := func(key, value string) {
		if value != "" {
			fields = append(fields, key+" = "+value)
		}
	}

	number := func(key string, value database.Opt[float64]) {
		if value.Set {
			fields = append(fields, key+" = "+strconv.FormatFloat(value.Value, 'f', -1, 64))
		}
	}

	text(keyMode, gene.Mode)
	text(keyGene, gene.Gene)
	text(keyTemplate, gene.Template)
	number(keyValue, gene.Value)

	// A script value is written as it is in its file, its lines indented as
	// they were below its first. A file that can no longer be read, as when
	// it has changed since, leaves it out, as a weight of none is.
	if span, ok := gene.ValueScript.Get(); ok {
		if script, err := span.Text(); err == nil {
			fields = append(fields, strings.Split(dedented(strings.ReplaceAll(strings.TrimSpace(script), "\r\n", "\n")), "\n")...)
		}
	}

	if spread, ok := gene.Range.Get(); ok {
		fields = append(fields, keyRange+" = { "+strconv.FormatFloat(spread.Min, 'f', -1, 64)+" "+strconv.FormatFloat(spread.Max, 'f', -1, 64)+" }")
	}

	text(keyAccessory, gene.Accessory)
	number(keyX, gene.X)
	number(keyY, gene.Y)
	text(keyType, gene.Type)

	return fields
}

// dedented takes from every line of text after its first the indentation its
// last line has, which a block's closing brace has where it is written, so
// that a block cut from a file is indented from its first line as it was in
// the file.
func dedented(text string) string {
	lines := strings.Split(text, "\n")
	last := lines[len(lines)-1]
	indent := last[:len(last)-len(strings.TrimLeft(last, " \t"))]

	for index := 1; index < len(lines); index++ {
		lines[index] = strings.TrimPrefix(lines[index], indent)
	}

	return strings.Join(lines, "\n")
}

// yesNo writes a flag as the games do.
func yesNo(flag bool) string {
	if flag {
		return "yes"
	}

	return "no"
}
