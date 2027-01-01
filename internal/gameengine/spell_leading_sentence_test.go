package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// A one-shot sentence printed BEFORE an instant/sorcery's typed body was
// dropped (spellBodyWithSentences only kept "if" gates there): Rhystic
// Shield's "+0/+1 until end of turn", Cry of the Carnarium's "All creatures
// get -2/-2". And The Frightful Four's "that player loses life equal to
// that spell's mana value" (residual_event_object_action.go). 4 seats.

func TestSpellLeadingSentence_RhysticShieldFull(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs := unlessCostGame(t, h)
		AddMana(gs, gs.Seats[1], "C", 2, "probe")
		a := addBattlefield(gs, 0, "Bear", 2, 2, "creature")
		card := unlessCostCorpus(t, "Rhystic Shield")
		card.Types, card.CMC, card.ManaCostString = []string{"instant"}, 2, "{2}"
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
		AddMana(gs, gs.Seats[0], "C", 2, "probe")
		if err := CastSpell(gs, 0, card, nil); err != nil {
			t.Fatal(err)
		}
		DrainStack(gs)
		want := 5 // +0/+1 and the unpaid +0/+2
		if pay {
			want = 3
		}
		if a.Toughness() != want {
			t.Errorf("pay=%v: toughness %d, want %d", pay, a.Toughness(), want)
		}
	}
}

// Cry of the Carnarium (not on the benchmark): the -2/-2 sentence before
// the exile sentence.
func TestSpellLeadingSentence_CryOfTheCarnarium(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(leadingSentenceRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Cry of the Carnarium")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 3, 0, "main", "precombat_main"
	bear := addBattlefield(gs, 2, "Bear", 2, 2, "creature")
	big := addBattlefield(gs, 3, "Big", 4, 4, "creature")
	card := &Card{Name: "Cry of the Carnarium", Owner: 0, AST: ast, Types: []string{"sorcery"}, CMC: 3, ManaCostString: "{3}"}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "C", 3, "probe")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	alive := false
	for _, p := range gs.Seats[2].Battlefield {
		if p == bear {
			alive = true
		}
	}
	if alive || big.Toughness() != 2 {
		t.Errorf("bear alive %v, big toughness %d (want dead, 2)", alive, big.Toughness())
	}
}

func TestFirstNoncreatureSpell_FrightfulFourLifeLoss(t *testing.T) {
	gs, _ := firstNoncreatureGame(t, "The Frightful Four", nil)
	life := gs.Seats[2].Life
	castBy(t, gs, 2, "sorcery", 2) // {1} spell with 2 extra: mana value 1
	if gs.Seats[2].Life != life-1 {
		t.Errorf("life %d, want %d (that spell's mana value 1)", gs.Seats[2].Life, life-1)
	}
}

const leadingSentenceRows = `
{"name": "Cry of the Carnarium", "oracle_text": "All creatures get -2/-2 until end of turn. Exile all creature cards in all graveyards that were put there from the battlefield this turn. If a creature would die this turn, exile it instead.", "type_line": "Sorcery", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Cry of the Carnarium", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [-2, -2, "all", "until_eot"], "layer": null}, "raw": "all creatures get -2/-2 until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile all creature cards in all graveyards that were put there from the battlefield this turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": ["die_replacement", "if a creature would die"], "layer": null}, "raw": "if a creature would die this turn, exile it instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

// An AI activating Erratic Portal / Crystal Shard (no targets passed)
// announces the opponent's creature ("return target creature ..." starts
// with a verb, activation_target_gate.go), and that creature's controller
// is asked to pay.
func TestActivationTarget_ErraticPortalAIAnnounces(t *testing.T) {
	for _, name := range []string{"Erratic Portal", "Crystal Shard"} {
		h := &unlessHat{pay: false}
		gs := ccGame(t, h)
		gs.Phase, gs.Step = "main", "precombat_main"
		ep := addBattlefield(gs, 0, name, 0, 0, "artifact")
		ep.Card.AST = ccCard(t, name).AST
		mine := addBattlefield(gs, 0, "My Bear", 2, 2, "creature")
		theirs := addBattlefield(gs, 2, "Bear", 2, 2, "creature")
		AddMana(gs, gs.Seats[0], "C", 3, "probe")
		AddMana(gs, gs.Seats[0], "U", 1, "probe")
		AddMana(gs, gs.Seats[2], "C", 1, "probe")
		if err := ActivateAbility(gs, 0, ep, 0, nil); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		DrainStack(gs)
		if len(h.offers) != 1 || h.offers[0].Amount != 1 {
			t.Fatalf("%s: offers %+v, want one {1} to the targeted creature's controller", name, h.offers)
		}
		if fvOnBF(gs, theirs) || !fvOnBF(gs, mine) {
			t.Errorf("%s: opponent's creature on battlefield %v, own %v", name, fvOnBF(gs, theirs), fvOnBF(gs, mine))
		}
	}
}
