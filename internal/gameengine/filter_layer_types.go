package gameengine

// filter_layer_types.go — a filter's card type is the permanent's type
// NOW, after continuous effects (CR 613.1d, layer 4).
//
// matchesPermanentBase reads the printed Card.Types. A creature that Song
// of the Dryads or Imprisoned in the Moon turned into a land was still a
// "creature" to every filter — Wrath of God / Day of Judgment destroyed
// it, removal could target it — and a land animated into a creature by a
// layer-4 effect was not one. When a layer-4 effect exists in the game and
// changes a permanent's card types, the matcher reads a shadow of the
// permanent whose Card.Types are the effective types, subtypes and
// supertypes. Games with no type-changing effect never pay for the layer
// read (GameState.typeLayerSeen).

// mainCardTypes are the card types (CR 300.1) whose presence a layer-4
// effect can change and filters test.
var mainCardTypes = [...]string{"creature", "land", "artifact", "enchantment", "planeswalker", "battle"}

// layerTypedPermanent returns p, or, when continuous effects change which
// card types p has, a shallow copy whose Card.Types are p's effective
// types. The copy is for reading only.
func layerTypedPermanent(gs *GameState, p *Permanent) *Permanent {
	if gs == nil || !gs.typeLayerSeen || p == nil || p.Card == nil {
		return p
	}
	chars := GetEffectiveCharacteristics(gs, p)
	if chars == nil {
		return p
	}
	changed := false
	for _, t := range mainCardTypes {
		if hasTypeInSlice(p.Card.Types, t) != hasTypeInSlice(chars.Types, t) {
			changed = true
			break
		}
	}
	if !changed {
		return p
	}
	card := *p.Card
	types := make([]string, 0, len(chars.Types)+len(chars.Subtypes)+len(chars.Supertypes))
	types = append(types, chars.Supertypes...)
	types = append(types, chars.Types...)
	for _, st := range chars.Subtypes {
		types = append(types, lowerASCII(st))
	}
	card.Types = types
	shadow := *p
	shadow.Card = &card
	return &shadow
}

func lowerASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}
