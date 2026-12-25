package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Spell caps (#1189): Rule of Law, Eidolon of Rhetoric, Archon of Emeria,
// Arcane Laboratory, High Noon ("each player can't cast more than one spell
// each turn"), Moderation, Yawgmoth's Agenda, Colfenor's Plans ("you
// can't ..."), and Deafening Silence ("... more than one noncreature spell
// each turn"). The exporter emits cast_limit_one_per_turn for most and a
// parsed_tail for Deafening Silence; both keep the sentence in Raw, which is
// what this reads.
//
// The count is the caster's spells cast during the current game turn
// (Turn.Casts, reset for every seat at each turn start), so a player who
// cast a spell on their own turn can still cast one on each opponent's
// turn.

var spellCapRE = regexp.MustCompile(`^(each player|you) can't cast more than one (noncreature )?spells? each turn`)

type spellCap struct {
	controller  int
	everyone    bool
	noncreature bool
	source      string
}

func activeSpellCaps(gs *GameState) []spellCap {
	var caps []spellCap
	for _, s := range gs.Seats {
		if s == nil || s.Lost {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p.PhasedOut || p.Card == nil || p.Card.AST == nil {
				continue
			}
			for _, ab := range p.Card.AST.Abilities {
				st, ok := ab.(*gameast.Static)
				if !ok || st == nil || !strings.Contains(strings.ToLower(st.Raw), "cast more than one") {
					continue
				}
				m := spellCapRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(st.Raw)))
				if m == nil {
					continue
				}
				caps = append(caps, spellCap{
					controller:  p.Controller,
					everyone:    m[1] == "each player",
					noncreature: m[2] != "",
					source:      p.Card.DisplayName(),
				})
			}
		}
	}
	return caps
}

func castRecordIsCreature(c CastRecord) bool {
	for _, t := range c.Types {
		if strings.EqualFold(t, "creature") {
			return true
		}
	}
	return false
}

// SpellCapBlocksCast reports whether a spell cap on the battlefield forbids
// seatIdx from casting card now, and names the source.
func SpellCapBlocksCast(gs *GameState, seatIdx int, card *Card) (bool, string) {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return false, ""
	}
	// #1291: the card's own "cast this spell only during …" restriction is
	// enforced at the same chokepoint every cast path and the pilot's
	// candidate filters already consult.
	if !CastTimingRestrictionOK(gs, seatIdx, card) {
		return true, "cast_timing_restriction"
	}
	if blocked, src := castBanBlocks(gs, seatIdx, card); blocked {
		return true, src
	}
	caps := activeSpellCaps(gs)
	if len(caps) == 0 {
		return false, ""
	}
	casts := gs.Seats[seatIdx].Turn.Casts
	for _, c := range caps {
		if !c.everyone && c.controller != seatIdx {
			continue
		}
		if c.noncreature {
			if card != nil && cardHasType(card, "creature") {
				continue
			}
			n := 0
			for _, rec := range casts {
				if !castRecordIsCreature(rec) {
					n++
				}
			}
			if n >= 1 {
				return true, c.source
			}
			continue
		}
		if len(casts) >= 1 || gs.Seats[seatIdx].Turn.SpellsCast >= 1 {
			return true, c.source
		}
	}
	return false, ""
}

// spellCapError returns the refusal for a capped cast, logging it, or nil.
func spellCapError(gs *GameState, seatIdx int, card *Card) error {
	blocked, src := SpellCapBlocksCast(gs, seatIdx, card)
	if !blocked {
		return nil
	}
	name := ""
	if card != nil {
		name = card.DisplayName()
	}
	gs.LogEvent(Event{
		Kind:   "cast_blocked_spell_cap",
		Seat:   seatIdx,
		Source: src,
		Details: map[string]interface{}{
			"card": name,
		},
	})
	return &CastError{Reason: "spell_cap:" + src}
}
