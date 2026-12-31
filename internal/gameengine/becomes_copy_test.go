package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "This land becomes a copy of target land, except it has this ability."
// (and the other "becomes a copy of target X" wordings) did nothing, and
// Dark Depths' "When it has no ice counters on it, sacrifice it. If you
// do, create Marit Lage ..." state trigger was never checked. Rows are
// verbatim export entries; 4 seats.
const becomesCopyRows = `
{"name": "Afiya Grove", "oracle_text": "This enchantment enters with three +1/+1 counters on it.\nAt the beginning of your upkeep, move a +1/+1 counter from this enchantment onto target creature.\nWhen this enchantment has no +1/+1 counters on it, sacrifice it.", "type_line": "Enchantment", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Afiya Grove", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": [3, "+1/+1"], "layer": null}, "raw": "this enchantment enters with three +1/+1 counters on it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "move", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "target creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, move a +1/+1 counter from this enchantment onto target creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "conditional_state", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["no +1/+1 counters on it, sacrifice it"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment has no +1/+1 counters on it, sacrifice it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mirage Mirror", "oracle_text": "{2}: This artifact becomes a copy of target artifact, creature, enchantment, or land until end of turn.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mirage Mirror", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "becomes_creature_subject", "args": [["copy", "copy of target artifact, creature, enchantment, or land"]], "layer": null}, "timing_restriction": null, "raw": "{2}: this artifact becomes a copy of target artifact, creature, enchantment, or land until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thespian's Stage", "oracle_text": "{T}: Add {C}.\n{2}, {T}: This land becomes a copy of target land, except it has this ability.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Thespian's Stage", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["becomes_copy:subj=this land;target=target land"], "layer": null}, "timing_restriction": null, "raw": "{2}, {t}: this land becomes a copy of target land, except it has this ability"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Dark Depths", "oracle_text": "Dark Depths enters with ten ice counters on it.\n{3}: Remove an ice counter from Dark Depths.\nWhen Dark Depths has no ice counters on it, sacrifice it. If you do, create Marit Lage, a legendary 20/20 black Avatar creature token with flying and indestructible.", "type_line": "Legendary Snow Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Dark Depths", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": [10, "ice"], "layer": null}, "raw": "~ enters with ten ice counters on it"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "remove", "count": 1, "counter_kind": "ice", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{3}: remove an ice counter from ~"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "trigger_clause", "args": ["when ~ has no ice counters on it, sacrifice it"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["create marit lage, a legendary 20/20 black avatar creature token with flying and indestructible"], "layer": null}, "else_body": null}]}], "layer": null}, "raw": "when ~ has no ice counters on it, sacrifice it. if you do, create marit lage, a legendary 20/20 black avatar creature token with flying and indestructible"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func becomesCopyGame(t *testing.T) (*GameState, *astload.Corpus) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(becomesCopyRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(173)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	gs.Seats[0].ManaPool = 4
	gs.Seats[0].Mana = &ColoredManaPool{C: 4}
	return gs, c
}

func bcPlace(t *testing.T, gs *GameState, c *astload.Corpus, seat int, name string, types ...string) *Permanent {
	t.Helper()
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return addBattlefieldWithAST(gs, seat, name, 0, 0, ast, types...)
}

func TestBecomesCopy_ThespiansStageMakesMaritLage(t *testing.T) {
	gs, c := becomesCopyGame(t)
	stage := bcPlace(t, gs, c, 0, "Thespian's Stage", "land")
	depths := bcPlace(t, gs, c, 1, "Dark Depths", "land", "legendary")
	depths.Counters["ice"] = 10
	if err := ActivateAbility(gs, 0, stage, 1, []Target{{Kind: TargetKindPermanent, Permanent: depths, Seat: 1}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	StateBasedActions(gs)
	DrainStack(gs)
	power := 0
	for _, p := range gs.Seats[0].Battlefield {
		if gs.IsCreatureOf(p) {
			power += gs.PowerOf(p)
		}
	}
	if power != 20 {
		t.Fatalf("the copy has no ice counters: sacrificed for a 20/20, total power %d", power)
	}
	if len(gs.Seats[0].Graveyard) != 1 || gs.Seats[0].Graveyard[0].Name != "Thespian's Stage" {
		t.Fatalf("the card that goes to the graveyard is Thespian's Stage, got %v", gs.Seats[0].Graveyard)
	}
	if !permanentOnBattlefield(gs, depths) || depths.Counters["ice"] != 10 {
		t.Fatal("the real Dark Depths keeps its ice")
	}
}

// Siblings (not on the benchmark): Mirage Mirror is a copy until end of
// turn; Afiya Grove is sacrificed when its last +1/+1 counter is gone.
func TestBecomesCopy_MirageMirrorUntilEndOfTurn(t *testing.T) {
	gs, c := becomesCopyGame(t)
	mirror := bcPlace(t, gs, c, 0, "Mirage Mirror", "artifact")
	bears := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature")
	if err := ActivateAbility(gs, 0, mirror, 0, []Target{{Kind: TargetKindPermanent, Permanent: bears, Seat: 1}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	if !gs.IsCreatureOf(mirror) || gs.PowerOf(mirror) != 2 {
		t.Fatalf("Mirage Mirror is a 2/2 Grizzly Bears this turn, creature=%v power=%d", gs.IsCreatureOf(mirror), gs.PowerOf(mirror))
	}
	gs.Phase, gs.Step = "ending", "cleanup"
	ScanExpiredDurations(gs, gs.Phase, gs.Step)
	gs.InvalidateCharacteristicsCache()
	if gs.IsCreatureOf(mirror) {
		t.Fatal("the copy ends at cleanup")
	}
}

func TestBecomesCopy_AfiyaGroveNoCounters(t *testing.T) {
	gs, c := becomesCopyGame(t)
	grove := bcPlace(t, gs, c, 0, "Afiya Grove", "enchantment")
	grove.Counters["+1/+1"] = 1
	StateBasedActions(gs)
	DrainStack(gs)
	if !permanentOnBattlefield(gs, grove) {
		t.Fatal("with a counter it stays")
	}
	grove.Counters["+1/+1"] = 0
	StateBasedActions(gs)
	DrainStack(gs)
	if permanentOnBattlefield(gs, grove) {
		t.Fatal("with no +1/+1 counters it is sacrificed")
	}
}
