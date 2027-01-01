package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// residual_dies_return_grant.go — "Until end of turn, target creature gets
// +2/+0 and gains 'When this creature dies, return it to the battlefield
// tapped under its owner's control.'" (Supernatural Stamina), "Until end
// of turn, that creature gains '...'" after "Choose target creature"
// (Malakir Rebirth), Feign Death, Undying Malice; "target creature you
// control gains '... , then create a Wicked Role token attached to it'"
// (Not Dead After All). The whole sentence was
// residual text nothing ran. The quoted dies trigger is granted until end
// of turn (GrantTempAbilities) and resolves through the shared "return it
// to the battlefield" reader.

var reDiesReturnGrant = regexp.MustCompile(`^until end of turn, (target creature(?: you control)?|that creature) (?:gets \+(\d+)/\+(\d+) and )?gains "when this creature dies, (return it to the battlefield(?: tapped)? under its owner's control(?: with a [a-z+/0-9]+ counter on it)?(?:, then create an? [a-z]+ role token attached to it)?)\.?"$`)

func resolveDiesReturnGrant(gs *GameState, src *Permanent, raw string) bool {
	m := reDiesReturnGrant.FindStringSubmatch(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), "."))
	if m == nil || gs == nil || src == nil {
		return false
	}
	var p *Permanent
	if m[1] == "that creature" {
		p = chainReferentPermanent(gs)
	}
	if p == nil {
		f := gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true, YouControl: strings.HasSuffix(m[1], "you control")}
		for _, t := range PickTarget(gs, src, f) {
			if t.Kind == TargetKindPermanent && t.Permanent != nil {
				p = t.Permanent
				break
			}
		}
	}
	if p == nil || !permanentOnBattlefield(gs, p) {
		return false
	}
	if m[2] != "" {
		pw, _ := strconv.Atoi(m[2])
		tg, _ := strconv.Atoi(m[3])
		p.Modifications = append(p.Modifications, Modification{Power: pw, Toughness: tg, Duration: "until_end_of_turn", Timestamp: gs.NextTimestamp()})
		gs.InvalidateCharacteristicsCache()
	}
	trig := &gameast.Triggered{
		Trigger: gameast.Trigger{Event: "die"},
		Effect:  &gameast.ModificationEffect{ModKind: "parsed_effect_residual", Args: []interface{}{m[4]}},
		Raw:     "when this creature dies, " + m[4],
	}
	GrantTempAbilities(gs, p, []gameast.Ability{trig})
	gs.LogEvent(Event{
		Kind: "grant_ability", Seat: p.Controller, Source: sourceName(src),
		Details: map[string]interface{}{"target_card": p.Card.DisplayName(), "granted": "dies_return", "until_end_of_turn": true},
	})
	return true
}
