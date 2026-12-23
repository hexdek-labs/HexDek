package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Row is verbatim prod ast_dataset.jsonl (192.168.1.206, export
// 2026-10-16). The ETB parses to a parsed_effect_residual no resolver
// matches and the grant to an equip_inline_ability no engine site reads,
// so before the per_card handler the card did nothing.
const fryingPanRow = `{"name": "Field-Tested Frying Pan", "oracle_text": "When this Equipment enters, create a Food token, then create a 1/1 white Halfling creature token and attach this Equipment to it.\nEquipped creature has \"Whenever you gain life, this creature gets +X/+X until end of turn, where X is the amount of life you gained.\"\nEquip {2}", "type_line": "Artifact — Equipment", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Field-Tested Frying Pan", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create a food token, then create a 1/1 white halfling creature token and attach this equipment to it"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this equipment enters, create a food token, then create a 1/1 white halfling creature token and attach this equipment to it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_inline_ability", "args": ["whenever you gain life, this creature gets +x/+x until end of turn, where x is the amount of life you gained.", {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature has \"whenever you gain life, this creature gets +x/+x until end of turn, where x is the amount of life you gained.\""}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{2}"], "raw": "equip {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

type panBoard struct {
	gs   *gameengine.GameState
	pan  *gameengine.Permanent
	bear *gameengine.Permanent // a second creature seat 0 controls
}

// newPanBoard casts the real-AST Pan on a populated 4-seat board.
func newPanBoard(t *testing.T) panBoard {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(fryingPanRow))
	if err != nil {
		t.Fatal(err)
	}
	gs := newGame(t, 4)
	for s := 1; s < 4; s++ {
		c := addPerm(gs, s, "Grizzly Bears", "creature")
		c.Card.BasePower, c.Card.BaseToughness = 2, 2
	}
	bear := addPerm(gs, 0, "Runeclaw Bear", "creature")
	bear.Card.BasePower, bear.Card.BaseToughness = 2, 2
	gs.Active = 0
	pan := castRealCard(t, gs, corpus, "Field-Tested Frying Pan", "artifact", "equipment")
	if pan == nil {
		t.Fatal("Pan did not resolve onto the battlefield")
	}
	return panBoard{gs: gs, pan: pan, bear: bear}
}

func panTokens(gs *gameengine.GameState, seat int, sub string) []*gameengine.Permanent {
	var out []*gameengine.Permanent
	for _, p := range gs.Seats[seat].Battlefield {
		if !p.IsToken() {
			continue
		}
		for _, ty := range p.Card.Types {
			if ty == sub {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

func panPT(gs *gameengine.GameState, p *gameengine.Permanent) (int, int) {
	return gs.PowerOf(p), gs.ToughnessOf(p)
}

func TestFryingPan_ETBFoodThenWhiteHalflingAttached(t *testing.T) {
	b := newPanBoard(t)
	gs := b.gs
	foods := panTokens(gs, 0, "food")
	halflings := panTokens(gs, 0, "halfling")
	if len(foods) != 1 || len(halflings) != 1 {
		t.Fatalf("want 1 Food + 1 Halfling, got %d Food, %d Halfling", len(foods), len(halflings))
	}
	h := halflings[0]
	if p, tt := panPT(gs, h); p != 1 || tt != 1 {
		t.Errorf("Halfling should be 1/1, got %d/%d", p, tt)
	}
	if cols := gs.ColorsOf(h); len(cols) != 1 || cols[0] != "W" {
		t.Errorf("Halfling should be white, got %v", cols)
	}
	if b.pan.AttachedTo != h {
		t.Errorf("Pan should be attached to the Halfling, attached to %v", b.pan.AttachedTo)
	}
	// Order: Food enters before the Halfling.
	fi, hi := -1, -1
	for i, p := range gs.Seats[0].Battlefield {
		if p == foods[0] {
			fi = i
		}
		if p == h {
			hi = i
		}
	}
	if !(fi >= 0 && fi < hi) {
		t.Errorf("Food (idx %d) must be created before the Halfling (idx %d)", fi, hi)
	}
	// Opponents get nothing.
	for s := 1; s < 4; s++ {
		if n := len(panTokens(gs, s, "food")) + len(panTokens(gs, s, "halfling")); n != 0 {
			t.Errorf("seat %d got %d Pan tokens", s, n)
		}
	}
}

func TestFryingPan_LifeGainPumpsByAmountAndStacks(t *testing.T) {
	b := newPanBoard(t)
	gs := b.gs
	h := b.pan.AttachedTo
	gameengine.GainLife(gs, 0, 4, "test")
	gameengine.DrainStack(gs)
	if p, tt := panPT(gs, h); p != 5 || tt != 5 {
		t.Fatalf("after gaining 4 the Halfling should be 5/5, got %d/%d", p, tt)
	}
	gameengine.GainLife(gs, 0, 2, "test")
	gameengine.DrainStack(gs)
	if p, tt := panPT(gs, h); p != 7 || tt != 7 {
		t.Errorf("a second gain of 2 should stack to 7/7, got %d/%d", p, tt)
	}
	// Only the equipped creature is pumped.
	if p, _ := panPT(gs, b.bear); p != 2 {
		t.Errorf("unequipped creature pumped to %d", p)
	}
	// Until end of turn.
	gameengine.ScanExpiredDurations(gs, "ending", "cleanup")
	if p, tt := panPT(gs, h); p != 1 || tt != 1 {
		t.Errorf("pump should expire at cleanup, Halfling is %d/%d", p, tt)
	}
}

func TestFryingPan_FoodSacrificeGainsThreePumpsThree(t *testing.T) {
	b := newPanBoard(t)
	gs := b.gs
	h := b.pan.AttachedTo
	food := panTokens(gs, 0, "food")[0]
	gs.Seats[0].ManaPool = 2
	if !gameengine.ActivatePredefinedTokenAbility(gs, 0, food) {
		t.Fatal("Food activation failed")
	}
	gameengine.DrainStack(gs)
	if p, tt := panPT(gs, h); p != 4 || tt != 4 {
		t.Errorf("Food (gain 3) should make the Halfling 4/4, got %d/%d", p, tt)
	}
}

func TestFryingPan_LifelinkCombatDamagePumps(t *testing.T) {
	b := newPanBoard(t)
	gs := b.gs
	h := b.pan.AttachedTo
	b.bear.Card.AST = &gameast.CardAST{Name: "Runeclaw Bear", Abilities: []gameast.Ability{&gameast.Keyword{Name: "lifelink", Raw: "lifelink"}}}
	b.bear.Card.BasePower = 3
	gs.InvalidateCharacteristicsCache()
	gameengine.SetAttackerDefender(b.bear, 1)
	gameengine.DealCombatDamageStep(gs, []*gameengine.Permanent{b.bear},
		map[*gameengine.Permanent][]*gameengine.Permanent{b.bear: nil}, false)
	gameengine.DrainStack(gs)
	if p, tt := panPT(gs, h); p != 4 || tt != 4 {
		t.Errorf("3 lifelink damage should make the Halfling 4/4, got %d/%d", p, tt)
	}
}

func TestFryingPan_ZeroAndOpponentGainDoNotTrigger(t *testing.T) {
	b := newPanBoard(t)
	gs := b.gs
	h := b.pan.AttachedTo
	gameengine.GainLife(gs, 0, 0, "test")
	for s := 1; s < 4; s++ {
		gameengine.GainLife(gs, s, 5, "test")
	}
	gameengine.DrainStack(gs)
	if p, tt := panPT(gs, h); p != 1 || tt != 1 {
		t.Errorf("0-life gain / opponent gains must not pump, Halfling is %d/%d", p, tt)
	}
}

func TestFryingPan_EquipMovesAbilityAndUnattachRemovesIt(t *testing.T) {
	b := newPanBoard(t)
	gs := b.gs
	h := b.pan.AttachedTo
	gs.Seats[0].ManaPool = 2
	if !gameengine.ActivateEquip(gs, 0, b.pan, b.bear) {
		t.Fatal("equip {2} failed")
	}
	gameengine.GainLife(gs, 0, 3, "test")
	gameengine.DrainStack(gs)
	if p, _ := panPT(gs, b.bear); p != 5 {
		t.Errorf("newly equipped creature should get +3/+3 (5), got %d", p)
	}
	if p, _ := panPT(gs, h); p != 1 {
		t.Errorf("Halfling no longer equipped but was pumped to %d", p)
	}
	b.pan.AttachedTo = nil
	gs.InvalidateCharacteristicsCache()
	gameengine.GainLife(gs, 0, 3, "test")
	gameengine.DrainStack(gs)
	if p, _ := panPT(gs, b.bear); p != 5 {
		t.Errorf("unattached Pan must grant nothing; bear went 5 -> %d", p)
	}
}

func TestFryingPan_AbilityStripRemovesGrant(t *testing.T) {
	b := newPanBoard(t)
	gs := b.gs
	h := b.pan.AttachedTo
	gs.RegisterContinuousEffect(&gameengine.ContinuousEffect{
		Layer: gameengine.LayerAbility, HandlerID: "pan_test_strip", Duration: gameengine.DurationPermanent,
		Predicate: func(_ *gameengine.GameState, p *gameengine.Permanent) bool { return p == h },
		ApplyFn: func(_ *gameengine.GameState, _ *gameengine.Permanent, c *gameengine.Characteristics) {
			c.Keywords = nil
			c.Abilities = nil
			c.LostAllAbilities = true
		},
	})
	gs.InvalidateCharacteristicsCache()
	gameengine.GainLife(gs, 0, 3, "test")
	gameengine.DrainStack(gs)
	if p, _ := panPT(gs, h); p != 1 {
		t.Errorf("a creature that lost all abilities has no granted trigger; pumped to %d", p)
	}
}

// The +X/+X is a continuous effect from a resolved ability, so it lasts until
// end of turn on the creature it already pumped (CR 611.2a, 611.2c) even
// after the Equipment moves away.
func TestFryingPan_PumpPersistsOnOldHolderAfterEquipMoves(t *testing.T) {
	b := newPanBoard(t)
	gs := b.gs
	h := b.pan.AttachedTo
	gameengine.GainLife(gs, 0, 3, "test")
	gameengine.DrainStack(gs)
	before, _ := panPT(gs, h)
	if before != 4 {
		t.Fatalf("Halfling should be pumped to 4 before the move, got %d", before)
	}
	gs.Seats[0].ManaPool = 2
	if !gameengine.ActivateEquip(gs, 0, b.pan, b.bear) {
		t.Fatal("equip {2} failed")
	}
	gs.InvalidateCharacteristicsCache()
	if p, _ := panPT(gs, h); p != 4 {
		t.Errorf("pump must persist on the old holder after the move; got %d", p)
	}
	if p, _ := panPT(gs, b.bear); p != 2 {
		t.Errorf("new holder must not inherit the old pump; got %d", p)
	}
}
