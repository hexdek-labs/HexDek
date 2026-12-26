package gameengine

import "strings"

// changeling_types.go — Changeling (rule 702.73a): "This object is every
// creature type." Several filters compared a wanted creature type against
// the printed subtypes only, so a changeling didn't count (tape r6 g501:
// Changeling Outcast got none of the Nazgul's counters for "each Wraith you
// control"; g502: Riders of the Mark's affinity for Humans didn't count a
// changeling Shapeshifter token).

// isCreatureTypeWord reports whether w (lowercase, singular) is one of the
// creature types of rule 205.3m.
func isCreatureTypeWord(w string) bool {
	return creatureTypeWords[strings.ToLower(strings.TrimSpace(w))]
}

// permIsChangeling reports whether p has changeling, printed or granted.
func permIsChangeling(p *Permanent) bool {
	if p == nil || p.Card == nil {
		return false
	}
	if p.Flags != nil && p.Flags["kw:changeling"] > 0 {
		return true
	}
	return CardHasKeyword(p.Card, "changeling")
}

// creatureTypeWords is the one-word creature type list of rule 205.3m
// (MagicCompRules-20260819.txt), lowercased; the same list astload's
// other_noun.go carries.
var creatureTypeWords = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(creatureTypeWordList) {
		m[w] = true
	}
	return m
}()

const creatureTypeWordList = `advisor aetherborn alien ally angel antelope ape archer archon armadillo army artificer assassin
assembly-worker astartes atog aurochs avatar azra badger balloon barbarian bard basilisk bat bear
beast beaver beeble beholder berserker bird bison blinkmoth boar bringer brushwagg camarid camel
capybara caribou carrier cat centaur child chimera citizen cleric clown cockatrice construct coward
coyote crab crocodile c’tan custodes cyberman cyclops dalek dauthi demigod demon deserter detective
devil dinosaur djinn doctor dog dragon drake dreadnought drix drone druid dryad dwarf echidna
efreet egg elder eldrazi elemental elephant elf elk employee eternal eye faerie ferret fish
flagbearer fox fractal frog fungus gamer gamma gargoyle germ giant giraffe gith glimmer gnoll gnome
goat goblin god golem gorgon graveborn gremlin griffin guest hag halfling hamster harpy hedgehog
hellion hero hippo hippogriff homarid homunculus horror horse human hydra hyena illusion imp
incarnation inhuman inkling inquisitor insect jackal jellyfish juggernaut kangaroo kavu kirin
kithkin knight kobold kor kraken kree llama lamia lammasu leech lemur leviathan lhurgoyf licid
lizard lobster manticore masticore mercenary merfolk metathran minion minotaur mite mole monger
mongoose monk monkey moogle moonfolk mount mouse mutant myr mystic nautilus necron nephilim
nightmare nightstalker ninja noble noggle nomad nymph octopus ogre ooze orb orc orgg otter ouphe ox
oyster pangolin peasant pegasus pentavite performer pest phelddagrif phoenix phyrexian pilot
pincher pirate plant platypus porcupine possum praetor primarch prism processor qu rabbit raccoon
ranger rat rebel reflection rhino rigger robot rogue sable salamander samurai sand saproling satyr
scarecrow scientist scion scorpion scout sculpture seal serf serpent servo shade shaman
shapeshifter shark sheep shi’ar siren skeleton skrull skunk slith sliver sloth slug snail snake
soldier soltari sorcerer spawn specter spellshaper sphinx spider spike spirit splinter sponge spy
squid squirrel starfish surrakar survivor symbiote synth tentacle tetravite thalakos thopter thrull
tiefling toy treefolk trilobite triskelavite troll turtle tyranid unicorn utrom vampire varmint
vedalken villain volver wall walrus warlock warrior weasel weird werewolf whale wizard wolf
wolverine wombat worm wraith wurm yeti zombie`

// resolvingTextHasTokenChangeling: the resolving trigger's text, or the
// source card's text, creates a token "with changeling".
func resolvingTextHasTokenChangeling(gs *GameState, src *Permanent) bool {
	raw := ""
	if gs != nil && len(gs.resolvingItems) > 0 {
		if it := gs.resolvingItems[len(gs.resolvingItems)-1]; it != nil {
			if it.Trigger != nil {
				raw = it.Trigger.Raw
			} else if it.Card != nil {
				raw = OracleTextLower(it.Card)
			}
		}
	}
	if raw == "" && src != nil && src.Card != nil {
		raw = OracleTextLower(src.Card)
	}
	return strings.Contains(strings.ToLower(raw), "token with changeling")
}
