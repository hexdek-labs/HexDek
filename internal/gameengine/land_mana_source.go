package gameengine

// LandCanProduceColor reports whether this land's printed mana profile
// includes the given color.
func LandCanProduceColor(card *Card, color string) bool {
	mask, colorless := landProducedProfile(card)
	for i, name := range []string{"W", "U", "B", "R", "G"} {
		if color == name {
			return mask&(1<<i) != 0
		}
	}
	return color == "C" && colorless
}

// LandColorFlexibility is how many colours (W U B R G, and C) land can
// make right now. The float pass taps the least flexible lands first so a
// dual-coloured land picks the colour the single-coloured ones don't cover
// (tape r17: a Forest under Urborg always made {B} and Vault of Champions
// always made {W}, so Sin and Queen Marchesa were never cast).
func LandColorFlexibility(gs *GameState, land *Permanent) int {
	mask, colorless := landProducedProfileOn(gs, land)
	n := 0
	for b := mask; b != 0; b &= b - 1 {
		n++
	}
	if colorless {
		n++
	}
	return n
}

// TapLandForColor is used when the pilot has already committed to a specific pip.
func TapLandForColor(gs *GameState, seat *Seat, land *Permanent, color string) bool {
	if seat == nil || land == nil || land.Card == nil || land.Tapped || land.PhasedOut ||
		land.Controller != seat.Idx || !land.IsLand() || !landCanProduceColorOn(gs, land, color) {
		return false
	}
	if landTapIsPainfulOn(gs, land, color) && landTapPainIsLethal(seat, land) {
		return false
	}
	land.Tapped = true
	defer fireTapForManaTriggers(gs, land, color) // CR 605.1b triggered mana abilities
	if addLandManaBundle(gs, seat, land, color) {
		return true
	}
	n := 1
	if g := landGrantedAmount(gs, land, color); g > 1 || (g == 1 && landTapIsPainfulOn(gs, land, color)) {
		n = g // #1297: the granted ability (Gift of Paradise adds two)
	} else if landTapIsPainfulOn(gs, land, color) {
		n = chargeLandTapPain(gs, seat, land, color)
	}
	AddMana(gs, seat, color, n, land.Card.DisplayName())
	return true
}

// TapLandForMana credits one color the land can actually produce. Prefer
// uncovered pips on a response or on spells in the active player's hand.
func TapLandForMana(gs *GameState, seat *Seat, land *Permanent, spell *Card) bool {
	if seat == nil || land == nil || land.Card == nil || land.Tapped || land.PhasedOut ||
		land.Controller != seat.Idx || !land.IsLand() {
		return false
	}
	mask, colorless := landProducedProfileOn(gs, land)
	if mask == 0 && !colorless {
		// Only a spend-restricted ability (Ancient Ziggurat, Mishra's
		// Workshop): tap it when a spell may spend that mana.
		return tapLandForRestrictedMana(gs, seat, land, spell, -1)
	}
	pool := EnsureTypedPool(seat)
	floating := [6]int{pool.W, pool.U, pool.B, pool.R, pool.G, pool.C}
	var want [6]int
	if spell != nil {
		want = ParseCostRequirements(spell.ManaCostString).Pure
	} else {
		// The command zone counts too: a commander's pips are checked
		// when it is cast, so a dual land should pick a colour it needs.
		candidates := append(append([]*Card(nil), seat.Hand...), seat.CommandZone...)
		for _, card := range candidates {
			if card == nil {
				continue
			}
			req := ParseCostRequirements(card.ManaCostString)
			for slot, count := range req.Pure {
				want[slot] = max(want[slot], count)
			}
		}
	}
	// #1280 — a colour only a painful ability gives (pain land, Mana
	// Confluence, City of Brass) is chosen only when it covers a pip the
	// painless options cannot; ties go to the painless option.
	selected, best, selectedPainful := "", -1, false
	for slot, color := range []string{"W", "U", "B", "R", "G", "C"} {
		if (slot == manaSlotC && !colorless) || (slot != manaSlotC && mask&(1<<slot) == 0) {
			continue
		}
		score := max(0, want[slot]-floating[slot])
		painful := landTapIsPainfulOn(gs, land, color)
		if painful && landTapPainIsLethal(seat, land) {
			continue // never tap a land into lethal pain (tape r20 g1903)
		}
		if score > best || (score == best && selectedPainful && !painful) {
			selected, best, selectedPainful = color, score, painful
		}
	}
	// A spend-restricted ability (Castle Doom's "any colour, artifact
	// spells only") is used when it covers more for a spell it may pay.
	if tapLandForRestrictedMana(gs, seat, land, spell, best) {
		return true
	}
	if selected == "" {
		return false // every colour it makes would cost lethal pain
	}
	land.Tapped = true
	if addLandManaBundle(gs, seat, land, selected) {
		fireTapForManaTriggers(gs, land, selected)
		return true
	}
	n := 1
	if g := landGrantedAmount(gs, land, selected); g > 1 {
		n = g // #1297: the granted ability (Gift of Paradise adds two)
	} else if selectedPainful {
		n = chargeLandTapPain(gs, seat, land, selected)
	}
	AddMana(gs, seat, selected, n, land.Card.DisplayName())
	// Triggered mana abilities (Wild Growth, Crypt Ghast; CR 605.1b).
	fireTapForManaTriggers(gs, land, selected)
	return true
}

// IsMultiManaLand: one plain tap of this land adds more than one mana
// (Azorius Chancery's {W}{U}, Guildless Commons' {C}{C}).
func IsMultiManaLand(c *Card) bool {
	return len(cachedLandManaProfile(c).bundle) > 1
}

// addLandManaBundle adds every symbol of the land's fixed multi-mana
// ability when the tap is for one of them. A bounce land tapped for {U}
// still adds {W}{U}: the ability has no choice. A colour that comes from
// a granted ability (Chromatic Lantern) or the land's type instead keeps
// the ordinary single-mana path.
func addLandManaBundle(gs *GameState, seat *Seat, land *Permanent, color string) bool {
	prof := cachedLandManaProfile(land.Card)
	bundle := prof.bundle
	if len(bundle) < 2 {
		// A restricted multi-mana ability adds its whole bundle while its
		// condition holds (Temple of the False God with five lands).
		for _, ca := range prof.conds {
			if len(ca.bundle) > 1 && landCondMet(gs, land, ca.cond) {
				bundle = ca.bundle
				break
			}
		}
	}
	if len(bundle) < 2 || LandManaOverridden(gs, land) {
		return false
	}
	hit := -1
	for i, c := range bundle {
		if c == color {
			hit = i
			break
		}
	}
	if hit < 0 || landGrantedAmount(gs, land, color) > 1 {
		return false
	}
	name := land.Card.DisplayName()
	AddMana(gs, seat, color, 1, name)
	for i, c := range bundle {
		if i != hit {
			AddMana(gs, seat, c, 1, name)
		}
	}
	return true
}

// landTapIsPainful: producing color from this land costs life or damage.
func landTapIsPainful(card *Card, color string) bool {
	prof := effectiveLandManaProfile(card)
	if !prof.parsed {
		return false
	}
	if color == "C" {
		return prof.colorlessPainful
	}
	b := colorLetterBit(color)
	return b != 0 && prof.painful&b != 0 && prof.free&b == 0 && landTypeColorBits(card)&b == 0
}

// chargeLandTapPain charges a painful plain tap and returns how much mana
// it adds. Inside a speculative tap (the pilot floating its whole mana
// base) the charge is deferred: if the mana goes unspent the tap is undone
// at the end of the step and costs nothing, otherwise
// ReleaseSpeculativeMana charges it then.
func chargeLandTapPain(gs *GameState, seat *Seat, land *Permanent, color string) int {
	prof := effectiveLandManaProfile(land.Card)
	n := 1
	if color == "C" && prof.painfulColorlessN > 1 {
		n = prof.painfulColorlessN
	}
	if gs != nil && gs.speculativeTapDepth > 0 {
		if land.Flags == nil {
			land.Flags = map[string]int{}
		}
		land.Flags[flagPendingTapDamage] = prof.painDmg
		land.Flags[flagPendingTapLife] = prof.payLife
		return n
	}
	applyLandTapPain(gs, seat, land, prof.painDmg, prof.payLife)
	return n
}

const (
	flagPendingTapDamage = "pending_tap_damage"
	flagPendingTapLife   = "pending_tap_life"
)

func applyLandTapPain(gs *GameState, seat *Seat, land *Permanent, dmg, life int) {
	if gs == nil || seat == nil {
		return
	}
	name := ""
	if land != nil && land.Card != nil {
		name = land.Card.DisplayName()
	}
	gs.LogEvent(Event{
		Kind:   "land_tap_cost",
		Seat:   seat.Idx,
		Target: seat.Idx,
		Source: name,
		Amount: dmg + life,
		Details: map[string]interface{}{
			"damage":   dmg,
			"pay_life": life,
		},
	})
	if life > 0 {
		LoseLife(gs, seat.Idx, life, name)
	}
	if dmg > 0 {
		DealDamage(gs, seat.Idx, dmg, name)
	}
}

// settlePendingTapPain charges (spent=true) or drops the deferred cost of
// a speculative painful tap.
func settlePendingTapPain(gs *GameState, seat *Seat, p *Permanent, spent bool) {
	if p == nil || p.Flags == nil {
		return
	}
	dmg, life := p.Flags[flagPendingTapDamage], p.Flags[flagPendingTapLife]
	delete(p.Flags, flagPendingTapDamage)
	delete(p.Flags, flagPendingTapLife)
	if spent && (dmg > 0 || life > 0) {
		applyLandTapPain(gs, seat, p, dmg, life)
	}
}

// landTapPainIsLethal: the damage or life a painful tap of land costs would
// leave its controller at 0 or less. The auto-payer tapped City of Brass at
// 1 life while Glimmervoid and Arcane Signet sat unused, and its controller
// died to the land (tape r20 g1903 #889-#910). A painful mode is never
// chosen then; a land with no painless mode isn't tapped.
func landTapPainIsLethal(seat *Seat, land *Permanent) bool {
	if seat == nil || land == nil || land.Card == nil {
		return false
	}
	prof := effectiveLandManaProfile(land.Card)
	cost := prof.painDmg + prof.payLife
	return cost > 0 && seat.Life <= cost
}
