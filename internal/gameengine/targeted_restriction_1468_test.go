package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1468: the restriction arm stamped Flags["cant_block"] /
// ["cant_attack"] / ["unblockable"] on the SOURCE and never cleared them.
// Mardu Roughrider's "target creature can't block this turn" made Mardu
// Roughrider unable to block for the rest of the game and left the
// targeted creature free to block; the residual matcher (Unstoppable
// Ogre) picked an opponent's creature but locked it out of blocking
// forever. Rows are verbatim prod ast_dataset.jsonl entries.
const restrRows = `
{"name": "Mardu Roughrider", "oracle_text": "Whenever this creature attacks, target creature can't block this turn.", "type_line": "Creature — Orc Warrior", "mana_cost": "{2}{R}{W}{B}", "cmc": 5.0, "colors": ["B", "R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Mardu Roughrider", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "restriction", "args": ["target creature can't block this turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, target creature can't block this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Unstoppable Ogre", "oracle_text": "When this creature enters, target creature can't block this turn.", "type_line": "Artifact Creature — Ogre Warrior", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Unstoppable Ogre", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "restriction", "args": ["target creature can't block this turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, target creature can't block this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thundersong Trumpeter", "oracle_text": "{T}: Target creature can't attack or block this turn.", "type_line": "Creature — Human Soldier", "mana_cost": "{R}{W}", "cmc": 2.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Thundersong Trumpeter", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "restriction", "args": ["target creature can't attack or block this turn"], "layer": null}, "timing_restriction": null, "raw": "{t}: target creature can't attack or block this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Spara's Adjudicators", "oracle_text": "When this creature enters, target creature an opponent controls can't attack or block until your next turn.\n{2}, Exile this card from your hand: Target land gains \"{T}: Add {G}, {W}, or {U}\" until this card is cast from exile. You may cast this card for as long as it remains exiled.", "type_line": "Creature — Cat Citizen", "mana_cost": "{2}{G}{W}{U}", "cmc": 5.0, "colors": ["G", "U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Spara's Adjudicators", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "restriction", "args": ["target creature an opponent controls can't attack or block until your next turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, target creature an opponent controls can't attack or block until your next turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": true, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["target land gains \"{t}: add {g}, {w}, or {u}\" until this card is cast from exile"], "layer": null}, "timing_restriction": null, "raw": "{2}, exile this card from your hand: target land gains \"{t}: add {g}, {w}, or {u}\" until this card is cast from exile"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "may_cast_exiled", "args": ["while_exiled"], "layer": null}], "layer": null}, "raw": "you may cast this card for as long as it remains exiled"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Infiltrate", "oracle_text": "Target creature can't be blocked this turn.", "type_line": "Instant", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Infiltrate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "restriction", "args": ["target creature can't be blocked this turn"], "layer": null}], "layer": null}, "raw": "target creature can't be blocked this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func restrAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(restrRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func restrGame(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(23)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	opp := addBattlefield(gs, 1, "Opposing Ogre", 3, 3, "creature", "ogre")
	return gs, opp
}

func restrCleanup(gs *GameState) {
	gs.Phase, gs.Step = "ending", "cleanup"
	ScanExpiredDurations(gs, "ending", "cleanup")
}

func TestTargetedRestriction_MarduRoughriderTargetCantBlockThisTurn(t *testing.T) {
	gs, opp := restrGame(t)
	rr := addBattlefieldWithAST(gs, 0, "Mardu Roughrider", 5, 4, restrAST(t, "Mardu Roughrider"), "creature", "orc", "warrior")
	fireAttackTriggers(gs, 0, []*Permanent{rr})
	DrainStack(gs)
	if canBlockGS(gs, rr, opp) {
		t.Fatal("the opposing creature can still block after Mardu Roughrider's trigger")
	}
	if rr.Flags["cant_block"] != 0 || restrictedFromBlocking(rr) {
		t.Fatal("Mardu Roughrider restricted itself instead of its target")
	}
	restrCleanup(gs)
	if !canBlockGS(gs, rr, opp) {
		t.Fatal("'can't block this turn' outlived the turn")
	}
}

func TestTargetedRestriction_UnstoppableOgreResidualExpires(t *testing.T) {
	gs, opp := restrGame(t)
	ogre := addBattlefieldWithAST(gs, 0, "Unstoppable Ogre", 3, 3, restrAST(t, "Unstoppable Ogre"), "creature", "ogre", "warrior")
	FirePermanentETBTriggers(gs, ogre)
	DrainStack(gs)
	if canBlockGS(gs, ogre, opp) {
		t.Fatal("the opposing creature can block after Unstoppable Ogre's ETB")
	}
	restrCleanup(gs)
	if !canBlockGS(gs, ogre, opp) {
		t.Fatal("Unstoppable Ogre's 'can't block this turn' lasted past the turn")
	}
}

func TestTargetedRestriction_ThundersongTrumpeterAttackOrBlock(t *testing.T) {
	gs, opp := restrGame(t)
	ast := restrAST(t, "Thundersong Trumpeter")
	tr := addBattlefieldWithAST(gs, 0, "Thundersong Trumpeter", 2, 1, ast, "creature", "human", "soldier")
	if err := ActivateAbility(gs, 0, tr, firstActivated(ast), nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if canBlockGS(gs, tr, opp) {
		t.Fatal("target can still block")
	}
	gs.Active = 1
	if canAttackGS(gs, opp) {
		t.Fatal("target can still attack")
	}
	if restrictedFromAttacking(tr) || restrictedFromBlocking(tr) {
		t.Fatal("Thundersong Trumpeter restricted itself")
	}
}

func TestTargetedRestriction_SparasAdjudicatorsUntilYourNextTurn(t *testing.T) {
	gs, opp := restrGame(t)
	sa := addBattlefieldWithAST(gs, 0, "Spara's Adjudicators", 2, 4, restrAST(t, "Spara's Adjudicators"), "creature", "cat", "warrior")
	FirePermanentETBTriggers(gs, sa)
	DrainStack(gs)
	restrCleanup(gs)
	// Seat 1's turn: still restricted.
	gs.Active = 1
	UntapAll(gs, 1)
	if canAttackGS(gs, opp) {
		t.Fatal("the opposing creature can attack on its controller's turn, before Spara's controller's next turn")
	}
	// Seat 0's next turn: the restriction ends.
	gs.Active = 0
	UntapAll(gs, 0)
	if !canBlockGS(gs, sa, opp) {
		t.Fatal("'until your next turn' did not end at the start of its controller's turn")
	}
}

func TestTargetedRestriction_InfiltrateUnblockableThisTurn(t *testing.T) {
	gs, opp := restrGame(t)
	mine := addBattlefield(gs, 0, "My Bear", 2, 2, "creature", "bear")
	card := &Card{Name: "Infiltrate", Owner: 0, Types: []string{"instant"}, AST: restrAST(t, "Infiltrate")}
	eff := collectSpellEffect(card)
	if eff == nil {
		t.Fatal("Infiltrate has no spell body")
	}
	ResolveEffect(gs, &Permanent{Card: card, Controller: 0, Owner: 0, Flags: map[string]int{}}, eff)
	if canBlockGS(gs, mine, opp) {
		t.Fatal("Infiltrate's target can still be blocked")
	}
	restrCleanup(gs)
	if !canBlockGS(gs, mine, opp) {
		t.Fatal("Infiltrate's 'can't be blocked this turn' outlived the turn")
	}
}
