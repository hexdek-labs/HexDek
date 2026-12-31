package gameengine

import (
	"regexp"
	"strings"
	"sync"

	"github.com/hexdek/hexdek/internal/gameast"
)

// granted_mana.go — #1297, the mana slice: "{T}: Add ..." abilities that a
// permanent GRANTS to others.
//
// "Creatures you control have '{T}: Add one mana of any color.'" (Cryptolith
// Rite, Enduring Vitality), "Enchanted land has '{T}: Add two mana of any one
// color.'" (Gift of Paradise), "Equipped creature has ..." (Paradise
// Mantle), "Lands you control have ..." (Chromatic Lantern), "Elves you
// control have '{T}: Add {B}.'" (Tyvar Kell), "Each creature you control with
// a counter on it has '{T}: Add {G}.'" (Rishkar). The export cuts these lines
// at the ':' inside the quote, so each is an Activated node of the GRANTING
// card whose Cost.Extra is `<subject> has "{t}` and whose effect is the
// quoted add_mana. Since #1256 such a node is never activatable, and no
// subject ever got the ability: the mana did not exist.
//
// This reads those nodes as grants. A grant applies to permanent P when its
// subject matches P (CR 613.1f: an ability-adding effect gives P the
// ability; P then activates it, and {T} taps P). Only plain grants are
// read: the quoted cost is exactly {T}, the node has no other cost, and the
// effect is an add_mana with no spend restriction. Conditional subjects
// ("as long as ...") and restricted mana (add_mana_effect) are left alone.

type manaGrant struct {
	granter *Permanent
	effect  *gameast.AddMana
	// subject
	attached    bool   // "enchanted <x>" / "equipped creature": the granter's host
	hostType    string // for attached: "land", "creature", "permanent"
	youControl  bool
	pred        func(*Permanent) bool // group subject; nil for attached
	withCounter string                // "" | "any" | "+1/+1"
}

type manaGrantSpec struct {
	ok          bool
	attached    bool
	hostType    string
	youControl  bool
	phrase      string // noun phrase for the group predicate
	withCounter string
}

var manaGrantSpecs sync.Map // *gameast.Activated -> manaGrantSpec

// manaGrantCards caches, per card AST, whether it has any plain mana grant,
// so the common case (no grant on the battlefield) is one lookup per
// permanent. ASTs are shared and immutable across games.
var manaGrantCards sync.Map // *gameast.CardAST -> bool

func astHasManaGrant(ast *gameast.CardAST) bool {
	if v, ok := manaGrantCards.Load(ast); ok {
		return v.(bool)
	}
	has := false
	for _, ab := range ast.Abilities {
		if act, ok := ab.(*gameast.Activated); ok && len(act.Cost.Extra) == 1 &&
			strings.Contains(act.Cost.Extra[0], `"`) && parseManaGrant(act).ok {
			has = true
			break
		}
	}
	manaGrantCards.Store(ast, has)
	return has
}

var (
	manaGrantExtraRE   = regexp.MustCompile(`^(.+?) (?:has|have)(?: [a-z{}0-9 ,+/]+? and)? "\{t\}$`)
	manaGrantGetsRE    = regexp.MustCompile(` gets [+-]\d+/[+-]\d+ and$`)
	manaGrantCounterRE = regexp.MustCompile(` with an? (\+1/\+1 )?counter on it$`)
)

func parseManaGrant(act *gameast.Activated) manaGrantSpec {
	if v, ok := manaGrantSpecs.Load(act); ok {
		return v.(manaGrantSpec)
	}
	spec := parseManaGrantUncached(act)
	manaGrantSpecs.Store(act, spec)
	return spec
}

func parseManaGrantUncached(act *gameast.Activated) manaGrantSpec {
	var none manaGrantSpec
	if act == nil || len(act.Cost.Extra) != 1 {
		return none
	}
	c := act.Cost
	if c.Tap || c.Untap || (c.Mana != nil && len(c.Mana.Symbols) > 0) || c.Sacrifice != nil || c.Discard != nil ||
		c.PayLife != nil || c.ExileSelf || c.ReturnSelfToHand || c.RemoveCountersN != nil || c.RemoveCountersKnd != "" {
		return none
	}
	if _, ok := act.Effect.(*gameast.AddMana); !ok {
		return none
	}
	m := manaGrantExtraRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(c.Extra[0])))
	if m == nil {
		return none
	}
	subj := manaGrantGetsRE.ReplaceAllString(strings.TrimSpace(m[1]), "")
	if strings.HasPrefix(subj, "as long as") || strings.Contains(subj, "loses") || strings.Contains(subj, " is ") {
		return none
	}
	spec := manaGrantSpec{ok: true}
	switch subj {
	case "enchanted land":
		spec.attached, spec.hostType = true, "land"
		return spec
	case "enchanted creature", "equipped creature":
		spec.attached, spec.hostType = true, "creature"
		return spec
	case "enchanted permanent":
		spec.attached, spec.hostType = true, "permanent"
		return spec
	}
	if cm := manaGrantCounterRE.FindStringSubmatch(subj); cm != nil {
		spec.withCounter = "any"
		if cm[1] != "" {
			spec.withCounter = "+1/+1"
		}
		subj = strings.TrimSuffix(subj, cm[0])
	}
	if strings.HasSuffix(subj, " you control") {
		spec.youControl = true
		subj = strings.TrimSuffix(subj, " you control")
	} else if !strings.HasPrefix(subj, "all ") {
		return none // "they have", "it has", "she gains": a referent we don't carry
	}
	subj = strings.TrimPrefix(strings.TrimPrefix(subj, "all "), "each ")
	subj = strings.ReplaceAll(subj, "sliver creatures", "slivers")
	if subj == "" {
		return none
	}
	spec.phrase = subj
	return spec
}

// manaGrants collects every plain mana grant on the battlefield.
func manaGrants(gs *GameState) []manaGrant {
	if gs == nil {
		return nil
	}
	var out []manaGrant
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, g := range s.Battlefield {
			if g == nil || g.Card == nil || g.Card.AST == nil || g.PhasedOut || !astHasManaGrant(g.Card.AST) {
				continue
			}
			bandLo, bandHi, inBand := 0, -1, false
			for _, ab := range g.Card.AST.Abilities {
				// A leveler / Class grant only applies in its band (Joraga
				// Treespeaker's "LEVEL 5+ Elves you control have ...").
				if st, ok := ab.(*gameast.Static); ok && st.Modification != nil && st.Modification.ModKind == "class_level_band" {
					bandLo, bandHi = parseBandArgs(st.Modification.Args)
					inBand = true
					continue
				}
				act, ok := ab.(*gameast.Activated)
				if !ok || len(act.Cost.Extra) != 1 || !strings.Contains(act.Cost.Extra[0], `"`) {
					continue
				}
				if inBand && !permanentInLevelBand(g, bandLo, bandHi) {
					continue
				}
				spec := parseManaGrant(act)
				if !spec.ok {
					continue
				}
				mg := manaGrant{granter: g, effect: act.Effect.(*gameast.AddMana), attached: spec.attached,
					hostType: spec.hostType, youControl: spec.youControl, withCounter: spec.withCounter}
				if !spec.attached {
					pred, ok := tapUntappedCost{phrase: strings.ReplaceAll(spec.phrase, " and ", " or ")}.predicate(gs, g)
					if !ok {
						continue
					}
					mg.pred = pred
				}
				out = append(out, mg)
			}
		}
	}
	return out
}

func (mg manaGrant) appliesTo(gs *GameState, p *Permanent) bool {
	if p == nil || p.Card == nil {
		return false
	}
	if mg.attached {
		if mg.granter.AttachedTo != p {
			return false
		}
		switch mg.hostType {
		case "land":
			return p.IsLand()
		case "creature":
			return gs.IsCreatureOf(p)
		}
		return true
	}
	if mg.youControl && p.Controller != mg.granter.Controller {
		return false
	}
	switch mg.withCounter {
	case "any":
		has := false
		for _, n := range p.Counters {
			if n > 0 {
				has = true
				break
			}
		}
		if !has {
			return false
		}
	case "+1/+1":
		if p.Counters["+1/+1"] <= 0 {
			return false
		}
	}
	return mg.pred != nil && mg.pred(p)
}

// grantedManaFor returns the plain mana grants that apply to p.
func grantedManaFor(gs *GameState, p *Permanent, all []manaGrant) []manaGrant {
	var out []manaGrant
	for _, mg := range all {
		if mg.appliesTo(gs, p) {
			out = append(out, mg)
		}
	}
	return out
}

// manaGrantAmount / manaGrantMask describe what one grant's ability adds.
func manaGrantAmount(e *gameast.AddMana) int {
	n := e.AnyColorCount
	for _, sym := range e.Pool {
		n++
		if sym.Generic > 1 {
			n += sym.Generic - 1
		}
	}
	return n
}

func manaGrantMask(e *gameast.AddMana) (mask uint8, colorless bool) {
	if e.AnyColorCount > 0 {
		mask = allColorBits
	}
	for _, sym := range e.Pool {
		if len(sym.Color) == 0 {
			colorless = true
		}
		for _, c := range sym.Color {
			if strings.EqualFold(c, "C") {
				colorless = true
				continue
			}
			mask |= colorLetterBit(strings.ToUpper(c))
		}
	}
	return mask, colorless
}

// landGrantedManaProfile: colours (and colorless) the land can make through
// granted abilities, and the best amount per colour.
func landGrantedManaProfile(gs *GameState, land *Permanent) (mask uint8, colorless bool) {
	for _, mg := range grantedManaFor(gs, land, manaGrants(gs)) {
		m, c := manaGrantMask(mg.effect)
		mask |= m
		colorless = colorless || c
	}
	return mask, colorless
}

// landGrantedAmount: the most mana of color one granted ability of land
// adds (0 when no grant gives that colour).
func landGrantedAmount(gs *GameState, land *Permanent, color string) int {
	best := 0
	for _, mg := range grantedManaFor(gs, land, manaGrants(gs)) {
		m, c := manaGrantMask(mg.effect)
		gives := (color == "C" && c) || (color != "C" && m&colorLetterBit(color) != 0)
		if gives {
			best = max(best, manaGrantAmount(mg.effect))
		}
	}
	// The land's own "If you control ..., add {C}{C}{C} instead" (Urza's
	// Tower; land_instead_mana.go).
	best = max(best, landOwnInsteadAmount(gs, land, color))
	return best
}

// tapForGrantedMana taps a nonland permanent for the best plain mana ability
// granted to it. The caller has checked tap legality.
func tapForGrantedMana(gs *GameState, seat *Seat, p *Permanent) bool {
	grants := grantedManaFor(gs, p, manaGrants(gs))
	if len(grants) == 0 {
		return false
	}
	best := grants[0]
	for _, g := range grants[1:] {
		if manaGrantAmount(g.effect) > manaGrantAmount(best.effect) {
			best = g
		}
	}
	before := EnsureTypedPool(seat).Total()
	p.Tapped = true
	resolveAddMana(gs, p, best.effect)
	gs.LogEvent(Event{
		Kind:   "granted_mana_ability",
		Seat:   seat.Idx,
		Target: -1,
		Source: p.Card.DisplayName(),
		Details: map[string]interface{}{
			"granted_by": best.granter.Card.DisplayName(),
			"rule":       "605.1a",
		},
	})
	return EnsureTypedPool(seat).Total() > before
}

// grantedManaSuppressed mirrors StaxCheck for an ability that isn't in p's
// own AST: Cursed Totem stops creature mana abilities, Grand Abolisher stops
// opponents' artifact / creature / enchantment abilities on its turn.
func grantedManaSuppressed(gs *GameState, seatIdx int, p *Permanent) bool {
	if gs.Flags == nil {
		return false
	}
	if p.IsCreature() && gs.Flags["cursed_totem_count"] > 0 {
		return true
	}
	if seatIdx != gs.Active && gs.Flags["grand_abolisher_active_seat_"+itoa(gs.Active)] > 0 &&
		(p.IsArtifact() || p.IsCreature() || p.IsEnchantment()) {
		return true
	}
	return false
}

// HasGrantedManaAbility: some permanent grants p a plain {T} mana ability.
func HasGrantedManaAbility(gs *GameState, p *Permanent) bool {
	return len(grantedManaFor(gs, p, manaGrants(gs))) > 0
}
