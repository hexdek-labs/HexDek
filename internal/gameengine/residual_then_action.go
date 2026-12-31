package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// residual_then_action.go — "<instruction>, then <keyword action>" left as
// one residual sentence: "Draw two cards, then proliferate" (Tezzeret's
// Gambit), "Return it to its owner's hand, then scry 2", "Create a Food
// token, then investigate". Each half is a whole instruction; the family
// handlers refuse a sentence with a second instruction in it, so the spell
// did nothing. The first half resolves through the residual reader, and
// only if it did does the keyword action follow (the action never names
// what the first half acted on).

var reResidualThenKeywordAction = regexp.MustCompile(`^(.+), then (proliferate|scry \d+|surveil \d+|investigate)$`)

func resolveResidualThenKeywordAction(gs *GameState, src *Permanent, raw string) bool {
	m := reResidualThenKeywordAction.FindStringSubmatch(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), "."))
	if m == nil || gs == nil {
		return false
	}
	if !resolveResidualByText(gs, src, m[1]) {
		return false
	}
	ResolveEffect(gs, src, &gameast.ModificationEffect{ModKind: "keyword_action", Args: []interface{}{m[2]}})
	return true
}
