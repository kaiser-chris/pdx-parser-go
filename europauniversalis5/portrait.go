package europauniversalis5

import (
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/portrait"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// AssemblyGroups are the groups Europa Universalis 5 draws a portrait as,
// each written under its key in gfx/portraits/portraitsettings.txt of its
// main_menu layer with the entities it is drawn with. They are the keys of
// Victoria 3, but a boy and a girl have bodies of their own, and an infant a
// head and a body of its own.
var AssemblyGroups = []string{"male", "female", "boy", "girl", "adolescent_boy", "adolescent_girl", "infant"}

// LoadAssembly reads how Europa Universalis 5 puts a portrait together, from
// gfx/portraits/portraitsettings.txt of a set of folders, looked for in every
// layer: the last of them that has the file, as the game reads a single
// file. Folders without it give an assembly of nothing, and say so.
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
