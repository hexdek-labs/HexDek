package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1468: "where X is the number of opponents you have" resolved X as 0
// for Embereth Skyblazer (stat_modification was a log-only stub) and Rot
// Hulk (Reanimate returned only the first match, whatever its count). The
// Reanimate fix also covers "return all <X> cards" (Splendid Reclamation)
// and Marshal's Anthem's "up to X, where X is the number of times this
// enchantment was kicked". The opponents tests are four-player games, so
// X is 3. Rows are verbatim prod ast_dataset.jsonl entries.
const opponentsXRows = `
{"name": "Rot Hulk", "oracle_text": "Menace\nWhen this creature enters, return up to X target Zombie cards from your graveyard to the battlefield, where X is the number of opponents you have.", "type_line": "Creature — Zombie", "mana_cost": "{5}{B}{B}", "cmc": 7.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Rot Hulk", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "zombie", "quantifier": "up_to_n", "count": "x", "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, return up to x target zombie cards from your graveyard to the battlefield, where x is the number of opponents you have"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Embereth Skyblazer", "oracle_text": "During your turn, this creature has flying.\nWhenever this creature attacks, you may pay {2}{R}. If you do, creatures you control get +X/+0 until end of turn, where X is the number of opponents you have.", "type_line": "Creature — Human Knight", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Embereth Skyblazer", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "during_your_turn_rider", "args": [], "layer": null}, "raw": "during your turn, this creature has flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["pay {2}{r}"]}, "body": {"__ast_type__": "Modification", "kind": "stat_modification", "args": ["creatures you control get +x/+0 until end of turn, where x is the number of opponents you have"], "layer": null}, "else_body": null}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, you may pay {2}{r}. if you do, creatures you control get +x/+0 until end of turn, where x is the number of opponents you have"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Splendid Reclamation", "oracle_text": "Return all land cards from your graveyard to the battlefield tapped.", "type_line": "Sorcery", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Splendid Reclamation", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "land", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}], "layer": null}, "raw": "return all land cards from your graveyard to the battlefield tapped"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Marshal's Anthem", "oracle_text": "Multikicker {1}{W} (You may pay an additional {1}{W} any number of times as you cast this spell.)\nCreatures you control get +1/+1.\nWhen this enchantment enters, return up to X target creature cards from your graveyard to the battlefield, where X is the number of times this enchantment was kicked.", "type_line": "Enchantment", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Marshal's Anthem", "abilities": [{"__ast_type__": "Keyword", "name": "multikicker", "args": ["{1}{w}"], "raw": "multikicker {1}{w}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1], "layer": null}, "raw": "creatures you control get +1/+1"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "up_to_n", "count": "x", "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment enters, return up to x target creature cards from your graveyard to the battlefield, where x is the number of times this enchantment was kicked"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func opponentsXAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(opponentsXRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func opponentsXGame(t *testing.T) *GameState {
	t.Helper()
	gs := NewGameState(4, rand.New(rand.NewSource(7)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	return gs
}

func opponentsXGraveyard(gs *GameState, typ string, names ...string) {
	for _, n := range names {
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard,
			&Card{Name: n, Owner: 0, Types: []string{"creature", typ}, BasePower: 2, BaseToughness: 2})
	}
}

func opponentsXReturned(gs *GameState, prefix string) int {
	n := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card != nil && strings.HasPrefix(p.Card.Name, prefix) {
			n++
		}
	}
	return n
}

func TestOpponentsX_RotHulkReturnsOneZombiePerOpponent(t *testing.T) {
	gs := opponentsXGame(t)
	opponentsXGraveyard(gs, "zombie", "Zombie A", "Zombie B", "Zombie C", "Zombie D")
	hulk := addBattlefieldWithAST(gs, 0, "Rot Hulk", 5, 5, opponentsXAST(t, "Rot Hulk"), "creature", "zombie")
	FirePermanentETBTriggers(gs, hulk)
	DrainStack(gs)
	if got := opponentsXReturned(gs, "Zombie "); got != 3 {
		t.Fatalf("Rot Hulk returned %d Zombies with three opponents, want 3", got)
	}

	// Two players: one opponent, one Zombie.
	gs = NewGameState(2, rand.New(rand.NewSource(7)), nil)
	gs.Turn, gs.Active = 3, 0
	opponentsXGraveyard(gs, "zombie", "Zombie A", "Zombie B")
	hulk = addBattlefieldWithAST(gs, 0, "Rot Hulk", 5, 5, opponentsXAST(t, "Rot Hulk"), "creature", "zombie")
	FirePermanentETBTriggers(gs, hulk)
	DrainStack(gs)
	if got := opponentsXReturned(gs, "Zombie "); got != 1 {
		t.Fatalf("Rot Hulk returned %d Zombies with one opponent, want 1", got)
	}
}

func TestOpponentsX_MarshalsAnthemReturnsOnePerKick(t *testing.T) {
	gs := opponentsXGame(t)
	opponentsXGraveyard(gs, "soldier", "Dead A", "Dead B", "Dead C")
	anthem := addBattlefieldWithAST(gs, 0, "Marshal's Anthem", 0, 0, opponentsXAST(t, "Marshal's Anthem"), "enchantment")
	anthem.Flags["multikick_count"] = 2
	FirePermanentETBTriggers(gs, anthem)
	DrainStack(gs)
	if got := opponentsXReturned(gs, "Dead "); got != 2 {
		t.Fatalf("Marshal's Anthem kicked twice returned %d creatures, want 2", got)
	}
}

func TestOpponentsX_SplendidReclamationReturnsAllLands(t *testing.T) {
	gs := opponentsXGame(t)
	for _, n := range []string{"Land A", "Land B", "Land C"} {
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: n, Owner: 0, Types: []string{"land"}})
	}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Not A Land", Owner: 0, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1})
	card := &Card{Name: "Splendid Reclamation", Owner: 0, Types: []string{"sorcery"}, AST: opponentsXAST(t, "Splendid Reclamation")}
	eff := collectSpellEffect(card)
	if eff == nil {
		t.Fatal("Splendid Reclamation has no spell body")
	}
	ResolveEffect(gs, &Permanent{Card: card, Controller: 0, Owner: 0, Flags: map[string]int{}}, eff)
	if got := opponentsXReturned(gs, "Land "); got != 3 {
		t.Fatalf("Splendid Reclamation returned %d lands, want all 3", got)
	}
	if got := opponentsXReturned(gs, "Not A Land"); got != 0 {
		t.Fatal("Splendid Reclamation returned a creature card")
	}
}

func TestOpponentsX_EmberethSkyblazerPumpsByOpponents(t *testing.T) {
	gs := opponentsXGame(t)
	gs.Phase, gs.Step = "combat", "declare_attackers"
	sky := addBattlefieldWithAST(gs, 0, "Embereth Skyblazer", 3, 2, opponentsXAST(t, "Embereth Skyblazer"), "creature", "human", "knight")
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	theirs := addBattlefield(gs, 1, "Their Bears", 2, 2, "creature")
	p := EnsureTypedPool(gs.Seats[0])
	*p = ColoredManaPool{Any: 3}
	gs.Seats[0].ManaPool = 3
	fireAttackTriggers(gs, 0, []*Permanent{sky})
	DrainStack(gs)
	if got := gs.PowerOf(bear); got != 5 {
		t.Fatalf("Grizzly Bears has %d power after Skyblazer's paid trigger with three opponents, want 5", got)
	}
	if got := gs.ToughnessOf(bear); got != 2 {
		t.Fatalf("Grizzly Bears has %d toughness, want 2 (+X/+0)", got)
	}
	if got := gs.PowerOf(theirs); got != 2 {
		t.Fatalf("an opponent's creature has %d power, want 2", got)
	}
}

func TestOpponentsX_EmberethSkyblazerUnpaidDoesNothing(t *testing.T) {
	gs := opponentsXGame(t)
	gs.Phase, gs.Step = "combat", "declare_attackers"
	sky := addBattlefieldWithAST(gs, 0, "Embereth Skyblazer", 3, 2, opponentsXAST(t, "Embereth Skyblazer"), "creature", "human", "knight")
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	fireAttackTriggers(gs, 0, []*Permanent{sky})
	DrainStack(gs)
	if got := gs.PowerOf(bear); got != 2 {
		t.Fatalf("Grizzly Bears has %d power though {2}{R} could not be paid, want 2", got)
	}
}
