package gameengine

import (
	"regexp"
	"sync"
)

// percard_ltb_state_hook.go — per_card "permanent_ltb" handlers on cards
// whose printed text has no leaves-the-battlefield trigger.
//
// Many per_card handlers listen on permanent_ltb only to clean up after
// their own card: return what an "exile ... until this creature leaves the
// battlefield" card exiled (Gelatinous Cube, Banisher Priest; the return is
// part of a duration, not a triggered ability), or unregister a damage
// replacement (Mechanized Warfare). Registered as triggers, they put an
// ability on the stack every time ANY permanent left the battlefield and
// resolved it doing nothing (tape r6 g501: Gelatinous Cube, Mechanized
// Warfare). When the card's text has no "when(ever) ... leaves the
// battlefield / dies / is put into a graveyard / is exiled / is returned"
// trigger, such a handler is bookkeeping: it runs immediately and never
// goes on the stack (CR 603.2 — there is no triggered ability to put
// there).

var reLTBTriggerText = regexp.MustCompile(`\b(when|whenever)\b[^,.]*\b(leaves? the battlefield|dies|die|put into (a|your|an opponent's|its owner's|their owner's) graveyard|exiled|returned to)`)

var perCardLTBStateHookMemo sync.Map // *gameast.CardAST -> bool

// PerCardLTBIsStateHook reports whether a per-card permanent_ltb handler on
// perm is bookkeeping rather than a printed triggered ability.
// Conservative: false whenever the card's text can't be trusted or
// mentions such a trigger.
func PerCardLTBIsStateHook(perm *Permanent) bool {
	if perm == nil || perm.Card == nil || perm.Card.AST == nil {
		return false
	}
	if v, ok := perCardLTBStateHookMemo.Load(perm.Card.AST); ok {
		return v.(bool)
	}
	texts, ok := perCardScopeTexts(perm.Card)
	res := ok && len(texts) > 0
	if res {
		for _, t := range texts {
			if reLTBTriggerText.MatchString(t) {
				res = false
				break
			}
		}
	}
	perCardLTBStateHookMemo.Store(perm.Card.AST, res)
	return res
}
