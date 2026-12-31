package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// adventure_half.go — casting an Adventurer card as its Adventure (CR 715).
//
// CR 715.3b: a spell cast as an Adventure has only the Adventure's
// alternative characteristics (name, mana cost, type line, text). CR
// 715.3d: instead of going to the graveyard as it resolves, it is exiled,
// and its controller may cast the creature from exile later (not as an
// Adventure). CastAdventure used to pay, exile the card and grant the
// recast without ever casting the half: Stomp dealt no damage and nothing
// could respond. The half now goes on the card the way a split card's
// half does (split_half_cost.go) and is cast through CastSpell; leaving
// the stack takes it off again (MoveCard -> RestoreSplitHalfCost).

// SplitHalfAdventure is Card.SplitHalf while the Adventure half is on it.
const SplitHalfAdventure = 4

// adventureHalf is the card's Adventure half: its AST face and its printed
// mana cost (the part of "{2}{R} // {1}{R}" after the slashes).
func adventureHalf(c *Card) (*gameast.CardAST, string) {
	if c == nil || c.AST == nil || len(c.AST.Faces) == 0 {
		return nil, ""
	}
	face := c.AST.Faces[0]
	if parts := strings.Split(c.DisplayName(), " // "); len(parts) == 2 {
		for _, f := range c.AST.Faces {
			if f != nil && strings.EqualFold(f.Name, parts[1]) {
				face = f
			}
		}
	}
	cost := ""
	if parts := strings.Split(c.ManaCostString, " // "); len(parts) == 2 {
		cost = strings.TrimSpace(parts[1])
	}
	return face, cost
}

// UseAdventureHalf puts card's Adventure half on it (CR 715.3b). false
// when the card has no recognizable Adventure half.
func UseAdventureHalf(c *Card) bool {
	face, cost := adventureHalf(c)
	if face == nil || cost == "" {
		return false
	}
	RestoreSplitHalfCost(c)
	c.saveSplit()
	c.ManaCostString = cost
	c.CMC = splitHalfManaValue(cost)
	c.AST = face
	tl := c.AltFaceTypeLine
	if tl == "" {
		tl = "sorcery — adventure" // timing-safe when the type line is unknown
	}
	c.TypeLine = tl
	front, sub, _ := strings.Cut(tl, " — ")
	c.Types = append(strings.Fields(front), strings.Fields(sub)...)
	c.Colors = nil
	req := ParseCostRequirements(cost)
	for slot, col := range []string{"W", "U", "B", "R", "G"} {
		if req.Pure[slot] > 0 {
			c.Colors = append(c.Colors, col)
		}
	}
	c.landProfileReady, c.ProducedColorsReady, c.oracleTextAST = false, false, nil
	c.SplitHalf = SplitHalfAdventure
	return true
}

// resolvingAdventure reports whether a resolving spell was cast as an
// Adventure (read before it leaves the stack, which takes the half off).
func resolvingAdventure(item *StackItem) bool {
	return item != nil && item.Card != nil && item.Card.SplitHalf == SplitHalfAdventure
}

// exileResolvedAdventure exiles a resolved Adventure and lets its
// controller cast the creature from exile (CR 715.3d).
func exileResolvedAdventure(gs *GameState, item *StackItem) {
	MoveCard(gs, item.Card, item.Card.Owner, "stack", "exile", "adventure")
	RegisterZoneCastGrant(gs, item.Card, NewAdventureCreatureCastPermission(manaCostOf(item.Card)))
	gs.LogEvent(Event{
		Kind:   "resolve",
		Seat:   item.Controller,
		Source: item.Card.DisplayName(),
		Details: map[string]interface{}{
			"to":       "exile",
			"reason":   "adventure",
			"rule":     "715.3d",
			"stack_id": item.ID,
		},
	})
}
