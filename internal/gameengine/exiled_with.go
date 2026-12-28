package gameengine

// exiled_with.go — "cards exiled with <this object>" (CR §607.2a: an
// ability that exiles cards and an ability that refers to cards "exiled
// with [this object]" printed on the same object are linked). Myr Welder
// ("Imprint — {T}: Exile target artifact card from a graveyard. This
// creature has all activated abilities of all cards exiled with it"),
// Dark Impostor, Patchwork Crawler and the like exile cards through the
// ordinary Exile effect, which recorded nothing about who exiled them,
// so the second ability saw an empty set.
//
// Every card that reaches exile while an activated or triggered ability
// of a permanent is resolving is recorded on that permanent. The record
// is a plain list of card pointers on the permanent (gone with it when it
// leaves the battlefield, a new object, CR §400.7); a card that has left
// exile since is dropped on read.

// recordExiledWith notes card as exiled with the permanent whose ability
// is resolving, if any.
func recordExiledWith(gs *GameState, card *Card) {
	if gs == nil || card == nil || len(gs.resolvingItems) == 0 {
		return
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil || it.Source == nil || (it.Kind != "activated" && it.Kind != "triggered") {
		return
	}
	src := it.Source
	if src.Card == card || !IsEffectivelyOnBattlefield(gs, src) {
		return
	}
	for _, c := range src.ExiledWith {
		if c == card {
			return
		}
	}
	src.ExiledWith = append(src.ExiledWith, card)
}

// CardsExiledWith returns the cards in exile that p's abilities exiled:
// its "until it leaves" links and every card its abilities exiled.
func CardsExiledWith(gs *GameState, p *Permanent) []*Card {
	if gs == nil || p == nil {
		return nil
	}
	var out []*Card
	seen := map[*Card]bool{}
	for _, list := range [][]*Card{p.LinkedExile, p.ExiledWith} {
		for _, c := range list {
			if c == nil || seen[c] || !cardInSomeExile(gs, c) {
				continue
			}
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

func cardInSomeExile(gs *GameState, c *Card) bool {
	if c.Owner >= 0 && c.Owner < len(gs.Seats) && gs.Seats[c.Owner] != nil {
		for _, e := range gs.Seats[c.Owner].Exile {
			if e == c {
				return true
			}
		}
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, e := range s.Exile {
			if e == c {
				return true
			}
		}
	}
	return false
}
