package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1513 / tape r8 g702: Court of Ardenvale ("return target permanent card
// with mana value 3 or less from your graveyard to your hand. If you're
// the monarch, return that permanent card to the battlefield instead")
// bounced an opponent's battlefield permanent every upkeep. Row from the
// prod ast_dataset.jsonl.
const courtOfArdenvaleRow = `{"name": "Court of Ardenvale", "oracle_text": "When this enchantment enters, you become the monarch.\nAt the beginning of your upkeep, return target permanent card with mana value 3 or less from your graveyard to your hand. If you're the monarch, return that permanent card to the battlefield instead.", "type_line": "Enchantment", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Court of Ardenvale", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "become_monarch_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment enters, you become the monarch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, return target permanent card with mana value 3 or less from your graveyard to your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "state_flag_check", "args": ["monarch"], "layer": null}, "return that permanent card to the battlefield instead"], "layer": null}, "raw": "if you're the monarch, return that permanent card to the battlefield instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func courtOfArdenvaleGame(t *testing.T) (*GameState, *Permanent, *gameast.Triggered) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(courtOfArdenvaleRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Court of Ardenvale")
	if !ok {
		t.Fatal("no Court of Ardenvale row")
	}
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 3, 0, "beginning", "upkeep"
	court := addBattlefield(gs, 0, "Court of Ardenvale", 0, 0, "enchantment")
	court.Card.AST = ast
	addBattlefield(gs, 1, "Weftstalker Ardent", 3, 3, "creature")
	return gs, court, ast.Abilities[1].(*gameast.Triggered)
}

func courtUpkeep(gs *GameState, court *Permanent, trig *gameast.Triggered) {
	PushTriggeredAbilityNode(gs, court, trig)
	for len(gs.Stack) > 0 {
		ResolveStackTop(gs)
	}
}

func TestCourtOfArdenvale_EmptyGraveyardBouncesNothing(t *testing.T) {
	gs, court, trig := courtOfArdenvaleGame(t)
	courtUpkeep(gs, court, trig)
	if len(gs.Seats[1].Battlefield) != 1 || len(gs.Seats[1].Hand) != 0 {
		t.Fatal("Court of Ardenvale bounced an opponent's permanent; it returns a card from its controller's graveyard")
	}
}

func TestCourtOfArdenvale_ReturnsSmallPermanentCard(t *testing.T) {
	gs, court, trig := courtOfArdenvaleGame(t)
	big := &Card{Name: "Big", Owner: 0, Types: []string{"creature"}, CMC: 5, ManaCostString: "{5}"}
	small := &Card{Name: "Small", Owner: 0, Types: []string{"artifact"}, CMC: 2, ManaCostString: "{2}"}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, big, small)
	courtUpkeep(gs, court, trig)
	if len(gs.Seats[0].Hand) != 1 || gs.Seats[0].Hand[0] != small {
		t.Fatalf("hand %v, want the mana value 2 permanent card", gs.Seats[0].Hand)
	}
	if len(gs.Seats[1].Battlefield) != 1 {
		t.Fatal("an opponent's permanent was bounced")
	}
}

func TestCourtOfArdenvale_MonarchReturnsToBattlefield(t *testing.T) {
	gs, court, trig := courtOfArdenvaleGame(t)
	BecomeMonarch(gs, 0)
	small := &Card{Name: "Small", Owner: 0, Types: []string{"artifact"}, CMC: 2, ManaCostString: "{2}"}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, small)
	courtUpkeep(gs, court, trig)
	found := false
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == small {
			found = true
		}
	}
	if !found {
		t.Fatal("as the monarch, Court of Ardenvale should return the card to the battlefield")
	}
}
