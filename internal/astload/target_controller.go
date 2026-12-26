package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// target_controller.go — #1321 (The Destined Thief).
//
// The parser sometimes drops the controller qualifier of a single target:
// "{U}, {T}: Another target creature you control can't be blocked this
// turn" decodes to Filter{base: creature, targeted, you_control: false},
// so the ability could be pointed at an opponent's creature (or at the
// Thief itself). When an ability's text names exactly one target and
// that target is qualified "you control" / "an opponent controls", and the
// ability carries exactly one targeted filter with no controller set,
// recover the qualifier (and "another" → exclude the source) from the text.

var (
	targetWordRE      = regexp.MustCompile(`\btargets?\b`)
	targetYouRE       = regexp.MustCompile(`\b(another )?target ((?:[a-z+/-]+ ){0,3}?[a-z+/-]+) you control\b`)
	targetOpponentRE  = regexp.MustCompile(`\b(another )?target ((?:[a-z+/-]+ ){0,3}?[a-z+/-]+) an opponent controls\b`)
	targetDontCtrlRE  = regexp.MustCompile(`you don't control|you do not control`)
	// "destroy target artifact you don't control" (Vandalblast; tape r10
	// g905): an opponent's permanent in free-for-all multiplayer.
	targetDontRE = regexp.MustCompile(`\btarget ((?:[a-z+/-]+ ){0,3}?[a-z+/-]+) you (?:don't|do not) control\b`)
	// #1292 (Master of Diversion): "tap target creature defending player
	// controls" — an opponent's creature, and specifically the defending
	// player's (the engine narrows "defending_player" to the attacked seat).
	targetDefendingRE = regexp.MustCompile(`\b(another )?target ((?:[a-z+/-]+ ){0,3}?[a-z+/-]+) defending player controls\b`)
	// "Whenever this creature deals combat damage to a player, destroy
	// target artifact that player controls" (Sunder Shaman, Throat
	// Slitter): the player the trigger's event named. Without the
	// qualifier the target was any creature/artifact on the table and in
	// multiplayer usually landed on a different opponent.
	targetThatPlayerRE = regexp.MustCompile(`\b(another )?target ((?:[a-z+/-]+ ){0,3}?[a-z+/-]+) that player controls\b`)
	filterType        = reflect.TypeOf(gameast.Filter{})
)

// targetedFilters collects pointers to every Targeted Filter reachable from v.
func targetedFilters(v reflect.Value, out *[]*gameast.Filter, depth int) {
	if depth > 24 || !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return
		}
		targetedFilters(v.Elem(), out, depth+1)
	case reflect.Struct:
		if v.Type() == filterType {
			if v.CanAddr() {
				f := v.Addr().Interface().(*gameast.Filter)
				if f.Targeted {
					*out = append(*out, f)
				}
			}
			return
		}
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				targetedFilters(v.Field(i), out, depth+1)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			targetedFilters(v.Index(i), out, depth+1)
		}
	}
}

func recoverTargetController(raw string, root interface{}) {
	r := strings.ToLower(raw)
	if r == "" || len(targetWordRE.FindAllString(r, -1)) != 1 {
		return
	}
	if targetDontCtrlRE.MatchString(r) {
		recoverTargetDontControl(r, root)
		return
	}
	you := targetYouRE.FindStringSubmatch(r)
	opp := targetOpponentRE.FindStringSubmatch(r)
	defending := false
	if you == nil && opp == nil {
		if opp = targetDefendingRE.FindStringSubmatch(r); opp != nil {
			defending = true
		}
	}
	if you == nil && opp == nil {
		recoverTargetThatPlayer(r, root)
		return
	}
	if (you == nil) == (opp == nil) {
		return
	}
	// The words between "target" and the qualifier must be the target's
	// own noun phrase ("creature", "artifact or creature", "attacking
	// creature"), not a clause that merely ends in "you control" ("any
	// target equal to the number of Shrines you control").
	m0 := you
	if m0 == nil {
		m0 = opp
	}
	for _, w := range strings.Fields(m0[2]) {
		switch w {
		case "equal", "number", "each", "where", "with", "as", "to", "from", "among",
			"for", "that", "this", "if", "the", "a", "an", "of", "player", "opponent",
			"discards", "gets", "gains", "deals", "and", "loses", "sacrifices":
			return
		}
	}
	var fs []*gameast.Filter
	targetedFilters(reflect.ValueOf(root), &fs, 0)
	if len(fs) != 1 {
		return
	}
	f := fs[0]
	if f.YouControl || f.OpponentControls {
		return
	}
	m := opp
	if you != nil {
		f.YouControl = true
		m = you
	} else {
		f.OpponentControls = true
		if defending {
			f.Extra = append(f.Extra, "defending_player")
		}
	}
	if m[1] != "" {
		for _, e := range f.Extra {
			if e == "another" {
				return
			}
		}
		f.Extra = append(f.Extra, "another")
	}
}

func postProcessTargetController(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			recoverTargetController(a.Raw, a)
		case *gameast.Triggered:
			recoverTargetController(a.Raw, a)
		case *gameast.Static:
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" {
				recoverTargetController(a.Raw, a)
			}
		}
	}
	for _, f := range card.Faces {
		postProcessTargetController(f)
	}
}

// ThatPlayerControlsExtra marks a target filter worded "target <noun> that
// player controls": the engine narrows it to the triggering event's player.
const ThatPlayerControlsExtra = "that_player_controls"

// recoverTargetThatPlayer: the ability names exactly one target, worded
// "target <noun> that player controls", and carries exactly one targeted
// filter with no controller scope. "For each opponent, ... target creature
// that player controls" iterates players instead and is left alone.
func recoverTargetThatPlayer(r string, root interface{}) {
	if strings.Contains(r, "for each") {
		return
	}
	m := targetThatPlayerRE.FindStringSubmatch(r)
	if m == nil {
		return
	}
	for _, w := range strings.Fields(m[2]) {
		switch w {
		case "equal", "number", "each", "where", "with", "as", "to", "from", "among",
			"for", "that", "this", "if", "the", "a", "an", "of", "player", "opponent",
			"discards", "gets", "gains", "deals", "and", "loses", "sacrifices":
			return
		}
	}
	var fs []*gameast.Filter
	targetedFilters(reflect.ValueOf(root), &fs, 0)
	if len(fs) != 1 || fs[0].YouControl || fs[0].OpponentControls {
		return
	}
	f := fs[0]
	for _, e := range f.Extra {
		if e == ThatPlayerControlsExtra {
			return
		}
	}
	f.Extra = append(f.Extra, ThatPlayerControlsExtra)
	if m[1] != "" {
		for _, e := range f.Extra {
			if e == "another" {
				return
			}
		}
		f.Extra = append(f.Extra, "another")
	}
}

// recoverTargetDontControl: the ability names exactly one target, worded
// "target <noun> you don't control", and carries exactly one targeted
// filter with no controller scope. "You don't control" is "an opponent
// controls" in a free-for-all game.
func recoverTargetDontControl(r string, root interface{}) {
	m := targetDontRE.FindStringSubmatch(r)
	if m == nil || len(targetDontCtrlRE.FindAllString(r, -1)) != 1 {
		return
	}
	for _, w := range strings.Fields(m[1]) {
		switch w {
		case "equal", "number", "each", "where", "with", "as", "to", "from", "among",
			"for", "that", "this", "if", "the", "a", "an", "of", "player", "opponent",
			"and":
			return
		}
	}
	var fs []*gameast.Filter
	targetedFilters(reflect.ValueOf(root), &fs, 0)
	if len(fs) != 1 || fs[0].YouControl || fs[0].OpponentControls {
		return
	}
	fs[0].OpponentControls = true
}
