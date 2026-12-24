package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// token_artifact_type.go — the "artifact" of an artifact creature token.
//
// When the token text names a color word first, the exporter drops the
// card type: "create a 1/1 colorless Drone artifact creature token with
// flying" (Pinnacle Emissary) exports as CreateToken{types: ["drone"],
// color: ["colorless"]}, so the token entered as a plain creature. It
// didn't count as an artifact for metalcraft, affinity, "artifacts you
// control" counts, or Gimbal, Gremlin Prodigy's "differently named
// artifact tokens" (tape r3 g206 #609, #858). In the 2026-10 export 96
// token nodes say "artifact creature token" without "artifact" in their
// types; this recovers 95 of them (Thopter, Construct, Servo, Myr, Drone,
// Dalek makers ...). The one left (Oltec Matterweaver) exported no types.
//
// The rule: when an ability's text says "<word> artifact creature
// token(s)" and the CreateToken in that ability lists <word> as one of
// its types but not "artifact", add "artifact".

var tokenArtifactRE = regexp.MustCompile(`\b([a-z][a-z'’-]*) artifact creature tokens?\b`)

func recoverTokenArtifactType(raw string, root interface{}) {
	if root == nil || !strings.Contains(raw, "artifact creature token") {
		return
	}
	ms := tokenArtifactRE.FindAllStringSubmatch(strings.ToLower(raw), -1)
	if len(ms) == 0 {
		return
	}
	var toks []*gameast.CreateToken
	collectCreateTokens(reflect.ValueOf(root), &toks, 0)
	for _, tk := range toks {
		has := false
		for _, ty := range tk.Types {
			if strings.EqualFold(ty, "artifact") {
				has = true
				break
			}
		}
		if has {
			continue
		}
		for _, m := range ms {
			named := false
			for _, ty := range tk.Types {
				if strings.EqualFold(ty, m[1]) {
					named = true
					break
				}
			}
			if named {
				tk.Types = append(tk.Types, "artifact")
				break
			}
		}
	}
}

func postProcessTokenArtifactType(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			recoverTokenArtifactType(strings.ToLower(a.Raw), a.Effect)
		case *gameast.Triggered:
			recoverTokenArtifactType(strings.ToLower(a.Raw), a.Effect)
		case *gameast.Static:
			if a.Modification != nil {
				recoverTokenArtifactType(strings.ToLower(a.Raw), a.Modification.Args)
			}
		}
	}
	for _, f := range card.Faces {
		postProcessTokenArtifactType(f)
	}
}
