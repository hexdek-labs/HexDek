package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// both_targets_tail.go — Goblin Welder: "{T}: Choose target artifact a
// player controls and target artifact card in that player's graveyard. If
// both targets are still legal as this ability resolves, that player
// simultaneously sacrifices the artifact and returns the artifact card to
// the battlefield."
//
// The gate "if both targets are still legal as this ability resolves" is
// checked against the ability's announced targets (CR 608.2b); the swap
// sacrifices the permanent target and returns the card target under that
// player's control. Both halves were unresolved text.

const bothTargetsTailKind = "both_targets_legal_tail"

const bothTargetsCondition = "both targets are still legal as this ability resolves"

var reSwapSacReturn = regexp.MustCompile(`^that player (?:simultaneously )?sacrifices the ([a-z]+) and returns the ([a-z]+) card to the battlefield$`)

// bothTargetsTailEffect turns the gated sentence into a continuation, or nil.
func bothTargetsTailEffect(st *gameast.Static) gameast.Effect {
	if st == nil || st.Modification == nil || st.Condition != nil || st.Modification.ModKind != "if_intervening_tail" || len(st.Modification.Args) < 2 {
		return nil
	}
	cond, _ := st.Modification.Args[0].(string)
	body, _ := st.Modification.Args[1].(string)
	if strings.TrimSpace(strings.ToLower(cond)) != bothTargetsCondition || body == "" {
		return nil
	}
	return &gameast.ModificationEffect{ModKind: bothTargetsTailKind, Args: []interface{}{body}}
}

func resolveBothTargetsTail(gs *GameState, src *Permanent, e *gameast.ModificationEffect) {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil {
		reportEffectOutcome(gs, false)
		return
	}
	body := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(modArgString(e.Args, 0))), ".")
	if len(it.Targets) < 2 {
		// Activated with no targets announced (the AI's activation path
		// passes none): pick the pair the controller would, its cheapest
		// permanent for its best graveyard card, or do nothing.
		if m := reSwapSacReturn.FindStringSubmatch(body); m != nil {
			if perm, card := bestOwnSwapPair(gs, controllerSeat(src), m[1], m[2]); perm != nil {
				it.Targets = []Target{
					{Kind: TargetKindPermanent, Permanent: perm, Seat: perm.Controller},
					{Kind: TargetKindCard, Card: card, Seat: card.Owner, Zone: "graveyard"},
				}
			}
		}
		if len(it.Targets) < 2 {
			reportEffectOutcome(gs, false)
			return
		}
	}
	for _, t := range it.Targets {
		if !isTargetStillLegal(gs, it, t) {
			reportEffectOutcome(gs, false)
			return
		}
	}
	if reSwapSacReturn.MatchString(body) {
		var perm *Permanent
		var card *Card
		for _, t := range it.Targets {
			if t.Kind == TargetKindPermanent && t.Permanent != nil && perm == nil {
				perm = t.Permanent
			} else if t.Card != nil && card == nil {
				card = t.Card
			}
		}
		if perm == nil || card == nil || card.Owner < 0 || card.Owner >= len(gs.Seats) ||
			!permanentOnBattlefield(gs, perm) || !cardInGraveyard(gs.Seats[card.Owner], card) {
			// A target left its zone: no longer legal (CR 608.2b).
			reportEffectOutcome(gs, false)
			return
		}
		player := perm.Controller
		SacrificePermanent(gs, perm, sourceName(src))
		reanimateFromZone(gs, src, card.Owner, player, card, false, "graveyard")
		reportEffectOutcome(gs, true)
		return
	}
	reportEffectOutcome(gs, resolveResidualByText(gs, src, body))
}

// bestOwnSwapPair is seat's highest-mana-value <cardType> card in its
// graveyard and its lowest-mana-value <permType> permanent, when the swap
// gains mana value; otherwise nil.
func bestOwnSwapPair(gs *GameState, seat int, permType, cardType string) (*Permanent, *Card) {
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return nil, nil
	}
	var card *Card
	for _, c := range gs.Seats[seat].Graveyard {
		if c != nil && cardHasType(c, cardType) && (card == nil || c.CMC > card.CMC) {
			card = c
		}
	}
	if card == nil {
		return nil, nil
	}
	var perm *Permanent
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.Card == nil || p.PhasedOut || !gs.HasTypeOf(p, permType) {
			continue
		}
		if perm == nil || p.Card.CMC < perm.Card.CMC {
			perm = p
		}
	}
	if perm == nil || perm.Card.CMC >= card.CMC {
		return nil, nil
	}
	return perm, card
}
