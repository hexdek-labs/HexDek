package gameengine

import (
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/hexdek/hexdek/internal/gameast"
)

// state_trigger_no_counters.go — "When Dark Depths has no ice counters on
// it, sacrifice it. If you do, create Marit Lage, a legendary 20/20 black
// Avatar creature token with flying and indestructible." and "When this
// enchantment has no +1/+1 counters on it, sacrifice it." (Afiya Grove).
//
// A state trigger (CR 603.8): it triggers as soon as the permanent has no
// counters of that kind, once, and not again while that stays true. The
// exporter left the text unresolved (a trigger fragment, or a
// conditional_state trigger with an untyped body), so a Dark Depths
// without counters — a Thespian's Stage copy of it, say — never made
// Marit Lage.

var (
	reNoCountersTrigger = regexp.MustCompile(`^when (?:~|this [a-z]+) has no ([a-z]+|\+1/\+1) counters on it, (.+)$`)
	reNamedToken        = regexp.MustCompile(`^create ([a-z' -]+), an? (legendary )?(\d+)/(\d+) ([a-z ]+?) creature token(?: with (.+))?$`)
)

func noCountersFlag(kind string) string { return "state_trigger_no_" + kind }

// checkNoCountersStateTriggers pushes each permanent's "when it has no
// <kind> counters on it" trigger when the state holds, once per stretch
// of the state holding.
func checkNoCountersStateTriggers(gs *GameState) {
	if gs == nil {
		return
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range snapshotBattlefield(s) {
			if p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut || IsFaceDown(p) {
				continue
			}
			for _, m := range noCountersTriggersOf(p.Card.AST) {
				if p.Flags == nil {
					p.Flags = map[string]int{}
				}
				key := noCountersFlag(m[1])
				if p.Counters[m[1]] > 0 {
					delete(p.Flags, key)
					continue
				}
				if p.Flags[key] == 1 || gs.HasLostAllAbilities(p) {
					continue
				}
				eff := noCountersBody(m[2])
				if eff == nil {
					continue
				}
				p.Flags[key] = 1
				gs.LogEvent(Event{Kind: "state_trigger", Seat: p.Controller, Source: p.Card.DisplayName(),
					Details: map[string]interface{}{"counter_kind": m[1], "rule": "603.8"}})
				PushTriggeredAbility(gs, p, eff)
			}
		}
	}
}

// noCountersBody reads "sacrifice it[. if you do, create <named token>]".
func noCountersBody(body string) gameast.Effect {
	first, rest, _ := strings.Cut(body, ". if you do, ")
	if first != "sacrifice it" && first != "sacrifice ~" {
		return nil
	}
	sac := &gameast.Sacrifice{Query: gameast.Filter{Base: "self"}}
	if rest == "" {
		return sac
	}
	tok := namedCreatureToken(rest)
	if tok == nil {
		return nil
	}
	return &gameast.Sequence{Items: []gameast.Effect{sac,
		&gameast.Conditional{Condition: &gameast.Condition{Kind: "did_prior_action"}, Body: tok}}}
}

var tokenColorWords = map[string]string{"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G"}

// namedCreatureToken reads "create Marit Lage, a legendary 20/20 black
// Avatar creature token with flying and indestructible".
func namedCreatureToken(text string) *gameast.CreateToken {
	m := reNamedToken.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil {
		return nil
	}
	pw, _ := strconv.Atoi(m[3])
	tg, _ := strconv.Atoi(m[4])
	t := &gameast.CreateToken{Count: *gameast.NumInt(1), PT: &[2]int{pw, tg}, Legendary: m[2] != ""}
	for _, w := range strings.Fields(m[5]) {
		if c, ok := tokenColorWords[w]; ok {
			t.Color = append(t.Color, c)
		} else if w != "colorless" && w != "and" {
			t.Types = append(t.Types, w)
		}
	}
	if m[6] != "" {
		for _, k := range regexp.MustCompile(`,? and |, `).Split(m[6], -1) {
			if k = strings.TrimSpace(k); k != "" {
				t.Keywords = append(t.Keywords, k)
			}
		}
	}
	return t
}

// noCountersCache maps a card AST to its parsed "has no counters"
// triggers ([kind, body] pairs; nil for none), so the per-SBA scan is a
// map lookup per permanent.
var noCountersCache sync.Map

func noCountersTriggersOf(ast *gameast.CardAST) [][]string {
	if v, ok := noCountersCache.Load(ast); ok {
		return v.([][]string)
	}
	var out [][]string
	for _, ab := range ast.Abilities {
		raw := abilityRaw(ab)
		if !strings.Contains(raw, " has no ") {
			continue
		}
		if m := reNoCountersTrigger.FindStringSubmatch(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")); m != nil {
			out = append(out, m)
		}
	}
	noCountersCache.Store(ast, out)
	return out
}
