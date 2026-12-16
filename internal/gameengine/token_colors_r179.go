package gameengine

import "strings"

// token_colors_r179.go — normalisation for the colour list the parser puts
// on a gameast.CreateToken node.
//
// The corpus writes single-letter codes ("W", "U", "B", "R", "G") and the
// literal word "colorless", counted over data/rules/ast_dataset.jsonl:
// 805 of 2192 structured CreateToken nodes carry a colour, and 127 of those
// say "colorless". "Colorless" is the ABSENCE of colour, not a sixth one —
// a token carrying it must end up with an empty Colors slice, or every
// "whenever a colorless creature enters" style reader and every
// colour-restricted target filter gets a wrong answer in the other
// direction.
var tokenColorCodes = map[string]string{
	"w": "W", "white": "W",
	"u": "U", "blue": "U",
	"b": "B", "black": "B",
	"r": "R", "red": "R",
	"g": "G", "green": "G",
}

// normalizeTokenColors maps a CreateToken.Color list to the Card.Colors
// representation. Unrecognised entries are dropped rather than passed
// through: a colour string nothing can read is the same defect as no
// colour at all, and silently inventing one is worse.
func normalizeTokenColors(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, c := range in {
		code, ok := tokenColorCodes[strings.ToLower(strings.TrimSpace(c))]
		if !ok || seen[code] {
			continue
		}
		seen[code] = true
		out = append(out, code)
	}
	return out
}
