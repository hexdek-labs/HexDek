package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "You may pay {1}. If you do, ..." paid only from mana already floating
// and never asked the player, so with an empty pool (the normal state when
// a trigger resolves) it was never paid. The player now decides
// (OptionalCostPayer) and a yes taps its lands (CR 601.2g, 601.2h). Rows
// are verbatim; four seats.
const optionalCostRows = `{"name": "Springheart Nantuko", "oracle_text": "Bestow {1}{G}\nEnchanted creature gets +1/+1.\nLandfall — Whenever a land you control enters, you may pay {1}{G} if this permanent is attached to a creature you control. If you do, create a token that's a copy of that creature. If you didn't create a token this way, create a 1/1 green Insect creature token.", "type_line": "Enchantment Creature — Insect Monk", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Springheart Nantuko", "abilities": [{"__ast_type__": "Keyword", "name": "bestow", "args": ["{1}{g}"], "raw": "bestow {1}{g}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_buff", "args": [1, 1, {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature gets +1/+1"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["landfall", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["pay {1}{g} if this permanent is attached to a creature you control"]}, "body": {"__ast_type__": "CopyPermanent", "kind": "copy_permanent", "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "as_token": true}, "else_body": null}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a land you control enters, you may pay {1}{g} if this permanent is attached to a creature you control. if you do, create a token that's a copy of that creature"}], "layer": null}, "raw": "landfall - whenever a land you control enters, you may pay {1}{g} if this permanent is attached to a creature you control. if you do, create a token that's a copy of that creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["you didn't create a token this way", "create a 1/1 green insect creature token"], "layer": null}, "raw": "if you didn't create a token this way, create a 1/1 green insect creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wooden Sphere", "oracle_text": "Whenever a player casts a green spell, you may pay {1}. If you do, you gain 1 life.", "type_line": "Artifact", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Wooden Sphere", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "any_player_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["pay {1}"]}, "body": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}}, "intervening_if": null, "raw": "whenever a player casts a green spell, you may pay {1}. if you do, you gain 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

type declineOptionalHat struct{ GreedyHatStub }

func (*declineOptionalHat) ChooseOptionalPayment(*GameState, int, OptionalCostOffer) bool { return false }

func optionalCostGame(t *testing.T) (*GameState, *astload.Corpus) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(optionalCostRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(6012)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
	}
	return gs, c
}

func triggeredEffect(t *testing.T, a *gameast.CardAST) gameast.Effect {
	t.Helper()
	for _, ab := range a.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			return tr.Effect
		}
		if st, ok := ab.(*gameast.Static); ok && st.Modification != nil && st.Modification.ModKind == "ability_word" {
			for _, arg := range st.Modification.Args {
				if tr, ok := arg.(*gameast.Triggered); ok {
					return tr.Effect
				}
			}
		}
	}
	t.Fatal("no triggered ability")
	return nil
}

// Sibling (not on the benchmark): Wooden Sphere's "you may pay {1}. If you
// do, you gain 1 life" taps an untapped land when the pool is empty.
func TestOptionalCost_WoodenSpherePaysFromLands(t *testing.T) {
	gs, c := optionalCostGame(t)
	a, _ := c.Get("Wooden Sphere")
	sphere := addBattlefieldWithAST(gs, 0, "Wooden Sphere", 0, 0, a, "artifact")
	forest := addBattlefield(gs, 0, "Forest", 0, 0, "land", "basic", "forest")
	ResolveEffect(gs, sphere, triggeredEffect(t, a))
	if gs.Seats[0].Life != 41 || !forest.Tapped {
		t.Fatalf("pays {1} by tapping the Forest and gains 1: life=%d tapped=%v", gs.Seats[0].Life, forest.Tapped)
	}
}

func TestOptionalCost_PlayerCanDecline(t *testing.T) {
	gs, c := optionalCostGame(t)
	a, _ := c.Get("Wooden Sphere")
	sphere := addBattlefieldWithAST(gs, 0, "Wooden Sphere", 0, 0, a, "artifact")
	forest := addBattlefield(gs, 0, "Forest", 0, 0, "land", "basic", "forest")
	gs.Seats[0].Hat = &declineOptionalHat{}
	ResolveEffect(gs, sphere, triggeredEffect(t, a))
	if gs.Seats[0].Life != 40 || forest.Tapped {
		t.Fatalf("a player that declines pays nothing: life=%d tapped=%v", gs.Seats[0].Life, forest.Tapped)
	}
}

// Springheart Nantuko bestowed on a creature: +1/+1 once (not its own 1/1
// on top), and its landfall "you may pay {1}{G} if this permanent is
// attached to a creature you control. If you do, create a token that's a
// copy of that creature" copies the enchanted creature, paying from lands.
func TestOptionalCost_SpringheartNantukoBestowed(t *testing.T) {
	gs, c := optionalCostGame(t)
	a, _ := c.Get("Springheart Nantuko")
	host := addBattlefield(gs, 0, "Craw Wurm", 6, 4, "creature", "wurm")
	for i := 0; i < 2; i++ {
		addBattlefield(gs, 0, "Forest", 0, 0, "land", "basic", "forest")
	}
	gs.Seats[0].ManaPool = 2
	card := &Card{Name: "Springheart Nantuko", Owner: 0, AST: a, Types: []string{"enchantment", "creature", "insect", "monk"}, BasePower: 1, BaseToughness: 1}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	if err := CastWithBestow(gs, 0, card, host); err != nil {
		t.Fatal(err)
	}
	gs.InvalidateCharacteristicsCache()
	if gs.PowerOf(host) != 7 || gs.ToughnessOf(host) != 5 {
		t.Fatalf("Enchanted creature gets +1/+1 once: %d/%d", gs.PowerOf(host), gs.ToughnessOf(host))
	}
	var nantuko *Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == card {
			nantuko = p
		}
	}
	if nantuko == nil || gs.IsCreatureOf(nantuko) {
		t.Fatal("a bestowed Nantuko is an Aura, not a creature")
	}
	ResolveEffect(gs, nantuko, triggeredEffect(t, a))
	DrainStack(gs)
	wurms := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.DisplayName() == "Craw Wurm" {
			wurms++
		}
	}
	if wurms != 2 {
		t.Fatalf("a token copy of the enchanted Craw Wurm, got %d Wurms", wurms)
	}
}
