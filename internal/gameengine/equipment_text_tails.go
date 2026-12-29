package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// equipment_text_tails.go — "Equipped creature ..." sentences whose second
// half the exporter keeps only as text, next to the plain +N/+N and keyword
// shapes of scaffold_attachment_buff_r63.go:
//
//	gets +10/+10 and loses flying                (Colossus Hammer, Magebane Armor, Starforged Sword)
//	gets +3/+3 and can't be blocked by <who>     (Saddle of the Cavalier)
//	gets +2/+0 and is goaded                     (Bloodthirsty Blade; its handler keeps the goad up)
//	has base power and toughness 7/7 [and ...]   (Wrecking Ball Arm, Belt of Giant Strength, Hulkbuster Armor)
//	gets +1/+1 for each color among permanents you control (Conqueror's Flail)
//
// Any other tail leaves the sentence inert, as before.

var (
	reEquippedGetsTail  = regexp.MustCompile(`^equipped creature gets ([+-]\d+)/([+-]\d+) and (?:loses ([a-z ]+)|is goaded|can't be blocked by .+)$`)
	reEquippedBasePT    = regexp.MustCompile(`^equipped creature has base power and toughness (\d+)/(\d+)(?:,| and |$)`)
	reEquippedBlockTail = regexp.MustCompile(`^equipped creature (?:.+ and )?(can't be blocked by .+)$`)
	reEquippedPerColor  = regexp.MustCompile(`^equipped creature gets \+(\d+)/\+(\d+) for each color among permanents you control$`)
)

func staticRaw(ab gameast.Ability) (string, bool) {
	st, ok := ab.(*gameast.Static)
	if !ok || st.Modification == nil {
		return "", false
	}
	return strings.TrimRight(strings.ToLower(strings.TrimSpace(st.Raw)), "."), true
}

func registerEquipmentTextTails(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	wearer := func(gs *GameState, t *Permanent) bool {
		return p.AttachedTo != nil && t == p.AttachedTo && !permIsCopyOfSomethingElse(gs, p)
	}
	effect := func(layer int, sub, disc string, apply func(*GameState, *Characteristics)) {
		gs.RegisterContinuousEffect(&ContinuousEffect{
			Layer: layer, Sublayer: sub, Timestamp: p.Timestamp, SourcePerm: p, SourceCardName: p.Card.DisplayName(),
			ControllerSeat: p.Controller, HandlerID: layerHandlerKey(disc, p), Predicate: wearer,
			ApplyFn: func(g *GameState, _ *Permanent, ch *Characteristics) {
				if charsHaveType(ch.Types, "creature") {
					apply(g, ch)
				}
			},
		})
	}
	for i, ab := range p.Card.AST.Abilities {
		raw, ok := staticRaw(ab)
		if !ok {
			continue
		}
		disc := "equip-tail-" + itoaLayers(i)
		if m := reEquippedPerColor.FindStringSubmatch(raw); m != nil {
			pw, _ := strconv.Atoi(m[1])
			tg, _ := strconv.Atoi(m[2])
			effect(LayerPT, "c", disc, func(g *GameState, ch *Characteristics) {
				n := len(ColorsAmongPermanents(g, p.Controller))
				ch.Power += n * pw
				ch.Toughness += n * tg
			})
		} else if m := reEquippedBasePT.FindStringSubmatch(raw); m != nil {
			pw, _ := strconv.Atoi(m[1])
			tg, _ := strconv.Atoi(m[2])
			effect(LayerPT, "b", disc, func(_ *GameState, ch *Characteristics) {
				ch.Power, ch.Toughness, ch.BasePower, ch.BaseToughness = pw, tg, pw, tg
			})
		} else if m := reEquippedGetsTail.FindStringSubmatch(raw); m != nil {
			if !attachmentBuffKinds[ab.(*gameast.Static).Modification.ModKind] { // those add the +N/+N themselves
				pw, _ := strconv.Atoi(m[1])
				tg, _ := strconv.Atoi(m[2])
				registerAnthemPT(gs, p, pw, tg, disc, wearer)
			}
			if lost := m[3]; lost != "" {
				effect(LayerAbility, "", disc+"-loses", func(_ *GameState, ch *Characteristics) {
					kept := make([]string, 0, len(ch.Keywords)) // may share its array with a cached base
					for _, k := range ch.Keywords {
						if !strings.EqualFold(k, lost) {
							kept = append(kept, k)
						}
					}
					ch.Keywords = kept
					abs := make([]gameast.Ability, 0, len(ch.Abilities))
					for _, a := range ch.Abilities {
						if k, ok := a.(*gameast.Keyword); !ok || !strings.EqualFold(k.Name, lost) {
							abs = append(abs, a)
						}
					}
					ch.Abilities = abs
				})
			}
		}
	}
}

// addEquipmentBlockRestrictions adds "equipped creature ... can't be blocked
// by <who>" from the Equipment p wears to its own block restrictions.
func addEquipmentBlockRestrictions(gs *GameState, p *Permanent, out *selfCombatRestrictions) {
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, e := range s.Battlefield {
			if e == nil || e.AttachedTo != p || e.Card == nil || e.Card.AST == nil || permIsCopyOfSomethingElse(gs, e) {
				continue
			}
			for _, ab := range e.Card.AST.Abilities {
				if raw, ok := staticRaw(ab); ok {
					if m := reEquippedBlockTail.FindStringSubmatch(raw); m != nil {
						addQualifiedBlockRestriction(out, m[1])
					}
				}
			}
		}
	}
}
