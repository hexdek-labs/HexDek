package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// paid_cost_attached.go — "you may pay {1}{G} if this permanent is attached
// to a creature you control. If you do, create a token that's a copy of
// that creature." (Springheart Nantuko, bestowed). The exporter keeps the
// "if ..." clause inside the optional cost's text, so the cost never
// matched a payable shape, and "that creature" read as the land that
// entered. The clause is a precondition of paying; "that creature" is the
// creature this permanent is attached to.

const paidCostAttachedClause = " if this permanent is attached to a creature you control"

// splitPaidCostAttachedClause strips the clause from the cost. ok=false
// when the clause is present and false (nothing can be paid). The body's
// "that" copy target is rebound to the enchanted creature.
func splitPaidCostAttachedClause(gs *GameState, src *Permanent, c *gameast.Condition, body gameast.Effect) (*gameast.Condition, gameast.Effect, bool) {
	if c == nil || len(c.Args) == 0 {
		return c, body, true
	}
	name, _ := c.Args[0].(string)
	rest, found := strings.CutSuffix(strings.ToLower(strings.TrimSpace(name)), paidCostAttachedClause)
	if !found {
		return c, body, true
	}
	if src == nil || src.AttachedTo == nil || !permanentOnBattlefield(gs, src.AttachedTo) ||
		!gs.IsCreatureOf(src.AttachedTo) || src.AttachedTo.Controller != src.Controller {
		return c, body, false
	}
	cp := *c
	cp.Args = append([]interface{}{rest}, c.Args[1:]...)
	if cpy, ok := body.(*gameast.CopyPermanent); ok {
		switch strings.ToLower(cpy.Target.Base) {
		case "that", "that_creature", "that creature", "it":
			b := *cpy
			b.Target.Base = "enchanted"
			body = &b
		}
	}
	return &cp, body, true
}
