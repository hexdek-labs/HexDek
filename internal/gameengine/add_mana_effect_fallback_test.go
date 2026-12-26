package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// An add_mana_effect whose amount the structured resolver can't read
// ("where X is Vivi Ornitier's power") falls back to one mana. The
// fallback did a raw ManaPool++ that skipped AddMana, so the legality
// validator saw mana appear outside its window and flagged the activation
// as an under-payment (601.2f-h, Hex Judge, 124 hits once mana creatures
// were tapped for mana). Row is the verbatim prod ast_dataset.jsonl entry.
func TestAddManaEffectFallback_RoutesThroughAddMana(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(addManaFallbackRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("A-Vivi Ornitier")
	gs := NewGameState(4, rand.New(rand.NewSource(11)), nil)
	gs.Seed = 11
	gs.Phase, gs.Step = "main", "precombat_main"
	gs.Active = 0
	gs.EventPolicy = EventLogFull
	gs.Legality = NewLegalityValidator(11)
	vivi := &Permanent{
		Card:       &Card{Name: "A-Vivi Ornitier", AST: ast, Owner: 0, Types: []string{"legendary", "creature"}, BasePower: 0, BaseToughness: 3},
		Controller: 0, Owner: 0, Counters: map[string]int{}, Flags: map[string]int{}, Timestamp: gs.NextTimestamp(),
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, vivi)
	if err := ActivateAbility(gs, 0, vivi, 0, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if got := EnsureTypedPool(gs.Seats[0]).Total(); got != 1 {
		t.Fatalf("typed pool holds %d, want the 1 fallback mana", got)
	}
	if n := countAddManaEvents(gs, "A-Vivi Ornitier"); n != 1 {
		t.Errorf("%d add_mana events, want 1", n)
	}
	for _, v := range gs.Legality.Violations {
		if v.Rule == "601.2f-h" {
			t.Errorf("fallback mana read as an under-payment: %v", v)
		}
	}
}

// Verbatim prod ast_dataset.jsonl rows.
const addManaFallbackRows = `
{"name": "A-Vivi Ornitier", "oracle_text": "{T}: Add X mana in any combination of {U} and/or {R}, where X is Vivi Ornitier's power.\nWhenever you cast a noncreature spell, put a +1/+1 counter on Vivi Ornitier and it deals 1 damage to each opponent.", "type_line": "Legendary Creature — Wizard", "mana_cost": "{1}{U}{R}", "cmc": 3.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "A-Vivi Ornitier", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "add_mana_effect", "args": ["add x mana in any combination of {u} and/or {r}, where x is vivi ornitier's power"], "layer": null}, "timing_restriction": null, "raw": "{t}: add x mana in any combination of {u} and/or {r}, where x is vivi ornitier's power"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "vivi", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a noncreature spell, put a +1/+1 counter on vivi ornitier and it deals 1 damage to each opponent"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
