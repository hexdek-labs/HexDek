package gameengine

import (
	"math/rand"

	"github.com/hexdek/hexdek/internal/gameast"
)

// residual_text_probe.go — offline coverage probe for the corpus census
// (cmd/hexdek-census). The parser leaves clauses it could not type as
// parsed_effect_residual / untyped_effect / parsed_tail text, and
// resolveResidualByText claims some of them at resolution time by text
// match. Counting every residual node as "unresolved" would overstate the
// gap, so the census asks the same matcher the engine uses.
//
// ProbeResidualText runs resolveResidualByText once against a throwaway
// 4-seat game (each seat has a creature, a land and an artifact, plus a
// hand, a library and a graveyard) and reports whether the matcher
// claimed the text. It is never called during a game: nothing here is
// loaded or checked per game. A matcher that panics on the synthetic
// board counts as not claimed.
func ProbeResidualText(raw string) (claimed bool) {
	defer func() {
		if r := recover(); r != nil {
			claimed = false
		}
	}()
	gs, src := probeBoard()
	return resolveResidualByText(gs, src, raw)
}

func probeCard(seat int, typ string) *Card {
	return &Card{Name: "Probe " + typ, Owner: seat, Types: []string{typ}, BasePower: 2, BaseToughness: 2}
}

// ProbeStaticText reports whether a permanent's fallback (parsed_tail)
// static with this text makes the engine register a continuous effect:
// the census asks it the way it asks ProbeResidualText of effect clauses.
// A throwaway 4-seat game, a creature carrying only that static; never
// called during a game.
func ProbeStaticText(raw string) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			ok = false
		}
	}()
	gs := NewGameState(4, rand.New(rand.NewSource(1)), nil)
	card := probeCard(0, "creature")
	card.AST = &gameast.CardAST{Name: card.Name, Abilities: []gameast.Ability{&gameast.Static{
		Modification: &gameast.Modification{ModKind: "parsed_tail", Args: []interface{}{raw}},
		Raw:          raw,
	}}}
	src := &Permanent{Card: card, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	before := len(gs.ContinuousEffects)
	RegisterContinuousEffectsForPermanent(gs, src)
	return len(gs.ContinuousEffects) > before
}

// probeBoard is the throwaway 4-seat board the census probes resolve on:
// each seat has a creature, a Forest and an artifact, five cards in hand,
// library and graveyard, and a resolving trigger that recorded seat 1 and
// amount 2 as its event.
func probeBoard() (*GameState, *Permanent) {
	gs := NewGameState(4, rand.New(rand.NewSource(1)), nil)
	gs.Phase, gs.Step = "precombat_main", "main"
	var src *Permanent
	for seat := 0; seat < 4; seat++ {
		s := gs.Seats[seat]
		s.Life = 40
		for i := 0; i < 5; i++ {
			s.Library = append(s.Library, probeCard(seat, "creature"))
			s.Hand = append(s.Hand, probeCard(seat, "creature"))
			s.Graveyard = append(s.Graveyard, probeCard(seat, "creature"))
		}
		for _, typ := range []string{"creature", "land", "artifact"} {
			c := probeCard(seat, typ)
			if typ == "land" {
				c.Types = append(c.Types, "forest") // a basic land type, as most lands have
			}
			p := &Permanent{
				Card:       c,
				Controller: seat,
				Owner:      seat,
				Timestamp:  gs.NextTimestamp(),
				Counters:   map[string]int{},
				Flags:      map[string]int{},
			}
			s.Battlefield = append(s.Battlefield, p)
			if seat == 0 && src == nil {
				src = p
			}
		}
	}
	// As a triggered ability that recorded its event's player (seat 1) and
	// amount (2) resolving: "that player" and "that many" have a referent,
	// as they do when such a sentence resolves in a game.
	// It announced the targets a targeted sentence usually names (an
	// opponent's creature, a creature card in a graveyard, a player) and
	// X = 2.
	item := &StackItem{Controller: 0, Source: src, Card: src.Card, HasEventCtx: true, EventSeat: 1, EventAmount: 2,
		Targets: []Target{
			{Kind: TargetKindPermanent, Permanent: gs.Seats[1].Battlefield[0], Seat: 1},
			{Kind: TargetKindCard, Card: gs.Seats[0].Graveyard[0], Seat: 0, Zone: "graveyard"},
			{Kind: TargetKindSeat, Seat: 1},
		}}
	gs.resolvingItems = append(gs.resolvingItems, item)
	gs.announcedTargets = item.Targets
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags["x"] = 2
	return gs, src
}
