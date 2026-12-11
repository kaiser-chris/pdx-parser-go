// Package gametest holds what the tests share when they run against a real
// installation: the game and its mods as folders to open, run once for every
// game the environment names, and telling the mistakes in a game's own
// files, which a package rightly reports, from the gaps in the package.
//
// Package gamedir says which games are set, each by a variable of its own,
// and skips the tests of those that are not.
package gametest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/internal/gamedir"
	"github.com/kaiser-chris/pdx-parser-go/report"
)

// Game is a game an installation can be of.
type Game = gamedir.Game

// The games of the module.
var (
	Victoria3          = gamedir.Victoria3
	EuropaUniversalis5 = gamedir.EuropaUniversalis5
	CrusaderKings3     = gamedir.CrusaderKings3
)

// Sources returns the folder of the game and those of its mods, in load
// order, or skips the test when the game is not set.
func Sources(t *testing.T, game Game) []folders.Source {
	t.Helper()

	dir, mods := gamedir.Dir(t, game)

	return sources(game, dir, mods)
}

// Each runs a test once for every game that is set, as a subtest named after
// the game, with the folders of the game and its mods. With no game set, the
// test is skipped. It is for the tests of the packages that read what every
// game has in common.
func Each(t *testing.T, test func(t *testing.T, game Game, sources []folders.Source)) {
	t.Helper()

	gamedir.Each(t, func(t *testing.T, game Game, dir string, mods []string) {
		test(t, game, sources(game, dir, mods))
	})
}

// sources makes folders to open of a game and its mods.
func sources(game Game, dir string, mods []string) []folders.Source {
	sources := []folders.Source{{Name: game.Name, Path: dir}}

	for _, mod := range mods {
		sources = append(sources, folders.Source{Path: mod})
	}

	return sources
}

// Known is something a package reports about a game's files that is no gap
// in the package: a mistake in the files themselves, or a field the package
// does not read yet. It is told by the base name of the file it is in, empty
// for any file, and a fragment of the diagnostic.
type Known struct {
	File, Fragment string
}

// matches reports whether the diagnostic is the known one.
func (k Known) matches(diagnostic report.Diagnostic) bool {
	if k.File != "" && filepath.Base(diagnostic.Path) != k.File {
		return false
	}

	return strings.Contains(diagnostic.String(), k.Fragment)
}

// CheckClean fails on every warning and every unknown field among the
// diagnostics of the game alone, vanilla, but those known. The syntax errors
// of its files, such as a block that is never closed, are expected anywhere
// and only logged. With mods loaded, everything is only logged, since mods
// are not the package's to answer for.
func CheckClean(t *testing.T, vanilla bool, diagnostics report.Diagnostics, known []Known) {
	t.Helper()

	for _, diagnostic := range diagnostics {
		unknown := strings.Contains(diagnostic.Message, "unknown field") || strings.Contains(diagnostic.Message, "no kind of gene")
		syntax := diagnostic.Subject == "" && diagnostic.Severity == report.SeverityWarning

		switch {
		case diagnostic.Severity < report.SeverityWarning && !unknown:
		case !vanilla:
			t.Log(diagnostic)
		case syntax:
			t.Logf("a mistake in the game's files: %s", diagnostic)
		case isKnown(diagnostic, known):
		default:
			t.Errorf("the game should load cleanly: %s", diagnostic)
		}
	}
}

// isKnown reports whether a diagnostic is one of those known.
func isKnown(diagnostic report.Diagnostic, known []Known) bool {
	for _, k := range known {
		if k.matches(diagnostic) {
			return true
		}
	}

	return false
}
