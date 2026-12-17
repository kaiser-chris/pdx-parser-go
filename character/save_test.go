package character

import (
	"strings"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/game"
	"github.com/kaiser-chris/pdx-parser-go/genes"
)

// Europa Universalis 5 keeps its characters in common/persistent_dna, the
// others, and a game not told apart, in common/dna_data.
func TestCharacterFolder(t *testing.T) {
	for of, want := range map[game.Game]string{
		game.Unknown:            genes.FolderDNA.Path,
		game.Victoria3:          genes.FolderDNA.Path,
		game.EuropaUniversalis5: genes.FolderPersistentDNA.Path,
		game.CrusaderKings3:     genes.FolderDNA.Path,
	} {
		if got := CharacterFolder(of).Path; got != want {
			t.Errorf("CharacterFolder(%v) = %q, want %q", of, got, want)
		}
	}
}

// A DNA saved over the one in a file keeps the order of its genes, their
// recessive alleles, a gene the character does not know, and its priority
// and tags, and takes the character's dominant alleles; one new to a file is
// the character's own, given a priority where the game keeps persistent DNA.
func TestSaved(t *testing.T) {
	c := New(characterGenes(t), genes.Male, dnaOf(map[string]genes.Allele{
		"gene_chin": {Template: "chin_back", Value: 200},
	}))

	original := &genes.DNA{Enabled: true, Priority: database.Some(5.0), Tags: []string{"kept"}, Genes: []genes.GeneValue{
		{Gene: "gene_unknown", Dominant: genes.Allele{Template: "odd", Value: 1}, Recessive: genes.Allele{Template: "odd", Value: 2}},
		{Gene: "gene_chin", Dominant: genes.Allele{Template: "chin_back", Value: 10}, Recessive: genes.Allele{Template: "chin_back", Value: 30}},
	}}

	saved := c.Saved(original, game.Victoria3)

	if len(saved.Genes) < 3 || saved.Genes[0].Gene != "gene_unknown" || saved.Genes[1].Gene != "gene_chin" {
		t.Fatalf("saved genes %+v, want the original's first, in their order", saved.Genes)
	}

	chin := saved.Genes[1]
	if chin.Dominant.Value != 200 || chin.Recessive.Value != 30 {
		t.Errorf("the chin is saved as %+v, want the character's dominant and the file's recessive", chin)
	}

	if priority, ok := saved.Priority.Get(); !ok || priority != 5 || len(saved.Tags) != 1 {
		t.Errorf("priority %v, tags %v; want the original's", saved.Priority, saved.Tags)
	}

	if _, ok := c.Saved(nil, game.Victoria3).Priority.Get(); ok {
		t.Error("a new DNA of Victoria 3 is given a priority")
	}

	if priority, ok := c.Saved(nil, game.EuropaUniversalis5).Priority.Get(); !ok || priority != 1 {
		t.Errorf("a new DNA of Europa Universalis 5 has a priority of %v, want 1", priority)
	}
}

// A definition has its DNA string in a comment above it, and the persistent
// DNA the sex and age the character is drawn at.
func TestDefinitionAndPersistent(t *testing.T) {
	all := characterGenes(t)
	c := New(all, genes.Female, dnaOf(nil))
	c.Age = 50

	definition, _ := Definition(all, "dna_test", c.DNA())
	if lines := strings.Split(definition, "\n"); len(lines) < 2 || !strings.HasPrefix(lines[0], "# ") || !strings.HasPrefix(lines[1], "dna_test") {
		t.Errorf("definition starts %q", definition)
	}

	persistent := c.Persistent("dna_test", c.DNA())
	if !strings.Contains(persistent, "female") || !strings.Contains(persistent, "0.500000") {
		t.Errorf("persistent DNA %q, want a woman of 50", persistent)
	}
}
