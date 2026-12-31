package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// mod_kind_aura_becomes.go — the "aura_becomes" static kind: an Aura that
// says what the enchanted permanent IS.
//
//	Darksteel Mutation  "Enchanted creature is an Insect artifact creature
//	                     with base power and toughness 0/1 and has
//	                     indestructible, and it loses all other abilities,
//	                     card types, and creature types."
//	Wind Zendikon       "Enchanted land is a 2/2 blue Elemental creature with
//	                     flying. It's still a land."
//	Tezzeret's Touch    "Enchanted artifact is a creature with base power and
//	                     toughness 5/5 in addition to its other types."
//	Ensoul Artifact, Zoetic Glyph, Mightstone's Animation, the Zendikons,
//	Awaken the Ancient, the Emergences, Living Terrain, One with the Stars …
//
// The export keeps the sentence after "is a/an" as one string; nothing read
// it, so the Aura attached and changed nothing. It is modelled as the §613
// layer stack scoped through the Aura's AttachedTo (like RegisterLignify and
// mod_kind_aura_loses.go), so it reverts when the Aura leaves:
//
//	Layer 4  card types / subtypes: the new ones REPLACE the old unless the
//	         text keeps them ("in addition to its other types", "still a
//	         land") — CR 205.1a / 205.1b.
//	Layer 5  colors named in the sentence.
//	Layer 6  "loses all [other] abilities", then the granted keywords.
//	Layer 7b base power/toughness ("X/Y …" or "with base power and
//	         toughness X/Y").
//
// "is a copy of …" (Metamorphic Alteration) is a layer-1 effect and is left
// alone.

var (
	reAuraBecomesBasePT  = regexp.MustCompile(`with base power and toughness (\d+)\s*/\s*(\d+)`)
	reAuraBecomesLeadPT  = regexp.MustCompile(`^(\d+)\s*/\s*(\d+)\s+`)
	auraBecomesCardTypes = map[string]bool{
		"artifact": true, "creature": true, "enchantment": true, "land": true,
		"planeswalker": true, "battle": true,
	}
	// The words that end the "<colors> <types>" head of the sentence.
	auraBecomesHeadEnds = []string{" with ", " and has ", " and loses", " and it loses", ", and", " that's", " in addition", ","}
)

type auraBecomesSpec struct {
	keepTypes     bool // "in addition to its other types" / "still a land"
	types         []string
	subtypes      []string
	colors        []string
	setColors     bool
	loseAbilities bool
	keywords      []string
	hasPT         bool
	power         int
	toughness     int
}

// parseAuraBecomes reads the clause after "enchanted <x> is a/an". ok is false
// for a sentence this does not model (a copy effect, an empty clause).
func parseAuraBecomes(clause, oracle string) (auraBecomesSpec, bool) {
	low := strings.ToLower(strings.TrimSpace(clause))
	low = strings.TrimSuffix(low, ".")
	spec := auraBecomesSpec{}
	if low == "" || strings.HasPrefix(low, "copy of") {
		return spec, false
	}
	oracle = strings.ToLower(oracle)
	spec.keepTypes = strings.Contains(low, "in addition to its other types") ||
		strings.Contains(low, "still a ") || strings.Contains(oracle, "still a land") ||
		strings.Contains(oracle, "in addition to its other types")
	spec.loseAbilities = strings.Contains(low, "loses all other abilities") || strings.Contains(low, "loses all abilities")

	if m := reAuraBecomesBasePT.FindStringSubmatch(low); m != nil {
		spec.hasPT = true
		spec.power, _ = atoiSafe(m[1])
		spec.toughness, _ = atoiSafe(m[2])
		low = strings.Replace(low, m[0], "with", 1)
	}
	if m := reAuraBecomesLeadPT.FindStringSubmatch(low); m != nil {
		spec.hasPT = true
		spec.power, _ = atoiSafe(m[1])
		spec.toughness, _ = atoiSafe(m[2])
		low = low[len(m[0]):]
	}

	// Head: "<colors> <subtypes> <card types>".
	head, rest := low, ""
	cut := len(low)
	for _, e := range auraBecomesHeadEnds {
		if i := strings.Index(low, e); i >= 0 && i < cut {
			cut = i
		}
	}
	head, rest = low[:cut], low[cut:]
	for _, w := range strings.Fields(head) {
		switch {
		case w == "and":
		case w == "colorless":
			spec.setColors = true
		case auraLosesColors[w] != "":
			spec.setColors = true
			spec.colors = append(spec.colors, auraLosesColors[w])
		case auraBecomesCardTypes[w]:
			spec.types = append(spec.types, w)
		default:
			spec.subtypes = append(spec.subtypes, w) // printed subtypes are lowercase (layers.go)
		}
	}
	if len(spec.types) == 0 {
		return spec, false
	}

	// Granted keywords: "with flying", "with reach and haste", "and has
	// indestructible". Stop before the type/ability-loss tail.
	for _, lead := range []string{"with ", "has "} {
		i := strings.Index(rest, lead)
		if i < 0 {
			continue
		}
		kw := rest[i+len(lead):]
		for _, e := range []string{", and it loses", " and it loses", " and loses", " in addition", " that's", ". "} {
			if j := strings.Index(kw, e); j >= 0 {
				kw = kw[:j]
			}
		}
		kw = strings.TrimPrefix(strings.TrimSpace(kw), "and has ")
		for _, k := range parseAttachmentKeywords(kw) {
			spec.keywords = appendUniqueString(spec.keywords, k)
		}
	}
	return spec, true
}

func appendUniqueString(xs []string, s string) []string {
	for _, x := range xs {
		if x == s {
			return xs
		}
	}
	return append(xs, s)
}

// registerAuraBecomes scans p's AST for aura_becomes statics and registers
// the layer stack on the permanent p is attached to. Called from
// RegisterContinuousEffectsForPermanent.
func registerAuraBecomes(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	for i, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "aura_becomes" {
			continue
		}
		spec, ok := parseAuraBecomes(firstStringArg(st.Modification.Args), OracleTextLower(p.Card))
		if !ok {
			continue
		}
		registerAuraBecomesSpec(gs, p, spec, "aura_becomes_"+itoaLayers(i))
	}
}

// registerAuraBecomesSpec registers one parsed transform, scoped through
// source.AttachedTo.
func registerAuraBecomesSpec(gs *GameState, source *Permanent, spec auraBecomesSpec, disc string) {
	attached := func(_ *GameState, t *Permanent) bool {
		return source.AttachedTo != nil && t == source.AttachedTo
	}
	ts := gs.NextTimestamp()
	name := source.Card.DisplayName()
	register := func(layer int, sub, key string, fn func(*GameState, *Permanent, *Characteristics)) {
		gs.RegisterContinuousEffect(&ContinuousEffect{
			Layer: layer, Sublayer: sub, Timestamp: ts,
			SourcePerm: source, SourceCardName: name,
			ControllerSeat: source.Controller,
			HandlerID:      layerHandlerKey(disc+"_"+key, source),
			Predicate:      attached,
			ApplyFn:        fn,
		})
	}

	types := append([]string(nil), spec.types...)
	subs := append([]string(nil), spec.subtypes...)
	keep := spec.keepTypes
	register(LayerType, "", "type", func(_ *GameState, _ *Permanent, chars *Characteristics) {
		if !keep {
			chars.Types = append([]string(nil), types...)
			chars.Subtypes = append([]string(nil), subs...)
			return
		}
		for _, t := range types {
			if !charsHaveType(chars.Types, t) {
				chars.Types = append(chars.Types, t)
			}
		}
		for _, s := range subs {
			if !charsHaveType(chars.Subtypes, s) { // case-insensitive
				chars.Subtypes = append(chars.Subtypes, s)
			}
		}
	})
	if spec.setColors {
		cols := append([]string(nil), spec.colors...)
		register(LayerColor, "", "color", func(_ *GameState, _ *Permanent, chars *Characteristics) {
			chars.Colors = append([]string(nil), cols...)
		})
	}
	if spec.loseAbilities || len(spec.keywords) > 0 {
		lose := spec.loseAbilities
		kws := append([]string(nil), spec.keywords...)
		register(LayerAbility, "", "ability", func(_ *GameState, _ *Permanent, chars *Characteristics) {
			if lose {
				chars.Abilities = nil
				chars.Keywords = nil
				chars.LostAllAbilities = true
			}
			for _, k := range kws {
				chars.Keywords = appendUniqueString(chars.Keywords, k)
			}
		})
	}
	if spec.hasPT {
		pw, th := spec.power, spec.toughness
		register(LayerPT, "b", "pt", func(_ *GameState, _ *Permanent, chars *Characteristics) {
			chars.Power, chars.Toughness = pw, th
			chars.BasePower, chars.BaseToughness = pw, th
		})
	}
}
