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
	// recipients is nil when the source itself gains the abilities, else
	// the group of permanents that do ("creatures you control with +1/+1
	// counters on them have ...": Agatha's Soul Cauldron).
	recipients *gameast.Filter
	// granted holds the abilities a group grant gives (zone "granted",
	// granted_group_activated.go); hasTriggered when one of them is a
	// triggered ability.
	granted      []gameast.Ability
	hasTriggered bool
}

// groupSource is a permanent on the battlefield whose borrow part grants
// abilities to a group.
type groupSource struct {
	src  *Permanent
	part borrowPart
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
		if part, isGrant := groupGrantPart(st); isGrant {
			parts = append(parts, part)
			continue
		}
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
		part := borrowPart{zone: zone, filter: f, except: except}
		if len(st.Modification.Args) > 3 {
			switch v := st.Modification.Args[3].(type) {
			case gameast.Filter:
				part.recipients = &v
			case *gameast.Filter:
				part.recipients = v
			}
		}
		parts = append(parts, part)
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
	groups := groupBorrowSources(gs)
	for _, p := range gs.Seats[seatIdx].Battlefield {
		refreshBorrowedWith(gs, p, groups)
	}
}

func refreshBorrowedActivated(gs *GameState, p *Permanent) {
	refreshBorrowedWith(gs, p, groupBorrowSources(gs))
}

// groupBorrowSources lists the battlefield's group borrow parts. One memo
// lookup per permanent.
func groupBorrowSources(gs *GameState) []groupSource {
	var out []groupSource
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, q := range s.Battlefield {
			if q == nil || q.PhasedOut {
				continue
			}
			for _, part := range borrowParts(printedAST(q)) {
				if part.recipients != nil && !gs.HasLostAllAbilities(q) {
					out = append(out, groupSource{src: q, part: part})
				}
			}
		}
	}
	return out
}

func refreshBorrowedWith(gs *GameState, p *Permanent, groups []groupSource) {
	base := printedAST(p)
	if base == nil {
		return
	}
	parts := borrowParts(base)
	hasSelf := false
	for _, part := range parts {
		if part.recipients == nil {
			hasSelf = true
		}
	}
	if !hasSelf && len(groups) == 0 && len(p.TempAbilities) == 0 && len(p.KeptAbilities) == 0 {
		if p.Card.AST != base {
			p.Card.AST = base
		}
		return
	}
	var borrowed []gameast.Ability
	if !p.PhasedOut && (hasSelf || len(groups) > 0) && !gs.HasLostAllAbilities(p) {
		for _, part := range parts {
			if part.recipients == nil {
				borrowed = appendBorrowedFrom(gs, p, part, borrowed)
			}
		}
		for _, g := range groups {
			if borrowRecipientMatches(gs, g.src, p, *g.part.recipients) {
				borrowed = appendBorrowedFrom(gs, g.src, g.part, borrowed)
			}
		}
	}
	// Abilities an effect gave it until end of turn (granted_abilities_eot.go).
	borrowed = append(borrowed, p.KeptAbilities...)
	borrowed = append(borrowed, p.TempAbilities...)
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
	if p != nil {
		p.TempAbilities = nil
		p.KeptAbilities = nil
	}
	if p != nil && p.Card != nil && p.Card.AST != nil && p.Card.AST.BorrowBase != nil {
		p.Card.AST = p.Card.AST.BorrowBase
	}
	dropGrantShell(p)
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
	case grantedAbilitiesZone:
		out = append(out, part.granted...)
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
	case "exile_marked":
		// Cards its controller owns in exile carrying a marker (Mairsil's
		// cage counters).
		if p.Controller >= 0 && p.Controller < len(gs.Seats) && gs.Seats[p.Controller] != nil {
			for _, c := range gs.Seats[p.Controller].Exile {
				if c != nil && c.Owner == p.Controller && borrowCardMatches(c, "exile", f) {
					out = appendDonorActivatedLimited(c.AST, part.except, filterHasExtra(f, "once_per_turn"), out)
				}
			}
		}
	case "library_top":
		// The top card of its controller's library (Skill Borrower).
		if p.Controller >= 0 && p.Controller < len(gs.Seats) && gs.Seats[p.Controller] != nil {
			if lib := gs.Seats[p.Controller].Library; len(lib) > 0 && lib[0] != nil && borrowCardMatches(lib[0], "library", f) {
				out = appendDonorActivated(lib[0].AST, part.except, out)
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
	for _, x := range f.Extra {
		if alts, ok := strings.CutPrefix(x, "types:"); ok {
			hit := false
			for _, t := range strings.Split(alts, "|") {
				if CardHasTypeExact(cardForZoneCharacteristics(c, zone), t) {
					hit = true
				}
			}
			if !hit {
				return false
			}
		}
		if m, ok := strings.CutPrefix(x, "marker:"); ok && !cardHasType(c, m) {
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
	return appendDonorActivatedLimited(donor, except, false, out)
}

// appendDonorActivatedLimited is appendDonorActivated whose copies are
// limited to once each turn when oncePerTurn (Mairsil: "You may activate
// each of those abilities only once each turn", CR §602.5c: the limit
// applies to each ability as acquired from that object).
func appendDonorActivatedLimited(donor *gameast.CardAST, except string, oncePerTurn bool, out []gameast.Ability) []gameast.Ability {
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
		cp := borrowedCopy(donor, i, a)
		if oncePerTurn {
			cp = borrowedOncePerTurn(cp)
		}
		out = append(out, cp)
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

// borrowRecipientMatches reports whether p is in the group src's static
// grants to: a permanent of the given type (or subtype) src's controller
// controls, optionally with a counter on it.
func borrowRecipientMatches(gs *GameState, src, p *Permanent, f gameast.Filter) bool {
	if filterHasExtra(f, attachedToSourceExtra) {
		return src.AttachedTo != nil && p == src.AttachedTo
	}
	if filterHasExtra(f, commanderOwnedExtra) &&
		(p.Card == nil || p.Card.Owner != src.Controller || !IsCommanderCard(gs, src.Controller, p.Card)) {
		return false
	}
	if f.YouControl && p.Controller != src.Controller {
		return false
	}
	if p == src && filterHasExtra(f, "another") {
		return false
	}
	if filterHasExtra(f, "token") && !p.IsToken() {
		return false
	}
	if f.Base != "" && f.Base != "permanent" && !gs.HasTypeOf(p, f.Base) {
		return false
	}
	// A noncreature subtype (Food) may not be partitioned into the
	// layered subtypes; the printed type list still names it.
	for _, sub := range f.CreatureTypes {
		if !gs.HasSubtypeOf(p, sub) && !cardHasSubtype(p.Card, sub) {
			return false
		}
	}
	for _, x := range f.Extra {
		if k, ok := strings.CutPrefix(x, "counter:"); ok && p.Counters[k] <= 0 {
			return false
		}
	}
	return true
}

// borrowedOncePerTurnMemo: borrowed copy -> the same copy limited to once
// each turn. Bounded by the corpus.
var borrowedOncePerTurnMemo sync.Map

func borrowedOncePerTurn(a *gameast.Activated) *gameast.Activated {
	if v, ok := borrowedOncePerTurnMemo.Load(a); ok {
		return v.(*gameast.Activated)
	}
	c := *a
	c.TimingRestriction = "once_per_turn"
	v, _ := borrowedOncePerTurnMemo.LoadOrStore(a, &c)
	return v.(*gameast.Activated)
}
