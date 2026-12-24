package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// other_noun.go — the noun after "other" / "another".
//
// The parser writes "each other Human you control", "other creatures you
// control get +1/+0" and "another target creature" as Filter{base:
// "other"} (or "another") and drops the noun. The engine reads base
// "other" as "any permanent except the source", so:
//
//	Thalia's Lieutenant  "put a +1/+1 counter on each other Human you
//	                      control" put counters on lands and a Signet;
//	Syr Vondam           "other creatures you control get +1/+0" buffed a
//	                      single permanent, a Blood Crypt.
//
// 422 effect filters in the 2026-10 export have this shape; the noun is
// "creature(s)" in ~270 of them, a creature type in most of the rest.
//
// For each effect filter with base other/another, this pass reads the
// noun from the ability's text. A card type or "creature(s)" becomes the
// base; a creature type (CR 205.3m list) becomes base "creature" plus
// that creature type. The source stays excluded (Extra "another"). A
// plural noun on a single untargeted filter ("other creatures ... get")
// means every such permanent, so the quantifier becomes "all". The pass
// only runs when every "other/another <noun>" in the text names the same
// thing; anything else is left as exported.
//
// Trigger actor filters and costs are not touched (their dispatchers read
// "another" from the base string).

var otherNounRE = regexp.MustCompile(`\b(?:other|another) (?:target )?((?:attacking|blocking|tapped|untapped|nonland|nontoken|noncreature|nonartifact|legendary|nonlegendary) )?([a-z][a-z'’-]*)( creatures?)?\b`)

// otherNounCardTypes maps a card-type noun to the filter base.
var otherNounCardTypes = map[string]string{
	"creature": "creature", "creatures": "creature",
	"artifact": "artifact", "artifacts": "artifact",
	"enchantment": "enchantment", "enchantments": "enchantment",
	"land": "land", "lands": "land",
	"planeswalker": "planeswalker", "planeswalkers": "planeswalker",
	"permanent": "permanent", "permanents": "permanent",
}

// creatureTypes is the one-word creature type list of CR 205.3m
// (MagicCompRules-20260819.txt), lowercased.
var creatureTypes = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(creatureTypeList) {
		m[w] = true
	}
	return m
}()

const creatureTypeList = `advisor aetherborn alien ally angel antelope ape archer archon armadillo army artificer assassin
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

// creatureTypeOf returns the creature type a (possibly plural) word
// names, and whether the word was plural.
func creatureTypeOf(w string) (string, bool) {
	if creatureTypes[w] {
		return w, false
	}
	cands := []string{}
	if strings.HasSuffix(w, "ies") {
		cands = append(cands, strings.TrimSuffix(w, "ies")+"y")
	}
	if strings.HasSuffix(w, "ves") {
		cands = append(cands, strings.TrimSuffix(w, "ves")+"f")
	}
	if strings.HasSuffix(w, "men") {
		cands = append(cands, strings.TrimSuffix(w, "men")+"man")
	}
	if strings.HasSuffix(w, "es") {
		cands = append(cands, strings.TrimSuffix(w, "es"))
	}
	if strings.HasSuffix(w, "s") {
		cands = append(cands, strings.TrimSuffix(w, "s"))
	}
	for _, c := range cands {
		if creatureTypes[c] {
			return c, true
		}
	}
	return "", false
}

// otherNoun is what an "other/another <word>" phrase names.
type otherNoun struct {
	base    string
	subtype string
	adj     string
	plural  bool
}

func parseOtherNoun(word string) (otherNoun, bool) {
	if b, ok := otherNounCardTypes[word]; ok {
		return otherNoun{base: b, plural: strings.HasSuffix(word, "s")}, true
	}
	if st, plural := creatureTypeOf(word); st != "" {
		return otherNoun{base: "creature", subtype: st, plural: plural}, true
	}
	return otherNoun{}, false
}

// otherFilters collects pointers to every Filter with base other/another
// reachable from v.
func otherFilters(v reflect.Value, out *[]*gameast.Filter, depth int) {
	if depth > 24 || !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return
		}
		otherFilters(v.Elem(), out, depth+1)
	case reflect.Struct:
		if v.Type() == filterType {
			if v.CanAddr() {
				f := v.Addr().Interface().(*gameast.Filter)
				if b := strings.ToLower(strings.TrimSpace(f.Base)); b == "other" || b == "another" {
					*out = append(*out, f)
				}
			}
			return
		}
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				otherFilters(v.Field(i), out, depth+1)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			otherFilters(v.Index(i), out, depth+1)
		}
	}
}

func recoverOtherNoun(raw string, root interface{}) {
	if root == nil {
		return
	}
	var fs []*gameast.Filter
	otherFilters(reflect.ValueOf(root), &fs, 0)
	if len(fs) == 0 {
		return
	}
	ms := otherNounRE.FindAllStringSubmatch(strings.ToLower(raw), -1)
	if len(ms) == 0 {
		return
	}
	var noun otherNoun
	for i, m := range ms {
		n, ok := parseOtherNoun(m[2])
		if !ok {
			return
		}
		n.adj = strings.TrimSpace(m[1])
		if m[3] != "" {
			// "other bird creatures", "another elf creature"
			if n.base != "creature" || n.subtype == "" {
				return
			}
			n.plural = n.plural || m[3] == " creatures"
		}
		if i > 0 && (n.base != noun.base || n.subtype != noun.subtype || n.adj != noun.adj) {
			return
		}
		noun.base, noun.subtype, noun.adj = n.base, n.subtype, n.adj
		noun.plural = noun.plural || n.plural
	}
	for _, f := range fs {
		f.Base = noun.base
		if noun.subtype != "" && len(f.CreatureTypes) == 0 {
			f.CreatureTypes = []string{noun.subtype}
		}
		addExtra(f, "another")
		if noun.adj != "" {
			addExtra(f, noun.adj)
		}
		if noun.plural && !f.Targeted && len(fs) == 1 && (f.Quantifier == "" || f.Quantifier == "one") {
			f.Quantifier = "all"
		}
	}
}

func addExtra(f *gameast.Filter, e string) {
	for _, x := range f.Extra {
		if x == e {
			return
		}
	}
	f.Extra = append(f.Extra, e)
}

func postProcessOtherNoun(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			recoverOtherNoun(a.Raw, a.Effect)
		case *gameast.Triggered:
			recoverOtherNoun(a.Raw, a.Effect)
		case *gameast.Static:
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" {
				recoverOtherNoun(a.Raw, a.Modification.Args)
			}
		}
	}
	for _, f := range card.Faces {
		postProcessOtherNoun(f)
	}
}
