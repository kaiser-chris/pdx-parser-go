package crusaderkings3

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/genes"
	"github.com/kaiser-chris/pdx-parser-go/internal/gametest"
	"github.com/kaiser-chris/pdx-parser-go/portrait"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// testGame is a small Crusader Kings 3 modelled on the game's own portrait
// files.
func testGame() *folders.Set {
	return folders.Open([]folders.Source{{Name: "Crusader Kings 3", Path: "testdata/game"}})
}

// Crusader Kings 3 puts a portrait together as the portrait type the define
// names, with the sex and the ages of each group, the palettes it names, and
// a root worked out from the attachments, the file naming none.
func TestLoadAssembly(t *testing.T) {
	assembly, diagnostics := LoadAssembly(testGame())

	for _, diagnostic := range diagnostics {
		t.Errorf("unexpected diagnostic: %s", diagnostic)
	}

	if assembly.Key != "human" {
		t.Fatalf("the assembly is that of %q, want human", assembly.Key)
	}

	if boy, ok := assembly.For("boy"); !ok || boy.Sex != "male" || boy.MaximumAge.Or(0) != 18 || boy.Torso != "boy_body_entity" {
		t.Errorf("a boy is drawn with %+v", boy)
	}

	if assembly.Root != "" || assembly.RootEntity() != "torso" {
		t.Errorf("root %q, root entity %q", assembly.Root, assembly.RootEntity())
	}

	if head, ok := assembly.Attachment("head", assembly.RootEntity()); !ok || len(head.Joints) != 2 {
		t.Errorf("the head is attached by %+v", head)
	}

	if assembly.Colors != portrait.DefaultColors {
		t.Errorf("colours %+v", assembly.Colors)
	}
}

// Every portrait type is read, each with the groups it writes, and a type
// that names only some of its palettes takes those every game ships for the
// rest.
func TestLoadPortraitTypes(t *testing.T) {
	types, diagnostics := LoadPortraitTypes(testGame())

	for _, diagnostic := range diagnostics {
		t.Errorf("unexpected diagnostic: %s", diagnostic)
	}

	elf, ok := types.Get("elf")
	if !ok || len(elf.Entities) != 1 || elf.Colors.Skin != "gfx/portraits/elf_skin_palette.dds" || elf.Colors.Eye != portrait.DefaultColors.Eye {
		t.Errorf("elf = %+v", elf)
	}

	if human, _ := types.Get("human"); len(human.Entities) != 4 {
		t.Errorf("a human is drawn as %v", human.Entities)
	}
}

// A game whose defines name no portrait type puts a portrait together as the
// only type there is, and says so; one without portrait types puts it
// together of nothing, and says so.
func TestAssemblyWithoutItsDefine(t *testing.T) {
	collector := &report.Collector{}
	types := ReadPortraitTypes(script.Parse(`dwarf = { male = { head = h torso = t } }`), folders.File{}, collector)

	if dwarf, ok := types.Get("dwarf"); !ok || dwarf.Entities["male"].Head != "h" || len(collector.Diagnostics) != 0 {
		t.Fatalf("dwarf = %+v, diagnostics %v", dwarf, collector.Diagnostics)
	}

	game := t.TempDir()
	if err := os.MkdirAll(filepath.Join(game, "common", "portrait_types"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(game, "common", "portrait_types", "00_types.txt"), []byte(`dwarf = { male = { head = h torso = t } }`), 0o600); err != nil {
		t.Fatal(err)
	}

	assembly, diagnostics := LoadAssembly(folders.Open([]folders.Source{{Name: "dwarves", Path: game}}))
	if assembly.Key != "dwarf" || len(diagnostics) != 1 || !strings.Contains(diagnostics[0].Message, "names no portrait type; the only one, dwarf, is taken") {
		t.Errorf("a game without the define puts a portrait together as %q, saying %v", assembly.Key, diagnostics)
	}

	assembly, diagnostics = LoadAssembly(folders.Open([]folders.Source{{Name: "nothing", Path: t.TempDir()}}))
	if assembly.Key != "" || len(diagnostics) == 0 {
		t.Errorf("a game without portrait types puts a portrait together as %q, saying %v", assembly.Key, diagnostics)
	}
}

// The portrait files Crusader Kings 3 writes as no other game does are read
// by the general packages: nodes by portrait group, borrowed lights, the
// default of an animation set and whether the barber offers it, and the packs
// of portrait modifiers its variants name.
func TestPortraitFilesOfTheGame(t *testing.T) {
	set := testGame()

	cameras, diagnostics := portrait.LoadCameras(set)
	for _, diagnostic := range diagnostics {
		t.Errorf("unexpected diagnostic: %s", diagnostic)
	}

	head, _ := cameras.Get("camera_head")
	if head.Camera.LookAtNode.For("human") != "bn_h_head_mid" || head.Camera.LookAtNode.For("elf") != "bn_elf_head_mid" {
		t.Errorf("the camera of the head looks at %+v", head.Camera.LookAtNode)
	}

	// The second look_at of two numbers is read as the light's, the third
	// number 0.
	environments, diagnostics := portrait.LoadEnvironments(set)
	for _, diagnostic := range diagnostics {
		t.Errorf("unexpected diagnostic: %s", diagnostic)
	}

	if standard, _ := environments.Get("environment_standard"); len(standard.Lights) != 1 || standard.Lights[0].LookAt != [3]float64{} {
		t.Errorf("environment_standard = %+v, want its light looking at 0 0 0", standard)
	}

	borrower, _ := environments.Get("environment_head")
	if len(borrower.Lights) != 1 || borrower.Lights[0].PositionNode.Default != "bn_h_head" || !borrower.ShadowCamera.Set {
		t.Errorf("environment_head = %+v, want the light and the shadow camera of environment_standard", borrower)
	}

	animations, diagnostics := genes.LoadAnimations(set)
	for _, diagnostic := range diagnostics {
		t.Errorf("unexpected diagnostic: %s", diagnostic)
	}

	idle, _ := animations.Get("idle")
	for _, sex := range genes.Sexes {
		if animation := idle.For(sex); animation.Default.Head != "idle_entry" || len(animation.Variants) != 1 || animation.Variants[0].Packs[0] != "one_handed_sword" {
			t.Errorf("idle for a %s = %+v", sex, animation)
		}
	}

	packs, diagnostics := genes.LoadModifierPacks(set)
	for _, diagnostic := range diagnostics {
		t.Errorf("unexpected diagnostic: %s", diagnostic)
	}

	sword, _ := packs.Get("one_handed_sword")
	if blocks := sword.Blocks(); len(blocks) != 2 || !blocks[0][0].Triggered || blocks[1][0].Triggered || blocks[1][0].Modifier != "artisan_sword_western_prop" {
		t.Errorf("one_handed_sword = %+v", blocks)
	}

	if thinking, _ := animations.Get("thinking_all"); thinking.Barbershop.Or(true) {
		t.Error("the barber offers thinking_all, which says it is not to be")
	}
}

// shippedPortraitProblems are what the packages report about Crusader Kings
// 3's portrait files that is no gap in them, or a gap known: fields of the
// game the packages do not read yet, each of which a test of its own will
// take off this list when it is read.
var shippedPortraitProblems = []gametest.Known{
	// A headgear template defined twice, and DNA of an easter egg that gives
	// a gene a strength of 256.
	{File: "06_genes_special_accessories_headgear.txt", Fragment: "template mena_royalty is given more than once"},
	{File: "01_easteregg_dna.txt", Fragment: "256 should be a whole number from 0 to 255"},

	// Not read yet: the barber's modifiers made from the templates of a
	// gene, add_accessory_modifiers, which are read as a modifier of that
	// name, whether the barber offers a modifier, and the fields beside the
	// modifiers.
	{Fragment: "modifier add_accessory_modifiers: unknown field"},
	{Fragment: "unknown field is_valid_custom"},
	{Fragment: "unknown field usage"},
	{Fragment: "unknown field skip_if_overridden"},

	// Not read yet: the traits that steer an ethnicity's choice of a gene.
	{Fragment: "unknown field traits"},

	// Not read yet: what the genes say beside their templates and decals.
	{Fragment: "decal_atlases is no kind of gene this package reads"},
	{Fragment: "unknown field ugliness_feature_categories"},
	{Fragment: "unknown field visible"},
	{Fragment: "unknown field positive_mirror"},
	{Fragment: "unknown field negative_mirror"},
	{Fragment: "unknown field uv_tiling"},
	{Fragment: "unknown field allow_game_entity_override"},
	{Fragment: "unknown field group"},
	{Fragment: "unknown field set_tags"},
	{Fragment: "unknown field required_tags"},
	{Fragment: "unknown field generic"},
	{Fragment: "unknown field can_have_portrait_extremity_shift"},

	// Not read yet: how the entity of an accessory follows the one it is
	// attached to, and the entity of the game it stands in for.
	{Fragment: "unknown field inherit_rotation"},
	{Fragment: "unknown field inherit_scale"},
	{Fragment: "unknown field game_entity_override"},

	// Not read yet: the sex and the number a DNA of the easter eggs gives
	// its portrait, as the game writes one out.
	{File: "01_easteregg_dna.txt", Fragment: "unknown field type"},
	{File: "01_easteregg_dna.txt", Fragment: "unknown field id"},
}

// TestLoadInstalledPortraits reads everything a portrait of a real Crusader
// Kings 3 is made of, which loads without a warning or a field the packages
// do not read, but for what is known of its files, and puts a portrait
// together.
func TestLoadInstalledPortraits(t *testing.T) {
	sources := gametest.Sources(t, gametest.CrusaderKings3)
	set := folders.Open(sources)

	assembly, diagnostics := LoadAssembly(set)

	if assembly.Key != "human" {
		t.Errorf("a portrait is put together as %q, want human", assembly.Key)
	}

	for _, group := range []string{"male", "female", "boy", "girl"} {
		if entities, ok := assembly.For(group); !ok || entities.Head == "" || entities.Torso == "" || entities.Sex == "" {
			t.Errorf("%s is drawn with %+v", group, entities)
		}
	}

	if head, ok := assembly.Attachment("head", assembly.RootEntity()); !ok || len(head.Joints) == 0 {
		t.Errorf("the head is attached to the %s by %+v", assembly.RootEntity(), head)
	}

	cameras, more := portrait.LoadCameras(set)
	diagnostics = append(diagnostics, more...)
	environments, more := portrait.LoadEnvironments(set)
	diagnostics = append(diagnostics, more...)
	_, more = portrait.LoadSettings(set)
	diagnostics = append(diagnostics, more...)

	loaded := genes.Load(set)
	diagnostics = append(diagnostics, loaded.Diagnostics...)
	_, more = genes.LoadDNA(set)
	diagnostics = append(diagnostics, more...)
	_, more = genes.LoadAccessories(set)
	diagnostics = append(diagnostics, more...)
	animations, more := genes.LoadAnimations(set)
	diagnostics = append(diagnostics, more...)
	packs, more := genes.LoadModifierPacks(set)
	diagnostics = append(diagnostics, more...)
	_, more = genes.LoadModifiers(set)
	diagnostics = append(diagnostics, more...)
	_, more = genes.LoadEthnicities(set)
	diagnostics = append(diagnostics, more...)

	gametest.CheckClean(t, len(sources) == 1, diagnostics, shippedPortraitProblems)

	// The camera of the head looks at a bone of the default portrait group.
	if head, ok := cameras.Get("camera_head"); !ok || head.Camera.LookAtNode.For(assembly.Key) == "" {
		t.Errorf("camera_head looks at %+v", head)
	}

	// The environments that borrow their lights are lit.
	borrowing := 0

	for key, environment := range environments.All() {
		if environment.LightsOf == "" {
			continue
		}

		borrowing++

		if len(environment.Lights) == 0 {
			t.Errorf("%s is lit by nothing, borrowing from %s", key, environment.LightsOf)
		}
	}

	// Every set gives every sex a state to start in, its own or the
	// default's.
	for key, set := range animations.All() {
		for _, sex := range genes.Sexes {
			if pair := set.For(sex).Default; pair.Head == "" || pair.Torso == "" {
				t.Errorf("%s for a %s starts in %+v", key, sex, pair)
			}
		}
	}

	// Every pack an animation names is there, with blocks of modifiers.
	named := func(dressing genes.Dressing, where string) {
		for _, name := range dressing.Packs {
			if pack, ok := packs.Get(name); !ok || len(pack.Blocks()) == 0 {
				t.Errorf("%s names the pack %s, which is not there or empty", where, name)
			}
		}
	}

	for key, set := range animations.All() {
		for _, sex := range genes.Sexes {
			named(set.For(sex).Dressing, key)

			for _, variant := range set.For(sex).Variants {
				named(variant.Dressing, key+" "+variant.Name)
			}
		}
	}

	t.Logf("%d cameras, %d environments, %d of them borrowing their lights, %d animation sets, %d packs of portrait modifiers", cameras.Len(), environments.Len(), borrowing, animations.Len(), packs.Len())

	if borrowing == 0 {
		t.Error("no environment borrows its lights, which the game's do")
	}
}
