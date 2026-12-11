package genes

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/internal/gametest"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// logDiagnostics logs the warnings and the unknown fields of an
// installation. Whether a game's files load cleanly, but for the mistakes in
// them that this package rightly reports and the fields it does not read yet,
// is for the tests of the game's own package, which know them.
func logDiagnostics(t *testing.T, diagnostics report.Diagnostics) {
	t.Helper()

	for _, diagnostic := range diagnostics {
		if diagnostic.Severity >= report.SeverityWarning || strings.Contains(diagnostic.Message, "unknown field") {
			t.Log(diagnostic)
		}
	}
}

// TestLoadInstalledGenes loads the genes of a real installation, whose morph
// genes give their men something to do with age presets that are there.
func TestLoadInstalledGenes(t *testing.T) {
	gametest.Each(t, func(t *testing.T, _ gametest.Game, sources []folders.Source) {
		genes := Load(folders.Open(sources))

		t.Logf("age presets %d, color genes %d, morph genes %d, accessory genes %d, special %d and %d, diagnostics %d",
			genes.AgePresets.Len(), genes.ColorGenes.Len(), genes.MorphGenes.Len(), genes.AccessoryGenes.Len(),
			genes.SpecialMorphGenes.Len(), genes.SpecialAccessoryGenes.Len(), len(genes.Diagnostics))

		if genes.MorphGenes.Len() == 0 || genes.AccessoryGenes.Len() == 0 || genes.AgePresets.Len() == 0 {
			t.Fatal("no genes found")
		}

		logDiagnostics(t, genes.Diagnostics)

		// The strengths of the settings stay numbers. A game can drive a blend
		// shape past its full weight, as Europa Universalis 5 drives the width
		// of the nostrils to 1.2, so they are not held to one.
		for _, gene := range genes.MorphGenes.All() {
			for _, template := range gene.Templates {
				for _, setting := range template.For(Male).Settings {
					for _, strength := range []float64{0, 0.5, 1} {
						if weight := setting.At(strength); math.IsNaN(weight) || math.IsInf(weight, 0) {
							t.Errorf("%s %s: %s at %g is %g", gene.Key, template.Name, setting.Attribute, strength, weight)
						}
					}

					if _, _, ok := genes.Age(setting.Age); setting.Age.Preset != "" && !ok {
						t.Errorf("%s %s: age preset %s not found", gene.Key, template.Name, setting.Age.Preset)
					}
				}
			}
		}
	})
}

// TestLoadInstalledDNA loads the DNA of a real installation, and checks that
// every gene and template it names is one of the genes.
func TestLoadInstalledDNA(t *testing.T) {
	gametest.Each(t, func(t *testing.T, _ gametest.Game, sources []folders.Source) {
		set := folders.Open(sources)

		genes := Load(set)
		table, diagnostics := LoadDNA(set)

		t.Logf("dna %d, diagnostics %d", table.Len(), len(diagnostics))

		if table.Len() == 0 {
			t.Fatal("no dna found")
		}

		logDiagnostics(t, diagnostics)

		missing := map[string]bool{}

		for key, dna := range table.All() {
			for _, value := range dna.Genes {
				if _, ok := genes.ColorGenes.Get(value.Gene); ok {
					continue
				}

				var found func(string) bool

				if gene, ok := genes.MorphGene(value.Gene); ok {
					found = func(name string) bool { _, ok := gene.Template(name); return ok }
				} else if gene, ok := genes.AccessoryGene(value.Gene); ok {
					found = func(name string) bool { _, ok := gene.Template(name); return ok }
				} else {
					if !missing[value.Gene] {
						t.Errorf("%s: gene %s is no gene", key, value.Gene)
					}

					missing[value.Gene] = true

					continue
				}

				// A few of the shipped DNA leave a template empty; what the game
				// makes of that is not known.
				for _, allele := range []Allele{value.Dominant, value.Recessive} {
					if allele.Template != "" && !found(allele.Template) && !missing[value.Gene+" "+allele.Template] {
						missing[value.Gene+" "+allele.Template] = true
						t.Errorf("%s: gene %s has no template %s", key, value.Gene, allele.Template)
					}
				}
			}
		}
	})
}

// TestLoadInstalledAccessories loads the portrait accessories of a real
// installation, and logs those the accessory genes pick that are not there.
func TestLoadInstalledAccessories(t *testing.T) {
	gametest.Each(t, func(t *testing.T, _ gametest.Game, sources []folders.Source) {
		set := folders.Open(sources)

		genes := Load(set)
		table, diagnostics := LoadAccessories(set)

		t.Logf("accessories %d, diagnostics %d", table.Len(), len(diagnostics))

		if table.Len() == 0 {
			t.Fatal("no accessories found")
		}

		logDiagnostics(t, diagnostics)

		for _, kind := range []database.Table[AccessoryGene]{genes.AccessoryGenes, genes.SpecialAccessoryGenes} {
			for key, gene := range kind.All() {
				for _, template := range gene.Templates {
					for _, sex := range Sexes {
						for _, choice := range template.For(sex).Choices {
							for _, accessory := range choice.Accessories() {
								if accessory != "empty" && !table.Has(accessory) {
									t.Logf("%s %s: no accessory %s", key, template.Name, accessory)
								}
							}
						}
					}
				}
			}
		}
	})
}

// TestLoadInstalledAnimations loads the animation sets of a real installation,
// which have an idle for each sex, written for it or left to the set's
// default.
func TestLoadInstalledAnimations(t *testing.T) {
	gametest.Each(t, func(t *testing.T, _ gametest.Game, sources []folders.Source) {

		table, diagnostics := LoadAnimations(folders.Open(sources))

		t.Logf("animation sets %d, diagnostics %d", table.Len(), len(diagnostics))

		logDiagnostics(t, diagnostics)

		idle, ok := table.Get("idle")
		if !ok {
			t.Fatal("the game has no idle animation set")
		}

		for _, sex := range Sexes {
			if pair := idle.For(sex).Default; pair.Head == "" || pair.Torso == "" {
				t.Errorf("idle for a %s starts in %+v, want a head and a torso state", sex, pair)
			}
		}
	})
}

// dressings returns every dressing of a set's animations for a sex: the one
// beside the default, those of the variants, and every set within them.
func dressings(animations *PortraitAnimations) []Dressing {
	var all []Dressing

	var add func(Dressing)
	add = func(dressing Dressing) {
		all = append(all, dressing)

		for _, set := range dressing.Sets {
			add(set)
		}
	}

	add(animations.Dressing)

	for _, variant := range animations.Variants {
		add(variant.Dressing)
	}

	return all
}

// TestLoadInstalledModifiers loads the portrait modifiers of a real
// installation, and follows every modifier an animation names to the
// template of the gene it changes and the accessories that template draws.
func TestLoadInstalledModifiers(t *testing.T) {
	gametest.Each(t, func(t *testing.T, _ gametest.Game, sources []folders.Source) {
		set := folders.Open(sources)

		table, diagnostics := LoadModifiers(set)

		t.Logf("modifier groups %d, diagnostics %d", table.Len(), len(diagnostics))

		logDiagnostics(t, diagnostics)

		animations, _ := LoadAnimations(set)
		genes := Load(set)
		accessories, _ := LoadAccessories(set)

		named := 0

		for key, animation := range animations.All() {
			for _, sex := range Sexes {
				for _, dressing := range dressings(animation.For(sex)) {
					for _, choice := range dressing.Modifiers {
						named++

						group, ok := table.Get(choice.Group)
						if !ok {
							t.Errorf("%s: no modifier group %s", key, choice.Group)

							continue
						}

						modifier, ok := group.Modifier(choice.Modifier)
						if !ok {
							t.Errorf("%s: no modifier %s in %s", key, choice.Modifier, choice.Group)

							continue
						}

						for _, change := range modifier.Genes {
							checkModifiedGene(t, genes, accessories, sex, change)
						}
					}
				}
			}
		}

		if named == 0 {
			t.Error("no animation names a modifier")
		}
	})
}

// checkModifiedGene checks that a gene a modifier changes is there, and that
// what its template draws for a sex at the modifier's strength is an
// accessory of gfx/portraits/accessories.
func checkModifiedGene(t *testing.T, genes *Genes, accessories database.Table[Accessory], sex Sex, change GeneModifier) {
	t.Helper()

	if change.Kind != keyAccessory {
		return
	}

	gene, ok := genes.AccessoryGene(change.Gene)
	if !ok {
		t.Errorf("no accessory gene %s", change.Gene)

		return
	}

	template, ok := gene.Template(change.Template)
	if !ok {
		t.Errorf("accessory gene %s has no template %s", change.Gene, change.Template)

		return
	}

	choice, ok := template.For(sex).Pick(change.Strength())
	if change.Accessory != "" {
		choice, ok = Choice{Accessory: change.Accessory}, true
	}

	if !ok {
		return
	}

	for _, accessory := range choice.Accessories() {
		if _, ok := accessories.Get(accessory); !ok && accessory != "" && accessory != "empty" {
			t.Errorf("%s %s for a %s picks %s, which is no accessory", change.Gene, change.Template, sex, accessory)
		}
	}
}

// TestLoadInstalledEthnicities loads the ethnicities of a real installation,
// each of which flattens.
func TestLoadInstalledEthnicities(t *testing.T) {
	gametest.Each(t, func(t *testing.T, _ gametest.Game, sources []folders.Source) {
		table, diagnostics := LoadEthnicities(folders.Open(sources))

		t.Logf("ethnicities %d, diagnostics %d", table.Len(), len(diagnostics))

		if table.Len() == 0 {
			t.Fatal("no ethnicities found")
		}

		logDiagnostics(t, diagnostics)

		for key := range table.All() {
			if _, err := Flatten(table, key); err != nil {
				t.Errorf("%s: %v", key, err)
			}
		}
	})
}

// Every portrait modifier of the installed game is read with where it and
// its weight are written: each reads back from its file as itself, so that a
// tool can show the game's own script for it.
func TestInstalledModifiersReadBack(t *testing.T) {
	gametest.Each(t, func(t *testing.T, _ gametest.Game, sources []folders.Source) {
		set := folders.Open(sources)
		table, _ := LoadModifiers(set)

		modifiers, weighted := 0, 0

		for key, group := range table.All() {
			for _, modifier := range group.Modifiers {
				modifiers++

				text, err := modifier.Source.Text()
				if err != nil || !strings.HasPrefix(text, modifier.Name) || !strings.HasSuffix(text, "}") {
					t.Errorf("%s %s reads back as %.40q, %v", key, modifier.Name, text, err)
				}

				weight, ok := modifier.Weight.Get()
				if !ok {
					continue
				}

				weighted++

				if text, err := weight.Source.Text(); err != nil || !strings.HasPrefix(text, "weight") {
					t.Errorf("%s %s's weight reads back as %.40q, %v", key, modifier.Name, text, err)
				}
			}
		}

		if modifiers < 100 || weighted < modifiers/2 {
			t.Errorf("%d modifiers, %d of them weighted", modifiers, weighted)
		}

		t.Logf("%d groups, %d modifiers, %d of them weighted", table.Len(), modifiers, weighted)
	})
}

// withoutPlaces returns the changes of a modifier with where their script
// values are written left out, which differs between a file and the text it
// is written back as, keeping whether they have one.
func withoutPlaces(changes []GeneModifier) []GeneModifier {
	result := slices.Clone(changes)

	for index := range result {
		if result[index].ValueScript.Set {
			result[index].ValueScript.Value = database.Span{}
		}
	}

	return result
}

// Every installed portrait modifier, written again with its weight as it is
// written, is read back as the same changes of the genes and the same weight,
// and so is every group written whole.
func TestInstalledModifiersWriteBack(t *testing.T) {
	gametest.Each(t, func(t *testing.T, _ gametest.Game, sources []folders.Source) {
		set := folders.Open(sources)
		table, _ := LoadModifiers(set)

		weightOf := func(modifier *PortraitModifier) string {
			weight, ok := modifier.Weight.Get()
			if !ok {
				return ""
			}

			text, err := weight.Source.Text()
			if err != nil {
				t.Fatalf("%s's weight: %v", modifier.Name, err)
			}

			return text
		}

		for key, group := range table.All() {
			document := script.Parse(WriteModifierGroup(group, weightOf))
			for _, warning := range document.Warnings {
				// A weight is written as it is, with the variables of its file,
				// such as Crusader Kings 3's @baby_hair_age, which the file it is
				// put back into defines and the group written alone does not.
				if strings.Contains(warning.Message, "is not defined before it is used") {
					continue
				}

				t.Errorf("%s: %s", key, warning)
			}

			read, ok := ReadModifiers(document, testFile, &report.Collector{}).Get(key)
			if !ok || len(read.Modifiers) != len(group.Modifiers) {
				t.Errorf("%s is not read back whole", key)

				continue
			}

			for index, modifier := range group.Modifiers {
				back := read.Modifiers[index]
				if back.Name != modifier.Name || !slices.Equal(withoutPlaces(back.Genes), withoutPlaces(modifier.Genes)) || !slices.Equal(back.OutfitTags, modifier.OutfitTags) {
					t.Errorf("%s %s is read back as %+v, want %+v", key, modifier.Name, back, modifier)
				}

				before, _ := modifier.Weight.Get()
				after, _ := back.Weight.Get()

				if before.Base != after.Base || before.Conditions != after.Conditions {
					t.Errorf("%s %s's weight is read back as %+v, want %+v", key, modifier.Name, after, before)
				}
			}
		}
	})
}
