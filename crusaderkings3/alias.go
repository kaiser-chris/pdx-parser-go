package crusaderkings3

import (
	"slices"
	"strings"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// alias is a coat of arms written as the key of another one, as in
// d_agder = c_agder, or 100031 = d_cornwall for a house of Crusader Kings 3.
type alias struct {
	// target is the key the alias names.
	target string

	// raw is the value as it is written, which the store's definition is
	// given back once the coats of arms are decoded.
	raw script.Node
}

// aliasTarget returns the key a definition's value names, when the value is a
// key rather than a block. The keys of houses are numbers, so a number names
// one as well as a word does.
func aliasTarget(value script.Node) (string, bool) {
	if (value.Kind == script.KindString || value.Kind == script.KindNumber) && value.Text != "" {
		return value.Text, true
	}

	return "", false
}

// takeAliases finds the aliases among the definitions of a store, once every
// file has been read into it, and stands an empty block in for each of them,
// so that Decode reads them like any other definition rather than dropping
// them for not being blocks. resolveAliases gives the values back.
func takeAliases(store *database.Store) map[string]alias {
	aliases := map[string]alias{}

	for _, key := range store.Keys() {
		definition, _ := store.Get(key)

		target, ok := aliasTarget(definition.Raw)
		if !ok {
			continue
		}

		aliases[key] = alias{target: target, raw: definition.Raw}
		definition.Raw = script.Node{Kind: script.KindBlock, Line: definition.Raw.Line, Column: definition.Raw.Column}
	}

	return aliases
}

// resolveAliases fills every alias in with a copy of the coat of arms it
// leads to, following aliases of aliases, and gives the definitions back the
// values they were written with.
//
// An alias that leads to a key nothing defines, or round in a loop, keeps its
// place in the table, empty, so that a tool that edits the file still has it
// to write back; the game draws nothing for it either.
func resolveAliases(store *database.Store, table database.Table[CoatOfArms], aliases map[string]alias, collector *report.Collector) {
	for _, key := range store.Keys() {
		alias, ok := aliases[key]
		if !ok {
			continue
		}

		definition, _ := store.Get(key)
		definition.Raw = alias.raw

		arms, _ := table.Get(key)
		arms.Raw = alias.raw

		note := func(format string, args ...any) {
			origin := definition.Origin()
			collector.Addf(report.SeverityWarning, origin.Source, origin.Path, alias.raw.Line, alias.raw.Column,
				store.Subject(key), format, args...)
		}

		chain := []string{key}
		current := alias.target

		for {
			if slices.Contains(chain, current) {
				note("is an alias that goes round in a loop: %s; it draws nothing",
					strings.Join(append(chain, current), " = "))

				break
			}

			if next, ok := aliases[current]; ok {
				chain = append(chain, current)
				current = next.target

				continue
			}

			target, ok := table.Get(current)
			if !ok {
				if len(chain) == 1 {
					note("is an alias of %s, which is not defined; it draws nothing", current)
				} else {
					note("is an alias of %s, which is not defined: %s; it draws nothing",
						current, strings.Join(append(chain, current), " = "))
				}

				break
			}

			arms.CopyDrawing(&target.CoatOfArms)

			break
		}
	}
}
