package tournament

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// podAttackHat swings with exactly one creature at seat 1.
type podAttackHat struct {
	*hat.YggdrasilHat
	only *gameengine.Permanent
}

func (h *podAttackHat) ChooseAttackers(_ *gameengine.GameState, _ int, legal []*gameengine.Permanent) []*gameengine.Permanent {
	for _, p := range legal {
		if p == h.only {
			return []*gameengine.Permanent{p}
		}
	}
	return nil
}
func (h *podAttackHat) ChooseAttackTarget(_ *gameengine.GameState, _ int, _ *gameengine.Permanent, _ []int) int {
	return 1
}

func podRaw(ab gameast.Ability) string {
	switch a := ab.(type) {
	case *gameast.Triggered:
		return a.Raw
	case *gameast.Activated:
		return a.Raw
	case *gameast.Static:
		return a.Raw
	}
	return ""
}

func podStage(t testing.TB) *gameengine.GameState {
	gs := podGame(t, 99)
	for i, s := range gs.Seats {
		s.Library = nil
		for k := 0; k < 30; k++ {
			s.Library = append(s.Library, podCard(t, []string{"Risen Reef", "Forest", "Lightning Bolt", "Plains", "Sun Titan", "Swamp"}[k%6], i))
		}
	}
	for _, n := range []string{"Risen Reef", "Gravecrawler", "Sol Ring", "Colossus Hammer", "Plains", "Swamp", "Forest", "Island", "Mountain", "Plains", "Forest", "Swamp"} {
		podPut(t, gs, 0, n)
	}
	for i := 1; i < 4; i++ {
		for _, n := range []string{"Wall of Omens", "Sun Titan", "Kishla Skimmer", "Sol Ring", "Duelist's Heritage", "Command Tower", "Plains", "Forest"} {
			p := podPut(t, gs, i, n)
			p.Tapped = p.IsCreature()
		}
		for _, n := range []string{"Solemn Simulacrum", "Lightning Bolt", "Sun Titan"} {
			gs.Seats[i].Graveyard = append(gs.Seats[i].Graveyard, podCard(t, n, i))
		}
		for _, n := range []string{"Plains", "Sun Titan", "Sol Ring", "Forest"} {
			gs.Seats[i].Hand = append(gs.Seats[i].Hand, podCard(t, n, i))
		}
	}
	for _, n := range []string{"Avenger of Zendikar", "Lightning Bolt", "Forest", "Solemn Simulacrum", "Mind Stone", "Colossus Hammer", "Gravecrawler"} {
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, podCard(t, n, 0))
	}
	for _, n := range []string{"Plains", "Risen Reef"} {
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, podCard(t, n, 0))
	}
	return gs
}

func podSnap2(gs *gameengine.GameState) map[string]string {
	m := podSnap(gs)
	for i, s := range gs.Seats {
		for _, p := range s.Battlefield {
			if p == nil || p.Card == nil {
				continue
			}
			k := fmt.Sprintf("s%d %s#%d", i, p.Card.DisplayName(), p.Timestamp)
			m[k] += fmt.Sprintf(" mods=%d granted=%v phased=%v marked=%d", len(p.Modifications), p.GrantedAbilities, p.PhasedOut, p.MarkedDamage)
		}
	}
	m["zfx"] = fmt.Sprintf("extraCombat=%d delayed=%d shields=%d gsflags=%v", len(gs.PendingExtraCombats), len(gs.DelayedTriggers), len(gs.PreventionShields), podFlags(gs))
	return m
}

// podFlags drops engine bookkeeping so that real changes stay visible.
func podFlags(gs *gameengine.GameState) string {
	var out []string
	for k, v := range gs.Flags {
		if v == 0 || strings.HasPrefix(k, "_") || strings.Contains(k, "depth") || strings.Contains(k, "census") {
			continue
		}
		out = append(out, fmt.Sprintf("%s:%d", k, v))
	}
	sort.Strings(out)
	return strings.Join(out, ",")
}

var (
	reEnter  = regexp.MustCompile(`^when(ever)? .*\benters\b`)
	reAttack = regexp.MustCompile(`^when(ever)? .*\battacks?\b`)
	reDamage = regexp.MustCompile(`^when(ever)? .*deals combat damage`)
	reDies   = regexp.MustCompile(`^when(ever)? .*\b(dies|leaves the battlefield)\b`)
	reUp     = regexp.MustCompile(`^at the beginning of (your|each|each player's) upkeep`)
	reEnd    = regexp.MustCompile(`^at the beginning of (your|each|the) end step`)
	reCombat = regexp.MustCompile(`^at the beginning of combat`)
)

func TestPodProbeAll(t *testing.T) {
	path := os.Getenv("POD_PROBE_ALL")
	if path == "" {
		t.Skip("manual tool")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		podProbe2(t, strings.TrimSpace(n))
	}
}

func podProbe2(t *testing.T, name string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s | PANIC %v\n", name, r)
		}
	}()
	c := podCard(t, name, 0)
	if c.AST == nil {
		fmt.Println(name, "| NO AST")
		return
	}
	say := func(label, text, d string) {
		if len(text) > 210 {
			text = text[:210]
		}
		if len(d) > 1500 {
			d = d[:1500]
		}
		fmt.Printf("%s | %s | %s | %s\n", name, label, text, d)
	}
	// run performs f on a fresh stage with the card in play and returns the
	// change it made, minus the card itself moving.
	run := func(inPlay bool, f func(gs *gameengine.GameState, p *gameengine.Permanent)) string {
		gs := podStage(t)
		cc := podCard(t, name, 0)
		var p *gameengine.Permanent
		if inPlay {
			p = &gameengine.Permanent{Card: cc, Controller: 0, Owner: 0, Flags: map[string]int{}, Counters: map[string]int{}, Timestamp: gs.NextTimestamp()}
			if p.IsAura() || p.IsEquipment() {
				p.AttachedTo = gs.Seats[0].Battlefield[0]
			}
			gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
			gameengine.StateBasedActions(gs)
		} else {
			gs.Seats[0].Hand = append(gs.Seats[0].Hand, cc)
		}
		podMana(gs, 0)
		b := podSnap2(gs)
		if p == nil {
			b["s0"] = fmt.Sprintf("life %d hand %d lib %d gy %d ex %d", 40, len(gs.Seats[0].Hand)-1, len(gs.Seats[0].Library), len(gs.Seats[0].Graveyard), 0)
		}
		f(gs, p)
		drainStack(gs)
		gameengine.StateBasedActions(gs)
		drainStack(gs)
		a := podSnap2(gs)
		var out []string
		for _, l := range strings.Split(podDiff(b, a), " ; ") {
			if l != "" && !strings.Contains(l, name) {
				out = append(out, l)
			}
		}
		return strings.Join(out, " ; ")
	}
	spell := false
	for _, ty := range c.Types {
		if ty == "instant" || ty == "sorcery" {
			spell = true
		}
	}
	if spell {
		d := run(false, func(gs *gameengine.GameState, _ *gameengine.Permanent) {
			if err := gameengine.CastSpell(gs, 0, gs.Seats[0].Hand[len(gs.Seats[0].Hand)-1], nil); err != nil {
				fmt.Println(name, "| CASTERR", err)
			}
		})
		var tx []string
		for _, ab := range c.AST.Abilities {
			tx = append(tx, podRaw(ab))
		}
		say("SPELL", strings.Join(tx, " // "), d)
		return
	}
	for i, ab := range c.AST.Abilities {
		tx := strings.ToLower(podRaw(ab))
		tx = strings.TrimPrefix(tx, "landfall - ")
		switch ab.(type) {
		case *gameast.Activated:
			if strings.Contains(tx, ": add ") {
				continue
			}
			d := run(true, func(gs *gameengine.GameState, p *gameengine.Permanent) {
				if err := gameengine.ActivateAbility(gs, 0, p, i, nil); err != nil {
					fmt.Println(name, "| ACTERR", i, err)
				}
			})
			say("ACTIVATE", tx, d)
		case *gameast.Triggered:
			switch {
			case reEnter.MatchString(tx):
				d := run(false, func(gs *gameengine.GameState, _ *gameengine.Permanent) {
					h := gs.Seats[0].Hand
					cc := h[len(h)-1]
					if isLand(cc) {
						gs.Seats[0].Hand = h[:len(h)-1]
						p := &gameengine.Permanent{Card: cc, Controller: 0, Owner: 0, Flags: map[string]int{}, Counters: map[string]int{}, Timestamp: gs.NextTimestamp()}
						gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
						gameengine.FirePermanentETBTriggers(gs, p)
					} else if err := gameengine.CastSpell(gs, 0, cc, nil); err != nil {
						fmt.Println(name, "| CASTERR", err)
					}
				})
				say("ENTER", tx, d)
			case reDies.MatchString(tx):
				say("DIES", tx, run(true, func(gs *gameengine.GameState, p *gameengine.Permanent) { gameengine.DestroyPermanent(gs, p, nil) }))
			case reAttack.MatchString(tx), reDamage.MatchString(tx), reCombat.MatchString(tx):
				say("COMBAT", tx, run(true, func(gs *gameengine.GameState, p *gameengine.Permanent) {
					w := p
					if !p.IsCreature() {
						w = gs.Seats[0].Battlefield[0]
					}
					gs.Seats[0].Hat = &podAttackHat{gs.Seats[0].Hat.(*hat.YggdrasilHat), w}
					gameengine.CombatPhase(gs)
				}))
			case reUp.MatchString(tx):
				say("UPKEEP", tx, run(true, func(gs *gameengine.GameState, _ *gameengine.Permanent) {
					gs.Phase, gs.Step = "beginning", "upkeep"
					gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
				}))
			case reEnd.MatchString(tx):
				say("ENDSTEP", tx, run(true, func(gs *gameengine.GameState, _ *gameengine.Permanent) {
					gs.Phase, gs.Step = "ending", "end_step"
					gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
				}))
			default:
				say("OTHER", tx, "")
			}
		}
	}
	if c.BaseToughness <= 0 {
		for _, ty := range c.Types {
			if ty == "creature" {
				gs := podStage(t)
				p := podPut(t, gs, 0, name)
				say("ZEROBODY", "toughness 0 base", fmt.Sprintf("%d/%d", gs.PowerOf(p), gs.ToughnessOf(p)))
			}
		}
	}
}
