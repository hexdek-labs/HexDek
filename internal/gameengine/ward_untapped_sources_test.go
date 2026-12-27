package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r23 #1792 (T42): S2 cast Claim the Precious at Hamlet Vanguard (ward
// {2}) and the spell was countered with no payment, while S2 had three
// untapped Islands. The ward payer looked only at floating mana, which is
// empty once the spell's cost is paid; it now taps the caster's untapped
// sources like the "counter unless its controller pays" payer (#1913).
// Verbatim prod rows, 4 seats.
func TestWardCostPaidFromUntappedSources(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(wardUntappedRows))
	if err != nil {
		t.Fatal(err)
	}
	get := func(name string, owner int, types ...string) *Card {
		ast, ok := corpus.Get(name)
		if !ok {
			t.Fatalf("no row for %s", name)
		}
		return &Card{Name: name, AST: ast, Owner: owner, Types: types}
	}
	run := func(islands int) (*GameState, *Permanent, []*Permanent) {
		gs := NewGameState(4, rand.New(rand.NewSource(42)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 2, 42, "main", "precombat_main"
		for i := 0; i < 4; i++ {
			for j := 0; j < 3; j++ {
				gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Filler", Owner: i, Types: []string{"land"}})
			}
		}
		vanguard := &Permanent{Card: get("Hamlet Vanguard", 0, "creature", "human", "warrior"), Controller: 0, Owner: 0,
			Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		vanguard.Card.BasePower, vanguard.Card.BaseToughness = 2, 2
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, vanguard)
		var lands []*Permanent
		for i := 0; i < islands; i++ {
			l := &Permanent{Card: get("Island", 2, "land", "basic", "island"), Controller: 2, Owner: 2,
				Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
			lands = append(lands, l)
			gs.Seats[2].Battlefield = append(gs.Seats[2].Battlefield, l)
		}
		claim := get("Claim the Precious", 2, "sorcery")
		claim.ManaCostString, claim.CMC = "{1}{B}{B}", 3
		gs.Seats[2].Hand = append(gs.Seats[2].Hand, claim)
		AddMana(gs, gs.Seats[2], "B", 3, "probe")
		if err := CastSpell(gs, 2, claim, []Target{{Kind: TargetKindPermanent, Permanent: vanguard}}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		return gs, vanguard, lands
	}
	alive := func(gs *GameState, p *Permanent) bool {
		for _, q := range gs.Seats[0].Battlefield {
			if q == p {
				return true
			}
		}
		return false
	}

	gs, vanguard, lands := run(3)
	tapped := 0
	for _, l := range lands {
		if l.Tapped {
			tapped++
		}
	}
	if tapped != 2 {
		t.Errorf("ward {2} tapped %d Islands, want 2", tapped)
	}
	if alive(gs, vanguard) {
		t.Errorf("Claim the Precious was countered by ward {2} with three untapped Islands")
	}

	// One Island: ward {2} can't be paid, the spell is countered.
	gs, vanguard, lands = run(1)
	if !alive(gs, vanguard) {
		t.Errorf("Claim the Precious resolved without ward {2} being paid")
	}
	if lands[0].Tapped {
		t.Errorf("an unpayable ward tapped the Island")
	}
}

const wardUntappedRows = `{"name": "Claim the Precious", "oracle_text": "Destroy target creature. The Ring tempts you.", "type_line": "Sorcery", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Claim the Precious", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature"}, {"__ast_type__": "Keyword", "name": "the ring tempts you", "args": [], "raw": "the ring tempts you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hamlet Vanguard", "oracle_text": "Ward {2} (Whenever this creature becomes the target of a spell or ability an opponent controls, counter it unless that player pays {2}.)\nThis creature enters with two +1/+1 counters on it for each other nontoken Human you control.", "type_line": "Creature — Human Warrior", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Hamlet Vanguard", "abilities": [{"__ast_type__": "Keyword", "name": "ward", "args": ["{2}"], "raw": "ward {2}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": ["var", "+1/+1", "for_each:other nontoken human you control"], "layer": null}, "raw": "this creature enters with two +1/+1 counters on it for each other nontoken human you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Island", "oracle_text": "({T}: Add {U}.)", "type_line": "Basic Land — Island", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Island", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
