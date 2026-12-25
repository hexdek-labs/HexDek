package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// combat_damage_group_triggers.go — "Whenever one or more <creatures> you
// control deal combat damage to a player, ..." (Professional Face-Breaker,
// Prosperous Thief, Feline Sovereign, Ongoing Investigation, ...).
//
// The exporter files these as group_combat_damage_player, which aliases
// to deals_combat_damage: the BEARER's own combat-damage event. So a
// non-creature bearer (Ongoing Investigation, Stronghold Arena) never
// triggered, a creature bearer triggered only when it connected itself,
// and two of its creatures connecting with the bearer among them fired
// once per hit instead of once.
//
// The trigger event is the step's combat damage as a whole (CR 510.2: it
// is dealt simultaneously). After each combat damage step the hits are
// grouped and each recognised group trigger fires once per player dealt
// damage by matching creatures ("to a player" / "an opponent"), or once
// in total ("to one or more players"). Wordings the actor parser doesn't
// recognise are left to the old path, so a misread can only keep a
// trigger where it was.

var groupCombatDamageRE = regexp.MustCompile(`^(?:whenever|when) one or more (.+?) deal combat damage to (a player|an opponent|one of your opponents|one or more players|one or more of your opponents|you)(?: this turn)?$`)

type groupCDRecipient int

const (
	groupCDEachPlayer   groupCDRecipient = iota // once per damaged player
	groupCDEachOpponent                         // once per damaged opponent
	groupCDAnyPlayers                           // once in total
	groupCDAnyOpponents                         // once in total, opponents only
	groupCDYou                                  // once, damage to the bearer's controller
)

type groupCDActorController int

const (
	groupCDAnyController groupCDActorController = iota
	groupCDYouControl
	groupCDOpponentControls
)

// groupCombatDamageSpec is a recognised group combat-damage trigger.
type groupCombatDamageSpec struct {
	recipient  groupCDRecipient
	controller groupCDActorController
	match      func(gs *GameState, p *Permanent) bool
}

// parseGroupCombatDamageTrigger recognises the trigger condition of t.
func parseGroupCombatDamageTrigger(t *gameast.Triggered) (groupCombatDamageSpec, bool) {
	if t == nil {
		return groupCombatDamageSpec{}, false
	}
	m := groupCombatDamageRE.FindStringSubmatch(combatDamageTriggerHead(t.Raw))
	if m == nil {
		return groupCombatDamageSpec{}, false
	}
	spec := groupCombatDamageSpec{}
	switch m[2] {
	case "a player":
		spec.recipient = groupCDEachPlayer
	case "an opponent", "one of your opponents":
		spec.recipient = groupCDEachOpponent
	case "one or more players":
		spec.recipient = groupCDAnyPlayers
	case "one or more of your opponents":
		spec.recipient = groupCDAnyOpponents
	case "you":
		spec.recipient = groupCDYou
	}
	actor := m[1]
	var post string
	if i := strings.Index(actor, " you control"); i >= 0 {
		spec.controller = groupCDYouControl
		post = strings.TrimSpace(actor[i+len(" you control"):])
		actor = actor[:i]
	} else if i := strings.Index(actor, " an opponent controls"); i >= 0 {
		spec.controller = groupCDOpponentControls
		post = strings.TrimSpace(actor[i+len(" an opponent controls"):])
		actor = actor[:i]
	}
	noun, ok := groupCDNounMatcher(actor)
	if !ok {
		return groupCombatDamageSpec{}, false
	}
	qual, ok := groupCDQualifierMatcher(post)
	if !ok {
		return groupCombatDamageSpec{}, false
	}
	spec.match = func(gs *GameState, p *Permanent) bool { return noun(gs, p) && qual(gs, p) }
	return spec, true
}

// groupCDNounMatcher reads "creatures", "cats", "ninja or rogue
// creatures", "ninjas and/or rogues", "artifact creatures", "nontoken
// creatures", "creature tokens", "face-down creatures", "non-human
// creatures", "colorless creatures", "goaded creatures".
func groupCDNounMatcher(phrase string) (func(*GameState, *Permanent) bool, bool) {
	phrase = strings.ReplaceAll(strings.TrimSpace(phrase), " and/or ", " or ")
	// "Mutants, Ninjas, and/or Turtles" (Heroes in a Half Shell), "Scouts,
	// Pirates, and/or Rogues" (Vaan, Street Thief): a comma list of
	// subtypes is the same disjunction as "ninjas or rogues".
	phrase = strings.ReplaceAll(phrase, ",", "")
	words := strings.Fields(phrase)
	if len(words) == 0 {
		return nil, false
	}
	var conds []func(*GameState, *Permanent) bool
	head := words[len(words)-1]
	rest := words[:len(words)-1]
	switch head {
	case "creatures":
	case "tokens":
		if len(rest) == 0 || rest[len(rest)-1] != "creature" {
			return nil, false
		}
		rest = rest[:len(rest)-1]
		conds = append(conds, func(_ *GameState, p *Permanent) bool { return p.IsToken() })
	default:
		// "cats", "ninjas or rogues": the head and any "or" alternatives
		// are subtypes.
		rest = append(rest, head)
	}
	// What is left is either a subtype list joined by "or", or a list of
	// modifiers.
	if len(rest) > 0 {
		var subs []string
		allSubs := true
		for _, w := range rest {
			if w == "or" {
				continue
			}
			s := attackerNoun(w)
			if s == "" || s == "?" || groupCDModifier(w) != nil {
				allSubs = false
				break
			}
			subs = append(subs, s)
		}
		if allSubs && (len(rest) == 1 || strings.Contains(strings.Join(rest, " "), " or ")) {
			conds = append(conds, func(gs *GameState, p *Permanent) bool {
				for _, s := range subs {
					if groupCDHasSubtype(gs, p, s) {
						return true
					}
				}
				return false
			})
		} else {
			for _, w := range rest {
				c := groupCDModifier(w)
				if c == nil {
					return nil, false
				}
				conds = append(conds, c)
			}
		}
	}
	return func(gs *GameState, p *Permanent) bool {
		if !gs.IsCreatureOf(p) {
			return false
		}
		for _, c := range conds {
			if !c(gs, p) {
				return false
			}
		}
		return true
	}, true
}

func groupCDHasSubtype(gs *GameState, p *Permanent, sub string) bool {
	for _, s := range GetEffectiveCharacteristics(gs, p).Subtypes {
		if strings.EqualFold(s, sub) {
			return true
		}
	}
	if p.Card != nil && cardHasSubtype(p.Card, sub) {
		return true
	}
	// A changeling creature is every creature type (changeling_types.go).
	return isCreatureTypeWord(sub) && p.IsCreature() && permIsChangeling(p)
}

func groupCDModifier(w string) func(*GameState, *Permanent) bool {
	switch w {
	case "artifact":
		return func(gs *GameState, p *Permanent) bool {
			for _, t := range GetEffectiveCharacteristics(gs, p).Types {
				if strings.EqualFold(t, "artifact") {
					return true
				}
			}
			return false
		}
	case "nontoken":
		return func(_ *GameState, p *Permanent) bool { return !p.IsToken() }
	case "face-down":
		return func(_ *GameState, p *Permanent) bool { return IsFaceDown(p) }
	case "colorless":
		return func(gs *GameState, p *Permanent) bool { return len(GetEffectiveCharacteristics(gs, p).Colors) == 0 }
	case "goaded":
		return func(gs *GameState, p *Permanent) bool { return IsGoaded(p, gs.Turn) }
	}
	if sub, ok := strings.CutPrefix(w, "non-"); ok && sub != "" {
		s := attackerNoun(sub)
		if s == "" || s == "?" {
			return nil
		}
		return func(gs *GameState, p *Permanent) bool { return !groupCDHasSubtype(gs, p, s) }
	}
	return nil
}

var (
	groupCDPowerRE     = regexp.MustCompile(`^with power (\d+) or greater$`)
	groupCDBasePowerRE = regexp.MustCompile(`^with base power (\d+)$`)
)

// groupCDQualifierMatcher reads the tail after "you control": "", "with
// flying", "with trample", "with power N or greater", "with base power
// N", "with (+1/+1) counters on them".
func groupCDQualifierMatcher(post string) (func(*GameState, *Permanent) bool, bool) {
	switch post {
	case "":
		return func(*GameState, *Permanent) bool { return true }, true
	case "with flying", "with trample", "with deathtouch", "with menace", "with lifelink":
		kw := strings.TrimPrefix(post, "with ")
		return func(gs *GameState, p *Permanent) bool { return gs.HasKeywordOf(p, kw) }, true
	}
	switch post {
	case "that entered this turn":
		// Goro-Goro and Satoru's wording.
		return func(_ *GameState, p *Permanent) bool { return p.EnteredThisTurn }, true
	case "with counters on them":
		return func(_ *GameState, p *Permanent) bool {
			for _, n := range p.Counters {
				if n > 0 {
					return true
				}
			}
			return false
		}, true
	case "with +1/+1 counters on them":
		return func(_ *GameState, p *Permanent) bool { return p.Counters["+1/+1"] > 0 }, true
	}
	if m := groupCDBasePowerRE.FindStringSubmatch(post); m != nil {
		n, _ := strconv.Atoi(m[1])
		return func(gs *GameState, p *Permanent) bool { return GetEffectiveCharacteristics(gs, p).BasePower == n }, true
	}
	if m := groupCDPowerRE.FindStringSubmatch(post); m != nil {
		n, _ := strconv.Atoi(m[1])
		return func(gs *GameState, p *Permanent) bool { return gs.PowerOf(p) >= n }, true
	}
	return nil, false
}

// isGroupCombatDamageTrigger: the bearer's own combat-damage dispatch must
// leave a recognised group trigger to fireGroupCombatDamageTriggers.
func isGroupCombatDamageTrigger(t *gameast.Triggered) bool {
	_, ok := parseGroupCombatDamageTrigger(t)
	return ok
}

// fireGroupCombatDamageTriggers fires the recognised group combat-damage
// triggers for one combat damage step's player hits.
func fireGroupCombatDamageTriggers(gs *GameState, hits []CombatPlayerHit) {
	if gs == nil || len(hits) == 0 {
		return
	}
	for seatIdx, seat := range gs.Seats {
		if seat == nil || seat.Lost {
			continue
		}
		bearers := append([]*Permanent(nil), seat.Battlefield...)
		for _, bearer := range bearers {
			if bearer == nil || bearer.Card == nil || bearer.Card.AST == nil || bearer.PhasedOut {
				continue
			}
			if gs.HasLostAllAbilities(bearer) {
				continue
			}
			for _, ab := range bearer.Card.AST.Abilities {
				t, ok := ab.(*gameast.Triggered)
				if !ok {
					t = unwrapAbilityWordTriggered(ab)
				}
				if t == nil || t.Effect == nil || !EventEquals(t.Trigger.Event, "deals_combat_damage") {
					continue
				}
				spec, ok := parseGroupCombatDamageTrigger(t)
				if !ok {
					continue
				}
				if HasTriggerHook != nil &&
					PerCardOwnsTrigger(bearer.Card.DisplayName(), "combat_damage_player", "combat_damage_players_step") {
					continue
				}
				fireOneGroupCombatDamageTrigger(gs, seatIdx, bearer, t, spec, hits)
			}
		}
	}
}

func fireOneGroupCombatDamageTrigger(gs *GameState, seatIdx int, bearer *Permanent, t *gameast.Triggered, spec groupCombatDamageSpec, hits []CombatPlayerHit) {
	byDefender := map[int]int{}
	for _, h := range hits {
		if h.Amount <= 0 || h.Source == nil {
			continue
		}
		switch spec.controller {
		case groupCDYouControl:
			if h.SourceSeat != seatIdx {
				continue
			}
		case groupCDOpponentControls:
			if h.SourceSeat == seatIdx {
				continue
			}
		}
		switch spec.recipient {
		case groupCDEachOpponent, groupCDAnyOpponents:
			if h.DefenderSeat == seatIdx {
				continue
			}
		case groupCDYou:
			if h.DefenderSeat != seatIdx {
				continue
			}
		}
		if !spec.match(gs, h.Source) {
			continue
		}
		byDefender[h.DefenderSeat] += h.Amount
	}
	if len(byDefender) == 0 {
		return
	}
	push := func(defender, amount int) {
		gs.LogEvent(Event{
			Kind: "trigger_fires", Seat: bearer.Controller,
			Source: bearer.Card.DisplayName(), Amount: amount, Target: defender,
			Details: map[string]interface{}{
				"event": "group_combat_damage",
				"rule":  "510.2",
			},
		})
		withTriggerEventCtx(gs, defender, amount, func() {
			PushTriggeredAbilityNode(gs, bearer, t)
		})
	}
	switch spec.recipient {
	case groupCDAnyPlayers, groupCDAnyOpponents:
		total, first := 0, -1
		for _, s := range APNAPOrder(gs) {
			if n := byDefender[s]; n > 0 {
				total += n
				if first < 0 {
					first = s
				}
			}
		}
		push(first, total)
	default:
		for _, s := range APNAPOrder(gs) {
			if n := byDefender[s]; n > 0 {
				push(s, n)
			}
		}
	}
}
