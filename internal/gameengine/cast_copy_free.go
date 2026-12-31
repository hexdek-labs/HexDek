package gameengine

// cast_copy_free.go — "copy the exiled card. If you do, you may cast the
// copy without paying its mana cost" (Isochron Scepter; the same shape on
// Spellbinder, Mizzix's Mastery-style effects). CR 707.12: a copy of a
// card cast this way is a spell on the stack that is a copy; it ceases to
// exist as it leaves the stack (707.10). The Scepter handler built the
// copy and only ran per-card resolve hooks, so a Lightning Bolt imprint
// dealt no damage.

// CastCopyOfCardFree casts a copy of card for seat without paying its mana
// cost: targets are announced, cast triggers fire, players get priority
// and the copy resolves like any spell. Returns the stack item.
func CastCopyOfCardFree(gs *GameState, seat int, card *Card) *StackItem {
	if gs == nil || card == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return nil
	}
	cp := card.DeepCopy()
	cp.Owner = seat
	cp.FaceDown = false
	item := &StackItem{
		Kind:       "spell",
		Controller: seat,
		Card:       cp,
		IsCopy:     true,
		Effect:     collectSpellEffect(cp),
		CostMeta:   map[string]interface{}{"cast_without_paying": true},
	}
	if f, eff, ok := announceSpellTargetSpec(item); ok {
		src := &Permanent{Card: cp, Controller: seat, Owner: seat, Flags: map[string]int{}}
		item.Targets = AnnounceTargetsForEffect(gs, src, seat, f, eff)
	}
	PushStackItem(gs, item)
	IncrementCastCount(gs, seat)
	RecordCast(gs, seat, cp, 0)
	fireCastTriggersFromZone(gs, seat, cp, ZoneExile)
	FireCastTriggerObservers(gs, cp, seat, false)
	InvokeCastHook(gs, item)
	PriorityRound(gs)
	if len(gs.Stack) > 0 && gs.Stack[len(gs.Stack)-1] == item {
		ResolveStackTop(gs)
		StateBasedActions(gs)
	}
	return item
}
