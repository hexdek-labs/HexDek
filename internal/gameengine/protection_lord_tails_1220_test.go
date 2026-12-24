package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1220 remainder — protection-from-X lord tails and protection-only
// lords. Rows are the prod AST export verbatim (layer null).
const protectionLordRows = `
{"name": "Feline Sovereign", "oracle_text": "Other Cats you control get +1/+1 and have protection from Dogs.\nWhenever one or more Cats you control deal combat damage to a player, destroy up to one target artifact or enchantment that player controls.", "type_line": "Creature — Cat", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Feline Sovereign", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "other_get_and_have", "args": ["cats", 1, 1, "protection from dogs"], "layer": null}, "raw": "other cats you control get +1/+1 and have protection from dogs"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "group_combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more cats you control deal combat damage to a player, destroy up to one target artifact or enchantment that player controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Haytham Kenway", "oracle_text": "Protection from Assassins\nOther Knights you control get +2/+2 and have protection from Assassins.\nWhen Haytham Kenway enters, for each opponent, exile up to one target creature that player controls until Haytham Kenway leaves the battlefield.", "type_line": "Legendary Creature — Human Knight", "mana_cost": "{2}{W}{U}", "cmc": 4.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Haytham Kenway", "abilities": [{"__ast_type__": "Keyword", "name": "protection", "args": [], "raw": "protection from assassins"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "other_get_and_have", "args": ["knights", 2, 2, "protection from assassins"], "layer": null}, "raw": "other knights you control get +2/+2 and have protection from assassins"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["opponent"]}, "body": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, for each opponent, exile up to one target creature that player controls until ~ leaves the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Absolute Grace", "oracle_text": "All creatures have protection from black.", "type_line": "Enchantment", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Absolute Grace", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "all_creatures_protection", "args": ["black"], "layer": null}, "raw": "all creatures have protection from black"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Righteous War", "oracle_text": "White creatures you control have protection from black.\nBlack creatures you control have protection from white.", "type_line": "Enchantment", "mana_cost": "{1}{W}{B}", "cmc": 3.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Righteous War", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "own_color_creatures_protection", "args": ["white", "black"], "layer": null}, "raw": "white creatures you control have protection from black"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "own_color_creatures_protection", "args": ["black", "white"], "layer": null}, "raw": "black creatures you control have protection from white"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Masked Gorgon", "oracle_text": "Green creatures and white creatures have protection from Gorgons.\nThreshold — This creature has protection from green and from white as long as there are seven or more cards in your graveyard.", "type_line": "Creature — Gorgon", "mana_cost": "{4}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Masked Gorgon", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "global_typed_have", "args": ["green creatures and white", "protection from gorgons"], "layer": null}, "raw": "green creatures and white creatures have protection from gorgons"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "threshold", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["threshold", "condition_only", "this creature has protection from green and from white as long as there are seven or more cards in your graveyard"], "layer": null}, "raw": "threshold - this creature has protection from green and from white as long as there are seven or more cards in your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func protLordCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(protectionLordRows)))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Feline Sovereign: "Other Cats you control get +1/+1 and have protection
// from Dogs." A Dog can't block your other Cat, can't damage it, and a Dog's
// ability can't target it; a non-Cat and the opponent's Cat are unaffected.
func TestProtectionLord_FelineSovereignFromDogs(t *testing.T) {
	gs := newFixtureGame(t)
	cat := lordCreature(gs, 0, "Savannah Lions Cat", "Creature — Cat", "W")
	bear := lordCreature(gs, 0, "Grizzly Bears", "Creature — Bear", "G")
	oppCat := lordCreature(gs, 1, "Opp Cat", "Creature — Cat", "W")
	dog := lordCreature(gs, 1, "Jackal Pup", "Creature — Jackal Dog", "R")
	castLord(t, gs, protLordCorpus(t), "Feline Sovereign", "Creature — Cat", []string{"creature", "cat"}, "G")

	if got := lordPT(gs, cat); got != [2]int{3, 3} {
		t.Errorf("your other Cat %v, want [3 3]", got)
	}
	if !attackerHasProtectionFromGS(gs, cat, dog) {
		t.Errorf("your Cat has no protection from a Dog")
	}
	if canBlockGS(gs, cat, dog) {
		t.Errorf("a Dog could block a Cat with protection from Dogs")
	}
	if CanBeTargetedByCombat(gs, cat, 1, dog.Card) {
		t.Errorf("a Dog's ability could target a Cat with protection from Dogs")
	}
	if attackerHasProtectionFromGS(gs, bear, dog) {
		t.Errorf("a Bear (not a Cat) got protection from Dogs")
	}
	if attackerHasProtectionFromGS(gs, oppCat, dog) {
		t.Errorf("the opponent's Cat got protection (\"you control\")")
	}
	if attackerHasProtectionFromGS(gs, cat, bear) {
		t.Errorf("protection from Dogs stopped a Bear")
	}
}

// Haytham Kenway: other Knights get +2/+2 and protection from Assassins.
func TestProtectionLord_HaythamKenwayFromAssassins(t *testing.T) {
	gs := newFixtureGame(t)
	knight := lordCreature(gs, 0, "White Knight", "Creature — Human Knight", "W")
	assassin := lordCreature(gs, 1, "Royal Assassin", "Creature — Human Assassin", "B")
	castLord(t, gs, protLordCorpus(t), "Haytham Kenway", "Legendary Creature — Human Knight", []string{"creature", "legendary"}, "W")
	if got := lordPT(gs, knight); got != [2]int{4, 4} {
		t.Errorf("Knight %v, want [4 4]", got)
	}
	if !attackerHasProtectionFromGS(gs, knight, assassin) {
		t.Errorf("Knight has no protection from an Assassin")
	}
}

// Absolute Grace: "All creatures have protection from black." No P/T —
// the protection-only lord form.
func TestProtectionLord_AbsoluteGraceAllCreatures(t *testing.T) {
	gs := newFixtureGame(t)
	mine := lordCreature(gs, 0, "Grizzly Bears", "Creature — Bear", "G")
	theirs := lordCreature(gs, 1, "Opp Bear", "Creature — Bear", "G")
	black := lordCreature(gs, 1, "Black Knight", "Creature — Human Knight", "B")
	red := lordCreature(gs, 1, "Goblin", "Creature — Goblin", "R")
	castLord(t, gs, protLordCorpus(t), "Absolute Grace", "Enchantment", []string{"enchantment"}, "W")
	for _, p := range []*Permanent{mine, theirs} {
		if !attackerHasProtectionFromGS(gs, p, black) {
			t.Errorf("%s: no protection from black", p.Card.Name)
		}
		if attackerHasProtectionFromGS(gs, p, red) {
			t.Errorf("%s: protection from red too", p.Card.Name)
		}
	}
	if got := lordPT(gs, mine); got != [2]int{2, 2} {
		t.Errorf("Absolute Grace changed P/T: %v", got)
	}
}

// Righteous War: white creatures you control have protection from black;
// black creatures you control have protection from white.
func TestProtectionLord_RighteousWar(t *testing.T) {
	gs := newFixtureGame(t)
	myWhite := lordCreature(gs, 0, "Knight", "Creature — Human Knight", "W")
	myGreen := lordCreature(gs, 0, "Bear", "Creature — Bear", "G")
	oppWhite := lordCreature(gs, 1, "Opp Knight", "Creature — Human Knight", "W")
	black := lordCreature(gs, 1, "Zombie", "Creature — Zombie", "B")
	castLord(t, gs, protLordCorpus(t), "Righteous War", "Enchantment", []string{"enchantment"}, "W", "B")
	if !attackerHasProtectionFromGS(gs, myWhite, black) {
		t.Errorf("your white creature has no protection from black")
	}
	if attackerHasProtectionFromGS(gs, myGreen, black) {
		t.Errorf("your green creature got protection from black")
	}
	if attackerHasProtectionFromGS(gs, oppWhite, black) {
		t.Errorf("the opponent's white creature got protection (\"you control\")")
	}
}

// Printed protection keeps working, and a printed creature-type quality now
// counts ("Protection from Assassins" on Haytham himself).
func TestProtection_PrintedSubtype(t *testing.T) {
	gs := newFixtureGame(t)
	h := castLord(t, gs, protLordCorpus(t), "Haytham Kenway", "Legendary Creature — Human Knight", []string{"creature", "legendary"}, "W")
	assassin := lordCreature(gs, 1, "Royal Assassin", "Creature — Human Assassin", "B")
	if h == nil || !attackerHasProtectionFromGS(gs, h, assassin) {
		t.Fatalf("Haytham's printed protection from Assassins is not applied")
	}
}

func TestLordTailKeywords_Protection(t *testing.T) {
	got := lordTailKeywords("flying and protection from white and from black")
	if len(got) != 2 || got[0] != "protection from white and from black" || got[1] != "flying" {
		t.Fatalf("lordTailKeywords = %q", got)
	}
}
