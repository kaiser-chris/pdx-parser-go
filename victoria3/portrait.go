package victoria3

import (
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/portrait"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// AssemblyGroups are the groups Victoria 3 draws a portrait as, each written
// under its key in gfx/portraits/portraitsettings.txt with the entities it is
// drawn with. The game tells them apart by the key alone: a boy is drawn with
// the body of a man.
var AssemblyGroups = []string{"male", "female", "boy", "girl", "adolescent_boy", "adolescent_girl", "infant"}

// LoadAssembly reads how Victoria 3 puts a portrait together, from
// gfx/portraits/portraitsettings.txt of a set of folders: the last of them
// that has the file, as the game reads a single file. Folders without it
// give an assembly of nothing, and say so.
//
// The rest of what stages a portrait, its environments, cameras and
// settings, the game writes as every game does, and package portrait reads
// it: portrait.LoadEnvironments, portrait.LoadCameras and
// portrait.LoadSettings.
//
// Loading never fails. Everything worth knowing about the file is in the
// diagnostics.
func LoadAssembly(set *folders.Set) (portrait.Assembly, report.Diagnostics) {
	return portrait.LoadPortraitSettings(set, AssemblyGroups)
}

// ReadAssembly reads how a portrait is put together from a
// portraitsettings.txt that has already been parsed. file only places the
// diagnostics, so the zero value will do for a file that is not on disk.
func ReadAssembly(document *script.Document, file folders.File, collector *report.Collector) portrait.Assembly {
	return portrait.ReadPortraitSettings(document, file, collector, AssemblyGroups)
}

// DefaultAssembly is how Victoria 3 itself puts a portrait together, for
// folders whose portraitsettings.txt is missing or does not say: a man and a
// boy drawn with the male head and body, a woman and a girl with the female
// ones, the head attached at the chest and the collarbones, and the palettes
// every game ships. Each call returns a new one, which the caller may change.
func DefaultAssembly() portrait.Assembly {
	return portrait.Assembly{
		Entities: map[string]portrait.Entities{
			"male":   {Head: "male_head_entity", Torso: "male_body_entity"},
			"female": {Head: "female_head_entity", Torso: "female_body_entity"},
			"boy":    {Head: "male_head_entity", Torso: "male_body_entity"},
			"girl":   {Head: "female_head_entity", Torso: "female_body_entity"},
		},
		Attachments: []portrait.Attachment{{What: "head", Where: "torso", Joints: []portrait.JointAttachment{
			{Parent: "bn_sp_thoracic", Child: "head_root"},
			{Parent: "bn_l_clavicle", Child: "bn_h_l_clavicle"},
			{Parent: "bn_r_clavicle", Child: "bn_h_r_clavicle"},
		}}},
		Root:       "torso",
		Colors:     portrait.DefaultColors,
		Properties: portrait.DefaultProperties,
	}
}
