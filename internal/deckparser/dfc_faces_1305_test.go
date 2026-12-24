package deckparser

import (
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1305 — transforming double-faced cards. The AST export merges both
// faces into one ability list; the card builder splits it with the
// oracle face texts. Rows are verbatim prod ast_dataset.jsonl entries and
// the matching oracle-cards.json entries (fields trimmed).
const dfcASTRows = `
{"name": "Delver of Secrets // Insectile Aberration", "oracle_text": "At the beginning of your upkeep, look at the top card of your library. You may reveal that card. If an instant or sorcery card is revealed this way, transform this creature.\nFlying", "type_line": "Creature — Human Wizard // Creature — Human Insect", "mana_cost": "", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Delver of Secrets // Insectile Aberration", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "LookAt", "kind": "look_at", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "zone": "library_top_n", "count": 1}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, look at the top card of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may reveal that card"], "layer": null}], "layer": null}, "raw": "you may reveal that card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["an instant or sorcery card is revealed this way", "transform this creature"], "layer": null}, "raw": "if an instant or sorcery card is revealed this way, transform this creature"}, {"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Westvale Abbey // Ormendahl, Profane Prince", "oracle_text": "{T}: Add {C}.\n{5}, {T}, Pay 1 life: Create a 1/1 white and black Human Cleric creature token.\n{5}, {T}, Sacrifice five creatures: Transform this land, then untap it.\nFlying, lifelink, indestructible, haste", "type_line": "Land // Legendary Creature — Demon", "mana_cost": "", "cmc": 0.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Westvale Abbey // Ormendahl, Profane Prince", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{5}", "generic": 5, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": 1, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["white", "and", "black", "human", "cleric"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{5}, {t}, pay 1 life: create a 1/1 white and black human cleric creature token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{5}", "generic": 5, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 5, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, {"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "timing_restriction": null, "raw": "{5}, {t}, sacrifice five creatures: transform this land, then untap it"}, {"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Keyword", "name": "indestructible", "args": [], "raw": "indestructible"}, {"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Duskwatch Recruiter // Krallenhorde Howler", "oracle_text": "{2}{G}: Look at the top three cards of your library. You may reveal a creature card from among them and put it into your hand. Put the rest on the bottom of your library in any order.\nAt the beginning of each upkeep, if no spells were cast last turn, transform this creature.\nCreature spells you cast cost {1} less to cast.\nAt the beginning of each upkeep, if a player cast two or more spells last turn, transform this creature.", "type_line": "Creature — Human Warrior Werewolf // Creature — Werewolf", "mana_cost": "", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Duskwatch Recruiter // Krallenhorde Howler", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "LookAt", "kind": "look_at", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "zone": "library_top_n", "count": 1}, "timing_restriction": null, "raw": "{2}{g}: look at the top three cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["creature"]}, "destination": "hand", "count": 1, "optional": true, "shuffle_after": false, "reveal": true, "rest": null}], "layer": null}, "raw": "you may reveal a creature card from among them and put it into your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "library_bottom", "args": [], "layer": null}, "raw": "put the rest on the bottom of your library in any order"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "no_spells_cast_last_turn", "args": []}, "body": {"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each upkeep, if no spells were cast last turn, transform this creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "colored_cost_reduce", "args": ["creature", "{1}"], "layer": null}, "raw": "creature spells you cast cost {1} less to cast"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "two_plus_spells_cast_last_turn", "args": []}, "body": {"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each upkeep, if a player cast two or more spells last turn, transform this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Joshua, Phoenix's Dominant // Phoenix, Warden of Fire", "oracle_text": "When Joshua enters, discard up to two cards, then draw that many cards.\n{3}{R}{W}, {T}: Exile Joshua, then return it to the battlefield transformed under its owner's control. Activate only as a sorcery.\n(As this Saga enters and after your draw step, add a lore counter.)\nI, II — Rising Flames — Phoenix deals 2 damage to each opponent.\nIII — Flames of Rebirth — Return any number of target creature cards with total mana value 6 or less from your graveyard to the battlefield. Exile Phoenix, then return it to the battlefield (front face up).\nFlying, lifelink", "type_line": "Legendary Creature — Human Noble Wizard // Legendary Enchantment Creature — Saga Phoenix", "mana_cost": "", "cmc": 3.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Joshua, Phoenix's Dominant // Phoenix, Warden of Fire", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Discard", "kind": "discard", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "controller"}, {"__ast_type__": "Draw", "kind": "draw", "count": "that_many", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, discard up to two cards, then draw that many cards"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}]}, "timing_restriction": "sorcery", "raw": "{3}{r}{w}, {t}: exile ~, then return it to the battlefield transformed under its owner's control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": [["I", "II"], "rising flames - phoenix deals 2 damage to each opponent"], "layer": null}, "raw": "i, ii - rising flames - phoenix deals 2 damage to each opponent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["III", "flames of rebirth - return any number of target creature cards with total mana value 6 or less from your graveyard to the battlefield"], "layer": null}, "raw": "iii - flames of rebirth - return any number of target creature cards with total mana value 6 or less from your graveyard to the battlefield"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["III", "exile phoenix, then return it to the battlefield"], "layer": null}, "raw": "iii - exile phoenix, then return it to the battlefield "}, {"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

const dfcOracle = `[{"name": "Westvale Abbey // Ormendahl, Profane Prince", "layout": "transform", "power": null, "toughness": null, "colors": null, "type_line": "Land // Legendary Creature — Demon", "card_faces": [{"name": "Westvale Abbey", "mana_cost": "", "type_line": "Land", "oracle_text": "{T}: Add {C}.\n{5}, {T}, Pay 1 life: Create a 1/1 white and black Human Cleric creature token.\n{5}, {T}, Sacrifice five creatures: Transform this land, then untap it.", "colors": [], "power": null, "toughness": null}, {"name": "Ormendahl, Profane Prince", "mana_cost": "", "type_line": "Legendary Creature — Demon", "oracle_text": "Flying, lifelink, indestructible, haste", "colors": ["B"], "power": "9", "toughness": "7"}]}, {"name": "Duskwatch Recruiter // Krallenhorde Howler", "layout": "transform", "power": null, "toughness": null, "colors": null, "type_line": "Creature — Human Warrior Werewolf // Creature — Werewolf", "card_faces": [{"name": "Duskwatch Recruiter", "mana_cost": "{1}{G}", "type_line": "Creature — Human Warrior Werewolf", "oracle_text": "{2}{G}: Look at the top three cards of your library. You may reveal a creature card from among them and put it into your hand. Put the rest on the bottom of your library in any order.\nAt the beginning of each upkeep, if no spells were cast last turn, transform this creature.", "colors": ["G"], "power": "2", "toughness": "2"}, {"name": "Krallenhorde Howler", "mana_cost": "", "type_line": "Creature — Werewolf", "oracle_text": "Creature spells you cast cost {1} less to cast.\nAt the beginning of each upkeep, if a player cast two or more spells last turn, transform this creature.", "colors": ["G"], "power": "3", "toughness": "3"}]}, {"name": "Delver of Secrets // Insectile Aberration", "layout": "transform", "power": null, "toughness": null, "colors": null, "type_line": "Creature — Human Wizard // Creature — Human Insect", "card_faces": [{"name": "Delver of Secrets", "mana_cost": "{U}", "type_line": "Creature — Human Wizard", "oracle_text": "At the beginning of your upkeep, look at the top card of your library. You may reveal that card. If an instant or sorcery card is revealed this way, transform this creature.", "colors": ["U"], "power": "1", "toughness": "1"}, {"name": "Insectile Aberration", "mana_cost": "", "type_line": "Creature — Human Insect", "oracle_text": "Flying", "colors": ["U"], "power": "3", "toughness": "2"}]}, {"name": "Joshua, Phoenix's Dominant // Phoenix, Warden of Fire", "layout": "transform", "power": null, "toughness": null, "colors": null, "type_line": "Legendary Creature — Human Noble Wizard // Legendary Enchantment Creature — Saga Phoenix", "card_faces": [{"name": "Joshua, Phoenix's Dominant", "mana_cost": "{1}{R}{W}", "type_line": "Legendary Creature — Human Noble Wizard", "oracle_text": "When Joshua enters, discard up to two cards, then draw that many cards.\n{3}{R}{W}, {T}: Exile Joshua, then return it to the battlefield transformed under its owner's control. Activate only as a sorcery.", "colors": ["R", "W"], "power": "3", "toughness": "4"}, {"name": "Phoenix, Warden of Fire", "mana_cost": "", "type_line": "Legendary Enchantment Creature — Saga Phoenix", "oracle_text": "(As this Saga enters and after your draw step, add a lore counter.)\nI, II — Rising Flames — Phoenix deals 2 damage to each opponent.\nIII — Flames of Rebirth — Return any number of target creature cards with total mana value 6 or less from your graveyard to the battlefield. Exile Phoenix, then return it to the battlefield (front face up).\nFlying, lifelink", "colors": ["R", "W"], "power": "4", "toughness": "4"}]}]`

func dfcCard(t *testing.T, name string) *gameengine.Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(dfcASTRows)))
	if err != nil {
		t.Fatal(err)
	}
	meta, err := LoadMetaReader(strings.NewReader(strings.TrimSpace(dfcASTRows)))
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "oracle.json")
	if err := os.WriteFile(p, []byte(dfcOracle), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := meta.SupplementWithOracleJSON(p); err != nil {
		t.Fatal(err)
	}
	c := BuildCardFromName(name, corpus, meta)
	if c == nil {
		t.Fatalf("build %s failed", name)
	}
	c.Owner = 0
	return c
}

func dfcHasKeyword(c *gameengine.Card, kw string) bool {
	if c == nil || c.AST == nil {
		return false
	}
	for _, ab := range c.AST.Abilities {
		if k, ok := ab.(*gameast.Keyword); ok && strings.EqualFold(k.Name, kw) {
			return true
		}
	}
	return false
}

func dfcEnter(c *gameengine.Card) (*gameengine.GameState, *gameengine.Permanent) {
	gs := gameengine.NewGameState(2, rand.New(rand.NewSource(1)), nil)
	p := &gameengine.Permanent{Card: c, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(),
		Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	gameengine.FirePermanentETBTriggers(gs, p)
	return gs, p
}

// Delver of Secrets is a 1/1 with no flying until it transforms into a
// 3/2 flying Insectile Aberration.
func TestDFC_DelverFrontHasNoFlyingAndTransforms(t *testing.T) {
	c := dfcCard(t, "Delver of Secrets // Insectile Aberration")
	if dfcHasKeyword(c, "flying") {
		t.Fatalf("front face Delver of Secrets has flying (back face's keyword merged in)")
	}
	if c.BasePower != 1 || c.BaseToughness != 1 {
		t.Errorf("front P/T %d/%d, want 1/1", c.BasePower, c.BaseToughness)
	}
	gs, p := dfcEnter(c)
	if !gameengine.TransformPermanent(gs, p, "test") {
		t.Fatalf("TransformPermanent was a no-op: faces not seeded on entry")
	}
	if !dfcHasKeyword(p.Card, "flying") {
		t.Errorf("Insectile Aberration has no flying")
	}
	if p.Card.BasePower != 3 || p.Card.BaseToughness != 2 {
		t.Errorf("back P/T %d/%d, want 3/2", p.Card.BasePower, p.Card.BaseToughness)
	}
	if !strings.Contains(p.Card.TypeLine, "insect") {
		t.Errorf("back type line %q", p.Card.TypeLine)
	}
	gameengine.RevertTransformedDFCToFrontFace(gs, p)
	if dfcHasKeyword(p.Card, "flying") || p.Card.BasePower != 1 {
		t.Errorf("after leaving: flying=%v power=%d, want the front face", dfcHasKeyword(p.Card, "flying"), p.Card.BasePower)
	}
}

// Westvale Abbey is a land without Ormendahl's keywords; transformed it
// is a 9/7 legendary creature with them.
func TestDFC_WestvaleAbbeyFrontIsAPlainLand(t *testing.T) {
	c := dfcCard(t, "Westvale Abbey // Ormendahl, Profane Prince")
	for _, kw := range []string{"flying", "lifelink", "indestructible", "haste"} {
		if dfcHasKeyword(c, kw) {
			t.Errorf("Westvale Abbey (land) has %s", kw)
		}
	}
	gs, p := dfcEnter(c)
	if p.IsCreature() {
		t.Fatalf("Westvale Abbey entered as a creature")
	}
	gameengine.TransformPermanent(gs, p, "test")
	if !p.IsCreature() || p.Card.BasePower != 9 || p.Card.BaseToughness != 7 || !dfcHasKeyword(p.Card, "indestructible") {
		t.Errorf("Ormendahl: creature=%v %d/%d indestructible=%v", p.IsCreature(), p.Card.BasePower, p.Card.BaseToughness, dfcHasKeyword(p.Card, "indestructible"))
	}
}

// Duskwatch Recruiter keeps its activated ability on the front and the
// cost reducer is the back face's.
func TestDFC_WerewolfFacesSplit(t *testing.T) {
	c := dfcCard(t, "Duskwatch Recruiter // Krallenhorde Howler")
	if len(c.Faces) != 2 {
		t.Fatalf("faces not attached")
	}
	front, back := c.Faces[0].AST, c.Faces[1].AST
	if len(front.Abilities) == 0 || len(back.Abilities) == 0 {
		t.Fatalf("front %d / back %d abilities", len(front.Abilities), len(back.Abilities))
	}
	if strings.Contains(strings.ToLower(gameengine.OracleTextLower(c)), "cost {1} less") {
		t.Errorf("front face carries the back face's cost reduction")
	}
}

// Joshua's "{3}{R}{W}, {T}: Exile Joshua, then return it to the battlefield
// transformed" brings it back as the Phoenix saga, not as Joshua again.
func TestDFC_JoshuaReturnsTransformed(t *testing.T) {
	c := dfcCard(t, "Joshua, Phoenix's Dominant // Phoenix, Warden of Fire")
	gs, p := dfcEnter(c)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "precombat_main", ""
	p.SummoningSick = false
	idx := -1
	for i, ab := range c.AST.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("no activated ability on the front face")
	}
	pool := gameengine.EnsureTypedPool(gs.Seats[0])
	*pool = gameengine.ColoredManaPool{R: 1, W: 1, Any: 3}
	gs.Seats[0].ManaPool = 5
	if err := gameengine.ActivateAbility(gs, 0, p, idx, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	gameengine.DrainStack(gs)
	var now *gameengine.Permanent
	for _, q := range gs.Seats[0].Battlefield {
		if q.Card == c {
			now = q
		}
	}
	if now == nil {
		t.Fatalf("Joshua is not on the battlefield after the ability")
	}
	if !now.Transformed || !strings.Contains(now.Card.TypeLine, "saga") {
		t.Errorf("returned transformed=%v type line %q, want the Phoenix saga face", now.Transformed, now.Card.TypeLine)
	}
}
