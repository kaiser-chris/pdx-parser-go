// Package europauniversalis5 reads the data of Europa Universalis 5 that is
// its own. So far that is its coats of arms, which the game writes as
// Victoria 3 does; package coatofarms reads what the two have in common.
//
// It also says how the game puts a portrait together, in
// gfx/portraits/portraitsettings.txt of its main_menu layer: LoadAssembly
// reads it with the portrait groups the game draws, AssemblyGroups. The
// rest of a portrait, its genes, DNA, animations, environments, cameras and
// settings, the game writes in the engine's format, and packages genes and
// portrait read it, the DNA of common/persistent_dna included.
package europauniversalis5
