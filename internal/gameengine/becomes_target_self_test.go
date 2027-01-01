package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "When this creature becomes the target of a spell or ability, sacrifice
// it." never fired: the targeted event reached only per_card handlers, by
// name. Phantasmal Image's copy (carrying the copied name) was never
// found either. Row is verbatim; four seats.
const becomesTargetRows = `{"name": "Phantasmal Bear", "oracle_text": "When this creature becomes the target of a spell or ability, sacrifice it.", "type_line": "Creature — Bear Illusion", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Phantasmal Bear", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "becomes_target", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "raw": "when this creature becomes the target of a spell or ability, sacrifice it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func becomesTargetOnBF(gs *GameState, p *Permanent) bool {
	for _, s := range gs.Seats {
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}

// Sibling (not on the benchmark): Phantasmal Bear. Only the targeted one.
func TestBecomesTarget_PhantasmalBear(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(becomesTargetRows))
	if err != nil {
		t.Fatal(err)
	}
	a, _ := corpus.Get("Phantasmal Bear")
	gs := NewGameState(4, rand.New(rand.NewSource(7075)), nil)
	b1 := addBattlefieldWithAST(gs, 1, "Phantasmal Bear", 2, 2, a, "creature", "bear", "illusion")
	b2 := addBattlefieldWithAST(gs, 1, "Phantasmal Bear", 2, 2, a, "creature", "bear", "illusion")
	fireTargetedASTTriggers(gs, &StackItem{Controller: 0, Card: &Card{Name: "Murder", Types: []string{"instant"}}, Targets: []Target{{Kind: TargetKindPermanent, Permanent: b1, Seat: 1}}})
	DrainStack(gs)
	if becomesTargetOnBF(gs, b1) {
		t.Fatal("the targeted Phantasmal Bear is sacrificed")
	}
	if !becomesTargetOnBF(gs, b2) {
		t.Fatal("the other Phantasmal Bear is not")
	}
}

// Phantasmal Image's copy has the ability as FlagSacrificeWhenTargeted.
func TestBecomesTarget_PhantasmalImageCopy(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(7076)), nil)
	image := addBattlefield(gs, 0, "Craw Wurm", 6, 4, "creature", "wurm", "illusion")
	image.Flags[FlagSacrificeWhenTargeted] = 1
	wurm := addBattlefield(gs, 1, "Craw Wurm", 6, 4, "creature", "wurm")
	fireTargetedASTTriggers(gs, &StackItem{Controller: 0, Card: &Card{Name: "Ephemerate", Types: []string{"instant"}}, Targets: []Target{{Kind: TargetKindPermanent, Permanent: image, Seat: 0}}})
	DrainStack(gs)
	if becomesTargetOnBF(gs, image) {
		t.Fatal("the Image copy is sacrificed when targeted")
	}
	if !becomesTargetOnBF(gs, wurm) {
		t.Fatal("the real Craw Wurm is untouched")
	}
}
