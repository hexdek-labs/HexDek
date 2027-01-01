package masbench

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
	"github.com/hexdek/hexdek/internal/tournament"
)

// gapError marks a board the harness cannot drive.
type gapError struct{ msg string }

func (e *gapError) Error() string { return e.msg }

func gapf(format string, args ...interface{}) error {
	return &gapError{msg: fmt.Sprintf(format, args...)}
}

// boardCardNames lists every card name a board puts in a zone or names in
// its script (tokens excluded).
func boardCardNames(b *Board) []string {
	seen := map[string]bool{}
	var out []string
	add := func(n string) {
		if n != "" && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	for _, p := range b.Players {
		for _, z := range [][]string{p.Hand, p.Library, p.Graveyard, p.Exile, p.Command, p.Commanders} {
			for _, n := range z {
				add(n)
			}
		}
		for _, ps := range p.Battlefield {
			if ps.Token == nil {
				add(ps.Name)
			}
		}
	}
	return out
}

// setupGame builds the GameState a board describes. ids maps the board's
// permanent ids to the permanents.
func (r *runner) setupGame() error {
	b := r.board
	if len(b.Players) != 4 {
		return gapf("board has %d players", len(b.Players))
	}
	for _, n := range boardCardNames(b) {
		if !r.src.Known(n) {
			return gapf("unknown card: %s", n)
		}
	}
	gs := gameengine.NewGameState(len(b.Players), rand.New(rand.NewSource(1)), r.src.Corpus)
	gs.Seed = 1
	r.gs = gs

	build := func(name string, owner int) *gameengine.Card {
		c := r.src.Build(name)
		c.Owner = owner
		return c
	}
	// Every nontoken card goes through SetupCommanderGame as part of its
	// owner's deck, so it carries the owner's commander colour identity
	// (Command Tower, Arcane Signet read it). The cards beyond the board's
	// library are then handed out to hand, graveyard, exile and the
	// battlefield in the order they were built.
	extra := make([][]string, len(b.Players))
	for i, p := range b.Players {
		extra[i] = append(extra[i], p.Hand...)
		extra[i] = append(extra[i], p.Graveyard...)
		extra[i] = append(extra[i], p.Exile...)
	}
	for i, p := range b.Players {
		for _, ps := range p.Battlefield {
			if ps.Token != nil {
				continue
			}
			owner := i
			if ps.Owner != nil {
				owner = *ps.Owner
			}
			if owner < 0 || owner >= len(b.Players) {
				return gapf("owner %d out of range", owner)
			}
			extra[owner] = append(extra[owner], ps.Name)
		}
	}
	decks := make([]*gameengine.CommanderDeck, len(b.Players))
	for i, p := range b.Players {
		cd := &gameengine.CommanderDeck{}
		for _, n := range p.Commanders {
			cd.CommanderCards = append(cd.CommanderCards, build(n, i))
		}
		for _, n := range p.Library {
			cd.Library = append(cd.Library, build(n, i))
		}
		for _, n := range extra[i] {
			cd.Library = append(cd.Library, build(n, i))
		}
		decks[i] = cd
	}
	gameengine.SetupCommanderGame(gs, decks)
	pool := make([][]*gameengine.Card, len(b.Players))
	for i, p := range b.Players {
		seat := gs.Seats[i]
		pool[i] = append([]*gameengine.Card(nil), seat.Library[len(p.Library):]...)
		seat.Library = seat.Library[:len(p.Library)]
	}
	take := func(owner int, name string) *gameengine.Card {
		if len(pool[owner]) == 0 {
			return nil
		}
		c := pool[owner][0]
		pool[owner] = pool[owner][1:]
		if !cardIs(c, name) && c.DisplayName() != r.src.Build(name).DisplayName() {
			panic("masbench: setup card order")
		}
		return c
	}

	for i, p := range b.Players {
		seat := gs.Seats[i]
		seat.Life = p.Life
		seat.PoisonCounters = p.Poison
		// Only the commanders the board puts in the command zone stay there.
		inCommand := map[string]int{}
		for _, n := range p.Command {
			inCommand[n]++
		}
		var cz []*gameengine.Card
		for _, c := range seat.CommandZone {
			if inCommand[c.DisplayName()] > 0 {
				inCommand[c.DisplayName()]--
				cz = append(cz, c)
			}
		}
		for n, k := range inCommand {
			for ; k > 0; k-- {
				c := build(n, i)
				gameengine.MintOGInstanceID(gs, c)
				cz = append(cz, c)
			}
		}
		seat.CommandZone = cz
		for n, k := range p.CommanderCasts {
			seat.CommanderCastCounts[n] = k
		}
		for _, d := range p.CommanderDamage {
			if seat.CommanderDamage[d.From] == nil {
				seat.CommanderDamage[d.From] = map[string]int{}
			}
			seat.CommanderDamage[d.From][d.Card] += d.Damage
		}
		zone := func(names []string) []*gameengine.Card {
			var out []*gameengine.Card
			for _, n := range names {
				out = append(out, take(i, n))
			}
			return out
		}
		seat.Hand = zone(p.Hand)
		seat.Graveyard = zone(p.Graveyard)
		seat.Exile = zone(p.Exile)
		if p.LandsPlayed > 0 {
			tournament.SetLandsPlayedThisTurn(gs, i, p.LandsPlayed)
		}
	}

	// Permanents: create all, then attach, then register their statics.
	type pending struct {
		perm *gameengine.Permanent
		spec PermSpec
	}
	var perms []pending
	for i, p := range b.Players {
		seat := gs.Seats[i]
		for _, ps := range p.Battlefield {
			owner := i
			if ps.Owner != nil {
				owner = *ps.Owner
			}
			var card *gameengine.Card
			if ps.Token != nil {
				card = tokenCard(ps.Name, ps.Token, owner)
				gameengine.MintTokenInstanceID(gs, card, "", "")
			} else {
				card = take(owner, ps.Name)
			}
			perm := &gameengine.Permanent{
				Card:          card,
				Controller:    i,
				Owner:         owner,
				Tapped:        ps.Tapped,
				SummoningSick: ps.Sick,
				Timestamp:     gs.NextTimestamp(),
				Counters:      map[string]int{},
				Flags:         map[string]int{},
			}
			for k, v := range ps.Counters {
				perm.Counters[k] = v
			}
			seat.Battlefield = append(seat.Battlefield, perm)
			if ps.ID != "" {
				r.ids[ps.ID] = perm
			}
			perms = append(perms, pending{perm, ps})
		}
	}
	for _, pp := range perms {
		if pp.spec.AttachedTo == "" {
			continue
		}
		host := r.ids[pp.spec.AttachedTo]
		if host == nil {
			return gapf("attached_to unknown id %q", pp.spec.AttachedTo)
		}
		pp.perm.AttachedTo = host
	}
	for _, pp := range perms {
		p := pp.perm
		if pp.spec.Token != nil {
			var kws []string
			kws = append(kws, pp.spec.Token.Keywords...)
			gameengine.SetKeywordFlags(gs, p, kws...)
		}
		gameengine.InitTransformFaces(p)
		gameengine.ApplyModalBattlefieldFace(p.Card)
		gameengine.RegisterReplacementsForPermanent(gs, p)
		gameengine.RegisterContinuousEffectsForPermanent(gs, p)
	}

	// Per-card handlers often set up a permanent's static state in their
	// enters hook (Necropotence's skipped draw, for one). Run each hook
	// that leaves the visible board alone; a hook that would change it
	// (draw, make tokens, deal damage) is skipped, since the permanent
	// entered long before the board's moment.
	gs.Turn = b.Turn
	gs.Active = b.Active
	gs.Phase, gs.Step = "main", "precombat_main"
	for _, pp := range perms {
		name := pp.perm.Card.DisplayName()
		if gameengine.HasETBHandlerHook == nil || !gameengine.HasETBHandlerHook(name) {
			continue
		}
		if r.hookIsQuiet(pp.perm) {
			gameengine.InvokeETBHook(gs, pp.perm)
			r.notef("setup: ran the enters hook of %s", name)
		} else {
			r.notef("setup: skipped the enters hook of %s (it changes the board)", name)
		}
	}
	gs.Stack = nil

	gs.Active = b.Active
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		h := &scriptHat{r: r, seat: i}
		gs.Seats[i].Hat = h
	}
	// A decision board's deciding seat is played by HexDek's own player
	// (its default Yggdrasil, no noise so a board repeats itself).
	if d := b.Decides; d != nil && *d >= 0 && *d < len(gs.Seats) {
		gs.Seats[*d].Hat = hat.NewYggdrasilHatWithNoise(nil, 50, 0)
	}
	gs.InvalidateCharacteristicsCache()
	return nil
}

// visible renders what a board can observe of a game.
func visible(gs *gameengine.GameState) string {
	var b strings.Builder
	for _, s := range gs.Seats {
		fmt.Fprintf(&b, "%d/%d/%d/%d/%d/%d/%d|", s.Life, s.PoisonCounters, len(s.Hand), len(s.Library), len(s.Graveyard), len(s.Exile), len(s.CommandZone))
		for _, p := range s.Battlefield {
			fmt.Fprintf(&b, "%s:%v:%v;", p.Card.DisplayName(), p.Tapped, p.Counters)
		}
	}
	fmt.Fprintf(&b, "stack%d", len(gs.Stack))
	return b.String()
}

// hookIsQuiet runs perm's enters hook on a clone and reports whether the
// visible board stayed the same.
func (r *runner) hookIsQuiet(perm *gameengine.Permanent) (quiet bool) {
	defer func() {
		if recover() != nil {
			quiet = false
		}
	}()
	gs := r.gs
	clone := gs.CloneForRollout(rand.New(rand.NewSource(3)))
	var cp *gameengine.Permanent
	for i, s := range gs.Seats {
		for j, p := range s.Battlefield {
			if p == perm {
				cp = clone.Seats[i].Battlefield[j]
			}
		}
	}
	if cp == nil {
		return false
	}
	before := visible(clone)
	gameengine.InvokeETBHook(clone, cp)
	return visible(clone) == before
}
