package character

import (
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/game"
	"github.com/kaiser-chris/pdx-parser-go/genes"
	"github.com/kaiser-chris/pdx-parser-go/internal/gametest"
	"github.com/kaiser-chris/pdx-parser-go/portrait"
)

// The palettes an assembly names are drawn with, and those every game ships
// where it names none.
func TestPalettes(t *testing.T) {
	named := Assembly{Assembly: portrait.Assembly{Colors: portrait.Palettes{Hair: "gfx/portraits/elf_hair_palette.dds"}}}

	paths := named.Palettes()
	if paths["hair"] != "gfx/portraits/elf_hair_palette.dds" || paths["skin"] != portrait.DefaultColors.Skin || paths["eye"] != portrait.DefaultColors.Eye {
		t.Errorf("palettes = %v, want the named hair and the usual skin and eyes", paths)
	}

	paths = (Assembly{}).Palettes()
	if len(paths) != 3 || paths["skin"] != portrait.DefaultColors.Skin || paths["hair"] != portrait.DefaultColors.Hair {
		t.Errorf("palettes of an assembly that names none = %v, want those every game ships", paths)
	}
}

// A game whose files do not say how a portrait is put together is drawn as
// that game itself is: Crusader Kings 3 never with Victoria 3's entities.
func TestAssemblyFallback(t *testing.T) {
	crusader := Assembly{fallback: &crusaderKings3Assembly}

	if body, head := crusader.Entities(genes.Boy); body != "boy_body_entity" || head != "head_basic_entity_male" {
		t.Errorf("a boy of Crusader Kings 3 is drawn with %s and %s", body, head)
	}

	if body, head := (Assembly{}).Entities(genes.Male); body != "male_body_entity" || head != "male_head_entity" {
		t.Errorf("a man of an assembly never loaded is drawn with %s and %s, want Victoria 3's", body, head)
	}

	if links := crusader.Links(); len(links) != 3 || links[0].Child != "head_root" {
		t.Errorf("the head of Crusader Kings 3 is attached by %v", links)
	}

	// Folders that say nothing are drawn as their game, with its group.
	empty := folders.Open(nil)

	if loaded, _ := LoadAssembly(game.CrusaderKings3, empty); loaded.Group != "human" {
		t.Errorf("the group of Crusader Kings 3 without its files is %q, want human", loaded.Group)
	} else if body, _ := loaded.Entities(genes.Girl); body != "girl_body_entity" {
		t.Errorf("a girl of Crusader Kings 3 without its files is drawn with %s", body)
	}
}

// TestLoadInstalledAssembly puts together a portrait of every game that is
// set, as its own files say, with a body and a head for every sex, the head
// attached, and no warning.
func TestLoadInstalledAssembly(t *testing.T) {
	gametest.Each(t, func(t *testing.T, installed gametest.Game, sources []folders.Source) {
		set := folders.Open(sources)
		of := game.OfSet(set)

		if of.String() != installed.Name {
			t.Fatalf("the folders are of %v, want %s", of, installed.Name)
		}

		assembly, diagnostics := LoadAssembly(of, set)

		for _, diagnostic := range diagnostics {
			t.Errorf("%s", diagnostic)
		}

		for _, sex := range genes.Sexes {
			body, head := assembly.Entities(sex)
			if body == "" || head == "" {
				t.Errorf("a %v is drawn with %q and %q", sex, body, head)
			}

			own, _ := assembly.For(sex.String())
			if own.Torso != body || own.Head != head {
				t.Errorf("a %v is drawn with %s and %s, not the game's own %+v", sex, body, head, own)
			}
		}

		if links := assembly.Links(); len(links) == 0 || links[0].Child == "" {
			t.Errorf("the head is attached by %v", links)
		}

		if (of == game.CrusaderKings3) != (assembly.Group != "") {
			t.Errorf("the portrait group of %v is %q", of, assembly.Group)
		}
	})
}
