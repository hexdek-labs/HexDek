package masgames

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/deckparser"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
	"github.com/hexdek/hexdek/internal/tournament"
)

// Options sets how a table is played.
type Options struct {
	Corpus   *astload.Corpus
	Meta     *deckparser.MetaDB
	Seed     int64         // base seed; a table plays with Seed + its index
	MaxTurns int           // cap on turns of a player (0: 300)
	Limit    time.Duration // wall-clock limit for one game (0: 300s)
	Budget   int           // Yggdrasil budget (0: 50)
	Version  string        // engine version for the game line
	Setting  string        // setting name for the game line
	StepLog  func(gs *gameengine.GameState)
}

// Result is what happened at one table.
type Result struct {
	Table  string
	End    string // finished, time, crash
	Winner int    // seat, or -1
	Turns  int    // turns of a player
	Casts  int
}

// PlayTable plays one table with HexDek's player (Yggdrasil, no noise) in
// all four seats and records it with rec (nil: no recording).
func PlayTable(tb Table, deckPaths map[string]string, opt Options, rec *Recorder) (res Result) {
	res = Result{Table: tb.Table, Winner: -1, End: "finished"}
	if opt.MaxTurns <= 0 {
		opt.MaxTurns = 300
	}
	if opt.Limit <= 0 {
		opt.Limit = 300 * time.Second
	}
	if opt.Budget <= 0 {
		opt.Budget = 50
	}
	n := len(tb.Seats)
	seed := opt.Seed + int64(tb.Index)
	rng := rand.New(rand.NewSource(seed))
	gs := gameengine.NewGameState(n, rng, nil)
	gs.Seed = seed
	gs.EventPolicy = gameengine.EventLogNone

	decks := make([]*gameengine.CommanderDeck, n)
	commanders := make([][]string, n)
	for i, id := range tb.Seats {
		d, err := deckparser.ParseDeckFile(deckPaths[id], opt.Corpus, opt.Meta)
		if err != nil {
			res.End = "crash"
			if rec != nil {
				rec.Note(fmt.Sprintf("deck %s: %v", id, err))
			}
			return res
		}
		lib := deckparser.CloneLibrary(d.Library)
		cmdrs := deckparser.CloneCards(d.CommanderCards)
		for _, c := range lib {
			c.Owner = i
		}
		for _, c := range cmdrs {
			c.Owner = i
			commanders[i] = append(commanders[i], c.DisplayName())
		}
		rng.Shuffle(len(lib), func(a, b int) { lib[a], lib[b] = lib[b], lib[a] })
		decks[i] = &gameengine.CommanderDeck{CommanderCards: cmdrs, Library: lib}
	}
	gameengine.SetupCommanderGame(gs, decks)
	for i, id := range tb.Seats {
		prof := hat.LoadStrategyFromFreya(deckPaths[id])
		gs.Seats[i].Hat = hat.NewYggdrasilHatWithNoise(prof, opt.Budget, 0)
	}
	if rec != nil {
		rec.Start(gs, tb.Table, seed, opt, commanders)
	}
	for i := 0; i < n; i++ {
		tournament.RunLondonMulligan(gs, i)
	}
	gs.Active = rng.Intn(n)
	gs.Turn = 1

	deadline := time.Now().Add(opt.Limit)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() {
			if r := recover(); r != nil {
				res.End = "crash"
				if rec != nil {
					rec.Note(fmt.Sprintf("crash: %v", r))
				}
			}
		}()
		if rec != nil {
			gs.EventTap = rec.OnEvent
		}
		extra := false
		for turn := 1; turn <= opt.MaxTurns; turn++ {
			if time.Now().After(deadline) {
				res.End = "time"
				break
			}
			gs.Turn = turn
			if rec != nil {
				rec.TurnStart(gs, turn, extra)
			}
			tournament.TakeTurnWithHook(gs, func(g *gameengine.GameState) {
				if opt.StepLog != nil {
					opt.StepLog(g)
				}
				if rec != nil {
					rec.Step(g)
				}
			})
			gameengine.StateBasedActions(gs)
			res.Turns = turn
			if gs.CheckEnd() {
				break
			}
			extra = gameengine.AdvanceActiveSeat(gs)
			if turn == opt.MaxTurns {
				res.End = "time"
			}
		}
	}()
	select {
	case <-done:
	case <-time.After(time.Until(deadline) + 30*time.Second):
		res.End = "time"
		if rec != nil {
			rec.Note("game did not stop at its time limit")
		}
		return res
	}
	if gs.CheckEnd() {
		for i, s := range gs.Seats {
			if s != nil && !s.Lost && !s.LeftGame {
				if res.Winner >= 0 {
					res.Winner = -1
					break
				}
				res.Winner = i
			}
		}
	}
	if rec != nil {
		res.Casts = rec.casts
		rec.Finish(gs, res)
	}
	return res
}
