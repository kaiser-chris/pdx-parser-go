package crusaderkings3

import (
	"slices"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/internal/gametest"
	"github.com/kaiser-chris/pdx-parser-go/portrait"
)

// The default assembly draws every sex, attaches the head to the root, and
// is new on every call, so that changing one changes no other.
func TestDefaultAssembly(t *testing.T) {
	assembly := DefaultAssembly()

	for _, group := range []string{"male", "female", "boy", "girl"} {
		if entities, ok := assembly.For(group); !ok || entities.Head == "" || entities.Torso == "" {
			t.Errorf("%s is drawn with %+v", group, entities)
		}
	}

	if head, ok := assembly.Attachment("head", assembly.RootEntity()); !ok || len(head.Joints) == 0 || assembly.RootEntity() != "torso" {
		t.Errorf("the head is attached to %s by %+v", assembly.RootEntity(), head)
	}

	if assembly.Colors != portrait.DefaultColors || assembly.Properties != portrait.DefaultProperties {
		t.Errorf("palettes %+v and %+v, want those every game ships", assembly.Colors, assembly.Properties)
	}

	assembly.Entities["male"] = portrait.Entities{}
	assembly.Attachments[0].Joints[0].Parent = "changed"

	again := DefaultAssembly()
	if male, _ := again.For("male"); male.Head == "" || again.Attachments[0].Joints[0].Parent == "changed" {
		t.Error("changing one default assembly changed the next")
	}
}

// TestDefaultAssemblyIsShipped holds the default assembly to what the game
// itself ships, which it stands in for: the same entities for every sex it
// draws, and the head attached by the same joints.
func TestDefaultAssemblyIsShipped(t *testing.T) {
	game := gametest.Sources(t, gametest.CrusaderKings3)[0]
	set := folders.Open([]folders.Source{game})

	loaded, _ := LoadAssembly(set)
	shipped := loaded.Assembly

	if loaded.Key != DefaultGroup {
		t.Errorf("the game draws its characters as %s, want %s", loaded.Key, DefaultGroup)
	}

	assembly := DefaultAssembly()

	for group, entities := range assembly.Entities {
		if found, ok := shipped.For(group); !ok || found.Head != entities.Head || found.Torso != entities.Torso {
			t.Errorf("Crusader Kings 3 draws %s with %+v, the default with %+v", group, found, entities)
		}
	}

	head, _ := shipped.Attachment("head", shipped.RootEntity())
	want, _ := assembly.Attachment("head", assembly.RootEntity())

	if !slices.Equal(head.Joints, want.Joints) {
		t.Errorf("Crusader Kings 3 attaches the head by %+v, the default by %+v", head.Joints, want.Joints)
	}
}
