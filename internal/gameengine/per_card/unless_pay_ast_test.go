package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Rhystic Study, Mystic Remora, Smothering Tithe and Esper Sentinel have
// no per_card cast/draw handler: their printed lines resolve through the engine's
// "unless that player pays" decision (unless_pay_offer.go /
// unless_pay_residual.go). Tests give the permanent its real AST row.

func giveUnlessPayAST(t *testing.T, p *gameengine.Permanent) *gameengine.Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(unlessPayASTRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(p.Card.Name)
	if !ok {
		t.Fatalf("no AST row for %s", p.Card.Name)
	}
	p.Card.AST = ast
	return p
}

// unlessAnswerHat answers every unless-payment with pay.
type unlessAnswerHat struct {
	testHat
	pay bool
}

func (h *unlessAnswerHat) ChooseUnlessPay(*gameengine.GameState, int, gameengine.UnlessPayOffer) bool {
	return h.pay
}

// An opponent who could pay but whose Hat declines keeps its mana, and
// Rhystic Study's controller draws (the old handler paid for them
// whenever their pool allowed). 4 seats.
func TestRhysticStudy_OpponentHatDeclinesWeDraw(t *testing.T) {
	gs := newGame(t, 4)
	gs.Active, gs.Phase = 2, "main"
	giveUnlessPayAST(t, addPerm(gs, 0, "Rhystic Study", "enchantment"))
	addLibrary(gs, 0, "A", "B")
	gs.Seats[2].Hat = &unlessAnswerHat{pay: false}
	spell := addCard(gs, 2, "Ponder", "sorcery")
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, spell)
	gs.Seats[2].ManaPool = 3
	gameengine.EnsureTypedPool(gs.Seats[2])
	if err := gameengine.CastSpell(gs, 2, spell, nil); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	gameengine.DrainStack(gs)
	if len(gs.Seats[0].Hand) != 1 {
		t.Errorf("Rhystic controller hand = %d, want 1", len(gs.Seats[0].Hand))
	}
	for _, ev := range gs.EventLog {
		if ev.Kind == "pay_mana" && ev.Source == "Rhystic Study" {
			t.Errorf("the declining opponent paid the tax: %+v", ev)
		}
	}
}

// With no Hat answer the opponent pays {1} from untapped lands (the old
// handler only looked at the floating pool).
func TestRhysticStudy_OpponentPaysFromUntappedLand(t *testing.T) {
	gs := newGame(t, 4)
	gs.Active, gs.Phase = 2, "main"
	giveUnlessPayAST(t, addPerm(gs, 0, "Rhystic Study", "enchantment"))
	addLibrary(gs, 0, "A", "B")
	island := addPerm(gs, 2, "Island", "land", "basic", "island")
	spell := addCard(gs, 2, "Ponder", "sorcery")
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, spell)
	if err := gameengine.CastSpell(gs, 2, spell, nil); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	gameengine.DrainStack(gs)
	if len(gs.Seats[0].Hand) != 0 || !island.Tapped {
		t.Errorf("want the tax paid from the Island: hand %d, island tapped %v", len(gs.Seats[0].Hand), island.Tapped)
	}
}

// Esper Sentinel: the first noncreature spell an opponent casts each turn
// asks for {X} = its power; a declining opponent lets its controller draw,
// the second noncreature spell asks nothing. 4 seats.
func TestEsperSentinel_FirstNoncreatureSpellAsksForPower(t *testing.T) {
	gs := newGame(t, 4)
	gs.Active, gs.Phase = 2, "main"
	sentinel := giveUnlessPayAST(t, addPerm(gs, 0, "Esper Sentinel", "artifact", "creature"))
	sentinel.Card.BasePower, sentinel.Card.BaseToughness = 2, 1
	addLibrary(gs, 0, "A", "B", "C")
	h := &unlessOfferHat{}
	gs.Seats[2].Hat = h
	for i := 0; i < 2; i++ {
		spell := addCard(gs, 2, "Ponder", "sorcery")
		gs.Seats[2].Hand = append(gs.Seats[2].Hand, spell)
		gs.Seats[2].ManaPool = 5
		gameengine.EnsureTypedPool(gs.Seats[2])
		if err := gameengine.CastSpell(gs, 2, spell, nil); err != nil {
			t.Fatalf("CastSpell: %v", err)
		}
		gameengine.DrainStack(gs)
	}
	if len(h.amounts) != 1 || h.amounts[0] != 2 {
		t.Fatalf("offers %v, want one {2} (X = power)", h.amounts)
	}
	if len(gs.Seats[0].Hand) != 1 {
		t.Errorf("Sentinel controller hand = %d, want 1", len(gs.Seats[0].Hand))
	}
	// Its controller's own spells never trigger it.
	gs.Active = 0
	own := addCard(gs, 0, "Ponder", "sorcery")
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, own)
	if err := gameengine.CastSpell(gs, 0, own, nil); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	gameengine.DrainStack(gs)
	if len(h.amounts) != 1 {
		t.Errorf("own spell made an offer: %v", h.amounts)
	}
}

// unlessOfferHat declines and records the amounts offered.
type unlessOfferHat struct {
	testHat
	amounts []int
}

func (h *unlessOfferHat) ChooseUnlessPay(_ *gameengine.GameState, _ int, o gameengine.UnlessPayOffer) bool {
	h.amounts = append(h.amounts, o.Amount)
	return false
}

const unlessPayASTRows = `
{"name": "Smothering Tithe", "oracle_text": "Whenever an opponent draws a card, that player may pay {2}. If the player doesn't, you create a Treasure token. (It's an artifact with \"{T}, Sacrifice this token: Add one mana of any color.\")", "type_line": "Enchantment", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Smothering Tithe", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_draw_card", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that player may pay {2}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent draws a card, that player may pay {2}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["the_player", "deny"], "layer": null}, "you create a treasure token"], "layer": null}, "raw": "if the player doesn't, you create a treasure token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rhystic Study", "oracle_text": "Whenever an opponent casts a spell, you may draw a card unless that player pays {1}.", "type_line": "Enchantment", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Rhystic Study", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Modification", "kind": "draw_unless_pay", "args": [1, "opponent"], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts a spell, you may draw a card unless that player pays {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mystic Remora", "oracle_text": "Cumulative upkeep {1} (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)\nWhenever an opponent casts a noncreature spell, you may draw a card unless that player pays {4}.", "type_line": "Enchantment", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mystic Remora", "abilities": [{"__ast_type__": "Keyword", "name": "cumulative upkeep", "args": ["{1}"], "raw": "cumulative upkeep {1}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Modification", "kind": "draw_unless_pay", "args": [4, "opponent"], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts a noncreature spell, you may draw a card unless that player pays {4}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Esper Sentinel", "oracle_text": "Whenever an opponent casts their first noncreature spell each turn, draw a card unless that player pays {X}, where X is this creature's power.", "type_line": "Artifact Creature — Human Soldier", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Esper Sentinel", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["each turn, draw a card unless that player pays {x}, where x is this creature's power"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts their first noncreature spell each turn, draw a card unless that player pays {x}, where x is this creature's power"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
