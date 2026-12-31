package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Goblin Welder resolves from its text (its per-card handler is gone): "If
// both targets are still legal as this ability resolves, that player
// simultaneously sacrifices the artifact and returns the artifact card to
// the battlefield." Run with the per-card registry loaded. 4 seats.
const welderRows = `
{"name": "Goblin Welder", "oracle_text": "{T}: Choose target artifact a player controls and target artifact card in that player's graveyard. If both targets are still legal as this ability resolves, that player simultaneously sacrifices the artifact and returns the artifact card to the battlefield.", "type_line": "Creature — Goblin Artificer", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Goblin Welder", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["choose target artifact a player controls and target artifact card in that player's graveyard"], "layer": null}, "timing_restriction": null, "raw": "{t}: choose target artifact a player controls and target artifact card in that player's graveyard"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["both targets are still legal as this ability resolves", "that player simultaneously sacrifices the artifact and returns the artifact card to the battlefield"], "layer": null}, "raw": "if both targets are still legal as this ability resolves, that player simultaneously sacrifices the artifact and returns the artifact card to the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func welderSetup(t *testing.T) (*gameengine.GameState, *gameengine.Permanent, *gameengine.Permanent, *gameengine.Card) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(welderRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := newGame(t, 4)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	welder := addPerm(gs, 0, "Goblin Welder", "creature")
	welder.Card.AST, _ = c.Get("Goblin Welder")
	ring := addPerm(gs, 1, "Sol Ring", "artifact")
	wurm := &gameengine.Card{Name: "Wurmcoil Engine", Owner: 1, Types: []string{"artifact", "creature"}, BasePower: 6, BaseToughness: 6}
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, wurm)
	return gs, welder, ring, wurm
}

func welderTargets(ring *gameengine.Permanent, wurm *gameengine.Card) []gameengine.Target {
	return []gameengine.Target{
		{Kind: gameengine.TargetKindPermanent, Permanent: ring, Seat: 1},
		{Kind: gameengine.TargetKindCard, Card: wurm, Seat: 1, Zone: "graveyard"},
	}
}

func TestGoblinWelderFromText_Swap(t *testing.T) {
	gs, welder, ring, wurm := welderSetup(t)
	if err := gameengine.ActivateAbility(gs, 0, welder, 0, welderTargets(ring, wurm)); err != nil {
		t.Fatalf("activate: %v", err)
	}
	gameengine.DrainStack(gs)
	onBF := false
	for _, p := range gs.Seats[1].Battlefield {
		if p.Card == wurm {
			onBF = true
		}
		if p == ring {
			t.Fatal("Sol Ring is sacrificed")
		}
	}
	if !onBF {
		t.Fatal("Wurmcoil Engine returns under seat 1's control")
	}
}

func TestGoblinWelderFromText_TargetGone(t *testing.T) {
	gs, welder, ring, wurm := welderSetup(t)
	ab := welder.Card.AST.Abilities[0].(*gameast.Activated)
	gameengine.PushStackItem(gs, &gameengine.StackItem{Kind: "activated", Controller: 0, Source: welder, Card: welder.Card,
		AbilityIdx: 0, Effect: ab.Effect, Targets: welderTargets(ring, wurm)})
	gs.Seats[1].Graveyard = nil // the card left the graveyard in response
	gameengine.ResolveStackTop(gs)
	stays := false
	for _, p := range gs.Seats[1].Battlefield {
		if p == ring {
			stays = true
		}
	}
	if !stays {
		t.Fatal("with one target gone nothing happens: Sol Ring stays")
	}
}

// The AI activates with no targets announced: the Welder swaps its own
// controller's cheapest artifact for its best artifact card.
func TestGoblinWelderFromText_NoTargetsAnnounced(t *testing.T) {
	gs, welder, _, _ := welderSetup(t)
	stone := addPerm(gs, 0, "Mind Stone", "artifact")
	stone.Card.CMC = 2
	sphere := &gameengine.Card{Name: "Myr Battlesphere", Owner: 0, Types: []string{"artifact", "creature"}, BasePower: 4, BaseToughness: 7, CMC: 7}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, sphere)
	if err := gameengine.ActivateAbility(gs, 0, welder, 0, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	gameengine.DrainStack(gs)
	back := false
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == sphere {
			back = true
		}
		if p == stone {
			t.Fatal("Mind Stone is sacrificed")
		}
	}
	if !back {
		t.Fatal("Myr Battlesphere returns")
	}
}
