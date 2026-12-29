package gameengine

// use_hints.go — like HideawayPlayUseful, for cards with a handler: the card
// knows when using it would do nothing; whether to use it stays the Hat's call.

// ActivationUseful and CastUseful let a card's handler tell the turn driver
// that using it now would do nothing worthwhile. Nil entries mean "yes".
var (
	ActivationUseful = map[string]func(gs *GameState, p *Permanent, abilityIdx int) bool{}
	CastUseful       = map[string]func(gs *GameState, seat int, c *Card) bool{}
)

// CastIsUseful consults CastUseful for c.
func CastIsUseful(gs *GameState, seat int, c *Card) bool {
	f := CastUseful[c.DisplayName()]
	return f == nil || f(gs, seat, c)
}

// ActivationHintOK consults ActivationUseful for p.
func ActivationHintOK(gs *GameState, p *Permanent, abilityIdx int) bool {
	f := ActivationUseful[p.Card.DisplayName()]
	return f == nil || f(gs, p, abilityIdx)
}
