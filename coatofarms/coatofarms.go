// Package coatofarms reads the coats of arms of the games that write them the
// way Victoria 3, Europa Universalis 5 and Crusader Kings 3 do: a pattern and
// a stack of emblems in common/coat_of_arms/coat_of_arms, drawn in the named
// colours of common/named_colors with the pictures of gfx/coat_of_arms.
//
// It holds what those games have in common. Each game's package has its own
// coat of arms, which embeds the one here and adds what only that game has,
// and its own LoadCoatsOfArms; reading through those is the usual way in:
//
//	data := victoria3.LoadCoatsOfArms(set)
//
//	arms, _ := data.CoatOfArms.Get("TUR")
//	color, _ := arms.Colors.Get("color1")
//	fmt.Println(color.Resolve(data.Colors, arms.Colors))
//
// The types are generic over the placement of a layer, I, because that is
// where a game can add fields of its own deep inside a coat of arms, as
// Crusader Kings 3 adds a depth to each.
package coatofarms

import (
	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// Data is the coats of arms of a set of folders, the named colours they
// are drawn in, and the pictures they draw. A is the game's own coat of arms.
//
// It is loaded apart from everything else a game holds: a game and its mods
// hold thousands of coats of arms, which only a tool that draws flags has any
// use for.
type Data[A any] struct {
	// Sources are the names of the folders that could be read, in load order.
	Sources []string

	// CoatOfArms are the coats of arms, by key.
	CoatOfArms database.Table[A]

	// Templates are the building blocks in the template blocks of the files,
	// which the game puts the coats of arms of new countries together from.
	// They are read the same way and kept apart, because they are not coats
	// of arms a country can be given.
	Templates database.Table[A]

	// Colors are the named colours, resolved.
	Colors Palette

	// Textures are the pictures on disk the coats of arms can draw.
	Textures []TextureFile

	// Diagnostics are the problems found in the files. Problems with the
	// folders themselves are in the set's own Diagnostics.
	Diagnostics report.Diagnostics
}

// DecodeStore turns the definitions collected from the coat of arms folder
// into a game's own coats of arms, once every file has been read. templates
// says the store holds the templates rather than the coats of arms
// themselves.
//
// It is how a game's package hands its own decoding to Load and Read. Most
// call database.Decode with DecodeCoatOfArms; a game whose files hold more
// than definitions, such as Crusader Kings 3 with its aliases, works on the
// store around it.
type DecodeStore[A any] func(store *database.Store, collector *report.Collector, templates bool) database.Table[A]

// FolderCoatOfArms is where the coats of arms are defined.
var FolderCoatOfArms = folders.Folder{Path: "common/coat_of_arms/coat_of_arms"}

// The names the two kinds of definition go by in diagnostics.
const (
	KindCoatOfArms = "coat of arms"
	KindTemplate   = "coat of arms template"
)

// TextureKind is which part of a coat of arms a picture can be used for.
type TextureKind uint8

const (
	// PatternTexture is a background, drawn recoloured through the coat of
	// arms' own colours.
	PatternTexture TextureKind = iota

	// ColoredEmblemTexture is an emblem whose red, green and blue stand for
	// the emblem's three colour slots.
	ColoredEmblemTexture

	// TexturedEmblemTexture is an emblem drawn in the colours it was painted
	// in.
	TexturedEmblemTexture
)

func (k TextureKind) String() string {
	switch k {
	case PatternTexture:
		return "pattern"
	case ColoredEmblemTexture:
		return "colored emblem"
	case TexturedEmblemTexture:
		return "textured emblem"
	}

	return "unknown"
}

// Folder is where the pictures of this kind are kept.
func (k TextureKind) Folder() string {
	switch k {
	case PatternTexture:
		return "gfx/coat_of_arms/patterns"
	case ColoredEmblemTexture:
		return "gfx/coat_of_arms/colored_emblems"
	case TexturedEmblemTexture:
		return "gfx/coat_of_arms/textured_emblems"
	}

	return ""
}

// TextureKinds are the kinds of picture a coat of arms draws.
var TextureKinds = []TextureKind{PatternTexture, ColoredEmblemTexture, TexturedEmblemTexture}

// TextureExtensions are the image formats the games load coat of arms
// pictures from.
var TextureExtensions = []string{".dds", ".tga", ".png"}

// TextureFile is one picture on disk that a coat of arms can draw. A file of
// a mod replaces the file of the same name of the game, as it does in the
// game itself.
type TextureFile struct {
	folders.File

	Kind TextureKind
}

// Load reads the coats of arms of a set of folders, with the colours and the
// pictures they use, decoding them with a game's decode.
//
// Loading never fails. Everything worth knowing about the files is in
// Diagnostics.
func Load[A any](set *folders.Set, decode DecodeStore[A]) *Data[A] {
	collector := &report.Collector{}
	data := &Data[A]{Sources: set.Names()}

	data.Colors = LoadPalette(set, collector)

	arms, templates := Collect(set, collector)

	data.CoatOfArms = decode(arms, collector, false)
	data.Templates = decode(templates, collector, true)

	data.Textures = LoadTextures(set, collector)
	data.Diagnostics = collector.Diagnostics

	return data
}

// Read reads the coats of arms of one file that has already been parsed: the
// definitions in it, and the templates of its template block, decoded with a
// game's decode.
//
// It is what Load does to every file of the coat of arms folder, for a tool
// that has a single file in hand rather than a whole game. file only places
// the diagnostics, so the zero value will do for a file that is not on disk.
func Read[A any](document *script.Document, file folders.File, collector *report.Collector, decode DecodeStore[A]) (arms, templates database.Table[A]) {
	armsStore := database.NewStore(KindCoatOfArms)
	templateStore := database.NewStore(KindTemplate)

	Add(document, file, armsStore, templateStore, collector)

	return decode(armsStore, collector, false), decode(templateStore, collector, true)
}

// Collect reads the coat of arms folder into two stores: the coats of arms
// themselves, and the templates.
//
// The templates of a file sit together in one template block, which every
// file that has them writes again. Read as an ordinary definition, each of
// those blocks would override the one before it and all but the last file's
// templates would be lost, so the block is opened here and its contents are
// collected as definitions of their own.
func Collect(set *folders.Set, collector *report.Collector) (arms, templates *database.Store) {
	files, diagnostics := set.Files(FolderCoatOfArms)
	collector.AddAll(diagnostics)

	arms = database.NewStore(KindCoatOfArms)
	templates = database.NewStore(KindTemplate)

	for _, parsed := range database.ParseFiles(files, collector) {
		Add(parsed.Document, parsed.File, arms, templates, collector)
	}

	return arms, templates
}

// Add adds the definitions of one parsed file to the two stores.
func Add(document *script.Document, file folders.File, arms, templates *database.Store, collector *report.Collector) {
	for _, field := range document.Fields {
		comment, _ := document.Comment(field.Line)

		if field.Key == keyTemplate && field.Value.IsBlock() {
			for _, template := range field.Value.Fields {
				comment, _ := document.Comment(template.Line)
				templates.Add(template, comment, file, collector)
			}

			continue
		}

		arms.Add(field, comment, file, collector)
	}
}

// LoadTextures lists the pictures the coats of arms of a set of folders can
// draw, in the order the game reads them.
func LoadTextures(set *folders.Set, collector *report.Collector) []TextureFile {
	var textures []TextureFile

	for _, kind := range TextureKinds {
		for _, extension := range TextureExtensions {
			folder := folders.Folder{Path: kind.Folder(), Extension: extension}

			files, diagnostics := set.Files(folder)
			collector.AddAll(diagnostics)

			for _, file := range files {
				textures = append(textures, TextureFile{File: file, Kind: kind})
			}
		}
	}

	return textures
}
