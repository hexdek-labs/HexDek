package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// mod_kind_keyword_grant.go — generic handler for the inert `keyword_grant`
// scaffold KIND (63 static occurrences):
//
//	"[Other] creatures you control have <keyword>." (Aggressive Mammoth →
//	trample, Rage Reflection → double strike, Vela the Night-Clad →
//	intimidate, Smellerbee → haste, …)
//
// A keyword anthem (a "lord" granting an evergreen keyword to your
// creatures). The parser emits keyword_grant with Layer=null, so
// registerASTStaticEffects skipped it at its Layer!="" gate and
// resolve_helpers.go merely logged it inert — the keyword was never
// conferred. Now that combat + targeting honor layer-6 keyword grants
// (the hex-dev-keywords-10 p.HasKeyword∪gs.HasKeywordOf fix), this
// confers a real, gameplay-affecting keyword.
//
// Args layout: [keyword, (scope?)]. scope == "other" excludes the source
// itself; otherwise all creatures the source's controller controls.
// Reuses the attachment-buff evergreen whitelist so only keywords the
// engine actually honors are granted (no garbage strings).
//
// Registered from RegisterContinuousEffectsForPermanent (layers.go),
// alongside registerAttachmentBuffs / registerAuraGrants, independently of
// the Layer!="" gate.

func registerKeywordGrantStatics(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	src := p
	for i, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "keyword_grant" {
			continue
		}
		args := st.Modification.Args
		if len(args) == 0 {
			continue
		}
		kw, ok := args[0].(string)
		if !ok {
			continue
		}
		kw = strings.ToLower(strings.TrimSpace(kw))
		if kw == "" || !creatureAnthemKeyword(kw) {
			continue // skip non-evergreen / unrecognized keywords
		}
		other := false
		if len(args) >= 2 {
			if s, ok := args[1].(string); ok && s == "other" {
				other = true
			}
		}
		disc := itoaLayers(i)
		pred := func(_ *GameState, t *Permanent) bool {
			if t == nil || t.Controller != src.Controller {
				return false
			}
			if other && t == src {
				return false
			}
			return true
		}
		registerKeywordGrant(gs, p, kw, "ast-kw-anthem-"+disc+"-"+kw, pred)
	}
	registerPermanentsHaveKeywordStatics(gs, p)
}

// anthemExtraKeywords are keyword abilities a creature anthem can grant
// beyond the attachment-buff evergreen list; each one's mechanic reads
// the layer-aware keyword query (keywordActive), so the grant takes
// effect: melee (Adriana, Captain of the Guard), wither (Massacre Girl,
// Known Killer), prowess, exalted, extort, myriad (#1399).
var anthemExtraKeywords = map[string]bool{
	"melee": true, "wither": true, "prowess": true, "exalted": true,
	"extort": true, "myriad": true, "flanking": true,
	// Riot is read as the creature enters (ApplyRiot), so a granted riot
	// works once the grant reaches the entering creature.
	"riot": true,
}

func creatureAnthemKeyword(kw string) bool {
	return attachmentGrantableKeywords[kw] || anthemExtraKeywords[kw]
}

// registerPermanentsHaveKeywordStatics handles the permanents_have_keyword
// kind, "creatures you control have <keyword>" (18 rows; Massacre Girl,
// Known Killer's wither). It had no handler, so the keyword was never
// granted. Args: [scope, keyword...]. Only the creature scope is applied:
// registerKeywordGrant grants to creatures, and "artifacts/lands/other
// permanents you control have …" also covers noncreatures.
func registerPermanentsHaveKeywordStatics(gs *GameState, p *Permanent) {
	src := p
	for i, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "permanents_have_keyword" || st.Condition != nil {
			continue
		}
		args := st.Modification.Args
		if len(args) < 2 {
			continue
		}
		if scope, _ := args[0].(string); scope != "creatures" {
			continue
		}
		for j, a := range args[1:] {
			kw, ok := a.(string)
			if !ok {
				continue
			}
			kw = strings.ToLower(strings.TrimSpace(kw))
			if kw == "" || !creatureAnthemKeyword(kw) {
				continue
			}
			pred := func(_ *GameState, t *Permanent) bool {
				return t != nil && t.Controller == src.Controller
			}
			registerKeywordGrant(gs, p, kw, "ast-have-kw-"+itoaLayers(i)+"-"+itoaLayers(j)+"-"+kw, pred)
		}
	}
}
