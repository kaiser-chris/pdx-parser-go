package genes

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// A set that writes its animations under default, as Crusader Kings 3 writes
// all of them, gives them to every sex it does not write, and is read with
// the packs, the sets, the triggered modifiers and the flags beside them.
func TestReadDefaultAnimations(t *testing.T) {
	collector := &report.Collector{}
	table := ReadAnimations(script.Parse(`
idle = {
	barbershop = no
	default = {
		force = yes
		default = { head = "idle_entry" torso = "idle_entry" }
		portrait_modifier = {
			trigger = { age > 30 }
			animations = council_chancellor_decal
		}
		portrait_modifier_pack = crozier
		council = {
			animation = { head = "council" torso = "council" }
			weight = { base = 0 }
			portrait_modifier_pack = one_handed_sword
			portrait_modifier_set = { portrait_modifier_pack = crozier_right }
			portrait_modifier_set = {
				portrait_modifier = { animations = AI_zealous_decal }
			}
		}
	}
	girl = { default = { head = "girl_idle" torso = "girl_idle" } }
}
`), testFile, collector)

	for _, diagnostic := range collector.Diagnostics {
		t.Errorf("unexpected diagnostic: %s", diagnostic)
	}

	idle, ok := table.Get("idle")
	if !ok {
		t.Fatal("idle not read")
	}

	if barbershop, ok := idle.Barbershop.Get(); !ok || barbershop {
		t.Errorf("barbershop = %+v, want no", idle.Barbershop)
	}

	for _, sex := range []Sex{Male, Female, Boy} {
		animations := idle.For(sex)
		if animations.SameAs != "default" || animations.Default.Head != "idle_entry" || len(animations.Variants) != 1 || !animations.Force {
			t.Errorf("a %s is given %+v, want the default", sex, animations)
		}
	}

	if girl := idle.For(Girl); girl.SameAs != "" || girl.Default.Head != "girl_idle" {
		t.Errorf("a girl is given %+v, want her own", girl)
	}

	male := idle.For(Male)
	if want := []ModifierChoice{{Group: "animations", Modifier: "council_chancellor_decal", Triggered: true}}; !slices.Equal(male.Modifiers, want) || !slices.Equal(male.Packs, []string{"crozier"}) {
		t.Errorf("the default is dressed by %+v and %v", male.Modifiers, male.Packs)
	}

	council := male.Variants[0]
	if !slices.Equal(council.Packs, []string{"one_handed_sword"}) || len(council.Sets) != 2 {
		t.Fatalf("the council variant is dressed by %+v", council.Dressing)
	}

	if !slices.Equal(council.Sets[0].Packs, []string{"crozier_right"}) || !slices.Equal(council.Sets[1].Modifiers, []ModifierChoice{{Group: "animations", Modifier: "AI_zealous_decal"}}) {
		t.Errorf("the council variant's sets are %+v", council.Sets)
	}
}

// A default that is no block, and a pack that names nothing, are reported.
func TestReadDefaultAnimationsReportsProblems(t *testing.T) {
	collector := &report.Collector{}
	table := ReadAnimations(script.Parse(`idle = { default = 3 male = { default = { head = h torso = t } portrait_modifier_pack = { } } }`), testFile, collector)

	idle, _ := table.Get("idle")
	if idle.Default.Set || idle.For(Female).SameAs != "" {
		t.Errorf("idle = %+v", idle)
	}

	expect(t, collector.Diagnostics, report.SeverityWarning, "default should be a block, found 3")
	expect(t, collector.Diagnostics, report.SeverityWarning, "portrait_modifier_pack should name a pack of portrait modifiers")
}

// A weight that names several accessories draws them together, as Crusader
// Kings 3 draws a hood with a coat, and the choice can still be compared.
func TestSeveralAccessoriesOfAWeight(t *testing.T) {
	genes, diagnostics := read(t, `
special_genes = {
	accessory_genes = {
		clothes = {
			khanty = {
				index = 0
				male = {
					2 = { m_coat_01 m_coat_01_hood }
					1 = m_coat_02
				}
				female = male
				boy = male
				girl = male
			}
		}
	}
}
`)
	expectClean(t, diagnostics)

	gene, _ := genes.AccessoryGene("clothes")
	template, _ := gene.Template("khanty")
	choices := template.For(Male).Choices

	if len(choices) != 2 || choices[0] != (Choice{Weight: 2, Accessory: "m_coat_01", With: "m_coat_01_hood"}) {
		t.Fatalf("choices = %+v", choices)
	}

	if all := choices[0].Accessories(); !slices.Equal(all, []string{"m_coat_01", "m_coat_01_hood"}) {
		t.Errorf("the coat draws %v", all)
	}

	if all := choices[1].Accessories(); !slices.Equal(all, []string{"m_coat_02"}) {
		t.Errorf("the second coat draws %v", all)
	}
}

// A modifier whose value is a script value keeps where it is written, and is
// written back as it is; a group's place in the game's interface is read and
// written too.
func TestScriptValueOfAModifier(t *testing.T) {
	text := "animations = {\n" +
		"\tusage = none\n" +
		"\tinterface_position = 1\n" +
		"\tcloak_additive = {\n" +
		"\t\tdna_modifiers = {\n" +
		"\t\t\tmorph = {\n" +
		"\t\t\t\tmode = add\n" +
		"\t\t\t\tgene = gene_cloak\n" +
		"\t\t\t\ttemplate = cloak_additive\n" +
		"\t\t\t\tvalue = {\n" +
		"\t\t\t\t\tif = { limit = { exists = root } value = 1 }\n" +
		"\t\t\t\t}\n" +
		"\t\t\t}\n" +
		"\t\t}\n" +
		"\t}\n" +
		"}\n"

	path := filepath.Join(t.TempDir(), "modifiers.txt")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}

	collector := &report.Collector{}
	file := folders.File{Relative: "gfx/portraits/portrait_modifiers/modifiers.txt", Path: path, Source: "test"}
	group, _ := ReadModifiers(script.Parse(text), file, collector).Get("animations")

	for _, diagnostic := range collector.Diagnostics {
		t.Errorf("unexpected diagnostic: %s", diagnostic)
	}

	if position, ok := group.InterfacePosition.Get(); !ok || position != 1 || len(group.Modifiers) != 1 {
		t.Fatalf("group = %+v", group)
	}

	change := group.Modifiers[0].Genes[0]
	if change.Value.Set || !change.ValueScript.Set || change.Strength() != 0 {
		t.Errorf("the change is %+v, want its value kept as script", change)
	}

	if script, err := change.ValueScript.Value.Text(); err != nil || !strings.HasPrefix(script, "value = {") || !strings.HasSuffix(script, "}") {
		t.Errorf("the script reads back as %q, %v", script, err)
	}

	written := WriteModifierGroup(group, func(*PortraitModifier) string { return "" })
	if !strings.Contains(written, "\tinterface_position = 1\n") || !strings.Contains(written, "\t\t\t\tvalue = {\n\t\t\t\t\tif = { limit = { exists = root } value = 1 }\n\t\t\t\t}\n") {
		t.Errorf("written as\n%s", written)
	}
}

// A pack of portrait modifiers, as Crusader Kings 3's .modifierpack files
// write them, is read by name with its blocks apart, the triggered ones
// marked, and a field it has no use for reported.
func TestReadModifierPacks(t *testing.T) {
	collector := &report.Collector{}
	table := ReadModifierPacks(script.Parse(`
council_steward = {
	portrait_modifier = {
		trigger = { culture = { has_clothing_gfx = mena_clothing_gfx } }
		animations_props = steward_fp2_prop
		animations = council_steward_decal
	}
	portrait_modifier = { }
	portrait_modifier = {
		animations_props = steward_prop
		animations = council_steward_decal
	}
	weight = 3
}
`), testFile, collector)

	pack, ok := table.Get("council_steward")
	if !ok {
		t.Fatal("council_steward not read")
	}

	want := [][]ModifierChoice{
		{{Group: "animations_props", Modifier: "steward_fp2_prop", Triggered: true}, {Group: "animations", Modifier: "council_steward_decal", Triggered: true}},
		{{Group: "animations_props", Modifier: "steward_prop", Block: 1}, {Group: "animations", Modifier: "council_steward_decal", Block: 1}},
	}

	blocks := pack.Blocks()
	if len(blocks) != len(want) {
		t.Fatalf("blocks = %+v, want %+v", blocks, want)
	}

	for index := range want {
		if !slices.Equal(blocks[index], want[index]) {
			t.Errorf("block %d = %+v, want %+v", index, blocks[index], want[index])
		}
	}

	expect(t, collector.Diagnostics, report.SeverityInfo, "unknown field weight")
}
