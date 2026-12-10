package victoria3

import (
	"github.com/kaiser-chris/pdx-parser-go/coatofarms"
	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// The canvas a coat of arms is composed on. Positions and scales in the files
// are fractions of it, and the pattern textures are of this size.
const (
	CanvasWidth  = 768
	CanvasHeight = 512
)

// CoatOfArms is a coat of arms of Victoria 3, from
// common/coat_of_arms/coat_of_arms. The game reads what every game of its
// kind reads, which is all there is to it so far; it is a type of its own so
// that what the game adds later has a place to go.
type CoatOfArms struct {
	coatofarms.CoatOfArms[Instance]
}

// Instance is one placement of a layer, as Victoria 3 reads it. The game
// draws its layers in the order they are written.
type Instance struct {
	coatofarms.Instance
}

// Extend makes a placement of Victoria 3 from the part every game has.
func (Instance) Extend(generic coatofarms.Instance, _ *database.Reader) Instance {
	return Instance{Instance: generic}
}

// The layers of a coat of arms of Victoria 3.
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
// colours and the pictures they use. It is loaded apart from the economy,
// which has no use for them.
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
func ReadCoatOfArms(document *script.Document, file folders.File, collector *report.Collector) (arms, templates database.Table[CoatOfArms]) {
	return coatofarms.Read(document, file, collector, decodeCoatsOfArms)
}

func decodeCoatsOfArms(store *database.Store, collector *report.Collector, templates bool) database.Table[CoatOfArms] {
	return coatofarms.Decode(store, collector, templates, func(arms coatofarms.CoatOfArms[Instance]) *CoatOfArms {
		return &CoatOfArms{CoatOfArms: arms}
	})
}
