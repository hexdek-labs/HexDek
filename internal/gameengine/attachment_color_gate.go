package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// attachment_color_gate.go — "As long as enchanted creature is white, it
// gets +1/+1 and has lifelink" / "... is blue, it gets +1/+1 and can't be
// blocked" (Steel of the Godhead and its cycle). The conditional_static was
// registered by nothing (tape r6 g502: Lyse Hext, white and blue, got
// neither bonus). The colour is read from the creature's card colours: the
// predicate runs inside the layer computation, so it can't ask for the
// layered colour without recursing.
var reAttachedColorGate = regexp.MustCompile(`^as long as (?:enchanted|equipped) creature is (white|blue|black|red|green), it gets ([+-]\d+)/([+-]\d+)(?: and (?:has ([a-z ]+)|(can't be blocked)))?$`)

func registerAttachedColorGates(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	for i, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil {
			continue
		}
		raw := strings.TrimRight(strings.ToLower(strings.TrimSpace(st.Raw)), ".")
		m := reAttachedColorGate.FindStringSubmatch(raw)
		if m == nil {
			continue
		}
		letter := blockerColorLetter[m[1]]
		pow, _ := strconv.Atoi(m[2])
		tough, _ := strconv.Atoi(m[3])
		src := p
		pred := func(_ *GameState, t *Permanent) bool {
			return src.AttachedTo != nil && t == src.AttachedTo && t.Card != nil && CardHasColor(t.Card, letter)
		}
		disc := "ast-attach-colorgate-" + itoaLayers(i)
		registerAnthemPT(gs, p, pow, tough, disc, pred)
		kw := strings.TrimSpace(m[4])
		switch {
		case m[5] != "":
			registerKeywordGrant(gs, p, "unblockable", disc+"-unblockable", pred)
		case kw != "" && attachmentGrantableKeywords[kw]:
			registerKeywordGrant(gs, p, kw, disc+"-"+kw, pred)
		}
	}
}
