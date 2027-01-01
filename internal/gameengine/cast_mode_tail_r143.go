package gameengine

// Reaching cast-mode state from a resolving spell's own text (r143).
//
// r137 built castModeSatisfied and wired it into one reader (split
// second), and filed the rest plainly:
//
//	"The if_intervening_tail path needs it too and CANNOT have it yet:
//	 that handler receives a *Permanent, and for an instant or sorcery
//	 that is a synthetic transient with no CostMeta, so the StackItem
//	 does not reach it. gs.ResolvingCards holds *Card, not *StackItem."
//
// That is the gap this closes. gs.resolvingItems (stack.go) now carries
// the item alongside the card, and the if_intervening_tail handler asks
// the predicate instead of assuming.
//
// 152 corpus cards carry a cast_mode_check, every one of them as arg 0 of
// an if_intervening_tail: kicked 98, from_graveyard 14, bargained 9,
// five_or_more_mana_spent 9, additional_cost_paid 8, from_exile 4,
// foretold 3, madness_cost_paid 3, prowl_cost_paid 2, surge_cost_paid 1,
// from_hand 1. Only the modes castModeSatisfied can actually evaluate
// change behaviour; the rest stay on the old "assume true" path, because
// AN UNKNOWN IS NOT A FALSE and answering "no" would strip effects off
// cards that earned them.

// currentResolvingSpell returns the StackItem of the SPELL currently
// resolving, if the innermost resolution is a spell and it is the spell
// whose text `src` represents.
//
// Both conditions matter. The innermost item may be a triggered or
// activated ability — its CostMeta describes the ABILITY, not the spell
// that made the permanent, so asking it "was this kicked" would read the
// wrong object's cast-time state. And a tail belonging to some other
// permanent's text must not be answered from this item either. When the
// match fails the caller gets nil and falls back to the old behaviour,
// which is the safe direction.
func currentResolvingSpell(gs *GameState, src *Permanent) *StackItem {
	if gs == nil || src == nil || src.Card == nil {
		return nil
	}
	if len(gs.resolvingItems) == 0 {
		return nil
	}
	item := gs.resolvingItems[len(gs.resolvingItems)-1]
	if item == nil || item.Card == nil {
		return nil
	}
	// A spell has no Source permanent; an ability does.
	if item.Source != nil {
		return nil
	}
	if item.Kind != "" && item.Kind != "spell" {
		return nil
	}
	if item.Card != src.Card {
		return nil
	}
	return item
}

// castModeConditionArg reads a cast_mode_check mode off an
// if_intervening_tail's condition argument. The real corpus shape, read
// off the live dataset, is:
//
//	args[0] = Modification{kind: "cast_mode_check", args: ["kicked"]}
//	args[1] = "it also deals 4 damage to target player or planeswalker"
func castModeConditionArg(arg interface{}) (mode string, ok bool) {
	kind, args, ok := modShape(arg)
	if !ok || kind != "cast_mode_check" || len(args) < 1 {
		return "", false
	}
	mode, _ = args[0].(string)
	if mode == "" {
		return "", false
	}
	return mode, true
}

// controlsTypeTailCondition reads a controls_permanent_type condition
// ("if you control an artifact") off an if_intervening_tail's first arg.
func controlsTypeTailCondition(arg interface{}) (string, bool) {
	kind, args, ok := modShape(arg)
	if !ok || kind != "controls_permanent_type" || len(args) < 1 {
		return "", false
	}
	t, _ := args[0].(string)
	return t, t != ""
}

// interveningTailAllows decides whether an if_intervening_tail's body
// should resolve.
//
// It returns (allow, decided). decided=false means the engine could not
// answer and the caller must keep its previous behaviour — the handler's
// long-standing "the condition is assumed true" policy. Only a mode that
// is both a recognised cast_mode_check AND evaluable against the real
// resolving spell produces decided=true.
func interveningTailAllows(gs *GameState, src *Permanent, args []interface{}) (allow, decided bool) {
	if len(args) == 0 {
		return false, false
	}
	// "If they do, ..." / "If that player doesn't, ..." after a
	// counter-unless (counter_unless_riders.go).
	if allow, decided, matched := unlessResponseTailAllows(gs, src, args[0]); matched {
		return allow, decided
	}
	// #1260 — "if {G} was spent to cast this spell, ..."
	if need, ok := spentColorsTailCondition(args[0]); ok {
		return spentColorsAllow(gs, src, need)
	}
	// "If you control an artifact, ..." (Unlicensed Disintegration):
	// decided from the controller's battlefield.
	if typ, ok := controlsTypeTailCondition(args[0]); ok {
		if src == nil || src.Controller < 0 || src.Controller >= len(gs.Seats) {
			return false, false
		}
		return countControlledByType(gs, src.Controller, typ) > 0, true
	}
	// "If you control a Wizard / another Hero, ..." (if_tail_decidable.go).
	if noun, another, ok := controlsNounTailCondition(args[0]); ok {
		return controlsNounTailAllows(gs, src, noun, another), true
	}
	// A condition written as text the engine evaluates.
	if c, ok := textTailCondition(args[0]); ok {
		return evalCondition(gs, src, c), true
	}
	// "If you control six or more lands, ..." (Scute Swarm): a plain
	// card-type count; any other noun is left undecided.
	if n, typ, ok := controlsCountTailCondition(args[0]); ok {
		if src == nil || src.Controller < 0 || src.Controller >= len(gs.Seats) {
			return false, false
		}
		return countPermanentsByTypeLayered(gs, src.Controller, typ) >= n, true
	}
	// "If its mana value was N or less, ..." (Seedship Impact): the
	// spell's target, by its last-known mana value.
	if n, ok := targetMVTailCondition(args[0]); ok {
		return targetMVTailAllows(gs, src, n)
	}
	// "If it was a creature card, ..." (card_type_check_tail.go): an
	// undecidable check does nothing rather than assume true.
	if spec, ok := cardTypeCheckArg(args[0]); ok {
		if allow, decided := cardTypeCheckTailAllows(gs, spec); decided {
			return allow, true
		}
		return false, true
	}
	mode, ok := castModeConditionArg(args[0])
	if !ok {
		return false, false
	}
	item := currentResolvingSpell(gs, src)
	if item == nil {
		return false, false
	}
	satisfied, known := castModeSatisfied(item, mode)
	if !known {
		return false, false
	}
	return satisfied, true
}

// controlsCountTailCondition reads controls_count_threshold [N, "<plural
// card type>", "or_more"] ("if you control six or more lands").
func controlsCountTailCondition(arg interface{}) (n int, typ string, ok bool) {
	kind, args, ok := modShape(arg)
	if !ok || kind != "controls_count_threshold" || len(args) < 3 {
		return 0, "", false
	}
	if mode, _ := args[2].(string); mode != "or_more" {
		return 0, "", false
	}
	switch v := args[0].(type) {
	case int:
		n = v
	case float64:
		n = int(v)
	default:
		return 0, "", false
	}
	noun, _ := args[1].(string)
	switch noun {
	case "lands", "creatures", "artifacts", "enchantments", "planeswalkers":
		return n, noun[:len(noun)-1], n > 0
	}
	return 0, "", false
}
