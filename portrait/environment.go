package portrait

import (
	"strconv"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// FolderEnvironments is where the environments of portraits are.
var FolderEnvironments = folders.Folder{Path: "gfx/portraits/environments"}

// kindEnvironment is what an environment goes by in diagnostics.
const kindEnvironment = "portrait environment"

// Environment is how a portrait is lit: the cubemap of its surroundings,
// which it reflects and which lights it softly from every side, and the
// lights that light it.
type Environment struct {
	database.Definition

	// Cubemap is the path of the cubemap below the folders' root,
	// CubemapIntensity how bright it lights the portrait, and
	// CubemapYRotation how far it is turned about the vertical, in degrees,
	// when the file says.
	Cubemap          string
	CubemapIntensity database.Opt[float64]
	CubemapYRotation database.Opt[float64]

	// Lights are the lights, in the order of their numbers. An environment
	// can name another instead, lights = environment_standard, whose lights
	// it is lit by, as Crusader Kings 3 writes many: LightsOf is that name,
	// and the loaders give it the other's lights.
	Lights   []Light
	LightsOf string

	// ShadowCamera is where the shadows are cast from, when the file says.
	// An environment can name another instead, shadow_camera = full_torso,
	// whose shadow camera it casts from: ShadowCameraOf is that name, and
	// the loaders give it the other's camera where the other has one.
	ShadowCamera   database.Opt[Camera]
	ShadowCameraOf string
}

// The types of light.
const (
	LightSpot        = "spot_light"
	LightPoint       = "point_light"
	LightDirectional = "directional_light"
)

// Light is one light of an environment.
type Light struct {
	// Number is the number the file gives the light.
	Number int

	// Type is one of LightSpot, LightPoint and LightDirectional.
	Type string

	// AffectedByShadow says whether the portrait's shadow darkens the light.
	AffectedByShadow bool

	// Color is the light's colour, as bright as the light is.
	Color Color

	// Position is where a spot or point light stands, measured from
	// PositionNode, a bone of the portrait, where the file names one, and
	// otherwise from the game's origin, the portrait's feet. LookAt is the
	// point a spot or directional light points at, measured from LookAtNode
	// the same way.
	Position     Position
	PositionNode Node
	LookAt       [3]float64
	LookAtNode   Node

	// Radius is how far a spot or point light reaches, and Falloff over how
	// much of that its light fades to nothing at the end.
	Radius, Falloff float64

	// OuterConeAngle and InnerConeAngle are the angles of a spot light's
	// cone, in degrees, from its edge, where its light is gone, to the
	// middle it lights fully.
	OuterConeAngle, InnerConeAngle float64
}

// The keys of an environment and its lights.
const (
	keyCubemap          = "cubemap"
	keyCubemapIntensity = "cubemap_intensity"
	keyCubemapYRotation = "cubemap_y_rotation"
	keyLights           = "lights"
	keyShadowCamera     = "shadow_camera"
	keyType             = "type"
	keyAffectedByShadow = "affected_by_shadow"
	keyColor            = "color"
	keyPosition         = "position"
	keyPositionNode     = "position_node"
	keyLookAt           = "look_at"
	keyLookAtNode       = "look_at_node"
	keyRadius           = "radius"
	keyFalloff          = "falloff"
	keyOuterConeAngle   = "outer_cone_angle"
	keyInnerConeAngle   = "inner_cone_angle"
)

// LoadEnvironments reads the environments of a set of folders, by name.
//
// Loading never fails. Everything worth knowing about the files is in the
// diagnostics.
func LoadEnvironments(set *folders.Set) (database.Table[Environment], report.Diagnostics) {
	collector := &report.Collector{}
	store := database.Collect(set, FolderEnvironments, kindEnvironment, collector)

	table := database.Decode(store, collector, func(r *database.Reader, _ *database.Definition) *Environment {
		return decodeEnvironment(r)
	})
	borrow(table, collector)

	return table, collector.Diagnostics
}

// ReadEnvironments reads the environments of one file that has already been
// parsed. An environment can only borrow from another of the same file.
func ReadEnvironments(document *script.Document, file folders.File, collector *report.Collector) database.Table[Environment] {
	store := database.NewStore(kindEnvironment)
	store.AddDocument(document, file, collector)

	table := database.Decode(store, collector, func(r *database.Reader, _ *database.Definition) *Environment {
		return decodeEnvironment(r)
	})
	borrow(table, collector)

	return table
}

// borrow gives each environment that names another for its lights or its
// shadow camera the other's, once every file has been read so that a mod's
// change to the other applies. The other can itself borrow them, and the
// chain is followed to an environment that has its own. One whose chain
// leads to an environment that is not there, or round in a loop, is reported
// and has no lights, or casts no shadows.
func borrow(table database.Table[Environment], collector *report.Collector) {
	warn := func(environment *Environment, key, format string, args ...any) {
		origin := environment.Origin()
		collector.Addf(report.SeverityWarning, origin.Source, origin.Path, 0, 0, kindEnvironment+" "+key, format, args...)
	}

	for key, environment := range table.All() {
		if environment.LightsOf != "" {
			lender, ok := lenderOf(table, environment.LightsOf, func(other *Environment) string { return other.LightsOf }, func(other *Environment) bool { return len(other.Lights) > 0 })
			if ok {
				environment.Lights = lender.Lights
			} else {
				warn(environment, key, "is lit by the lights of %s, which has none of its own; it has none", environment.LightsOf)
			}
		}

		if environment.ShadowCameraOf != "" {
			lender, ok := lenderOf(table, environment.ShadowCameraOf, func(other *Environment) string { return other.ShadowCameraOf }, func(other *Environment) bool { return other.ShadowCamera.Set })
			if ok {
				environment.ShadowCamera = lender.ShadowCamera
			} else {
				warn(environment, key, "casts its shadows from those of %s, which has no shadow camera of its own; it casts none", environment.ShadowCameraOf)
			}
		}
	}
}

// lenderOf follows a chain of environments that each borrow from the next,
// by the name of next, from the one named to the first that has what is
// borrowed of its own. A chain without loops is no longer than there are
// environments.
func lenderOf(table database.Table[Environment], name string, next func(*Environment) string, has func(*Environment) bool) (*Environment, bool) {
	for range table.Len() {
		other, ok := table.Get(name)
		if !ok {
			return nil, false
		}

		if has(other) {
			return other, true
		}

		if name = next(other); name == "" {
			return nil, false
		}
	}

	return nil, false
}

// decodeEnvironment reads one environment.
func decodeEnvironment(r *database.Reader) *Environment {
	environment := &Environment{
		Cubemap:          r.Text(keyCubemap),
		CubemapIntensity: r.Number(keyCubemapIntensity),
		CubemapYRotation: r.Number(keyCubemapYRotation),
	}

	borrowedAt := -1

	for _, index := range r.Indices(keyLights) {
		value := r.Fields()[index].Value

		if name, ok := value.Str(); ok && !value.IsBlock() {
			environment.LightsOf, borrowedAt = name, index

			continue
		}

		if !value.IsBlock() {
			r.Warn(index, value, "%s should be a block or the name of an environment, found %s; ignored", keyLights, value.Describe())

			continue
		}

		lights := r.Child(index, value, keyLights)

		for at, field := range value.Fields {
			number, err := strconv.Atoi(field.Key)
			if err != nil {
				// Left for Finish to report as unknown.
				continue
			}

			lights.Known(field.Key)

			if !field.Value.IsBlock() {
				lights.Warn(at, field.Value, "light %d should be a block, found %s; ignored", number, field.Value.Describe())

				continue
			}

			child := lights.Child(at, field.Value, "light "+field.Key)
			environment.Lights = append(environment.Lights, decodeLight(child, number))
			child.Finish()
		}

		lights.Finish()
	}

	// The game takes either the lights written or those borrowed, and which
	// is not known, so the environment keeps its own and says so.
	if environment.LightsOf != "" && len(environment.Lights) > 0 {
		r.Warn(borrowedAt, r.Fields()[borrowedAt].Value, "%s names %s, whose lights it borrows, beside lights of its own; it keeps its own", keyLights, environment.LightsOf)
		environment.LightsOf = ""
	}

	if index, ok := r.Last(keyShadowCamera); ok {
		value := r.Fields()[index].Value

		switch name, named := value.Str(); {
		case value.IsBlock():
			child := r.Child(index, value, keyShadowCamera)
			environment.ShadowCamera = database.Some(decodeCamera(child))
			child.Finish()
		case named:
			environment.ShadowCameraOf = name
		default:
			r.Warn(index, value, "%s should be a block or the name of an environment, found %s; ignored", keyShadowCamera, value.Describe())
		}
	}

	return environment
}

// decodeLight reads one light.
func decodeLight(r *database.Reader, number int) Light {
	light := Light{
		Number:           number,
		Type:             r.Text(keyType),
		AffectedByShadow: r.FlagOr(keyAffectedByShadow, false),
		PositionNode:     node(r, keyPositionNode),
		LookAt:           vector(r, keyLookAt),
		LookAtNode:       node(r, keyLookAtNode),
		Radius:           r.NumberOr(keyRadius, 0),
		Falloff:          r.NumberOr(keyFalloff, 0),
		OuterConeAngle:   r.NumberOr(keyOuterConeAngle, 0),
		InnerConeAngle:   r.NumberOr(keyInnerConeAngle, 0),
	}

	if light.Type == "" {
		r.Missing(keyType, "the light is taken for a spot light")
		light.Type = LightSpot
	}

	light.Color, _ = color(r, keyColor)
	light.Position, _ = position(r, keyPosition)

	return light
}
