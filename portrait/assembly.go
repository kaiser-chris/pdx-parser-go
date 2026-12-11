package portrait

import (
	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// FilePortraitSettings is the file Victoria 3 and Europa Universalis 5 say
// how a portrait is put together in: the entities each age and sex is drawn
// with, under its key, and the joints the head is attached to the body by.
//
//	male = {
//		head = "male_head_entity"
//		torso = "male_body_entity"
//	}
//	attach = {
//		what = head
//		where = torso
//		joint_attachment = {
//			parent_joint = "bn_sp_thoracic"
//			child_joint = "head_root"
//		}
//	}
//	root = torso
//
// The games differ in all of it: one draws a boy with the body of a man and
// attaches the head at the chest, another gives a boy a body of his own and
// attaches the head at the base of the neck. Crusader Kings 3 keeps nothing
// but its post effects here, and says how a portrait is put together in its
// portrait types; its package reads those.
const FilePortraitSettings = "gfx/portraits/portraitsettings.txt"

// kindAssembly is what an assembly goes by in diagnostics.
const kindAssembly = "portrait assembly"

// Assembly is how a portrait is put together: what every game says about it,
// wherever it says it.
type Assembly struct {
	// Entities are the entities each group of a portrait is drawn with, by
	// the key the file writes them under, such as male, boy, adolescent_girl
	// or infant.
	Entities map[string]Entities

	// Attachments say which entity is attached to which, and by which
	// joints, in the order written.
	Attachments []Attachment

	// Root is the entity the others are attached to, such as torso, when the
	// file says. RootEntity works it out from the attachments where it does
	// not.
	Root string

	// SRGBColorPalettes says the palettes the skin, hair and eyes are
	// coloured from hold sRGB colours, which the engine takes into linear
	// light before it multiplies a diffuse map by one, as Europa Universalis
	// 5's file says; otherwise it multiplies by the colour as it is stored.
	SRGBColorPalettes bool

	// Colors are the palettes the colour genes pick the colours of the skin,
	// the eyes and the hair from, and Properties the palettes of how those
	// shine, at the same places. A file that does not name them is given
	// DefaultColors and DefaultProperties, which every game ships.
	Colors, Properties Palettes
}

// Entities are the entities one group of a portrait is drawn with, and who
// the group is for, when the file says.
type Entities struct {
	Head, Torso string

	// Sex is the sex of the characters the group is for, and MinimumAge and
	// MaximumAge the ages, in years, from which and below which it is, as
	// Crusader Kings 3's portrait types write. The other games say it by the
	// key of the group alone.
	Sex                    string
	MinimumAge, MaximumAge database.Opt[float64]
}

// Palettes are the paths of three palettes below the folders' root: one each
// for the skin, the eyes and the hair.
type Palettes struct {
	Skin, Eye, Hair string
}

// DefaultColors and DefaultProperties are the palettes every game ships, at
// the same paths, which Victoria 3 and Europa Universalis 5 do not name and
// Crusader Kings 3 names in its portrait types.
var (
	DefaultColors = Palettes{
		Skin: "gfx/portraits/skin_palette.dds",
		Eye:  "gfx/portraits/eye_palette.dds",
		Hair: "gfx/portraits/hair_palette.dds",
	}
	DefaultProperties = Palettes{
		Skin: "gfx/portraits/skin_properties_palette.dds",
		Eye:  "gfx/portraits/eye_properties_palette.dds",
		Hair: "gfx/portraits/hair_properties_palette.dds",
	}
)

// Attachment attaches one entity to another, such as the head to the torso,
// by the joints of each that are to meet.
type Attachment struct {
	What, Where string

	// Joints are the joints that meet, in the order written. The first
	// places the attached entity; the others are where the two are to stay
	// together as they move.
	Joints []JointAttachment
}

// JointAttachment is a joint of the entity attached to, Parent, and the
// joint of the attached entity that goes where it is, Child.
type JointAttachment struct {
	Parent, Child string
}

// The keys of an assembly.
const (
	keyAttach          = "attach"
	keyWhat            = "what"
	keyWhere           = "where"
	keyJointAttachment = "joint_attachment"
	keyParentJoint     = "parent_joint"
	keyChildJoint      = "child_joint"
	keyRoot            = "root"
	keyHead            = "head"
	keyTorso           = "torso"
	keySex             = "sex"
	keyMinimumAge      = "minimum_age"
	keyMaximumAge      = "maximum_age"
	keySRGBPalettes    = "srgb_color_palettes"
	keyColors          = "colors"
	keyProperties      = "properties"
	keySkin            = "skin"
	keyEye             = "eye"
	keyHair            = "hair"
)

// AssemblyKeys are the keys of an assembly that are not groups of the
// portrait, for a game's package that takes every other block for a group.
var AssemblyKeys = []string{keyAttach, keyRoot, keySRGBPalettes, keyColors, keyProperties}

// portraitSettingsOthers are the keys of portraitsettings.txt that are not
// about putting the portrait together, which other parts of a game read: the
// settings of its post effects, and in some games its ambient occlusion,
// which jomini_environment.txt holds in others.
var portraitSettingsOthers = []string{"enable_posteffects", "ssao"}

// For returns the entities a group is drawn with, by its key, such as male
// or girl.
func (a Assembly) For(group string) (Entities, bool) {
	entities, ok := a.Entities[group]

	return entities, ok
}

// Attachment returns the attachment of one entity to another, such as of
// head to torso: the last written, as the game takes a field given twice.
func (a Assembly) Attachment(what, where string) (Attachment, bool) {
	for index := len(a.Attachments) - 1; index >= 0; index-- {
		if a.Attachments[index].What == what && a.Attachments[index].Where == where {
			return a.Attachments[index], true
		}
	}

	return Attachment{}, false
}

// RootEntity returns the entity the others are attached to: Root, where the
// file says, and otherwise the first entity something is attached to that is
// not itself attached to anything, as torso is in Crusader Kings 3, which
// does not say. It is empty when nothing is attached.
func (a Assembly) RootEntity() string {
	if a.Root != "" {
		return a.Root
	}

	attached := map[string]bool{}

	for _, attachment := range a.Attachments {
		attached[attachment.What] = true
	}

	for _, attachment := range a.Attachments {
		if !attached[attachment.Where] {
			return attachment.Where
		}
	}

	return ""
}

// LoadPortraitSettings reads how a portrait is put together from
// FilePortraitSettings of a set of folders, the last of them that has the
// file, as the game reads a single file, taking the blocks under the keys of
// groups for its groups. Folders without it give an assembly of nothing, and
// say so.
//
// It is how the packages of the games that keep their assembly there read
// it; a game's own LoadAssembly is the usual way in.
//
// Loading never fails. Everything worth knowing about the file is in the
// diagnostics.
func LoadPortraitSettings(set *folders.Set, groups []string) (Assembly, report.Diagnostics) {
	collector := &report.Collector{}

	file, ok := set.Find(FilePortraitSettings)
	if !ok {
		collector.Addf(report.SeverityWarning, "", FilePortraitSettings, 0, 0, kindAssembly, "%s is in none of the folders; nothing says how a portrait is put together", FilePortraitSettings)

		return Assembly{}, collector.Diagnostics
	}

	parsed := database.ParseFiles([]folders.File{file}, collector)
	if len(parsed) == 0 {
		return Assembly{}, collector.Diagnostics
	}

	return ReadPortraitSettings(parsed[0].Document, file, collector, groups), collector.Diagnostics
}

// ReadPortraitSettings reads how a portrait is put together from a
// portraitsettings.txt that has already been parsed, taking the blocks under
// the keys of groups for its groups.
func ReadPortraitSettings(document *script.Document, file folders.File, collector *report.Collector, groups []string) Assembly {
	definition := &database.Definition{
		Key:     "portraitsettings",
		Origins: []database.Origin{{Source: file.Source, File: file.Relative, Path: file.Path}},
		Raw:     script.Node{Kind: script.KindBlock, Fields: document.Fields},
	}

	r := database.NewReader(definition, kindAssembly, collector)
	r.Known(portraitSettingsOthers...)

	assembly := DecodeAssembly(r, groups)
	r.Finish()

	return assembly
}

// DecodeAssembly reads an assembly from the block that holds it, taking the
// blocks under the keys of groups for its groups. It is for a game's package,
// which knows where its assembly is written and what its groups are called;
// the reader is left for the caller to finish, so that the game can read
// fields of its own beside.
func DecodeAssembly(r *database.Reader, groups []string) Assembly {
	assembly := Assembly{
		Entities:          map[string]Entities{},
		Root:              r.Text(keyRoot),
		SRGBColorPalettes: r.FlagOr(keySRGBPalettes, false),
		Colors:            palettes(r, keyColors, DefaultColors),
		Properties:        palettes(r, keyProperties, DefaultProperties),
	}

	for _, group := range groups {
		blocks := r.Blocks(group)
		if len(blocks) == 0 {
			continue
		}

		last := blocks[len(blocks)-1]
		child := r.Child(last.Index, last.Value, group)
		assembly.Entities[group] = Entities{
			Head:       child.Text(keyHead),
			Torso:      child.Text(keyTorso),
			Sex:        child.Text(keySex),
			MinimumAge: child.Number(keyMinimumAge),
			MaximumAge: child.Number(keyMaximumAge),
		}
		child.Finish()
	}

	for _, block := range r.Blocks(keyAttach) {
		child := r.Child(block.Index, block.Value, keyAttach)
		attachment := Attachment{What: child.Text(keyWhat), Where: child.Text(keyWhere)}

		for _, joint := range child.Blocks(keyJointAttachment) {
			grandchild := child.Child(joint.Index, joint.Value, keyJointAttachment)
			attachment.Joints = append(attachment.Joints, JointAttachment{
				Parent: grandchild.Text(keyParentJoint),
				Child:  grandchild.Text(keyChildJoint),
			})
			grandchild.Finish()
		}

		child.Finish()
		assembly.Attachments = append(assembly.Attachments, attachment)
	}

	return assembly
}

// palettes reads a block of palettes, colors or properties, each palette
// the fallback's where the block does not name it.
func palettes(r *database.Reader, key string, fallback Palettes) Palettes {
	blocks := r.Blocks(key)
	if len(blocks) == 0 {
		return fallback
	}

	last := blocks[len(blocks)-1]
	child := r.Child(last.Index, last.Value, key)

	result := Palettes{
		Skin: database.Text(child.Text(keySkin)).Or(fallback.Skin),
		Eye:  database.Text(child.Text(keyEye)).Or(fallback.Eye),
		Hair: database.Text(child.Text(keyHair)).Or(fallback.Hair),
	}

	child.Finish()

	return result
}
