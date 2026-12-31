package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tribal / colour lords from real exports (#1220). The exporter files
// "other Goblins you control get +1/+1" (other_yours_anthem), "other Merfolk
// get +1/+1 and have islandwalk" (other_tribe_anthem), "white creatures get
// +1/+1" (tribe_global_pt) and friends with layer null and args that don't
// carry the subject where the kind handlers read it. This reads the subject,
// scope, P/T and keyword tail from the raw sentence instead and registers the
// effect only when every word of the subject is understood; anything else
// stays inert, as before.

var lordKinds = map[string]bool{
	"other_yours_anthem":      true,
	"other_tribe_anthem":      true,
	"tribe_global_pt":         true,
	"tri_tribe_anthem":        true,
	"tribe_anthem_have":       true,
	"tribe_yours_anthem_have": true,
	// Same lord shape, no handler at all before (all inert):
	"tribal_anthem_get":  true, // Master of Waves "Elemental creatures you control get +1/+1"
	"other_get_and_have": true, // Feline Sovereign
	"global_type_get":    true, // Muscle Sliver "All Sliver creatures get +1/+1"
	"multi_tribe_anthem": true, // Narfi "other snow and Zombie creatures you control"
	"color_global_pt":    true, // Crovax "other white creatures get +1/+1"
	"anthem_attackers":   true, // Weakstone "attacking creatures get -1/-0"
	"typelist_anthem":    true, // Death-Priest of Myrkul
	"color_class_anthem": true, // Glass of the Guildpact
	// #1220 — protection-only lords, no P/T (all inert before):
	"all_creatures_protection":       true, // Absolute Grace "all creatures have protection from black"
	"own_color_creatures_protection": true, // Righteous War "white creatures you control have protection from black"
	"global_typed_have":              true, // Masked Gorgon "green creatures and white creatures have protection from gorgons"
}

var lordRawRE = regexp.MustCompile(`^(?:all )?(other )?(.+?) (you control )?gets? ([+-]\d+)/([+-]\d+)(?: and (?:have|has) (.+))?$`)

// lordHaveRE is the P/T-less form, accepted only for a protection tail:
// "all creatures have protection from black" (#1220).
var lordHaveRE = regexp.MustCompile(`^(?:all )?(other )?(.+?) (you control )?(?:have|has) (protection from .+)$`)

// lordHaveKeywordRE is the P/T-less keyword form, "Zombies you control
// have menace" / "Slivers you control have double strike and haste"
// (Graf Harvest; tape r14 g1303 #1669, #1983: menace Zombies were
// single-blocked). Accepted only when "you control" scopes it and every
// keyword of the tail is in the grant vocabulary (lordHaveKeywords).
var lordHaveKeywordRE = regexp.MustCompile(`^(other )?(.+?) (you control )(?:have|has) ([a-z ,]+)$`)

// lordHaveKeywords splits a keyword tail, ok=false unless every part is a
// grantable keyword.
func lordHaveKeywords(tail string) ([]string, bool) {
	tail = strings.NewReplacer(", and ", ",", " and ", ",").Replace(tail)
	var kws []string
	for _, part := range strings.Split(tail, ",") {
		kw := strings.TrimSpace(part)
		if !grantableKeywordVocab[kw] && !lordLandwalk[kw] && !lordDeathKeywords[kw] {
			return nil, false
		}
		kws = append(kws, kw)
	}
	return kws, len(kws) > 0
}

// lordLandwalk are keyword tails lords grant beyond the shared grant
// vocabulary: "Other Merfolk get +1/+1 and have islandwalk" (Lord of
// Atlantis, Goblin King). Block legality reads them layer-aware
// (LandwalkType -> keywordActive), so a layer-6 grant is enough.
var lordLandwalk = map[string]bool{
	"plainswalk": true, "islandwalk": true, "swampwalk": true,
	"mountainwalk": true, "forestwalk": true,
}

// lordDeathKeywords: "Other non-Human creatures you control get +1/+1 and
// have undying" (Mikaeus, the Unhallowed), "... have persist". The dies
// chokepoint reads them layer-aware (keywordActive in CheckUndying /
// CheckPersist), so a layer-6 grant is enough.
var lordDeathKeywords = map[string]bool{"undying": true, "persist": true}

var lordColorLetters = map[string]string{
	"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G",
}

type lordSubject func(gs *GameState, perm *Permanent, chars *Characteristics) bool

type lordSpec struct {
	other, yours bool
	pow, tough   int
	match        lordSubject
	kws          []string
}

// parseLordRaw parses a lord sentence. ok is false for anything it does not
// fully understand.
func parseLordRaw(raw string) (lordSpec, bool) {
	r := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	for _, bad := range []string{"until end of turn", "this turn", "for each", "as long as", " if ", "where ", "during "} {
		if strings.Contains(r, bad) {
			return lordSpec{}, false
		}
	}
	m := lordRawRE.FindStringSubmatch(r)
	if m == nil {
		if h := lordHaveRE.FindStringSubmatch(r); h != nil {
			// Same capture layout, P/T zero.
			m = []string{h[0], h[1], h[2], h[3], "+0", "+0", h[4]}
		} else if h := lordHaveKeywordRE.FindStringSubmatch(r); h != nil {
			if _, ok := lordHaveKeywords(h[4]); ok {
				m = []string{h[0], h[1], h[2], h[3], "+0", "+0", h[4]}
			}
		}
	}
	if m == nil {
		return lordSpec{}, false
	}
	pow, _ := strconv.Atoi(strings.TrimPrefix(m[4], "+"))
	tough, _ := strconv.Atoi(strings.TrimPrefix(m[5], "+"))
	match, ok := parseLordSubject(m[2])
	if !ok {
		return lordSpec{}, false
	}
	spec := lordSpec{other: m[1] != "", yours: m[3] != "", pow: pow, tough: tough, match: match}
	if m[6] != "" {
		spec.kws = lordTailKeywords(m[6])
	}
	return spec, true
}

// lordTailKeywords splits "have flying and haste" / "have protection from
// white and from black" into the keywords a lord grants. A protection tail
// stays whole ("protection from white and from black"): protectionProfileGS
// reads its qualities (#1220).
func lordTailKeywords(tail string) []string {
	var kws []string
	if i := strings.Index(tail, "protection from "); i >= 0 {
		kws = append(kws, strings.TrimSpace(tail[i:]))
		tail = strings.TrimSuffix(strings.TrimSpace(tail[:i]), "and")
	}
	tail = strings.ReplaceAll(tail, " and ", ",")
	for _, part := range strings.Split(tail, ",") {
		if kw := strings.TrimSpace(part); grantableKeywordVocab[kw] || lordLandwalk[kw] || lordDeathKeywords[kw] {
			kws = append(kws, kw)
		}
	}
	return kws
}

// parseLordSubject turns "green creatures", "elves", "merfolk creatures",
// "artifact creatures", "nonwhite creatures", "pegasi, unicorns, and horses"
// into a matcher. Terms joined by "," / "and" / "or" are alternatives.
func parseLordSubject(s string) (lordSubject, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(strings.TrimSuffix(s, " creatures"), " creature")
	if s == "creatures" || s == "" {
		return func(*GameState, *Permanent, *Characteristics) bool { return true }, true
	}
	s = strings.NewReplacer(", and ", ",", ", or ", ",", " and ", ",", " or ", ",").Replace(s)
	var terms []lordSubject
	for _, w := range strings.Split(s, ",") {
		w = strings.TrimSpace(w)
		if w == "" {
			continue
		}
		t, ok := lordTerm(w)
		if !ok {
			return nil, false
		}
		terms = append(terms, t)
	}
	if len(terms) == 0 {
		return nil, false
	}
	return func(gs *GameState, perm *Permanent, chars *Characteristics) bool {
		for _, t := range terms {
			if t(gs, perm, chars) {
				return true
			}
		}
		return false
	}, true
}

func lordTerm(w string) (lordSubject, bool) {
	neg := false
	if strings.HasPrefix(w, "non") && len(w) > 3 {
		neg, w = true, strings.TrimPrefix(strings.TrimPrefix(w, "non"), "-")
	}
	var t lordSubject
	switch {
	case lordColorLetters[w] != "":
		word := w
		t = func(_ *GameState, _ *Permanent, chars *Characteristics) bool { return charsHaveColor(chars, word) }
	case w == "colorless":
		t = func(_ *GameState, _ *Permanent, chars *Characteristics) bool { return len(chars.Colors) == 0 || (len(chars.Colors) == 1 && chars.Colors[0] == "C") }
	case w == "multicolored":
		t = func(_ *GameState, _ *Permanent, chars *Characteristics) bool { return len(chars.Colors) >= 2 }
	case w == "artifact" || w == "enchantment" || w == "legendary" || w == "snow":
		want := w
		t = func(_ *GameState, _ *Permanent, chars *Characteristics) bool {
			return charsHaveType(chars.Types, want) || charsHaveType(chars.Supertypes, want)
		}
	case w == "attacking":
		t = func(_ *GameState, perm *Permanent, _ *Characteristics) bool { return perm != nil && permFlag(perm, flagAttacking) }
	case w == "tapped":
		t = func(_ *GameState, perm *Permanent, _ *Characteristics) bool { return perm != nil && perm.Tapped }
	case w == "untapped":
		t = func(_ *GameState, perm *Permanent, _ *Characteristics) bool { return perm != nil && !perm.Tapped }
	case w == "commander":
		// "Commander creatures you control get +2/+2 and have haste"
		// (Bloodsworn Steward, Bastion Protector): the permanent is its
		// owner's commander card (a token copy is not, CR 903.3a).
		t = func(gs *GameState, perm *Permanent, _ *Characteristics) bool {
			return perm != nil && IsCommanderCard(gs, perm.Owner, perm.Card)
		}
	case w == "hosted" || w == "blocking" || w == "token" || w == "tokens":
		// Need state the static layer can't see cheaply; stay inert.
		return nil, false
	case strings.ContainsAny(w, " -"):
		return nil, false
	default:
		cands := singularCandidates(w)
		t = func(gs *GameState, perm *Permanent, chars *Characteristics) bool {
			for _, c := range cands {
				if hasSubtypeWord(perm, chars, c) {
					return true
				}
			}
			return false
		}
	}
	if neg {
		inner := t
		t = func(gs *GameState, perm *Permanent, chars *Characteristics) bool { return !inner(gs, perm, chars) }
	}
	return t, true
}

// singularCandidates lists the subtype spellings a plural noun may stand for.
func singularCandidates(w string) []string {
	irregular := map[string]string{"elves": "elf", "dwarves": "dwarf", "wolves": "wolf", "pegasi": "pegasus", "octopi": "octopus", "mice": "mouse", "fungi": "fungus", "sphinxes": "sphinx", "foxes": "fox"}
	if s, ok := irregular[w]; ok {
		return []string{s}
	}
	out := []string{w}
	if strings.HasSuffix(w, "ies") {
		out = append(out, strings.TrimSuffix(w, "ies")+"y")
	}
	if strings.HasSuffix(w, "ves") {
		out = append(out, strings.TrimSuffix(w, "ves")+"f", strings.TrimSuffix(w, "ves")+"fe")
	}
	if strings.HasSuffix(w, "es") {
		out = append(out, strings.TrimSuffix(w, "es"))
	}
	if strings.HasSuffix(w, "s") {
		out = append(out, strings.TrimSuffix(w, "s"))
	}
	return out
}

// hasSubtypeWord is a whole-word subtype test on the printed type line plus
// any layer-4 granted subtype (permanentHasSubtype is a substring test, which
// would read "ape" into "Shapeshifter").
func hasSubtypeWord(perm *Permanent, chars *Characteristics, sub string) bool {
	if charsHaveSubtype(chars, sub) {
		return true
	}
	if perm == nil || perm.Card == nil {
		return false
	}
	// Tokens minted by CreateCreatureToken carry their subtypes only in
	// Card.Types (no type line), so a lord never buffed them (#1473:
	// Stridehangar's Thopters). Types holds whole words, so this stays a
	// whole-word test.
	for _, ty := range perm.Card.Types {
		if strings.EqualFold(ty, sub) {
			return true
		}
	}
	tl := strings.ToLower(perm.Card.TypeLine)
	if i := strings.Index(tl, "—"); i >= 0 {
		tl = tl[i+len("—"):]
	} else if i := strings.Index(tl, " - "); i >= 0 {
		tl = tl[i+3:]
	} else {
		return false
	}
	for _, f := range strings.Fields(tl) {
		if f == sub {
			return true
		}
	}
	return false
}

// registerLordFromRaw registers a parsed lord static. Returns false (and
// registers nothing) when the sentence isn't understood.
func registerLordFromRaw(gs *GameState, src *Permanent, st *gameast.Static) bool {
	// Hand-written per_card lords (Diregraf Captain, Anowon, Chief of the
	// Foundry, Mabel ...) register their anthem from an ETB hook; don't
	// apply it twice.
	if HasETBHook != nil && src.Card != nil && HasETBHook(src.Card.DisplayName()) {
		return false
	}
	// ... including the ones that don't declare ETB ownership (Diregraf
	// Captain, Lord of the Accursed, Death Baron, Anowon): their handler
	// marks the permanent when it registers the anthem (tape r5 g403:
	// Diregraf Captain's +1/+1 applied twice).
	if src.Flags != nil && src.Flags[PerCardLordStaticFlag] > 0 {
		return false
	}
	spec, ok := parseLordRaw(st.Raw)
	if !ok {
		return false
	}
	pred := func(_ *GameState, t *Permanent) bool {
		if t == nil || (spec.other && t == src) {
			return false
		}
		return !spec.yours || t.Controller == src.Controller
	}
	if spec.pow != 0 || spec.tough != 0 {
		gs.RegisterContinuousEffect(&ContinuousEffect{
			Layer: LayerPT, Sublayer: "c",
			Timestamp:      src.Timestamp,
			SourcePerm:     src,
			SourceCardName: src.Card.DisplayName(),
			ControllerSeat: src.Controller,
			HandlerID:      layerHandlerKey("ast-lord-pt", src),
			Predicate:      pred,
			ApplyFn: func(gs *GameState, perm *Permanent, chars *Characteristics) {
				if !charsHaveType(chars.Types, "creature") || !spec.match(gs, perm, chars) {
					return
				}
				chars.Power += spec.pow
				chars.Toughness += spec.tough
			},
		})
	}
	for _, kw := range spec.kws {
		kw := kw
		gs.RegisterContinuousEffect(&ContinuousEffect{
			Layer:          LayerAbility,
			Timestamp:      src.Timestamp,
			SourcePerm:     src,
			SourceCardName: src.Card.DisplayName(),
			ControllerSeat: src.Controller,
			HandlerID:      layerHandlerKey("ast-lord-kw-"+kw, src),
			Predicate:      pred,
			ApplyFn: func(gs *GameState, perm *Permanent, chars *Characteristics) {
				if !charsHaveType(chars.Types, "creature") || !spec.match(gs, perm, chars) {
					return
				}
				for _, existing := range chars.Keywords {
					if strings.EqualFold(existing, kw) {
						return
					}
				}
				chars.Keywords = append(chars.Keywords, kw)
			},
		})
	}
	return true
}

// PerCardLordStaticFlag marks a permanent whose per_card handler registered
// its own lord anthem, so the raw-sentence lord registration stands down.
const PerCardLordStaticFlag = "percard_lord_static"

// YieldLordStaticToPerCard is called by a per_card lord handler as it
// registers the anthem itself: it marks p and removes any raw-sentence lord
// effect already registered for it, whichever ran first.
func YieldLordStaticToPerCard(gs *GameState, p *Permanent) {
	if gs == nil || p == nil {
		return
	}
	if p.Flags == nil {
		p.Flags = map[string]int{}
	}
	p.Flags[PerCardLordStaticFlag] = 1
	kept := gs.ContinuousEffects[:0]
	removed := false
	for _, ce := range gs.ContinuousEffects {
		if ce != nil && ce.SourcePerm == p && strings.HasPrefix(ce.HandlerID, "ast-lord-") {
			removed = true
			continue
		}
		kept = append(kept, ce)
	}
	gs.ContinuousEffects = kept
	if removed {
		gs.InvalidateCharacteristicsCache()
	}
}
