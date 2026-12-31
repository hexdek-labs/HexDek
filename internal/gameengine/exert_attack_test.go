package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "You may exert this creature as it attacks. When you do, ..." — nothing
// offered the exert (ExertCreature had no caller), so Combat Celebrant's
// untap and extra combat never happened. Rows are verbatim; four seats.
const exertRows = `{"name": "Combat Celebrant", "oracle_text": "If this creature hasn't been exerted this turn, you may exert it as it attacks. When you do, untap all other creatures you control and after this phase, there is an additional combat phase. (An exerted creature won't untap during your next untap step.)", "type_line": "Creature — Human Warrior", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Combat Celebrant", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["this creature hasn't been exerted this turn", "you may exert it as it attacks"], "layer": null}, "raw": "if this creature hasn't been exerted this turn, you may exert it as it attacks"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "when_you_do", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "other", "quantifier": "all", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "ExtraCombat", "kind": "extra_combat", "after_this": true}]}, "intervening_if": null, "timing_restriction": null, "raw": "when you do, untap all other creatures you control and after this phase, there is an additional combat phase"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Watchful Naga", "oracle_text": "You may exert this creature as it attacks. When you do, draw a card. (An exerted creature won't untap during your next untap step.)", "type_line": "Creature — Snake Wizard", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Watchful Naga", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "exert", "args": [], "layer": null}, "raw": "you may exert this creature as it attacks"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "when_you_do", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "raw": "when you do, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}
{"name": "Resolute Survivors", "oracle_text": "You may exert this creature as it attacks. (It won't untap during your next untap step.)\nWhenever you exert a creature, this creature deals 1 damage to each opponent and you gain 1 life.", "type_line": "Creature — Human Warrior", "mana_cost": "{1}{R}{W}", "cmc": 3.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Resolute Survivors", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "exert", "args": [], "layer": null}, "raw": "you may exert this creature as it attacks"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_exert_creature", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "raw": "whenever you exert a creature, this creature deals 1 damage to each opponent and you gain 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

type exertYesHat struct{ GreedyHatStub }

func (exertYesHat) ChooseExert(*GameState, int, *Permanent) bool { return true }

func exertGame(t *testing.T, name string, p, tough int) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(exertRows))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(701)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "combat", "declare_attackers"
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
		for j := 0; j < 3; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Wastes", Owner: i, Types: []string{"basic", "land"}})
		}
	}
	gs.Seats[0].Hat = &exertYesHat{}
	c := addBattlefieldWithAST(gs, 0, name, p, tough, a, "creature")
	return gs, c
}

func attackWith(gs *GameState, ps ...*Permanent) {
	for _, p := range ps {
		p.Tapped = true
		setPermFlag(p, flagAttacking, true)
		setPermFlag(p, flagDeclaredAttacker, true)
		SetAttackerDefender(p, 1)
	}
	ApplyExertForAttackers(gs, 0, ps)
	DrainStack(gs)
}

func TestExert_CombatCelebrantUntapsAndAddsCombat(t *testing.T) {
	gs, cc := exertGame(t, "Combat Celebrant", 4, 1)
	wurm := addBattlefield(gs, 0, "Craw Wurm", 6, 4, "creature")
	attackWith(gs, cc, wurm)
	if wurm.Tapped || !cc.Tapped {
		t.Fatalf("exerted: the other creatures untap (wurm tapped=%v), the Celebrant stays tapped", wurm.Tapped)
	}
	if len(gs.PendingExtraCombats) != 1 {
		t.Fatalf("an additional combat phase follows, pending=%d", len(gs.PendingExtraCombats))
	}
	if cc.Flags["exert_skip_next_untap"] != 1 {
		t.Fatal("the exerted Celebrant skips its next untap")
	}
}

// Sibling (not on the benchmark): Watchful Naga draws when exerted; a
// "whenever you exert a creature" watcher (Resolute Survivors) fires once.
func TestExert_WatchfulNagaAndSurvivors(t *testing.T) {
	gs, naga := exertGame(t, "Watchful Naga", 3, 3)
	corpus, _ := astload.LoadReader(strings.NewReader(exertRows))
	ra, _ := corpus.Get("Resolute Survivors")
	addBattlefieldWithAST(gs, 0, "Resolute Survivors", 3, 4, ra, "creature")
	attackWith(gs, naga)
	if len(gs.Seats[0].Hand) != 1 {
		t.Fatalf("Watchful Naga exerted draws a card, hand=%d", len(gs.Seats[0].Hand))
	}
	if gs.Seats[1].Life != 39 {
		t.Fatalf("Resolute Survivors deals 1 to each opponent once, seat 1 life=%d", gs.Seats[1].Life)
	}
	_ = gameast.Filter{}
}
