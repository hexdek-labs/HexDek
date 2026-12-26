package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// lose_life_per_each.go — "<player> loses N life for each <X>".
//
// The exporter renders the amount of "loses N life for each <X>" as the
// bare literal N and drops the multiplier (#1513: Shepherd of Rot,
// Stronghold Discipline, Gruesome Fate, Last Stand, Ishkanah ...), so the
// effect always drained N. resolveLoseLife recovers the multiplier from the
// resolving ability's (or spell sentence's) printed text and counts <X>
// per affected player.

var (
	reLoseLifePerEach = regexp.MustCompile(
		`\blos(?:e|es) (\d+|a|one|two|three|four|five) life for each ([^.;,]+)`)
	reLoseLifeAny = regexp.MustCompile(`\blos(?:e|es) (?:\d+|x|a|one|two|three|four|five|that much|half) life\b`)
)

var loseLifeWordNum = map[string]int{"a": 1, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5}

// loseLifePerEachRaw returns the printed text the resolving LoseLife node
// came from (resolvingNodeRaw).
func loseLifePerEachRaw(gs *GameState, e *gameast.LoseLife) string {
	return resolvingNodeRaw(gs, e)
}

// resolvingNodeRaw returns the printed text a resolving effect node came
// from: the resolving triggered/activated ability's text, or for a spell
// the sentence (typed_spell_effect Static) whose body is node.
func resolvingNodeRaw(gs *GameState, node gameast.Effect) string {
	if raw := resolvingAbilityRaw(gs); raw != "" {
		return raw
	}
	if gs == nil || node == nil || len(gs.resolvingItems) == 0 {
		return ""
	}
	item := gs.resolvingItems[len(gs.resolvingItems)-1]
	if item == nil || item.Card == nil || item.Card.AST == nil {
		return ""
	}
	for _, ab := range item.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || len(st.Modification.Args) == 0 {
			continue
		}
		if body, ok := st.Modification.Args[0].(gameast.Effect); ok && body == node {
			return st.Raw
		}
		// A step of a straight Sequence body shares the body's text
		// (Swallowed by Leviathan's counter after its surveil).
		if seq, ok := st.Modification.Args[0].(*gameast.Sequence); ok {
			for _, it := range seq.Items {
				if it == node {
					return st.Raw
				}
			}
		}
	}
	return ""
}

// loseLifePerEachClause returns the <X> of the text's single
// "lose(s) N life for each <X>" phrase when N == n. Text with more than one
// life-loss phrase is ambiguous (the node may be the other one) and
// returns false.
func loseLifePerEachClause(raw string, n int) (string, bool) {
	low := strings.ToLower(raw)
	if len(reLoseLifeAny.FindAllString(low, -1)) != 1 {
		return "", false
	}
	m := reLoseLifePerEach.FindStringSubmatch(low)
	if m == nil {
		return "", false
	}
	want, ok := loseLifeWordNum[m[1]]
	if !ok {
		for _, ch := range m[1] {
			want = want*10 + int(ch-'0')
		}
	}
	if want != n {
		return "", false
	}
	clause := strings.TrimSpace(m[2])
	// "... for each attacking creature they control if {B} was spent".
	for _, cut := range []string{" if ", " unless ", " and ", " then "} {
		if i := strings.Index(clause, cut); i >= 0 {
			clause = strings.TrimSpace(clause[:i])
		}
	}
	return clause, clause != ""
}

// loseLifePerEachCount counts <X> for the player at tgtSeat. "they
// control" / "their graveyard" read the affected player's side; "you" reads
// the source's controller; "on the battlefield" counts every battlefield.
// Returns false for a clause it cannot count honestly.
func loseLifePerEachCount(gs *GameState, src *Permanent, clause string, tgtSeat int) (int, bool) {
	if gs == nil || src == nil {
		return 0, false
	}
	c := strings.TrimSpace(clause)
	seat := src.Controller
	for _, sub := range []struct{ from, to string }{
		{" they control", " you control"},
		{" that player controls", " you control"},
		{" in their graveyard", " in your graveyard"},
		{" in that player's graveyard", " in your graveyard"},
		{" in their hand", " in your hand"},
		{" in that player's hand", " in your hand"},
	} {
		if strings.HasSuffix(c, sub.from) {
			c = strings.TrimSuffix(c, sub.from) + sub.to
			seat = tgtSeat
			break
		}
	}
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0, false
	}
	switch c {
	case "card in your hand", "cards in your hand":
		return len(gs.Seats[seat].Hand), true
	}
	if subj, ok := strings.CutSuffix(c, " on the battlefield"); ok {
		subj = strings.TrimSpace(subj)
		if subj == "" || strings.Contains(subj, " ") {
			return 0, false
		}
		subj = strings.TrimSuffix(subj, "s")
		n := 0
		for i := range gs.Seats {
			n += CountPermanentsByType(gs, i, subj)
		}
		return n, true
	}
	return forEachIterationCountFor(gs, src, seat, c)
}
