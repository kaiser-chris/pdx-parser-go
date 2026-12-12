package genes

import (
	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// The animations of a portrait are sets, such as idle, which the game plays
// a character in. A set says for each sex which state of its head and which
// of its torso the portrait starts in, the entities' own states of the .asset
// files, which play the animations and go on from one to the next:
//
//	idle = {
//		male = {
//			default = { head = "idle_entry" torso = "idle_entry" }
//
//			smoker_character_idle = {
//				animation = { head = "idle_entry" torso = "idle_entry" }
//				weight = { ... }
//				portrait_modifier = { animations_props = smoking_attachment }
//			}
//		}
//		girl = boy
//	}
//
// Beside the default, a sex can have variants, which the game picks one of
// by their weights, triggers of the character it draws, and which can dress
// the portrait with props. Portrait modifiers written beside the default
// dress the portrait whichever state it plays.
//
// A set can write what it gives every sex once, under default, in place of
// the sexes, as Crusader Kings 3 writes all of its sets:
//
//	idle = {
//		default = {
//			default = { head = "idle_entry" torso = "idle_entry" }
//		}
//	}
//
// Every sex the set does not write takes the default.
//
// Crusader Kings 3 also dresses its portraits with packs of portrait
// modifiers, by name, and sets of them, and modifiers that apply only where
// a trigger holds, and says whether a player can pick a set at the barber.
// The file is the engine's, which reads it the same for every game, so all
// of it is read here for every game; Victoria 3 and Europa Universalis 5 do
// not write it, and lose nothing by it. The packs themselves are defined in
// the .modifierpack files beside the sets, which LoadModifierPacks reads:
//
//	council_steward = {
//		portrait_modifier = {
//			trigger = { ... }
//			animations_props = steward_fp2_prop
//		}
//		portrait_modifier = {
//			animations_props = steward_prop
//		}
//	}
//
// Of the blocks of portrait modifiers a set, a variant or a pack writes, and
// those of the packs it names, the game takes the first whose trigger holds,
// a block without one always holding; see Dressing.Blocks.

// FolderAnimations is where the animations of portraits are, and
// FolderModifierPacks where the packs of portrait modifiers they name are,
// beside them in files of their own extension. Crusader Kings 3's
// _animations.info calls them .animationpack files, but the game ships them
// as .modifierpack.
var (
	FolderAnimations    = folders.Folder{Path: "gfx/portraits/portrait_animations"}
	FolderModifierPacks = folders.Folder{Path: "gfx/portraits/portrait_animations", Extension: ".modifierpack"}
)

// kindAnimation is what an animation set goes by in diagnostics, and
// kindModifierPack a pack of portrait modifiers.
const (
	kindAnimation    = "portrait animation"
	kindModifierPack = "portrait modifier pack"
)

// AnimationSet is one set of animations, such as idle, for every sex.
type AnimationSet struct {
	database.Definition

	// Sexes are the animations of each sex, in the order of Sex, those of a
	// sex the set does not write being its Default.
	Sexes [len(sexKeys)]PortraitAnimations

	// Default is what the set gives every sex it does not write, when it
	// writes one.
	Default database.Opt[PortraitAnimations]

	// Barbershop says whether a player can pick the set for a character in
	// the game's own interface, as Crusader Kings 3's barber does, when the
	// file says. Crusader Kings 3 takes yes where it does not.
	Barbershop database.Opt[bool]
}

// For returns the animations of a sex.
func (s *AnimationSet) For(sex Sex) *PortraitAnimations {
	if sex < Male || sex > Girl {
		return &PortraitAnimations{}
	}

	return &s.Sexes[sex]
}

// PortraitAnimations are the animations a set gives one sex.
type PortraitAnimations struct {
	// SameAs is the sex the file says this one is the same as, such as boy
	// for girl = boy, default for a sex the set leaves to its default, and
	// empty when it writes this one out.
	SameAs string

	// Default is the states the portrait starts in when no variant is
	// picked.
	Default StatePair

	// Dressing is the portrait modifiers written beside the default, which
	// dress the portrait whichever of the states of the set it plays, such
	// as the expression of an angry set.
	Dressing

	// Force says the dressing beside the default is added to that of every
	// variant, where otherwise a variant dressed by modifiers of its own
	// takes only those, as Crusader Kings 3 writes force = yes.
	Force bool

	// Variants are the other states the game can pick, in the order written.
	Variants []AnimationVariant
}

// StatePair is a state of the head and one of the torso, by the names their
// entities give them.
type StatePair struct {
	Head, Torso string
}

// AnimationVariant is a variant of a set, by its name. Its weight is not
// read: it depends on the character the game draws.
type AnimationVariant struct {
	Name      string
	Animation StatePair

	// Dressing is the portrait modifiers the variant dresses the portrait
	// with, such as the props it holds.
	Dressing
}

// Dressing is how a set or a variant dresses a portrait with portrait
// modifiers.
type Dressing struct {
	// Modifiers are the portrait modifiers named, in the order written.
	Modifiers []ModifierChoice

	// Packs are the packs of portrait modifiers named, as Crusader Kings 3
	// writes portrait_modifier_pack = one_handed_sword, each of which adds
	// every modifier it holds, in the order written.
	Packs []string

	// Sets are the sets of portrait modifiers, each applied apart from the
	// others, the first of its modifiers that applies to the character
	// drawn being taken, in the order written.
	Sets []Dressing
}

// Blocks are the dressing's own portrait modifiers by the block of them that
// names them, in the order written. The game takes one block of a dressing,
// the first whose trigger holds; a block that names no modifier is left out.
func (d Dressing) Blocks() [][]ModifierChoice {
	var blocks [][]ModifierChoice

	for index, choice := range d.Modifiers {
		if index == 0 || choice.Block != d.Modifiers[index-1].Block {
			blocks = append(blocks, nil)
		}

		blocks[len(blocks)-1] = append(blocks[len(blocks)-1], choice)
	}

	return blocks
}

// ModifierPack is a pack of portrait modifiers, by name, which a set or a
// variant of an animation adds to its own with portrait_modifier_pack.
type ModifierPack struct {
	database.Definition

	// Dressing is the blocks of portrait modifiers the pack holds.
	Dressing
}

// ModifierChoice names a portrait modifier of gfx/portraits/portrait_modifiers
// by its group and its own name, as animations_props = smoking_attachment
// does.
type ModifierChoice struct {
	Group, Modifier string

	// Block is which block of portrait modifiers of its dressing names it,
	// from 0, for telling the blocks apart; see Dressing.Blocks.
	Block int

	// Triggered says the block that names it has a trigger, a condition on
	// the character drawn, as Crusader Kings 3 writes some: the game takes
	// the first such block whose trigger holds, which depends on the
	// character and is not read.
	Triggered bool
}

// The keys of an animation set.
const (
	keyDefault             = "default"
	keyAnimation           = "animation"
	keyHead                = "head"
	keyTorso               = "torso"
	keyPortraitModifier    = "portrait_modifier"
	keyPortraitModifierSet = "portrait_modifier_set"
	keyModifierPack        = "portrait_modifier_pack"
	keyForce               = "force"
	keyBarbershop          = "barbershop"
	keyTrigger             = "trigger"
)

// LoadAnimations reads the animation sets of a set of folders, by name.
//
// Loading never fails. Everything worth knowing about the files is in the
// diagnostics.
func LoadAnimations(set *folders.Set) (database.Table[AnimationSet], report.Diagnostics) {
	collector := &report.Collector{}
	store := database.Collect(set, FolderAnimations, kindAnimation, collector)

	table := database.Decode(store, collector, func(r *database.Reader, _ *database.Definition) *AnimationSet {
		return decodeAnimationSet(r)
	})

	return table, collector.Diagnostics
}

// LoadModifierPacks reads the packs of portrait modifiers of a set of
// folders, by name. Only Crusader Kings 3 is known to write them.
//
// Loading never fails. Everything worth knowing about the files is in the
// diagnostics.
func LoadModifierPacks(set *folders.Set) (database.Table[ModifierPack], report.Diagnostics) {
	collector := &report.Collector{}
	store := database.Collect(set, FolderModifierPacks, kindModifierPack, collector)

	return decodeModifierPacks(store, collector), collector.Diagnostics
}

// ReadModifierPacks reads the packs of portrait modifiers of one file that
// has already been parsed.
func ReadModifierPacks(document *script.Document, file folders.File, collector *report.Collector) database.Table[ModifierPack] {
	store := database.NewStore(kindModifierPack)
	store.AddDocument(document, file, collector)

	return decodeModifierPacks(store, collector)
}

// decodeModifierPacks reads every pack of a store: its blocks of portrait
// modifiers, and the packs and sets it names, should one ever name them.
func decodeModifierPacks(store *database.Store, collector *report.Collector) database.Table[ModifierPack] {
	return database.Decode(store, collector, func(r *database.Reader, _ *database.Definition) *ModifierPack {
		pack := &ModifierPack{}

		for index, field := range r.Fields() {
			pack.Dressing.read(r, index, field)
		}

		return pack
	})
}

// ReadAnimations reads the animation sets of one file that has already been
// parsed.
func ReadAnimations(document *script.Document, file folders.File, collector *report.Collector) database.Table[AnimationSet] {
	store := database.NewStore(kindAnimation)
	store.AddDocument(document, file, collector)

	return database.Decode(store, collector, func(r *database.Reader, _ *database.Definition) *AnimationSet {
		return decodeAnimationSet(r)
	})
}

// decodeAnimationSet reads one set: the sexes it writes, and what it gives
// every other sex under default.
func decodeAnimationSet(r *database.Reader) *AnimationSet {
	set := &AnimationSet{Barbershop: r.Flag(keyBarbershop)}

	animations, sameAs := sexes(r, decodePortraitAnimations)

	if index, ok := r.Last(keyDefault); ok {
		value := r.Fields()[index].Value

		if value.IsBlock() {
			child := r.Child(index, value, keyDefault)
			set.Default = database.Some(decodePortraitAnimations(child))
			child.Finish()
		} else {
			r.Warn(index, value, "%s should be a block, found %s; ignored", keyDefault, value.Describe())
		}
	}

	for sex, key := range sexKeys {
		set.Sexes[sex] = animations[sex]
		set.Sexes[sex].SameAs = sameAs[sex]

		if fallback, ok := set.Default.Get(); ok && !r.Has(key) {
			set.Sexes[sex] = fallback
			set.Sexes[sex].SameAs = keyDefault
		}
	}

	return set
}

// decodePortraitAnimations reads the animations of one sex: the default, how
// it is dressed, and every other block a variant.
func decodePortraitAnimations(r *database.Reader) PortraitAnimations {
	animations := PortraitAnimations{Force: r.FlagOr(keyForce, false)}

	if index, ok := r.Last(keyDefault); ok {
		animations.Default = statePair(r, index)
	} else {
		r.Missing(keyDefault, "the portrait starts in no state")
	}

	for index, field := range r.Fields() {
		if field.Key == keyDefault || field.Key == keyForce {
			continue
		}

		// The dressing beside the default is the sex's own, not a variant, as
		// Europa Universalis 5 writes the expressions of its sets.
		if animations.Dressing.read(r, index, field) {
			continue
		}

		r.Known(field.Key)

		if !field.Value.IsBlock() {
			r.Warn(index, field.Value, "variant %s should be a block, found %s; ignored", field.Key, field.Value.Describe())

			continue
		}

		child := r.Child(index, field.Value, "variant "+field.Key)
		child.Known(keyWeight)

		variant := AnimationVariant{Name: field.Key}

		if at, ok := child.Last(keyAnimation); ok {
			variant.Animation = statePair(child, at)
		} else {
			child.Missing(keyAnimation, "the variant plays no state")
		}

		for at, inner := range child.Fields() {
			variant.Dressing.read(child, at, inner)
		}

		child.Finish()

		animations.Variants = append(animations.Variants, variant)
	}

	return animations
}

// read reads a field of a reader into the dressing, if it is one: a block of
// portrait modifiers, the name of a pack of them, or a set of them. It
// reports whether it was.
func (d *Dressing) read(r *database.Reader, index int, field script.Field) bool {
	switch field.Key {
	case keyPortraitModifier:
		r.Known(field.Key)

		if field.Value.IsBlock() {
			// A block that names no modifier leaves no mark, and the next
			// one is told apart from the last that named one all the same.
			block := 0
			if len(d.Modifiers) > 0 {
				block = d.Modifiers[len(d.Modifiers)-1].Block + 1
			}

			d.Modifiers = append(d.Modifiers, modifierChoices(r.Child(index, field.Value, keyPortraitModifier), block)...)
		} else {
			r.Warn(index, field.Value, "%s should be a block, found %s; ignored", field.Key, field.Value.Describe())
		}

	case keyModifierPack:
		r.Known(field.Key)

		if name, ok := field.Value.Str(); ok && !field.Value.IsBlock() {
			d.Packs = append(d.Packs, name)
		} else {
			r.Warn(index, field.Value, "%s should name a pack of portrait modifiers, found %s; ignored", field.Key, field.Value.Describe())
		}

	case keyPortraitModifierSet:
		r.Known(field.Key)

		if !field.Value.IsBlock() {
			r.Warn(index, field.Value, "%s should be a block, found %s; ignored", field.Key, field.Value.Describe())

			break
		}

		child := r.Child(index, field.Value, keyPortraitModifierSet)
		set := Dressing{}

		for at, inner := range child.Fields() {
			if inner.Key != keyPortraitModifierSet {
				set.read(child, at, inner)
			}
		}

		child.Finish()
		d.Sets = append(d.Sets, set)

	default:
		return false
	}

	return true
}

// modifierChoices reads a block of portrait modifiers, each the name of a
// modifier under the key of its group, and the trigger that decides whether
// the block applies, where it has one.
func modifierChoices(r *database.Reader, block int) []ModifierChoice {
	var choices []ModifierChoice

	triggered := r.Has(keyTrigger)
	r.Known(keyTrigger)

	for index, field := range r.Fields() {
		if field.Key == keyTrigger {
			continue
		}

		r.Known(field.Key)

		name, ok := field.Value.Str()
		if !ok || field.Value.IsBlock() {
			r.Warn(index, field.Value, "modifier group %s should name a modifier, found %s; ignored", field.Key, field.Value.Describe())

			continue
		}

		choices = append(choices, ModifierChoice{Group: field.Key, Modifier: name, Block: block, Triggered: triggered})
	}

	r.Finish()

	return choices
}

// statePair reads a block of a state of the head and one of the torso, at a
// field of a reader.
func statePair(r *database.Reader, index int) StatePair {
	value := r.Fields()[index].Value
	if !value.IsBlock() {
		r.Warn(index, value, "%s should be a block of a head and a torso, found %s; ignored", r.Fields()[index].Key, value.Describe())

		return StatePair{}
	}

	child := r.Child(index, value, r.Fields()[index].Key)
	pair := StatePair{Head: child.Text(keyHead), Torso: child.Text(keyTorso)}
	child.Finish()

	return pair
}
