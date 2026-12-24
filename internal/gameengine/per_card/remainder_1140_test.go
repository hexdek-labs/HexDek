package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1140 remainder — handlers driven through the live dispatcher with the
// verbatim prod ast_dataset.jsonl rows (2026-12).
const remainder1140Rows = `
{"name": "Rat King, Verminister", "oracle_text": "Disappear — At the beginning of your end step, if a permanent left the battlefield under your control this turn, create a 1/1 black Rat creature token and put a +1/+1 counter on Rat King.\n{T}, Sacrifice three Rats: Return target creature card and all other cards with the same name as that card from your graveyard to the battlefield tapped.", "type_line": "Legendary Creature — Rat Avatar", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Rat King, Verminister", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["disappear"], "layer": null}, "raw": "disappear - at the beginning of your end step, if a permanent left the battlefield under your control this turn, create a 1/1 black rat creature token and put a +1/+1 counter on rat king"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "rats", "quantifier": "one", "count": 3, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}, "timing_restriction": null, "raw": "{t}, sacrifice three rats: return target creature card and all other cards with the same name as that card from your graveyard to the battlefield tapped"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Zimone and Dina", "oracle_text": "Whenever you draw your second card each turn, target opponent loses 2 life and you gain 2 life.\n{T}, Sacrifice another creature: Draw a card. You may put a land card from your hand onto the battlefield tapped. If you control eight or more lands, repeat this process once.", "type_line": "Legendary Creature — Human Dryad", "mana_cost": "{B}{G}{U}", "cmc": 3.0, "colors": ["B", "G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Zimone and Dina", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_whenever", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "ordinal_trigger_tail", "args": ["your second card each turn, target opponent loses 2 life and you gain 2 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you draw your second card each turn, target opponent loses 2 life and you gain 2 life"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "another", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{t}, sacrifice another creature: draw a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "land_card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["from_hand"]}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}}], "layer": null}, "raw": "you may put a land card from your hand onto the battlefield tapped"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "controls_count_threshold", "args": [8, "lands", "or_more"], "layer": null}, "repeat this process once"], "layer": null}, "raw": "if you control eight or more lands, repeat this process once"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Joshua, Phoenix's Dominant // Phoenix, Warden of Fire", "oracle_text": "When Joshua enters, discard up to two cards, then draw that many cards.\n{3}{R}{W}, {T}: Exile Joshua, then return it to the battlefield transformed under its owner's control. Activate only as a sorcery.\n(As this Saga enters and after your draw step, add a lore counter.)\nI, II — Rising Flames — Phoenix deals 2 damage to each opponent.\nIII — Flames of Rebirth — Return any number of target creature cards with total mana value 6 or less from your graveyard to the battlefield. Exile Phoenix, then return it to the battlefield (front face up).\nFlying, lifelink", "type_line": "Legendary Creature — Human Noble Wizard // Legendary Enchantment Creature — Saga Phoenix", "mana_cost": "", "cmc": 3.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Joshua, Phoenix's Dominant // Phoenix, Warden of Fire", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Discard", "kind": "discard", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "controller"}, {"__ast_type__": "Draw", "kind": "draw", "count": "that_many", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, discard up to two cards, then draw that many cards"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}]}, "timing_restriction": "sorcery", "raw": "{3}{r}{w}, {t}: exile ~, then return it to the battlefield transformed under its owner's control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": [["I", "II"], "rising flames - phoenix deals 2 damage to each opponent"], "layer": null}, "raw": "i, ii - rising flames - phoenix deals 2 damage to each opponent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["III", "flames of rebirth - return any number of target creature cards with total mana value 6 or less from your graveyard to the battlefield"], "layer": null}, "raw": "iii - flames of rebirth - return any number of target creature cards with total mana value 6 or less from your graveyard to the battlefield"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["III", "exile phoenix, then return it to the battlefield"], "layer": null}, "raw": "iii - exile phoenix, then return it to the battlefield "}, {"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Panoptic Mirror", "oracle_text": "Imprint — {X}, {T}: You may exile an instant or sorcery card with mana value X from your hand.\nAt the beginning of your upkeep, you may copy a card exiled with this artifact. If you do, you may cast the copy without paying its mana cost.", "type_line": "Artifact", "mana_cost": "{5}", "cmc": 5.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Panoptic Mirror", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["imprint - {x}"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may exile an instant or sorcery card with mana value x from your hand"], "layer": null}, "timing_restriction": null, "raw": "imprint - {x}, {t}: you may exile an instant or sorcery card with mana value x from your hand"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["copy a card exiled with this artifact"]}, "body": {"__ast_type__": "Modification", "kind": "may_cast_copy_free", "args": [], "layer": null}, "else_body": null}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, you may copy a card exiled with this artifact. if you do, you may cast the copy without paying its mana cost"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func ratCreature(gs *gameengine.GameState, seat int, name string) *gameengine.Permanent {
	p := addPerm(gs, seat, name, "creature", "rat")
	p.Card.BasePower, p.Card.BaseToughness = 1, 1
	return p
}

// Rat King: "{T}, Sacrifice three Rats: Return target creature card and all
// other cards with the same name as that card from your graveyard to the
// battlefield tapped."
func TestRatKing_LiveReturnsAllSameNameTapped(t *testing.T) {
	f := guardSetupRows(t, remainder1140Rows, "Rat King, Verminister", 0, "legendary", "creature", "rat")
	gs := f.gs
	r1, r2, r3 := ratCreature(gs, 0, "Rat A"), ratCreature(gs, 0, "Rat B"), ratCreature(gs, 0, "Rat C")
	g1 := &gameengine.Card{Name: "Hill Giant", Owner: 0, Types: []string{"creature"}, BasePower: 3, BaseToughness: 3}
	g2 := &gameengine.Card{Name: "Hill Giant", Owner: 0, Types: []string{"creature"}, BasePower: 3, BaseToughness: 3}
	other := &gameengine.Card{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, g1, other, g2)
	f.activate(t)

	onBF := map[*gameengine.Card]*gameengine.Permanent{}
	for _, p := range gs.Seats[0].Battlefield {
		onBF[p.Card] = p
	}
	for _, g := range []*gameengine.Card{g1, g2} {
		p := onBF[g]
		if p == nil {
			t.Errorf("a Hill Giant was not returned (both copies must come back)")
			continue
		}
		if !p.Tapped {
			t.Errorf("returned Hill Giant is untapped, want tapped")
		}
	}
	if onBF[other] != nil {
		t.Errorf("a card with a different name was returned too")
	}
	for _, r := range []*gameengine.Permanent{r1, r2, r3} {
		if onBF[r.Card] != nil {
			t.Errorf("%s was not sacrificed", r.Card.Name)
		}
	}
	if onBF[f.perm.Card] == nil {
		t.Errorf("Rat King sacrificed itself while three other Rats were available")
	} else if !f.perm.Tapped {
		t.Errorf("Rat King not tapped")
	}
}

// zimoneLiveActivate finds the activated ability (AST index 1) and drives it
// through the live dispatcher.
func zimoneLive(t *testing.T, lands int) (guardFixture, *gameengine.Permanent, []*gameengine.Card) {
	t.Helper()
	f := guardSetupRows(t, remainder1140Rows, "Zimone and Dina", 0, "legendary", "creature")
	gs := f.gs
	fodder := addPerm(gs, 0, "Grizzly Bears", "creature")
	fodder.Card.BasePower, fodder.Card.BaseToughness = 2, 2
	for i := 0; i < lands; i++ {
		addPerm(gs, 0, "Forest", "land")
	}
	handLands := []*gameengine.Card{
		{Name: "Island", Owner: 0, Types: []string{"land"}},
		{Name: "Swamp", Owner: 0, Types: []string{"land"}},
	}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, handLands...)
	return f, fodder, handLands
}

func zimoneBattlefieldLands(gs *gameengine.GameState) (n, tappedFromHand int, hand []*gameengine.Card) {
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsLand() {
			n++
			if (p.Card.Name == "Island" || p.Card.Name == "Swamp") && p.Tapped {
				tappedFromHand++
			}
		}
	}
	return n, tappedFromHand, hand
}

// Zimone and Dina: "{T}, Sacrifice another creature: Draw a card. You may
// put a land card from your hand onto the battlefield tapped."
func TestZimoneAndDina_LiveDrawsAndDropsLand(t *testing.T) {
	f, fodder, _ := zimoneLive(t, 2)
	gs := f.gs
	handBefore := len(gs.Seats[0].Hand)
	f.activate(t)
	if !f.perm.Tapped {
		t.Errorf("Zimone and Dina not tapped")
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p == fodder {
			t.Errorf("the other creature was not sacrificed")
		}
	}
	_, dropped, _ := zimoneBattlefieldLands(gs)
	if dropped != 1 {
		t.Errorf("%d lands put from hand onto the battlefield tapped, want 1", dropped)
	}
	// +1 draw, -1 land played.
	if got := len(gs.Seats[0].Hand); got != handBefore {
		t.Errorf("hand %d, want %d (drew one, played one land)", got, handBefore)
	}
}

// With eight or more lands the draw + land drop repeats once, and only one
// creature is sacrificed (the sacrifice is the cost).
func TestZimoneAndDina_LiveRepeatsWithEightLands(t *testing.T) {
	f, fodder, _ := zimoneLive(t, 7)
	gs := f.gs
	second := addPerm(gs, 0, "Llanowar Elves", "creature")
	second.Card.BasePower, second.Card.BaseToughness = 1, 1
	libBefore := len(gs.Seats[0].Library)
	f.activate(t)
	sacrificed := 0
	alive := map[*gameengine.Permanent]bool{}
	for _, p := range gs.Seats[0].Battlefield {
		alive[p] = true
	}
	for _, p := range []*gameengine.Permanent{fodder, second} {
		if !alive[p] {
			sacrificed++
		}
	}
	if sacrificed != 1 {
		t.Errorf("%d creatures sacrificed, want 1 (the repeat does not pay the cost again)", sacrificed)
	}
	if drew := libBefore - len(gs.Seats[0].Library); drew != 2 {
		t.Errorf("drew %d, want 2 (process repeated once)", drew)
	}
	_, dropped, _ := zimoneBattlefieldLands(gs)
	if dropped != 2 {
		t.Errorf("%d lands put from hand, want 2", dropped)
	}
}
