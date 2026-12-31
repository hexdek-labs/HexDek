package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "If you control a <type>, <draw / gain life>" as the later sentence of
// a triggered ability, an activated ability or a spell. Rows from the
// live export; 4 seats.
const ifTailRows = `
{"name": "Hero in Training", "oracle_text": "When this creature enters, draw a card. If you control another Hero, you gain 2 life.", "type_line": "Creature — Human Hero", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Hero in Training", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, draw a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "controls_permanent", "args": ["another", "hero"], "layer": null}, "you gain 2 life"], "layer": null}, "raw": "if you control another hero, you gain 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Scroll of Avacyn", "oracle_text": "{1}, Sacrifice this artifact: Draw a card. If you control an Angel, you gain 5 life.", "type_line": "Artifact", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Scroll of Avacyn", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}, sacrifice this artifact: draw a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "controls_creature_subtype", "args": ["angel"], "layer": null}, "you gain 5 life"], "layer": null}, "raw": "if you control an angel, you gain 5 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Chilling Trap", "oracle_text": "Target creature gets -4/-0 until end of turn. If you control a Wizard, draw a card.", "type_line": "Instant", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Chilling Trap", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Buff", "kind": "buff", "power": -4, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "target creature gets -4/-0 until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "controls_creature_subtype", "args": ["wizard"], "layer": null}, "draw a card"], "layer": null}, "raw": "if you control a wizard, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func ifTailCard(t *testing.T, name string, types ...string) *Card {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(ifTailRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return &Card{Name: name, Owner: 0, Types: types, AST: ast, BasePower: 2, BaseToughness: 2}
}

func ifTailGame() *GameState {
	gs := NewGameState(4, rand.New(rand.NewSource(303)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for s := 0; s < 4; s++ {
		gs.Seats[s].Life = 40
		for i := 0; i < 10; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Filler", Owner: s, Types: []string{"land"}})
		}
	}
	return gs
}

// Hero in Training: "When this creature enters, draw a card. If you
// control another Hero, you gain 2 life."
func TestIfTail_HeroInTrainingAnotherHero(t *testing.T) {
	for _, other := range []bool{true, false} {
		gs := ifTailGame()
		if other {
			addBattlefield(gs, 0, "Hero of Leina Tower", 1, 1, "creature", "human", "hero")
		}
		card := ifTailCard(t, "Hero in Training", "creature")
		card.Types = []string{"creature", "human", "hero"}
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
		gs.Seats[0].ManaPool = 10
		if err := CastSpell(gs, 0, card, nil); err != nil {
			t.Fatal(err)
		}
		DrainStack(gs)
		want := 40
		if other {
			want = 42
		}
		if gs.Seats[0].Life != want {
			t.Fatalf("another Hero=%v: life %d, want %d (Hero in Training itself is not another Hero)", other, gs.Seats[0].Life, want)
		}
	}
}

// Scroll of Avacyn: "{1}, Sacrifice this artifact: Draw a card. If you
// control an Angel, you gain 5 life."
func TestIfTail_ScrollOfAvacynAngel(t *testing.T) {
	for _, angel := range []bool{true, false} {
		gs := ifTailGame()
		if angel {
			addBattlefield(gs, 0, "Serra Angel", 4, 4, "creature", "angel")
		}
		scroll := addBattlefield(gs, 0, "Scroll of Avacyn", 0, 0, "artifact")
		scroll.Card.AST = ifTailCard(t, "Scroll of Avacyn", "artifact").AST
		gs.Seats[0].ManaPool = 5
		if err := ActivateAbility(gs, 0, scroll, 0, nil); err != nil {
			t.Fatal(err)
		}
		DrainStack(gs)
		want := 40
		if angel {
			want = 45
		}
		if gs.Seats[0].Life != want {
			t.Fatalf("angel=%v: life %d, want %d", angel, gs.Seats[0].Life, want)
		}
	}
}

// Chilling Trap: "Target creature gets -4/-0 until end of turn. If you
// control a Wizard, draw a card." The spell dropped the sentence: its
// condition was not one the spell path could answer.
func TestIfTail_ChillingTrapWizard(t *testing.T) {
	for _, wizard := range []bool{true, false} {
		gs := ifTailGame()
		if wizard {
			addBattlefield(gs, 0, "Merfolk Looter", 1, 1, "creature", "wizard")
		}
		ogre := addBattlefield(gs, 1, "Gray Ogre", 2, 2, "creature")
		card := ifTailCard(t, "Chilling Trap", "instant")
		PushStackItem(gs, &StackItem{Controller: 0, Card: card, Kind: "spell", Effect: CollectSpellEffectOf(card),
			Targets: []Target{{Kind: TargetKindPermanent, Permanent: ogre, Seat: 1}}})
		hand := len(gs.Seats[0].Hand)
		ResolveStackTop(gs)
		want := hand
		if wizard {
			want++
		}
		if got := len(gs.Seats[0].Hand); got != want {
			t.Fatalf("wizard=%v: hand %d, want %d", wizard, got, want)
		}
		if gs.PowerOf(ogre) != -2 && gs.PowerOf(ogre) != 0 {
			t.Fatalf("Gray Ogre gets -4/-0: power %d", gs.PowerOf(ogre))
		}
	}
}
