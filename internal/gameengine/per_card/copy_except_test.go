package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// A copy's "except" riders (CR 707.9b): Helm of the Host's token "isn't
// legendary"; Spark Double enters with an extra +1/+1 counter and isn't
// legendary. Without them the copy kept the legend's supertype and the
// legend rule killed one of the two. Rows are verbatim; four seats.
const copyExceptRows = `{"name": "Krenko, Mob Boss", "oracle_text": "{T}: Create X 1/1 red Goblin creature tokens, where X is the number of Goblins you control.", "type_line": "Legendary Creature — Goblin Warrior", "mana_cost": "{2}{R}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Krenko, Mob Boss", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": "x", "pt": [1, 1], "types": ["goblin"], "color": ["R"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{t}: create x 1/1 red goblin creature tokens, where x is the number of goblins you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Helm of the Host", "oracle_text": "At the beginning of combat on your turn, create a token that's a copy of equipped creature, except the token isn't legendary. That token gains haste.\nEquip {5}", "type_line": "Legendary Artifact — Equipment", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Helm of the Host", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "combat_start_yours", "controller": null, "condition": null}, "effect": {"__ast_type__": "CopyPermanent", "kind": "copy_permanent", "target": {"__ast_type__": "Filter", "base": "equipped", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "as_token": true}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of combat on your turn, create a token that's a copy of equipped creature, except the token isn't legendary"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that token gains haste"], "layer": null}], "layer": null}, "raw": "that token gains haste"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{5}"], "raw": "equip {5}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Spark Double", "oracle_text": "You may have this creature enter as a copy of a creature or planeswalker you control, except it enters with an additional +1/+1 counter on it if it's a creature, it enters with an additional loyalty counter on it if it's a planeswalker, and it isn't legendary.", "type_line": "Creature — Illusion", "mana_cost": "{3}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Spark Double", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_may_copy", "args": ["a creature or planeswalker you control"], "layer": null}, "raw": "you may have this creature enter as a copy of a creature or planeswalker you control, except it enters with an additional +1/+1 counter on it if it's a creature, it enters with an additional loyalty counter on it if it's a planeswalker, and it isn't legendary"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Miirym, Sentinel Wyrm", "oracle_text": "Flying, ward {2}\nWhenever another nontoken Dragon you control enters, create a token that's a copy of it, except the token isn't legendary.", "type_line": "Legendary Creature — Dragon Spirit", "mana_cost": "{3}{G}{U}{R}", "cmc": 6.0, "colors": ["G", "R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Miirym, Sentinel Wyrm", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "ward", "args": ["{2}"], "raw": "ward {2}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_typed_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CopyPermanent", "kind": "copy_permanent", "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "as_token": true}, "intervening_if": null, "raw": "whenever another nontoken dragon you control enters, create a token that's a copy of it, except the token isn't legendary"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}
{"name": "Visage Bandit", "oracle_text": "You may have this creature enter as a copy of a creature you control, except it's a Shapeshifter Rogue in addition to its other types.\nPlot {2}{U} (You may pay {2}{U} and exile this card from your hand. Cast it as a sorcery on a later turn without paying its mana cost. Plot only as a sorcery.)", "type_line": "Creature — Shapeshifter Rogue", "mana_cost": "{3}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Visage Bandit", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_may_copy", "args": ["a creature you control"], "layer": null}, "raw": "you may have this creature enter as a copy of a creature you control, except it's a shapeshifter rogue in addition to its other types"}, {"__ast_type__": "Keyword", "name": "plot", "args": ["{2}{u}"], "raw": "plot {2}{u}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func copyExceptGame(t *testing.T) (*gameengine.GameState, func(string, int, ...string) *gameengine.Card, func(int, *gameengine.Card) *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(copyExceptRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(707)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 3, 8, "main", "precombat_main"
	card := func(n string, owner int, types ...string) *gameengine.Card {
		ast, ok := corpus.Get(n)
		if !ok {
			t.Fatalf("fixture missing %q", n)
		}
		return &gameengine.Card{Name: n, AST: ast, Owner: owner, Types: types}
	}
	perm := func(seat int, c *gameengine.Card) *gameengine.Permanent {
		p := &gameengine.Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
		return p
	}
	return gs, card, perm
}

func named(gs *gameengine.GameState, seat int, name string) []*gameengine.Permanent {
	var out []*gameengine.Permanent
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card != nil && p.Card.DisplayName() == name {
			out = append(out, p)
		}
	}
	return out
}

func krenko(card func(string, int, ...string) *gameengine.Card) *gameengine.Card {
	k := card("Krenko, Mob Boss", 3, "legendary", "creature", "goblin", "warrior")
	k.BasePower, k.BaseToughness, k.TypeLine = 3, 3, "Legendary Creature — Goblin Warrior"
	return k
}

func TestCopyExcept_HelmTokenIsNotLegendary(t *testing.T) {
	gs, card, perm := copyExceptGame(t)
	k := perm(3, krenko(card))
	helm := perm(3, card("Helm of the Host", 3, "legendary", "artifact", "equipment"))
	helm.AttachedTo = k
	trig := helm.Card.AST.Abilities[0].(*gameast.Triggered)
	gameengine.ResolveEffect(gs, helm, trig.Effect)
	gameengine.StateBasedActions(gs)
	ks := named(gs, 3, "Krenko, Mob Boss")
	if len(ks) != 2 {
		t.Fatalf("the token copy isn't legendary: both Krenkos stay, got %d", len(ks))
	}
}

func TestCopyExcept_SparkDoubleCopiesKrenko(t *testing.T) {
	gs, card, perm := copyExceptGame(t)
	perm(3, krenko(card))
	sd := card("Spark Double", 3, "creature", "illusion")
	sd.ManaCostString, sd.CMC = "{3}{U}", 4
	gs.Seats[3].Hand = append(gs.Seats[3].Hand, sd)
	gameengine.AddMana(gs, gs.Seats[3], "U", 4, "probe")
	if err := gameengine.CastSpell(gs, 3, sd, nil); err != nil {
		t.Fatalf("Spark Double: %v", err)
	}
	gameengine.DrainStack(gs)
	gameengine.StateBasedActions(gs)
	ks := named(gs, 3, "Krenko, Mob Boss")
	if len(ks) != 2 {
		t.Fatalf("Spark Double's copy isn't legendary: both Krenkos stay, got %d", len(ks))
	}
	total := 0
	for _, p := range ks {
		total += gs.PowerOf(p)
	}
	if total != 7 {
		t.Fatalf("the copy enters with an extra +1/+1 counter: total power 3+4=7, got %d", total)
	}
}

// Sibling (not on the benchmark): Visage Bandit "enter as a copy of a
// creature you control, except it's a Shapeshifter Rogue in addition to
// its other types".
func TestCopyExcept_VisageBanditAddsTypes(t *testing.T) {
	gs, card, perm := copyExceptGame(t)
	g := card("Krenko, Mob Boss", 3, "creature", "goblin", "warrior")
	g.BasePower, g.BaseToughness, g.TypeLine = 3, 3, "Creature — Goblin Warrior"
	perm(3, g)
	vb := card("Visage Bandit", 3, "creature", "shapeshifter", "rogue")
	vb.ManaCostString, vb.CMC = "{3}{U}{U}", 5
	gs.Seats[3].Hand = append(gs.Seats[3].Hand, vb)
	gameengine.AddMana(gs, gs.Seats[3], "U", 5, "probe")
	if err := gameengine.CastSpell(gs, 3, vb, nil); err != nil {
		t.Fatalf("Visage Bandit: %v", err)
	}
	gameengine.DrainStack(gs)
	ks := named(gs, 3, "Krenko, Mob Boss")
	if len(ks) != 2 {
		t.Fatalf("Visage Bandit should enter as a copy of Krenko, got %d Krenkos", len(ks))
	}
	var copyP *gameengine.Permanent
	for _, p := range ks {
		if p.OriginalCard != nil {
			copyP = p
		}
	}
	if copyP == nil || !gs.HasSubtypeOf(copyP, "shapeshifter") || !gs.HasSubtypeOf(copyP, "rogue") || !gs.HasSubtypeOf(copyP, "goblin") {
		t.Fatalf("the copy is a Goblin Warrior Shapeshifter Rogue, got %v", copyP)
	}
}
