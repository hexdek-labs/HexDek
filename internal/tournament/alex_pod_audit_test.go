package tournament

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
	"testing"

	"github.com/hexdek/hexdek/internal/deckparser"
	ge "github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// Manual tool: POD_AUDIT=20 plays 20 games at each of the 15 tables and counts
// how often the table rules and Nelly's plan were kept or broken.
func TestPodAudit(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("POD_AUDIT"))
	if n == 0 {
		t.Skip("manual tool")
	}
	corpus, meta := loadCorpus(t)
	paths, _ := filepath.Glob("../../data/decks/alex-pod/*.txt")
	sort.Strings(paths)
	var mu sync.Mutex
	count := map[string]int{}
	add := func(k string) { mu.Lock(); count[k]++; mu.Unlock() }
	WatchGame = func(idx int, gs *ge.GameState, winner int) {
		add("games")
		alive, round, active, phase := len(gs.Seats), 0, 0, ""
		var combatHit = map[int]bool{}
		goadedAt := map[int]int{} // round in which a seat's creatures were last goaded
		for i, e := range gs.EventLog {
			switch e.Kind {
			case "pod_turn":
				round, active = e.Amount, e.Seat
				clear(combatHit)
			case "phase_step":
				phase, _ = e.Details["phase"].(string)
			case "damage":
				if c, _ := e.Details["combat"].(bool); c && e.Details["target_kind"] == "player" {
					combatHit[e.Target] = true
				}
			case "goad_apply":
				if s, ok := e.Details["goaded_seat"].(int); ok {
					goadedAt[s] = round
				}
			case "seat_eliminated":
				alive--
				how := "other"
				if combatHit[e.Seat] {
					how = "attack"
				}
				when := "round 8+"
				if round < 8 {
					when = "before round 8"
					if at, ok := goadedAt[active]; ok && round-at <= 1 {
						when += " by a goaded player"
					}
				}
				last := true
				for _, x := range gs.EventLog[i+1:] {
					last = last && x.Kind != "pod_turn"
				}
				if last {
					when += " (game over that turn)"
				}
				add("out by " + how + ", " + when)
				if how == "attack" && round < 8 && !last {
					fmt.Println("EARLY", idx, "round", round, "active", gs.Seats[active].CommanderNames, "victim", gs.Seats[e.Seat].CommanderNames, phase)
					k := i
					for k > 0 && gs.EventLog[k].Kind != "pod_turn" {
						k--
					}
					fmt.Println("   life", gs.EventLog[k].Details["life"], "victim seat", e.Seat)
					for _, x := range gs.EventLog[k:i] {
						if x.Kind == "declare_attackers" || x.Kind == "damage" && x.Target == e.Seat && x.Details["target_kind"] == "player" || x.Kind == "buff" || x.Kind == "pump" || x.Kind == "lose_life" {
							fmt.Println("     ", x.Kind, x.Source, x.Amount, x.Details["attackers"])
						}
					}
				}
			case "cast", "activate_ability":
				if e.Seat >= 0 && len(gs.Seats[e.Seat].CommanderNames) > 0 {
					add(e.Kind[:3] + " " + gs.Seats[e.Seat].CommanderNames[0][:5] + " " + e.Source)
				}
				if len(gs.Seats[e.Seat].CommanderNames) > 0 && gs.Seats[e.Seat].CommanderNames[0] == "Nelly Borca, Impulsive Accuser" {
					switch e.Source {
					case "Selfless Squire", "Deflecting Palm", "Ancient Stone Idol", "Comeuppance", "Take the Bait", "Rogue's Passage", "Disrupt Decorum", "Gideon's Sacrifice":
						add(fmt.Sprintf("Nelly uses %s with %d alive", e.Source, alive))
					case "Nelly Borca, Impulsive Accuser":
						add("Nelly casts Nelly")
					}
				}
			case "sacrifice":
				if e.Seat >= 0 && len(gs.Seats[e.Seat].CommanderNames) > 0 {
					v, _ := e.Details["target_card"].(string)
					add("sac " + gs.Seats[e.Seat].CommanderNames[0][:5] + " " + v)
				}
			case "declare_attackers":
				ps, _ := e.Details["attackers"].([]map[string]interface{})
				for _, p := range ps {
					if p["attacker"] == "Nelly Borca, Impulsive Accuser" {
						add("Nelly attacks")
					}
				}
			}
		}
		add(fmt.Sprintf("length: round %02d", round))
		if winner < 0 {
			add("no winner")
		}
	}
	defer func() { WatchGame = nil }()
	for i := range paths {
		for j := i + 1; j < len(paths); j++ {
			var decks []*deckparser.TournamentDeck
			var hats []HatFactory
			for k, p := range paths {
				if k == i || k == j {
					continue
				}
				d, err := deckparser.ParseDeckFile(p, corpus, meta)
				if err != nil {
					t.Fatal(err)
				}
				prof := hat.LoadStrategyFromFreya(p)
				decks = append(decks, d)
				hats = append(hats, func() ge.Hat {
					h := hat.NewYggdrasilHatWithNoise(prof, 50, 0.2)
					h.Table, h.Plan = hat.PodTableRules(), hat.PlanFor(d.CommanderName)
					return h
				})
			}
			if _, err := Run(TournamentConfig{Decks: decks, NSeats: 4, NGames: n, Seed: int64(100*i + j), HatFactories: hats, Workers: 8, CommanderMode: true, MaxTurnsPerGame: 200}); err != nil {
				t.Fatal(err)
			}
		}
	}
	keys := make([]string, 0, len(count))
	for k := range count {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%6d  %s\n", count[k], k)
	}
}
