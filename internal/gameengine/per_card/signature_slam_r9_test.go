package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r9 g806 #360-365: Signature Slam put its +1/+1 counter on Rafiq and
// dealt no damage; the export dropped "then each modified creature you
// control deals damage equal to its power to target creature you don't
// control". Row is the verbatim prod ast_dataset.jsonl entry.
const signatureSlamRow = `{"name": "Signature Slam", "oracle_text": "Put a +1/+1 counter on target creature you control, then each modified creature you control deals damage equal to its power to target creature you don't control. (Equipment, Auras you control, and counters are modifications.)", "type_line": "Instant", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Signature Slam", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "put a +1/+1 counter on target creature you control, then each modified creature you control deals damage equal to its power to target creature you don't control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestSignatureSlamR9_ModifiedCreaturesDealDamage(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(signatureSlamRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Signature Slam")
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 1, "main", "precombat_main"

	rafiq := addPerm(gs, 1, "Rafiq of the Many", "legendary", "creature")
	rafiq.Card.BasePower, rafiq.Card.BaseToughness = 3, 3
	knight := addPerm(gs, 1, "Knight Token", "creature")
	knight.Card.BasePower, knight.Card.BaseToughness = 2, 2
	knight.Counters["+1/+1"] = 1 // modified: 3/3
	plain := addPerm(gs, 1, "Grizzly Bears", "creature")
	plain.Card.BasePower, plain.Card.BaseToughness = 2, 2 // not modified
	foe := addPerm(gs, 3, "Craterhoof Behemoth", "creature")
	foe.Card.BasePower, foe.Card.BaseToughness = 5, 10
	bystander := addPerm(gs, 2, "Llanowar Elves", "creature")
	bystander.Card.BasePower, bystander.Card.BaseToughness = 1, 1

	slam := addCard(gs, 1, "Signature Slam", "instant")
	slam.AST = ast
	gs.Seats[1].Hand = append(gs.Seats[1].Hand, slam)
	gs.Seats[1].ManaPool = 3
	// The export announces only the counter's target (the tape's
	// target_count=1); the creature you don't control is picked at
	// resolution.
	targets := []gameengine.Target{
		{Kind: gameengine.TargetKindPermanent, Permanent: rafiq, Seat: 1},
	}
	if err := gameengine.CastSpell(gs, 1, slam, targets); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)

	if got := rafiq.Counters["+1/+1"]; got != 1 {
		t.Fatalf("Rafiq has %d +1/+1 counters, want 1", got)
	}
	// Rafiq (4) + the Knight (3) are modified; the Bears are not.
	if foe.MarkedDamage != 7 {
		t.Fatalf("Craterhoof took %d damage, want 7 (Rafiq 4 + Knight 3)", foe.MarkedDamage)
	}
	if bystander.MarkedDamage != 0 {
		t.Fatalf("an untargeted creature took damage")
	}
}
