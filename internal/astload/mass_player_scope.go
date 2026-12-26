package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// mass_player_scope.go — "each/all <permanents> defending player controls"
// and "... that player controls" on a triggered ability.
//
// "Whenever this creature attacks, it deals 6 damage to each creature
// defending player controls" (Lord of Shatterskull Pass), "tap all
// creatures defending player controls" (Torrent Elemental), "it deals that
// much damage to each creature that player controls" (Balefire Dragon):
// the exporter drops the player qualifier and leaves an unscoped
// Filter{base: creature, quantifier: each}, so the effect hit every
// creature on the table, the attacker's own included. When the text names
// exactly one such scoped group and the effect carries exactly one
// unscoped each/all filter, recover the scope: "defending_player" (narrowed
// to the attacked seat) or that_player_controls (narrowed to the
// trigger's event player).

var massPlayerScopeRE = regexp.MustCompile(`\b(?:each|all) (?:other )?((?:[a-z+/-]+ ){0,3}?[a-z+/-]+) (defending player|that player) controls\b`)

func recoverMassPlayerScope(t *gameast.Triggered) {
	if t == nil || t.Effect == nil {
		return
	}
	r := strings.ToLower(t.Raw)
	ms := massPlayerScopeRE.FindAllStringSubmatch(r, -1)
	if len(ms) != 1 || strings.Contains(r, "for each") {
		return
	}
	m := ms[0]
	for _, w := range strings.Fields(m[1]) {
		switch w {
		case "equal", "number", "where", "as", "to", "from", "among", "for",
			"this", "if", "the", "a", "an", "of", "player", "opponent", "and":
			return
		}
	}
	var fs []*gameast.Filter
	massFilters(reflect.ValueOf(t.Effect), &fs, 0)
	var open []*gameast.Filter
	for _, f := range fs {
		switch strings.ToLower(strings.TrimSpace(f.Base)) {
		case "player", "players", "opponent", "opponents", "each_opponent", "you",
			"self", "this", "it", "that_thing", "that_creature":
			continue
		}
		if !f.YouControl && !f.OpponentControls {
			open = append(open, f)
		}
	}
	if len(open) != 1 {
		return
	}
	f := open[0]
	for _, e := range f.Extra {
		if e == "defending_player" || e == ThatPlayerControlsExtra {
			return
		}
	}
	if m[2] == "defending player" {
		f.OpponentControls = true
		f.Extra = append(f.Extra, "defending_player")
		return
	}
	f.Extra = append(f.Extra, ThatPlayerControlsExtra)
}

func postProcessMassPlayerScope(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		if t, ok := ab.(*gameast.Triggered); ok {
			recoverMassPlayerScope(t)
		}
	}
	for _, f := range card.Faces {
		postProcessMassPlayerScope(f)
	}
}
