package gameengine

import "fmt"

// instanceid_last_move.go — forensic breadcrumb for the strict-census
// "card disappeared" ZoneConservation violation (#1642).
//
// The census can say THAT a minted, not-ceased card is in no zone, but
// not WHERE it was last or WHAT moved it. Prod hits of this class are
// rare (about one per 50k games) and the log line carried no turn or
// seed, so they could not be replayed. This file records, per
// InstanceID, the last zone transition seen at the zone-change
// chokepoint (fireZoneChange, which every MoveCard and battlefield exit
// goes through) plus spell pushes onto the stack, and the violation
// message quotes it. A card that vanished after its last recorded move
// was dropped from that move's destination by a path that bypassed the
// chokepoint, so the note names the zone to audit.

// zoneMoveNote is one recorded transition.
type zoneMoveNote struct {
	from, to    string
	turn        int
	phase, step string
}

// noteZoneMove records card's latest zone transition. One map write per
// zone change. Not copied by Clone: a clone records its own moves.
func noteZoneMove(gs *GameState, card *Card, from, to string) {
	if gs == nil || card == nil || card.InstanceID == "" {
		return
	}
	if gs.lastZoneMove == nil {
		gs.lastZoneMove = make(map[string]zoneMoveNote, 64)
	}
	gs.lastZoneMove[card.InstanceID] = zoneMoveNote{
		from: from, to: to, turn: gs.Turn, phase: gs.Phase, step: gs.Step,
	}
	reviveOrphanSweptCard(gs, card.InstanceID)
}

// orphanSweepCeaseBy is the noteCease tag of SweepOrphanedInstanceIDs.
const orphanSweepCeaseBy = "the orphan sweep (card in no zone)"

// reviveOrphanSweptCard undoes an orphan-sweep cease of a real card the
// engine is moving now: a card that moves exists (CR 110). The sweep can
// only see "in no zone", and a cast path holds its card in no zone
// between leaving the graveyard and the stack push, while it pays costs:
// Eviscerator's Insight flashed back, its sacrifice cost killed Blood
// Artist, Blood Artist's drain ended the game, and the game-end sweep
// ceased the in-flight card before the push (local repro, seed 5448;
// prod #1716: Fleshbag Marauder, "last move exile->stack"). Same rule and
// owner gate as the sweep's resurrection pass: OG cards only, and never a
// card whose owner has left the game (CR 800.4a).
func reviveOrphanSweptCard(gs *GameState, id string) {
	if _, ceased := gs.CeasedInstanceIDs[id]; !ceased || len(id) < 4 || id[2:4] != "OG" {
		return
	}
	if n, ok := gs.ceaseNotes[id]; !ok || n.by != orphanSweepCeaseBy {
		return
	}
	if owner, ok := gs.MintedInstanceIDOwners[id]; ok && owner >= 0 && owner < len(gs.Seats) &&
		gs.Seats[owner] != nil && gs.Seats[owner].LeftGame {
		return
	}
	delete(gs.CeasedInstanceIDs, id)
	delete(gs.ceaseNotes, id)
	gs.LogEvent(Event{
		Kind:   "iid_orphan_resurrect",
		Seat:   -1,
		Target: -1,
		Source: gs.MintedInstanceIDNames[id],
		Details: map[string]interface{}{
			"instance_id": id,
			"rule":        "110_moved_card_not_ceased",
			"reason":      "orphan_swept_card_moved_by_the_engine",
		},
	})
}

// lastZoneMoveDetail renders the breadcrumb for a violation message:
// the last recorded move (or that none was recorded) plus the turn,
// step and seed the census ran at.
func lastZoneMoveDetail(gs *GameState, id string) string {
	where := "no zone move recorded"
	if n, ok := gs.lastZoneMove[id]; ok {
		where = fmt.Sprintf("last move %s->%s on turn %d (%s/%s)", n.from, n.to, n.turn, n.phase, n.step)
	}
	return fmt.Sprintf("%s; census at turn %d (%s/%s) seed %d", where, gs.Turn, gs.Phase, gs.Step, gs.Seed)
}

// ceaseNote is when (and by what) an InstanceID was first ceased (#1716).
// A "present ... but not in (Minted - Ceased)" hit is a card that came
// back into a zone after it was ceased; the note says which pass ceased
// it and whether the game was already over (the orphan sweep that runs
// when an elimination ends the game mid-resolution, the #1716 shape).
type ceaseNote struct {
	turn        int
	phase, step string
	by          string
	gameOver    bool
}

// noteCease records the first cease of id. Not copied by Clone.
func noteCease(gs *GameState, id, by string) {
	if gs == nil || id == "" {
		return
	}
	if gs.ceaseNotes == nil {
		gs.ceaseNotes = make(map[string]ceaseNote, 64)
	}
	if n, ok := gs.ceaseNotes[id]; ok {
		if n.by == "" && by != "" {
			n.by = by
			gs.ceaseNotes[id] = n
		}
		return
	}
	gs.ceaseNotes[id] = ceaseNote{
		turn: gs.Turn, phase: gs.Phase, step: gs.Step, by: by,
		gameOver: gs.Flags != nil && gs.Flags["ended"] == 1,
	}
}

// ceasedDetail renders the breadcrumb for the fabrication message: when
// the ID was ceased, by what, then the last zone move and census point.
func ceasedDetail(gs *GameState, id string) string {
	when := "cease not recorded"
	if n, ok := gs.ceaseNotes[id]; ok {
		by := n.by
		if by == "" {
			by = "a direct cease"
		}
		when = fmt.Sprintf("ceased on turn %d (%s/%s) by %s", n.turn, n.phase, n.step, by)
		if n.gameOver {
			when += " after the game had ended"
		}
	}
	return when + "; " + lastZoneMoveDetail(gs, id)
}
