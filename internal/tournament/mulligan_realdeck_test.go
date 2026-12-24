package tournament

import (
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/deckparser"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// TestRealDeckMulliganZeroHandRate measures how often a YggdrasilHat seat
// mulligans down to a zero-card opening hand on real decks (#1197). It
// needs the AST corpus and real deck files, which CI does not have, so it
// is opt-in:
//
//	HEXDEK_MULL_DECKS=a.txt,b.txt,... HEXDEK_MULL_AST=data/rules/ast_dataset.jsonl \
//	  go test ./internal/tournament/ -run TestRealDeckMulliganZeroHandRate -v
//
// HEXDEK_MULL_TRIALS sets the number of 4-seat tables (default 250).
func TestRealDeckMulliganZeroHandRate(t *testing.T) {
	deckList := os.Getenv("HEXDEK_MULL_DECKS")
	astPath := os.Getenv("HEXDEK_MULL_AST")
	if deckList == "" || astPath == "" {
		t.Skip("set HEXDEK_MULL_DECKS and HEXDEK_MULL_AST to run the real-deck mulligan measurement")
	}
	trials := 250
	if v, err := strconv.Atoi(os.Getenv("HEXDEK_MULL_TRIALS")); err == nil && v > 0 {
		trials = v
	}
	corpus, err := astload.Load(astPath)
	if err != nil {
		t.Fatalf("astload: %v", err)
	}
	meta, err := deckparser.LoadMetaFromJSONL(astPath)
	if err != nil {
		t.Fatalf("meta: %v", err)
	}
	var decks []*deckparser.TournamentDeck
	var profiles []*hat.StrategyProfile
	for _, p := range strings.Split(deckList, ",") {
		d, perr := deckparser.ParseDeckFile(p, corpus, meta)
		if perr != nil {
			t.Fatalf("parse %s: %v", p, perr)
		}
		decks = append(decks, d)
		profiles = append(profiles, hat.LoadStrategyFromFreya(p))
	}

	const nSeats = 4
	seats, zero, totalMulls := 0, 0, 0
	keptSize := map[int]int{}
	for trial := 0; trial < trials; trial++ {
		seed := int64(1000 + trial)
		rng := rand.New(rand.NewSource(seed))
		gs := gameengine.NewGameState(nSeats, rng, nil)
		gs.Seed = seed
		gs.EventPolicy = gameengine.EventLogNone
		cds := make([]*gameengine.CommanderDeck, nSeats)
		idx := make([]int, nSeats)
		for i := 0; i < nSeats; i++ {
			idx[i] = rng.Intn(len(decks))
			tpl := decks[idx[i]]
			lib := deckparser.CloneLibrary(tpl.Library)
			cmdrs := deckparser.CloneCards(tpl.CommanderCards)
			for _, c := range cmdrs {
				c.Owner = i
			}
			for _, c := range lib {
				c.Owner = i
			}
			rng.Shuffle(len(lib), func(a, b int) { lib[a], lib[b] = lib[b], lib[a] })
			cds[i] = &gameengine.CommanderDeck{CommanderCards: cmdrs, Library: lib}
		}
		gameengine.SetupCommanderGame(gs, cds)
		for i := 0; i < nSeats; i++ {
			gs.Seats[i].Hat = hat.NewYggdrasilHatWithNoise(profiles[idx[i]], 50, 0.2)
		}
		for i := 0; i < nSeats; i++ {
			RunLondonMulligan(gs, i)
			seats++
			n := len(gs.Seats[i].Hand)
			keptSize[n]++
			if n == 0 {
				zero++
			}
			if i < len(gs.MulliganHistory) {
				totalMulls += gs.MulliganHistory[i].MulligansTaken
			}
			want := len(cds[i].Library)
			checkOpeningZones(t, gs.Seats[i], want)
		}
		for _, v := range gameengine.RunAllInvariants(gs) {
			t.Errorf("table %d: invariant %s: %s", trial, v.Name, v.Message)
		}
	}
	rate := float64(zero) / float64(seats)
	t.Logf("seats=%d zero-hand=%d (%.1f%%) mean mulligans=%.2f kept-size histogram=%v",
		seats, zero, 100*rate, float64(totalMulls)/float64(seats), keptSize)
	if rate > 0.01 {
		t.Fatalf("zero-card opening hand rate %.1f%% exceeds 1%%", 100*rate)
	}
}
