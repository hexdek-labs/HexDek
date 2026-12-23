package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// chosen_card_name.go — "As this enters, choose a [nonland] card name"
// (Pithing Needle 13,964 · Disruptor Flute 9,590 · Phyrexian Revoker 6,070
// · Meddling Mage 2,951 live parser-gap observations; Nevermore, Gideon's
// Intervention ...).
//
// The parser emits choose_card_name_typed on an etb_as trigger (no resolve
// case → parser_gap, no name recorded) and the readers as statics nothing
// consulted:
//
//	pithing_needle_chosen      "activated abilities of sources with the
//	                            chosen name can't be activated [unless
//	                            they're mana abilities]"  (Needle, Flute,
//	                            Revoker)
//	chosen_name_uncastable     "spells with the chosen name can't be cast"
//	                            (Meddling Mage, Nevermore)
//	opps_cant_cast_chosen_name "your opponents can't cast spells with the
//	                            chosen name" (Gideon's Intervention)
//	additional_cost            "spells with the chosen name cost {N} more"
//	                            (Disruptor Flute)
//
// The name lives on Permanent.ChosenName, chosen as the permanent enters.
// Enforcement: StaxCheck (activation), CastSpell (casting) and the cost
// scan (cost_modifiers.go).

// cardNamePurpose says what the chooser should optimise for.
type cardNamePurpose int

const (
	nameForActivation cardNamePurpose = iota
	nameForSpells
)

func hasAsEntersChooseCardName(ast *gameast.CardAST) bool {
	if ast == nil {
		return false
	}
	for _, ab := range ast.Abilities {
		trig, ok := ab.(*gameast.Triggered)
		if !ok || trig.Trigger.Event != "etb_as" {
			continue
		}
		if me, ok := trig.Effect.(*gameast.ModificationEffect); ok && me.ModKind == "choose_card_name_typed" {
			return true
		}
	}
	return false
}

// chosenNamePurpose reads the permanent's statics: an activation lock
// wants a source with activated abilities; a casting lock wants a spell.
func chosenNamePurpose(ast *gameast.CardAST) cardNamePurpose {
	if ast != nil {
		for _, ab := range ast.Abilities {
			st, ok := ab.(*gameast.Static)
			if !ok || st.Modification == nil {
				continue
			}
			switch st.Modification.ModKind {
			case "pithing_needle_chosen", "activated_cost_mod":
				return nameForActivation
			}
		}
	}
	return nameForSpells
}

// ApplyAsEntersChooseCardName names a card as the permanent enters.
func ApplyAsEntersChooseCardName(gs *GameState, perm *Permanent) {
	if perm == nil || perm.Card == nil || perm.ChosenName != "" || !hasAsEntersChooseCardName(perm.Card.AST) {
		return
	}
	setChosenName(gs, perm)
}

// resolveChooseCardName is the resolve-time case: keep an as-enters
// choice, otherwise choose now.
func resolveChooseCardName(gs *GameState, src *Permanent) {
	if src == nil || src.ChosenName != "" {
		return
	}
	setChosenName(gs, src)
}

func setChosenName(gs *GameState, perm *Permanent) {
	nonland := strings.Contains(OracleTextLower(perm.Card), "nonland card name")
	name := ChooseCardNameForSeat(gs, perm.Controller, chosenNamePurpose(perm.Card.AST), nonland)
	perm.ChosenName = name
	if gs == nil {
		return
	}
	gs.LogEvent(Event{
		Kind:   "choose_card_name",
		Seat:   perm.Controller,
		Source: sourceName(perm),
		Details: map[string]interface{}{
			"name": name,
		},
	})
}

// ChooseCardNameForSeat picks the name a seat names. For an activation lock
// it is the opponents' strongest permanent with a non-mana activated
// ability (planeswalkers first); for a casting lock, an opponent's
// commander, else the most expensive nonland card in an opponent's
// graveyard. Deterministic (seat order, then battlefield/zone order).
func ChooseCardNameForSeat(gs *GameState, seatIdx int, purpose cardNamePurpose, nonland bool) string {
	if gs == nil {
		return ""
	}
	best, bestScore := "", -1
	consider := func(c *Card, score int) {
		if c == nil || (nonland && cardHasType(c, "land")) {
			return
		}
		if score > bestScore {
			best, bestScore = c.DisplayName(), score
		}
	}
	for _, opp := range gs.Opponents(seatIdx) {
		s := gs.Seats[opp]
		if s == nil {
			continue
		}
		if purpose == nameForActivation {
			for _, p := range s.Battlefield {
				if p == nil || p.Card == nil || p.Card.AST == nil {
					continue
				}
				nonMana := false
				for i, ab := range p.Card.AST.Abilities {
					if _, ok := ab.(*gameast.Activated); ok && !IsManaAbility(p, i) {
						nonMana = true
						break
					}
				}
				if !nonMana {
					continue
				}
				score := ManaCostOf(p.Card)
				if cardHasType(p.Card, "planeswalker") {
					score += 10
				}
				consider(p.Card, score)
			}
			continue
		}
		for _, c := range s.CommandZone {
			consider(c, 100+ManaCostOf(c))
		}
		for _, c := range s.Graveyard {
			consider(c, ManaCostOf(c))
		}
	}
	return best
}

// permanentChosenNameStatics yields every battlefield permanent with a
// chosen name and the given static kind.
func chosenNameLocks(gs *GameState, kind string, fn func(lock *Permanent, st *gameast.Static) bool) {
	if gs == nil {
		return
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p.ChosenName == "" || p.Card == nil || p.Card.AST == nil || p.PhasedOut {
				continue
			}
			for _, ab := range p.Card.AST.Abilities {
				st, ok := ab.(*gameast.Static)
				if !ok || st.Modification == nil || st.Modification.ModKind != kind {
					continue
				}
				if fn(p, st) {
					return
				}
			}
		}
	}
}

// chosenNameBlocksActivation implements pithing_needle_chosen: activated
// abilities of sources with the chosen name can't be activated (Needle and
// Flute exempt mana abilities; Revoker does not).
func chosenNameBlocksActivation(gs *GameState, perm *Permanent, abilityIdx int) bool {
	if perm == nil || perm.Card == nil {
		return false
	}
	name := perm.Card.DisplayName()
	blocked := false
	chosenNameLocks(gs, "pithing_needle_chosen", func(lock *Permanent, st *gameast.Static) bool {
		if !strings.EqualFold(lock.ChosenName, name) {
			return false
		}
		if strings.Contains(strings.ToLower(st.Raw), "unless they're mana abilities") && IsManaAbility(perm, abilityIdx) {
			return false
		}
		blocked = true
		return true
	})
	return blocked
}

// chosenNameBlocksCast implements chosen_name_uncastable (every player)
// and opps_cant_cast_chosen_name (the lock controller's opponents).
func chosenNameBlocksCast(gs *GameState, seatIdx int, card *Card) bool {
	if card == nil {
		return false
	}
	name := card.DisplayName()
	blocked := false
	check := func(lock *Permanent, _ *gameast.Static) bool {
		if strings.EqualFold(lock.ChosenName, name) {
			blocked = true
			return true
		}
		return false
	}
	chosenNameLocks(gs, "chosen_name_uncastable", check)
	if !blocked {
		chosenNameLocks(gs, "opps_cant_cast_chosen_name", func(lock *Permanent, st *gameast.Static) bool {
			if lock.Controller == seatIdx {
				return false
			}
			return check(lock, st)
		})
	}
	return blocked
}

var reChosenNameCost = regexp.MustCompile(`spells with the chosen name cost \{(\d+)\} (more|less)`)

// appendChosenNameCostMods applies "spells with the chosen name cost {N}
// more" (Disruptor Flute) from a battlefield permanent.
func appendChosenNameCostMods(mods []CostModifier, card *Card, perm *Permanent) []CostModifier {
	if perm == nil || perm.ChosenName == "" || card == nil || perm.Card == nil || perm.Card.AST == nil ||
		!strings.EqualFold(perm.ChosenName, card.DisplayName()) {
		return mods
	}
	for _, ab := range perm.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "additional_cost" {
			continue
		}
		m := reChosenNameCost.FindStringSubmatch(strings.ToLower(st.Raw))
		if m == nil || strings.Contains(strings.ToLower(st.Raw), "this turn") {
			continue
		}
		n, _ := strconv.Atoi(m[1])
		kind := CostModIncrease
		if m[2] == "less" {
			kind = CostModReduction
		}
		mods = append(mods, CostModifier{Kind: kind, Amount: n, Source: perm.Card.DisplayName()})
	}
	return mods
}
