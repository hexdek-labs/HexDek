package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "If you control six or more lands, create a token that's a copy of this
// creature instead" (Scute Swarm) and "If you control four or more
// creatures, that creature gets +4/+4 until end of turn instead" (For the
// Family) never replaced the effect before them; "search your library for
// up to two Forest cards, put them onto the battlefield, then shuffle"
// (Skyshroud Claim) did nothing. Rows are verbatim; four seats.
const insteadCountRows = `{"name": "Skyshroud Claim", "oracle_text": "Search your library for up to two Forest cards, put them onto the battlefield, then shuffle.", "type_line": "Sorcery", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Skyshroud Claim", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["search your library for up to two forest cards, put them onto the battlefield, then shuffle"], "layer": null}], "layer": null}, "raw": "search your library for up to two forest cards, put them onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Scute Swarm", "oracle_text": "Landfall — Whenever a land you control enters, create a 1/1 green Insect creature token. If you control six or more lands, create a token that's a copy of this creature instead.", "type_line": "Creature — Insect", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Scute Swarm", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["landfall", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["green", "insect"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a land you control enters, create a 1/1 green insect creature token"}], "layer": null}, "raw": "landfall - whenever a land you control enters, create a 1/1 green insect creature token"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "controls_count_threshold", "args": [6, "lands", "or_more"], "layer": null}, "create a token that's a copy of this creature instead"], "layer": null}, "raw": "if you control six or more lands, create a token that's a copy of this creature instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ranger's Path", "oracle_text": "Search your library for up to two Forest cards, put them onto the battlefield tapped, then shuffle.", "type_line": "Sorcery", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Ranger's Path", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["search your library for up to two forest cards, put them onto the battlefield tapped, then shuffle"], "layer": null}], "layer": null}, "raw": "search your library for up to two forest cards, put them onto the battlefield tapped, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}
{"name": "For the Family", "oracle_text": "Target creature gets +2/+2 until end of turn. If you control four or more creatures, that creature gets +4/+4 until end of turn instead.", "type_line": "Instant", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "For the Family", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Buff", "kind": "buff", "power": 2, "toughness": 2, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "target creature gets +2/+2 until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "controls_count_threshold", "args": [4, "creatures", "or_more"], "layer": null}, "that creature gets +4/+4 until end of turn instead"], "layer": null}, "raw": "if you control four or more creatures, that creature gets +4/+4 until end of turn instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func insteadCountGame(t *testing.T) (*GameState, func(string) *gameast.CardAST) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(insteadCountRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(611)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	return gs, func(n string) *gameast.CardAST {
		a, ok := corpus.Get(n)
		if !ok {
			t.Fatalf("fixture missing %q", n)
		}
		return a
	}
}

func castSorceryNow(gs *GameState, seat int, c *Card, targets []Target) {
	PushStackItem(gs, &StackItem{Kind: "spell", Card: c, Controller: seat, Effect: collectSpellEffect(c), Targets: targets})
	for len(gs.Stack) > 0 {
		ResolveStackTop(gs)
	}
}

func onField(gs *GameState, seat int, name string) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card != nil && p.Card.DisplayName() == name {
			n++
		}
	}
	return n
}

func TestInsteadCount_ScuteSwarm(t *testing.T) {
	for _, lands := range []int{5, 6} {
		gs, ast := insteadCountGame(t)
		scute := addBattlefieldWithAST(gs, 1, "Scute Swarm", 1, 1, ast("Scute Swarm"), "creature", "insect")
		for i := 0; i < lands; i++ {
			l := addBattlefield(gs, 1, "Forest", 0, 0, "basic", "land", "forest")
			l.Card.TypeLine = "Basic Land — Forest"
		}
		ab := ast("Scute Swarm").Abilities[0].(*gameast.Static).Modification.Args[2].(*gameast.Triggered)
		PushTriggeredAbilityNode(gs, scute, ab)
		for len(gs.Stack) > 0 {
			ResolveStackTop(gs)
		}
		swarms, insects := onField(gs, 1, "Scute Swarm"), 0
		for _, p := range gs.Seats[1].Battlefield {
			if p.Card != nil && strings.Contains(strings.ToLower(p.Card.Name), "insect") && p.Card.Name != "Scute Swarm" {
				insects++
			}
		}
		if lands == 6 && (swarms != 2 || insects != 0) {
			t.Fatalf("six lands: a copy of Scute Swarm instead of an Insect, swarms=%d insects=%d", swarms, insects)
		}
		if lands == 5 && (swarms != 1 || insects != 1) {
			t.Fatalf("five lands: an Insect, swarms=%d insects=%d", swarms, insects)
		}
	}
}

// Sibling (not on the benchmark): For the Family's spell rider.
func TestInsteadCount_ForTheFamily(t *testing.T) {
	for _, creatures := range []int{3, 4} {
		gs, ast := insteadCountGame(t)
		var bear *Permanent
		for i := 0; i < creatures; i++ {
			p := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature", "bear")
			if bear == nil {
				bear = p
			}
		}
		c := &Card{Name: "For the Family", Owner: 1, AST: ast("For the Family"), Types: []string{"instant"}}
		castSorceryNow(gs, 1, c, []Target{{Kind: TargetKindPermanent, Permanent: bear, Seat: 1}})
		want := 4
		if creatures == 4 {
			want = 6
		}
		if got := gs.PowerOf(bear); got != want {
			t.Fatalf("%d creatures: the Bears should be %d power, got %d", creatures, want, got)
		}
	}
}

func TestInsteadCount_LibrarySearchForests(t *testing.T) {
	for _, tc := range []struct {
		name   string
		tapped bool
	}{{"Skyshroud Claim", false}, {"Ranger's Path", true}} {
		gs, ast := insteadCountGame(t)
		for i := 0; i < 3; i++ {
			gs.Seats[1].Library = append(gs.Seats[1].Library, &Card{Name: "Forest", Owner: 1, Types: []string{"basic", "land", "forest"}})
		}
		gs.Seats[1].Library = append(gs.Seats[1].Library, &Card{Name: "Grizzly Bears", Owner: 1, Types: []string{"creature"}})
		c := &Card{Name: tc.name, Owner: 1, AST: ast(tc.name), Types: []string{"sorcery"}}
		castSorceryNow(gs, 1, c, nil)
		if got := onField(gs, 1, "Forest"); got != 2 {
			t.Fatalf("%s should put two Forests onto the battlefield, got %d", tc.name, got)
		}
		for _, p := range gs.Seats[1].Battlefield {
			if p.Card.Name == "Forest" && p.Tapped != tc.tapped {
				t.Fatalf("%s: Forest tapped=%v, want %v", tc.name, p.Tapped, tc.tapped)
			}
		}
	}
}
