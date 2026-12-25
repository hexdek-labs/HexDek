package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// postProcessTargetList recovers a destroy/exile that names one target of
// each of several permanent types (#1292):
//
//	Decimate         "destroy target artifact, target creature, target
//	                  enchantment, and target land"
//	Urgent Necropsy  "destroy up to one target artifact, up to one target
//	                  creature, up to one target enchantment, and up to one
//	                  target planeswalker"
//	Boom Box, Convert to Slime, Chaotic Transformation (same shape)
//
// The export keeps only the first target ("target artifact"), so Decimate
// destroyed the artifact and nothing else. The loader rewrites the single
// Destroy/Exile into a Sequence with one node per listed target, each with
// its own type and the same "up to one" quantifier. The same object may be
// chosen for more than one of the targets (an artifact creature can be both
// the artifact and the creature), so independent picks are faithful.
//
// Only a list made entirely of bare permanent-type words is rewritten;
// anything with an adjective or controller qualifier is left alone.

var targetListTypes = map[string]bool{
	"artifact": true, "creature": true, "enchantment": true,
	"land": true, "planeswalker": true, "battle": true,
}

var (
	reTargetListHead = regexp.MustCompile(`^(destroy|exile) `)
	reTargetListItem = regexp.MustCompile(`^(up to one )?target ([a-z]+)$`)
)

// splitTargetList parses "target a, target b, and target c" (also "and/or",
// with or without "up to one", or a two-item "target a and target b") into
// the listed types. ok is false unless there are at least two items and
// every one is "[up to one ]target <type>" with the same quantifier.
func splitTargetList(body string) (types []string, ok bool) {
	body = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(body), "."))
	if !strings.Contains(body, ",") {
		body = strings.Replace(body, " and/or ", ", ", 1)
		body = strings.Replace(body, " and ", ", ", 1)
	}
	parts := strings.Split(body, ",")
	upTo := false
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if i == len(parts)-1 {
			for _, conj := range []string{"and/or ", "and "} {
				if strings.HasPrefix(p, conj) {
					p = strings.TrimPrefix(p, conj)
					break
				}
			}
		}
		m := reTargetListItem.FindStringSubmatch(p)
		if m == nil || !targetListTypes[m[2]] {
			return nil, false
		}
		thisUpTo := m[1] != ""
		if i == 0 {
			upTo = thisUpTo
		} else if thisUpTo != upTo {
			return nil, false
		}
		types = append(types, m[2])
	}
	if len(types) < 2 {
		return nil, false
	}
	return types, true
}

func postProcessTargetList(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			raw := strings.ToLower(a.Raw)
			if i := strings.LastIndex(raw, ": "); i >= 0 {
				raw = raw[i+2:]
			}
			if eff := rewriteTargetList(a.Effect, raw); eff != nil {
				a.Effect = eff
			}
		case *gameast.Triggered:
			raw := strings.ToLower(a.Raw)
			if i := strings.Index(raw, ", "); i >= 0 && (strings.HasPrefix(raw, "when") || strings.HasPrefix(raw, "at ")) {
				raw = raw[i+2:]
			}
			if eff := rewriteTargetList(a.Effect, raw); eff != nil {
				a.Effect = eff
			}
		case *gameast.Static:
			m := a.Modification
			if m == nil || len(m.Args) == 0 ||
				(m.ModKind != "typed_spell_effect" && m.ModKind != "spell_effect") {
				continue
			}
			eff, ok := m.Args[0].(gameast.Effect)
			if !ok {
				continue
			}
			if out := rewriteTargetList(eff, strings.ToLower(a.Raw)); out != nil {
				m.Args[0] = out
			}
		}
	}
	for _, f := range card.Faces {
		postProcessTargetList(f)
	}
}

// rewriteTargetList returns the split Sequence, or nil to leave eff alone.
func rewriteTargetList(eff gameast.Effect, raw string) gameast.Effect {
	raw = strings.TrimSpace(raw)
	head := reTargetListHead.FindStringSubmatch(raw)
	if head == nil {
		return nil
	}
	var first gameast.Filter
	switch e := eff.(type) {
	case *gameast.Destroy:
		if e == nil || head[1] != "destroy" {
			return nil
		}
		first = e.Target
	case *gameast.Exile:
		if e == nil || head[1] != "exile" || e.Until != "" || e.FaceDown {
			return nil
		}
		first = e.Target
	default:
		return nil
	}
	types, ok := splitTargetList(raw[len(head[0]):])
	if !ok || !first.Targeted || first.Base != types[0] {
		return nil
	}
	items := make([]gameast.Effect, 0, len(types))
	for _, ty := range types {
		f := first
		f.Base = ty
		switch eff.(type) {
		case *gameast.Destroy:
			items = append(items, &gameast.Destroy{Target: f})
		case *gameast.Exile:
			items = append(items, &gameast.Exile{Target: f})
		}
	}
	return &gameast.Sequence{Items: items}
}
