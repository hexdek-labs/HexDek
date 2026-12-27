package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r19 g1801 (9 activations) and r20: Giltspire Avenger ("{T}: Destroy
// target creature that dealt damage to you this turn") destroyed creatures
// that had dealt it no damage, in its controller's upkeep, and once itself.
// The export kept only "target creature". Verbatim prod rows, 4 seats,
// the Avenger's controller on seat 1.
func TestDealtDamageToYouThisTurn(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(dealtDamageToYouRows))
	if err != nil {
		t.Fatal(err)
	}
	type board struct {
		gs                     *GameState
		src, hitter, bystander *Permanent
		hitOther               *Permanent
	}
	setup := func(name string) board {
		gs := NewGameState(4, rand.New(rand.NewSource(19)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 30, "main", "postcombat_main"
		mk := func(seat int, n string, pow int, types ...string) *Permanent {
			c := &Card{Name: n, Owner: seat, Types: types, BasePower: pow, BaseToughness: pow}
			if ast, ok := corpus.Get(n); ok {
				c.AST = ast
			}
			p := &Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(),
				Counters: map[string]int{}, Flags: map[string]int{}}
			gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
			return p
		}
		b := board{gs: gs}
		b.src = mk(1, name, 2, "creature")
		b.hitter = mk(0, "Lord of the Nazgûl", 2, "creature") // the weakest: a power-greedy pick avoids it
		b.bystander = mk(2, "Coram, the Undertaker", 6, "creature")
		b.hitOther = mk(3, "Talrand", 5, "creature")
		applyCombatDamageToPlayer(gs, b.hitter, 3, 1)   // hit the Avenger's controller
		applyCombatDamageToPlayer(gs, b.hitOther, 3, 2) // hit someone else
		return b
	}
	alive := func(gs *GameState, p *Permanent) bool { return permanentOnBattlefield(gs, p) }
	effectOf := func(name string) gameast.Effect {
		ast, _ := corpus.Get(name)
		for _, ab := range ast.Abilities {
			switch a := ab.(type) {
			case *gameast.Activated:
				return a.Effect
			}
		}
		return typedSpellBodyEffect(&Card{Name: name, AST: ast, Types: []string{"instant"}})
	}
	for _, name := range []string{"Giltspire Avenger", "Spear of Heliod", "Retaliate", "Reciprocate"} {
		b := setup(name)
		ResolveEffect(b.gs, b.src, effectOf(name))
		if alive(b.gs, b.hitter) {
			t.Errorf("%s: the creature that dealt damage to its controller survived", name)
		}
		if !alive(b.gs, b.bystander) || !alive(b.gs, b.hitOther) || !alive(b.gs, b.src) {
			t.Errorf("%s removed a creature that had not damaged its controller (bystander %v, hit-another %v, itself %v)",
				name, alive(b.gs, b.bystander), alive(b.gs, b.hitOther), alive(b.gs, b.src))
		}
	}

	// A new turn ends "this turn": nothing qualifies, and Reciprocate can't
	// be cast.
	b := setup("Giltspire Avenger")
	b.gs.Turn++
	ResetTurnTallies(b.gs, 1)
	ResolveEffect(b.gs, b.src, effectOf("Giltspire Avenger"))
	if !alive(b.gs, b.hitter) || !alive(b.gs, b.bystander) {
		t.Errorf("Giltspire Avenger destroyed a creature that dealt damage on an earlier turn")
	}
	ast, _ := corpus.Get("Reciprocate")
	spell := &Card{Name: "Reciprocate", AST: ast, Owner: 1, Types: []string{"instant"}}
	if requiredCastTargetsExist(b.gs, 1, spell, typedSpellBodyEffect(spell)) {
		t.Errorf("Reciprocate castable with no creature that dealt damage to its caster this turn")
	}
}

const dealtDamageToYouRows = `{"name": "Retaliate", "oracle_text": "Destroy all creatures that dealt damage to you this turn.", "type_line": "Instant", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Retaliate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy all creatures that dealt damage to you this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Giltspire Avenger", "oracle_text": "Exalted (Whenever a creature you control attacks alone, that creature gets +1/+1 until end of turn.)\n{T}: Destroy target creature that dealt damage to you this turn.", "type_line": "Creature — Human Soldier", "mana_cost": "{G}{W}{U}", "cmc": 3.0, "colors": ["G", "U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Giltspire Avenger", "abilities": [{"__ast_type__": "Keyword", "name": "exalted", "args": [], "raw": "exalted"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{t}: destroy target creature that dealt damage to you this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Reciprocate", "oracle_text": "Exile target creature that dealt damage to you this turn.", "type_line": "Instant", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Reciprocate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile target creature that dealt damage to you this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Spear of Heliod", "oracle_text": "Creatures you control get +1/+1.\n{1}{W}{W}, {T}: Destroy target creature that dealt damage to you this turn.", "type_line": "Legendary Enchantment Artifact", "mana_cost": "{1}{W}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Spear of Heliod", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1], "layer": null}, "raw": "creatures you control get +1/+1"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}{w}{w}, {t}: destroy target creature that dealt damage to you this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
