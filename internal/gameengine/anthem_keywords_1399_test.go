package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1399 — "Creatures you control have wither" (Massacre Girl, Known
// Killer; permanents_have_keyword, which had no handler) and "Other
// creatures you control have melee" (Adriana, Captain of the Guard;
// keyword_grant, whose whitelist left melee out) granted nothing.
// Rows are verbatim prod ast_dataset.jsonl entries.
const anthemKeywordRows = `
{"name": "Massacre Girl, Known Killer", "oracle_text": "Menace\nCreatures you control have wither. (They deal damage to creatures in the form of -1/-1 counters.)\nWhenever a creature an opponent controls dies, if its toughness was less than 1, draw a card.", "type_line": "Legendary Creature — Human Assassin", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Massacre Girl, Known Killer", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "permanents_have_keyword", "args": ["creatures", "wither"], "layer": "6"}, "raw": "creatures you control have wither"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_creature_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["its toughness was less than 1"]}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature an opponent controls dies, if its toughness was less than 1, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Adriana, Captain of the Guard", "oracle_text": "Melee (Whenever this creature attacks, it gets +1/+1 until end of turn for each opponent you attacked this combat.)\nOther creatures you control have melee. (If a creature has multiple instances of melee, each triggers separately.)", "type_line": "Legendary Creature — Human Knight", "mana_cost": "{3}{R}{W}", "cmc": 5.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Adriana, Captain of the Guard", "abilities": [{"__ast_type__": "Keyword", "name": "melee", "args": [], "raw": "melee"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "keyword_grant", "args": ["melee", "other"], "layer": null}, "raw": "other creatures you control have melee"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func anthemKeywordGame(t *testing.T, lord string) (*GameState, *Permanent, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(anthemKeywordRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(lord)
	if !ok {
		t.Fatalf("no AST row for %q", lord)
	}
	gs := NewGameState(2, rand.New(rand.NewSource(3)), nil)
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	bear := &Permanent{Card: &Card{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, bear)
	src := &Permanent{Card: &Card{Name: lord, AST: ast, Owner: 0, Types: []string{"legendary", "creature", "human"}, BasePower: 4, BaseToughness: 4},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}, SummoningSick: true}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	FirePermanentETBTriggers(gs, src)
	gs.InvalidateCharacteristicsCache()
	return gs, src, bear
}

func TestAnthemKeyword_MassacreGirlGivesWither(t *testing.T) {
	gs, girl, bear := anthemKeywordGame(t, "Massacre Girl, Known Killer")
	if !gs.HasKeywordOf(bear, "wither") || !gs.HasKeywordOf(girl, "wither") {
		t.Fatalf("wither: bear=%v Massacre Girl=%v, want both", gs.HasKeywordOf(bear, "wither"), gs.HasKeywordOf(girl, "wither"))
	}
	// The Bears attacks into a 3/3 blocker: its 2 damage is 2 -1/-1 counters.
	blocker := &Permanent{Card: &Card{Name: "Hill Giant", Owner: 1, Types: []string{"creature", "giant"}, BasePower: 3, BaseToughness: 3},
		Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, blocker)
	CombatPhase(gs)
	if got := blocker.Counters["-1/-1"]; got != 2 {
		t.Fatalf("blocker has %d -1/-1 counters after blocking a wither Bears, want 2", got)
	}
}

func TestAnthemKeyword_AdrianaGivesOthersMelee(t *testing.T) {
	gs, adriana, bear := anthemKeywordGame(t, "Adriana, Captain of the Guard")
	if !gs.HasKeywordOf(bear, "melee") {
		t.Fatalf("Grizzly Bears lacks melee under Adriana")
	}
	if !gs.HasKeywordOf(adriana, "melee") {
		t.Fatalf("Adriana lost her own melee")
	}
}
