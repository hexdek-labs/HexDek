package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1190 remainder — "you may play/cast those cards for as long as they
// remain exiled" names what the same resolution exiled. Rows verbatim from
// the prod dataset (2026-12), resolved through the real stack.
const remainsExiledRows = `
{"name": "Brainstealer Dragon", "oracle_text": "Flying\nAt the beginning of your end step, exile the top card of each opponent's library. You may play those cards for as long as they remain exiled. If you cast a spell this way, you may spend mana as though it were mana of any color to cast it.\nWhenever a nonland permanent an opponent owns enters the battlefield under your control, they lose life equal to its mana value.", "type_line": "Creature — Dragon Horror", "mana_cost": "{5}{B}{B}", "cmc": 7.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Brainstealer Dragon", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, exile the top card of each opponent's library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "impulse_play", "args": ["you may play those cards for as long as they remain exiled"], "layer": null}], "layer": null}, "raw": "you may play those cards for as long as they remain exiled"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_alt_path", "args": [], "layer": null}, "you may spend mana as though it were mana of any color to cast it"], "layer": null}, "raw": "if you cast a spell this way, you may spend mana as though it were mana of any color to cast it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "typed_enters_your_control", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["they lose life equal to its mana value"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a nonland permanent an opponent owns enters the battlefield under your control, they lose life equal to its mana value"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Release to the Wind", "oracle_text": "Exile target nonland permanent. For as long as that card remains exiled, its owner may cast it without paying its mana cost.", "type_line": "Instant", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Release to the Wind", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}, "until": null, "face_down": false}], "layer": null}, "raw": "exile target nonland permanent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "while_exiled_rider", "args": [], "layer": null}, "raw": "for as long as that card remains exiled, its owner may cast it without paying its mana cost"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Heartless Conscription", "oracle_text": "Exile all creatures. For each card exiled this way, you may play that card for as long as it remains exiled, and mana of any type can be spent to cast that spell. Exile Heartless Conscription.", "type_line": "Sorcery", "mana_cost": "{6}{B}{B}", "cmc": 8.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Heartless Conscription", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile all creatures"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["card exiled this way"]}, "modification": {"__ast_type__": "Modification", "kind": "for_each_rider", "args": ["card exiled this way", "you may play that card for as long as it remains exiled, and mana of any type can be spent to cast that spell"], "layer": null}, "raw": "for each card exiled this way, you may play that card for as long as it remains exiled, and mana of any type can be spent to cast that spell"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Aerial Extortionist", "oracle_text": "Flying\nWhenever this creature enters or deals combat damage to a player, exile up to one target nonland permanent. For as long as that card remains exiled, its owner may cast it.\nWhenever another player casts a spell from anywhere other than their hand, draw a card.", "type_line": "Creature — Bird Soldier", "mana_cost": "{3}{W}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Aerial Extortionist", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature enters or deals combat damage to a player, exile up to one target nonland permanent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "while_exiled_rider", "args": [], "layer": null}, "raw": "for as long as that card remains exiled, its owner may cast it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "target_filter": {"__ast_type__": "Filter", "base": "anywhere", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another player casts a spell from anywhere other than their hand, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Elder Brain", "oracle_text": "Menace\nWhenever this creature attacks a player, exile all cards from that player's hand, then they draw that many cards. You may play lands and cast spells from among the exiled cards for as long as they remain exiled. If you cast a spell this way, you may spend mana as though it were mana of any color to cast it.", "type_line": "Creature — Horror", "mana_cost": "{5}{B}{B}", "cmc": 7.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Elder Brain", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "card", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks a player, exile all cards from that player's hand, then they draw that many cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "play_lands_cast_spells_from", "args": [], "layer": null}, "raw": "you may play lands and cast spells from among the exiled cards for as long as they remain exiled"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_alt_path", "args": [], "layer": null}, "you may spend mana as though it were mana of any color to cast it"], "layer": null}, "raw": "if you cast a spell this way, you may spend mana as though it were mana of any color to cast it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func reAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(remainsExiledRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("%s not in fixture", name)
	}
	return ast
}

func reGame(t *testing.T) *GameState {
	t.Helper()
	gs := newFixtureGame(t)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "precombat_main", ""
	return gs
}

func reInExile(gs *GameState, seat int, c *Card) bool {
	for _, x := range gs.Seats[seat].Exile {
		if x == c {
			return true
		}
	}
	return false
}

// Brainstealer Dragon: "At the beginning of your end step, exile the top
// card of each opponent's library. You may play those cards for as long as
// they remain exiled." The controller's OWN library is not touched.
func TestRemainsExiled_BrainstealerDragonGrantsTheExiledCard(t *testing.T) {
	gs := reGame(t)
	d := addBattlefield(gs, 0, "Brainstealer Dragon", 4, 4, "creature")
	d.Card.AST = reAST(t, "Brainstealer Dragon")
	oppTop := &Card{Name: "Opp Sorcery", Owner: 1, Types: []string{"sorcery"}, CMC: 2}
	gs.Seats[1].Library = []*Card{oppTop, {Name: "opp2", Owner: 1}}
	ownTop := &Card{Name: "Own Top", Owner: 0, Types: []string{"sorcery"}}
	gs.Seats[0].Library = []*Card{ownTop, {Name: "own2", Owner: 0}}

	gs.Phase, gs.Step = "ending", "end"
	FirePhaseTriggers(gs, gs.Phase, gs.Step)
	DrainStack(gs)

	if !reInExile(gs, 1, oppTop) {
		t.Fatalf("opponent's top card was not exiled")
	}
	g := GetZoneCastGrant(gs, oppTop)
	if g == nil {
		t.Fatalf("no permission to play the exiled card")
	}
	if g.RequireController != 0 || g.Duration != GrantWhileInZone {
		t.Errorf("grant = %+v, want controller 0, while_in_zone", g)
	}
	if reInExile(gs, 0, ownTop) || GetZoneCastGrant(gs, ownTop) != nil {
		t.Errorf("the Dragon's controller exiled/was granted their OWN top card")
	}
}

// Release to the Wind (generic spell path): "Exile target nonland
// permanent. For as long as that card remains exiled, its owner may cast it
// without paying its mana cost."
func TestRemainsExiled_ReleaseToTheWindOwnerCastsFree(t *testing.T) {
	gs := reGame(t)
	victim := addBattlefield(gs, 1, "Opp Golem", 3, 3, "artifact", "creature")
	victim.Card.CMC = 5
	card := &Card{Name: "Release to the Wind", Owner: 0, Types: []string{"instant"},
		ManaCostString: "{2}{U}", CMC: 3, AST: reAST(t, "Release to the Wind")}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	p := EnsureTypedPool(gs.Seats[0])
	*p = ColoredManaPool{U: 1, C: 2}
	gs.Seats[0].ManaPool = 3
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)
	if !reInExile(gs, 1, victim.Card) {
		t.Fatalf("target was not exiled to its owner's pile")
	}
	g := GetZoneCastGrant(gs, victim.Card)
	if g == nil {
		t.Fatalf("owner has no permission to cast the exiled card")
	}
	if g.RequireController != 1 || g.ManaCost != 0 || g.Duration != GrantWhileInZone {
		t.Errorf("grant = %+v, want owner (1), free, while_in_zone", g)
	}
}

// Heartless Conscription: "Exile all creatures. For each card exiled this
// way, you may play that card for as long as it remains exiled, and mana of
// any type can be spent to cast that spell."
func TestRemainsExiled_HeartlessConscriptionEachCard(t *testing.T) {
	gs := reGame(t)
	a := addBattlefield(gs, 1, "Opp Bear", 2, 2, "creature")
	b := addBattlefield(gs, 0, "My Bear", 2, 2, "creature")
	card := &Card{Name: "Heartless Conscription", Owner: 0, Types: []string{"sorcery"},
		ManaCostString: "{6}{B}{B}", CMC: 8, AST: reAST(t, "Heartless Conscription")}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	p := EnsureTypedPool(gs.Seats[0])
	*p = ColoredManaPool{B: 2, C: 6}
	gs.Seats[0].ManaPool = 8
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)
	for _, c := range []*Card{a.Card, b.Card} {
		g := GetZoneCastGrant(gs, c)
		if g == nil {
			t.Errorf("%s: no permission", c.Name)
			continue
		}
		if g.RequireController != 0 || !g.SpendAnyColor || g.Duration != GrantWhileInZone {
			t.Errorf("%s: grant = %+v, want caster (0), any colour, while_in_zone", c.Name, g)
		}
	}
	if GetZoneCastGrant(gs, card) != nil {
		t.Errorf("Heartless Conscription granted itself (it is exiled after the grant)")
	}
}

// Aerial Extortionist ETB: "exile up to one target nonland permanent. For
// as long as that card remains exiled, its owner may cast it." The
// permission belongs to the owner, through a triggered ability's
// continuation sentence.
func TestRemainsExiled_AerialExtortionistOwnerMayCast(t *testing.T) {
	gs := reGame(t)
	victim := addBattlefield(gs, 1, "Opp Relic", 0, 0, "artifact")
	victim.Card.CMC = 3
	ext := addBattlefield(gs, 0, "Aerial Extortionist", 4, 3, "creature")
	ext.Card.AST = reAST(t, "Aerial Extortionist")
	var trig *gameast.Triggered
	for _, ab := range ext.Card.AST.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			trig = tr
			break
		}
	}
	if trig == nil {
		t.Fatal("no triggered ability in the row")
	}
	// The enters/combat-damage trigger, through the real stack: its exile
	// is the trigger's effect and the permission is the continuation
	// sentence that follows it.
	PushTriggeredAbilityNode(gs, ext, trig)
	DrainStack(gs)
	if !reInExile(gs, 1, victim.Card) {
		t.Fatalf("trigger did not exile the opponent's permanent")
	}
	g := GetZoneCastGrant(gs, victim.Card)
	if g == nil || g.RequireController != 1 || g.Duration != GrantWhileInZone {
		t.Fatalf("grant = %+v, want owner (1), while_in_zone", g)
	}
}

// A sentence with a rider the grant cannot express is not granted.
func TestRemainsExiled_ConditionalRiderNotGranted(t *testing.T) {
	gs := reGame(t)
	c := &Card{Name: "x", Owner: 1, Types: []string{"sorcery"}}
	gs.resolvingExileMarks = append(gs.resolvingExileMarks, exileMarks(gs))
	gs.Seats[1].Exile = append(gs.Seats[1].Exile, c)
	src := addBattlefield(gs, 0, "Possibility Technician", 1, 1, "creature")
	if n := grantRemainsExiled(gs, src, "for as long as that card remains exiled, you may play it if you control a kavu"); n != 0 {
		t.Fatalf("granted %d cards despite the unexpressed 'if you control a Kavu' rider", n)
	}
}
