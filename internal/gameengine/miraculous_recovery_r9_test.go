package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r9 g801: Miraculous Recovery ("Return target creature card from
// your graveyard to the battlefield. Put a +1/+1 counter on it.") put the
// counter on the spell, so the returned creature stayed at its printed
// size. Row is the verbatim prod ast_dataset.jsonl entry.
const miraculousRecoveryRow = `
{"name": "Miraculous Recovery", "oracle_text": "Return target creature card from your graveyard to the battlefield. Put a +1/+1 counter on it.", "type_line": "Instant", "mana_cost": "{4}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Miraculous Recovery", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}], "layer": null}, "raw": "return target creature card from your graveyard to the battlefield"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "put a +1/+1 counter on it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestMiraculousRecovery_CounterGoesOnTheReturnedCreature(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(miraculousRecoveryRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Miraculous Recovery")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 2
	gs.Phase, gs.Step = "main", "precombat_main"
	saryth := &Card{Name: "Saryth, the Viper's Fang", Owner: 2, Types: []string{"creature", "human", "warlock"}, BasePower: 3, BaseToughness: 4, CMC: 3}
	gs.Seats[2].Graveyard = append(gs.Seats[2].Graveyard, saryth)
	spell := &Card{Name: "Miraculous Recovery", Owner: 2, Types: []string{"instant"}, CMC: 5, AST: ast}
	gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 2, Card: spell, Effect: collectSpellEffect(spell)})
	ResolveStackTop(gs)
	var back *Permanent
	for _, p := range gs.Seats[2].Battlefield {
		if p.Card == saryth {
			back = p
		}
	}
	if back == nil {
		t.Fatal("Saryth was not returned to the battlefield")
	}
	if back.Counters["+1/+1"] != 1 {
		t.Fatalf("returned creature has %d +1/+1 counters, want 1", back.Counters["+1/+1"])
	}
	if back.Power() != 4 || back.Toughness() != 5 {
		t.Fatalf("returned creature is %d/%d, want 4/5", back.Power(), back.Toughness())
	}
}
