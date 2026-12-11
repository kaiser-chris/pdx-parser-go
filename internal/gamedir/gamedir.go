// Package gamedir finds the installations of the games the tests of the
// module run against, from the environment. Each game has a variable of its
// own, so that the tests can run against every game at once:
//
//	PDX_VIC3_DIR="C:/Steam/steamapps/common/Victoria 3/game"
//	PDX_EU5_DIR="C:/Steam/steamapps/common/Europa Universalis V/game"
//	PDX_CK3_DIR="C:/Steam/steamapps/common/Crusader Kings III/game"
//
// A game whose variable is not set is not tested, so that the tests that
// need no installation still pass on a machine that has none, such as a
// continuous integration runner.
//
// It imports nothing of the module, so that the tests of every package can
// use it, even those of the packages that package folders is built on.
// Package gametest builds on it for the packages above folders.
package gamedir

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Game is a game an installation can be of.
type Game struct {
	Name string

	// Variable is the environment variable that names the game folder: the
	// one holding common/ or the layers that do, such as in_game/, or its
	// parent.
	Variable string

	// Mods is the environment variable that optionally lists mod folders to
	// load on top of the game, in load order, separated by the system's
	// path list separator (; on Windows, : elsewhere).
	Mods string

	// Marker is a path below the game folder that only this game has, by
	// which a variable that names another game's folder is caught.
	Marker string
}

// The games of the module.
var (
	Victoria3          = Game{Name: "Victoria 3", Variable: "PDX_VIC3_DIR", Mods: "PDX_VIC3_MOD_DIRS", Marker: "common/buy_packages"}
	EuropaUniversalis5 = Game{Name: "Europa Universalis 5", Variable: "PDX_EU5_DIR", Mods: "PDX_EU5_MOD_DIRS", Marker: "in_game/common"}
	CrusaderKings3     = Game{Name: "Crusader Kings 3", Variable: "PDX_CK3_DIR", Mods: "PDX_CK3_MOD_DIRS", Marker: "common/landed_titles"}
)

// Games are all the games of the module.
var Games = []Game{Victoria3, EuropaUniversalis5, CrusaderKings3}

// Dir returns the folder of the game and the folders of its mods, in load
// order. A test of a game that is not set is skipped. A folder that is set
// but is not the game fails the test: it is a mistake in the setup, which a
// skip would hide.
func Dir(t *testing.T, game Game) (string, []string) {
	t.Helper()

	path := os.Getenv(game.Variable)
	if path == "" {
		t.Skipf("set %s to the game folder of %s to run this test", game.Variable, game.Name)
	}

	if !is(path, game) {
		t.Fatalf("%s names %s, which is not %s: it has no %s", game.Variable, path, game.Name, game.Marker)
	}

	var mods []string

	for _, mod := range filepath.SplitList(os.Getenv(game.Mods)) {
		if mod != "" {
			mods = append(mods, mod)
		}
	}

	return path, mods
}

// Each runs a test once for every game that is set, as a subtest named after
// the game, with its folder and the folders of its mods. With no game set, the
// test is skipped.
func Each(t *testing.T, test func(t *testing.T, game Game, dir string, mods []string)) {
	t.Helper()

	variables := make([]string, 0, len(Games))
	ran := false

	for _, game := range Games {
		variables = append(variables, game.Variable)

		if os.Getenv(game.Variable) == "" {
			continue
		}

		ran = true

		t.Run(strings.ReplaceAll(game.Name, " ", ""), func(t *testing.T) {
			dir, mods := Dir(t, game)
			test(t, game, dir, mods)
		})
	}

	if !ran {
		t.Skipf("set any of %s to a game folder to run this test", strings.Join(variables, ", "))
	}
}

// is reports whether a folder, or the game folder within it, is the game.
func is(path string, game Game) bool {
	for _, folder := range []string{path, filepath.Join(path, "game")} {
		if info, err := os.Stat(filepath.Join(folder, filepath.FromSlash(game.Marker))); err == nil && info.IsDir() {
			return true
		}
	}

	return false
}
