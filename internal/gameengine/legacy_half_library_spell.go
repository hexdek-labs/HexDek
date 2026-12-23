package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

var legacyTargetedHalfLibrary = regexp.MustCompile(`^target (player|opponent) mills? half (?:their )?library,? rounded (up|down)\.?$`)

func legacyTargetedHalfLibrarySpell(card *Card) gameast.Effect {
	for _, ability := range card.AST.Abilities {
		body, ok := ability.(*gameast.Static)
		if !ok {
			continue
		}
		match := legacyTargetedHalfLibrary.FindStringSubmatch(strings.ToLower(strings.TrimSpace(body.Raw)))
		if match == nil {
			continue
		}
		count := halfTargetLibraryRoundedDown
		if match[2] == "up" {
			count = HalfTargetLibraryRoundedUp
		}
		return &gameast.Mill{
			Count:  *gameast.NumStr(count),
			Target: gameast.Filter{Base: match[1], Targeted: true},
		}
	}
	return nil
}
