package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// land_mana_profile.go — #1280: what a land's mana abilities actually
// give for a plain tap.
//
// Lands are tapped through a shortcut (TapLandForMana / TapLandForColor)
// that never runs the land's activated ability, so the colour profile is
// all the engine knows. That profile used to be a text scan for "add {x}"
// / "any color", which read past everything else on the ability:
//
//	Cabal Stronghold  "{3}, {T}: Add {B} …"        gave {B} for free
//	Opal Palace       "{1}, {T}: Add … identity"  gave any colour for free
//	Llanowar Wastes   "… This land deals 1 damage" never dealt it
//	Mana Confluence   "{T}, Pay 1 life: …"        never cost the life
//	Command Tower     "… your commander's color identity" made every colour
//
// The profile is now read from the land's parsed mana abilities:
//
//   - only abilities whose whole cost is {T} (optionally plus "pay N life")
//     count; an ability that also costs mana, a sacrifice, or carries an
//     "activate only if" restriction is not a plain tap and is left out
//     (filter lands make only what their free ability makes);
//   - colours that come only from a painful ability (a self_damage rider,
//     a "pay N life" cost, or City of Brass's becomes-tapped damage) are
//     tracked apart, so the tapper can prefer a painless colour and charge
//     the pain when it does pick one;
//   - "any color in your commander's color identity" is intersected with
//     the owner's commander identity (stamped at commander setup).
//
// A land with no parsed mana ability keeps the old text-scan profile.

type landManaProfile struct {
	free      uint8 // colours from a painless plain tap
	painful   uint8 // colours only a painful plain tap gives
	colorless bool  // a plain tap can give {C} (painless)
	// colorlessPainful: {C} only from a painful tap (Ancient Tomb).
	colorlessPainful  bool
	painfulColorlessN int
	painDmg           int  // damage dealt to the controller by a painful tap
	payLife           int  // life paid by a painful tap
	parsed            bool // the profile came from parsed mana abilities
	// identFree / identPainful: colours from \"any color in your
	// commander's color identity\" abilities, before the identity limit.
	identFree, identPainful uint8
	// conds: plain-tap abilities that carry an "activate only if …"
	// restriction (#1280); they count only while the condition holds
	// (land_mana_conditions.go).
	conds []landCondAbility
	// bundle: the fixed mana a plain painless tap adds when that is more
	// than one symbol ("{T}: Add {W}{U}" — the Ravnica bounce lands,
	// Karoo, Coral Atoll, Guildless Commons, Teferi's Isle). One tap adds
	// every symbol. Unset when the mana carries a spend restriction
	// (Mishra's Workshop, Eldrazi Temple) or an activation restriction,
	// which this shortcut does not model.
	bundle []string
	// spend: plain-tap abilities whose mana may be spent only on some
	// spells (land_spend_restriction.go). They are not in free/colorless.
	spend []landSpendAbility
}

// landCondAbility is one restricted mana ability's contribution.
type landCondAbility struct {
	mask      uint8
	colorless bool
	painful   bool
	cond      string // the restriction text, lowercased
	// bundle: the fixed multi-mana it adds ("{T}: Add {C}{C}. Activate
	// only if you control five or more lands." — Temple of the False
	// God), when it is the land's only mana ability; nil otherwise.
	bundle []string
}

const allColorBits = colorBitMaskW | colorBitMaskU | colorBitMaskB | colorBitMaskR | colorBitMaskG

func colorLetterBit(s string) uint8 {
	switch strings.ToUpper(s) {
	case "W":
		return colorBitMaskW
	case "U":
		return colorBitMaskU
	case "B":
		return colorBitMaskB
	case "R":
		return colorBitMaskR
	case "G":
		return colorBitMaskG
	}
	return 0
}

// manaEffectColors returns the colours (and colorless) a mana effect adds.
// known=false when the effect shape is not one this reader understands.
func manaEffectColors(e gameast.Effect, raw string) (mask uint8, colorless, known bool) {
	switch v := e.(type) {
	case *gameast.AddMana:
		if v.AnyColorCount > 0 {
			return allColorBits, false, true
		}
		for _, sym := range v.Pool {
			for _, c := range sym.Color {
				if strings.EqualFold(c, "C") {
					colorless = true
				} else {
					mask |= colorLetterBit(c)
				}
			}
		}
		return mask, colorless, mask != 0 || colorless
	case *gameast.Choice:
		for _, opt := range v.Options {
			m, c, ok := manaEffectColors(opt, raw)
			if !ok {
				return 0, false, false
			}
			mask |= m
			colorless = colorless || c
		}
		return mask, colorless, len(v.Options) > 0
	case *gameast.ModificationEffect:
		if v.ModKind == "add_mana_per" {
			sym := strings.Trim(strings.ToUpper(modArgString(v.Args, 0)), "{}")
			if sym == "C" {
				return 0, true, true
			}
			if b := colorLetterBit(sym); b != 0 {
				return b, false, true
			}
		}
	}
	return 0, false, false
}

// landManaProfileOf reads the plain-tap profile from the card's AST.
func landManaProfileOf(c *Card) landManaProfile {
	var prof landManaProfile
	if c == nil || c.AST == nil {
		return prof
	}
	// A placeholder mana ability reads from its printed line
	// (placeholder_oracle_text.go): Forbidden Orchard.
	abilities := withPlaceholderManaEffects(c)
	selfDmg, tappedDmg := 0, 0
	manaAbilities := 0
	spendRestricted := false
	var bundles [][]string
	// #1280: an "activate only if …" static restricts the mana ability it
	// follows (Verge lands restrict only their second colour).
	restrictionOf := map[*gameast.Activated]string{}
	// "Spend this mana only to cast ..." restricts the mana ability right
	// before it (Castle Doom's second ability, not its {C}).
	spendTagOf := map[*gameast.Activated]string{}
	var lastMana *gameast.Activated
	for _, ab := range abilities {
		switch v := ab.(type) {
		case *gameast.Activated:
			// The restriction belongs to the ability right before it, mana
			// or not (Mirrex's restricted ability is its token maker).
			lastMana = nil
			if effectProducesMana(v.Effect) && !effectTargets(v.Effect) {
				manaAbilities++
				lastMana = v
			}
		case *gameast.Static:
			if v.Modification == nil {
				continue
			}
			switch v.Modification.ModKind {
			case "mana_restriction":
				spendRestricted = true
				if lastMana != nil {
					if tag := landSpendTag(v.Raw); tag != "" {
						spendTagOf[lastMana] = tag
					}
				}
			case "self_damage":
				selfDmg = manaRiderAmount(v.Modification.Args)
			case "activation_restriction":
				if lastMana != nil {
					restrictionOf[lastMana] = strings.ToLower(strings.TrimSpace(modArgString(v.Modification.Args, 0)))
				}
			}
		case *gameast.Triggered:
			// City of Brass: "Whenever this land becomes tapped, it deals
			// 1 damage to you."
			if v.Trigger.Event == "becomes_tapped" {
				if d, ok := v.Effect.(*gameast.Damage); ok && d.Target.Base == "you" {
					if n, ok := d.Amount.IntVal(); ok && n > 0 {
						tappedDmg = n
					}
				}
			}
		}
	}
	for _, ab := range abilities {
		act, ok := ab.(*gameast.Activated)
		if !ok || !effectProducesMana(act.Effect) || effectTargets(act.Effect) {
			continue
		}
		mask, colorless, known := manaEffectColors(act.Effect, act.Raw)
		if !known {
			continue
		}
		prof.parsed = true
		cost := act.Cost
		if !cost.Tap || cost.Untap || cost.Sacrifice != nil || cost.Discard != nil || cost.ExileSelf ||
			cost.ReturnSelfToHand || cost.RemoveCountersN != nil || len(cost.Extra) > 0 ||
			(cost.Mana != nil && len(cost.Mana.Symbols) > 0) {
			continue // not a plain tap
		}
		if tag, ok := spendTagOf[act]; ok {
			ab := landSpendAbility{mask: mask, colorless: colorless, tag: tag}
			if am, ok := act.Effect.(*gameast.AddMana); ok && am.AnyColorCount > 0 {
				ab.anyColor = true
			}
			ab.bundle = fixedManaBundle(act.Effect)
			if cost.PayLife != nil {
				ab.payLife = *cost.PayLife
			}
			prof.spend = append(prof.spend, ab)
			continue
		}
		identity := strings.Contains(strings.ToLower(act.Raw), "commander's color identity")
		colored := mask != 0
		life := 0
		if cost.PayLife != nil {
			life = *cost.PayLife
		}
		dmg := tappedDmg
		// The self_damage rider belongs to the coloured ability (pain
		// lands) or to the card's only mana ability (Ancient Tomb).
		if selfDmg > 0 && (colored || manaAbilities == 1) {
			dmg += selfDmg
		}
		if cond, ok := restrictionOf[act]; ok {
			if identity {
				continue // not modelled together
			}
			ca := landCondAbility{mask: mask, colorless: colorless,
				painful: life > 0 || dmg > 0, cond: cond}
			if b := fixedManaBundle(act.Effect); len(b) > 1 && manaAbilities == 1 && life == 0 && dmg == 0 {
				ca.bundle = b
			}
			prof.conds = append(prof.conds, ca)
			if life > 0 || dmg > 0 {
				prof.painDmg = max(prof.painDmg, dmg)
				prof.payLife = max(prof.payLife, life)
			}
			continue
		}
		if life > 0 || dmg > 0 {
			if identity {
				prof.identPainful |= mask
				mask = 0
			}
			prof.painful |= mask
			if colorless && !colored {
				// Ancient Tomb: "{T}: Add {C}{C}. This land deals 2
				// damage to you." The tap gives both mana.
				prof.colorlessPainful = true
				prof.painfulColorlessN = max(prof.painfulColorlessN, colorlessSymbols(act.Effect))
			}
			prof.painDmg = max(prof.painDmg, dmg)
			prof.payLife = max(prof.payLife, life)
			continue
		}
		if identity {
			prof.identFree |= mask
			mask = 0
		}
		prof.free |= mask
		if colorless {
			prof.colorless = true
		}
		if b := fixedManaBundle(act.Effect); len(b) > 1 && !identity {
			bundles = append(bundles, b)
		}
	}
	if prof.colorless {
		prof.colorlessPainful = false
	}
	// Only a land whose sole plain painless ability is the bundle: with a
	// second free ability ({T}: Add {C}) the tapper would have to choose.
	if len(bundles) == 1 && manaAbilities == 1 && !spendRestricted {
		prof.bundle = bundles[0]
	}
	return prof
}

// fixedManaBundle lists the symbols a fixed AddMana adds ({W}{U} → W, U),
// or nil when the effect has a choice, an any-colour count or a symbol it
// cannot name.
func fixedManaBundle(e gameast.Effect) []string {
	am, ok := e.(*gameast.AddMana)
	if !ok || am.AnyColorCount > 0 {
		return nil
	}
	var out []string
	for _, sym := range am.Pool {
		if len(sym.Color) != 1 || sym.Generic != 0 || sym.IsX {
			return nil
		}
		c := strings.ToUpper(sym.Color[0])
		if c != "C" && colorLetterBit(c) == 0 {
			return nil
		}
		out = append(out, c)
	}
	return out
}

func colorlessSymbols(e gameast.Effect) int {
	n := 0
	if am, ok := e.(*gameast.AddMana); ok {
		for _, sym := range am.Pool {
			for _, c := range sym.Color {
				if strings.EqualFold(c, "C") {
					n++
				}
			}
		}
	}
	return max(n, 1)
}

// cachedLandManaProfile caches landManaProfileOf on the card, keyed on the
// AST it was read from (a transform swaps Card.AST).
func cachedLandManaProfile(c *Card) landManaProfile {
	if c == nil {
		return landManaProfile{}
	}
	if c.landProfileAST == c.AST && c.landProfileReady {
		return c.landProfile
	}
	c.landProfile = landManaProfileOf(c)
	c.landProfileAST = c.AST
	c.landProfileReady = true
	return c.landProfile
}

// effectiveLandManaProfile applies the owner's commander identity to the
// identity-limited abilities. With no identity on record (not a
// commander game, or a card created mid-game) they keep every colour.
func effectiveLandManaProfile(c *Card) landManaProfile {
	prof := cachedLandManaProfile(c)
	limit := allColorBits
	if c != nil && c.commanderIdentityKnown {
		limit = c.commanderIdentity
	}
	prof.free |= prof.identFree & limit
	prof.painful |= prof.identPainful & limit
	prof.painful &^= prof.free
	return prof
}

// CommanderColorIdentity is the colour identity (CR 903.4) of a set of
// commander cards: the colours of every mana symbol in their mana costs and
// rules text, plus their colours.
func CommanderColorIdentity(cmdrs []*Card) uint8 {
	var mask uint8
	for _, c := range cmdrs {
		if c == nil {
			continue
		}
		for _, col := range c.Colors {
			mask |= colorLetterBit(col)
		}
		mask |= manaSymbolColors(strings.ToLower(c.ManaCostString))
		mask |= manaSymbolColors(OracleTextLower(c))
	}
	return mask
}

// manaSymbolColors: colours named inside {...} mana symbols ({w}, {u/b},
// {2/r}, {g/p}).
func manaSymbolColors(text string) uint8 {
	var mask uint8
	for {
		i := strings.IndexByte(text, '{')
		if i < 0 {
			return mask
		}
		j := strings.IndexByte(text[i:], '}')
		if j < 0 {
			return mask
		}
		for _, part := range strings.Split(text[i+1:i+j], "/") {
			mask |= colorLetterBit(part)
		}
		text = text[i+j+1:]
	}
}

// stampCommanderIdentity records the owner's commander identity on each of
// the seat's cards, for the identity-limited mana abilities.
func stampCommanderIdentity(cards []*Card, identity uint8) {
	for _, c := range cards {
		if c != nil {
			c.commanderIdentity = identity
			c.commanderIdentityKnown = true
		}
	}
}
