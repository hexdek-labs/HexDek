package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// residual_player_life.go — "<player> loses / gains N life" left as text:
// "defending player loses 2 life" (Keeper of Tresserhorn, Lim-Dûl's
// Paladin, after "it assigns no combat damage this turn and"), "that
// player loses 3 life" (Scroll of Griselbrand, Carrion Locust, Diplomacy
// of the Wastes), "that creature's controller loses 1 life" (Carnage
// Gladiator, Baneblade Scoundrel), "each opponent gains 10 life" (Aria of
// Flame), "each player gains 3 life" (Fall to Earth), "target opponent
// gains 5 life" (Fiery Justice, Phelddagrif). The text matcher had no
// player-subject life arm; the sentence is resolved as the typed
// LoseLife / GainLife node with the player filter the rest of the engine
// already resolves.

var reResPlayerLife = regexp.MustCompile(`^(defending player|that player|target player|target opponent|each opponent|each other player|each player|its controller|that creature's controller|that permanent's controller) (loses|gains) (\d+|one|two|three|four|five|six|seven|eight|nine|ten) life\.?$`)

func resolvePlayerLifeText(gs *GameState, src *Permanent, raw string) bool {
	m := reResPlayerLife.FindStringSubmatch(strings.ToLower(strings.TrimSpace(raw)))
	if m == nil {
		return false
	}
	n, ok := atoiSafe(m[3])
	if !ok {
		n, ok = wordToInt(m[3])
	}
	if !ok || n <= 0 {
		return false
	}
	var f gameast.Filter
	switch m[1] {
	case "defending player":
		f = gameast.Filter{Base: "defending_player"}
	case "that player":
		f = gameast.Filter{Base: "that_player"}
	case "target player":
		f = gameast.Filter{Base: "player", Targeted: true}
	case "target opponent":
		f = gameast.Filter{Base: "opponent", Targeted: true}
	case "each opponent", "each other player":
		f = gameast.Filter{Base: "opponent", Quantifier: "each"}
	case "each player":
		f = gameast.Filter{Base: "player", Quantifier: "each"}
	default: // its / that creature's / that permanent's controller
		f = gameast.Filter{Base: "its_controller"}
	}
	if m[2] == "loses" {
		ResolveEffect(gs, src, &gameast.LoseLife{Amount: *gameast.NumInt(n), Target: f})
	} else {
		ResolveEffect(gs, src, &gameast.GainLife{Amount: *gameast.NumInt(n), Target: f})
	}
	return true
}
