package character

import (
	"github.com/kaiser-chris/pdx-parser-go/crusaderkings3"
	"github.com/kaiser-chris/pdx-parser-go/europauniversalis5"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/game"
	"github.com/kaiser-chris/pdx-parser-go/genes"
	"github.com/kaiser-chris/pdx-parser-go/portrait"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/victoria3"
)

// Assembly is how a game puts a portrait together: the body and the head
// each sex is drawn with, the joints the head is attached to the body by, and
// the palettes of the colours. The games differ in all of it, and in where
// they say it; each game's package reads it from there.
//
// Where the files do not say, a portrait is put together as the game itself
// does, so that it never asks for the entities of another game. The zero
// Assembly is put together as Victoria 3 puts its portraits.
type Assembly struct {
	portrait.Assembly

	// Group is the portrait group the nodes of the cameras and the lights
	// are given for, which only Crusader Kings 3 writes by group: the key of
	// its portrait type. It is empty for the other games, whose nodes are
	// all their defaults.
	Group string

	// fallback is what is drawn where the files do not say.
	fallback *Assembly
}

// The assemblies of the games themselves, which a game whose files do not say
// is put together as. Europa Universalis 5's files always say, and are put
// together as Victoria 3's where they are missing.
var (
	victoria3Assembly      = Assembly{Assembly: victoria3.DefaultAssembly()}
	crusaderKings3Assembly = Assembly{Assembly: crusaderkings3.DefaultAssembly(), Group: crusaderkings3.DefaultGroup}
)

// LoadAssembly reads how a game puts a portrait together, the way that game
// says it. Only warnings and errors are kept of what its package reports.
//
// Loading never fails. Everything worth knowing about the files is in the
// diagnostics.
func LoadAssembly(of game.Game, set *folders.Set) (Assembly, report.Diagnostics) {
	switch of {
	case game.CrusaderKings3:
		read, diagnostics := crusaderkings3.LoadAssembly(set)

		// The group is the portrait type's, which the game's defines name;
		// with none read, the nodes are those of the type drawn instead.
		group := read.Key
		if group == "" {
			group = crusaderKings3Assembly.Group
		}

		return Assembly{Assembly: read.Assembly, Group: group, fallback: &crusaderKings3Assembly},
			diagnostics.Filter(report.SeverityWarning)

	case game.EuropaUniversalis5:
		read, diagnostics := europauniversalis5.LoadAssembly(set)

		return Assembly{Assembly: read, fallback: &victoria3Assembly}, diagnostics.Filter(report.SeverityWarning)
	}

	read, diagnostics := victoria3.LoadAssembly(set)

	return Assembly{Assembly: read, fallback: &victoria3Assembly}, diagnostics.Filter(report.SeverityWarning)
}

// fallbackOf is the assembly drawn where this one does not say. An assembly
// that was never loaded falls back on Victoria 3's.
func (a Assembly) fallbackOf() *Assembly {
	if a.fallback != nil {
		return a.fallback
	}

	return &victoria3Assembly
}

// Entities are the body and the head a sex is drawn with. A boy and a girl
// are drawn as the game draws them, which the genes' settings for children
// and the age presets make a child of, whatever the body.
func (a Assembly) Entities(sex genes.Sex) (body, head string) {
	entities, ok := a.For(sex.String())
	if !ok || entities.Head == "" || entities.Torso == "" {
		entities, _ = a.fallbackOf().For(sex.String())
	}

	return entities.Torso, entities.Head
}

// Links are the joints the head is attached to the body by, the first of
// which seats it, and all of which it follows wherever the body's
// animations take them. There is always at least one.
func (a Assembly) Links() []portrait.JointAttachment {
	attachment, ok := a.Attachment(HeadPart, a.root())
	if !ok || len(attachment.Joints) == 0 {
		attachment, _ = a.fallbackOf().Attachment(HeadPart, TorsoPart)
	}

	return attachment.Joints
}

// root is the entity the head is attached to: the torso where the assembly
// names none and attaches nothing, as one never loaded does.
func (a Assembly) root() string {
	if root := a.RootEntity(); root != "" {
		return root
	}

	return TorsoPart
}

// Palettes are the palettes the colours of a portrait are picked from, by
// what each colours, as the colour genes name it: skin, hair or eye. They are
// those the assembly names, and its fallback's where it names none. The
// palettes of how the colours shine, the assembly's Properties, are not among
// them.
func (a Assembly) Palettes() map[string]string {
	fallback := a.fallbackOf().Colors

	return map[string]string{
		"skin": or(a.Colors.Skin, fallback.Skin),
		"hair": or(a.Colors.Hair, fallback.Hair),
		"eye":  or(a.Colors.Eye, fallback.Eye),
	}
}

// or is a path, or another where it is empty.
func or(path, otherwise string) string {
	if path != "" {
		return path
	}

	return otherwise
}
