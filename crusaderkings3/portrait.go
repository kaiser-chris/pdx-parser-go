package crusaderkings3

import (
	"slices"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/portrait"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// FolderPortraitTypes is where Crusader Kings 3 says how its portraits are
// put together: a database of portrait types, each with the palettes it is
// coloured from, the groups it draws, each with the sex and the ages it is
// for, and how they are put together.
//
//	human = {
//		colors = { skin = "gfx/portraits/skin_palette.dds" ... }
//		properties = { skin = "gfx/portraits/skin_properties_palette.dds" ... }
//		male = {
//			sex = male
//			minimum_age = 18
//			head = "head_basic_entity_male"
//			torso = "male_body_entity"
//		}
//		attach = { what = head where = torso joint_attachment = { ... } }
//	}
//
// The game's gfx/portraits/portraitsettings.txt, where the other games say
// it, holds nothing but its post effects.
var FolderPortraitTypes = folders.Folder{Path: "common/portrait_types"}

// The define that names the portrait type every character is drawn as unless
// something says otherwise, which is also the portrait group the nodes of
// the cameras and lights are given for.
const (
	DefinesPortraits   = "NJominiPortraits"
	DefineDefaultGroup = "DEFAULT_PORTRAIT_GROUP"
)

// kindPortraitType is what a portrait type goes by in diagnostics.
const kindPortraitType = "portrait type"

// PortraitType is a portrait type of Crusader Kings 3, such as human, by its
// key, which is the name of its portrait group: how a portrait of it is put
// together.
type PortraitType struct {
	database.Definition

	// Assembly is how a portrait of the type is put together. Its entities
	// are those of every group the type writes, by key, such as male or boy,
	// each with the sex and the ages it is for. The file names no root, which
	// Assembly.RootEntity works out from the attachments.
	portrait.Assembly
}

// LoadPortraitTypes reads the portrait types of a set of folders, by key.
//
// Loading never fails. Everything worth knowing about the files is in the
// diagnostics.
func LoadPortraitTypes(set *folders.Set) (database.Table[PortraitType], report.Diagnostics) {
	collector := &report.Collector{}
	store := database.Collect(set, FolderPortraitTypes, kindPortraitType, collector)

	return database.Decode(store, collector, decodePortraitType), collector.Diagnostics
}

// ReadPortraitTypes reads the portrait types of one file that has already
// been parsed. file only places the diagnostics, so the zero value will do
// for a file that is not on disk.
func ReadPortraitTypes(document *script.Document, file folders.File, collector *report.Collector) database.Table[PortraitType] {
	store := database.NewStore(kindPortraitType)
	store.AddDocument(document, file, collector)

	return database.Decode(store, collector, decodePortraitType)
}

// LoadAssembly reads how Crusader Kings 3 puts a portrait together: the
// portrait type the define DEFAULT_PORTRAIT_GROUP of NJominiPortraits names,
// human in the game itself. Where the define names none, or a type that is
// not there, it is said, and the only type there is taken if there is just
// one.
//
// The rest of what stages a portrait, its environments, cameras and
// settings, the game writes as every game does, and package portrait reads
// it: portrait.LoadEnvironments, portrait.LoadCameras and
// portrait.LoadSettings. The key of the type is the portrait group whose
// nodes they are measured from, as in camera.LookAtNode.For(assembly.Key).
//
// Loading never fails. Everything worth knowing about the files is in the
// diagnostics.
func LoadAssembly(set *folders.Set) (PortraitType, report.Diagnostics) {
	types, diagnostics := LoadPortraitTypes(set)

	collector := &report.Collector{Diagnostics: diagnostics}

	// The problems of the defines are those of every define of the game,
	// which database.LoadDefines reports; only the one read here is the
	// assembly's to report.
	defines := database.LoadDefines(set, &report.Collector{})

	group := ""

	if define, ok := defines.Get(DefinesPortraits, DefineDefaultGroup); ok {
		if name, ok := define.Value.Str(); ok && !define.Value.IsBlock() {
			group = name
		} else {
			collector.Addf(report.SeverityWarning, define.Origin.Source, define.Origin.Path, define.Value.Line, define.Value.Column, DefinesPortraits,
				"%s should name a portrait type, found %s", DefineDefaultGroup, define.Value.Describe())
		}
	}

	if chosen, ok := types.Get(group); ok {
		return *chosen, collector.Diagnostics
	}

	keys := types.Keys()

	switch {
	case group == "" && len(keys) == 1:
		collector.Addf(report.SeverityWarning, "", "", 0, 0, DefinesPortraits, "%s names no portrait type; the only one, %s, is taken", DefineDefaultGroup, keys[0])
	case len(keys) == 1:
		collector.Addf(report.SeverityWarning, "", "", 0, 0, DefinesPortraits, "%s names %s, which is no portrait type; the only one, %s, is taken", DefineDefaultGroup, group, keys[0])
	case group == "":
		collector.Addf(report.SeverityWarning, "", "", 0, 0, DefinesPortraits, "%s names no portrait type, and there are %d; nothing says how a portrait is put together", DefineDefaultGroup, len(keys))

		return PortraitType{}, collector.Diagnostics
	default:
		collector.Addf(report.SeverityWarning, "", "", 0, 0, DefinesPortraits, "%s names %s, which is not among the %d portrait types; nothing says how a portrait is put together", DefineDefaultGroup, group, len(keys))

		return PortraitType{}, collector.Diagnostics
	}

	only, _ := types.Get(keys[0])

	return *only, collector.Diagnostics
}

// DefaultGroup is the portrait type the game itself draws its characters as,
// which its define DEFAULT_PORTRAIT_GROUP names.
const DefaultGroup = "human"

// DefaultAssembly is how Crusader Kings 3 itself puts a portrait of its
// DefaultGroup together, for folders whose portrait types are missing or do
// not say: heads that are entities of their own, a boy and a girl with bodies
// of their own, the head attached at the chest and the collarbones, and the
// palettes every game ships. Each call returns a new one, which the caller
// may change.
func DefaultAssembly() portrait.Assembly {
	return portrait.Assembly{
		Entities: map[string]portrait.Entities{
			"male":   {Head: "head_basic_entity_male", Torso: "male_body_entity"},
			"female": {Head: "head_basic_entity_female", Torso: "female_body_entity"},
			"boy":    {Head: "head_basic_entity_male", Torso: "boy_body_entity"},
			"girl":   {Head: "head_basic_entity_female", Torso: "girl_body_entity"},
		},
		Attachments: []portrait.Attachment{{What: "head", Where: "torso", Joints: []portrait.JointAttachment{
			{Parent: "bn_sp_thoracic", Child: "head_root"},
			{Parent: "bn_l_clavicle", Child: "bn_h_l_clavicle"},
			{Parent: "bn_r_clavicle", Child: "bn_h_r_clavicle"},
		}}},
		Colors:     portrait.DefaultColors,
		Properties: portrait.DefaultProperties,
	}
}

// decodePortraitType reads one portrait type: every block of it that is not
// one of the assembly's own keys is a group.
func decodePortraitType(r *database.Reader, _ *database.Definition) *PortraitType {
	var groups []string

	for _, field := range r.Fields() {
		if field.Value.IsBlock() && !slices.Contains(portrait.AssemblyKeys, field.Key) && !slices.Contains(groups, field.Key) {
			groups = append(groups, field.Key)
		}
	}

	return &PortraitType{Assembly: portrait.DecodeAssembly(r, groups)}
}
