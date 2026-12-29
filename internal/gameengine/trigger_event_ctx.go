package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// trigger_event_ctx.go — "that player" / "that many" for triggered
// abilities.
//
// Combat-damage triggers ("whenever this creature deals combat damage to a
// player, that player loses half their life" — Virtus, Shredder, Ebonblade
// Reaper; "… put that many +1/+1 counters on this creature"; "… you get
// that many {E}") were pushed with no record of WHICH player was dealt the
// damage or HOW MUCH, so their effects (lose_half_life,
// counters_var_on_this, energy_gain) had nothing to read and fell to the
// parser_gap default. The dispatcher now hands the event's seat and amount
// to the pushed StackItem; resolvers read it back while it resolves.

type triggerEventCtx struct {
	seat   int
	amount int
	perm   *Permanent // the event's object when it is not the source (#1321)
	spell  *StackItem // the cast spell of a cast trigger ("counter that spell")
	// objectOnly: the dispatcher knows the event's object but no player
	// or amount (a death observer), so HasEventCtx stays false.
	objectOnly bool
}

// withTriggerEventObject runs push recording only the event's object —
// the creature that died for "whenever another creature you control dies,
// you gain life equal to its toughness" (#1290). No seat / amount is
// claimed, so "that much" and "that player" keep their old fallbacks.
func withTriggerEventObject(gs *GameState, perm *Permanent, push func()) {
	if gs == nil || perm == nil {
		push()
		return
	}
	prev := gs.pendingTriggerCtx
	gs.pendingTriggerCtx = &triggerEventCtx{seat: -1, perm: perm, objectOnly: true}
	push()
	gs.pendingTriggerCtx = prev
}

// resolvingTriggerEventObject returns the event object of the innermost
// resolving item, whether or not it also recorded a seat / amount.
func resolvingTriggerEventObject(gs *GameState) *Permanent {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return nil
	}
	if it := gs.resolvingItems[len(gs.resolvingItems)-1]; it != nil {
		return it.EventPerm
	}
	return nil
}

// withTriggerEventCtx runs push with an event context the next
// pushTriggeredAbility consumes. seat < 0 means "no player".
func withTriggerEventCtx(gs *GameState, seat, amount int, push func()) {
	if gs == nil {
		push()
		return
	}
	prev := gs.pendingTriggerCtx
	gs.pendingTriggerCtx = &triggerEventCtx{seat: seat, amount: amount}
	push()
	gs.pendingTriggerCtx = prev
}

// withTriggerEventSpell is withTriggerEventCtx carrying the cast spell a
// cast trigger triggered on.
func withTriggerEventSpell(gs *GameState, seat int, spell *StackItem, push func()) {
	if gs == nil {
		push()
		return
	}
	prev := gs.pendingTriggerCtx
	gs.pendingTriggerCtx = &triggerEventCtx{seat: seat, spell: spell}
	push()
	gs.pendingTriggerCtx = prev
}

// castStackItem is the stack item of a spell being cast (the topmost
// item holding card), or nil.
func castStackItem(gs *GameState, card *Card) *StackItem {
	if gs == nil || card == nil {
		return nil
	}
	for i := len(gs.Stack) - 1; i >= 0; i-- {
		if it := gs.Stack[i]; it != nil && it.Card == card && it.Kind != "triggered" && it.Kind != "activated" {
			return it
		}
	}
	return nil
}

// resolvingTriggerEventSpell returns the cast spell of the innermost
// resolving item, if it is a cast trigger that recorded one.
func resolvingTriggerEventSpell(gs *GameState) *StackItem {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return nil
	}
	if it := gs.resolvingItems[len(gs.resolvingItems)-1]; it != nil {
		return it.EventSpell
	}
	return nil
}

// withTriggerEventPerm is withTriggerEventCtx carrying the event's object
// (an ally attacker, the equipped creature) for pronoun resolution.
func withTriggerEventPerm(gs *GameState, seat, amount int, perm *Permanent, push func()) {
	if gs == nil {
		push()
		return
	}
	prev := gs.pendingTriggerCtx
	gs.pendingTriggerCtx = &triggerEventCtx{seat: seat, amount: amount, perm: perm}
	push()
	gs.pendingTriggerCtx = prev
}

// resolvingTriggerEventPerm returns the event object of the innermost
// resolving item, if that item is a trigger that recorded one.
func resolvingTriggerEventPerm(gs *GameState) *Permanent {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return nil
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil || !it.HasEventCtx {
		return nil
	}
	return it.EventPerm
}

// resolvingTriggerEvent returns the event context of the innermost
// resolving triggered ability that carries one.
func resolvingTriggerEvent(gs *GameState) (seat, amount int, ok bool) {
	if gs == nil {
		return -1, 0, false
	}
	for i := len(gs.resolvingItems) - 1; i >= 0; i-- {
		if it := gs.resolvingItems[i]; it != nil && it.HasEventCtx {
			return it.EventSeat, it.EventAmount, true
		}
	}
	return -1, 0, false
}

// thatPlayerEventSeat is the living seat the resolving trigger recorded
// as its event's player, for "that player" references.
// A trigger that recorded only its event's object (a death observer:
// "whenever a creature an opponent controls dies, that player loses 2
// life" -- Massacre Wurm) means that object's controller.
func thatPlayerEventSeat(gs *GameState) (int, bool) {
	seat, _, ok := resolvingTriggerEvent(gs)
	if !ok || seat < 0 {
		ok = false
		if ep := resolvingTriggerEventObject(gs); ep != nil {
			seat, ok = ep.Controller, true
		}
	}
	if !ok || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil || gs.Seats[seat].Lost {
		return -1, false
	}
	return seat, true
}

// boundThatPlayerGone reports whether f names the resolving trigger's
// event player ("that player" — Lightning Skelemental's "that player
// discards two cards") and that player is bound but no longer in the
// game. The effect then does nothing; it must not fall back to some
// other opponent (tape r11 g1004: S3 was dealt the damage and then
// eliminated, and S1 discarded instead).
func boundThatPlayerGone(gs *GameState, f gameast.Filter) bool {
	if gs == nil || f.Targeted {
		return false
	}
	switch f.Base {
	case "that_player", "that_player_choice":
	case "player", "target_player", "target player":
		if !filterHasExtra(f, "that") {
			return false
		}
	default:
		return false
	}
	seat, _, bound := resolvingTriggerEvent(gs)
	if !bound || seat < 0 {
		return false
	}
	_, living := thatPlayerEventSeat(gs)
	return !living
}

// eventObjectOther is the resolving trigger's event object when it is not
// the trigger's own source.
func eventObjectOther(gs *GameState, src *Permanent) *Permanent {
	ep := resolvingTriggerEventObject(gs)
	if ep == nil || ep == src || ep.Card == nil {
		return nil
	}
	return ep
}

// eventObjectControllerTarget: "its controller" / "that creature's
// controller" in a trigger about another object (Archfiend of the Dross,
// Gimli, Counter of Kills) is that object's controller, not a pick.
func eventObjectControllerTarget(gs *GameState, src *Permanent, f gameast.Filter) (Target, bool) {
	ep := eventObjectOther(gs, src)
	if ep == nil {
		return Target{}, false
	}
	switch f.Base {
	case "its_controller", "that_creatures_controller":
	case "that":
		it := gs.resolvingItems[len(gs.resolvingItems)-1]
		if it == nil || it.Trigger == nil || !strings.Contains(strings.ToLower(it.Trigger.Raw), "that creature's controller") {
			return Target{}, false
		}
	default:
		return Target{}, false
	}
	if ep.Controller < 0 || ep.Controller >= len(gs.Seats) || gs.Seats[ep.Controller] == nil || gs.Seats[ep.Controller].Lost {
		return Target{}, false
	}
	return Target{Kind: TargetKindSeat, Seat: ep.Controller}, true
}

// reThatObject: "that creature" / "that permanent" ... in a trigger's text;
// group 2 is the possessive ("that creature's controller").
var reThatObject = regexp.MustCompile(`\bthat (creature|permanent|artifact|land|planeswalker|enchantment|token)\b('s)?`)

// thatNamesEventObject: a bare "that" subject whose trigger text names the
// event's object ("whenever another Ally you control enters, put a +1/+1
// counter on that creature" -- Wartime Protestors). The exporter writes
// "that creature" as base "that", which otherwise read as the trigger's
// own source, so Wartime Protestors countered itself. Text that also says
// "that creature's ..." is ambiguous (the same base can stand for the
// controller -- Gimli, Counter of Kills) and is left to the existing
// readings.
func thatNamesEventObject(gs *GameState, f gameast.Filter) bool {
	if f.Base != "that" || gs == nil || len(gs.resolvingItems) == 0 {
		return false
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil || it.Trigger == nil {
		return false
	}
	object := false
	for _, m := range reThatObject.FindAllStringSubmatch(strings.ToLower(it.Trigger.Raw), -1) {
		if m[2] != "" {
			return false
		}
		object = true
	}
	return object
}

// reThemPlayer: "them" / "they" naming the event's player ("whenever a
// player casts a spell, they lose 2 life" -- Liesa; "... deals 4 damage to
// them" -- Scytheclaw Raptor).
var reThemPlayer = regexp.MustCompile(`\b(?:to them|they (?:lose|gain|draw|discard|mill|sacrifice|get))\b`)

// eventPlayerPronounTarget: a trigger whose event recorded a player (a
// caster, a drawer, the active player of "each player's upkeep") and
// whose text names "that player" / "them" exports the reference as base
// "that" / "them", which otherwise reads as the trigger's own source
// (Spellshock dealt its 2 damage to itself; Scytheclaw Raptor shot
// itself; Liesa drained her controller).
func eventPlayerPronounTarget(gs *GameState, f gameast.Filter) (Target, bool) {
	if f.Base != "that" && f.Base != "them" && f.Base != "they" {
		return Target{}, false
	}
	if gs == nil || len(gs.resolvingItems) == 0 {
		return Target{}, false
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil || it.Trigger == nil || !it.HasEventCtx || it.EventPerm != nil {
		return Target{}, false
	}
	raw := strings.ToLower(it.Trigger.Raw)
	if f.Base == "that" && !strings.Contains(raw, "that player") {
		return Target{}, false
	}
	if f.Base != "that" && !reThemPlayer.MatchString(raw) {
		return Target{}, false
	}
	seat, ok := thatPlayerEventSeat(gs)
	if !ok {
		return Target{}, false
	}
	return Target{Kind: TargetKindSeat, Seat: seat}, true
}

// reTheirTurn: "it's their turn" / "it's not their turn" / "it isn't that
// player's turn" -- a condition on the trigger's event player.
var reTheirTurn = regexp.MustCompile(`^it(?:'s| is| isn't)( not)? (?:their|that player's) turn$`)

// theirTurnCondition parses a "their turn" condition; negated reports the
// "not" / "isn't" form.
func theirTurnCondition(txt string) (negated, ok bool) {
	t := strings.ToLower(strings.TrimSpace(txt))
	t = strings.ReplaceAll(t, "’", "'")
	t = strings.TrimPrefix(t, "if ")
	m := reTheirTurn.FindStringSubmatch(t)
	if m == nil {
		return false, false
	}
	return m[1] != "" || strings.Contains(t, "isn't"), true
}

// thatPlayerControlsScope reports the event player of the resolving
// trigger when its text names a permanent "that player controls" and the
// filter carries no controller scope of its own.
func thatPlayerControlsScope(gs *GameState, f gameast.Filter) (int, bool) {
	if f.YouControl || f.OpponentControls || gs == nil || len(gs.resolvingItems) == 0 {
		return -1, false
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil || it.Trigger == nil || !strings.Contains(strings.ToLower(it.Trigger.Raw), "that player controls") {
		return -1, false
	}
	return thatPlayerEventSeat(gs)
}

// thatPlayerChooses: the resolving trigger says "of their choice".
func thatPlayerChooses(gs *GameState) bool {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return false
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	return it != nil && it.Trigger != nil && strings.Contains(strings.ToLower(it.Trigger.Raw), "of their choice")
}

// exileDiedCardFromGraveyard exiles a card that just died from its owner's
// graveyard. False when it is no longer there (a token, or already moved).
func exileDiedCardFromGraveyard(gs *GameState, c *Card) bool {
	if c == nil || c.Owner < 0 || c.Owner >= len(gs.Seats) || gs.Seats[c.Owner] == nil {
		return false
	}
	for _, g := range gs.Seats[c.Owner].Graveyard {
		if g == c {
			MoveCard(gs, c, c.Owner, "graveyard", "exile", "exile_died_card")
			return true
		}
	}
	return false
}

// resolveLoseHalfLife: "that player loses half their life, rounded
// up|down" (args[0] = "up" | "down").
func resolveLoseHalfLife(gs *GameState, src *Permanent, e *gameast.ModificationEffect) bool {
	seat, _, ok := resolvingTriggerEvent(gs)
	if !ok || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	life := gs.Seats[seat].Life
	if life <= 0 {
		return true
	}
	n := life / 2
	if strings.EqualFold(modArgString(e.Args, 0), "up") {
		n = (life + 1) / 2
	}
	LoseLife(gs, seat, n, sourceName(src))
	return true
}

// resolveCountersVarOnThis: "put that many +1/+1 counters on this
// creature" — the amount is the triggering event's.
func resolveCountersVarOnThis(gs *GameState, src *Permanent) bool {
	_, amount, ok := resolvingTriggerEvent(gs)
	if !ok || src == nil {
		return false
	}
	if amount > 0 {
		PutCountersTriggered(gs, src, "+1/+1", amount, src)
	}
	return true
}

var reEnergyCount = regexp.MustCompile(`you get (one|two|three|four|five|six|seven|eight|nine|ten|\d+) \{e\}`)

// resolveEnergyGain: "you get six {E}" / "you get that many {E}".
func resolveEnergyGain(gs *GameState, src *Permanent, e *gameast.ModificationEffect) bool {
	txt := strings.ToLower(modArgString(e.Args, 0))
	n := 0
	switch {
	case strings.Contains(txt, "that many"):
		_, amount, ok := resolvingTriggerEvent(gs)
		if !ok {
			return false
		}
		n = amount
	default:
		if m := reEnergyCount.FindStringSubmatch(txt); m != nil {
			words := map[string]int{"one": 1, "two": 2, "three": 3, "four": 4, "five": 5,
				"six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10}
			if v, ok := words[m[1]]; ok {
				n = v
			} else {
				n, _ = atoiSafe(m[1])
			}
		} else {
			n = strings.Count(txt, "{e}")
		}
	}
	if n > 0 {
		GainEnergy(gs, controllerSeat(src), n)
	}
	return true
}
