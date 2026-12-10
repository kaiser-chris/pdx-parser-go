package europauniversalis5

import (
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/folders"
)

func TestLoadCoatsOfArms(t *testing.T) {
	coats := LoadCoatsOfArms(folders.Open([]folders.Source{{Name: "Europa Universalis 5", Path: "../testdata/game"}}))

	arms, ok := coats.CoatOfArms.Get("EXA")
	if !ok {
		t.Fatalf("coats of arms = %v, want EXA", coats.CoatOfArms.Keys())
	}

	emblem, ok := arms.Layers[0].(*ColoredEmblem)
	if !ok || emblem.Texture.File != "ce_star.dds" || len(emblem.Placements()) == 0 {
		t.Errorf("first layer = %+v, want the star", arms.Layers[0])
	}

	if coats.Templates.Len() != 1 || len(coats.Textures) == 0 || len(coats.Colors) == 0 {
		t.Errorf("templates %d, textures %d, colours %d; want what the test game has",
			coats.Templates.Len(), len(coats.Textures), len(coats.Colors))
	}
}
