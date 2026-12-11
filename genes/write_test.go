package genes

import (
	"slices"
	"strings"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/internal/gametest"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

var dnaFile = folders.File{Relative: "common/dna_data/test.txt", Path: "test.txt", Source: "test"}

// readBack reads a written DNA again, and fails on anything worth a warning.
func readBack(t *testing.T, written, key string) *DNA {
	t.Helper()

	document := script.Parse(written)
	for _, warning := range document.Warnings {
		t.Errorf("parse: %s", warning)
	}

	collector := &report.Collector{}
	table := ReadDNA(document, dnaFile, collector)

	for _, diagnostic := range collector.Diagnostics {
		t.Errorf("read: %s", diagnostic)
	}

	dna, ok := table.Get(key)
	if !ok {
		t.Fatalf("%s is not in\n%s", key, written)
	}

	return dna
}

// A written DNA is read back as the same genes, colours, morphs and
// accessories alike, in the same order, as the game writes them.
func TestWriteDNA(t *testing.T) {
	dna := &DNA{Enabled: true, Genes: []GeneValue{
		{Gene: "hair_color", Colour: true, Dominant: Allele{Value: 3, Second: 248}, Recessive: Allele{Value: 4, Second: 247}},
		{Gene: "gene_cheek_fat", Dominant: Allele{Template: "cheek_fat", Value: 155}, Recessive: Allele{Template: "cheek_fat", Value: 139}},
		{Gene: "hairstyles", Dominant: Allele{Template: "historical_hairstyles"}, Recessive: Allele{Template: "european_hairstyles", Value: 214}},
		{Gene: "gene_shrink_body", Dominant: Allele{Template: "shrink_all", Value: 255}},
	}}

	written := WriteDNA("dna_test", dna, "\n")

	want := `dna_test = {
    portrait_info = {
        genes = {
            hair_color = { 3 248 4 247 }
            gene_cheek_fat = { "cheek_fat" 155 "cheek_fat" 139 }
            hairstyles = { "historical_hairstyles" 0 "european_hairstyles" 214 }
            gene_shrink_body = { "shrink_all" 255 "" 0 }
        }
    }
    enabled = yes
}`
	if written != want {
		t.Errorf("written\n%s\nwant\n%s", written, want)
	}

	read := readBack(t, written, "dna_test")
	if !read.Enabled || !slices.Equal(read.Genes, dna.Genes) {
		t.Errorf("read back %+v, want %+v", read.Genes, dna.Genes)
	}

	// A DNA the game does not use says so, and the lines end as asked.
	dna.Enabled = false

	written = WriteDNA("dna_test", dna, "\r\n")
	if !strings.Contains(written, "enabled = no\r\n") || strings.Count(written, "\n") != strings.Count(written, "\r\n") {
		t.Errorf("written with \r\n and disabled:\n%q", written)
	}

	if readBack(t, written, "dna_test").Enabled {
		t.Error("a disabled DNA is read back as enabled")
	}

	// No DNA at all is a definition of no genes.
	if read := readBack(t, WriteDNA("dna_empty", nil, "\n"), "dna_empty"); len(read.Genes) != 0 || !read.Enabled {
		t.Errorf("an empty DNA is read back as %+v", read)
	}
}

// Every DNA of an installed game, written again, is read back as the genes it
// had.
func TestWriteInstalledDNA(t *testing.T) {
	gametest.Each(t, func(t *testing.T, _ gametest.Game, sources []folders.Source) {
		table, _ := LoadDNA(folders.Open(sources))

		count := 0

		for _, dna := range table.All() {
			if dna.String != "" || len(dna.Genes) == 0 {
				continue
			}

			read := readBack(t, WriteDNA(dna.Key, dna, "\n"), dna.Key)
			if !slices.Equal(read.Genes, dna.Genes) || read.Enabled != dna.Enabled || read.Priority != dna.Priority || !slices.Equal(read.Tags, dna.Tags) {
				for index := range min(len(read.Genes), len(dna.Genes)) {
					if read.Genes[index] != dna.Genes[index] {
						t.Errorf("%s: %+v read back as %+v", dna.Key, dna.Genes[index], read.Genes[index])

						break
					}
				}

				t.Errorf("%s read back differently: %d genes, %d read, enabled %v %v", dna.Key, len(dna.Genes), len(read.Genes), dna.Enabled, read.Enabled)
			}

			count++
		}

		t.Logf("%d DNA written and read back", count)
	})
}

// A DNA with a priority and tags is written as Europa Universalis 5's
// persistent DNA holds one, without enabled, and reads back the same.
func TestWritePersistentShape(t *testing.T) {
	dna := &DNA{
		Enabled:  true,
		Priority: database.Some(1.0),
		Tags:     []string{"swe_magnus_eriksson"},
		Genes:    []GeneValue{{Gene: "hair_color", Colour: true, Dominant: Allele{Value: 62, Second: 59}, Recessive: Allele{Value: 203, Second: 6}}},
	}

	written := WriteDNA("magnus_eriksson", dna, "\n")

	if !strings.Contains(written, "priority = 1\n") || !strings.Contains(written, "tags = { swe_magnus_eriksson }\n") || strings.Contains(written, "enabled") {
		t.Errorf("written:\n%s", written)
	}

	collector := &report.Collector{}
	read, ok := ReadDNA(script.Parse(written), dnaFile, collector).Get("magnus_eriksson")

	if !ok || len(collector.Diagnostics) > 0 || read.Priority != dna.Priority || !slices.Equal(read.Tags, dna.Tags) || len(read.Genes) != 1 || read.Genes[0] != dna.Genes[0] {
		t.Errorf("read back %+v, %v", read, collector.Diagnostics)
	}
}

// A written group of portrait modifiers is read back as the same settings and
// the same changes of the genes, with each weight as it was given.
func TestWriteModifierGroup(t *testing.T) {
	group := &ModifierGroup{
		Definition:        database.Definition{Key: "manaflow_auras"},
		Usage:             "game",
		SelectionBehavior: "weighted_random",
		Fallback:          "glow",
		Priority:          database.Some(2.5),
		Gruesome:          database.Some(false),
		Modifiers: []PortraitModifier{
			{
				Name: "glow",
				Genes: []GeneModifier{
					{Kind: keyAccessory, Mode: "add", Gene: "outfits", Template: "european_outfits_agitator", Range: database.Some(Range{Min: 0, Max: 1}), Type: "male"},
					{Kind: keyMorph, Mode: "modify", Gene: "gene_height", Template: "normal_height", Value: database.Some(0.25)},
					{Kind: keyColor, Mode: "replace", Gene: "hair_color", X: database.Some(0.1), Y: database.Some(0.9)},
				},
				OutfitTags:       []string{"no_clothes"},
				IgnoreOutfitTags: database.Some(true),
			},
			{Name: "nothing"},
		},
	}

	weights := map[string]string{
		"glow": "weight = {\n\t\t\t# TODO: decide\n\t\t\tbase = 0\n\n\t\t\tmodifier = { add = 10 is_female = no }\n\t\t}",
	}

	written := WriteModifierGroup(group, func(modifier *PortraitModifier) string { return weights[modifier.Name] })

	document := script.Parse(written)
	for _, warning := range document.Warnings {
		t.Errorf("parse: %s", warning)
	}

	collector := &report.Collector{}
	table := ReadModifiers(document, testFile, collector)

	for _, diagnostic := range collector.Diagnostics {
		t.Errorf("read: %s", diagnostic)
	}

	read, ok := table.Get("manaflow_auras")
	if !ok {
		t.Fatalf("the group is not in\n%s", written)
	}

	if read.Usage != group.Usage || read.SelectionBehavior != group.SelectionBehavior || read.Fallback != group.Fallback || read.Priority != group.Priority || read.Gruesome != group.Gruesome {
		t.Errorf("settings %+v, want those of %+v", read, group)
	}

	if len(read.Modifiers) != 2 {
		t.Fatalf("%d modifiers, want 2 in\n%s", len(read.Modifiers), written)
	}

	glow := read.Modifiers[0]
	if !slices.Equal(glow.Genes, group.Modifiers[0].Genes) || !slices.Equal(glow.OutfitTags, []string{"no_clothes"}) || glow.IgnoreOutfitTags != database.Some(true) {
		t.Errorf("glow %+v, want %+v", glow, group.Modifiers[0])
	}

	weight, ok := glow.Weight.Get()
	if !ok || weight.Base != database.Some(0.0) || weight.Conditions != 1 {
		t.Errorf("weight %+v, want base 0 and one condition", glow.Weight)
	}

	// The weight is indented from its first line as it was, and its comment
	// and blank line are kept.
	if !strings.Contains(written, "\t\tweight = {\n\t\t\t# TODO: decide\n\t\t\tbase = 0\n\n\t\t\tmodifier") {
		t.Errorf("the weight is not as it was given in\n%s", written)
	}

	if read.Modifiers[1].Weight.Set || len(read.Modifiers[1].Genes) != 0 {
		t.Errorf("nothing %+v, want nothing", read.Modifiers[1])
	}
}
