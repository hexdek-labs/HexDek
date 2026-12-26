package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// token_keyword_list.go — Triplicate Titan (tape r9 g805): "create a 3/3
// colorless Golem artifact creature token with flying, a 3/3 colorless
// Golem artifact creature token with vigilance, and a 3/3 colorless Golem
// artifact creature token with trample" exported as ONE CreateToken (the
// flying Golem); the other two tokens were dropped. When a trigger's text
// lists the same token three or two times with a different keyword each
// and its effect is that single CreateToken, expand it into one
// CreateToken per listed keyword.

var tokenKeywordListRE = regexp.MustCompile(`create an? ([^,]+?) tokens? with ([a-z ]+?),(?: an? ([^,]+?) tokens? with ([a-z ]+?),?)? and an? ([^,]+?) tokens? with ([a-z ]+?)(?:\.|$)`)

func expandTokenKeywordList(raw string, eff gameast.Effect) gameast.Effect {
	ct, ok := eff.(*gameast.CreateToken)
	if !ok || ct == nil || ct.IsCopyOf != nil {
		return nil
	}
	if n, isInt := ct.Count.IntVal(); !isInt || n != 1 {
		return nil
	}
	m := tokenKeywordListRE.FindStringSubmatch(strings.ToLower(raw))
	if m == nil {
		return nil
	}
	descs := []string{m[1], m[3], m[5]}
	kws := []string{m[2], m[4], m[6]}
	var out []gameast.Effect
	for i, d := range descs {
		if d == "" {
			continue
		}
		if d != m[1] {
			return nil
		}
		c := *ct
		c.Keywords = []string{strings.TrimSpace(kws[i])}
		out = append(out, &c)
	}
	if len(out) < 2 {
		return nil
	}
	return &gameast.Sequence{Items: out}
}

func postProcessTokenKeywordList(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		if t, ok := ab.(*gameast.Triggered); ok {
			if e := expandTokenKeywordList(t.Raw, t.Effect); e != nil {
				t.Effect = e
			}
		}
	}
	for _, f := range card.Faces {
		postProcessTokenKeywordList(f)
	}
}
