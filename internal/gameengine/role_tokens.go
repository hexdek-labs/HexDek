package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// role_tokens.go — Role tokens (CR 111.10, 303.7): an Aura token attached
// to a creature, named "<Kind>" (CR 111.10j-r), whose static ability affects the
// enchanted creature. The engine had the Role SBA (sba704_5z, one Role
// per controller per creature) but no way to make a Role: Giant
// Inheritance's granted "whenever this creature attacks, create a Monster
// Role token attached to up to one target attacking creature" never did
// anything (tape r9 g803 #1628-1630: damage 9, not 10 with the Role).
//
// Static abilities modelled (each removed with the token):
//
//	Monster   +1/+1 and trample
//	Royal     +1/+1 (its ward {1} is not modelled)
//	Sorcerer  +1/+1 (its attack scry is not modelled)
//	Wicked    +1/+1 (its dies drain is not modelled)
//	Virtuous  +1/+1 for each enchantment you control
//	Cursed    base power and toughness 1/1
//	Young Hero (attack trigger, not modelled)

// CreateRoleToken creates a <kind> Role token under seat's control attached
// to target (through the token doubler chain) and registers its static.
func CreateRoleToken(gs *GameState, seat int, kind string, target *Permanent, src *Permanent) []*Permanent {
	if gs == nil || target == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return nil
	}
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind == "" {
		return nil
	}
	name := capitalizeWords(kind) // CR 111.10k: "named Monster"
	return CreateDoubledTokens(gs, seat, 1, src, func() *Permanent {
		if SeatHasLeftGame(gs, seat) || !permanentOnBattlefield(gs, target) {
			return nil
		}
		card := &Card{
			Name:     name,
			Owner:    seat,
			Types:    []string{"token", "enchantment", "aura", "role"},
			TypeLine: "Token Enchantment — Aura Role",
		}
		MintTokenInstanceID(gs, card, "", currentMintEnablerID(gs))
		role := &Permanent{
			Card:       card,
			Controller: seat,
			Owner:      seat,
			Timestamp:  gs.NextTimestamp(),
			Counters:   map[string]int{},
			Flags:      map[string]int{},
			AttachedTo: target,
		}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, role)
		registerRoleStatic(gs, role, kind)
		FirePermanentETBTriggers(gs, role)
		NoteTokenCreated(gs, role)
		gs.InvalidateCharacteristicsCache()
		gs.LogEvent(Event{
			Kind: "create_token", Seat: seat, Source: name,
			Details: map[string]interface{}{"attached_to": target.Card.DisplayName(), "rule": "111.10"},
		})
		return role
	})
}

func registerRoleStatic(gs *GameState, role *Permanent, kind string) {
	enchanted := func(_ *GameState, p *Permanent) bool { return p != nil && p == role.AttachedTo }
	disc := "role_" + strings.ReplaceAll(kind, " ", "_")
	switch kind {
	case "monster":
		registerAnthemPT(gs, role, 1, 1, disc, enchanted)
		registerKeywordGrant(gs, role, "trample", disc+"_trample", enchanted)
	case "royal", "sorcerer", "wicked":
		registerAnthemPT(gs, role, 1, 1, disc, enchanted)
	case "cursed":
		registerAnthemSetPT(gs, role, 1, 1, disc, enchanted)
	case "virtuous":
		gs.RegisterContinuousEffect(&ContinuousEffect{
			Layer: LayerPT, Sublayer: "c",
			Timestamp:      role.Timestamp,
			SourcePerm:     role,
			SourceCardName: role.Card.DisplayName(),
			ControllerSeat: role.Controller,
			HandlerID:      layerHandlerKey(disc, role),
			Predicate:      enchanted,
			ApplyFn: func(gs *GameState, _ *Permanent, chars *Characteristics) {
				n := 0
				for _, p := range gs.Seats[role.Controller].Battlefield {
					if p != nil && p.hasType("enchantment") {
						n++
					}
				}
				chars.Power += n
				chars.Toughness += n
			},
		})
	}
}

var reCreateRoleResidual = regexp.MustCompile(`^create an? ([a-z]+(?: [a-z]+)?) role token attached to (.+?)\.?$`)

// resolveCreateRoleResidual: "create a Monster Role token attached to up
// to one target attacking creature" and the other "attached to <target>"
// wordings. A Cursed Role goes on an opponent's creature, every other Role
// on one of the controller's (the source first when it qualifies).
func resolveCreateRoleResidual(gs *GameState, src *Permanent, raw string) bool {
	m := reCreateRoleResidual.FindStringSubmatch(strings.ToLower(strings.TrimSpace(raw)))
	if m == nil || src == nil {
		return false
	}
	kind, phrase := m[1], m[2]
	seat := src.Controller
	attacking := strings.Contains(phrase, "attacking")
	other := strings.Contains(phrase, "another") || strings.Contains(phrase, "other ")
	yours := strings.Contains(phrase, "you control") && !strings.Contains(phrase, "don't control")
	var pick *Permanent
	consider := func(p *Permanent) {
		if p == nil || !p.IsCreature() || p.PhasedOut || (attacking && !p.IsAttacking()) || (other && p == src) {
			return
		}
		if strings.Contains(phrase, "target") && !CanBeTargetedBy(gs, p, seat) {
			return
		}
		if pick == nil || gs.PowerOf(p) > gs.PowerOf(pick) {
			pick = p
		}
	}
	switch {
	case phrase == "it" || strings.HasPrefix(phrase, "this creature") || phrase == "~":
		if src.IsCreature() && permanentOnBattlefield(gs, src) {
			pick = src
		} else if ref := pronounReferent(gs, gameast.Filter{Base: "it"}); ref != nil && ref.IsCreature() {
			pick = ref // "target creature gets ... create a Role attached to it"
		}
	case !yours && (kind == "cursed" || strings.Contains(phrase, "an opponent controls") || strings.Contains(phrase, "you don't control")):
		for _, opp := range gs.Opponents(seat) {
			for _, p := range gs.Seats[opp].Battlefield {
				consider(p)
			}
		}
	default:
		if permanentOnBattlefield(gs, src) {
			consider(src)
		}
		if pick == nil {
			for _, p := range gs.Seats[seat].Battlefield {
				consider(p)
			}
		}
	}
	if pick == nil {
		// "up to one" with nothing to choose: nothing happens.
		return strings.Contains(phrase, "up to one")
	}
	return len(CreateRoleToken(gs, seat, kind, pick, src)) > 0
}
