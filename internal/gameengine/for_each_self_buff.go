package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// for_each_self_buff.go — static "gets +N/+N for each ..." and "power is equal to
// ..." abilities the parser keeps in shapes no other layer code reads. Unknown
// wordings stay inert rather than guessed.

var forEachSelfBuffRE = regexp.MustCompile(`^(?:~|this creature) gets \+(\d+)/\+(\d+) for each (.+?)\.?$`)

func registerForEachSelfBuffs(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	for _, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil {
			continue
		}
		mod := st.Modification
		switch mod.ModKind {
		case "parsed_tail":
			m := forEachSelfBuffRE.FindStringSubmatch(strings.ToLower(modArgString(mod.Args, 0)))
			if m == nil {
				continue
			}
			counts := forEachSelfCounts(m[3])
			if counts == nil {
				continue
			}
			pw, _ := strconv.Atoi(m[1])
			tg, _ := strconv.Atoi(m[2])
			registerScalingSelfPT(gs, p, "for-each-self", func(g *GameState) (int, int) {
				n := 0
				for _, c := range counts {
					n += c(g, p)
				}
				return pw * n, tg * n
			})
		case "buff_per_color_among":
			if modArgString(mod.Args, 0) != "this creature" || modArgString(mod.Args, 3) != "permanents you control" {
				continue
			}
			registerScalingSelfPT(gs, p, "color-among", func(g *GameState) (int, int) {
				n := len(ColorsAmongPermanents(g, p.Controller))
				return n, n
			})
		case "self_power_count_swamps":
			if strings.Contains(strings.ToLower(st.Raw), "power is equal to the number of artifacts you control") {
				registerSelfCalcPTStatic(gs, p, []interface{}{"~'s power is equal to the number of artifacts you control"})
			}
		case "life_gated_static":
			if st.Condition != nil && st.Condition.Kind == "life_vs_half_starting" && modArgString(mod.Args, 0) == "~ has indestructible" {
				registerKeywordGrant(gs, p, "indestructible", "life-gated-indestructible", func(g *GameState, t *Permanent) bool {
					return t == p && opponentsBelowHalfLife(g, p) > 0
				})
			}
		}
	}
}

func registerScalingSelfPT(gs *GameState, p *Permanent, disc string, fn func(*GameState) (int, int)) {
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "c",
		Timestamp:      p.Timestamp,
		SourcePerm:     p,
		SourceCardName: p.Card.DisplayName(),
		ControllerSeat: p.Controller,
		HandlerID:      layerHandlerKey(disc, p),
		Predicate:      func(_ *GameState, t *Permanent) bool { return t == p },
		ApplyFn: func(g *GameState, _ *Permanent, chars *Characteristics) {
			if !charsHaveType(chars.Types, "creature") {
				return
			}
			dp, dt := fn(g)
			chars.Power += dp
			chars.Toughness += dt
		},
	})
}

type selfCount func(*GameState, *Permanent) int

func forEachSelfCounts(what string) []selfCount {
	var out []selfCount
	for _, part := range strings.Split(what, " and each ") {
		switch part {
		case "land you control":
			out = append(out, func(g *GameState, p *Permanent) int {
				n := 0
				for _, q := range g.Seats[p.Controller].Battlefield {
					if q != nil && !q.PhasedOut && q.IsLand() {
						n++
					}
				}
				return n
			})
		case "land card in your graveyard":
			out = append(out, func(g *GameState, p *Permanent) int {
				return countGraveyardCards(g, p, false, false, "land")
			})
		case "opponent whose life total is less than half their starting life total":
			out = append(out, opponentsBelowHalfLife)
		default:
			return nil
		}
	}
	return out
}

func opponentsBelowHalfLife(g *GameState, p *Permanent) int {
	n := 0
	for _, o := range g.LivingOpponents(p.Controller) {
		if s := g.Seats[o]; s != nil && 2*s.Life < s.StartingLife {
			n++
		}
	}
	return n
}

// ColorsAmongPermanents lists the colours (W U B R G) among seat's permanents.
func ColorsAmongPermanents(g *GameState, seat int) []string {
	if g == nil || seat < 0 || seat >= len(g.Seats) || g.Seats[seat] == nil {
		return nil
	}
	var out []string
	for _, c := range []string{"W", "U", "B", "R", "G"} {
		for _, q := range g.Seats[seat].Battlefield {
			if q != nil && !q.PhasedOut && q.Card != nil && cardHasColor(q.Card, c) {
				out = append(out, c)
				break
			}
		}
	}
	return out
}
