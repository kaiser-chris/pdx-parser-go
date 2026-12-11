package victoria3

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/genes"
	"github.com/kaiser-chris/pdx-parser-go/internal/gametest"
	"github.com/kaiser-chris/pdx-parser-go/portrait"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// shippedPortraitProblems are the mistakes in Victoria 3's portrait files
// that the packages rightly report.
var shippedPortraitProblems = []gametest.Known{
	// A beard and a belt are defined twice in the same gene.
	{File: "03_genes_accessories_beards.txt", Fragment: "template beard_henry_fane is given more than once"},
	{File: "97_genes_accessories_clothes.txt", Fragment: "template sash_belt_power_bloc_ideological is given more than once"},

	// A point of a curve written { 0 0.0.0 }.
	{File: "01_genes_morph.txt", Fragment: "a point of curve should be two numbers, found a list"},

	// slavic_top_layer writes male = male, and a boy the same as that man.
	{File: "97_genes_accessories_clothes.txt", Fragment: "male is the same as male, which is not given"},
	{File: "97_genes_accessories_clothes.txt", Fragment: "boy is the same as male, which is not given"},
}

// TestLoadInstalledPortraits reads everything a portrait of a real Victoria 3
// is made of, which loads without a warning or a field the packages do not
// read, but for the mistakes in its files, and puts a portrait together.
func TestLoadInstalledPortraits(t *testing.T) {
	sources := gametest.Sources(t, gametest.Victoria3)
	set := folders.Open(sources)

	assembly, diagnostics := LoadAssembly(set)

	for _, group := range AssemblyGroups {
		if entities, ok := assembly.For(group); !ok || entities.Head == "" || entities.Torso == "" {
			t.Errorf("%s is drawn with %+v", group, entities)
		}
	}

	if head, ok := assembly.Attachment("head", assembly.RootEntity()); !ok || len(head.Joints) == 0 || assembly.Root != "torso" {
		t.Errorf("the head is attached to the %s by %+v", assembly.Root, head)
	}

	_, more := portrait.LoadEnvironments(set)
	diagnostics = append(diagnostics, more...)
	_, more = portrait.LoadCameras(set)
	diagnostics = append(diagnostics, more...)
	_, more = portrait.LoadSettings(set)
	diagnostics = append(diagnostics, more...)

	loaded := genes.Load(set)
	diagnostics = append(diagnostics, loaded.Diagnostics...)
	_, more = genes.LoadDNA(set)
	diagnostics = append(diagnostics, more...)
	accessories, more := genes.LoadAccessories(set)
	diagnostics = append(diagnostics, more...)
	_, more = genes.LoadAnimations(set)
	diagnostics = append(diagnostics, more...)
	_, more = genes.LoadModifiers(set)
	diagnostics = append(diagnostics, more...)
	_, more = genes.LoadEthnicities(set)
	diagnostics = append(diagnostics, more...)

	gametest.CheckClean(t, len(sources) == 1, diagnostics, shippedPortraitProblems)

	eyes, ok := accessories.Get("male_eyes_normal")
	if !ok {
		t.Fatal("no male_eyes_normal")
	}

	if chosen, ok := eyes.Choose(nil); !ok || chosen.Entity != "male_eyes_entity" || chosen.SharedPoseEntity != "head" {
		t.Errorf("the eyes draw %+v", chosen)
	}
}

// The neutral preview of ethnicity_template is the DNA the game's portrait
// editor writes out for it, which testdata holds, gene for gene. A gene the
// game has added since the DNA was written is only logged, and the genes are
// in the order the game defines them, which a DNA string depends on.
func TestInstalledEthnicityPreview(t *testing.T) {
	set := folders.Open(gametest.Sources(t, gametest.Victoria3))

	loaded := genes.Load(set)
	table, _ := genes.LoadEthnicities(set)

	template, err := genes.Flatten(table, "ethnicity_template")
	if err != nil {
		t.Fatal(err)
	}

	preview := loaded.Preview(template, genes.PreviewNeutral)

	data, err := os.ReadFile(filepath.Join("testdata", "ethnicity_template_dna.txt"))
	if err != nil {
		t.Fatal(err)
	}

	collector := &report.Collector{}
	written := genes.ReadDNA(script.Parse(string(data)), folders.File{Relative: "ethnicity_template_dna.txt", Path: "testdata/ethnicity_template_dna.txt", Source: "game"}, collector)

	for _, diagnostic := range collector.Diagnostics {
		t.Errorf("the written DNA should read cleanly: %s", diagnostic)
	}

	want, _ := written.Get("TODO_choose_portait_key")
	if want == nil || want.Sex != "male" || len(want.Genes) == 0 {
		t.Fatalf("the written DNA reads as %+v", want)
	}

	at := 0

	for _, value := range preview.Genes {
		if at < len(want.Genes) && want.Genes[at].Gene == value.Gene {
			if value != want.Genes[at] {
				t.Errorf("gene %s: the preview has %+v, the written DNA %+v", value.Gene, value, want.Genes[at])
			}

			at++

			continue
		}

		t.Logf("gene %s is not in the written DNA; the game has added it since", value.Gene)
	}

	if at != len(want.Genes) {
		t.Errorf("the preview gives %d of the %d genes of the written DNA in their order; the first it does not is %s", at, len(want.Genes), want.Genes[at].Gene)
	}
}
