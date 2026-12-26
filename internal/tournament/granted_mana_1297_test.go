package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// #1297 (mana slice): "{T}: Add ..." abilities a permanent grants to others
// never reached their subject. The export reads 'Creatures you control have
// "{T}: Add one mana of any color."' as an Activated node of the GRANTING
// card with the subject in Cost.Extra; #1256 made those nodes
// unactivatable, and nothing gave the ability to the creature, land or
// equipped creature. Rows are verbatim prod ast_dataset.jsonl entries.

type grantGame struct {
	gs     *gameengine.GameState
	corpus *astload.Corpus
}

func newGrantGame(t *testing.T) *grantGame {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(grantedManaRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(1)), nil)
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Hat = &hat.GreedyHat{}
		s.Library = []*gameengine.Card{{Name: "Library Card", Owner: i}}
	}
	return &grantGame{gs: gs, corpus: corpus}
}

func (g *grantGame) add(t *testing.T, seat int, name string, types ...string) *gameengine.Permanent {
	t.Helper()
	c := &gameengine.Card{Name: name, Owner: seat, Types: types, BasePower: 2, BaseToughness: 2}
	if ast, ok := g.corpus.Get(name); ok {
		c.AST = ast
	}
	if len(types) > 0 && types[0] == "land" {
		c.TypeLine = "basic land — " + types[len(types)-1]
	}
	p := &gameengine.Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: g.gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	g.gs.Seats[seat].Battlefield = append(g.gs.Seats[seat].Battlefield, p)
	return p
}

func (g *grantGame) castFromHand(t *testing.T, cost string) bool {
	t.Helper()
	spell := &gameengine.Card{Name: "Spell " + cost, Owner: 0, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1, CMC: 2, ManaCostString: cost}
	g.gs.Seats[0].Hand = []*gameengine.Card{spell}
	runMainPhase(g.gs, 0, true)
	for _, h := range g.gs.Seats[0].Hand {
		if h == spell {
			return false
		}
	}
	return true
}

func TestGrantedMana_CryptolithRiteCreaturesTapForAnyColour(t *testing.T) {
	g := newGrantGame(t)
	g.add(t, 0, "Cryptolith Rite", "enchantment")
	bear := g.add(t, 0, "Grizzly Bears", "creature")
	g.add(t, 0, "Forest", "land", "forest")
	if !g.castFromHand(t, "{1}{U}") {
		t.Fatal("a {1}{U} spell stayed in hand with a Forest and a creature under Cryptolith Rite")
	}
	if !bear.Tapped {
		t.Fatal("the creature was not tapped for its granted mana ability")
	}
}

func TestGrantedMana_OpponentsRiteGivesMyCreaturesNothing(t *testing.T) {
	g := newGrantGame(t)
	g.add(t, 1, "Cryptolith Rite", "enchantment")
	bear := g.add(t, 0, "Grizzly Bears", "creature")
	g.add(t, 0, "Forest", "land", "forest")
	if g.castFromHand(t, "{1}{U}") {
		t.Fatal("an opponent's Cryptolith Rite paid for my spell")
	}
	if bear.Tapped {
		t.Fatal("my creature tapped for an opponent's 'creatures you control have'")
	}
}

func TestGrantedMana_SummoningSickCreatureCantUseIt(t *testing.T) {
	g := newGrantGame(t)
	g.add(t, 0, "Cryptolith Rite", "enchantment")
	bear := g.add(t, 0, "Grizzly Bears", "creature")
	bear.SummoningSick = true
	g.add(t, 0, "Forest", "land", "forest")
	if g.castFromHand(t, "{1}{U}") || bear.Tapped {
		t.Fatal("a summoning-sick creature tapped for a granted {T} ability (CR 302.6)")
	}
}

func TestGrantedMana_ParadiseMantleOnTheEquippedCreature(t *testing.T) {
	g := newGrantGame(t)
	mantle := g.add(t, 0, "Paradise Mantle", "artifact", "equipment")
	bear := g.add(t, 0, "Grizzly Bears", "creature")
	other := g.add(t, 0, "Hill Giant", "creature")
	mantle.AttachedTo = bear
	g.add(t, 0, "Forest", "land", "forest")
	if !g.castFromHand(t, "{1}{U}") {
		t.Fatal("a {1}{U} spell stayed in hand with a Forest and a creature equipped with Paradise Mantle")
	}
	if !bear.Tapped || other.Tapped {
		t.Fatalf("equipped creature tapped=%v, unequipped creature tapped=%v; only the equipped one has the ability", bear.Tapped, other.Tapped)
	}
}

func TestGrantedMana_GiftOfParadiseLandMakesTwo(t *testing.T) {
	g := newGrantGame(t)
	forest := g.add(t, 0, "Forest", "land", "forest")
	gift := g.add(t, 0, "Gift of Paradise", "enchantment", "aura")
	gift.AttachedTo = forest
	if !g.castFromHand(t, "{U}{U}") {
		t.Fatal("a {U}{U} spell stayed in hand with one Forest enchanted by Gift of Paradise ('{T}: Add two mana of any one color')")
	}
}

func TestGrantedMana_JoragaGrantsOnlyAtLevelFive(t *testing.T) {
	for _, tc := range []struct {
		level int
		want  bool
	}{{0, false}, {5, true}} {
		g := newGrantGame(t)
		j := g.add(t, 0, "Joraga Treespeaker", "creature", "elf", "druid")
		j.SummoningSick = true // its own level 1-4 ability stays out of this
		j.Counters["level"] = tc.level
		elf := g.add(t, 0, "Elvish Warrior", "creature", "elf", "warrior")
		g.add(t, 0, "Forest", "land", "forest")
		g.castFromHand(t, "{2}{G}")
		if elf.Tapped != tc.want {
			t.Errorf("level %d: the other Elf tapped=%v, want %v (Elves get \"{T}: Add {G}{G}\" at LEVEL 5+ only)", tc.level, elf.Tapped, tc.want)
		}
	}
}

// Verbatim prod ast_dataset.jsonl rows.
const grantedManaRows = `
{"name": "Cryptolith Rite", "oracle_text": "Creatures you control have \"{T}: Add one mana of any color.\"", "type_line": "Enchantment", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Cryptolith Rite", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["creatures you control have \"{t}"]}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "creatures you control have \"{t}: add one mana of any color.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Paradise Mantle", "oracle_text": "Equipped creature has \"{T}: Add one mana of any color.\"\nEquip {1}", "type_line": "Artifact — Equipment", "mana_cost": "{0}", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Paradise Mantle", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["equipped creature has \"{t}"]}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "equipped creature has \"{t}: add one mana of any color.\""}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{1}"], "raw": "equip {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gift of Paradise", "oracle_text": "Enchant land\nWhen this Aura enters, you gain 3 life.\nEnchanted land has \"{T}: Add two mana of any one color.\"", "type_line": "Enchantment — Aura", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Gift of Paradise", "abilities": [{"__ast_type__": "Keyword", "name": "enchant land", "args": [], "raw": "enchant land"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 3, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this aura enters, you gain 3 life"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["enchanted land has \"{t}"]}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 2}, "timing_restriction": null, "raw": "enchanted land has \"{t}: add two mana of any one color.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Joraga Treespeaker", "oracle_text": "Level up {1}{G} ({1}{G}: Put a level counter on this. Level up only as a sorcery.)\nLEVEL 1-4\n1/2\n{T}: Add {G}{G}.\nLEVEL 5+\n1/4\nElves you control have \"{T}: Add {G}{G}.\"", "type_line": "Creature — Elf Druid", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Joraga Treespeaker", "abilities": [{"__ast_type__": "Keyword", "name": "level up", "args": ["{1}{g}"], "raw": "level up {1}{g}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "class_level_band", "args": [1, 4], "layer": null}, "raw": "level 1-4"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "becomes_pt", "args": [1, 2], "layer": "7b"}], "layer": null}, "raw": "1/2"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}{g}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "class_level_band", "args": [5, null], "layer": null}, "raw": "level 5+"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "becomes_pt", "args": [1, 4], "layer": "7b"}], "layer": null}, "raw": "1/4"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["elves you control have \"{t}"]}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "elves you control have \"{t}: add {g}{g}.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
