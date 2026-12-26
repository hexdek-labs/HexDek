package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r11 #1059: Hallowed Haunting's cast trigger fired on Call of the
// Ring and made no Spirit Cleric: the quoted "This token's power and
// toughness are each equal to the number of Spirits you control" made the
// sentence a parsed_effect_residual the token grammar refused. Verbatim
// prod row.
const hallowedHauntingRow = `{"name": "Hallowed Haunting", "oracle_text": "As long as you control seven or more enchantments, creatures you control have flying and vigilance.\nWhenever you cast an enchantment spell, create a white Spirit Cleric creature token with \"This token's power and toughness are each equal to the number of Spirits you control.\"", "type_line": "Enchantment", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Hallowed Haunting", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_you_control_have", "args": ["as long as you control seven or more enchantments, creatures", "flying and vigilance"], "layer": null}, "raw": "as long as you control seven or more enchantments, creatures you control have flying and vigilance"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create a white spirit cleric creature token with \"this token's power and toughness are each equal to the number of spirits you control.\""], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast an enchantment spell, create a white spirit cleric creature token with \"this token's power and toughness are each equal to the number of spirits you control.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestResidualCDAToken_HallowedHauntingSpiritCleric(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(hallowedHauntingRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Hallowed Haunting")
	if !ok {
		t.Fatal("no Hallowed Haunting row")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 33, 1, "main", "precombat_main"
	hh := addBattlefield(gs, 1, "Hallowed Haunting", 0, 0, "enchantment")
	hh.Card.AST = ast
	RegisterReplacementsForPermanent(gs, hh)
	addBattlefield(gs, 1, "Drifting Spirit", 1, 1, "creature", "spirit")
	ench := &Card{Name: "Call of the Ring", Owner: 1, Types: []string{"enchantment"}, ManaCostString: "{1}{B}", CMC: 2, Colors: []string{"B"}}
	gs.Seats[1].Hand = append(gs.Seats[1].Hand, ench)
	AddMana(gs, gs.Seats[1], "B", 1, "test")
	AddMana(gs, gs.Seats[1], "C", 1, "test")
	if err := CastSpell(gs, 1, ench, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	var tok *Permanent
	for _, p := range gs.Seats[1].Battlefield {
		if p.IsToken() {
			tok = p
		}
	}
	if tok == nil {
		t.Fatal("no Spirit Cleric token created")
	}
	if !permanentHasSubtype(tok, "spirit") || !permanentHasSubtype(tok, "cleric") {
		t.Fatalf("token types %v, want a Spirit Cleric", tok.Card.Types)
	}
	// Two Spirits: the Drifting Spirit and the token itself.
	if p, tg := gs.PowerOf(tok), gs.ToughnessOf(tok); p != 2 || tg != 2 {
		t.Fatalf("Spirit Cleric is %d/%d, want 2/2 (two Spirits)", p, tg)
	}
	addBattlefield(gs, 1, "Another Spirit", 1, 1, "creature", "spirit")
	gs.InvalidateCharacteristicsCache()
	if p := gs.PowerOf(tok); p != 3 {
		t.Fatalf("Spirit Cleric power %d after a third Spirit, want 3", p)
	}
}
