package crusaderkings3

import (
	"strings"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/coatofarms"
	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

func TestAliasesAreCopiesOfWhatTheyLeadTo(t *testing.T) {
	table, diagnostics := readArms(`
d_agder = c_agder
house_cornwall = 100031
100031 = d_cornwall
c_agder = {
	pattern = "pattern_solid.dds"
	color1 = "red"
	colored_emblem = { texture = "ce_lion.dds" color1 = "yellow" instance = { position = { 0.3 0.4 } } }
	sub = { parent = "other" }
}
d_cornwall = d_agder
`)

	for _, diagnostic := range diagnostics.Filter(report.SeverityWarning) {
		t.Errorf("unexpected diagnostic: %s", diagnostic)
	}

	if got, want := strings.Join(table.Keys(), " "), "d_agder house_cornwall 100031 c_agder d_cornwall"; got != want {
		t.Errorf("keys = %s, want %s, the aliases in the order they are written", got, want)
	}

	target, _ := table.Get("c_agder")
	if target.AliasOf != "" {
		t.Errorf("c_agder.AliasOf = %q, want none for a coat of arms of its own", target.AliasOf)
	}

	// An alias of an alias of an alias leads to c_agder all the same, and
	// one written before the coat of arms it names finds it.
	want := map[string]string{"d_agder": "c_agder", "house_cornwall": "100031", "100031": "d_cornwall", "d_cornwall": "d_agder"}

	for key, aliasOf := range want {
		arms, ok := table.Get(key)
		if !ok {
			t.Errorf("%s was dropped", key)

			continue
		}

		if arms.AliasOf != aliasOf {
			t.Errorf("%s.AliasOf = %q, want %q", key, arms.AliasOf, aliasOf)
		}

		if arms.Pattern.File != "pattern_solid.dds" || len(arms.Layers) != 2 || len(arms.Colors) != 1 {
			t.Errorf("%s = %+v, want a copy of c_agder", key, arms)
		}

		if arms.Raw.Kind == script.KindBlock || arms.Raw.Text != aliasOf {
			t.Errorf("%s.Raw = %s, want the alias as it is written", key, arms.Raw.Describe())
		}

		if arms.Key != key {
			t.Errorf("%s.Key = %q, want its own key", key, arms.Key)
		}
	}

	// A copy: changing the alias leaves the coat of arms it names alone.
	alias, _ := table.Get("d_agder")
	emblem := alias.Layers[0].(*ColoredEmblem)
	emblem.Instances[0].Position.X = 0.9
	emblem.Colors[0].Value = coatofarms.NamedColor{Name: "blue"}
	alias.Colors[0].Value = coatofarms.NamedColor{Name: "green"}

	original := target.Layers[0].(*ColoredEmblem)
	if original.Instances[0].Position.X != 0.3 || original.Colors[0].Value != (coatofarms.NamedColor{Name: "yellow"}) ||
		target.Colors[0].Value != (coatofarms.NamedColor{Name: "red"}) {
		t.Errorf("changing the alias changed c_agder: %+v", target)
	}
}

func TestAliasesThatLeadNowhereAreReportedAndKept(t *testing.T) {
	table, diagnostics := readArms(`
c_lost = c_nowhere
d_lost = c_lost
c_first = c_second
c_second = c_first
c_self = c_self
`)

	want := []string{
		"coat of arms c_lost: is an alias of c_nowhere, which is not defined; it draws nothing",
		"coat of arms d_lost: is an alias of c_nowhere, which is not defined: d_lost = c_lost = c_nowhere; it draws nothing",
		"coat of arms c_first: is an alias that goes round in a loop: c_first = c_second = c_first; it draws nothing",
		"coat of arms c_second: is an alias that goes round in a loop: c_second = c_first = c_second; it draws nothing",
		"coat of arms c_self: is an alias that goes round in a loop: c_self = c_self; it draws nothing",
	}

	warnings := diagnostics.Filter(report.SeverityWarning)
	if len(warnings) != len(want) {
		t.Errorf("diagnostics = %v, want %d", warnings, len(want))
	}

	for _, message := range want {
		found := false

		for _, diagnostic := range warnings {
			if strings.Contains(diagnostic.String(), message) {
				found = true

				break
			}
		}

		if !found {
			t.Errorf("no diagnostic %q, got %v", message, warnings)
		}
	}

	// Kept, empty, for a tool that writes the file back.
	for _, key := range []string{"c_lost", "d_lost", "c_first", "c_second", "c_self"} {
		arms, ok := table.Get(key)
		if !ok {
			t.Errorf("%s was dropped", key)

			continue
		}

		if arms.AliasOf == "" || arms.Pattern.Set() || len(arms.Layers) != 0 {
			t.Errorf("%s = %+v, want an empty alias", key, arms)
		}
	}
}

func TestAliasesFollowAModsChangeToWhatTheyLeadTo(t *testing.T) {
	collector := &report.Collector{}
	arms := database.NewStore(coatofarms.KindCoatOfArms)
	templates := database.NewStore(coatofarms.KindTemplate)

	game := folders.File{Relative: "common/coat_of_arms/coat_of_arms/01_landed_titles.txt", Path: "game.txt", Source: "game"}
	mod := folders.File{Relative: "common/coat_of_arms/coat_of_arms/zz_mod.txt", Path: "mod.txt", Source: "mod"}

	coatofarms.Add(script.Parse(`
c_agder = { pattern = "game.dds" }
d_agder = c_agder
`), game, arms, templates, collector)
	coatofarms.Add(script.Parse(`
c_agder = { pattern = "mod.dds" }
`), mod, arms, templates, collector)

	table := decodeCoatsOfArms(arms, collector, false)

	alias, _ := table.Get("d_agder")
	if alias.Pattern.File != "mod.dds" {
		t.Errorf("d_agder pattern = %q, want the mod's", alias.Pattern.File)
	}

	if origin := alias.Origin(); origin.Source != "game" {
		t.Errorf("d_agder origin = %+v, want the game file it is written in", origin)
	}

	// The store is left as it was read, alias and all.
	definition, _ := arms.Get("d_agder")
	if definition.Raw.Text != "c_agder" {
		t.Errorf("stored d_agder = %s, want the alias as it is written", definition.Raw.Describe())
	}
}
