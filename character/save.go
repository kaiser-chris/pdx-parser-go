package character

import (
	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/game"
	"github.com/kaiser-chris/pdx-parser-go/genes"
	"github.com/kaiser-chris/pdx-parser-go/report"
)

// CharacterFolder is the folder below a game or mod folder a game keeps the
// DNA of its characters in: common/persistent_dna in Europa Universalis 5,
// whose DNA is written with a priority, and common/dna_data in Victoria 3
// and Crusader Kings 3, and in a game not told apart.
func CharacterFolder(of game.Game) folders.Folder {
	if of == game.EuropaUniversalis5 {
		return genes.FolderPersistentDNA
	}

	return genes.FolderDNA
}

// Saved is the character as the DNA to write in place of original, the DNA
// the file it is saved into has under its key, nil for one new to the file:
// its dominant alleles laid over the original, so that the order of the
// genes, their recessive alleles and any gene the character does not know
// are written back as they were. A DNA new to a file has every gene's
// recessive allele as its dominant one. The priority and tags of a DNA of
// Europa Universalis 5 are kept too, and a new one is given a priority of 1,
// as the game's own have, so that it is written as common/persistent_dna
// holds its DNA.
func (c *Character) Saved(original *genes.DNA, of game.Game) *genes.DNA {
	edited := c.DNA()

	if original == nil {
		if CharacterFolder(of) == genes.FolderPersistentDNA {
			edited.Priority = database.Some(1.0)
		}

		return edited
	}

	shown := make(map[string]genes.Allele, len(edited.Genes))
	for _, gene := range edited.Genes {
		shown[gene.Gene] = gene.Dominant
	}

	merged := &genes.DNA{Enabled: original.Enabled, Priority: original.Priority, Tags: original.Tags}

	for _, gene := range original.Genes {
		if dominant, ok := shown[gene.Gene]; ok {
			gene.Dominant = dominant
			delete(shown, gene.Gene)
		}

		merged.Genes = append(merged.Genes, gene)
	}

	for _, gene := range edited.Genes {
		if _, ok := shown[gene.Gene]; ok {
			merged.Genes = append(merged.Genes, gene)
		}
	}

	return merged
}

// Persistent is a DNA of the character as the game writes it out, with the
// sex and the age it is drawn at, under a key; see genes.WritePersistentDNA.
func (c *Character) Persistent(key string, dna *genes.DNA) string {
	written := *dna
	written.Sex = c.Sex.String()
	written.Age = database.Some(c.At())

	return genes.WritePersistentDNA(key, &written, "\n")
}

// Definition is a DNA as a definition of common/dna_data or
// common/persistent_dna, under a key, with its DNA string of the genes in a
// comment on the line above, as the game's own files have it. What of the DNA
// the string has no place for is said; the string just holds what it can.
//
// The string is only written, never read back: a DNA saved again into its
// file is given a new comment above it, and the comments of earlier saves
// stay where they were, a history of what the DNA was.
func Definition(all *genes.Genes, key string, dna *genes.DNA) (string, report.Diagnostics) {
	text, diagnostics := all.WriteString(dna)

	return "# " + text + "\n" + genes.WriteDNA(key, dna, "\n"), diagnostics
}
