package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// its_controller_damage.go — "Whenever a goaded creature attacks, it deals
// 1 damage to its controller." (Vengeful Ancestor). The exporter writes
// the Damage target as Filter{base: "its"}, which names no player, so the
// damage landed nowhere. "Its controller" in a trigger about another
// object is that object's controller; the engine reads base
// "its_controller" that way (trigger_event_ctx.go
// eventObjectControllerTarget).

var itsControllerDamageRE = regexp.MustCompile(`\bit deals \d+ damage to its controller$`)

func postProcessItsControllerDamage(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok || !itsControllerDamageRE.MatchString(strings.ToLower(strings.TrimSpace(t.Raw))) {
			continue
		}
		if d, ok := t.Effect.(*gameast.Damage); ok && d.Target.Base == "its" {
			d.Target.Base = "its_controller"
		}
	}
	for _, f := range card.Faces {
		postProcessItsControllerDamage(f)
	}
}
