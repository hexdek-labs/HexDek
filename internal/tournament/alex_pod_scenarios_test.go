package tournament

import (
	"fmt"
	"os"
	"strings"
	"testing"

	ge "github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// One staged situation per pod card that once misbehaved, with the result its
// printed text demands. POD_SCENARIOS=1 also prints the passing ones.

type podScene struct {
	*testing.T
	gs *ge.GameState
}

// put places a card and runs the same registration an entering permanent gets.
func (s podScene) put(seat int, n string) *ge.Permanent {
	p := podPut(s.T, s.gs, seat, n)
	ge.RegisterContinuousEffectsForPermanent(s.gs, p)
	ge.RegisterReplacementsForPermanent(s.gs, p)
	s.gs.InvalidateCharacteristicsCache()
	return p
}
func (s podScene) lib(seat int, names ...string) {
	s.gs.Seats[seat].Library = nil
	for i := 0; i < 20; i++ {
		s.gs.Seats[seat].Library = append(s.gs.Seats[seat].Library, podCard(s.T, names[i%len(names)], seat))
	}
}
func (s podScene) gy(seat int, names ...string) {
	for _, n := range names {
		s.gs.Seats[seat].Graveyard = append(s.gs.Seats[seat].Graveyard, podCard(s.T, n, seat))
	}
}
func (s podScene) hand(seat int, names ...string) {
	for _, n := range names {
		s.gs.Seats[seat].Hand = append(s.gs.Seats[seat].Hand, podCard(s.T, n, seat))
	}
}
func (s podScene) settle() {
	drainStack(s.gs)
	ge.StateBasedActions(s.gs)
	drainStack(s.gs)
}
func (s podScene) cast(n string) *ge.Card {
	c := podCard(s.T, n, 0)
	s.gs.Seats[0].Hand = append(s.gs.Seats[0].Hand, c)
	podMana(s.gs, 0)
	if err := ge.CastSpell(s.gs, 0, c, nil); err != nil {
		fmt.Printf("   (cast %s: %v)\n", n, err)
	}
	s.settle()
	return c
}
func (s podScene) act(p *ge.Permanent, i int) {
	podMana(s.gs, 0)
	if err := ge.ActivateAbility(s.gs, 0, p, i, nil); err != nil {
		fmt.Printf("   (activate %s %d: %v)\n", p.Card.DisplayName(), i, err)
	}
	s.settle()
}
func (s podScene) kill(p *ge.Permanent) { ge.DestroyPermanent(s.gs, p, nil); s.settle() }
func (s podScene) step(phase, step string) {
	s.gs.Phase, s.gs.Step = phase, step
	ge.FirePhaseTriggers(s.gs, phase, step)
	s.settle()
}
func (s podScene) swing(p *ge.Permanent) {
	podMana(s.gs, 0)
	s.gs.Seats[0].Hat = &podAttackHat{hat.NewYggdrasilHatWithNoise(nil, 0, 0), p}
	ge.CombatPhase(s.gs)
	s.settle()
}
func (s podScene) find(seat int, n string) *ge.Permanent { return podFind(s.gs, seat, n) }
func (s podScene) count(seat int, part string) (n int) {
	for _, p := range s.gs.Seats[seat].Battlefield {
		if p != nil && strings.Contains(strings.ToLower(p.Card.DisplayName()), strings.ToLower(part)) {
			n++
		}
	}
	return
}
func (s podScene) on(p *ge.Permanent) bool {
	for _, st := range s.gs.Seats {
		for _, q := range st.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}
func (s podScene) in(cards []*ge.Card, n string) bool {
	for _, c := range cards {
		if c != nil && c.DisplayName() == n {
			return true
		}
	}
	return false
}
func (s podScene) mainPhase() {
	for i := 0; i < 15; i++ {
		s.put(0, []string{"Plains", "Island", "Swamp", "Mountain", "Forest"}[i%5])
	}
	s.gs.Phase, s.gs.Step = "main", "precombat_main"
	runMainPhase(s.gs, 0, true)
	s.settle()
}

var podNoise = map[string]bool{"add_mana": true, "priority_pass": true, "trigger_evaluated": true, "stack_push": true, "zone_change": true, "pay_mana": true, "pool_drain": true, "phase_step": true, "triggers_ordered": true, "enter_battlefield": true, "triggered_ability": true, "cast": true, "resolve": true, "hat_decision_block": true, "stack_resolve": true, "blockers": true, "declare_attackers": true, "commit_crime": true, "sba_704_5g": true, "play_land": true}

// podTail prints the telling part of the log of a failed scene.
func podTail(gs *ge.GameState) {
	var out []string
	for _, e := range gs.EventLog {
		if !podNoise[e.Kind] {
			d := fmt.Sprint(e.Details)
			if len(d) > 150 {
				d = d[:150]
			}
			out = append(out, fmt.Sprintf("      %s s%d %s %d %s", e.Kind, e.Seat, e.Source, e.Amount, d))
		}
	}
	if len(out) > 5 {
		out = out[len(out)-5:]
	}
	fmt.Println(strings.Join(out, "\n"))
}

func TestPodScenarios(t *testing.T) {
	check := func(name string, f func(s podScene) bool) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("PANIC %s: %v", name, r)
			}
		}()
		s := podScene{t, podGame(t, 11)}
		r := "BROKEN"
		if f(s) {
			r = "OK    "
		}
		if r == "BROKEN" || os.Getenv("POD_SCENARIOS") != "" {
			fmt.Printf("%s %s\n", r, name)
		}
		if r == "BROKEN" {
			t.Errorf("%s", name)
			podTail(s.gs)
		}
	}
	st := func(s podScene, i int) *ge.Seat { return s.gs.Seats[i] }

	check("CONTROL main phase casts from hand", func(s podScene) bool { s.hand(0, "Sun Titan"); s.mainPhase(); return s.find(0, "Sun Titan") != nil })
	check("CONTROL main phase casts flashback", func(s podScene) bool {
		s.gy(0, "Faithless Looting")
		s.mainPhase()
		return !s.in(st(s, 0).Graveyard, "Faithless Looting")
	})
	check("CONTROL lord effect applies", func(s podScene) bool {
		s.put(0, "Incandescent Soulstoke")
		return s.gs.PowerOf(s.put(0, "Risen Reef")) == 2
	})
	check("CONTROL combat damage", func(s podScene) bool { s.swing(s.put(0, "Sun Titan")); return st(s, 1).Life == 34 })
	check("Risen Reef: land on top goes to battlefield", func(s podScene) bool { s.lib(0, "Forest"); s.cast("Risen Reef"); return s.count(0, "Forest") == 1 })
	check("Risen Reef: other card goes to hand", func(s podScene) bool {
		s.lib(0, "Lightning Bolt")
		s.cast("Risen Reef")
		return len(st(s, 0).Hand) == 1
	})
	check("Risen Reef: another Elemental entering", func(s podScene) bool {
		s.lib(0, "Forest")
		s.put(0, "Risen Reef")
		s.cast("Ingot Chewer")
		return s.count(0, "Forest") == 1
	})
	check("Armory Automaton: attaches equipment", func(s podScene) bool {
		h := s.put(0, "Colossus Hammer")
		s.cast("Armory Automaton")
		return h.AttachedTo != nil
	})
	check("Clever Concealment: phases out own permanents", func(s podScene) bool {
		p := s.put(0, "Sun Titan")
		s.cast("Clever Concealment")
		return p.PhasedOut || !s.on(p)
	})
	check("Cloud's Limit Break: destroys tapped creature", func(s podScene) bool {
		p := s.put(1, "Sun Titan")
		p.Tapped = true
		s.cast("Cloud's Limit Break")
		return !s.on(p)
	})
	check("Furious Rise: exiles a card at end step", func(s podScene) bool {
		s.put(0, "Furious Rise")
		s.put(0, "Sun Titan")
		s.step("ending", "end")
		return len(st(s, 0).Exile) == 1
	})
	check("Heidegger: soldiers at end step", func(s podScene) bool {
		s.put(0, "Heidegger, Shinra Executive")
		for i := 1; i < 4; i++ {
			s.put(i, "Sun Titan")
			s.put(i, "Sun Titan")
		}
		s.step("ending", "end")
		return s.count(0, "Soldier") >= 3
	})
	check("Hero's Blade: attaches to legendary", func(s podScene) bool {
		h := s.put(0, "Hero's Blade")
		s.cast("Anya, Merciless Angel")
		return h.AttachedTo != nil
	})
	check("Lifestream's Blessing: draws greatest power", func(s podScene) bool {
		s.put(0, "Sun Titan")
		s.cast("Lifestream's Blessing")
		return len(st(s, 0).Hand) == 6
	})
	check("Puresteel Paladin: draws for equipment", func(s podScene) bool {
		s.put(0, "Puresteel Paladin")
		s.cast("Colossus Hammer")
		return len(st(s, 0).Hand) == 1
	})
	check("Ultimate Magic: Holy: indestructible", func(s podScene) bool {
		p := s.put(0, "Sun Titan")
		s.cast("Ultimate Magic: Holy")
		s.kill(p)
		return s.on(p)
	})
	check("Zack Fair: protects a creature", func(s podScene) bool {
		p, z := s.put(0, "Sun Titan"), s.put(0, "Zack Fair")
		z.Counters["+1/+1"] = 1
		s.act(z, 1)
		s.kill(p)
		return s.on(p)
	})
	check("Dispatch: exiles with metalcraft", func(s podScene) bool {
		for i := 0; i < 3; i++ {
			s.put(0, "Sol Ring")
		}
		p := s.put(1, "Sun Titan")
		s.cast("Dispatch")
		return !s.on(p)
	})
	check("Bronze Guardian: power = artifacts", func(s podScene) bool {
		s.put(0, "Sol Ring")
		p := s.put(0, "Bronze Guardian")
		return s.gs.PowerOf(p) == 2 && s.gs.ToughnessOf(p) == 5
	})
	check("Shatter the Sky: destroys all creatures", func(s podScene) bool { p := s.put(1, "Sun Titan"); s.cast("Shatter the Sky"); return !s.on(p) })
	check("Yuffie: takes an artifact, not a creature", func(s podScene) bool {
		w, r := s.put(1, "Wall of Omens"), s.put(1, "Sol Ring")
		s.cast("Yuffie, Materia Hunter")
		return w.Controller == 1 && r.Controller == 0
	})
	check("Tifa: untap and extra combat", func(s podScene) bool {
		s.put(0, "Tifa, Martial Artist")
		p := s.put(0, "Impulsivity")
		n := s.gs.Flags["combat_phases_this_turn"]
		s.swing(p)
		return !p.Tapped && (len(s.gs.PendingExtraCombats) > 0 || s.gs.Flags["combat_phases_this_turn"] > n+1)
	})

	check("Impulsivity: casts from graveyard", func(s podScene) bool { s.gy(0, "Harmonize"); s.cast("Impulsivity"); return len(st(s, 0).Hand) == 3 })
	check("Cavalier of Thorns: enter", func(s podScene) bool {
		s.lib(0, "Forest", "Sun Titan")
		s.cast("Cavalier of Thorns")
		return s.count(0, "Forest") == 1 && len(st(s, 0).Graveyard) == 4
	})
	check("Cavalier of Thorns: dies", func(s podScene) bool {
		s.gy(0, "Sun Titan")
		s.lib(0, "Forest")
		s.kill(s.put(0, "Cavalier of Thorns"))
		return len(st(s, 0).Library) == 21
	})
	check("Endurance: empties a graveyard", func(s podScene) bool {
		s.gy(1, "Sun Titan", "Sol Ring")
		s.cast("Endurance")
		return len(st(s, 1).Graveyard) == 0
	})
	check("Greenwarden: enter", func(s podScene) bool {
		s.gy(0, "Sun Titan")
		s.cast("Greenwarden of Murasa")
		return len(st(s, 0).Hand) == 1
	})
	check("Greenwarden: dies", func(s podScene) bool {
		s.gy(0, "Sun Titan")
		s.kill(s.put(0, "Greenwarden of Murasa"))
		return len(st(s, 0).Hand) == 1
	})
	check("Horde of Notions: plays Elemental from graveyard", func(s podScene) bool {
		s.gy(0, "Mulldrifter")
		s.act(s.put(0, "Horde of Notions"), 3)
		return s.find(0, "Mulldrifter") != nil
	})
	check("Selvala: draw for biggest creature", func(s podScene) bool {
		s.put(0, "Selvala, Heart of the Wilds")
		s.cast("Sun Titan")
		return len(st(s, 0).Hand) == 1
	})
	check("Slithermuse: draws difference", func(s podScene) bool {
		s.hand(1, "Plains", "Plains", "Plains", "Plains")
		s.kill(s.put(0, "Slithermuse"))
		return len(st(s, 0).Hand) == 4
	})
	check("Garruk's Uprising: both draws", func(s podScene) bool {
		s.put(0, "Sun Titan")
		s.cast("Garruk's Uprising")
		a := len(st(s, 0).Hand)
		s.cast("Sun Titan")
		return a == 1 && len(st(s, 0).Hand) == 2
	})
	check("Garruk's Uprising: trample", func(s podScene) bool {
		p := s.put(0, "Sun Titan")
		s.put(0, "Garruk's Uprising")
		return s.gs.HasKeywordOf(p, "trample")
	})
	check("Kindred Summons: puts creatures in", func(s podScene) bool {
		s.put(0, "Mulldrifter")
		s.lib(0, "Mulldrifter", "Forest")
		s.cast("Kindred Summons")
		return s.count(0, "Mulldrifter") == 2
	})
	check("Raging Ravine: becomes a creature", func(s podScene) bool {
		p := s.put(0, "Raging Ravine")
		s.act(p, 2)
		return p.IsCreature() && s.gs.PowerOf(p) == 3
	})
	check("Needle Spires: becomes a creature", func(s podScene) bool {
		p := s.put(0, "Needle Spires")
		s.act(p, 2)
		return p.IsCreature() && s.gs.PowerOf(p) == 2
	})
	check("Subterfuge: flying", func(s podScene) bool {
		p := s.put(0, "Sun Titan")
		s.cast("Subterfuge")
		return s.gs.HasKeywordOf(p, "flying") || s.gs.HasKeywordOf(s.find(0, "Subterfuge"), "flying")
	})
	check("Foundation Breaker: destroys artifact", func(s podScene) bool { p := s.put(1, "Sol Ring"); s.cast("Foundation Breaker"); return !s.on(p) })
	check("Faeburrow Elder: survives and has power", func(s podScene) bool {
		s.cast("Faeburrow Elder")
		p := s.find(0, "Faeburrow Elder")
		return p != nil && s.gs.PowerOf(p) == 2
	})
	check("Mass of Mysteries: myriad copies", func(s podScene) bool {
		s.put(0, "Mass of Mysteries")
		p := s.put(0, "Shriekmaw")
		s.swing(p)
		return s.gs.Seats[2].Life < 40 && s.gs.Seats[3].Life < 40
	})
	check("Muldrotha: casts from graveyard", func(s podScene) bool {
		s.put(0, "Muldrotha, the Gravetide")
		s.gy(0, "Sol Ring")
		s.mainPhase()
		return s.find(0, "Sol Ring") != nil
	})
	check("Realmwalker: casts from library top", func(s podScene) bool {
		s.lib(0, "Mulldrifter")
		s.cast("Realmwalker")
		s.mainPhase()
		return s.find(0, "Mulldrifter") != nil
	})
	check("Ashling: copy on sacrifice", func(s podScene) bool {
		s.put(0, "Ashling, the Limitless")
		p := s.put(0, "Mulldrifter")
		ge.SacrificePermanent(s.gs, p, "test")
		s.settle()
		return s.count(0, "Mulldrifter") == 1
	})

	check("Hot Pursuit: suspects and goads", func(s podScene) bool {
		p := s.put(1, "Sun Titan")
		s.cast("Hot Pursuit")
		return ge.IsSuspected(p) && ge.IsGoaded(p, s.gs.Turn)
	})
	check("Hot Pursuit: steals when two are out", func(s podScene) bool {
		s.put(0, "Hot Pursuit")
		p := s.put(1, "Sun Titan")
		ge.GoadCreature(s.gs, 0, p)
		st(s, 2).Lost, st(s, 3).Lost = true, true
		ge.CombatPhase(s.gs)
		return p.Controller == 0
	})
	check("Immortal Obligation: returns goaded creature", func(s podScene) bool {
		s.gy(1, "Sun Titan")
		s.cast("Immortal Obligation")
		p := s.find(1, "Sun Titan")
		return p != nil && ge.IsGoaded(p, s.gs.Turn)
	})
	check("Tome of Legends: page counter", func(s podScene) bool {
		s.cast("Tome of Legends")
		return s.find(0, "Tome of Legends").Counters["page"] == 1
	})
	check("Bloodthirsty Blade: goads", func(s podScene) bool {
		p := s.put(1, "Sun Titan")
		b := s.put(0, "Bloodthirsty Blade")
		s.act(b, 1)
		return b.AttachedTo == p && s.gs.PowerOf(p) == 8 && ge.IsGoaded(p, s.gs.Turn)
	})
	check("Mob Verdict: damage or cards", func(s podScene) bool {
		s.cast("Mob Verdict")
		return st(s, 1).Life+st(s, 2).Life+st(s, 3).Life < 120 || len(st(s, 0).Hand) > 0
	})
	check("Prisoner's Dilemma: damage", func(s podScene) bool {
		s.cast("Prisoner's Dilemma")
		return st(s, 1).Life+st(s, 2).Life+st(s, 3).Life < 120
	})
	check("Spectacular Showdown: counter and goad", func(s podScene) bool {
		p := s.put(1, "Sun Titan")
		s.cast("Spectacular Showdown")
		return ge.IsGoaded(p, s.gs.Turn) && len(p.Counters) > 0
	})
	check("Throne of the High City: monarch", func(s podScene) bool { s.act(s.put(0, "Throne of the High City"), 1); return ge.IsMonarch(s.gs, 0) })
	check("Boros Reckoner: damage passed on", func(s podScene) bool {
		r, p := s.put(0, "Boros Reckoner"), s.put(1, "Wall of Omens")
		ge.DealDamageByPermanent(s.gs, p, r, 2)
		s.settle()
		return st(s, 1).Life+st(s, 2).Life+st(s, 3).Life == 118 || p.MarkedDamage == 2
	})
	check("Brash Taunter: damage passed on", func(s podScene) bool {
		r, p := s.put(0, "Brash Taunter"), s.put(1, "Wall of Omens")
		ge.DealDamageByPermanent(s.gs, p, r, 5)
		s.settle()
		return st(s, 1).Life+st(s, 2).Life+st(s, 3).Life == 115
	})
	check("Brash Taunter: fights", func(s podScene) bool {
		r := s.put(0, "Brash Taunter")
		s.put(1, "Sun Titan")
		s.act(r, 2)
		return st(s, 1).Life+st(s, 2).Life+st(s, 3).Life == 114
	})
	check("Gideon's Sacrifice: redirects damage", func(s podScene) bool {
		p := s.put(0, "Sun Titan")
		s.cast("Gideon's Sacrifice")
		ge.DealDamage(s.gs, 0, 3, "x")
		return st(s, 0).Life == 40 && p.MarkedDamage == 3
	})
	check("Havoc Eater: goads three, gets counters", func(s podScene) bool {
		for i := 1; i < 4; i++ {
			s.put(i, "Sun Titan")
		}
		s.cast("Havoc Eater")
		return s.gs.PowerOf(s.find(0, "Havoc Eater")) >= 20
	})
	check("Myriad Landscape: two lands", func(s podScene) bool {
		p := s.put(0, "Myriad Landscape")
		s.lib(0, "Plains")
		s.act(p, 2)
		return s.count(0, "Plains") == 2
	})
	check("Etali: free spells", func(s podScene) bool {
		p := s.put(0, "Etali, Primal Storm")
		for i := 0; i < 4; i++ {
			s.lib(i, "Harmonize")
		}
		s.swing(p)
		n := 0
		for _, e := range s.gs.EventLog {
			if e.Kind == "cast" || e.Kind == "free_cast" {
				n++
			}
		}
		return n >= 3 || len(st(s, 0).Hand) >= 3 || len(s.gs.ZoneCastGrants) >= 3
	})
	check("Rite of the Raging Storm: token each upkeep", func(s podScene) bool {
		s.put(0, "Rite of the Raging Storm")
		s.step("beginning", "upkeep")
		return s.count(0, "Lightning Rager") == 1
	})
	check("Anya: bonus at low life", func(s podScene) bool {
		p := s.put(0, "Anya, Merciless Angel")
		st(s, 1).Life = 10
		s.gs.InvalidateCharacteristicsCache()
		return s.gs.PowerOf(p) == 7
	})
	check("Duelist's Heritage: double strike", func(s podScene) bool {
		s.put(0, "Duelist's Heritage")
		s.swing(s.put(0, "Sun Titan"))
		return st(s, 1).Life == 28
	})
	check("Curse of Opulence: gold", func(s podScene) bool {
		s.cast("Curse of Opulence")
		c := s.find(0, "Curse of Opulence")
		c.Flags["attached_player_seat"] = 2
		s.swing(s.put(0, "Wall of Omens"))
		s.swing(s.put(0, "Sun Titan"))
		return s.count(0, "Gold") > 0
	})
	check("Vengeful Ancestor: goads on enter", func(s podScene) bool {
		p := s.put(1, "Sun Titan")
		s.cast("Vengeful Ancestor")
		return ge.IsGoaded(p, s.gs.Turn)
	})
	check("Sun Titan: must not return a 7-drop", func(s podScene) bool {
		s.gy(0, "Avenger of Zendikar")
		s.cast("Sun Titan")
		return s.find(0, "Avenger of Zendikar") == nil
	})
	check("Sevinne's Reclamation: must not return a 7-drop", func(s podScene) bool {
		s.gy(0, "Avenger of Zendikar")
		s.cast("Sevinne's Reclamation")
		return s.find(0, "Avenger of Zendikar") == nil
	})
	check("Stalking Leonin: only an attacker", func(s podScene) bool {
		p := s.put(1, "Sun Titan")
		s.act(s.put(0, "Stalking Leonin"), 1)
		return s.on(p)
	})
	check("Soul Snare: only an attacker", func(s podScene) bool { p := s.put(1, "Sun Titan"); s.act(s.put(0, "Soul Snare"), 0); return s.on(p) })

	check("Monstrosity of the Lake: taps opponents", func(s podScene) bool {
		p := s.put(1, "Sun Titan")
		podMana(s.gs, 0)
		s.cast("Monstrosity of the Lake")
		return p.Tapped
	})
	check("Shelob: exiles dying creature", func(s podScene) bool {
		s.put(0, "Shelob, Dread Weaver")
		s.kill(s.put(1, "Sun Titan"))
		return len(st(s, 1).Exile) == 1
	})
	check("Shelob: steals exiled creature", func(s podScene) bool {
		p := s.put(0, "Shelob, Dread Weaver")
		s.kill(s.put(1, "Wall of Omens"))
		s.act(p, 3)
		return s.count(0, "Wall of Omens") == 1
	})
	check("Balrog: exiles creatures when it dies", func(s podScene) bool {
		p := s.put(1, "Sun Titan")
		s.kill(s.put(0, "The Balrog of Moria"))
		return !s.on(p)
	})
	check("Goblin Dark-Dwellers: recasts", func(s podScene) bool {
		s.gy(0, "Night's Whisper")
		s.cast("Goblin Dark-Dwellers")
		return len(st(s, 0).Hand) == 2
	})
	check("Grishnakh: amass 2", func(s podScene) bool {
		s.cast("Grishnákh, Brash Instigator")
		for _, p := range st(s, 0).Battlefield {
			if p.Counters["+1/+1"] == 2 {
				return true
			}
		}
		return false
	})
	check("Treason of Isengard: amass 2", func(s podScene) bool {
		s.cast("Treason of Isengard")
		for _, p := range st(s, 0).Battlefield {
			if p.Counters["+1/+1"] == 2 {
				return true
			}
		}
		return false
	})
	check("Summons of Saruman: amass X", func(s podScene) bool { s.cast("Summons of Saruman"); return s.count(0, "Army") == 1 })
	check("Saruman: amass on noncreature spell", func(s podScene) bool {
		s.put(0, "Saruman, the White Hand")
		s.cast("Harmonize")
		return s.count(0, "Army") == 1
	})
	check("Revenge of Ravens: drain attacker", func(s podScene) bool {
		s.put(1, "Revenge of Ravens")
		s.swing(s.put(0, "Sun Titan"))
		return st(s, 0).Life == 39 && st(s, 1).Life == 35
	})

	check("Setzer: makes The Blackjack", func(s podScene) bool { s.cast("Setzer, Wandering Gambler"); return s.count(0, "Blackjack") == 1 })
	check("Strago and Relm: exiles from library", func(s podScene) bool {
		s.lib(1, "Sun Titan")
		s.act(s.put(0, "Strago and Relm"), 0)
		return s.find(0, "Sun Titan") != nil
	})
	check("Falcon: returns itself", func(s podScene) bool {
		s.gy(0, "The Falcon, Airship Restored")
		s.mainPhase()
		return s.find(0, "The Falcon, Airship Restored") != nil
	})
	check("Snort: 5 damage / new hands", func(s podScene) bool {
		s.lib(0, "Forest")
		s.hand(1, "Plains")
		s.hand(0, "Plains")
		s.cast("Snort")
		return len(st(s, 0).Hand) == 5 || st(s, 1).Life == 35
	})
	check("Flayer: damage when returned", func(s podScene) bool {
		s.kill(s.put(0, "Flayer of the Hatebound"))
		return st(s, 1).Life+st(s, 2).Life+st(s, 3).Life < 120
	})
	check("Combustible Gearhulk: cards or damage", func(s podScene) bool {
		s.cast("Combustible Gearhulk")
		return len(st(s, 0).Hand) == 3 || len(st(s, 0).Graveyard) == 3
	})
	check("Ruin Grinder: draws seven", func(s podScene) bool {
		s.hand(0, "Plains")
		s.kill(s.put(0, "Ruin Grinder"))
		return len(st(s, 0).Hand) == 7
	})
	check("Rise of the Dark Realms: takes all creatures", func(s podScene) bool {
		s.gy(1, "Sun Titan")
		s.gy(0, "Wall of Omens")
		s.cast("Rise of the Dark Realms")
		return s.find(0, "Sun Titan") != nil
	})
	check("Kefka: casts from graveyards", func(s podScene) bool {
		s.put(0, "Kefka, Dancing Mad")
		s.gy(1, "Harmonize")
		s.gy(2, "Harmonize")
		s.gy(3, "Harmonize")
		s.step("ending", "end")
		return len(st(s, 0).Hand) > 0
	})
	check("Banon: casts milled creature", func(s podScene) bool {
		s.put(0, "Banon, the Returners' Leader")
		s.lib(0, "Wall of Omens")
		s.gy(0, "Wall of Omens")
		ge.MillBatch(s.gs, []int{0}, 1, nil)
		s.mainPhase()
		return s.find(0, "Wall of Omens") != nil
	})
	check("General Leo: must not return a 7-drop", func(s podScene) bool {
		s.gy(0, "Avenger of Zendikar")
		s.cast("General Leo Cristophe")
		return s.find(0, "Avenger of Zendikar") == nil
	})
	check("Phoenix Down: must not return a 7-drop", func(s podScene) bool {
		s.gy(0, "Avenger of Zendikar")
		s.act(s.put(0, "Phoenix Down"), 0)
		return s.find(0, "Avenger of Zendikar") == nil
	})
	check("Terra: returns a small creature", func(s podScene) bool {
		s.gy(0, "Wall of Omens")
		s.put(0, "Swamp")
		s.put(0, "Plains")
		s.swing(s.put(0, "Terra, Herald of Hope"))
		return s.find(0, "Wall of Omens") != nil
	})

	sauronReturns := func(s podScene) bool {
		// One reanimated creature with its enters trigger, and one Orc Army 5/5.
		army := s.find(0, "Orc Army")
		return army != nil && s.gs.PowerOf(army) == 5 && s.count(0, "Siege-Gang Commander") == 1 &&
			s.count(0, "Goblin") == 3 && len(st(s, 0).Library) == 15 && s.find(0, "Sauron, Lord of the Rings") != nil
	}
	check("Sauron: cast trigger from hand", func(s podScene) bool {
		s.lib(0, "Swamp")
		s.gy(0, "Siege-Gang Commander")
		s.cast("Sauron, Lord of the Rings")
		return sauronReturns(s)
	})
	check("Sauron: cast trigger from the command zone", func(s podScene) bool {
		s.lib(0, "Swamp")
		s.gy(0, "Siege-Gang Commander")
		c := podCard(s.T, "Sauron, Lord of the Rings", 0)
		s.gs.CommanderFormat = true
		st(s, 0).CommanderNames = []string{c.DisplayName()}
		st(s, 0).CommandZone = []*ge.Card{c}
		podMana(s.gs, 0)
		if err := ge.CastCommanderFromCommandZone(s.gs, 0, c.DisplayName(), 8); err != nil {
			fmt.Printf("   (%v)\n", err)
		}
		s.settle()
		return sauronReturns(s)
	})

	check("Dauthi Voidwalker: plays exiled card", func(s podScene) bool {
		v := s.put(0, "Dauthi Voidwalker")
		s.kill(s.put(1, "Sun Titan"))
		s.act(v, 2)
		s.mainPhase()
		return s.find(0, "Sun Titan") != nil
	})
	check("Conduit of Worlds: land from graveyard", func(s podScene) bool {
		s.put(0, "Conduit of Worlds")
		s.gy(0, "Forest")
		s.mainPhase()
		return !s.in(st(s, 0).Graveyard, "Forest")
	})
	check("Conduit of Worlds: casts from graveyard", func(s podScene) bool {
		p := s.put(0, "Conduit of Worlds")
		s.gy(0, "Sun Titan")
		s.act(p, 1)
		s.mainPhase()
		return s.find(0, "Sun Titan") != nil
	})
	check("River Kelpie: draws", func(s podScene) bool {
		s.put(0, "River Kelpie")
		s.gy(0, "Sun Titan")
		s.cast("Reanimate")
		return len(st(s, 0).Hand) == 1
	})
	check("Lethal Scheme: destroys", func(s podScene) bool { p := s.put(1, "Sun Titan"); s.cast("Lethal Scheme"); return !s.on(p) })
	check("Kotis: casts from graveyard", func(s podScene) bool {
		s.put(0, "Kotis, Sibsig Champion")
		s.gy(0, "Sun Titan", "Plains", "Plains", "Plains")
		s.mainPhase()
		return s.find(0, "Sun Titan") != nil
	})
	check("Gravecrawler: recast", func(s podScene) bool {
		s.put(0, "Gravecrawler")
		s.gy(0, "Gravecrawler")
		s.mainPhase()
		return s.count(0, "Gravecrawler") == 2
	})
	check("Reassembling Skeleton: returns", func(s podScene) bool {
		s.gy(0, "Reassembling Skeleton")
		s.mainPhase()
		return s.find(0, "Reassembling Skeleton") != nil
	})
	check("Multani: returns to hand", func(s podScene) bool {
		s.gy(0, "Multani, Yavimaya's Avatar")
		s.put(0, "Forest")
		s.put(0, "Forest")
		s.mainPhase()
		return !s.in(st(s, 0).Graveyard, "Multani, Yavimaya's Avatar")
	})
	check("Afterlife from the Loam: takes creatures", func(s podScene) bool {
		s.gy(1, "Sun Titan")
		s.gy(0, "Sun Titan", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains")
		s.cast("Afterlife from the Loam")
		return s.count(0, "Sun Titan") >= 2
	})
	check("Teval's Judgment: triggers", func(s podScene) bool {
		s.put(0, "Teval's Judgment")
		s.gy(0, "Sun Titan")
		s.cast("Reanimate")
		return len(st(s, 0).Hand) == 1 || s.count(0, "Treasure")+s.count(0, "Zombie Druid") > 0
	})
	check("Casualties of War: hits several types", func(s podScene) bool {
		a, b := s.put(1, "Sol Ring"), s.put(1, "Sun Titan")
		s.cast("Casualties of War")
		return !s.on(a) && !s.on(b)
	})

	check("Evoke: cast for its evoke cost when the full cost is out of reach", func(s podScene) bool {
		s.hand(0, "Mulldrifter")
		for i := 0; i < 3; i++ {
			s.put(0, "Island")
		}
		s.gs.Phase, s.gs.Step = "main", "precombat_main"
		runMainPhase(s.gs, 0, true)
		s.settle()
		return len(st(s, 0).Hand) == 2 && s.in(st(s, 0).Graveyard, "Mulldrifter")
	})
	check("Ashling: evoke {4} gives a copy", func(s podScene) bool {
		s.put(0, "Ashling, the Limitless")
		s.hand(0, "Mulldrifter")
		s.mainPhase()
		return s.count(0, "Mulldrifter") == 1
	})
	check("Encore: a copy per opponent", func(s podScene) bool {
		s.gy(0, "Impulsivity")
		s.mainPhase()
		return s.count(0, "Impulsivity") == 3
	})
	check("Vehicle: crewed and attacks as a creature", func(s podScene) bool {
		v := s.put(0, "The Falcon, Airship Restored")
		s.put(0, "Sun Titan").SummoningSick = true
		s.mainPhase()
		return v.IsCreature()
	})
	check("Setzer: The Blackjack can be crewed", func(s podScene) bool {
		s.cast("Setzer, Wandering Gambler")
		b := s.find(0, "The Blackjack")
		b.SummoningSick = false
		s.mainPhase()
		return s.gs.IsCreatureOf(b) && s.gs.HasKeywordOf(b, "flying") && s.gs.PowerOf(b) == 3
	})
	check("Muldrotha: one spell of each type a turn, and a land", func(s podScene) bool {
		s.put(0, "Muldrotha, the Gravetide")
		s.gy(0, "Sol Ring", "Arcane Signet", "Wall of Omens", "Island")
		s.mainPhase()
		gy := 0
		for _, c := range st(s, 0).Graveyard {
			if c.DisplayName() == "Sol Ring" || c.DisplayName() == "Arcane Signet" {
				gy++
			}
		}
		return gy == 1 && s.find(0, "Wall of Omens") != nil && !s.in(st(s, 0).Graveyard, "Island")
	})
	check("Kotis: only one a turn, exiling three", func(s podScene) bool {
		s.put(0, "Kotis, Sibsig Champion")
		s.gy(0, "Sun Titan", "Wall of Omens", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains")
		s.mainPhase()
		return s.count(0, "Sun Titan")+s.count(0, "Wall of Omens") == 1 && len(st(s, 0).Exile) == 3
	})
	check("Kotis: counters when a creature returns", func(s podScene) bool {
		k := s.put(0, "Kotis, Sibsig Champion")
		s.gy(0, "Sun Titan")
		s.cast("Reanimate")
		return k.Counters["+1/+1"] == 2
	})
	check("Gravecrawler: not without a Zombie", func(s podScene) bool { s.gy(0, "Gravecrawler"); s.mainPhase(); return s.count(0, "Gravecrawler") == 0 })
	check("Realmwalker: not a noncreature card", func(s podScene) bool {
		s.lib(0, "Harmonize")
		s.put(0, "Realmwalker")
		s.mainPhase()
		return len(st(s, 0).Library) == 20
	})
	check("Banon: not a creature that died", func(s podScene) bool {
		s.put(0, "Banon, the Returners' Leader")
		s.kill(s.put(0, "Wall of Omens"))
		s.mainPhase()
		return s.find(0, "Wall of Omens") == nil
	})
	check("Multani: bigger per land", func(s podScene) bool {
		p := s.put(0, "Multani, Yavimaya's Avatar")
		s.put(0, "Forest")
		s.gy(0, "Forest", "Sun Titan")
		s.gs.InvalidateCharacteristicsCache()
		return s.gs.PowerOf(p) == p.Card.BasePower+2 && s.gs.ToughnessOf(p) == p.Card.BaseToughness+2
	})
	check("Faeburrow: a mana per colour", func(s podScene) bool {
		p := s.put(0, "Faeburrow Elder")
		s.put(0, "Goblin Dark-Dwellers")
		ge.EnsureTypedPool(st(s, 0))
		b := st(s, 0).Mana.Total()
		if err := ge.ActivateAbility(s.gs, 0, p, 2, nil); err != nil {
			fmt.Println(err)
		}
		return st(s, 0).Mana.Total() == b+3
	})
	check("Anya: indestructible at low life", func(s podScene) bool {
		p := s.put(0, "Anya, Merciless Angel")
		st(s, 1).Life = 10
		s.gs.InvalidateCharacteristicsCache()
		s.kill(p)
		return s.on(p)
	})
	check("Zack Fair: enters with a counter", func(s podScene) bool {
		s.cast("Zack Fair")
		return s.gs.PowerOf(s.find(0, "Zack Fair")) == s.find(0, "Zack Fair").Card.BasePower+1
	})
	check("Heidegger: attack bonus", func(s podScene) bool {
		s.put(0, "Heidegger, Shinra Executive")
		p := s.put(0, "Sun Titan")
		s.swing(p)
		return st(s, 1).Life == 33
	})
	check("Shelob: spends an exiled card for counters", func(s podScene) bool {
		p := s.put(0, "Shelob, Dread Weaver")
		s.kill(s.put(1, "Wall of Omens"))
		s.act(p, 1)
		return p.Counters["+1/+1"] == 2 && len(st(s, 0).Hand) == 1 && len(st(s, 1).Graveyard) == 1
	})
	check("Corsairs: amass 3 on damage", func(s podScene) bool {
		s.swing(s.put(0, "Corsairs of Umbar"))
		for _, p := range st(s, 0).Battlefield {
			if p.Counters["+1/+1"] == 3 {
				return true
			}
		}
		return false
	})
	check("Corsairs: makes a Pirate unblockable", func(s podScene) bool {
		p := s.put(0, "Corsairs of Umbar")
		s.gs.Phase, s.gs.Step = "main", "precombat_main"
		s.act(p, 0)
		return !ge.CanBlockGS(s.gs, p, s.put(1, "Sun Titan"))
	})
	check("Rite: the Rager is gone after the end step", func(s podScene) bool {
		s.put(0, "Rite of the Raging Storm")
		s.step("beginning", "upkeep")
		n := s.count(0, "Lightning Rager")
		ge.FireDelayedTriggers(s.gs, "ending", "end")
		s.settle()
		return n == 1 && s.count(0, "Lightning Rager") == 0
	})
	check("Duelist's Heritage: not for someone attacking me", func(s podScene) bool {
		s.put(1, "Duelist's Heritage")
		s.swing(s.put(0, "Sun Titan"))
		return st(s, 1).Life == 34
	})
	check("Stalking Leonin: exiles a chosen attacker", func(s podScene) bool {
		p := s.put(1, "Sun Titan")
		l := s.put(0, "Stalking Leonin")
		l.Flags["leonin_chosen"] = 2
		p.Flags["attacking"] = 1
		ge.SetAttackerDefender(p, 0)
		s.act(l, 1)
		return !s.on(p)
	})
	check("Phoenix Down: returns a small creature", func(s podScene) bool {
		s.gy(0, "Wall of Omens")
		s.act(s.put(0, "Phoenix Down"), 0)
		return s.find(0, "Wall of Omens") != nil
	})
	check("Sun Titan: returns a small permanent", func(s podScene) bool {
		s.gy(0, "Avenger of Zendikar", "Wall of Omens")
		s.cast("Sun Titan")
		return s.find(0, "Wall of Omens") != nil
	})
	check("Terra: not a creature with power 4 or more", func(s podScene) bool {
		s.gy(0, "Sun Titan")
		s.swing(s.put(0, "Terra, Herald of Hope"))
		return s.find(0, "Sun Titan") == nil
	})
	check("Subterfuge: draws on combat damage", func(s podScene) bool {
		p := s.put(0, "Sun Titan")
		s.cast("Subterfuge")
		n := len(st(s, 0).Hand)
		s.swing(p)
		return len(st(s, 0).Hand) == n+6
	})
	check("Limit Break: the biggest tier", func(s podScene) bool {
		var ps []*ge.Permanent
		for i := 0; i < 3; i++ {
			p := s.put(1, "Sun Titan")
			p.Tapped = true
			ps = append(ps, p)
		}
		s.cast("Cloud's Limit Break")
		return !s.on(ps[0]) && !s.on(ps[1]) && !s.on(ps[2])
	})
	check("Jarad: returns to hand for two lands", func(s podScene) bool {
		s.gy(0, "Jarad, Golgari Lich Lord")
		s.mainPhase()
		return !s.in(st(s, 0).Graveyard, "Jarad, Golgari Lich Lord") && s.count(0, "Swamp") == 2
	})
	check("Jarad: drains by the sacrificed creature, nothing else lost", func(s podScene) bool {
		j := s.put(0, "Jarad, Golgari Lich Lord")
		s.put(0, "Sun Titan")
		for i := 0; i < 4; i++ {
			s.put(0, "Forest")
		}
		n := len(st(s, 0).Battlefield)
		s.act(j, 1)
		return st(s, 1).Life == 34 && st(s, 2).Life == 34 && len(st(s, 0).Battlefield) == n-1 && s.count(0, "Forest") == 4
	})
	check("Jarad: a turn doesn't cost the board", func(s podScene) bool {
		s.put(0, "Jarad, Golgari Lich Lord")
		s.put(0, "Wall of Omens")
		s.mainPhase()
		return s.count(0, "Swamp") == 3 && s.count(0, "Forest") == 3
	})
	check("Cloud: attaches an Equipment when he enters and draws when he attacks", func(s podScene) bool {
		e := s.put(0, "Wrecking Ball Arm")
		s.cast("Cloud, Ex-SOLDIER")
		c := s.find(0, "Cloud, Ex-SOLDIER")
		if e.AttachedTo != c || s.gs.PowerOf(c) != 7 {
			return false
		}
		s.swing(c)
		return len(st(s, 0).Hand) >= 1 && s.count(0, "Treasure") == 2
	})
	check("Equipment: moves to the attacker with spare mana", func(s podScene) bool {
		e := s.put(0, "Wrecking Ball Arm")
		p := s.put(0, "Sun Titan")
		s.mainPhase()
		return e.AttachedTo == p
	})
	for _, c := range []struct {
		name   string
		pw, tg int
	}{{"Colossus Hammer", 13, 13}, {"Wrecking Ball Arm", 7, 7}, {"Conqueror's Flail", 5, 5}, {"Hero's Blade", 6, 5}, {"Bloodthirsty Blade", 5, 3}} {
		check("Equipment worn: "+c.name, func(s podScene) bool {
			p, e := s.put(0, "Boros Reckoner"), s.put(0, c.name)
			e.AttachedTo = p
			s.gs.InvalidateCharacteristicsCache()
			return s.gs.PowerOf(p) == c.pw && s.gs.ToughnessOf(p) == c.tg
		})
	}
	check("Equipment worn: evasion", func(s podScene) bool {
		p, arm, wall, titan := s.put(0, "Boros Reckoner"), s.put(0, "Wrecking Ball Arm"), s.put(1, "Wall of Omens"), s.put(1, "Sun Titan")
		arm.AttachedTo = p
		s.gs.InvalidateCharacteristicsCache()
		if ge.CanBlockGS(s.gs, p, wall) || !ge.CanBlockGS(s.gs, p, titan) {
			return false
		}
		arm.AttachedTo = nil
		s.put(1, "Command Tower")
		s.put(0, "Trailblazer's Boots").AttachedTo = p
		return !ge.CanBlockGS(s.gs, p, titan)
	})
	check("Conformer Shuriken: taps a blocker and grows", func(s podScene) bool {
		p, e := s.put(0, "Boros Reckoner"), s.put(0, "Conformer Shuriken")
		s.put(1, "Sun Titan")
		e.AttachedTo = p
		s.swing(p)
		return p.Counters["+1/+1"] == 3
	})
	check("Equipment worn: other cards with the same wording", func(s podScene) bool {
		for _, c := range []struct {
			name   string
			pw, tg int
		}{{"Saddle of the Cavalier", 6, 6}, {"Belt of Giant Strength", 10, 10}, {"Hulkbuster Armor", 9, 9}, {"Magebane Armor", 5, 7}} {
			p, e := s.put(0, "Boros Reckoner"), s.put(0, c.name)
			e.AttachedTo = p
			s.gs.InvalidateCharacteristicsCache()
			if s.gs.PowerOf(p) != c.pw || s.gs.ToughnessOf(p) != c.tg {
				return false
			}
			if c.name == "Saddle of the Cavalier" && (ge.CanBlockGS(s.gs, p, s.put(1, "Wall of Omens")) || !ge.CanBlockGS(s.gs, p, s.put(1, "Sun Titan"))) {
				return false
			}
		}
		return true
	})
	check("Equipment worn: Colossus Hammer takes flying away", func(s podScene) bool {
		p := s.put(0, "Mulldrifter")
		had := s.gs.HasKeywordOf(p, "flying")
		s.put(0, "Colossus Hammer").AttachedTo = p
		s.gs.InvalidateCharacteristicsCache()
		return had && !s.gs.HasKeywordOf(p, "flying")
	})
	check("Teval: attacks, mills three, returns a land and makes a Zombie, no Beast", func(s podScene) bool {
		s.lib(0, "Forest", "Sun Titan")
		s.swing(s.put(0, "Teval, the Balanced Scale"))
		return s.count(0, "Forest") == 1 && len(st(s, 0).Library) == 17 && len(st(s, 0).Graveyard) == 2 &&
			len(st(s, 0).Battlefield) == 3 && st(s, 1).Life == 36
	})
	check("Ashling: exiles nothing when she deals damage", func(s podScene) bool {
		s.swing(s.put(0, "Ashling, the Limitless"))
		return st(s, 1).Life < 40 && len(st(s, 0).Exile) == 0
	})
	check("Saruman: Orcs have ward {2}", func(s podScene) bool {
		s.put(0, "Saruman, the White Hand")
		ge.InvokeETBHook(s.gs, s.find(0, "Saruman, the White Hand"))
		s.cast("Harmonize")
		army := s.find(0, "Orc Army")
		if army == nil {
			return false
		}
		s.gs.Active = 1
		c := podCard(s.T, "Lightning Bolt", 1)
		st(s, 1).Hand = append(st(s, 1).Hand, c)
		ge.AddMana(s.gs, st(s, 1), "R", 1, "test")
		_ = ge.CastSpell(s.gs, 1, c, []ge.Target{{Kind: ge.TargetKindPermanent, Permanent: army}})
		s.settle()
		return army.MarkedDamage == 0 && s.on(army)
	})
	check("Kotis: one trigger for a group", func(s podScene) bool {
		k := s.put(0, "Kotis, Sibsig Champion")
		s.gy(0, "Sun Titan", "Wall of Omens", "Sun Titan")
		s.cast("Rise of the Dark Realms")
		return k.Counters["+1/+1"] == 2
	})
	check("Armory Automaton: takes equipment when it attacks", func(s podScene) bool {
		h, p := s.put(0, "Hero's Blade"), s.put(0, "Armory Automaton")
		s.swing(p)
		return h.AttachedTo == p
	})
	check("Bloodthirsty Blade: the goad lasts while it is worn", func(s podScene) bool {
		p, b := s.put(1, "Sun Titan"), s.put(0, "Bloodthirsty Blade")
		s.act(b, 1)
		s.gs.Turn += 8
		s.step("beginning", "upkeep")
		return ge.IsGoaded(p, s.gs.Turn+1)
	})
	check("Hot Pursuit: the goad ends with it", func(s podScene) bool {
		p := s.put(1, "Sun Titan")
		s.cast("Hot Pursuit")
		was := ge.IsGoaded(p, s.gs.Turn+20)
		ge.DestroyPermanent(s.gs, s.find(0, "Hot Pursuit"), nil)
		s.settle()
		return was && !ge.IsGoaded(p, s.gs.Turn)
	})
	check("Grishnakh: takes a creature no stronger than the Army", func(s podScene) bool {
		w, big := s.put(1, "Wall of Omens"), s.put(1, "Sun Titan")
		s.cast("Grishnákh, Brash Instigator")
		return w.Controller == 0 && big.Controller == 1
	})
	check("Kefka: indestructible on his own turn, also after later upkeeps", func(s podScene) bool {
		s.cast("Kefka, Dancing Mad")
		k := s.find(0, "Kefka, Dancing Mad")
		now := s.gs.HasKeywordOf(k, "indestructible")
		ge.ScanExpiredDurations(s.gs, "ending", "cleanup")
		s.gs.InvalidateCharacteristicsCache()
		off := !s.gs.HasKeywordOf(k, "indestructible")
		s.step("beginning", "upkeep")
		return now && off && s.gs.HasKeywordOf(k, "indestructible")
	})
	check("River Kelpie: draws for a spell cast from a graveyard", func(s podScene) bool {
		s.put(0, "River Kelpie")
		s.gy(0, "Faithless Looting")
		s.mainPhase()
		for _, e := range s.gs.EventLog {
			if e.Kind == "draw" && e.Source == "River Kelpie" {
				return true
			}
		}
		return false
	})
	check("Setzer: flips a coin when a Vehicle connects", func(s podScene) bool {
		s.cast("Setzer, Wandering Gambler")
		b := s.find(0, "The Blackjack")
		b.SummoningSick = false
		s.mainPhase()
		s.swing(b)
		for _, e := range s.gs.EventLog {
			if e.Kind == "coin_flip" {
				return s.count(0, "Treasure") == 0 || s.count(0, "Treasure") == 2
			}
		}
		return false
	})
	check("Stalking Leonin: chooses an opponent", func(s podScene) bool {
		s.cast("Stalking Leonin")
		return s.find(0, "Stalking Leonin").Flags["leonin_chosen"] > 1
	})
	check("Tome of Legends: page when the commander attacks", func(s podScene) bool {
		tome, n := s.put(0, "Tome of Legends"), s.put(0, "Sun Titan")
		st(s, 0).CommanderNames = []string{"Sun Titan"}
		s.swing(n)
		return tome.Counters["page"] == 1
	})
	check("Board save: phases out in response to a wipe", func(s podScene) bool {
		p := s.put(0, "Sun Titan")
		s.hand(0, "Clever Concealment")
		for i := 0; i < 5; i++ {
			s.put(0, "Plains")
		}
		podMana(s.gs, 0)
		s.gs.Active = 1
		c := podCard(s.T, "Wrath of God", 1)
		st(s, 1).Hand = append(st(s, 1).Hand, c)
		podMana(s.gs, 1)
		if err := ge.CastSpell(s.gs, 1, c, nil); err != nil {
			fmt.Println(err)
		}
		s.settle()
		return s.on(p)
	})
	for _, wipe := range []string{"Damnation", "Blasphemous Act", "Toxic Deluge", "Farewell", "Cyclonic Rift", "Vandalblast"} {
		check("Phased out: untouched by "+wipe, func(s podScene) bool {
			p := s.put(1, "Solemn Simulacrum")
			ge.PhaseOut(s.gs, p)
			s.cast(wipe)
			return s.on(p) && p.MarkedDamage == 0 && p.PhasedOut
		})
	}
}
