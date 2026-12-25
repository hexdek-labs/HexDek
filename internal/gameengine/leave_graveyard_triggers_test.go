package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Whenever one or more cards leave your graveyard" (#1399) never fired:
// the exporter files it under event buckets no dispatcher reads, and cuts
// the condition so the effect text starts "your graveyard, ...". It now
// fires once for cards leaving together. Rows are verbatim prod
// ast_dataset.jsonl entries (2026-10-16 export).
const leaveGraveyardRows = `
{"name": "Desecrated Tomb", "oracle_text": "Whenever one or more creature cards leave your graveyard, create a 1/1 black Bat creature token with flying.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Desecrated Tomb", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_cards_leave_gy", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["bat"], "color": ["B"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more creature cards leave your graveyard, create a 1/1 black bat creature token with flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Fuming Effigy", "oracle_text": "Whenever one or more cards leave your graveyard, this creature deals 1 damage to each opponent.", "type_line": "Creature — Spirit", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Fuming Effigy", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "one_or_more_typed_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["your graveyard, this creature deals 1 damage to each opponent"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more cards leave your graveyard, this creature deals 1 damage to each opponent"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kheru Goldkeeper", "oracle_text": "Flying\nWhenever one or more cards leave your graveyard during your turn, create a Treasure token. (It's an artifact with \"{T}, Sacrifice this token: Add one mana of any color.\")\nRenew — {2}{B}{G}{U}, Exile this card from your graveyard: Put two +1/+1 counters and a flying counter on target creature. Activate only as a sorcery.", "type_line": "Creature — Dragon", "mana_cost": "{1}{B}{G}{U}", "cmc": 4.0, "colors": ["B", "G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Kheru Goldkeeper", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "one_or_more_typed_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["your graveyard during your turn, create a treasure token"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more cards leave your graveyard during your turn, create a treasure token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": true, "return_self_to_hand": false, "remove_counters": null, "extra": ["renew - {2}{b}{g}{u}"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["put two +1/+1 counters and a flying counter on target creature"], "layer": null}, "timing_restriction": "sorcery", "raw": "renew - {2}{b}{g}{u}, exile this card from your graveyard: put two +1/+1 counters and a flying counter on target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func leaveGYAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(leaveGraveyardRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func leaveGYGame(t *testing.T) *GameState {
	t.Helper()
	gs := newFixtureGame(t)
	gs.Turn, gs.Active = 3, 0
	return gs
}

func leaveGYCards(gs *GameState, types ...[]string) []*Card {
	var out []*Card
	for _, ty := range types {
		c := &Card{Name: "GY " + strings.Join(ty, " "), Owner: 0, Types: ty}
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, c)
		out = append(out, c)
	}
	return out
}

func settle(gs *GameState) {
	PriorityRound(gs)
	DrainStack(gs)
}

// Two cards exiled from the graveyard together: Fuming Effigy deals 1
// damage to each opponent once. A later, separate exile triggers again.
func TestLeaveGraveyard_FiresOncePerGroup(t *testing.T) {
	gs := leaveGYGame(t)
	addBattlefieldWithAST(gs, 0, "Fuming Effigy", 4, 3, leaveGYAST(t, "Fuming Effigy"), "creature", "spirit")
	life := gs.Seats[1].Life
	cards := leaveGYCards(gs, []string{"creature"}, []string{"instant"}, []string{"land"})
	MoveCard(gs, cards[0], 0, "graveyard", "exile", "test")
	MoveCard(gs, cards[1], 0, "graveyard", "exile", "test")
	settle(gs)
	if got := life - gs.Seats[1].Life; got != 1 {
		t.Fatalf("two cards left together: opponent lost %d, want 1", got)
	}
	MoveCard(gs, cards[2], 0, "graveyard", "hand", "test")
	settle(gs)
	if got := life - gs.Seats[1].Life; got != 2 {
		t.Fatalf("a later card left: opponent lost %d in total, want 2", got)
	}
}

// Only your graveyard; a card moving within the graveyard isn't leaving.
func TestLeaveGraveyard_OnlyYourGraveyard(t *testing.T) {
	gs := leaveGYGame(t)
	addBattlefieldWithAST(gs, 0, "Fuming Effigy", 4, 3, leaveGYAST(t, "Fuming Effigy"), "creature", "spirit")
	life := gs.Seats[1].Life
	opp := &Card{Name: "Opp GY", Owner: 1, Types: []string{"creature"}}
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, opp)
	MoveCard(gs, opp, 1, "graveyard", "exile", "test")
	settle(gs)
	if gs.Seats[1].Life != life {
		t.Fatal("a card leaving an opponent's graveyard triggered")
	}
}

// "during your turn" and "creature cards" restrictions.
func TestLeaveGraveyard_Restrictions(t *testing.T) {
	gs := leaveGYGame(t)
	gs.Active = 1
	addBattlefieldWithAST(gs, 0, "Kheru Goldkeeper", 3, 3, leaveGYAST(t, "Kheru Goldkeeper"), "creature")
	tomb := addBattlefieldWithAST(gs, 0, "Desecrated Tomb", 0, 0, leaveGYAST(t, "Desecrated Tomb"), "artifact")
	_ = tomb
	before := len(gs.Seats[0].Battlefield)
	cards := leaveGYCards(gs, []string{"instant"}, []string{"creature"})
	MoveCard(gs, cards[0], 0, "graveyard", "exile", "test")
	settle(gs)
	if got := len(gs.Seats[0].Battlefield) - before; got != 0 {
		t.Fatalf("an instant left on an opponent's turn: %d tokens, want 0", got)
	}
	MoveCard(gs, cards[1], 0, "graveyard", "exile", "test")
	settle(gs)
	if got := len(gs.Seats[0].Battlefield) - before; got != 1 {
		t.Fatalf("a creature card left on an opponent's turn: %d tokens, want 1 (Desecrated Tomb's Bat)", got)
	}
}
