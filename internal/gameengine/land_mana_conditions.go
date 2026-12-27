package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// land_mana_conditions.go — #1280: "Activate only if …" mana abilities.
//
// The plain-tap land profile dropped every coloured ability of a land that
// had an activation restriction, wherever the restriction sat. So Spire of
// Industry never made coloured mana even with an artifact, and the Verge
// lands — "{T}: Add {U}. {T}: Add {B}. Activate only if you control an
// Island or a Swamp." — tapped for nothing at all (both of their abilities
// are coloured). The restriction now attaches to the mana ability it
// follows (land_mana_profile.go) and is checked here against the land's
// controller's board when the land is tapped or counted:
//
//	"activate only if you control a(n) X [or a(n) Y …]"
//	"activate only if you control N or more X"
//
// Any other condition is unknown and the ability stays out, as before.

var (
	landCondControlRE  = regexp.MustCompile(`^activate only if you control (?:an? )?(.+)$`)
	landCondNOrMoreRE  = regexp.MustCompile(`^activate only if you control (\w+) or more (.+)$`)
	landCondOrSplitRE  = regexp.MustCompile(`,? or (?:an? )?`)
	landCondNumberWord = map[string]int{"two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "ten": 10}
)

// landCondMet reports whether a restricted mana ability of land may be
// activated now.
func landCondMet(gs *GameState, land *Permanent, cond string) bool {
	if gs == nil || land == nil {
		return false
	}
	seat := land.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	count := func(noun string) (int, bool) {
		pred, ok := cpPermanentPredicate(gs, land, strings.TrimSpace(noun))
		if !ok {
			return 0, false
		}
		n := 0
		for _, q := range gs.Seats[seat].Battlefield {
			if q != nil && !q.PhasedOut && pred(q) {
				n++
			}
		}
		return n, true
	}
	if m := landCondNOrMoreRE.FindStringSubmatch(cond); m != nil {
		need, ok := landCondNumberWord[m[1]]
		if !ok {
			n, err := strconv.Atoi(m[1])
			if err != nil {
				return false
			}
			need = n
		}
		n, ok := count(m[2])
		return ok && n >= need
	}
	if m := landCondControlRE.FindStringSubmatch(cond); m != nil {
		for _, noun := range landCondOrSplitRE.Split(m[1], -1) {
			if n, ok := count(noun); ok && n > 0 {
				return true
			}
		}
	}
	return false
}

// landProducedProfileOn is landProducedProfile for a land on the
// battlefield: it adds the restricted abilities whose condition holds.
func landProducedProfileOn(gs *GameState, land *Permanent) (uint8, bool) {
	if land == nil {
		return 0, false
	}
	if gs != nil {
		// Tape r16: "any color that a land an opponent controls could
		// produce" (Exotic Orchard, Reflecting Pool) is what those lands
		// make now, not every colour.
		if scope, ok := couldProduceScopeOf(land.Card); ok && !LandManaOverridden(gs, land) {
			m, c := couldProduceMana(gs, land.Controller, scope, land)
			_, printedC := landProducedProfile(land.Card)
			gm, gc := landGrantedManaProfile(gs, land)
			return m | gm | landEffectiveTypeColorBits(gs, land), c || printedC || gc
		}
	}
	if m, c, ok := landLostAbilitiesMana(gs, land); ok {
		gm, gc := landGrantedManaProfile(gs, land)
		return m | gm, c || gc
	}
	mask, colorless := landProducedProfile(land.Card)
	for _, ca := range cachedLandManaProfile(land.Card).conds {
		if landCondMet(gs, land, ca.cond) {
			mask |= ca.mask
			colorless = colorless || ca.colorless
		}
	}
	// #1297: "{T}: Add ..." granted to the land (Abundant Growth, Gift of
	// Paradise, Chromatic Lantern).
	gm, gc := landGrantedManaProfile(gs, land)
	// Tape r15: a basic land type granted by a continuous effect (Urborg,
	// Yavimaya, Prismatic Omen) carries its intrinsic mana ability.
	return mask | gm | landEffectiveTypeColorBits(gs, land), colorless || gc
}

// landCanProduceColorOn is LandCanProduceColor for a land on the
// battlefield (restricted abilities included when their condition holds).
func landCanProduceColorOn(gs *GameState, land *Permanent, color string) bool {
	if land == nil {
		return false
	}
	if _, scoped := couldProduceScopeOf(land.Card); !scoped && LandCanProduceColor(land.Card, color) && !LandManaOverridden(gs, land) {
		return true
	}
	mask, colorless := landProducedProfileOn(gs, land)
	if color == "C" {
		return colorless
	}
	return mask&colorLetterBit(color) != 0
}

// landTapIsPainfulOn: tapping land for color costs life or damage — either
// through its unrestricted profile, or because only a painful restricted
// ability (Spire of Industry's "pay 1 life") gives that colour.
func landTapIsPainfulOn(gs *GameState, land *Permanent, color string) bool {
	if land == nil || LandManaOverridden(gs, land) {
		return false
	}
	if LandCanProduceColor(land.Card, color) {
		return landTapIsPainful(land.Card, color) && landGrantedAmount(gs, land, color) == 0
	}
	if landGrantedAmount(gs, land, color) > 0 {
		return false // a granted ability gives it painlessly
	}
	b := colorLetterBit(color)
	painless := false
	painful := false
	for _, ca := range cachedLandManaProfile(land.Card).conds {
		gives := (color == "C" && ca.colorless) || (b != 0 && ca.mask&b != 0)
		if !gives || !landCondMet(gs, land, ca.cond) {
			continue
		}
		if ca.painful {
			painful = true
		} else {
			painless = true
		}
	}
	return painful && !painless
}
