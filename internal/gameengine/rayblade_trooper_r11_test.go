package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r11 g1005 #1511: Rayblade Trooper ("Whenever a nontoken creature
// you control with a +1/+1 counter on it dies, create a 1/1 white Human
// Soldier creature token") missed the trigger when Morbid Opportunist,
// carrying the Trooper's +1/+1 counter, was sacrificed. The raw death-
// observer matcher failed closed on any " with " in the actor, so every
// counter-qualified death trigger was silent. Row is the verbatim prod
// ast_dataset.jsonl entry.
const raybladeTrooperRow = `{"name": "Rayblade Trooper", "oracle_text": "When this creature enters, put a +1/+1 counter on target creature you control.\nWhenever a nontoken creature you control with a +1/+1 counter on it dies, create a 1/1 white Human Soldier creature token.\nWarp {1}{W} (You may cast this card from your hand for its warp cost. Exile this creature at the beginning of the next end step, then you may cast it from exile on a later turn.)", "type_line": "Creature — Human Soldier", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Rayblade Trooper", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, put a +1/+1 counter on target creature you control"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "nontoken_creature_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["white", "human", "soldier"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a nontoken creature you control with a +1/+1 counter on it dies, create a 1/1 white human soldier creature token"}, {"__ast_type__": "Keyword", "name": "warp", "args": ["{1}{w}"], "raw": "warp {1}{w}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func raybladeGame(t *testing.T) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(raybladeTrooperRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Rayblade Trooper")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 9, 2
	addBattlefieldWithAST(gs, 2, "Rayblade Trooper", 2, 2, ast, "creature", "human", "soldier")
	return gs
}

func soldierTokens(gs *GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsToken() && p.Card != nil && strings.Contains(strings.ToLower(p.Card.Name), "soldier") {
			n++
		}
	}
	return n
}

func TestRaybladeTrooper_CounterCreatureDiesMakesSoldier(t *testing.T) {
	gs := raybladeGame(t)
	opp := addTestPerm(gs, 2, "Morbid Opportunist", "creature")
	opp.Counters["+1/+1"] = 1
	SacrificePermanent(gs, opp, "test")
	DrainStack(gs)
	if got := soldierTokens(gs, 2); got != 1 {
		t.Fatalf("Soldier tokens = %d, want 1 (a nontoken creature with a +1/+1 counter died)", got)
	}
}

// Controls: no counter, a different counter kind, and an opponent's
// creature do not trigger it.
func TestRaybladeTrooper_QualifierStillApplies(t *testing.T) {
	cases := []struct {
		name    string
		seat    int
		counter string
	}{
		{"no counter", 2, ""},
		{"-1/-1 counter", 2, "-1/-1"},
		{"opponent's creature", 0, "+1/+1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gs := raybladeGame(t)
			victim := addTestPerm(gs, tc.seat, "Grizzly Bears", "creature")
			if tc.counter != "" {
				victim.Counters[tc.counter] = 1
			}
			SacrificePermanent(gs, victim, "test")
			DrainStack(gs)
			if got := soldierTokens(gs, 2); got != 0 {
				t.Fatalf("Soldier tokens = %d, want 0", got)
			}
		})
	}
}

func TestDeathSpecFromRaw_CounterQualifier(t *testing.T) {
	spec, ok := deathSpecFromRaw("whenever a creature you control with one or more counters on it dies, exile that many cards")
	if !ok || !spec.withCounter || spec.counterKind != "" {
		t.Fatalf("one-or-more counters: spec=%+v ok=%v", spec, ok)
	}
	spec, ok = deathSpecFromRaw("whenever a creature an opponent controls with a -1/-1 counter on it dies, you may return that card")
	if !ok || !spec.opponentOnly || spec.counterKind != "-1/-1" {
		t.Fatalf("-1/-1 opponent: spec=%+v ok=%v", spec, ok)
	}
}
