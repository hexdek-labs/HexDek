package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Judge gate on 74414949: a new game|legality|legality|601.2f-h. #1907 and
// #1917 pay a Phyrexian pip with 2 life when its colour isn't available
// (CR 107.4f); the cost-paid check still expected that pip as one mana
// spent, so a life-paid pip read as "under-paid". The payers now record
// the life-paid pips on the in-flight observation. Verbatim prod rows,
// 4 seats, a real cast and a real activation.
func TestLegalityCostPaidCountsPhyrexianLife(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(legalityPhyrexianRows))
	if err != nil {
		t.Fatal(err)
	}
	newGS := func() *GameState {
		gs := NewGameState(4, rand.New(rand.NewSource(7)), nil)
		gs.Seed = 7
		gs.Active, gs.Turn, gs.Phase, gs.Step = 2, 9, "main", "precombat_main"
		gs.Legality = NewLegalityValidator(gs.Seed)
		for i := 0; i < 4; i++ {
			for j := 0; j < 3; j++ {
				gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Filler", Owner: i, Types: []string{"land"}})
			}
		}
		return gs
	}

	// Spell: Birthing Pod {3}{G/P} with four red mana pays {3} and 2 life.
	gs := newGS()
	astPod, _ := corpus.Get("Birthing Pod")
	pod := &Card{Name: "Birthing Pod", AST: astPod, Owner: 2, Types: []string{"artifact"}, ManaCostString: "{3}{G/P}", CMC: 4}
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, pod)
	AddMana(gs, gs.Seats[2], "R", 4, "probe")
	if err := CastSpell(gs, 2, pod, nil); err != nil {
		t.Fatalf("cast Birthing Pod: %v", err)
	}
	if gs.Seats[2].Life != 18 {
		t.Fatalf("fixture: Birthing Pod paid %d life, want 2", 20-gs.Seats[2].Life)
	}
	if got := violationsByRule(gs.Legality, "601.2f-h"); len(got) != 0 {
		t.Errorf("life-paid Phyrexian pip on a spell flagged: %v", got)
	}

	// Gitaxian Probe {U/P} with no blue: no mana at all, 2 life.
	gs = newGS()
	astProbe, _ := corpus.Get("Gitaxian Probe")
	probe := &Card{Name: "Gitaxian Probe", AST: astProbe, Owner: 2, Types: []string{"sorcery"}, ManaCostString: "{U/P}", CMC: 1}
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, probe)
	AddMana(gs, gs.Seats[2], "C", 1, "probe")
	if err := CastSpell(gs, 2, probe, nil); err != nil {
		t.Fatalf("cast Gitaxian Probe: %v", err)
	}
	if got := violationsByRule(gs.Legality, "601.2f-h"); len(got) != 0 {
		t.Errorf("life-paid Gitaxian Probe flagged: %v", got)
	}

	// The judge's case (seed 7, turn 4): Corrosive Gale {X}{G/P} with one
	// colourless mana, X=0, the pip paid with life.
	gs = newGS()
	astGale, _ := corpus.Get("Corrosive Gale")
	gale := &Card{Name: "Corrosive Gale", AST: astGale, Owner: 2, Types: []string{"sorcery"}, ManaCostString: "{X}{G/P}", CMC: 1}
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, gale)
	AddMana(gs, gs.Seats[2], "C", 1, "probe")
	if err := CastSpell(gs, 2, gale, nil); err != nil {
		t.Fatalf("cast Corrosive Gale: %v", err)
	}
	if got := violationsByRule(gs.Legality, "601.2f-h"); len(got) != 0 {
		t.Errorf("life-paid Corrosive Gale flagged: %v", got)
	}

	// Activation: Solphim's {1}{R/P}{R/P} with one red pays one pip with life.
	gs = newGS()
	astSol, _ := corpus.Get("Solphim, Mayhem Dominus")
	sol := &Permanent{Card: &Card{Name: "Solphim, Mayhem Dominus", AST: astSol, Owner: 2, Types: []string{"legendary", "creature"}, BasePower: 5, BaseToughness: 5},
		Controller: 2, Owner: 2, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[2].Battlefield = append(gs.Seats[2].Battlefield, sol)
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, &Card{Name: "A", Owner: 2}, &Card{Name: "B", Owner: 2})
	AddMana(gs, gs.Seats[2], "R", 1, "probe")
	AddMana(gs, gs.Seats[2], "U", 1, "probe")
	if err := ActivateAbility(gs, 2, sol, 1, nil); err != nil {
		t.Fatalf("activate Solphim: %v", err)
	}
	if gs.Seats[2].Life != 18 {
		t.Fatalf("fixture: Solphim paid %d life, want 2", 20-gs.Seats[2].Life)
	}
	if got := violationsByRule(gs.Legality, "601.2f-h"); len(got) != 0 {
		t.Errorf("life-paid Phyrexian pip on an activation flagged: %v", got)
	}
}

const legalityPhyrexianRows = `{"name": "Gitaxian Probe", "oracle_text": "({U/P} can be paid with either {U} or 2 life.)\nLook at target player's hand.\nDraw a card.", "type_line": "Sorcery", "mana_cost": "{U/P}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Gitaxian Probe", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "LookAt", "kind": "look_at", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "zone": "hand", "count": 1}], "layer": null}, "raw": "look at target player's hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Birthing Pod", "oracle_text": "({G/P} can be paid with either {G} or 2 life.)\n{1}{G/P}, {T}, Sacrifice a creature: Search your library for a creature card with mana value equal to 1 plus the sacrificed creature's mana value, put that card onto the battlefield, then shuffle. Activate only as a sorcery.", "type_line": "Artifact", "mana_cost": "{3}{G/P}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Birthing Pod", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g/p}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": true, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, "timing_restriction": "sorcery", "raw": "{1}{g/p}, {t}, sacrifice a creature: search your library for a creature card with mana value equal to 1 plus the sacrificed creature's mana value, put that card onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Solphim, Mayhem Dominus", "oracle_text": "If a source you control would deal noncombat damage to an opponent or a permanent an opponent controls, it deals double that damage to that player or permanent instead.\n{1}{R/P}{R/P}, Discard two cards: Put an indestructible counter on Solphim. ({R/P} can be paid with either {R} or 2 life.)", "type_line": "Legendary Creature — Phyrexian Horror", "mana_cost": "{2}{R}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Solphim, Mayhem Dominus", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["a source you control would deal noncombat damage to an opponent or a permanent an opponent controls", "it deals double that damage to that player or permanent instead"], "layer": null}, "raw": "if a source you control would deal noncombat damage to an opponent or a permanent an opponent controls, it deals double that damage to that player or permanent instead"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r/p}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": true, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r/p}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": true, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": 2, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "indestructible", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}{r/p}{r/p}, discard two cards: put an indestructible counter on ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Corrosive Gale", "oracle_text": "({G/P} can be paid with either {G} or 2 life.)\nCorrosive Gale deals X damage to each creature with flying.", "type_line": "Sorcery", "mana_cost": "{X}{G/P}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Corrosive Gale", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": "x", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals x damage to each creature with flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
