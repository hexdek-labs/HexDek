package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// mod_kind_typed_you_control_have.go — "<Qualified> creatures you control
// have <keyword>." (Gimbal, Gremlin Prodigy's "Artifact creatures you
// control have trample"; the Sliver lords; "Other Dinosaurs you control
// have haste"; "Red creatures you control have first strike".)
//
// The exporter emits typed_you_control_have{scope, keywords} with no
// layer, and nothing registered it, so the keyword was never granted
// (tape r13 g1206 #870, #1137: a 9-power artifact Construct was chump-
// blocked and nothing trampled over). 154 prod rows carry the kind.
//
// Only the static, unconditional creature-anthem shape is applied: scope
// "[other] creatures", "[other] <color|type|subtype|token> creatures" or
// "[other] <plural creature subtype>", and keywords that are each an
// anthem keyword the engine honours (creatureAnthemKeyword). Durations
// ("until end of turn, …"), targets, states (tapped, attacking),
// noncreature scopes and keyword text with riders are left alone.

var typedHaveNoncreatureNouns = map[string]bool{
	"permanents": true, "artifacts": true, "enchantments": true, "lands": true,
	"planeswalkers": true, "spells": true, "cards": true, "tokens": true,
	"battles": true, "instants": true, "sorceries": true,
}

var typedHaveColors = map[string]bool{"white": true, "blue": true, "black": true, "red": true, "green": true}

// typedHaveScope returns the predicate for a scope string (base card
// characteristics, so it never re-enters the layer system) and whether
// "other" excludes the source. ok=false for scopes this does not model.
func typedHaveScope(scope string) (pred func(*Permanent) bool, other bool, ok bool) {
	s := strings.ToLower(strings.TrimSpace(scope))
	if rest, cut := strings.CutPrefix(s, "other "); cut {
		other, s = true, rest
	}
	if s == "" || strings.ContainsAny(s, ",.") {
		return nil, false, false
	}
	w := strings.Fields(s)
	switch {
	case len(w) == 1 && w[0] == "creatures":
		return func(*Permanent) bool { return true }, other, true
	case len(w) == 1:
		if typedHaveNoncreatureNouns[w[0]] {
			return nil, false, false
		}
		p, ok := nounToPermPredicate(w[0])
		return p, other, ok
	case len(w) == 2 && w[1] == "creatures":
		adj := w[0]
		switch {
		case typedHaveColors[adj]:
			return func(t *Permanent) bool { return t.Card != nil && cardHasColorWord(t.Card, adj) }, other, true
		case adj == "token":
			return func(t *Permanent) bool { return t.IsToken() }, other, true
		case adj == "artifact":
			return func(t *Permanent) bool { return t.Card != nil && cardHasType(t.Card, "artifact") }, other, true
		case adj == "enchantment":
			return func(t *Permanent) bool { return t.Card != nil && cardHasType(t.Card, "enchantment") }, other, true
		case adj == "nontoken":
			// "Nontoken creatures you control have riot" (Rhythm of the
			// Wild, Uncivil Unrest; tape r13 g1205).
			return func(t *Permanent) bool { return !t.IsToken() }, other, true
		case strings.HasPrefix(adj, "non") || adj == "tapped" || adj == "untapped" || adj == "attacking" ||
			adj == "blocking" || adj == "legendary" || adj == "nontoken" || adj == "multicolored" || adj == "colorless":
			return nil, false, false
		}
		p, ok := nounToPermPredicate(adj)
		return p, other, ok
	}
	return nil, false, false
}

// typedHaveKeywords splits "flying and haste" / "menace and lifelink" into
// keywords; ok=false unless every piece is an anthem keyword.
func typedHaveKeywords(s string) ([]string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, ", and ", ", ")
	s = strings.ReplaceAll(s, " and ", ", ")
	var out []string
	for _, k := range strings.Split(s, ",") {
		k = strings.TrimSpace(k)
		if _, _, numbered := grantedNKeyword(k); k == "" || (!creatureAnthemKeyword(k) && !numbered) {
			return nil, false
		}
		out = append(out, k)
	}
	return out, len(out) > 0
}

// reTypedHaveRaw reads "<scope> you control have <keywords>" from a raw
// parsed_tail sentence.
var reTypedHaveRaw = regexp.MustCompile(`^(.+?) you control have ([a-z ,]+)$`)

func registerTypedYouControlHave(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	src := p
	for i, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Condition != nil {
			continue
		}
		var scope, kwText string
		switch st.Modification.ModKind {
		case "typed_you_control_have":
			args := st.Modification.Args
			if len(args) < 2 {
				continue
			}
			scope, _ = args[0].(string)
			kwText, _ = args[1].(string)
		case "parsed_tail":
			// The same sentence left as a bare parsed_tail ("nontoken
			// creatures you control have riot": Rhythm of the Wild never
			// gave riot, tape r13 g1205). Lord-grammar sentences are
			// registered by the lord path.
			if st.Modification.Layer != "" || parsedTailIsLord(st.Raw) {
				continue
			}
			m := reTypedHaveRaw.FindStringSubmatch(strings.ToLower(strings.TrimSpace(st.Raw)))
			if m == nil {
				continue
			}
			scope, kwText = m[1], m[2]
		default:
			continue
		}
		match, other, ok := typedHaveScope(scope)
		if !ok {
			continue
		}
		kws, ok := typedHaveKeywords(kwText)
		if !ok {
			continue
		}
		pred := func(_ *GameState, t *Permanent) bool {
			if t == nil || t.Controller != src.Controller || (other && t == src) {
				return false
			}
			return match(t)
		}
		for _, kw := range kws {
			registerKeywordGrant(gs, p, kw, "ast-typed-have-"+itoaLayers(i)+"-"+kw, pred)
		}
	}
}
