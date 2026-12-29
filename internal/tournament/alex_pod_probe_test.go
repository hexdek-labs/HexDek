package tournament

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/deckparser"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// alex_pod_probe_test.go stages single real cards in a four-player game. The
// helpers are shared with alex_pod_cards_test.go; TestPodProbe is a manual tool
// (POD_PROBE=<file with card names>) that prints what each card changes.

func podCard(t testing.TB, name string, owner int) *gameengine.Card {
	t.Helper()
	corpus, meta := loadCorpus(t)
	d, err := deckparser.ParseDeckReader(strings.NewReader("1 "+name+"\n1 Plains\nCOMMANDER: Nelly Borca, Impulsive Accuser\n"), corpus, meta)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	for _, c := range append(d.Library, d.CommanderCards...) {
		if c.Name == name || strings.HasPrefix(c.Name, name+" //") {
			c.Owner = owner
			return c
		}
	}
	t.Fatalf("card %q not built", name)
	return nil
}

func podPut(t testing.TB, gs *gameengine.GameState, seat int, name string) *gameengine.Permanent {
	t.Helper()
	p := &gameengine.Permanent{Card: podCard(t, name, seat), Controller: seat, Owner: seat,
		Flags: map[string]int{}, Counters: map[string]int{}}
	p.Timestamp = gs.NextTimestamp()
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	return p
}

func podGame(t testing.TB, seed int64) *gameengine.GameState {
	gs := gameengine.NewGameStateSeeded(4, seed, nil)
	gs.CommanderFormat = true
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 20, "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Life, s.StartingLife = 40, 40
		s.Hat = hat.NewYggdrasilHatWithNoise(nil, 0, 0)
		for k := 0; k < 20; k++ {
			s.Library = append(s.Library, podCard(t, []string{"Plains", "Sun Titan", "Forest", "Lightning Bolt"}[k%4], i))
		}
	}
	return gs
}

func podMana(gs *gameengine.GameState, seat int) {
	for _, c := range []string{"W", "U", "B", "R", "G"} {
		gameengine.AddMana(gs, gs.Seats[seat], c, 6, "probe")
	}
}

func podSnap(gs *gameengine.GameState) map[string]string {
	m := map[string]string{}
	for i, s := range gs.Seats {
		m[fmt.Sprintf("s%d", i)] = fmt.Sprintf("life %d hand %d lib %d gy %d ex %d", s.Life, len(s.Hand), len(s.Library), len(s.Graveyard), len(s.Exile))
		for _, p := range s.Battlefield {
			if p == nil || p.Card == nil {
				continue
			}
			var fl []string
			for k, v := range p.Flags {
				if v != 0 {
					fl = append(fl, fmt.Sprintf("%s=%d", k, v))
				}
			}
			sort.Strings(fl)
			att := ""
			if p.AttachedTo != nil {
				att = "@" + p.AttachedTo.Card.DisplayName()
			}
			m[fmt.Sprintf("s%d %s#%d", i, p.Card.DisplayName(), p.Timestamp)] = fmt.Sprintf("%d/%d tap=%v %v %v%s", gs.PowerOf(p), gs.ToughnessOf(p), p.Tapped, p.Counters, fl, att)
		}
	}
	return m
}

func podDiff(a, b map[string]string) string {
	var out []string
	for k, v := range b {
		if a[k] == "" {
			out = append(out, "+"+k+" "+v)
		} else if a[k] != v {
			out = append(out, k+": "+a[k]+" => "+v)
		}
	}
	for k := range a {
		if b[k] == "" {
			out = append(out, "-"+k)
		}
	}
	sort.Strings(out)
	return strings.Join(out, " ; ")
}

func TestPodProbe(t *testing.T) {
	path := os.Getenv("POD_PROBE")
	if path == "" {
		t.Skip("manual tool")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		podProbe(t, strings.TrimSpace(name))
	}
}

func podProbe(t *testing.T, name string) {
	fmt.Printf("\n### %s\n", name)
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("PANIC", r)
		}
	}()
	gs := podGame(t, 99)
	for _, n := range []string{"Risen Reef", "Gravecrawler", "Sol Ring", "Colossus Hammer", "Plains", "Swamp", "Forest", "Island", "Mountain"} {
		podPut(t, gs, 0, n)
	}
	for i := 1; i < 4; i++ {
		for _, n := range []string{"Wall of Omens", "Sun Titan", "Sol Ring", "Ghostly Prison", "Plains", "Forest"} {
			podPut(t, gs, i, n)
		}
		gs.Seats[i].Graveyard = append(gs.Seats[i].Graveyard, podCard(t, "Solemn Simulacrum", i), podCard(t, "Lightning Bolt", i))
		gs.Seats[i].Hand = append(gs.Seats[i].Hand, podCard(t, "Plains", i), podCard(t, "Sun Titan", i), podCard(t, "Sol Ring", i))
	}
	for _, n := range []string{"Avenger of Zendikar", "Lightning Bolt", "Forest", "Solemn Simulacrum", "Mind Stone"} {
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, podCard(t, n, 0))
	}
	c := podCard(t, name, 0)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, c, podCard(t, "Plains", 0), podCard(t, "Risen Reef", 0))
	step := func(label string, f func()) {
		before := podSnap(gs)
		n := len(gs.EventLog)
		f()
		drainStack(gs)
		gameengine.StateBasedActions(gs)
		drainStack(gs)
		var gaps []string
		for _, e := range gs.EventLog[n:] {
			if strings.Contains(e.Kind, "gap") || strings.Contains(e.Kind, "unhandled") || strings.Contains(e.Kind, "unknown") || strings.HasPrefix(e.Kind, "per_card_") && e.Kind != "per_card_handler" {
				gaps = append(gaps, fmt.Sprintf("%s:%v", e.Kind, e.Details))
			}
		}
		d := podDiff(before, podSnap(gs))
		if len(d) > 900 {
			d = d[:900] + "…"
		}
		fmt.Printf("- %s: %s\n", label, d)
		if len(gaps) > 0 {
			g := strings.Join(gaps, " | ")
			if len(g) > 300 {
				g = g[:300]
			}
			fmt.Println("    GAPS", g)
		}
	}
	podMana(gs, 0)
	if isLand(c) {
		step("enter", func() {
			gs.Seats[0].Hand = gs.Seats[0].Hand[1:]
			p := &gameengine.Permanent{Card: c, Controller: 0, Owner: 0, Flags: map[string]int{}, Counters: map[string]int{}, Timestamp: gs.NextTimestamp()}
			gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
			gameengine.FirePermanentETBTriggers(gs, p)
		})
	} else {
		step("cast", func() {
			if err := gameengine.CastSpell(gs, 0, c, nil); err != nil {
				fmt.Println("CAST ERROR", err)
			}
		})
	}
	find := func() *gameengine.Permanent {
		for _, p := range gs.Seats[0].Battlefield {
			if p != nil && p.Card == c {
				return p
			}
		}
		return nil
	}
	p := find()
	if p == nil {
		return
	}
	p.SummoningSick, p.Tapped = false, false
	for i := 0; i < 5 && p != nil; i++ {
		podMana(gs, 0)
		p.Tapped = false
		ok := false
		for _, o := range buildActivationOptions(gs, 0, "main") {
			if o.Permanent == p && o.Ability == i {
				ok = true
			}
		}
		if ok {
			step(fmt.Sprintf("activate[%d]", i), func() {
				if err := gameengine.ActivateAbility(gs, 0, p, i, nil); err != nil {
					fmt.Println("ACT ERROR", err)
				}
			})
			p = find()
		}
	}
	if p != nil {
		p.Tapped = false
		step("combat", func() { gameengine.CombatPhase(gs) })
	}
	step("endstep", func() {
		gs.Phase, gs.Step = "ending", "end_step"
		gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
	})
	step("upkeep", func() {
		gs.Turn += 4
		gs.Phase, gs.Step = "beginning", "upkeep"
		gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
	})
	if p = find(); p != nil {
		step("destroyed", func() { gameengine.DestroyPermanent(gs, p, nil) })
	}
}
