package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
	"testing"
)

func TestCardFindings_GristPerCardCounter(t *testing.T) {
	c := auditGristInZone(t)
	if !isCreatureSpell(&gameengine.StackItem{Kind: "spell", Card: c}) {
		t.Error("AUDIT_MISMATCH: per-card creature counter excludes Grist")
	}
}
