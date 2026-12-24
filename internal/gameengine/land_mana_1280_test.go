package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1280 — a plain land tap reads the land's parsed mana abilities: their
// cost, their pain/life rider and the commander colour-identity limit.
// Rows are verbatim prod ast_dataset.jsonl entries (2026-12-23 export).
const landManaRows = `
{"name": "Cabal Stronghold", "oracle_text": "{T}: Add {C}.\n{3}, {T}: Add {B} for each basic Swamp you control.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Cabal Stronghold", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "add_mana_per", "args": ["{B}", "basic swamp you control"], "layer": null}, "timing_restriction": null, "raw": "{3}, {t}: add {b} for each basic swamp you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Llanowar Wastes", "oracle_text": "{T}: Add {C}.\n{T}: Add {B} or {G}. This land deals 1 damage to you.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Llanowar Wastes", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{B}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{G}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "pick": 1, "or_more": false}, "timing_restriction": null, "raw": "{t}: add {b} or {g}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_damage", "args": [1], "layer": null}, "raw": "this land deals 1 damage to you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Command Tower", "oracle_text": "{T}: Add one mana of any color in your commander's color identity.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Command Tower", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color in your commander's color identity"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mana Confluence", "oracle_text": "{T}, Pay 1 life: Add one mana of any color.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mana Confluence", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": 1, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}, pay 1 life: add one mana of any color"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "City of Brass", "oracle_text": "Whenever this land becomes tapped, it deals 1 damage to you.\n{T}: Add one mana of any color.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "City of Brass", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "becomes_tapped", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "you", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this land becomes tapped, it deals 1 damage to you"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Opal Palace", "oracle_text": "{T}: Add {C}.\n{1}, {T}: Add one mana of any color in your commander's color identity. If you spend this mana to cast your commander, it enters with a number of additional +1/+1 counters on it equal to the number of times it's been cast from the command zone this game.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Opal Palace", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{1}, {t}: add one mana of any color in your commander's color identity"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["you spend this mana to cast your commander", "it enters with a number of additional +1/+1 counters on it equal to the number of times it's been cast from the command zone this game"], "layer": null}, "raw": "if you spend this mana to cast your commander, it enters with a number of additional +1/+1 counters on it equal to the number of times it's been cast from the command zone this game"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ancient Tomb", "oracle_text": "{T}: Add {C}{C}. This land deals 2 damage to you.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Ancient Tomb", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}{c}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_damage", "args": [2], "layer": null}, "raw": "this land deals 2 damage to you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func landManaGame(t *testing.T) *GameState {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(1)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "precombat_main", ""
	return gs
}

func landManaPerm(t *testing.T, gs *GameState, name string) *Permanent {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(landManaRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	p := addBattlefieldWithAST(gs, 0, name, 0, 0, ast, "land")
	p.Card.TypeLine = "Land"
	return p
}

func poolOf(gs *GameState) ColoredManaPool { return *EnsureTypedPool(gs.Seats[0]) }

// Cabal Stronghold: {B} costs {3}; a plain tap makes {C}.
func TestLandMana_CabalStrongholdTapsForColorless(t *testing.T) {
	gs := landManaGame(t)
	cs := landManaPerm(t, gs, "Cabal Stronghold")
	if LandCanProduceColor(cs.Card, "B") {
		t.Errorf("Cabal Stronghold produces {B} from a plain tap; its {B} ability costs {3}")
	}
	gs.Seats[0].Hand = []*Card{{Name: "Black Spell", ManaCostString: "{B}", Owner: 0}}
	if !TapLandForMana(gs, gs.Seats[0], cs, nil) {
		t.Fatal("tap failed")
	}
	if p := poolOf(gs); p.B != 0 || p.C != 1 {
		t.Errorf("pool %+v, want exactly {C}", p)
	}
}

// Llanowar Wastes: painless {C} when nothing needs B/G; {B} for 1 damage
// when a black pip is uncovered.
func TestLandMana_PainLandChargesOnlyForColour(t *testing.T) {
	gs := landManaGame(t)
	lw := landManaPerm(t, gs, "Llanowar Wastes")
	gs.Seats[0].Hand = []*Card{{Name: "Colorless Spell", ManaCostString: "{2}", Owner: 0}}
	TapLandForMana(gs, gs.Seats[0], lw, nil)
	if p := poolOf(gs); p.C != 1 || gs.Seats[0].Life != 20 {
		t.Fatalf("no coloured need: pool %+v life %d, want {C} and no damage", p, gs.Seats[0].Life)
	}

	gs2 := landManaGame(t)
	lw2 := landManaPerm(t, gs2, "Llanowar Wastes")
	gs2.Seats[0].Hand = []*Card{{Name: "Black Spell", ManaCostString: "{B}", Owner: 0}}
	TapLandForMana(gs2, gs2.Seats[0], lw2, nil)
	if p := *EnsureTypedPool(gs2.Seats[0]); p.B != 1 || gs2.Seats[0].Life != 19 {
		t.Errorf("black needed: pool %+v life %d, want {B} and 1 damage", p, gs2.Seats[0].Life)
	}
}

// Command Tower under a mono-black commander makes only {B}.
func TestLandMana_CommandTowerLimitedToIdentity(t *testing.T) {
	gs := landManaGame(t)
	ct := landManaPerm(t, gs, "Command Tower")
	cmdr := &Card{Name: "Tergrid, God of Fright", ManaCostString: "{3}{B}{B}", Colors: []string{"B"}, Owner: 0}
	stampCommanderIdentity([]*Card{ct.Card}, CommanderColorIdentity([]*Card{cmdr}))
	for _, col := range []string{"W", "U", "R", "G"} {
		if LandCanProduceColor(ct.Card, col) {
			t.Errorf("Command Tower (mono-black commander) can produce %s", col)
		}
	}
	if !LandCanProduceColor(ct.Card, "B") {
		t.Errorf("Command Tower cannot produce B for a black commander")
	}
	gs.Seats[0].Hand = []*Card{{Name: "White Spell", ManaCostString: "{W}", Owner: 0}}
	TapLandForMana(gs, gs.Seats[0], ct, nil)
	if p := poolOf(gs); p.W != 0 || p.B != 1 {
		t.Errorf("pool %+v, want {B}", p)
	}
}

// Opal Palace: the identity ability costs {1}; a plain tap makes {C}.
func TestLandMana_OpalPalaceTapsForColorless(t *testing.T) {
	gs := landManaGame(t)
	op := landManaPerm(t, gs, "Opal Palace")
	for _, col := range []string{"W", "U", "B", "R", "G"} {
		if LandCanProduceColor(op.Card, col) {
			t.Errorf("Opal Palace produces %s from a plain tap", col)
		}
	}
}

// Mana Confluence floated speculatively and never spent costs nothing;
// floated and spent, it costs its 1 life.
func TestLandMana_SpeculativePainOnlyWhenSpent(t *testing.T) {
	gs := landManaGame(t)
	mc := landManaPerm(t, gs, "Mana Confluence")
	seat := gs.Seats[0]
	seat.Hand = []*Card{{Name: "Red Spell", ManaCostString: "{R}", Owner: 0}}
	SpeculativeManaTap(gs, seat, mc, func() bool { return TapLandForMana(gs, seat, mc, nil) })
	if seat.Life != 20 {
		t.Fatalf("life %d right after a speculative tap, want 20 (deferred)", seat.Life)
	}
	ReleaseSpeculativeMana(gs)
	if seat.Life != 20 || mc.Tapped {
		t.Errorf("unspent float: life %d tapped %v, want 20 and untapped", seat.Life, mc.Tapped)
	}

	SpeculativeManaTap(gs, seat, mc, func() bool { return TapLandForMana(gs, seat, mc, nil) })
	pool := EnsureTypedPool(seat)
	pool.R = 0 // spent on the red spell
	seat.ManaPool = pool.Total()
	ReleaseSpeculativeMana(gs)
	if seat.Life != 19 {
		t.Errorf("spent float: life %d, want 19 (pay 1 life)", seat.Life)
	}
}

// City of Brass deals 1 damage whenever it becomes tapped.
func TestLandMana_CityOfBrassDamagesOnDeliberateTap(t *testing.T) {
	gs := landManaGame(t)
	cob := landManaPerm(t, gs, "City of Brass")
	if !TapLandForColor(gs, gs.Seats[0], cob, "G") {
		t.Fatal("tap failed")
	}
	if gs.Seats[0].Life != 19 {
		t.Errorf("life %d, want 19", gs.Seats[0].Life)
	}
}

// Ancient Tomb: {C}{C} for 2 damage.
func TestLandMana_AncientTombTwoColorlessTwoDamage(t *testing.T) {
	gs := landManaGame(t)
	at := landManaPerm(t, gs, "Ancient Tomb")
	TapLandForColor(gs, gs.Seats[0], at, "C")
	if p := poolOf(gs); p.C != 2 || gs.Seats[0].Life != 18 {
		t.Errorf("pool %+v life %d, want {C}{C} and 2 damage", p, gs.Seats[0].Life)
	}
}

// Settling deferred pain can remove permanents (a game-ending loss sweeps the
// seat's battlefield); the release walk must not index past the shrunken
// slice. Prod crashed with "index out of range [5] with length 0".
func TestLandMana_ReleaseSurvivesBattlefieldShrinking(t *testing.T) {
	gs := landManaGame(t)
	seat := gs.Seats[0]
	for i := 0; i < 6; i++ {
		addBattlefield(gs, 0, "Bear", 2, 2, "creature")
	}
	mc := landManaPerm(t, gs, "Mana Confluence")
	SpeculativeManaTap(gs, seat, mc, func() bool { return TapLandForMana(gs, seat, mc, nil) })
	pool := EnsureTypedPool(seat)
	pool.Any, pool.W, pool.U, pool.B, pool.R, pool.G, pool.C = 0, 0, 0, 0, 0, 0, 0
	seat.ManaPool = pool.Total()
	old := TriggerHook
	defer func() { TriggerHook = old }()
	TriggerHook = func(g *GameState, event string, ctx map[string]interface{}) {
		if event == "life_lost" {
			g.Seats[0].Battlefield = nil
		}
	}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("ReleaseSpeculativeMana panicked: %v", r)
		}
	}()
	ReleaseSpeculativeMana(gs)
}
