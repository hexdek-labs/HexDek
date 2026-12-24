package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1292 — bucket trigger events (nontoken_creature_event, nontoken_ally_event
// …) aliased to "etb" made "whenever a nontoken creature you control dies"
// fire on the bearer's OWN entry. Rows are verbatim prod ast_dataset.jsonl
// entries.
const bucketEventRows = `
{"name": "Rayblade Trooper", "oracle_text": "When this creature enters, put a +1/+1 counter on target creature you control.\nWhenever a nontoken creature you control with a +1/+1 counter on it dies, create a 1/1 white Human Soldier creature token.\nWarp {1}{W} (You may cast this card from your hand for its warp cost. Exile this creature at the beginning of the next end step, then you may cast it from exile on a later turn.)", "type_line": "Creature — Human Soldier", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Rayblade Trooper", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, put a +1/+1 counter on target creature you control"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "nontoken_creature_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["white", "human", "soldier"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a nontoken creature you control with a +1/+1 counter on it dies, create a 1/1 white human soldier creature token"}, {"__ast_type__": "Keyword", "name": "warp", "args": ["{1}{w}"], "raw": "warp {1}{w}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gutter Grime", "oracle_text": "Whenever a nontoken creature you control dies, put a slime counter on this enchantment, then create a green Ooze creature token with \"This token's power and toughness are each equal to the number of slime counters on Gutter Grime.\"", "type_line": "Enchantment", "mana_cost": "{4}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Gutter Grime", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "nontoken_ally_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "slime", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a nontoken creature you control dies, put a slime counter on this enchantment, then create a green ooze creature token with \"this token's power and toughness are each equal to the number of slime counters on ~.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func bucketAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(bucketEventRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func tokenCount(gs *GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p.IsToken() {
			n++
		}
	}
	return n
}

// Rayblade Trooper entering must not create the Soldier its death trigger
// makes.
func TestBucketEvent_RaybladeDeathTriggerNotOnEntry(t *testing.T) {
	gs := sbGame(t)
	addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature") // a target for the +1/+1 counter
	card := &Card{Name: "Rayblade Trooper", Owner: 0, Types: []string{"creature", "human", "soldier"},
		ManaCostString: "{2}{W}", CMC: 3, BasePower: 2, BaseToughness: 2, AST: bucketAST(t, "Rayblade Trooper")}
	sbCast(t, gs, card, 3)
	if n := tokenCount(gs, 0); n != 0 {
		t.Errorf("Rayblade Trooper's entry created %d token(s); its token trigger is a death trigger", n)
	}
}

// Gutter Grime triggers on a nontoken creature's death, not on its own
// entry.
func TestBucketEvent_GutterGrimeOnDeathNotEntry(t *testing.T) {
	gs := sbGame(t)
	g := addBattlefieldWithAST(gs, 0, "Gutter Grime", 0, 0, bucketAST(t, "Gutter Grime"), "enchantment")
	FirePermanentETBTriggers(gs, g)
	DrainStack(gs)
	if g.Counters["slime"] != 0 {
		t.Fatalf("Gutter Grime got a slime counter on its own entry")
	}
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	DestroyPermanents(gs, []*Permanent{bear}, nil, false)
	DrainStack(gs)
	if g.Counters["slime"] != 1 {
		t.Errorf("slime counters %d after a nontoken creature died, want 1", g.Counters["slime"])
	}
}
