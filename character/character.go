// Package character puts together what the games draw a character's portrait
// from, as far as their files say it: how a game assembles a portrait out of a
// body and a head, the genes by the categories and names a person editing a
// face looks for, and which entities the accessory genes of a DNA and the
// portrait modifiers it is dressed in draw. A Character is a character as
// its genes make it, dressed in the modifiers picked of each group, which
// says what morphs, decals, textures and colours its portrait is drawn with,
// and why a gene changes nothing.
//
// The genes, the DNA, the portrait accessories and the modifiers are read by
// package genes, the assemblies by package portrait and the package of each
// game, and the game a set of folders is by package game. What this package
// adds is how the games use them together, which no single file says: what it
// was read off is said where each is worked out. Drawing the entities is for
// a package that reads meshes and textures, such as pdx-asset-go's.
package character

// The parts of a portrait as the games' assemblies name them, and as the
// portrait accessories name the entity a part shares its pose with.
const (
	HeadPart  = "head"
	TorsoPart = "torso"
)

// EmptyAccessory is what the genes name for an accessory that draws nothing,
// such as the hairstyle of no hair, which no portrait accessory defines.
const EmptyAccessory = "empty"
