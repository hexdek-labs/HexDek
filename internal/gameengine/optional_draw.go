package gameengine

// OptionalDrawChooser lets a Hat choose whether to take an optional draw
// when the ability resolves. A Hat that omits it uses the card's default.
type OptionalDrawChooser interface {
	ChooseOptionalDraw(gs *GameState, seat int, source *Card) bool
}
