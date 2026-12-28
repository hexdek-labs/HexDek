package per_card

import "github.com/hexdek/hexdek/internal/astload"

// HasAnyHandler reports whether any handler (enter, cast, resolve,
// activated or trigger) is registered for cardName, resolving names the
// same way dispatch does (DFC front faces, rename parentheticals).
func HasAnyHandler(cardName string) bool {
	reg := Global()
	reg.mu.RLock()
	defer reg.mu.RUnlock()
	for _, k := range lookupCandidates(cardName) {
		if len(reg.etb[k]) > 0 || len(reg.onCast[k]) > 0 || len(reg.onResolve[k]) > 0 ||
			len(reg.activated[k]) > 0 || len(reg.onTrigger[k]) > 0 {
			return true
		}
	}
	return false
}

// astload keeps a long-tail placeholder (instead of the grammar's parse)
// only for cards a handler here implements (astload/long_tail_yield.go).
func init() {
	astload.PlaceholderHandled = HasAnyHandler
}
