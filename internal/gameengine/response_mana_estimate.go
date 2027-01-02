package gameengine

// AvailableResponseManaEstimate includes only sources the response funding
// path can use. The general battlefield estimate serves other play paths.
func AvailableResponseManaEstimate(gs *GameState, seat *Seat) ColoredManaEstimate {
	est := floatingColoredManaEstimate(seat)
	if seat == nil || !ResponseManaFundingEnabled {
		return est
	}
	signets := 0
	for _, permanent := range seat.Battlefield {
		if permanent == nil || permanent.Card == nil || permanent.Tapped || permanent.PhasedOut {
			continue
		}
		if permanent.IsLand() {
			if !LandManaOverridden(gs, permanent) && est.addLandBundle(permanent) {
				continue
			}
			mask, colorless := landProducedProfileOn(gs, permanent)
			if mask != 0 || colorless {
				est.addSource(mask, colorless)
			}
			continue
		}
		pips, color := responseArtifactMana(gs, seat, permanent)
		if pips == 0 {
			continue
		}
		if isSignet(permanent.Card.DisplayName()) {
			signets++
		} else if slot := letterToColorSlot(color); slot >= 0 {
			est.Fixed[slot] += pips
		} else {
			est.Any += pips
		}
	}
	// A Signet can add net mana only after an independent source supplies
	// its activation cost.
	if est.Total() > 0 {
		est.Any += signets
	}
	return est
}

// CanPayCounterResponse uses the adjusted response cost with its original
// colored requirements, unless the commander alternative replaces the cost.
func CanPayCounterResponse(est ColoredManaEstimate, card *Card, cost int, commanderFree bool) bool {
	if commanderFree {
		return est.Total() >= cost
	}
	return canPayColoredCost(est, card, cost)
}

func responseArtifactMana(gs *GameState, seat *Seat, permanent *Permanent) (int, string) {
	if !IsArtifactOnly(permanent) || ArtifactHasDestructiveCost(permanent) {
		return 0, ""
	}
	card := permanent.Card
	switch card.DisplayName() {
	case "Sol Ring", "Mana Crypt", "Mana Vault", "Grim Monolith", "Basalt Monolith", "Thran Dynamo":
		return knownArtifactManaPotential(card), "C"
	case "Mox Amber":
		if color := moxAmberAvailableColor(gs, seat.Idx); color != "" {
			return 1, color
		}
		return 0, ""
	case "Chrome Mox":
		if color := chromeMoxImprintedColor(permanent); color != "" {
			return 1, color
		}
		return 0, ""
	case "Mox Opal":
		// Metalcraft: no mana with fewer than three artifacts, as in
		// ApplyArtifactMana. The estimate counted it anyway, so a seat with
		// Mox Opal and one other artifact looked able to cast a one-mana
		// spell it could not (the MAS game recorder's playable list: idle
		// and discard on Mana Vault with no mana at all).
		if !MetalcraftActive(gs, seat.Idx) {
			return 0, ""
		}
		return 1, ""
	case "Powerstone Token", "Jeweled Lotus":
		return 0, ""
	case "Fellwar Stone":
		// Tape r16: a colour an opponent's land could produce, or nothing.
		mask, c := couldProduceMana(gs, seat.Idx, couldProduceScope{opponents: true}, permanent)
		if color := couldProduceColor(seat, mask, c); color != "" {
			return 1, color
		}
		return 0, ""
	}
	if containsLower(card.TypeLine, "powerstone") {
		return 0, ""
	}
	return knownArtifactManaPotential(card), ""
}
