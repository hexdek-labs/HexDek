package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1140 batch 1 — OnActivated handlers that aborted "already_tapped" on
// every LIVE activation (gameengine.ActivateAbility pays {T} / mana /
// sacrifice / exile before the hook). Each is driven through the real
// dispatcher with its verbatim prod ast_dataset.jsonl row and EXACT mana,
// asserting the ability happened once (handler ran, AST not run again).
const activationGuardRows = `
{"name": "Captain Sisay", "oracle_text": "{T}: Search your library for a legendary card, reveal that card, put it into your hand, then shuffle.", "type_line": "Legendary Creature — Human Soldier", "mana_cost": "{2}{G}{W}", "cmc": 4.0, "colors": ["G", "W"], "ast": {"__ast_type__": "CardAST", "name": "Captain Sisay", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["a legendary card, reveal that card"]}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, "timing_restriction": null, "raw": "{t}: search your library for a legendary card, reveal that card, put it into your hand, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Heartless Hidetsugu", "oracle_text": "{T}: Heartless Hidetsugu deals damage to each player equal to half that player's life total, rounded down.", "type_line": "Legendary Creature — Ogre Shaman", "mana_cost": "{3}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Heartless Hidetsugu", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": "var", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{t}: ~ deals damage to each player equal to half that player's life total, rounded down"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Yisan, the Wanderer Bard", "oracle_text": "{2}{G}, {T}, Put a verse counter on Yisan: Search your library for a creature card with mana value equal to the number of verse counters on Yisan, put it onto the battlefield, then shuffle.", "type_line": "Legendary Creature — Human Rogue Bard", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Yisan, the Wanderer Bard", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["put a verse counter on ~"]}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, "timing_restriction": null, "raw": "{2}{g}, {t}, put a verse counter on ~: search your library for a creature card with mana value equal to the number of verse counters on ~, put it onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mindslaver", "oracle_text": "{4}, {T}, Sacrifice Mindslaver: You control target player during that player's next turn. (You see all cards that player could see and make all decisions for them.)", "type_line": "Legendary Artifact", "mana_cost": "{6}", "cmc": 6.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mindslaver", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{4}", "generic": 4, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["you control target player during that player's next turn"], "layer": null}, "timing_restriction": null, "raw": "{4}, {t}, sacrifice ~: you control target player during that player's next turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Scroll Rack", "oracle_text": "{1}, {T}: Exile any number of cards from your hand face down. Put that many cards from the top of your library into your hand. Then look at the exiled cards and put them on top of your library in any order.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Scroll Rack", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["exile any number of cards from your hand face down"], "layer": null}, "timing_restriction": null, "raw": "{1}, {t}: exile any number of cards from your hand face down"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "put_effect", "args": ["put that many cards from the top of your library into your hand"], "layer": null}, {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["look at the exiled cards and put them on top of your library in any order"], "layer": null}]}], "layer": null}, "raw": "put that many cards from the top of your library into your hand. then look at the exiled cards and put them on top of your library in any order"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mother of Runes", "oracle_text": "{T}: Target creature you control gains protection from the color of your choice until end of turn.", "type_line": "Creature — Human Cleric", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Mother of Runes", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "protection from the color of your choice", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{t}: target creature you control gains protection from the color of your choice until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Magus of the Will", "oracle_text": "{2}{B}, {T}, Exile this creature: Until end of turn, you may play lands and cast spells from your graveyard. If a card would be put into your graveyard from anywhere this turn, exile that card instead.", "type_line": "Creature — Human Wizard", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Magus of the Will", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": true, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["until end of turn, you may play lands and cast spells from your graveyard"], "layer": null}, "timing_restriction": null, "raw": "{2}{b}, {t}, exile this creature: until end of turn, you may play lands and cast spells from your graveyard"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "card_would_be_put_in_graveyard", "args": ["this_turn"], "layer": null}, "exile that card instead"], "layer": null}, "raw": "if a card would be put into your graveyard from anywhere this turn, exile that card instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

type guardFixture struct {
	gs   *gameengine.GameState
	perm *gameengine.Permanent
}

func guardSetup(t *testing.T, name string, mana int, types ...string) guardFixture {
	t.Helper()
	return guardSetupRows(t, activationGuardRows, name, mana, types...)
}

func guardSetupRows(t *testing.T, rows, name string, mana int, types ...string) guardFixture {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(rows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := newGame(t, 2)
	for s := 0; s < 2; s++ {
		for i := 0; i < 10; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &gameengine.Card{Name: "Filler", Owner: s, Types: []string{"sorcery"}})
		}
	}
	p := addPerm(gs, 0, name, types...)
	p.Card.AST = ast
	p.Card.BasePower, p.Card.BaseToughness = 1, 1
	gs.Active = 0
	gs.Seats[0].ManaPool = mana
	return guardFixture{gs, p}
}

func (f guardFixture) activate(t *testing.T) {
	t.Helper()
	idx := -1
	for i, ab := range f.perm.Card.AST.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatal("no activated ability")
	}
	if err := gameengine.ActivateAbility(f.gs, 0, f.perm, idx, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	gameengine.DrainStack(f.gs)
	for _, ev := range f.gs.EventLog {
		if ev.Kind == "per_card_failed" {
			if r, _ := ev.Details["reason"].(string); r == "already_tapped" || r == "insufficient_mana" {
				t.Errorf("handler aborted on the live path: %s", r)
			}
		}
	}
}

func TestActivationGuard_CaptainSisayTutorsOnce(t *testing.T) {
	f := guardSetup(t, "Captain Sisay", 0, "legendary", "creature", "human")
	f.gs.Seats[0].Library = append(f.gs.Seats[0].Library,
		&gameengine.Card{Name: "Leg A", Owner: 0, Types: []string{"legendary", "creature"}},
		&gameengine.Card{Name: "Leg B", Owner: 0, Types: []string{"legendary", "creature"}})
	f.activate(t)
	if got := len(f.gs.Seats[0].Hand); got != 1 {
		t.Errorf("hand after Captain Sisay = %d, want exactly 1 legendary card", got)
	}
}

func TestActivationGuard_HeartlessHidetsuguHalvesOnce(t *testing.T) {
	f := guardSetup(t, "Heartless Hidetsugu", 0, "legendary", "creature", "ogre", "shaman")
	f.gs.Seats[0].Life, f.gs.Seats[1].Life = 40, 40
	f.activate(t)
	if a, b := f.gs.Seats[0].Life, f.gs.Seats[1].Life; a != 20 || b != 20 {
		t.Errorf("life after Hidetsugu = %d/%d, want 20/20 (halved once)", a, b)
	}
}

func TestActivationGuard_YisanExactManaOneVerseOneTutor(t *testing.T) {
	f := guardSetup(t, "Yisan, the Wanderer Bard", 3, "legendary", "creature", "human", "rogue")
	f.gs.Seats[0].Library = append([]*gameengine.Card{
		{Name: "One Drop", Owner: 0, Types: []string{"creature"}, CMC: 1, BasePower: 1, BaseToughness: 1},
		{Name: "Other One Drop", Owner: 0, Types: []string{"creature"}, CMC: 1, BasePower: 1, BaseToughness: 1},
	}, f.gs.Seats[0].Library...)
	f.activate(t)
	if v := f.perm.Counters["verse"]; v != 1 {
		t.Errorf("verse counters = %d, want 1", v)
	}
	n := 0
	for _, p := range f.gs.Seats[0].Battlefield {
		if p.Card != nil && strings.Contains(p.Card.Name, "One Drop") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("Yisan put %d creatures onto the battlefield, want 1", n)
	}
}

func TestActivationGuard_MindslaverControlsOpponentsNextTurn(t *testing.T) {
	f := guardSetup(t, "Mindslaver", 4, "legendary", "artifact")
	f.activate(t)
	for _, p := range f.gs.Seats[0].Battlefield {
		if p == f.perm {
			t.Errorf("Mindslaver should have been sacrificed as its cost")
		}
	}
	if len(f.gs.DelayedTriggers) == 0 {
		t.Errorf("Mindslaver registered no delayed control trigger")
	}
}
