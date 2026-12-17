package character

import (
	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/genes"
)

// PlayedModifiers are the portrait modifiers an animation set gives a sex as
// it plays its default, for no variant, or a variant of it, which give it its
// props, as the engine's _animations.info has them: the default is dressed by
// what is written beside it, and so is a variant that writes no dressing of
// its own, as Crusader Kings 3's council sets dress theirs; a variant that
// writes its own takes only that, and that beside the default too where the
// set says force = yes. A variant the set does not have gives none.
func PlayedModifiers(set *genes.AnimationSet, variant string, packs database.Table[genes.ModifierPack], sex genes.Sex) []genes.ModifierChoice {
	animations := set.For(sex)
	if variant == "" {
		return dressed(animations.Dressing, packs)
	}

	for _, given := range animations.Variants {
		if given.Name != variant {
			continue
		}

		switch {
		case animations.Force:
			return append(dressed(given.Dressing, packs), dressed(animations.Dressing, packs)...)
		case undressed(given.Dressing):
			return dressed(animations.Dressing, packs)
		default:
			return dressed(given.Dressing, packs)
		}
	}

	return nil
}

// undressed says a dressing names no portrait modifier, pack or set.
func undressed(dressing genes.Dressing) bool {
	return len(dressing.Modifiers) == 0 && len(dressing.Packs) == 0 && len(dressing.Sets) == 0
}

// dressed are the portrait modifiers a dressing gives: of its own blocks of
// them and those of the packs it names, in that order, the game takes the
// first whose trigger holds, and of each of its sets the same, apart. A
// trigger is a condition on the character drawn, which is not decided here,
// so the block taken is the first without one, which holds for every
// character: Crusader Kings 3 ends its packs in one, the prop a character
// holds where none of the cultures or artifacts before it apply. Where every
// block has a trigger, the first is taken. A pack that is not there gives
// nothing.
func dressed(dressing genes.Dressing, packs database.Table[genes.ModifierPack]) []genes.ModifierChoice {
	blocks := dressing.Blocks()

	for _, name := range dressing.Packs {
		if pack, ok := packs.Get(name); ok {
			blocks = append(blocks, pack.Blocks()...)
		}
	}

	var choices []genes.ModifierChoice

	if len(blocks) > 0 {
		taken := blocks[0]

		for _, block := range blocks {
			if !block[0].Triggered {
				taken = block

				break
			}
		}

		choices = append(choices, taken...)
	}

	for _, set := range dressing.Sets {
		choices = append(choices, dressed(set, packs)...)
	}

	return choices
}
