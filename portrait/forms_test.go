package portrait

import (
	"strings"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// expectDiagnostic fails unless a diagnostic of the severity says fragment.
func expectDiagnostic(t *testing.T, diagnostics report.Diagnostics, severity report.Severity, fragment string) {
	t.Helper()

	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == severity && strings.Contains(diagnostic.Message, fragment) {
			return
		}
	}

	t.Errorf("no %s saying %q in %v", severity, fragment, diagnostics)
}

// A node written as a block names the bone of every portrait group under
// default and those of other groups under their names, as Crusader Kings 3
// writes its cameras and lights; one written as a name is the default.
func TestNodesByPortraitGroup(t *testing.T) {
	collector := &report.Collector{}
	table := ReadCameras(script.Parse(`
camera_head = {
	camera = {
		position = cylindrical{ 150 3 0 }
		position_node = { default = camera_torso_look_at }
		look_at = { 0 3 0 }
		look_at_node = { default = bn_h_head_mid elf = bn_elf_head }
	}
}
camera_odd = { camera = { look_at_node = { default = { } other = 5 } position_node = 3 } }
`), testFile, collector)

	head, _ := table.Get("camera_head")
	camera := head.Camera

	if camera.PositionNode.Default != "camera_torso_look_at" || len(camera.PositionNode.Groups) != 0 {
		t.Errorf("position node = %+v", camera.PositionNode)
	}

	if camera.LookAtNode.For("human") != "bn_h_head_mid" || camera.LookAtNode.For("elf") != "bn_elf_head" {
		t.Errorf("look at node = %+v", camera.LookAtNode)
	}

	odd, _ := table.Get("camera_odd")
	if odd.Camera.LookAtNode.Set() || odd.Camera.PositionNode.Set() {
		t.Errorf("odd camera = %+v", odd.Camera)
	}

	expectDiagnostic(t, collector.Diagnostics, report.SeverityWarning, "the node of default should be a name, found a list")
	expectDiagnostic(t, collector.Diagnostics, report.SeverityWarning, "the node of other should be a name, found 5")
	expectDiagnostic(t, collector.Diagnostics, report.SeverityWarning, "position_node should be a name or a block of names by portrait group, found 3")

	if len(collector.Diagnostics) != 3 {
		t.Errorf("diagnostics = %v, want the three nodes that are no names", collector.Diagnostics)
	}
}

// An environment that names another for its lights is lit by the other's,
// through a chain of them; one whose chain leads nowhere, or round in a loop,
// has none and says so.
func TestBorrowedLights(t *testing.T) {
	collector := &report.Collector{}
	table := ReadEnvironments(script.Parse(`
environment_standard = {
	cubemap = "c.dds"
	cubemap_y_rotation = 120
	lights = {
		0 = {
			type = "point_light"
			position = { 0 10 0 }
			position_node = { default = bn_h_head }
			look_at_node = { default = bn_h_head }
		}
	}
	shadow_camera = { fov = 10 }
}
environment_head = { lights = environment_standard shadow_camera = environment_standard }
environment_secondary = { lights = environment_head shadow_camera = environment_head }
lost = { lights = nowhere }
loop_a = { lights = loop_b }
loop_b = { lights = loop_a }
both = { lights = environment_standard lights = { 0 = { type = "spot_light" } } }
`), testFile, collector)

	standard, _ := table.Get("environment_standard")
	if rotation, ok := standard.CubemapYRotation.Get(); !ok || rotation != 120 {
		t.Errorf("cubemap turned by %v", standard.CubemapYRotation)
	}

	if light := standard.Lights[0]; light.PositionNode.Default != "bn_h_head" || light.LookAtNode.Default != "bn_h_head" {
		t.Errorf("light = %+v", light)
	}

	for _, key := range []string{"environment_head", "environment_secondary"} {
		environment, _ := table.Get(key)
		if len(environment.Lights) != 1 || environment.Lights[0].Type != LightPoint || !environment.ShadowCamera.Set {
			t.Errorf("%s = %+v, want the lights and the shadow camera of environment_standard", key, environment)
		}
	}

	for _, key := range []string{"lost", "loop_a", "loop_b"} {
		if environment, _ := table.Get(key); len(environment.Lights) != 0 {
			t.Errorf("%s has lights %+v", key, environment.Lights)
		}
	}

	if both, _ := table.Get("both"); len(both.Lights) != 1 || both.Lights[0].Type != LightSpot || both.LightsOf != "" {
		t.Errorf("both = %+v, want its own light", both)
	}

	expectDiagnostic(t, collector.Diagnostics, report.SeverityWarning, "is lit by the lights of nowhere, which has none of its own")
	expectDiagnostic(t, collector.Diagnostics, report.SeverityWarning, "is lit by the lights of loop_b")
	expectDiagnostic(t, collector.Diagnostics, report.SeverityWarning, "lights names environment_standard, whose lights it borrows, beside lights of its own")

	if len(collector.Diagnostics) != 4 {
		t.Errorf("diagnostics = %v, want the lost environment, the two of the loop and the one with both", collector.Diagnostics)
	}
}

// A look_at of two numbers is read as the first two, the third 0, as Crusader
// Kings 3 writes a second look_at in several of its environments; one of
// another count says how many it has, rather than calling itself a list.
func TestPlaceOfTwoNumbers(t *testing.T) {
	collector := &report.Collector{}
	environments := ReadEnvironments(script.Parse(`e = { lights = { 0 = { type = "spot_light" look_at = { 0 18 0 } look_at = { 3  4 } } } }`), testFile, collector)

	if len(collector.Diagnostics) != 0 {
		t.Errorf("diagnostics = %v, want none", collector.Diagnostics)
	}

	if environment, ok := environments.Get("e"); !ok || len(environment.Lights) != 1 || environment.Lights[0].LookAt != [3]float64{3, 4, 0} {
		t.Errorf("e = %+v, want its light looking at 3 4 0", environment)
	}

	collector = &report.Collector{}
	ReadEnvironments(script.Parse(`e = { lights = { 0 = { type = "spot_light" look_at = { 1 } } } }`), testFile, collector)

	expectDiagnostic(t, collector.Diagnostics, report.SeverityWarning, "look_at should be three numbers, found one number")
}

// The settings read the contrast and Crusader Kings 3's words for the bloom.
func TestReadOlderSettings(t *testing.T) {
	collector := &report.Collector{}
	settings := ReadSettings(script.Parse(`
contrast = 1.0
pivot = 0.18
bloom_width = 3.0
bloom_scale = 0.5
bright_threshold = 0.25
bloom_enabled=yes
`), testFile, collector)

	for _, diagnostic := range collector.Diagnostics {
		t.Errorf("unexpected diagnostic: %s", diagnostic)
	}

	if settings.Contrast.Or(0) != 1 || settings.Pivot.Or(0) != 0.18 {
		t.Errorf("contrast %v about %v", settings.Contrast, settings.Pivot)
	}

	if bloom, ok := settings.Bloom.Get(); !ok || !bloom.Enabled || bloom.Width != 3 || bloom.Scale != 0.5 || bloom.Threshold != 0.25 {
		t.Errorf("bloom = %+v", settings.Bloom)
	}
}

// An assembly names its palettes or is given those every game ships, its
// groups can say who they are for, and the root is worked out from the
// attachments where the file does not name it.
func TestDecodeAssembly(t *testing.T) {
	collector := &report.Collector{}
	assembly := ReadPortraitSettings(script.Parse(`
colors = { skin = "gfx/portraits/elf_skin.dds" }
male = { sex = male minimum_age = 18 head = h torso = t }
boy = { sex = male maximum_age = 18 head = h torso = b }
attach = { what = head where = torso }
attach = { what = cloak where = head }
`), testFile, collector, testGroups)

	for _, diagnostic := range collector.Diagnostics {
		t.Errorf("unexpected diagnostic: %s", diagnostic)
	}

	if assembly.Colors.Skin != "gfx/portraits/elf_skin.dds" || assembly.Colors.Hair != DefaultColors.Hair || assembly.Properties != DefaultProperties {
		t.Errorf("palettes %+v and %+v", assembly.Colors, assembly.Properties)
	}

	if male, _ := assembly.For("male"); male.Sex != "male" || male.MinimumAge.Or(0) != 18 || male.MaximumAge.Set {
		t.Errorf("a man is %+v", male)
	}

	if boy, _ := assembly.For("boy"); boy.MaximumAge.Or(0) != 18 || boy.Torso != "b" {
		t.Errorf("a boy is %+v", boy)
	}

	if root := assembly.RootEntity(); root != "torso" {
		t.Errorf("root entity = %q, want torso, to which the head is attached", root)
	}

	if root := (Assembly{Root: "body"}).RootEntity(); root != "body" {
		t.Errorf("root entity = %q, want the one the file names", root)
	}
}
