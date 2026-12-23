package specs

import "strings"

// MillCountEffect describes a static modification of an opponent's mill.
type MillCountEffect struct {
	Multiplier int
	Additional int
}

// MillCountReplacement declares card rules independently of the mill event
// implementation. The engine supplies the live controller and source state.
func MillCountReplacement(name string) (MillCountEffect, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "bruvac the grandiloquent":
		return MillCountEffect{Multiplier: 2}, true
	case "the water crystal":
		return MillCountEffect{Multiplier: 1, Additional: 4}, true
	default:
		return MillCountEffect{}, false
	}
}
