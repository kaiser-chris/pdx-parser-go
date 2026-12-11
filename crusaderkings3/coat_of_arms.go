// Package crusaderkings3 reads the data of Crusader Kings 3 that is its own.
// So far that is its coats of arms, which the game calls heraldry: package
// coatofarms reads what they have in common with the other games, and this
// package adds what Crusader Kings 3 has besides, the depth of a placement
// and the coats of arms written as another one's key.
//
// It also says how the game puts a portrait together. Where the other games
// write that in gfx/portraits/portraitsettings.txt, Crusader Kings 3 keeps a
// database of portrait types in common/portrait_types, humans and others,
// and names the one every character is drawn as in the define
// NJominiPortraits.DEFAULT_PORTRAIT_GROUP. LoadPortraitTypes reads them all,
// and LoadAssembly the one the define names. The rest of a portrait, its
// genes, animations, environments, cameras and settings, the game writes in
// the engine's format, and packages genes and portrait read it: the nodes
// of the cameras and lights given by portrait group, the environments that
// borrow the lights of another, and the animations given once for every sex.
package crusaderkings3

import (
	"github.com/kaiser-chris/pdx-parser-go/coatofarms"
	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// The keys only Crusader Kings 3 uses.
const keyDepth = "depth"

// CoatOfArms is a coat of arms of Crusader Kings 3, from
// common/coat_of_arms/coat_of_arms, of a title, a house or a character.
type CoatOfArms struct {
	coatofarms.CoatOfArms[Instance]

	// AliasOf is the key of the coat of arms this one is written as, for a
	// definition that names another one instead of giving a block, which
	// the game uses to give a title or a house the arms of another:
	//
	//	d_agder = c_agder
	//	100031 = d_cornwall
	//
	// The pattern, colours and layers are then a copy of those of the coat
	// of arms the alias leads to, through any chain of aliases, worked out
	// once every file has been read so that a mod's change to it applies.
	// They are empty when the alias leads nowhere. Raw keeps the alias as it
	// is written.
	AliasOf string
}

// Instance is one placement of a layer, as Crusader Kings 3 reads it.
type Instance struct {
	coatofarms.Instance

	// Depth decides the order the placements are drawn in, the deepest
	// first, where the other games draw them in the order they are written.
	Depth float64
}

// Extend makes a placement of Crusader Kings 3 from the part every game has,
// reading its depth.
func (Instance) Extend(generic coatofarms.Instance, r *database.Reader) Instance {
	instance := Instance{Instance: generic}

	if r != nil {
		instance.Depth = r.NumberOr(keyDepth, 0)
	}

	return instance
}

// The layers of a coat of arms of Crusader Kings 3.
type (
	Layer          = coatofarms.Layer[Instance]
	ColoredEmblem  = coatofarms.ColoredEmblem[Instance]
	TexturedEmblem = coatofarms.TexturedEmblem[Instance]
	SubCoatOfArms  = coatofarms.SubCoatOfArms[Instance]
)

// CoatsOfArms is the coats of arms of a set of folders, with the named
// colours they are drawn in and the pictures they draw.
type CoatsOfArms struct {
	coatofarms.Data[CoatOfArms]
}

// LoadCoatsOfArms reads the coats of arms of a set of folders, with the
// colours and the pictures they use, and resolves the aliases among them.
//
// Loading never fails. Everything worth knowing about the files is in
// Diagnostics.
func LoadCoatsOfArms(set *folders.Set) *CoatsOfArms {
	return &CoatsOfArms{Data: *coatofarms.Load(set, decodeCoatsOfArms)}
}

// ReadCoatOfArms reads the coats of arms of one file that has already been
// parsed: the definitions in it, and the templates of its template block.
// file only places the diagnostics, so the zero value will do for a file that
// is not on disk.
//
// An alias can only be resolved within the file. One whose target is in
// another file is reported and kept, empty, with its AliasOf set.
func ReadCoatOfArms(document *script.Document, file folders.File, collector *report.Collector) (arms, templates database.Table[CoatOfArms]) {
	return coatofarms.Read(document, file, collector, decodeCoatsOfArms)
}

// decodeCoatsOfArms turns collected definitions into coats of arms, and the
// aliases among them into copies of the coats of arms they lead to.
func decodeCoatsOfArms(store *database.Store, collector *report.Collector, templates bool) database.Table[CoatOfArms] {
	aliases := takeAliases(store)

	table := database.Decode(store, collector, func(r *database.Reader, definition *database.Definition) *CoatOfArms {
		arms := &CoatOfArms{}

		if alias, ok := aliases[definition.Key]; ok {
			arms.AliasOf = alias.target
		} else {
			arms.CoatOfArms = coatofarms.DecodeCoatOfArms[Instance](r)
		}

		arms.Template = templates

		return arms
	})

	resolveAliases(store, table, aliases, collector)

	return table
}
