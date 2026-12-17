package character

import (
	"iter"
	"slices"

	"github.com/kaiser-chris/pdx-parser-go/genes"
)

// The accessory genes of the games are not all alike, though their files
// write them alike: some are part of a character, which a DNA gives, and some
// are what the game dresses a character in, which it decides itself.

// headParts are the genes of the parts of the head: the eyes, the eyelashes
// and the teeth. The games give most of them a single template, or several
// that draw the same part, as Europa Universalis 5's eyes do for its dark and
// light eyes.
var headParts = []string{"eye_accessory", "eye_lashes_accessory", "eyelashes_accessory", "teeth_accessory", "eyes", "mouth_inside"}

// EveryHeadHas reports whether an accessory gene, by its key, is a part of the
// head every character has, such as the eyes and the teeth, which nobody
// making a character picks.
func EveryHeadHas(gene string) bool {
	return slices.Contains(headParts, gene)
}

// FixedPart reports whether an accessory gene is a part of the head whose
// templates all draw the same, for every sex, so that there is nothing to
// choose. A mod that adds eyes of its own beside the game's makes them a
// choice.
func FixedPart(gene *genes.AccessoryGene) bool {
	if !EveryHeadHas(gene.Key) {
		return false
	}

	for _, template := range gene.Templates[min(1, len(gene.Templates)):] {
		for _, sex := range genes.Sexes {
			if !slices.Equal(template.For(sex).Choices, gene.Templates[0].For(sex).Choices) {
				return false
			}
		}
	}

	return true
}

// Clothing reports whether an accessory gene is one of the clothes the game
// dresses a character in itself, such as headwear or clothes: a gene of the
// same key as one of its special genes. A DNA can give one, as Europa
// Universalis 5's DLC makes ordinary genes of headwear and clothes, but the
// game draws its own and ignores the DNA's, so a portrait is drawn without
// them unless a portrait modifier adds them.
//
// Hair and beards are not clothes, though Crusader Kings 3 makes special
// genes of them: a DNA gives them, the ruler designer saves the ones picked
// in it, and the portrait modifiers of the game only change them.
func Clothing(all *genes.Genes, key string) bool {
	gene, ok := all.SpecialAccessoryGenes.Get(key)

	return ok && !bodily(gene)
}

// bodilyGroups are the groups of special accessory genes that are part of a
// character rather than what it wears: Crusader Kings 3's hairstyles and
// beards. Victoria 3 and Europa Universalis 5 make ordinary genes of their
// hair and put no special gene in a group.
var bodilyGroups = []string{"hair", "beard"}

// bodily reports whether an accessory gene is part of a character.
func bodily(gene *genes.AccessoryGene) bool {
	return slices.Contains(bodilyGroups, gene.Group)
}

// DNAAccessoryGenes are the accessory genes a DNA shapes a character with,
// by their keys: the ordinary ones, then the special ones that are part of a
// character, such as Crusader Kings 3's hair, where no ordinary gene has
// their key.
func DNAAccessoryGenes(all *genes.Genes) iter.Seq2[string, *genes.AccessoryGene] {
	return func(yield func(string, *genes.AccessoryGene) bool) {
		for key, gene := range all.AccessoryGenes.All() {
			if !yield(key, gene) {
				return
			}
		}

		for key, gene := range all.SpecialAccessoryGenes.All() {
			if bodily(gene) && !all.AccessoryGenes.Has(key) && !yield(key, gene) {
				return
			}
		}
	}
}
