package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "If this spell was kicked, create five of those tokens instead" (CR
// 702.33): the kicked spell made one token. The rider now swaps in the
// token body with the larger count when the spell was kicked. Rows are
// verbatim export entries; four seats.
const kickedTokensRows = `{"name": "Rite of Replication", "oracle_text": "Kicker {5} (You may pay an additional {5} as you cast this spell.)\nCreate a token that's a copy of target creature. If this spell was kicked, create five of those tokens instead.", "type_line": "Sorcery", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Rite of Replication", "abilities": [{"__ast_type__": "Keyword", "name": "kicker", "args": ["{5}"], "raw": "kicker {5}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": [], "color": [], "keywords": [], "is_copy_of": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "legendary": false, "tapped": false}], "layer": null}, "raw": "create a token that's a copy of target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_mode_check", "args": ["kicked"], "layer": null}, "create five of those tokens instead"], "layer": null}, "raw": "if this spell was kicked, create five of those tokens instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Saproling Migration", "oracle_text": "Kicker {4} (You may pay an additional {4} as you cast this spell.)\nCreate two 1/1 green Saproling creature tokens. If this spell was kicked, create four of those tokens instead.", "type_line": "Sorcery", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Saproling Migration", "abilities": [{"__ast_type__": "Keyword", "name": "kicker", "args": ["{4}"], "raw": "kicker {4}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 2, "pt": [1, 1], "types": ["green", "saproling"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "create two 1/1 green saproling creature tokens"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_mode_check", "args": ["kicked"], "layer": null}, "create four of those tokens instead"], "layer": null}, "raw": "if this spell was kicked, create four of those tokens instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func kickedTokensCast(t *testing.T, name string, kicked bool, setup func(gs *GameState) []Target) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(kickedTokensRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(33)), nil)
	gs.Active, gs.Phase, gs.Step = 2, "main", "precombat_main"
	card := &Card{Name: name, Owner: 2, AST: ast, Types: []string{"sorcery"}}
	var targets []Target
	if setup != nil {
		targets = setup(gs)
	}
	item := &StackItem{Kind: "spell", Card: card, Controller: 2, Effect: collectSpellEffect(card), Targets: targets}
	if kicked {
		StampKickResult(item, 1)
	} else {
		StampKickResult(item, 0)
	}
	PushStackItem(gs, item)
	for len(gs.Stack) > 0 {
		ResolveStackTop(gs)
	}
	return gs
}

func kickedCountNamed(gs *GameState, seat int, sub string) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card != nil && strings.Contains(strings.ToLower(p.Card.DisplayName()), sub) {
			n++
		}
	}
	return n
}

func TestKickedTokens_RiteOfReplicationFive(t *testing.T) {
	for _, kicked := range []bool{false, true} {
		var bear *Permanent
		gs := kickedTokensCast(t, "Rite of Replication", kicked, func(gs *GameState) []Target {
			bear = addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature", "bear")
			return []Target{{Kind: TargetKindPermanent, Permanent: bear, Seat: 1}}
		})
		want := 1
		if kicked {
			want = 5
		}
		if got := kickedCountNamed(gs, 2, "grizzly bears"); got != want {
			t.Fatalf("kicked=%v: want %d token copies, got %d", kicked, want, got)
		}
	}
}

// Sibling (not on the benchmark): Saproling Migration makes two, four kicked.
func TestKickedTokens_SaprolingMigration(t *testing.T) {
	for _, kicked := range []bool{false, true} {
		gs := kickedTokensCast(t, "Saproling Migration", kicked, nil)
		want := 2
		if kicked {
			want = 4
		}
		if got := kickedCountNamed(gs, 2, "saproling"); got != want {
			t.Fatalf("kicked=%v: want %d Saprolings, got %d", kicked, want, got)
		}
	}
}
