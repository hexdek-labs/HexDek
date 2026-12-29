package tournament

import (
	"fmt"
	"math"
	"math/rand"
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

// Manual tool: does a change to the AI win games? POD_COMPARE=100 plays 100
// games at each of the 15 tables in which every player has the change with a
// chance of one half, and reports how much more often such a player wins.
// Edit variant to the change at hand. POD_HOUSE=0 leaves out house rules and
// plans.
func TestPodCompare(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("POD_COMPARE"))
	if n == 0 {
		t.Skip("manual tool")
	}
	variant := func(h *hat.YggdrasilHat) {} // e.g. h.Budget = 100
	has := func(h *hat.YggdrasilHat) bool { return false }

	corpus, meta := loadCorpus(t)
	paths, _ := filepath.Glob("../../data/decks/alex-pod/*.txt")
	sort.Strings(paths)
	var mu sync.Mutex
	var games, sum, sq float64
	WatchGame = func(_ int, gs *ge.GameState, winner int) {
		with := 0
		for _, s := range gs.Seats {
			if has(s.Hat.(*hat.YggdrasilHat)) {
				with++
			}
		}
		if winner < 0 || with == 0 || with == len(gs.Seats) {
			return
		}
		// Win rate of a player with the change minus that of one without.
		d := -1 / float64(len(gs.Seats)-with)
		if has(gs.Seats[winner].Hat.(*hat.YggdrasilHat)) {
			d = 1 / float64(with)
		}
		mu.Lock()
		games, sum, sq = games+1, sum+d, sq+d*d
		mu.Unlock()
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
					if os.Getenv("POD_HOUSE") != "0" {
						h.Table, h.Plan = hat.PodTableRules(), hat.PlanFor(d.CommanderName)
					}
					if rand.Intn(2) == 0 {
						variant(h)
					}
					return h
				})
			}
			if _, err := Run(TournamentConfig{Decks: decks, NSeats: 4, NGames: n, Seed: int64(100*i + j), HatFactories: hats, Workers: 8, CommanderMode: true, MaxTurnsPerGame: 200}); err != nil {
				t.Fatal(err)
			}
		}
	}
	mean := sum / games
	fmt.Printf("%.0f games: a player with the change wins %+.1f%% points more often (margin of error %.1f)\n",
		games, 100*mean, 196*math.Sqrt((sq/games-mean*mean)/games))
}
