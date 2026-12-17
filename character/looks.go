package character

import (
	"cmp"
	"slices"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/genes"
)

// Looks are what the game's portrait modifiers dress a character in over its
// DNA: the clothes of its station, a hat, a beard of its culture. The game
// picks one modifier of each group for a character by weights it works out
// from the character, which this package does not: one of each group is
// picked by whoever makes the character, or none, and the character is drawn
// dressed in what was picked. A group nothing is picked of is drawn with none
// of its modifiers, even one with a fallback, such as clothes, which the game
// draws a character in where it can pick none of the others: the fallback is
// one of the modifiers to pick, so that the character is seen in nothing but
// what was picked. A group that was never picked of is drawn as the game
// draws every character alike; see AlwaysApplied.
//
// The zero Looks are not Dressed: the character is drawn as its DNA alone.
type Looks struct {
	// Groups are the groups of portrait modifiers the character can be
	// dressed in, as they are drawn: the game's, or what takes their place.
	Groups []*genes.ModifierGroup

	// Dressed says whether the character is drawn in its looks at all.
	Dressed bool

	// Trying is a modifier tried on in the place of the one picked of its
	// group, and Editing one being changed, which is drawn in the place of
	// what is picked or tried on of its group, even of a group the game does
	// not pick from on its own. An empty group tries or edits nothing.
	Trying, Editing Pick

	// picked is the modifier picked of each group, by the group's key; an
	// empty name picks nothing of the group.
	picked map[string]string

	// strengths are the strengths picked within the ranges the modifiers
	// give the genes they change, by the group and the modifier, and then by
	// the place of the change: the game picks one of a range by chance, and
	// the middle of it is drawn where none is picked.
	strengths map[string]map[int]float64
}

// Pick is a modifier of a group, by their keys.
type Pick struct {
	Group, Modifier string
}

// UsageGame is the usage of a group the game picks a modifier of for every
// character; a group of usage none is only used where something names one of
// its modifiers, as an animation does its props.
const UsageGame = "game"

// GroupsOf are the groups of a table, in its order, as Looks are given them.
func GroupsOf(table database.Table[genes.ModifierGroup]) []*genes.ModifierGroup {
	var groups []*genes.ModifierGroup

	for _, group := range table.All() {
		groups = append(groups, group)
	}

	return groups
}

// Group returns a group by its key.
func (l *Looks) Group(key string) (*genes.ModifierGroup, bool) {
	for _, group := range l.Groups {
		if group.Key == key {
			return group, true
		}
	}

	return nil, false
}

// Pick picks a modifier of a group by name, or nothing of it for an empty
// name.
func (l *Looks) Pick(group, modifier string) {
	if l.picked == nil {
		l.picked = map[string]string{}
	}

	l.picked[group] = modifier
}

// Unpick has a group drawn as though nothing was ever picked of it.
func (l *Looks) Unpick(group string) {
	delete(l.picked, group)
}

// UnpickAll has every group drawn as though nothing was ever picked of it.
func (l *Looks) UnpickAll() {
	l.picked = nil
}

// Picked returns what is picked of a group, and false where nothing was
// ever picked of it.
func (l *Looks) Picked(group string) (string, bool) {
	modifier, ok := l.picked[group]

	return modifier, ok
}

// strengthKey is what the strengths of a modifier of a group are kept by.
func strengthKey(group, modifier string) string {
	return group + "/" + modifier
}

// Strength returns the strength picked for a change of a modifier, by the
// change's place among the modifier's genes, if one is that the range the
// change gives still covers: a range changed since, so as to leave it out,
// is drawn at its middle again.
func (l *Looks) Strength(group, modifier string, change int, spread genes.Range) (float64, bool) {
	value, ok := l.strengths[strengthKey(group, modifier)][change]

	return value, ok && covers(spread, value)
}

// covers reports whether a range holds a strength, whichever way round its
// ends are written.
func covers(spread genes.Range, value float64) bool {
	return value >= min(spread.Min, spread.Max) && value <= max(spread.Min, spread.Max)
}

// SetStrength picks a strength within the range a change of a modifier
// gives.
func (l *Looks) SetStrength(group, modifier string, change int, value float64) {
	if l.strengths == nil {
		l.strengths = map[string]map[int]float64{}
	}

	key := strengthKey(group, modifier)
	if l.strengths[key] == nil {
		l.strengths[key] = map[int]float64{}
	}

	l.strengths[key][change] = value
}

// UnsetStrength draws a change of a modifier at the middle of its range
// again.
func (l *Looks) UnsetStrength(group, modifier string, change int) {
	delete(l.strengths[strengthKey(group, modifier)], change)
}

// withStrengths is a modifier with the strengths picked for it: a copy in
// which each change picked a strength of that its range still covers gives
// that strength in the place of the range, or the modifier itself where none
// is picked.
func (l *Looks) withStrengths(group string, modifier *genes.PortraitModifier) *genes.PortraitModifier {
	picked := l.strengths[strengthKey(group, modifier.Name)]
	if len(picked) == 0 {
		return modifier
	}

	copied := *modifier
	copied.Genes = slices.Clone(modifier.Genes)

	for change, value := range picked {
		if change < len(copied.Genes) && copied.Genes[change].Range.Set && covers(copied.Genes[change].Range.Value, value) {
			copied.Genes[change].Value, copied.Genes[change].Range = database.Some(value), database.Opt[genes.Range]{}
		}
	}

	return &copied
}

// Choice is the modifier a group is drawn with: the one edited, the one
// tried on, or the one picked; and for a group nothing was ever picked of,
// the one the game draws every character with, if any. It reports false
// where the group is drawn with nothing.
func (l *Looks) Choice(group *genes.ModifierGroup) (*genes.PortraitModifier, bool) {
	name, touched := l.picked[group.Key]

	switch group.Key {
	case l.Editing.Group:
		name, touched = l.Editing.Modifier, true
	case l.Trying.Group:
		name, touched = l.Trying.Modifier, true
	}

	if name == "" && !touched {
		if modifier, ok := AlwaysApplied(group); ok {
			return modifier, true
		}
	}

	if name == "" {
		return nil, false
	}

	return group.Modifier(name)
}

// AlwaysApplied is the first modifier of a group the game applies to every
// character alike: at a weight above nothing that no condition changes, in a
// group without a fallback, as it always shrinks a body under its clothes by
// special_shrink_body. A group with a fallback, such as clothes, is one of
// looks to pick from, of which none is drawn until one is picked, even where
// its fallback is weighed alike for every character.
func AlwaysApplied(group *genes.ModifierGroup) (*genes.PortraitModifier, bool) {
	if group.Fallback != "" {
		return nil, false
	}

	for index := range group.Modifiers {
		if weight, ok := group.Modifiers[index].Weight.Get(); ok && weight.Unconditional() && weight.Base.Or(0) > 0 {
			return &group.Modifiers[index], true
		}
	}

	return nil, false
}

// Modifiers are the modifiers the character is drawn with, with the
// strengths picked for them, in the order the game applies them: by the
// priority of their groups, the highest last, so that it has the last word on
// a gene several change, and by the groups' keys where they are equal. None
// while the looks are not Dressed, and none of the groups the game does not
// pick from on its own, unless one of them is being edited, such as the props
// of the animations.
func (l *Looks) Modifiers() []*genes.PortraitModifier {
	if !l.Dressed {
		return nil
	}

	var groups []*genes.ModifierGroup

	for _, group := range l.Groups {
		if group.Usage == UsageGame || group.Key == l.Editing.Group {
			groups = append(groups, group)
		}
	}

	slices.SortStableFunc(groups, func(a, b *genes.ModifierGroup) int {
		if order := cmp.Compare(a.Priority.Or(0), b.Priority.Or(0)); order != 0 {
			return order
		}

		return cmp.Compare(a.Key, b.Key)
	})

	var modifiers []*genes.PortraitModifier

	for _, group := range groups {
		if modifier, ok := l.Choice(group); ok {
			modifiers = append(modifiers, l.withStrengths(group.Key, modifier))
		}
	}

	return modifiers
}

// Dressed is the character as the game draws it in its looks: its DNA with
// the modifiers applied, and the genes they add beside it. A character that
// is not dressed is its DNA alone.
func (c *Character) Dressed() genes.Dressed {
	return c.Genes.ApplyModifiers(c.DNA(), c.Sex, c.Looks.Modifiers()...)
}
