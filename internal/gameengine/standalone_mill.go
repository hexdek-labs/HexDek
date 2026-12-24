package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

var reStandaloneMill = regexp.MustCompile(`(?i)^mill (a|an|zero|one|two|three|four|five|six|seven|eight|nine|ten|\d+)(?: cards?)?$`)

func standaloneMillCount(raw string) (int, bool) {
	m := reStandaloneMill.FindStringSubmatch(strings.TrimRight(strings.TrimSpace(raw), "."))
	if m == nil {
		return 0, false
	}
	switch strings.ToLower(m[1]) {
	case "a", "an":
		return 1, true
	case "zero":
		return 0, true
	}
	if n, err := strconv.Atoi(m[1]); err == nil {
		return n, n >= 0
	}
	return wordToInt(strings.ToLower(m[1]))
}

func resolveStandaloneMill(gs *GameState, src *Permanent, raw string) bool {
	n, ok := standaloneMillCount(raw)
	if !ok || gs == nil || src == nil {
		return false
	}
	seat := controllerSeat(src)
	if item := gs.currentResolution(); item != nil && item.Source == src && (item.Kind == "activated" || item.Kind == "triggered") {
		seat = item.Controller
	}
	if seat < 0 || seat >= len(gs.Seats) {
		return false
	}
	MillBatch(gs, []int{seat}, n, src)
	return true
}
