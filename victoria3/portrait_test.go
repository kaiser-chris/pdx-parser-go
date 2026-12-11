package victoria3

import (
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/portrait"
)

// Victoria 3 draws a boy with the body of a man, attaches the head at the
// chest, and names its root, from gfx/portraits/portraitsettings.txt.
func TestLoadAssembly(t *testing.T) {
	assembly, diagnostics := LoadAssembly(folders.Open([]folders.Source{{Name: "Victoria 3", Path: "testdata/game"}}))

	for _, diagnostic := range diagnostics {
		t.Errorf("unexpected diagnostic: %s", diagnostic)
	}

	if boy, ok := assembly.For("boy"); !ok || boy.Torso != "male_body_entity" {
		t.Errorf("a boy is drawn with %+v", boy)
	}

	if _, ok := assembly.For("adolescent_girl"); ok {
		t.Error("an adolescent girl is drawn with entities the file does not give her")
	}

	head, ok := assembly.Attachment("head", assembly.RootEntity())
	if !ok || len(head.Joints) != 2 || head.Joints[0].Parent != "bn_sp_thoracic" {
		t.Errorf("the head is attached by %+v", head)
	}

	if assembly.SRGBColorPalettes || assembly.Colors != portrait.DefaultColors {
		t.Errorf("palettes %+v, sRGB %v", assembly.Colors, assembly.SRGBColorPalettes)
	}
}
