package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// dual_self_another.go — "Whenever this creature or another <X> dies /
// enters" triggers.
//
// The exporter writes these as the bucket events self_and_another /
// self_and, which the engine aliased to {etb, attack} ("when ~ enters or
// attacks"). None of the ~80 corpus triggers carrying them is an
// enters-or-attacks trigger, so:
//
//	Midnight Entourage, Vengeful Dead, Zulaport Cutthroat, Omnath, Locus
//	of Rage … ("this creature or another <X> dies") fired when the
//	creature entered and whenever it attacked, never when it or another
//	<X> died;
//	Darksteel Splicer, Ayara, Sethron … ("this creature or another <X>
//	you control enters") fired on their own entry and attack, never for
//	another <X>.
//
// The effect also often carries the rest of the trigger clause ("aetherborn
// you control dies, you draw a card and you lose 1 life"), which no effect
// matcher accepts.
//
// This pass rebinds the event from the trigger's verb — dies to
// die_or_another, enters to etb_or_another (both dual self + observer
// events the engine dispatches) — and strips the clause residue off a raw
// text effect. Leaves-the-battlefield forms go to ltb_or_another and
// returned-to-hand forms to bounce_or_another, both dispatched by the
// engine's zone-change walks (dualLeaveMatches, #1483). Attack forms ("~ and at least one other
// creature attack") keep their event.
var dualSelfEvents = map[string]bool{
	"self_and_another": true,
	"self_and":         true,
}

var dualSelfHeadRE = regexp.MustCompile(`^whenever (?:this [a-z]+|~) or (another .+)$`)

func dualSelfVerbEvent(rest string) string {
	switch {
	case strings.Contains(rest, " leaves the battlefield"):
		return "ltb_or_another"
	case strings.Contains(rest, " is returned to"):
		return "bounce_or_another"
	case strings.HasSuffix(rest, " dies"), strings.HasSuffix(rest, " die"):
		return "die_or_another"
	case strings.Contains(rest, " enters"), strings.Contains(rest, " enter "), strings.HasSuffix(rest, " enter"):
		return "etb_or_another"
	}
	return ""
}

func postProcessDualSelfAnother(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok || t.Trigger.Actor != nil || !dualSelfEvents[strings.ToLower(t.Trigger.Event)] {
			continue
		}
		raw := strings.ToLower(strings.TrimSpace(t.Raw))
		head := raw
		if i := strings.Index(raw, ","); i > 0 {
			head = raw[:i]
		}
		m := dualSelfHeadRE.FindStringSubmatch(head)
		if m == nil {
			continue
		}
		ev := dualSelfVerbEvent(m[1])
		if ev == "" {
			continue
		}
		t.Trigger.Event = ev
		// The effect text may begin with the clause after "or another"
		// (with or without "another").
		if mod, ok := t.Effect.(*gameast.ModificationEffect); ok && len(mod.Args) > 0 {
			if s, ok := mod.Args[0].(string); ok {
				rest := strings.TrimPrefix(m[1], "another ")
				for _, pre := range []string{m[1] + ", ", rest + ", "} {
					if strings.HasPrefix(strings.ToLower(s), pre) && len(s) > len(pre) {
						mod.Args[0] = s[len(pre):]
						mod.ModKind = "untyped_effect"
						break
					}
				}
			}
		}
	}
	for _, f := range card.Faces {
		postProcessDualSelfAnother(f)
	}
}
