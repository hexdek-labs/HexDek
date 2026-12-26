package gameengine

// void_counter.go — the void counter Dauthi Voidwalker's replacement puts
// on a card it exiles ("instead exile it with a void counter on it"). Its
// sacrifice ability chooses "an exiled card with a void counter on it", so
// only cards marked here qualify. A card that leaves exile is a new object
// (CR 400.7) and loses the counter.

const metaVoidCounter = "void_counter"

// MarkVoidCounter puts a void counter on card (an exiled card).
func MarkVoidCounter(card *Card) {
	if card == nil {
		return
	}
	if card.Meta == nil {
		card.Meta = map[string]any{}
	}
	card.Meta[metaVoidCounter] = true
}

// HasVoidCounter reports whether card carries a void counter.
func HasVoidCounter(card *Card) bool {
	if card == nil || card.Meta == nil {
		return false
	}
	v, _ := card.Meta[metaVoidCounter].(bool)
	return v
}

// ClearVoidCounter removes it (the card left exile).
func ClearVoidCounter(card *Card) {
	if card != nil && card.Meta != nil {
		delete(card.Meta, metaVoidCounter)
	}
}
