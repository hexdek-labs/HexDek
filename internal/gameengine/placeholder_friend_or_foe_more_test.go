package gameengine

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/hexdek/hexdek/internal/astload"
)

// Regna's Sanction and Zndrsplt's Judgment were friend-or-foe
// <per-card:…> placeholders with no handler (they did nothing). astload
// placeholder_sentences.go rebuilds them (the caster its own friend, every
// opponent a foe) with each opponent choosing among its own creatures
// (each_opponent_choices.go). 4 seats; verbatim prod rows; deadline-bounded.

func friendOrFoeMoreCast(t *testing.T, name string, setup func(gs *GameState)) *GameState {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(friendOrFoeMoreRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(2026)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
	}
	setup(gs)
	card := &Card{Name: name, AST: ast, Owner: 0, Types: []string{"sorcery"}, CMC: 3}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "any", 6, "test")
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := CastSpell(gs, 0, card, nil); err != nil {
			t.Errorf("cast: %v", err)
			return
		}
		DrainStack(gs)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatalf("%s did not finish resolving in 10s", name)
	}
	return gs
}

func oppCreature(gs *GameState, seat int, name string, pt, mv int) *Permanent {
	p := addBattlefield(gs, seat, name, pt, pt, "creature")
	p.Owner, p.Card.Owner = seat, seat
	p.Card.CMC = mv
	return p
}

func TestFriendOrFoe_RegnasSanction(t *testing.T) {
	var mine [2]*Permanent
	var big, mid, small [4]*Permanent
	friendOrFoeMoreCast(t, "Regna's Sanction", func(gs *GameState) {
		mine[0] = addBattlefield(gs, 0, "My Bear", 2, 2, "creature")
		mine[1] = addBattlefield(gs, 0, "My Elk", 3, 3, "creature")
		for i := 1; i < 4; i++ {
			big[i] = oppCreature(gs, i, "Opponent Giant", 5, 5)
			mid[i] = oppCreature(gs, i, "Opponent Bear", 2, 2)
			small[i] = oppCreature(gs, i, "Opponent Rat", 1, 1)
		}
	})
	for _, p := range mine {
		if p.Counters["+1/+1"] != 1 {
			t.Errorf("caster's %s has %d +1/+1 counters, want 1", p.Card.Name, p.Counters["+1/+1"])
		}
		if p.Tapped {
			t.Errorf("caster's %s was tapped", p.Card.Name)
		}
	}
	for i := 1; i < 4; i++ {
		if big[i].Tapped || !mid[i].Tapped || !small[i].Tapped {
			t.Errorf("seat %d: giant tapped=%v bear tapped=%v rat tapped=%v; want exactly one untapped creature kept", i, big[i].Tapped, mid[i].Tapped, small[i].Tapped)
		}
		if big[i].Counters["+1/+1"] != 0 {
			t.Errorf("seat %d (a foe) got a +1/+1 counter", i)
		}
	}
}

func TestFriendOrFoe_ZndrspltsJudgment(t *testing.T) {
	var model *Permanent
	var big, small [4]*Permanent
	gs := friendOrFoeMoreCast(t, "Zndrsplt's Judgment", func(gs *GameState) {
		model = addBattlefield(gs, 0, "Model", 3, 3, "creature")
		model.Card.CMC = 3
		for i := 1; i < 4; i++ {
			big[i] = oppCreature(gs, i, "Opponent Giant", 5, 5)
			small[i] = oppCreature(gs, i, "Opponent Rat", 1, 1)
		}
	})
	toks := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			toks++
			if p.Card.Name != "Model" {
				t.Errorf("the caster's token copies %q, want its own Model", p.Card.Name)
			}
		}
	}
	if toks != 1 {
		t.Errorf("caster has %d token copies, want 1", toks)
	}
	if !permOnBattlefield(gs, model) {
		t.Errorf("the caster (a friend) lost its creature")
	}
	for i := 1; i < 4; i++ {
		if !permOnBattlefield(gs, big[i]) {
			t.Errorf("seat %d returned its best creature", i)
		}
		if permOnBattlefield(gs, small[i]) || !cardIn(gs.Seats[i].Hand, small[i].Card) {
			t.Errorf("seat %d did not return a creature to its hand", i)
		}
		for _, p := range gs.Seats[i].Battlefield {
			if p.IsToken() {
				t.Errorf("seat %d (a foe) got a token", i)
			}
		}
	}
}

// A caster with no creature copies nothing: the token-copy fallback used to
// take the first permanent on any battlefield (an opponent's creature here).
func TestFriendOrFoe_ZndrspltsJudgmentNoCreatureCopiesNothing(t *testing.T) {
	gs := friendOrFoeMoreCast(t, "Zndrsplt's Judgment", func(gs *GameState) {
		for i := 1; i < 4; i++ {
			oppCreature(gs, i, "Opponent Giant", 5, 5)
			oppCreature(gs, i, "Opponent Rat", 1, 1)
		}
	})
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			t.Errorf("the caster copied %q though it controls no creature", p.Card.Name)
		}
	}
}

const friendOrFoeMoreRows = `
{"name": "Zndrsplt's Judgment", "oracle_text": "For each player, choose friend or foe. Each friend creates a token that's a copy of a creature they control. Each foe returns a creature they control to its owner's hand.", "type_line": "Sorcery", "mana_cost": "{4}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Zndrsplt's Judgment", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["friend_or_foe_each_player"], "layer": null}, "raw": "<per-card:friend_or_foe_each_player>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["zndrsplts_judgment_friend_clone_creature"], "layer": null}, "raw": "<per-card:zndrsplts_judgment_friend_clone_creature>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["zndrsplts_judgment_foe_bounce_creature"], "layer": null}, "raw": "<per-card:zndrsplts_judgment_foe_bounce_creature>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Regna's Sanction", "oracle_text": "For each player, choose friend or foe. Each friend puts a +1/+1 counter on each creature they control. Each foe chooses one untapped creature they control, then taps the rest.", "type_line": "Sorcery", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Regna's Sanction", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["friend_or_foe_each_player"], "layer": null}, "raw": "<per-card:friend_or_foe_each_player>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["regnas_sanction_friend_p1p1_each_creature"], "layer": null}, "raw": "<per-card:regnas_sanction_friend_p1p1_each_creature>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["regnas_sanction_foe_tap_all_but_one"], "layer": null}, "raw": "<per-card:regnas_sanction_foe_tap_all_but_one>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
