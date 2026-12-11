// Package portrait reads how the Jomini engine stages a portrait: the
// environments that light it, in gfx/portraits/environments, the cameras
// that look at it, in gfx/portraits/cameras, the settings every environment
// shares, gfx/portraits/jomini_environment.txt, and the parts of how a
// portrait is put together that every game has in common.
//
// An environment is a cubemap the portrait reflects, and a few lights:
//
//	environment_standard = {
//		cubemap = "gfx/portraits/environments/castle_interior_01.dds"
//		cubemap_intensity = 2.8
//		lights = {
//			0 = {
//				type = "spot_light"
//				color = hsv{ 0.01 0.01 5 }
//				position = cylindrical{ 340 250 -55 }
//				look_at = { 0 0 0 }
//				look_at_node = camera_torso_look_at
//				radius = 2000
//				falloff = 120
//				outer_cone_angle = 50
//				inner_cone_angle = 0
//			}
//		}
//	}
//
// A camera is where the eye stands and what it looks at:
//
//	camera_head = {
//		camera = {
//			position = cylindrical{ 150 3 0 }
//			position_node = camera_torso_look_at
//			look_at = { 0 3 0 }
//			look_at_node = bn_h_head_mid
//			fov = 20
//			camera_near_far = { 50 450 }
//		}
//	}
//
// Places are given in the game's own coordinates, in which a portrait faces
// along -z: a cylindrical position of angle 0 stands in front of it. A node
// is a bone of the portrait's skeleton, such as bn_h_head_mid, which a place
// is measured from where the file names one.
//
// # What is the engine's and what is a game's
//
// The environments, the cameras and the settings are the engine's files, and
// the three games write them alike. Where one writes something the others do
// not, it is a form the engine reads, which means the same in every game, and
// this package reads it for all of them, as package asset does: a game that
// does not write it loses nothing. Crusader Kings 3 writes a node as a block
// of nodes by portrait group, look_at_node = { default = bn_h_head_mid }, an
// environment's lights as the name of another environment whose lights it
// borrows, lights = environment_standard, as every game can its shadow
// camera, and gives its lights a node to stand at and its cubemaps a turn.
//
// How a portrait is put together is not written alike. Victoria 3 and Europa
// Universalis 5 write it in gfx/portraits/portraitsettings.txt, under the
// keys of their ages and sexes, and Crusader Kings 3 in the portrait types of
// common/portrait_types, one of which a define makes the default. This
// package holds what they have in common, Assembly, and reads the file the
// first two write with LoadPortraitSettings; each game's package has its own
// LoadAssembly, which is the usual way in:
//
//	assembly, diagnostics := crusaderkings3.LoadAssembly(set)
//	head, _ := assembly.Attachment("head", assembly.RootEntity())
//
// As everywhere in this module, reading never fails: problems are
// diagnostics.
package portrait

import (
	"math"
	"strconv"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// Node is the bone of the portrait's skeleton a place is measured from, such
// as bn_h_head_mid. Most files name one bone. Crusader Kings 3 writes a block
// of them instead, by the portrait group of the character drawn, with the
// bone of every other group under default:
//
//	look_at_node = { default = bn_h_head_mid }
//
// A node written as a name is its Default.
type Node struct {
	Default string

	// Groups are the bones of the portrait groups the block names apart from
	// default, by group.
	Groups map[string]string
}

// For returns the bone a place is measured from for a portrait of a group:
// the group's own, or the default.
func (n Node) For(group string) string {
	if bone, ok := n.Groups[group]; ok {
		return bone
	}

	return n.Default
}

// Set reports whether the file names a bone.
func (n Node) Set() bool {
	return n.Default != "" || len(n.Groups) > 0
}

// keyDefault is the key a block of nodes writes the bone of every group
// under.
const keyDefault = "default"

// node reads a node: a name, or a block of names by portrait group.
func node(r *database.Reader, key string) Node {
	index, ok := r.Last(key)
	if !ok {
		return Node{}
	}

	value := r.Fields()[index].Value

	if name, ok := value.Str(); ok && !value.IsBlock() {
		return Node{Default: name}
	}

	if !value.IsBlock() {
		r.Warn(index, value, "%s should be a name or a block of names by portrait group, found %s; ignored", key, value.Describe())

		return Node{}
	}

	child := r.Child(index, value, key)
	result := Node{}

	for at, field := range child.Fields() {
		child.Known(field.Key)

		name, ok := field.Value.Str()
		if !ok || field.Value.IsBlock() {
			child.Warn(at, field.Value, "the node of %s should be a name, found %s; ignored", field.Key, field.Value.Describe())

			continue
		}

		if field.Key == keyDefault {
			result.Default = name

			continue
		}

		if result.Groups == nil {
			result.Groups = map[string]string{}
		}

		result.Groups[field.Key] = name
	}

	child.Finish()

	return result
}

// describeNumbers describes a value that should have been a number of
// numbers: how many it has, when it is a block of numbers, so that a place
// written with two numbers says so rather than calling itself a list.
func describeNumbers(value script.Node) string {
	numbers, ok := value.Numbers()
	if !ok {
		return value.Describe()
	}

	switch len(numbers) {
	case 0:
		return "no numbers"
	case 1:
		return "one number"
	}

	return strconv.Itoa(len(numbers)) + " numbers"
}

// Position is a place, as the files write it: cylindrical, as a radius around
// the vertical, a height and an angle in degrees, or cartesian, as x, y and
// z.
type Position struct {
	Cylindrical bool
	Values      [3]float64
}

// Cartesian is the place as x, y and z in the game's coordinates. A
// cylindrical place of angle 0 stands in front of the portrait, which faces
// along -z, and one of a negative angle to its right, which the camera in
// front of it sees on its left.
func (p Position) Cartesian() [3]float64 {
	if !p.Cylindrical {
		return p.Values
	}

	radius, height, angle := p.Values[0], p.Values[1], p.Values[2]*math.Pi/180

	return [3]float64{radius * math.Sin(angle), height, -radius * math.Cos(angle)}
}

// Color is a colour as the files write it, hsv{ } or rgb{ }, as red, green
// and blue. A value above 1 is a light brighter than white.
type Color [3]float64

// The tags a value can be written with.
const (
	tagCylindrical = "cylindrical"
	tagCartesian   = "cartesian"
	tagHSV         = "hsv"
	tagRGB         = "rgb"
)

// position reads a place: cylindrical{ }, cartesian{ }, or a plain block of
// three numbers, which is cartesian.
func position(r *database.Reader, key string) (Position, bool) {
	index, ok := r.Last(key)
	if !ok {
		return Position{}, false
	}

	value := r.Fields()[index].Value
	cylindrical := false

	if value.Kind == script.KindTagged && value.Value != nil {
		switch value.Tag {
		case tagCylindrical:
			cylindrical = true
		case tagCartesian:
		default:
			r.Warn(index, value, "%s should be cylindrical or cartesian, found %s; ignored", key, value.Tag)

			return Position{}, false
		}

		value = *value.Value
	}

	numbers, ok := value.Numbers()
	if !ok || len(numbers) != 3 {
		r.Warn(index, value, "%s should be three numbers, found %s; ignored", key, describeNumbers(value))

		return Position{}, false
	}

	return Position{Cylindrical: cylindrical, Values: [3]float64(numbers)}, true
}

// vector reads a block of three numbers. Two are read as the first two, the
// third 0: Crusader Kings 3 writes look_at = { 0 0 } after a look_at of three
// numbers in several of its environments, as in environment_ep3_hagia_sophia,
// and the game takes them.
func vector(r *database.Reader, key string) [3]float64 {
	index, ok := r.Last(key)
	if !ok {
		return [3]float64{}
	}

	value := r.Fields()[index].Value

	numbers, ok := value.Numbers()
	if !ok || len(numbers) < 2 || len(numbers) > 3 {
		r.Warn(index, value, "%s should be three numbers, found %s; ignored", key, describeNumbers(value))

		return [3]float64{}
	}

	var read [3]float64
	copy(read[:], numbers)

	return read
}

// pair reads a block of two numbers.
func pair(r *database.Reader, key string) ([2]float64, bool) {
	index, ok := r.Last(key)
	if !ok {
		return [2]float64{}, false
	}

	value := r.Fields()[index].Value

	numbers, ok := value.Numbers()
	if !ok || len(numbers) != 2 {
		r.Warn(index, value, "%s should be two numbers, found %s; ignored", key, describeNumbers(value))

		return [2]float64{}, false
	}

	return [2]float64(numbers), true
}

// color reads a colour: hsv{ }, rgb{ }, or a plain block of three numbers,
// which is red, green and blue.
func color(r *database.Reader, key string) (Color, bool) {
	index, ok := r.Last(key)
	if !ok {
		return Color{}, false
	}

	value := r.Fields()[index].Value
	hsv := false

	if value.Kind == script.KindTagged && value.Value != nil {
		switch value.Tag {
		case tagHSV:
			hsv = true
		case tagRGB:
		default:
			r.Warn(index, value, "%s should be hsv or rgb, found %s; ignored", key, value.Tag)

			return Color{}, false
		}

		value = *value.Value
	}

	numbers, ok := value.Numbers()
	if !ok || len(numbers) != 3 {
		r.Warn(index, value, "%s should be three numbers, found %s; ignored", key, describeNumbers(value))

		return Color{}, false
	}

	if hsv {
		return fromHSV(numbers[0], numbers[1], numbers[2]), true
	}

	return Color(numbers), true
}

// fromHSV turns a hue, a saturation and a value into red, green and blue. The
// hue goes round once from 0 to 1, so that 1.01 is the hue of 0.01, and the
// value scales the colour, beyond 1 for a light brighter than white.
func fromHSV(hue, saturation, value float64) Color {
	hue -= math.Floor(hue)
	saturation = min(max(saturation, 0), 1)

	sector := hue * 6
	chroma := saturation
	second := chroma * (1 - math.Abs(math.Mod(sector, 2)-1))

	var red, green, blue float64

	switch int(sector) % 6 {
	case 0:
		red, green = chroma, second
	case 1:
		red, green = second, chroma
	case 2:
		green, blue = chroma, second
	case 3:
		green, blue = second, chroma
	case 4:
		red, blue = second, chroma
	default:
		red, blue = chroma, second
	}

	lightest := 1 - chroma

	return Color{(red + lightest) * value, (green + lightest) * value, (blue + lightest) * value}
}
