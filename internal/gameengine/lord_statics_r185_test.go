package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1220 — tribal and colour lords from real exports. The kinds
// (other_yours_anthem, other_tribe_anthem, tribe_global_pt, global_type_get,
// tribal_anthem_get, ...) are layer-null and their args don't carry the
// subject, so they were inert; the subject, scope and P/T now come from the
// raw sentence. Rows are the 2026-10 export's lines verbatim.
const lordRows = `
{"name": "Goblin Trashmaster", "oracle_text": "Other Goblins you control get +1/+1.\nSacrifice a Goblin: Destroy target artifact.", "type_line": "Creature \u2014 Goblin Warrior", "mana_cost": "{2}{R}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Goblin Trashmaster", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "other_yours_anthem", "args": [1, 1], "layer": null}, "raw": "other goblins you control get +1/+1"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "goblin", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "sacrifice a goblin: destroy target artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thurid, Mare of Destiny", "oracle_text": "Flying, lifelink\nWhenever you cast a Pegasus, Unicorn, or Horse creature spell, copy it. (The copy becomes a token.)\nOther Pegasi, Unicorns, and Horses you control get +1/+1.", "type_line": "Legendary Creature \u2014 Pegasus", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Thurid, Mare of Destiny", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["a pegasus, unicorn, or horse creature spell, copy it"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a pegasus, unicorn, or horse creature spell, copy it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "tri_tribe_anthem", "args": ["pegasi", "unicorns", "horses", 1, 1], "layer": null}, "raw": "other pegasi, unicorns, and horses you control get +1/+1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Crovax, Ascendant Hero", "oracle_text": "Other white creatures get +1/+1.\nNonwhite creatures get -1/-1.\nPay 2 life: Return Crovax to its owner's hand.", "type_line": "Legendary Creature \u2014 Human Noble", "mana_cost": "{4}{W}{W}", "cmc": 6.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Crovax, Ascendant Hero", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "color_global_pt", "args": ["white", 1, 1], "layer": null}, "raw": "other white creatures get +1/+1"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "tribe_global_pt", "args": ["nonwhite", -1, -1], "layer": null}, "raw": "nonwhite creatures get -1/-1"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": 2, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "timing_restriction": null, "raw": "pay 2 life: return ~ to its owner's hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sunken City", "oracle_text": "At the beginning of your upkeep, sacrifice this enchantment unless you pay {U}{U}.\nBlue creatures get +1/+1.", "type_line": "Enchantment", "mana_cost": "{U}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Sunken City", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, sacrifice this enchantment unless you pay {u}{u}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "tribe_global_pt", "args": ["blue", 1, 1], "layer": null}, "raw": "blue creatures get +1/+1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Creakwood Liege", "oracle_text": "Other black creatures you control get +1/+1.\nOther green creatures you control get +1/+1.\nAt the beginning of your upkeep, you may create a 1/1 black and green Worm creature token.", "type_line": "Creature \u2014 Horror", "mana_cost": "{1}{B/G}{B/G}{B/G}", "cmc": 4.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Creakwood Liege", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "other_yours_anthem", "args": [1, 1], "layer": null}, "raw": "other black creatures you control get +1/+1"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "other_yours_anthem", "args": [1, 1], "layer": null}, "raw": "other green creatures you control get +1/+1"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["worm"], "color": ["B", "G"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, you may create a 1/1 black and green worm creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Imperious Perfect", "oracle_text": "Other Elves you control get +1/+1.\n{G}, {T}: Create a 1/1 green Elf Warrior creature token.", "type_line": "Creature \u2014 Elf Warrior", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Imperious Perfect", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "other_yours_anthem", "args": [1, 1], "layer": null}, "raw": "other elves you control get +1/+1"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["green", "elf", "warrior"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{g}, {t}: create a 1/1 green elf warrior creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Lord of Atlantis", "oracle_text": "Other Merfolk get +1/+1 and have islandwalk. (They can't be blocked as long as defending player controls an Island.)", "type_line": "Creature \u2014 Merfolk", "mana_cost": "{U}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Lord of Atlantis", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "other_tribe_anthem", "args": [1, 1, "islandwalk"], "layer": null}, "raw": "other merfolk get +1/+1 and have islandwalk"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Muscle Sliver", "oracle_text": "All Sliver creatures get +1/+1.", "type_line": "Creature \u2014 Sliver", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Muscle Sliver", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "global_type_get", "args": ["sliver creatures", 1, 1], "layer": null}, "raw": "all sliver creatures get +1/+1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Master of Waves", "oracle_text": "Protection from red\nElemental creatures you control get +1/+1.\nWhen this creature enters, create a number of 1/0 blue Elemental creature tokens equal to your devotion to blue. (Each {U} in the mana costs of permanents you control counts toward your devotion to blue.)", "type_line": "Creature \u2014 Merfolk Wizard", "mana_cost": "{3}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Master of Waves", "abilities": [{"__ast_type__": "Keyword", "name": "protection", "args": [], "raw": "protection from red"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "tribal_anthem_get", "args": ["elemental creature", 1, 1], "layer": null}, "raw": "elemental creatures you control get +1/+1"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create a number of 1/0 blue elemental creature tokens equal to your devotion to blue"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, create a number of 1/0 blue elemental creature tokens equal to your devotion to blue"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func lordCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(lordRows)))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func lordCreature(gs *GameState, seat int, name, typeLine string, colors ...string) *Permanent {
	p := addBattlefield(gs, seat, name, 2, 2, "creature")
	p.Card.TypeLine = typeLine
	p.Card.Colors = colors
	return p
}

func castLord(t *testing.T, gs *GameState, c *astload.Corpus, name, typeLine string, types []string, colors ...string) *Permanent {
	t.Helper()
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("%s missing from fixture", name)
	}
	card := &Card{Name: name, AST: ast, Owner: 0, Types: types, TypeLine: typeLine, Colors: colors, BasePower: 2, BaseToughness: 2}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	gs.Seats[0].ManaPool = 20
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	DrainStack(gs)
	gs.InvalidateCharacteristicsCache()
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == card {
			return p
		}
	}
	return nil
}

func lordPT(gs *GameState, p *Permanent) [2]int { return [2]int{gs.PowerOf(p), gs.ToughnessOf(p)} }

func TestLord_OtherTribeYouControl(t *testing.T) {
	c := lordCorpus(t)
	gs := newFixtureGame(t)
	gob := lordCreature(gs, 0, "Goblin Guide", "Creature — Goblin Scout", "R")
	elf := lordCreature(gs, 0, "Llanowar Elves", "Creature — Elf Druid", "G")
	oppGob := lordCreature(gs, 1, "Opp Goblin", "Creature — Goblin", "R")
	tm := castLord(t, gs, c, "Goblin Trashmaster", "Creature — Goblin Warrior", []string{"creature"}, "R")
	if got := lordPT(gs, gob); got != [2]int{3, 3} {
		t.Errorf("your Goblin %v, want [3 3]", got)
	}
	if got := lordPT(gs, elf); got != [2]int{2, 2} {
		t.Errorf("your Elf %v, want [2 2] (not a Goblin)", got)
	}
	if got := lordPT(gs, oppGob); got != [2]int{2, 2} {
		t.Errorf("opponent's Goblin %v, want [2 2] (\"you control\")", got)
	}
	if got := lordPT(gs, tm); got != [2]int{2, 2} {
		t.Errorf("Trashmaster pumped itself: %v (\"other\")", got)
	}
}

func TestLord_GlobalTribeAndColour(t *testing.T) {
	c := lordCorpus(t)
	gs := newFixtureGame(t)
	myMer := lordCreature(gs, 0, "My Merfolk", "Creature — Merfolk Wizard", "U")
	oppMer := lordCreature(gs, 1, "Opp Merfolk", "Creature — Merfolk", "U")
	castLord(t, gs, c, "Lord of Atlantis", "Creature — Merfolk", []string{"creature"}, "U")
	if lordPT(gs, myMer) != [2]int{3, 3} || lordPT(gs, oppMer) != [2]int{3, 3} {
		t.Errorf("Lord of Atlantis: other Merfolk get +1/+1 for every player; got %v / %v", lordPT(gs, myMer), lordPT(gs, oppMer))
	}

	gs2 := newFixtureGame(t)
	blue := lordCreature(gs2, 1, "Opp Blue", "Creature — Human", "U")
	red := lordCreature(gs2, 0, "My Red", "Creature — Human", "R")
	castLord(t, gs2, c, "Sunken City", "Enchantment", []string{"enchantment"})
	if lordPT(gs2, blue) != [2]int{3, 3} || lordPT(gs2, red) != [2]int{2, 2} {
		t.Errorf("Sunken City: blue %v red %v, want [3 3] / [2 2]", lordPT(gs2, blue), lordPT(gs2, red))
	}
}

func TestLord_MultiTermAndAllSliver(t *testing.T) {
	c := lordCorpus(t)
	gs := newFixtureGame(t)
	horse := lordCreature(gs, 0, "Horse", "Creature — Horse", "W")
	uni := lordCreature(gs, 0, "Unicorn", "Creature — Unicorn", "W")
	cat := lordCreature(gs, 0, "Cat", "Creature — Cat", "W")
	castLord(t, gs, c, "Thurid, Mare of Destiny", "Legendary Creature — Pegasus", []string{"creature", "legendary"}, "W")
	if lordPT(gs, horse) != [2]int{3, 3} || lordPT(gs, uni) != [2]int{3, 3} || lordPT(gs, cat) != [2]int{2, 2} {
		t.Errorf("Thurid: horse %v unicorn %v cat %v", lordPT(gs, horse), lordPT(gs, uni), lordPT(gs, cat))
	}

	gs2 := newFixtureGame(t)
	oppSliver := lordCreature(gs2, 1, "Opp Sliver", "Creature — Sliver", "G")
	ms := castLord(t, gs2, c, "Muscle Sliver", "Creature — Sliver", []string{"creature"}, "G")
	if lordPT(gs2, oppSliver) != [2]int{3, 3} || lordPT(gs2, ms) != [2]int{3, 3} {
		t.Errorf("Muscle Sliver: all Slivers (incl. itself, any controller) +1/+1; opp %v self %v", lordPT(gs2, oppSliver), lordPT(gs2, ms))
	}
}

func TestLord_TwoColourLiege(t *testing.T) {
	c := lordCorpus(t)
	gs := newFixtureGame(t)
	g := lordCreature(gs, 0, "Green", "Creature — Elf", "G")
	gb := lordCreature(gs, 0, "Golgari", "Creature — Elf", "B", "G")
	w := lordCreature(gs, 0, "White", "Creature — Human", "W")
	castLord(t, gs, c, "Creakwood Liege", "Creature — Horror", []string{"creature"}, "B", "G")
	if lordPT(gs, g) != [2]int{3, 3} || lordPT(gs, gb) != [2]int{4, 4} || lordPT(gs, w) != [2]int{2, 2} {
		t.Errorf("Creakwood Liege: green %v black-green %v white %v, want [3 3] [4 4] [2 2]", lordPT(gs, g), lordPT(gs, gb), lordPT(gs, w))
	}
}
