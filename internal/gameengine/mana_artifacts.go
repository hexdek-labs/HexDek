package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// CR §106 — artifact mana sources.
//
// This file handles the fast-mana staples that the previous engine
// silently ignored because fill_mana_pool only iterated creatures and
// lands. Every mana rock in common cEDH use lives here:
//
//   - Pure {T}: Add … — Sol Ring, Mana Crypt, Mana Vault, Grim
//     Monolith, Basalt Monolith, Thran Dynamo, Fellwar Stone, Signets
//     (Dimir/Izzet/Selesnya/etc.), Talismans, Arcane Signet, Moxes,
//     Chromatic Lantern, Commander's Sphere.
//
//   - {T}, Sacrifice: Add … — Lotus Petal, Jeweled Lotus, Treasure
//     tokens, Gold tokens.
//
//   - {T}, Discard your hand, Sacrifice: Add {3} — Lion's Eye Diamond.
//
// Token artifacts (Treasure / Powerstone / Gold / Food / Blood / Map /
// Clue / Junk) also flow through this path — they live on the
// battlefield as Permanents with minimal AST and we recognize them by
// name/type_line.

// IsArtifactOnly returns true if this permanent is a pure artifact
// (NOT an artifact creature — those route through the creature branch
// for summoning-sickness-respecting tap-mana; NOT an artifact land —
// those route through the land branch).
func IsArtifactOnly(p *Permanent) bool {
	if p == nil || p.Card == nil {
		return false
	}
	tl := p.Card.TypeLine
	// Token permanents may have TypeLine like "Token Artifact —
	// Treasure" — those count as artifacts for mana purposes.
	isArt := containsLower(tl, "artifact")
	// Tokens often have empty TypeLine — also check Card.Types.
	if !isArt {
		for _, t := range p.Card.Types {
			if t == "artifact" {
				isArt = true
				break
			}
		}
	}
	if !isArt {
		return false
	}
	if containsLower(tl, "creature") || containsLower(tl, "land") {
		return false
	}
	// Also exclude artifact creatures via Card.Types.
	for _, t := range p.Card.Types {
		lt := t
		if lt == "creature" || lt == "land" {
			return false
		}
	}
	return true
}

// ArtifactHasDestructiveCost returns true for artifacts whose tap-for-
// mana ability has a side effect harmful to the controller (Lion's Eye
// Diamond discards the hand). Auto-pay paths skip these.
func ArtifactHasDestructiveCost(p *Permanent) bool {
	if p == nil || p.Card == nil {
		return false
	}
	if p.Card.DisplayName() == "Lion's Eye Diamond" {
		return true
	}
	// A mana ability that sacrifices a creature (Phyrexian Altar, Ashnod's
	// Altar): tapping "all mana sources" would sacrifice creatures for mana
	// nobody asked for (it sacrificed the Zombie Gravecrawler needs to be
	// recast). The sacrifice-loop path activates it on purpose
	// (death_payoff.go); Treasure and Lotus Petal sacrifice themselves.
	if p.Card.AST != nil {
		for idx := range p.Card.AST.Abilities {
			if SacrificeCreatureManaAbility(p, idx) {
				return true
			}
		}
	}
	return false
}

// ArtifactManaPotential returns the expected pip count produced by
// tapping this artifact. Used by availability checks.
func ArtifactManaPotential(p *Permanent) int {
	if p == nil || p.Card == nil {
		return 0
	}
	if amount := knownArtifactManaPotential(p.Card); amount != 0 {
		return amount
	}
	// The general estimate also covers artifacts evaluated by other paths.
	return 1
}

// knownArtifactManaPotential covers the rocks implemented by ApplyArtifactMana.
// A Signet's value is net of its one-mana activation cost.
func knownArtifactManaPotential(card *Card) int {
	name := card.DisplayName()
	tl := card.TypeLine
	switch {
	case containsLower(tl, "treasure"), name == "Treasure Token":
		return 1
	case containsLower(tl, "powerstone"), name == "Powerstone Token":
		return 1
	case name == "Gold Token":
		return 1
	case name == "Sol Ring":
		return 2
	case name == "Mana Crypt":
		return 2
	case name == "Mana Vault", name == "Grim Monolith":
		return 3
	case name == "Basalt Monolith":
		return 3
	case name == "Thran Dynamo":
		return 3
	case name == "Lotus Petal":
		return 1
	case name == "Jeweled Lotus":
		return 3
	case name == "Lion's Eye Diamond":
		return 3
	case name == "Fellwar Stone", name == "Arcane Signet", name == "Chromatic Lantern", name == "Commander's Sphere",
		isSignet(name), isTalisman(name), isMox(name), name == "Mox Amber", name == "Chrome Mox":
		return 1
	}
	return 0
}

// ApplyArtifactMana taps the artifact for mana, crediting the seat's
// pool and handling any sacrifice-as-cost. Returns (pips added, true)
// on success, (0, false) if this artifact can't be tapped here.
//
// Side effects:
//   - Tokens with "sacrifice" in their ability are removed from the
//     battlefield.
//   - Lion's Eye Diamond discards the controller's hand as a cost.
//   - Mana Vault / Grim Monolith / Basalt Monolith flag themselves as
//     "stuck-tapped" so untap_step can choose to leave them tapped.
func ApplyArtifactMana(gs *GameState, seat *Seat, p *Permanent) (int, bool) {
	wasTapped := p != nil && p.Tapped
	// Ride-along legality validator (r62 follow-up #1): this is an
	// inline CR §605 mana-ability resolution that never touches
	// ActivateAbility — bracket it with an observation declaring the
	// mana_ability discriminator so the now-unexempted §605 check can
	// verify the claim behaviorally (the window crediting records the
	// mana actually produced). ok=false means nothing was tapped or
	// resolved — abandon the window without running checks. Nil-receiver
	// no-ops when the validator is off.
	var legalityObs *LegalityObservation
	if gs != nil && seat != nil {
		legalityObs = gs.Legality.BeginActivation(gs, seat.Idx, p, -1, nil)
	}
	pips, ok := applyArtifactManaImpl(gs, seat, p)
	if gs != nil && legalityObs != nil {
		if ok {
			legalityObs.SetNoStackReason("mana_ability")
			gs.Legality.FinishActivation(gs, legalityObs, nil)
		} else {
			gs.Legality.AbandonObservation(legalityObs)
		}
	}
	if ok && gs != nil {
		FireCardTrigger(gs, "artifact_tapped_for_mana", map[string]interface{}{
			"perm":            p,
			"card":            p.Card,
			"controller_seat": seat.Idx,
			"pips":            pips,
			"artifact_name":   p.Card.DisplayName(),
		})
		// Dispatch tap_event for cards like Magda, Brazen Outlaw.
		// Only fire when the artifact actually transitioned to tapped.
		if !wasTapped && p.Tapped {
			FireCardTrigger(gs, "tap_event", map[string]interface{}{
				"seat": seat.Idx,
				"perm": p,
			})
			FireTapEventASTTriggers(gs, p)
		}
	}
	if !ok && gs != nil {
		// Not one of the rocks named above: use the artifact's own
		// "{T}: Add ..." ability from its card text (Everflowing Chalice's
		// "add {C} for each charge counter", Mind Stone, Coldsteel Heart).
		// ActivateAbility pays the tap and fires the tap triggers itself.
		if n, tapped := tapArtifactOwnManaAbility(gs, seat, p); tapped {
			FireCardTrigger(gs, "artifact_tapped_for_mana", map[string]interface{}{
				"perm":            p,
				"card":            p.Card,
				"controller_seat": seat.Idx,
				"pips":            n,
				"artifact_name":   p.Card.DisplayName(),
			})
			return n, true
		}
	}
	return pips, ok
}

// tapArtifactOwnManaAbility activates p's free-tap mana ability from its
// AST and reports how much mana it added.
func tapArtifactOwnManaAbility(gs *GameState, seat *Seat, p *Permanent) (int, bool) {
	if seat == nil || p == nil || p.Card == nil || p.Tapped || p.PhasedOut || p.Controller != seat.Idx ||
		ArtifactHasDestructiveCost(p) || (p.Flags != nil && p.Flags["face_down"] != 0) {
		return 0, false
	}
	idx := FreeTapManaAbilityIndex(p)
	if idx < 0 {
		return 0, false
	}
	if supp := StaxCheck(gs, seat.Idx, p, idx); supp.Suppressed {
		return 0, false
	}
	before := EnsureTypedPool(seat).Total()
	if err := ActivateAbility(gs, seat.Idx, p, idx, nil); err != nil {
		return 0, false
	}
	added := EnsureTypedPool(seat).Total() - before
	return added, p.Tapped && added > 0
}

func applyArtifactManaImpl(gs *GameState, seat *Seat, p *Permanent) (int, bool) {
	if gs == nil || seat == nil || p == nil || p.Card == nil || p.Tapped {
		return 0, false
	}
	name := p.Card.DisplayName()
	tl := p.Card.TypeLine

	// Treasure token — {T}, Sacrifice: add one mana of any color.
	if containsLower(tl, "treasure") || name == "Treasure Token" {
		p.Tapped = true
		AddMana(gs, seat, "any", 1, name)
		SacrificePermanent(gs, p, "treasure_tap")
		return 1, true
	}
	// Powerstone token — {T}: Add {C}; spend only on noncreature.
	if containsLower(tl, "powerstone") || name == "Powerstone Token" {
		p.Tapped = true
		AddRestrictedMana(gs, seat, 1, "C",
			"noncreature_or_artifact_activation", name)
		return 1, true
	}
	// Gold token — Sacrifice (no tap): add one mana of any color.
	if name == "Gold Token" {
		AddMana(gs, seat, "any", 1, name)
		SacrificePermanent(gs, p, "gold_sac")
		return 1, true
	}
	// Sol Ring: {T}: Add {C}{C}.
	if name == "Sol Ring" {
		p.Tapped = true
		AddMana(gs, seat, "C", 2, name)
		return 2, true
	}
	// Mana Crypt: {T}: Add {C}{C}.
	if name == "Mana Crypt" {
		p.Tapped = true
		AddMana(gs, seat, "C", 2, name)
		return 2, true
	}
	// Mana Vault: {T}: Add {C}{C}{C}; doesn't untap unless you pay {4}.
	if name == "Mana Vault" || name == "Grim Monolith" {
		p.Tapped = true
		// Mana Vault adds 3 colorless; Grim Monolith also 3.
		AddMana(gs, seat, "C", 3, name)
		if p.Flags == nil {
			p.Flags = map[string]int{}
		}
		p.Flags["mana_vault_stuck"] = 1
		p.Flags["skip_untap"] = 1
		p.DoesNotUntap = true
		return 3, true
	}
	// Basalt Monolith: {T}: Add {C}{C}{C}; {3}: Untap.
	if name == "Basalt Monolith" {
		p.Tapped = true
		AddMana(gs, seat, "C", 3, name)
		return 3, true
	}
	// Thran Dynamo: {T}: Add {C}{C}{C}.
	if name == "Thran Dynamo" {
		p.Tapped = true
		AddMana(gs, seat, "C", 3, name)
		return 3, true
	}
	// Lotus Petal: {T}, Sacrifice: Add one mana of any color.
	if name == "Lotus Petal" {
		p.Tapped = true
		AddMana(gs, seat, "any", 1, name)
		SacrificePermanent(gs, p, "lotus_petal_tap")
		return 1, true
	}
	// Jeweled Lotus: {T}, Sacrifice: Add three mana of any one color
	// (commander-restricted; MVP: any).
	if name == "Jeweled Lotus" {
		p.Tapped = true
		AddMana(gs, seat, "any", 3, name)
		SacrificePermanent(gs, p, "jeweled_lotus_tap")
		return 3, true
	}
	// Lion's Eye Diamond: {T}, Discard your hand, Sacrifice: Add 3 of
	// one color. CAUTION: this discards the hand — only do it when
	// explicitly asked.
	if name == "Lion's Eye Diamond" {
		p.Tapped = true
		// Discard hand as cost.
		hand := append([]*Card(nil), seat.Hand...)
		seat.Hand = seat.Hand[:0]
		for _, c := range hand {
			DiscardCard(gs, c, seat.Idx)
		}
		AddMana(gs, seat, "any", 3, name)
		SacrificePermanent(gs, p, "lions_eye_diamond_tap")
		return 3, true
	}
	// Fellwar Stone: {T}: Add one mana of any color among lands your
	// opponents control. MVP: add 1 any.
	if name == "Fellwar Stone" {
		// Tape r16 g1505: only a colour an opponent's land could produce.
		scope, _ := couldProduceScopeOf(p.Card)
		if p.Card.AST == nil {
			scope = couldProduceScope{opponents: true}
		}
		mask, c := couldProduceMana(gs, seat.Idx, scope, p)
		color := couldProduceColor(seat, mask, c)
		if color == "" {
			return 0, false
		}
		p.Tapped = true
		AddMana(gs, seat, color, 1, name)
		return 1, true
	}
	// Arcane Signet: {T}: Add one mana of any color in your
	// commander's identity (#1280: limited to that identity).
	if name == "Arcane Signet" {
		color := identityManaColor(seat, p.Card)
		if color == "" {
			return 0, false
		}
		p.Tapped = true
		AddMana(gs, seat, color, 1, name)
		return 1, true
	}
	// Chromatic Lantern: {T}: Add one mana of any color.
	if name == "Chromatic Lantern" {
		p.Tapped = true
		AddMana(gs, seat, "any", 1, name)
		return 1, true
	}
	// Commander's Sphere: {T}: Add one mana of any color in your
	// commander's identity (#1280: limited to that identity).
	if name == "Commander's Sphere" {
		color := identityManaColor(seat, p.Card)
		if color == "" {
			return 0, false
		}
		p.Tapped = true
		AddMana(gs, seat, color, 1, name)
		return 1, true
	}
	// Signets — "{1}, {T}: Add {X}{Y}". The activated ability costs {1}
	// generic mana PLUS the tap; net output is +1 mana (pay 1, get 2).
	// If the seat can't pay {1}, the signet can't be activated.
	if isSignet(name) {
		if seat.ManaPool < 1 {
			return 0, false // can't pay the {1} activation cost
		}
		// Pay the {1} with the colour that costs the seat least (tape
		// r18 g1706: Simic Signet ate Gimbal's only {R}).
		pool := EnsureTypedPool(seat)
		before := poolBuckets(pool)
		if debitAbilityGenericPip(seat, pool, signetColors(p.Card)) == "" {
			seat.ManaPool -= 1
			SyncManaAfterSpend(seat)
		} else {
			seat.ManaPool = pool.Total()
		}
		paid := signetPaidBucket(before, poolBuckets(EnsureTypedPool(seat)))
		p.Tapped = true
		// Tape r13: "{1}, {T}: Add {U}{R}" added two mana of ANY colour.
		// Add the two printed colours.
		if colors := signetColors(p.Card); len(colors) == 2 {
			for _, c := range colors {
				AddMana(gs, seat, c, 1, name)
			}
			// Tape r19: a Signet floated in upkeep and never spent stayed
			// tapped, with the land that paid its {1}, all turn. Record
			// the tap like a filter land's (mana_speculative_float.go) so
			// the release refunds the {1} and untaps both.
			recordFilterTap(p, paid, colors)
			return 2, true
		}
		AddMana(gs, seat, "any", 2, name)
		return 2, true
	}
	// Mox Amber — CONDITIONAL fast mana (CR §605.1a "could add mana"): it
	// produces one mana only among the colors of legendary creatures and
	// planeswalkers you control. With none, it can add NOTHING — it must not
	// fabricate a generic mana (firespot §605.1a: a conditional Mox producing
	// mana from nothing). Returning (0,false) leaves it untapped and abandons
	// the §605 mana-ability window so no phantom production is recorded.
	if name == "Mox Amber" {
		color := moxAmberAvailableColor(gs, seat.Idx)
		if color == "" {
			return 0, false
		}
		p.Tapped = true
		AddMana(gs, seat, color, 1, name)
		return 1, true
	}
	// Chrome Mox — CONDITIONAL on an imprinted card (Imprint). With no
	// imprinted card it produces NO mana (same anti-phantom rule as Mox Amber).
	if name == "Chrome Mox" {
		color := chromeMoxImprintedColor(p)
		if color == "" {
			return 0, false
		}
		p.Tapped = true
		AddMana(gs, seat, color, 1, name)
		return 1, true
	}
	// Mox Opal — "Metalcraft — {T}: Add one mana of any color. Activate
	// only if you control three or more artifacts." It tapped for mana as
	// the only artifact (tape r3 g202 #23, #1399).
	if name == "Mox Opal" && !MetalcraftActive(gs, seat.Idx) {
		return 0, false
	}
	if isTalisman(name) {
		if colors := talismanColors(p.Card); len(colors) == 2 {
			p.Tapped = true
			tapTalisman(gs, seat, p, colors)
			return 1, true
		}
	}
	// Mox Pearl / Sapphire / Jet / Ruby / Emerald: "{T}: Add {W}." added one
	// mana of ANY colour. A Mox whose tap ability makes one fixed colour
	// adds that colour; the any-colour Moxen (Mox Diamond, Mox Opal, Mox
	// Tantalite) keep the wildcard below.
	if isMox(name) {
		if c := moxFixedColor(p.Card); c != "" {
			p.Tapped = true
			AddMana(gs, seat, c, 1, name)
			return 1, true
		}
	}
	if isTalisman(name) || isMox(name) {
		p.Tapped = true
		AddMana(gs, seat, "any", 1, name)
		return 1, true
	}
	return 0, false
}

// moxAmberAvailableColor returns one mana color found among the legendary
// creatures and planeswalkers `seat` controls (W/U/B/R/G order for
// determinism), or "" when the controller has no such permanent — in which
// case Mox Amber produces no mana (CR §605.1a). Mirrors the Mox Amber per_card
// handler's color search so the two paths agree.
func moxAmberAvailableColor(gs *GameState, seatIdx int) string {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return ""
	}
	avail := map[string]bool{}
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p == nil || p.Card == nil || !p.IsLegendary() {
			continue
		}
		if !p.IsCreature() && !p.IsPlaneswalker() {
			continue
		}
		for _, c := range p.Card.Colors {
			avail[upperColor(c)] = true
		}
		for _, t := range p.Card.Types {
			if len(t) > 4 && t[:4] == "pip:" {
				avail[upperColor(t[4:])] = true
			}
		}
	}
	for _, c := range []string{"W", "U", "B", "R", "G"} {
		if avail[c] {
			return c
		}
	}
	return ""
}

// chromeMoxImprintedColor returns one color of Chrome Mox's imprinted card
// (stored as Flags["imprint_color_X"] by the imprint ETB handler), or "" when
// nothing is imprinted — in which case Chrome Mox produces no mana.
func chromeMoxImprintedColor(p *Permanent) string {
	if p == nil || p.Flags == nil || p.Flags["imprinted"] == 0 {
		return ""
	}
	for _, c := range []string{"W", "U", "B", "R", "G"} {
		if p.Flags["imprint_color_"+c] > 0 {
			return c
		}
	}
	return ""
}

// upperColor uppercases a single-letter color code without importing strings
// (this file deliberately avoids that dependency).
func upperColor(c string) string {
	if len(c) == 1 && c[0] >= 'a' && c[0] <= 'z' {
		return string(c[0] - 32)
	}
	return c
}

// signetPaidBucket names the pool bucket a Signet's {1} came out of
// ("" when it can't tell), in recordFilterTap's codes.
func signetPaidBucket(before, after [7]int) string {
	names := [7]string{"W", "U", "B", "R", "G", "C", "any"}
	paid := ""
	for i := range before {
		switch d := before[i] - after[i]; {
		case d == 1 && paid == "":
			paid = names[i]
		case d != 0:
			return ""
		}
	}
	return paid
}

// isSignet recognizes the ten Ravnica-guild signets (Azorius, Dimir,
// Rakdos, Gruul, Selesnya, Orzhov, Izzet, Golgari, Boros, Simic).
// r148 — these three lookup tables used to be built INSIDE their
// predicates, so every call allocated a fresh map or slice. An allocation
// profile of a healthy production run put isSignet alone at 1.42GB, 4.4%
// of all allocation in the process, for a ten-entry constant. They are
// package-level now; the predicates are pure lookups.
//
// (signetNames was already a map; talismanNames and moxNames were slices
// scanned linearly. As maps they also dedupe — moxNames listed "Mox Ruby"
// twice, which was harmless in a linear scan and is harmless here.)
var (
	signetNames = map[string]bool{
		"Azorius Signet":  true,
		"Dimir Signet":    true,
		"Rakdos Signet":   true,
		"Gruul Signet":    true,
		"Selesnya Signet": true,
		"Orzhov Signet":   true,
		"Izzet Signet":    true,
		"Golgari Signet":  true,
		"Boros Signet":    true,
		"Simic Signet":    true,
	}
	talismanNames = map[string]bool{
		"Talisman of Progress": true, "Talisman of Dominance": true,
		"Talisman of Indulgence": true, "Talisman of Impulse": true,
		"Talisman of Unity": true, "Talisman of Hierarchy": true,
		"Talisman of Creativity": true, "Talisman of Resilience": true,
		"Talisman of Conviction": true, "Talisman of Curiosity": true,
	}
	moxNames = map[string]bool{
		"Mox Pearl": true, "Mox Sapphire": true, "Mox Jet": true,
		"Mox Ruby": true, "Mox Emerald": true, "Mox Diamond": true,
		"Mox Opal": true, "Mox Amber": true, "Mox Tantalite": true,
		"Chrome Mox": true, "Mox Pyrite": true, "Moxite": true,
	}
)

func isSignet(name string) bool { return signetNames[name] }

func isTalisman(name string) bool { return talismanNames[name] }

func isMox(name string) bool { return moxNames[name] }

// SacrificePermanent removes p from the battlefield via the proper §701.21a
// sacrifice path: runs §614 replacement effects (Rest in Peace redirect,
// etc.), fires dies/LTB triggers, handles commander zone redirect, and
// emits a sacrifice event. Tokens cease to exist (§704.5d); non-token
// cards go to their owner's graveyard (or replacement destination).
// Sacrifice ignores indestructible per CR §701.21a.
func SacrificePermanent(gs *GameState, p *Permanent, reason string) {
	sacrificePermanentImpl(gs, p, nil, reason)
}

// ChooseForcedSacrifice picks which permanent `seat` sacrifices to a forced
// effect/edict (CR §701.21a — "each player sacrifices …" is NOT targeted; the
// AFFECTED player chooses one of their OWN permanents). Routes the choice
// through the seat's own SacrificeChooser hat so each player makes their own
// decision; falls back to the lowest-power candidate when the seat has no
// such hat or it declines (preserving the historical deterministic policy for
// GreedyHat-driven games). Returns nil when there are no candidates — a player
// with no eligible permanent sacrifices nothing (property c).
func ChooseForcedSacrifice(gs *GameState, seat int, candidates []*Permanent, reason string) *Permanent {
	if len(candidates) == 0 {
		return nil
	}
	if seat >= 0 && seat < len(gs.Seats) && gs.Seats[seat] != nil && gs.Seats[seat].Hat != nil {
		if chooser, ok := gs.Seats[seat].Hat.(SacrificeChooser); ok {
			if pick := chooser.ChooseSacrifice(gs, seat, nil, reason, candidates); pick != nil {
				for _, c := range candidates {
					if c == pick {
						return pick
					}
				}
			}
		}
	}
	best := candidates[0]
	for _, c := range candidates[1:] {
		if c != nil && (best == nil || c.Power() < best.Power()) {
			best = c
		}
	}
	return best
}

// --- Local string helpers (no external dep needed) ------------------------

func containsLower(haystack, needle string) bool {
	if len(needle) == 0 {
		return true
	}
	if len(haystack) < len(needle) {
		return false
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		match := true
		for j := 0; j < len(needle); j++ {
			if haystack[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// talismanColors reads a Talisman's two colours from its parsed
// "{T}: Add {W} or {B}." ability; nil unless the card also carries the
// "This artifact deals 1 damage to you" rider (painland_tail).
func talismanColors(c *Card) []string {
	if c == nil || c.AST == nil {
		return nil
	}
	var colors []string
	pain := false
	for _, ab := range c.AST.Abilities {
		switch v := ab.(type) {
		case *gameast.Static:
			if v.Modification != nil && v.Modification.ModKind == "painland_tail" {
				pain = true
			}
		case *gameast.Activated:
			ch, ok := v.Effect.(*gameast.Choice)
			if !ok || len(ch.Options) != 2 {
				continue
			}
			for _, opt := range ch.Options {
				am, ok := opt.(*gameast.AddMana)
				if !ok || len(am.Pool) != 1 || len(am.Pool[0].Color) != 1 {
					return nil
				}
				colors = append(colors, strings.ToUpper(am.Pool[0].Color[0]))
			}
		}
	}
	if !pain || len(colors) != 2 {
		return nil
	}
	return colors
}

// tapTalisman (tape r13, g1202/g1206): "{T}: Add {C}. {T}: Add {W} or {B}.
// This artifact deals 1 damage to you." Talismans used to add one mana of
// ANY colour and never dealt their damage. Now a Talisman adds the colour
// the hand still needs, and deals 1 damage for it; when neither colour is
// needed it uses its painless {C}. Like a pain land, the damage of a
// speculative tap waits until the mana is actually spent (#1280).
func tapTalisman(gs *GameState, seat *Seat, p *Permanent, colors []string) {
	name := p.Card.DisplayName()
	want := seatManaWant(seat)
	floating := filterFloating(EnsureTypedPool(seat))
	pick, best := "", 0
	for _, c := range colors {
		slot := filterSlot[c]
		if need := want[slot] - floating[slot]; need > best {
			pick, best = c, need
		}
	}
	if pick == "" {
		AddMana(gs, seat, "C", 1, name)
		return
	}
	AddMana(gs, seat, pick, 1, name)
	if gs.speculativeTapDepth > 0 {
		if p.Flags == nil {
			p.Flags = map[string]int{}
		}
		p.Flags[flagPendingTapDamage] = 1
		return
	}
	applyLandTapPain(gs, seat, p, 1, 0)
}

// signetColors reads a Signet's two colours from its parsed
// "{1}, {T}: Add {U}{R}" ability.
func signetColors(c *Card) []string {
	if c == nil || c.AST == nil {
		return nil
	}
	for _, ab := range c.AST.Abilities {
		if act, ok := ab.(*gameast.Activated); ok && act.Cost.Tap {
			if b := fixedManaBundle(act.Effect); len(b) == 2 && b[0] != "C" && b[1] != "C" {
				return b
			}
		}
	}
	return nil
}

// moxFixedColor reads the single colour of a Mox's parsed "{T}: Add {W}."
// ability; "" when the Mox makes any colour (or its ability didn't parse).
func moxFixedColor(c *Card) string {
	if c == nil || c.AST == nil {
		return ""
	}
	for _, ab := range c.AST.Abilities {
		if act, ok := ab.(*gameast.Activated); ok && act.Cost.Tap {
			if b := fixedManaBundle(act.Effect); len(b) == 1 && b[0] != "C" {
				return b[0]
			}
		}
	}
	return ""
}
