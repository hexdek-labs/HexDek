package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Verbatim prod rows.
const abradeR16Rows = `{"name": "Arcane Signet", "oracle_text": "{T}: Add one mana of any color in your commander's color identity.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Arcane Signet", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color in your commander's color identity"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Abrade", "oracle_text": "Choose one —\n• Abrade deals 3 damage to target creature.\n• Destroy target artifact.", "type_line": "Instant", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Abrade", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • ~ deals 3 damage to target creature. ; • destroy target artifact"], "layer": null}, "raw": "choose one — • ~ deals 3 damage to target creature. ; • destroy target artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Tape r16 g1505 #988-#993: Abrade was cast with mode 0 ("deals 3 damage
// to target creature") chosen, and the handler resolved destroy_artifact
// on Arcane Signet. The handler must follow the mode chosen at cast.
func TestAbradeR16_ResolvesTheModeChosenAtCast(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(abradeR16Rows))
	if err != nil {
		t.Fatal(err)
	}
	abAST, _ := corpus.Get("Abrade")
	sigAST, _ := corpus.Get("Arcane Signet")
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 25, 2, "main", "precombat_main"
	sig := addPerm(gs, 1, "Arcane Signet", "artifact")
	sig.Card.AST, sig.Card.CMC = sigAST, 2
	bear := addPerm(gs, 3, "Grizzly Bears", "creature", "bear")
	bear.Card.BasePower, bear.Card.BaseToughness = 2, 2
	ab := &gameengine.Card{Name: "Abrade", Owner: 2, Types: []string{"instant"}, TypeLine: "instant", AST: abAST, CMC: 2, ManaCostString: "{1}{R}"}
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, ab)
	gameengine.AddMana(gs, gs.Seats[2], "R", 2, "probe")
	if err := gameengine.CastSpell(gs, 2, ab, nil); err != nil {
		t.Fatal(err)
	}
	var mode int = -1
	for _, ev := range gs.EventLog {
		if ev.Kind == "modal_modes_chosen" && ev.Source == "Abrade" {
			if m, ok := ev.Details["modes"].([]int); ok && len(m) > 0 {
				mode = m[0]
			}
		}
	}
	gameengine.DrainStack(gs)
	sigAlive, bearHit := false, false
	for _, p := range gs.Seats[1].Battlefield {
		sigAlive = sigAlive || p == sig
	}
	for _, p := range gs.Seats[3].Battlefield {
		bearHit = bearHit || (p == bear && p.MarkedDamage >= 2)
	}
	for _, c := range gs.Seats[3].Graveyard {
		bearHit = bearHit || c == bear.Card
	}
	switch mode {
	case 0:
		if !sigAlive || !bearHit {
			t.Fatalf("mode 0 (3 damage to a creature) was chosen; Signet alive=%v, Bears hit=%v", sigAlive, bearHit)
		}
	case 1:
		if sigAlive {
			t.Fatal("mode 1 (destroy target artifact) was chosen and the Signet survived")
		}
	default:
		t.Fatalf("no modal_modes_chosen recorded for Abrade (mode=%d)", mode)
	}
}
