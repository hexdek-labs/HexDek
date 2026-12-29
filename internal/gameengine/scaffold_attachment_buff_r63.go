package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// scaffold_attachment_buff_r63.go — generic handler for the inert
// attachment-buff scaffold KINDS (r63 scaffold-kind coverage):
//
//	aura_buff        (274 cards) — "Enchanted creature gets +X/+Y."
//	aura_buff_grant  (153 cards) — "Enchanted creature gets +X/+Y and has <kw>."
//	equip_buff_grant (130 cards) — "Equipped creature gets +X/+Y and has <kw>."
//	equip_buff       (179 cards) — "Equipped creature gets +X/+Y."
//
// These are emitted by the parser with Layer="" (null), so the existing
// registerASTStaticEffects loop — which skips any Modification whose
// Layer is empty — never reached them, and resolve_helpers.go's static
// no-op block only logged them. ~557 card-appearances were completely
// inert: auras/equipment attached but conferred no P/T or keywords.
// (The older enchanted_creature_pt case now has ZERO dataset occurrences;
// the parser emits aura_buff in its place.)
//
// We model each as §613 continuous effects on the attached creature,
// reusing the same layer helpers the anthem/lord kinds use:
//   - registerAnthemPT   (layer 7c P/T modify) for the +X/+Y portion.
//   - registerKeywordGrant (layer 6 ability add) for each granted keyword.
// The predicate is dynamic (re-reads AttachedTo each characteristic
// computation), so re-equipping / re-targeting follows automatically and
// UnregisterContinuousEffectsForPermanent cleans up on leave-play.

// attachmentBuffKinds is the set of AST Modification kinds this file owns.
var attachmentBuffKinds = map[string]bool{
	"aura_buff":        true,
	"aura_buff_grant":  true,
	"equip_buff_grant": true,
	// Plain "Equipped creature gets +X/+Y." (179 prod Equipment:
	// Skullclamp, Bloodthorn Flail, Slayer's Plate, Deathrender, ...)
	// was missing here, so those Equipment conferred nothing (tape r5
	// g406, Skullclamp's +1/-1).
	"equip_buff": true,
}

// attachmentGrantableKeywords whitelists the evergreen keywords we grant
// from a _grant clause. Restricted to keywords the engine actually honors
// (combat.go HasKeyword / layers HasKeywordOf) so we never inject inert or
// garbage keyword strings. Protection / ward / inline quoted abilities are
// deliberately skipped — they need their own modeling, not a bare keyword.
var attachmentGrantableKeywords = map[string]bool{
	"flying": true, "trample": true, "deathtouch": true, "lifelink": true,
	"first strike": true, "double strike": true, "vigilance": true,
	"haste": true, "menace": true, "reach": true, "defender": true,
	"hexproof": true, "shroud": true, "indestructible": true, "fear": true,
	"intimidate": true, "skulk": true, "horsemanship": true, "infect": true,
	"toxic": true, "flash": true,
	"nonbasic landwalk": true, // LandwalkType (Trailblazer's Boots)
	// Prowess is honored by the cast observer (cast_counts.go,
	// keywordActive); Wizard's Staff's "Equipped creature has prowess"
	// was dropped here (tape r7 g602).
	"prowess": true,
}

// registerAttachmentBuffs scans a permanent's AST for attachment-buff
// static abilities and registers their continuous effects. Called from
// RegisterContinuousEffectsForPermanent at ETB, independently of the
// Layer!="" gate in registerASTStaticEffects (these kinds carry no layer).
func registerAttachmentBuffs(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	src := p
	attachedPred := func(gs *GameState, t *Permanent) bool {
		// While the attachment is a copy of something else (Saheeli,
		// Sublime Artificer's −2: Skullclamp becomes a copy of
		// Swiftfoot Boots until end of turn), its own printed buff is
		// gone (CR 707.2; tape r8 g706 #337-#344: the copied Skullclamp
		// still gave +1/-1).
		return src.AttachedTo != nil && t == src.AttachedTo && !permIsCopyOfSomethingElse(gs, src)
	}
	for i, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil {
			continue
		}
		mod := st.Modification
		disc := itoaLayers(i)
		// "Equipped creature gets +1/+1 for each ..." exported as a
		// one-shot typed Buff or an empty pt_scale_by_counters
		// (attachment_scaling_buff.go).
		if registerAttachmentScalingBuff(gs, p, st, disc, attachedPred) {
			continue
		}
		if !attachmentBuffKinds[mod.ModKind] {
			continue
		}
		// "gets +1/+1 for each enchantment you control and has first
		// strike" (Ethereal Armor): the per-count bonus and the keyword
		// tail are in the raw text only (attachment_buff_for_each.go).
		if registerAttachmentBuffForEach(gs, p, st.Raw, disc, attachedPred) {
			continue
		}
		// Args layout: [powerDelta, toughnessDelta, (keywordClause?), Filter].
		pow, tough := extractPT(mod.Args, 0, 0)
		if pow != 0 || tough != 0 {
			registerAnthemPT(gs, p, pow, tough, "ast-attach-pt-"+disc, attachedPred)
		}
		// The _grant variants carry a keyword clause as a string arg
		// (Args[2]); plain aura_buff has only ints + the Filter, so no
		// string arg is found and no keyword is granted.
		clause := firstStringArg(mod.Args)
		if clause == "" {
			// "Enchanted creature gets +2/+2, has first strike and
			// vigilance, and is a legendary Soldier ..." exports as a plain
			// aura_buff with the keyword clause left in the raw text only
			// (tape r8 g702: Super-Soldier Serum).
			clause = attachmentRawHasClause(st.Raw)
		}
		if clause == "" {
			continue
		}
		for _, kw := range parseAttachmentKeywords(clause) {
			registerKeywordGrant(gs, p, kw, "ast-attach-kw-"+disc+"-"+kw, attachedPred)
		}
	}
}

// attachmentRawHasClause returns the keyword list after "has" in an
// attachment buff's raw text ("gets +2/+2, has first strike and vigilance,
// and is a legendary soldier ..." -> "first strike and vigilance").
func attachmentRawHasClause(raw string) string {
	low := strings.ToLower(raw)
	i := strings.Index(low, ", has ")
	if i < 0 {
		i = strings.Index(low, " and has ")
		if i < 0 {
			return ""
		}
		i += len(" and has ")
	} else {
		i += len(", has ")
	}
	rest := low[i:]
	for _, stop := range []string{", and is ", ", and ", " and is ", "."} {
		if j := strings.Index(rest, stop); j >= 0 {
			rest = rest[:j]
		}
	}
	return strings.TrimSpace(rest)
}

// firstStringArg returns the first string element of args (the keyword
// clause in _grant kinds), or "" if none. Ints (P/T) and the Filter dict
// are not strings, so this isolates the clause.
func firstStringArg(args []interface{}) string {
	for _, a := range args {
		if s, ok := a.(string); ok && s != "" {
			return s
		}
	}
	return ""
}

// parseAttachmentKeywords harvests whitelisted evergreen keywords from a
// grant clause such as "trample and lifelink" or "protection from white
// and from black". Any portion at or after an inline quoted ability (a
// double quote) is dropped, and unrecognized words are ignored.
func parseAttachmentKeywords(clause string) []string {
	clause = strings.ToLower(clause)
	if idx := strings.Index(clause, "\""); idx >= 0 {
		clause = clause[:idx]
	}
	clause = strings.ReplaceAll(clause, " and ", ",")
	var out []string
	seen := map[string]bool{}
	protection := false
	for _, part := range strings.Split(clause, ",") {
		k := strings.TrimSpace(part)
		// "protection from creatures", "protection from white and from
		// black": granted as the keyword text the protection profile
		// reads (protection_granted.go). Tape r8 g702: Unquestioned
		// Authority's protection from creatures was dropped.
		if strings.HasPrefix(k, "protection from ") {
			protection = true
		} else if protection && strings.HasPrefix(k, "from ") {
			k = "protection " + k
		} else {
			protection = false
		}
		_, _, numbered := grantedNKeyword(k)
		if (attachmentGrantableKeywords[k] || numbered || strings.HasPrefix(k, "protection from ")) && !seen[k] {
			out = append(out, k)
			seen[k] = true
		}
	}
	return out
}

// permIsCopyOfSomethingElse: a layer-1 copy effect currently applies to p.
// Its own printed abilities are overwritten, so effects registered from
// them at ETB no longer function.
func permIsCopyOfSomethingElse(gs *GameState, p *Permanent) bool {
	if gs == nil || p == nil {
		return false
	}
	for _, ce := range gs.ContinuousEffects {
		// A permanent-duration copy (Clone) replaces p.Card, so effects
		// registered from it are the copied card's own; only a temporary
		// copy leaves the original card's effects behind.
		if ce != nil && ce.Layer == LayerCopy && ce.SourcePerm == p && ce.Duration != DurationPermanent {
			return true
		}
	}
	return false
}
