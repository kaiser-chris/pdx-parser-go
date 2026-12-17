package character

import (
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/genes"
)

// A part of the head is fixed unless its templates are a choice: the
// game's single eyes, or Europa Universalis 5's dark and light eyes that draw
// the same, are not; eyes a mod adds beside them are.
func TestFixedPart(t *testing.T) {
	template := func(name string, entities ...string) genes.AccessoryTemplate {
		made := genes.AccessoryTemplate{Name: name}

		for _, sex := range genes.Sexes {
			for _, entity := range entities {
				made.Sexes[sex].Choices = append(made.Sexes[sex].Choices, genes.Choice{Weight: 1, Accessory: entity})
			}
		}

		return made
	}

	for _, test := range []struct {
		name string
		gene genes.AccessoryGene
		want bool
	}{
		{"one template", genes.AccessoryGene{Definition: database.Definition{Key: "eye_accessory"}, Templates: []genes.AccessoryTemplate{
			template("normal_eyes", "male_eyes_normal"),
		}}, true},
		{"templates drawing the same", genes.AccessoryGene{Definition: database.Definition{Key: "eyes"}, Templates: []genes.AccessoryTemplate{
			template("all_eyes", "male_eyes"), template("dark_eyes", "male_eyes"), template("light_eyes", "male_eyes"),
		}}, true},
		{"eyes of a mod", genes.AccessoryGene{Definition: database.Definition{Key: "eye_accessory"}, Templates: []genes.AccessoryTemplate{
			template("normal_eyes", "male_eyes_normal"), template("golden_eyes", "male_eyes_golden"),
		}}, false},
		{"no eyes", genes.AccessoryGene{Definition: database.Definition{Key: "eye_accessory"}, Templates: []genes.AccessoryTemplate{
			template("normal_eyes", "male_eyes_normal"), template("no_eyes"),
		}}, false},
		{"not a part of the head", genes.AccessoryGene{Definition: database.Definition{Key: "hairstyles"}, Templates: []genes.AccessoryTemplate{
			template("bald"),
		}}, false},
		{"no templates", genes.AccessoryGene{Definition: database.Definition{Key: "teeth_accessory"}}, true},
	} {
		if got := FixedPart(&test.gene); got != test.want {
			t.Errorf("%s: fixed %v, want %v", test.name, got, test.want)
		}
	}
}

func TestEveryHeadHas(t *testing.T) {
	for gene, want := range map[string]bool{"eye_accessory": true, "teeth_accessory": true, "mouth_inside": true, "hairstyles": false, "beards": false} {
		if got := EveryHeadHas(gene); got != want {
			t.Errorf("EveryHeadHas(%s) = %v, want %v", gene, got, want)
		}
	}
}
