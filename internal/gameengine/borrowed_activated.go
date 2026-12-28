package gameengine

import (
	"strings"
	"sync"

	"github.com/hexdek/hexdek/internal/gameast"
)

// borrowed_activated.go — the shared part for "<this object> has all
// activated abilities of <a set of other objects>" (astload
// borrow_activated.go compiles the phrase family into a
// borrow_activated_abilities static: Trazyn the Infinite, Necrotic Ooze,
// Thranduil, Mirran Safehouse, Robaran Mercenaries, Marvin, Experiment
// Kraj, Sharkey, Drana and Linvala, Myr Welder, Dark Impostor, Patchwork
// Crawler, ...).
//
// The ability-adding effect applies in layer 6 (CR §613.1f) for as long
// as the static functions. The engine indexes a permanent's activated
// abilities by their position in perm.Card.AST, so the part gives the
// permanent its own AST: its printed abilities followed by the borrowed
// activated abilities, with BorrowBase pointing back at the printed AST.
// Everything that offers, pays for and resolves an activated ability
// (buildActivationOptions, ActivateAbility, IsManaAbility, the stack)
// then works on a borrowed ability exactly as on a printed one. The
// borrower is the ability's source, so "this creature" and the card's
// own name in a borrowed ability mean the borrower (CR §201.5b), and a
// "Sacrifice this artifact" cost sacrifices the borrower.
//
// The set is re-read when someone is about to activate (the activation
// enumerator and ActivateAbility call RefreshBorrowedActivated), not on
// every zone change: nothing outside activation reads activated
// abilities, so the list only has to be right when it is used. The
// permanent gets its printed AST back when it leaves the battlefield
// (revertBorrowedActivated, from FireZoneChangeTriggers), and whenever
// the set is empty or the permanent has lost all abilities.

const borrowActivatedKind = "borrow_activated_abilities"

type borrowPart struct {
	zone   string
	filter gameast.Filter
	except string
}

// borrowPartsMemo: *gameast.CardAST (a printed AST) -> []borrowPart.
// Bounded by the corpus.
var borrowPartsMemo sync.Map

func borrowParts(ast *gameast.CardAST) []borrowPart {
	if ast == nil {
		return nil
	}
	if v, ok := borrowPartsMemo.Load(ast); ok {
		return v.([]borrowPart)
	}
	var parts []borrowPart
	for _, ab := range ast.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != borrowActivatedKind || len(st.Modification.Args) < 2 {
			continue
		}
		zone, _ := st.Modification.Args[0].(string)
		var f gameast.Filter
		switch v := st.Modification.Args[1].(type) {
		case gameast.Filter:
			f = v
		case *gameast.Filter:
			if v != nil {
				f = *v
			}
		}
		except := ""
		if len(st.Modification.Args) > 2 {
			except, _ = st.Modification.Args[2].(string)
		}
		parts = append(parts, borrowPart{zone: zone, filter: f, except: except})
	}
	borrowPartsMemo.Store(ast, parts)
	return parts
}

// printedAST is the permanent's own AST (without borrowed abilities).
func printedAST(p *Permanent) *gameast.CardAST {
	if p == nil || p.Card == nil || p.Card.AST == nil {
		return nil
	}
	if p.Card.AST.BorrowBase != nil {
		return p.Card.AST.BorrowBase
	}
	return p.Card.AST
}

// RefreshBorrowedActivated brings the borrowed activated abilities of
// every permanent seatIdx controls up to date. Cheap for a permanent with
// no borrow static (one memo lookup).
func RefreshBorrowedActivated(gs *GameState, seatIdx int) {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return
	}
	for _, p := range gs.Seats[seatIdx].Battlefield {
		refreshBorrowedActivated(gs, p)
	}
}

func refreshBorrowedActivated(gs *GameState, p *Permanent) {
	base := printedAST(p)
	if base == nil {
		return
	}
	parts := borrowParts(base)
	if len(parts) == 0 {
		if p.Card.AST != base {
			p.Card.AST = base
		}
		return
	}
	var borrowed []gameast.Ability
	if !p.PhasedOut && !gs.HasLostAllAbilities(p) {
		for _, part := range parts {
			borrowed = appendBorrowedFrom(gs, p, part, borrowed)
		}
	}
	cur := p.Card.AST
	if cur != base && sameAbilities(cur.Abilities[len(base.Abilities):], borrowed) {
		return
	}
	if cur == base && len(borrowed) == 0 {
		return
	}
	if len(borrowed) == 0 {
		p.Card.AST = base
		return
	}
	// A fresh AST each time the set changes: a copy effect may share the
	// old pointer with another permanent, so it is never edited in place.
	aug := *base
	aug.BorrowBase = base
	aug.Abilities = append(append(make([]gameast.Ability, 0, len(base.Abilities)+len(borrowed)), base.Abilities...), borrowed...)
	p.Card.AST = &aug
}

// revertBorrowedActivated gives a permanent leaving the battlefield its
// printed AST back: the borrowed abilities exist only while the static
// functions on the battlefield.
func revertBorrowedActivated(p *Permanent) {
	if p != nil && p.Card != nil && p.Card.AST != nil && p.Card.AST.BorrowBase != nil {
		p.Card.AST = p.Card.AST.BorrowBase
	}
}

func sameAbilities(a, b []gameast.Ability) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func appendBorrowedFrom(gs *GameState, p *Permanent, part borrowPart, out []gameast.Ability) []gameast.Ability {
	f := part.filter
	switch part.zone {
	case "graveyard":
		for i, s := range gs.Seats {
			if s == nil || (f.YouControl && i != p.Controller) {
				continue
			}
			for _, c := range s.Graveyard {
				if c != nil && c != p.Card && borrowCardMatches(c, "graveyard", f) {
					out = appendDonorActivated(c.AST, part.except, out)
				}
			}
		}
	case "exiled_with":
		for _, c := range CardsExiledWith(gs, p) {
			if c != nil && borrowCardMatches(c, "exile", f) {
				out = appendDonorActivated(c.AST, part.except, out)
			}
		}
	case "battlefield":
		for i, s := range gs.Seats {
			if s == nil || (f.YouControl && i != p.Controller) || (f.OpponentControls && i == p.Controller) {
				continue
			}
			for _, q := range s.Battlefield {
				if q == nil || q == p || q.Card == nil || q.PhasedOut || !borrowPermanentMatches(gs, p, q, f) {
					continue
				}
				if gs.HasLostAllAbilities(q) {
					continue
				}
				out = appendDonorActivated(printedAST(q), part.except, out)
			}
		}
	}
	return out
}

func borrowCardMatches(c *Card, zone string, f gameast.Filter) bool {
	if f.Base != "" && f.Base != "card" && !CardHasTypeExact(cardForZoneCharacteristics(c, zone), f.Base) {
		return false
	}
	for _, sub := range f.CreatureTypes {
		if !cardHasSubtype(c, sub) {
			return false
		}
	}
	return true
}

func borrowPermanentMatches(gs *GameState, p, q *Permanent, f gameast.Filter) bool {
	if f.Base != "" && f.Base != "card" && f.Base != "permanent" && !gs.HasTypeOf(q, f.Base) {
		return false
	}
	for _, sub := range f.CreatureTypes {
		if !gs.HasSubtypeOf(q, sub) {
			return false
		}
	}
	for _, x := range f.Extra {
		switch {
		case x == "legendary":
			if !gs.HasSupertypeOf(q, "legendary") {
				return false
			}
		case x == "not_same_name":
			if strings.EqualFold(q.Card.DisplayName(), p.Card.DisplayName()) {
				return false
			}
		case strings.HasPrefix(x, "counter:"):
			if q.Counters[strings.TrimPrefix(x, "counter:")] <= 0 {
				return false
			}
		}
	}
	return true
}

// borrowedCopyMemo: *gameast.Activated (a donor's printed ability) ->
// the Activated the borrower gets. Bounded by the corpus.
var borrowedCopyMemo sync.Map

// appendDonorActivated appends a donor's activated abilities. A later
// sentence of the donor's ability (a continuation static after it,
// continuation_statics.go) is folded into the borrowed copy, since only
// the ability itself is borrowed.
func appendDonorActivated(donor *gameast.CardAST, except string, out []gameast.Ability) []gameast.Ability {
	if donor == nil {
		return out
	}
	for i, ab := range donor.Abilities {
		a, ok := ab.(*gameast.Activated)
		if !ok {
			if st, isStatic := ab.(*gameast.Static); isStatic && st.Modification != nil &&
				st.Modification.ModKind == "ability_word" && len(st.Modification.Args) >= 3 {
				a, ok = st.Modification.Args[2].(*gameast.Activated)
			}
			if !ok || a == nil {
				continue
			}
		}
		if a.Effect == nil || (except == "mana" && effectProducesMana(a.Effect)) {
			continue
		}
		out = append(out, borrowedCopy(donor, i, a))
	}
	return out
}

func borrowedCopy(donor *gameast.CardAST, idx int, a *gameast.Activated) *gameast.Activated {
	if v, ok := borrowedCopyMemo.Load(a); ok {
		return v.(*gameast.Activated)
	}
	cp := a
	if conts := continuationEffects(donor, idx); len(conts) > 0 {
		c := *a
		c.Effect = &gameast.Sequence{Items: append([]gameast.Effect{a.Effect}, conts...)}
		cp = &c
	}
	v, _ := borrowedCopyMemo.LoadOrStore(a, cp)
	return v.(*gameast.Activated)
}
