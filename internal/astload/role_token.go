package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// role_token.go — "create a Wicked Role token attached to up to one target
// creature you control" exported as CreateToken{types: ["wicked role"]}:
// the attachment target was dropped, so the engine minted a plain token
// attached to nothing (Witch's Mark, Charming Scoundrel, Syr Armont,
// Spellbook Vendor ... 28 prod cards). Replace that CreateToken with the
// clause as residual text, which the engine's Role resolver
// (gameengine/role_tokens.go) attaches.

var roleTokenClauseRE = regexp.MustCompile(`create an? [a-z]+(?: [a-z]+)? role token attached to [^.]+`)

func replaceRoleTokens(eff gameast.Effect, clause string) gameast.Effect {
	switch e := eff.(type) {
	case *gameast.CreateToken:
		if e.IsCopyOf != nil || len(e.Types) != 1 || !strings.HasSuffix(strings.ToLower(e.Types[0]), " role") {
			return eff
		}
		return &gameast.ModificationEffect{ModKind: "parsed_effect_residual", Args: []interface{}{clause}}
	case *gameast.Sequence:
		for i, it := range e.Items {
			e.Items[i] = replaceRoleTokens(it, clause)
		}
	case *gameast.Optional_:
		e.Body = replaceRoleTokens(e.Body, clause)
	case *gameast.Conditional:
		e.Body = replaceRoleTokens(e.Body, clause)
	}
	return eff
}

func postProcessRoleToken(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Triggered:
			if clause := roleTokenClauseRE.FindString(strings.ToLower(a.Raw)); clause != "" {
				a.Effect = replaceRoleTokens(a.Effect, clause)
			}
		case *gameast.Activated:
			if clause := roleTokenClauseRE.FindString(strings.ToLower(a.Raw)); clause != "" {
				a.Effect = replaceRoleTokens(a.Effect, clause)
			}
		case *gameast.Static:
			if a.Modification == nil {
				continue
			}
			clause := roleTokenClauseRE.FindString(strings.ToLower(a.Raw))
			if clause == "" {
				continue
			}
			for i, arg := range a.Modification.Args {
				if e, ok := arg.(gameast.Effect); ok {
					a.Modification.Args[i] = replaceRoleTokens(e, clause)
				}
			}
		}
	}
	for _, f := range card.Faces {
		postProcessRoleToken(f)
	}
}
