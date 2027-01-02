package gameengine

// Phase 4 — combat phase.
//
// This file implements the §506–§511 combat phase on top of the Phase 3
// GameState. It mirrors the Python reference at scripts/playloop.py —
// specifically combat_phase / declare_attackers / declare_blockers /
// _deal_combat_damage_step / _fire_combat_damage_triggers.
//
// Scope:
//
//   - CombatPhase(gs)                  — full 5-step combat phase, CR §506
//   - DeclareAttackers(gs, seat)       — picks + taps attackers, fires attack triggers
//   - DeclareBlockers(gs, atks, seat)  — greedy chump / lethal-trade block plan
//   - DealCombatDamageStep(...)        — CR §510 damage (FS step + regular step)
//   - EndOfCombatStep(gs)              — clears combat flags + damage wear-off
//
// Per the Phase 4 contract this file also adds a small keyword helper
// (Permanent.HasKeyword) used by combat and, later, by Phase 6 SBAs.
// state.go is read-only for this phase.
//
// Implementation notes:
//   - Combat-state flags ("attacking", "declared_attacker_this_combat",
//     "blocking") live in Permanent.Flags so they survive across the
//     (otherwise stateless) combat function boundary. EndOfCombatStep
//     clears them (CR §506.4).
//   - Keywords come from two places: the AST (a permanent's card carries
//     Keyword abilities parsed from oracle text) and the Flags map for
//     runtime-only grants. HasKeyword scans both.
//   - "Attacks" triggers and "deals combat damage" triggers fire inline
//     via ResolveEffect so Phase 5 (stack) can layer priority later
//     without re-plumbing.

import (
	"sort"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine/counters"
)

// -----------------------------------------------------------------------------
// Permanent keyword + combat-flag helpers
// -----------------------------------------------------------------------------

// HasKeyword returns true if this permanent has the named keyword — either
// statically via a Keyword ability on its CardAST, via a granted ability
// recorded in GrantedAbilities, or via a runtime flag on Permanent.Flags
// ("kw:<name>" = 1). Name comparison is lowercase, whitespace-normalized.
//
// This helper is shared with Phase 6 (SBAs read "indestructible" /
// "hexproof"). If both phases added it concurrently, the merge is a no-op
// because the shape matches.
func (p *Permanent) HasKeyword(name string) bool {
	if p == nil {
		return false
	}
	// r158 — normalizeKeyword is ToLower(TrimSpace(.)) with a fast path
	// that allocates nothing and stops at the first offending byte when
	// the string is already trimmed lowercase ASCII, which it nearly
	// always is (callers pass literals).
	want, alt := keywordSpellings(normalizeKeyword(name))
	// 1) AST-declared keywords.
	//
	// r158 — the names are normalized once per AST rather than on every
	// call; see astKeywordNames. This also drops the per-call type
	// assertion over every ability on the card.
	for _, kw := range astKeywordNames(p.Card) {
		if kw == want {
			return true
		}
	}
	// 2) Granted abilities (until-EOT grants, equipment, level-up bands, etc.).
	for _, g := range p.GrantedAbilities {
		gl := normalizeKeyword(g)
		// Level-up band abilities are stored under a "level_bracket:" prefix
		// (CR §711.2) so they strip cleanly on a band change; recognize them.
		gl = strings.TrimPrefix(gl, "level_bracket:")
		if gl == want || (alt != "" && gl == alt) {
			return true
		}
	}
	// 3) Runtime flag — how tests and tokens declare keywords without an AST.
	if p.Flags != nil {
		if _, ok := p.Flags["kw:"+want]; ok {
			return true
		}
		if alt != "" {
			if _, ok := p.Flags["kw:"+alt]; ok {
				return true
			}
		}
	}
	// 4) Keyword counters — CR §122.1b: a keyword counter grants that
	// keyword to the permanent it's on. Flying counter = has flying, etc.
	// Two surfaces are checked: the legacy Permanent.Counters map (still
	// the dominant path until the Counter DB migration completes) and the
	// InstanceID-aware CounterStacks introduced by the Counter DB Phase 2
	// keyword-grant wiring. HasKeywordCounter additionally enforces that
	// the named counter type is registered as KeywordGrant — so a "+1/+1"
	// stack here will never satisfy a HasKeyword("+1/+1") lookup.
	if p.Counters != nil {
		if p.Counters[want] > 0 || (alt != "" && p.Counters[alt] > 0) {
			return true
		}
		// §122.1b divergent grant: a keyword counter whose TYPE NAME
		// differs from the keyword it confers — a phyresis counter grants
		// infect (§702.90). The direct name check above only matches
		// counters stored under the keyword's own name; resolve each
		// present counter type through the registry and match its granted
		// keyword. The legacy Counters map is the store the generic AST
		// "put a <kind> counter" path (AddCounter) writes to, so this is
		// the surface that actually carries a phyresis counter at runtime.
		for kind, n := range p.Counters {
			if n > 0 && kind != want && counters.GrantsKeyword(kind, want) {
				return true
			}
		}
	}
	if p.HasKeywordCounter(want) {
		return true
	}
	return false
}

// keywordActive is the layer-aware keyword query for combat: a permanent
// has the keyword if its raw sources declare it (p.HasKeyword — AST,
// GrantedAbilities, Flags["kw:"], keyword counters) OR a §613 layer-6
// continuous effect grants it (gs.HasKeywordOf — anthem-style "creatures
// you control have flying", per-card grants, etc.). This UNION is the
// r63 keyword-grant consumer fix: combat read only p.HasKeyword before,
// so every layer-6 keyword grant was inert in combat (the hex-dev-5
// blocker). The union is strictly additive — it can only ADD a keyword a
// grant confers, never remove one — so existing evasion behavior is
// preserved. gs == nil (legacy/test paths) falls back to p.HasKeyword.
func keywordActive(gs *GameState, p *Permanent, kw string) bool {
	if p == nil {
		return false
	}
	// r66 — this was a UNION (p.HasKeyword || gs.HasKeywordOf) because
	// neither query was a superset of the other, so combat had to ask
	// both. r65 + r66 folded every positive runtime surface into the
	// layer base, and the layer query now sees everything the raw one
	// does.
	//
	// That makes the raw arm not merely redundant but WRONG: the only
	// case where it can still contribute is one where the layer query
	// said NO — i.e. a layer-6 "loses all abilities" effect (Humility,
	// Lignify, Darksteel Mutation) has removed the keyword. Keeping the
	// union meant a Humbled 2/2 still had flying in combat, because
	// the Flags["kw:flying"] stamp underneath it answered true forever.
	// Verified by probe before this change.
	//
	// gs == nil (legacy / unit-test paths that build a Permanent with
	// no GameState) still falls back to the raw query: there are no
	// layers to consult, so it is the only answer available.
	if gs == nil {
		return p.HasKeyword(kw)
	}
	return gs.HasKeywordOf(p, kw)
}

// permFlag gets/sets a single-bit combat flag on a Permanent. We route
// through Flags rather than extending the struct (state.go is read-only
// for Phase 4).
func permFlag(p *Permanent, key string) bool {
	if p == nil || p.Flags == nil {
		return false
	}
	return p.Flags[key] != 0
}

func setPermFlag(p *Permanent, key string, v bool) {
	if p == nil {
		return
	}
	if p.Flags == nil {
		p.Flags = map[string]int{}
	}
	if v {
		p.Flags[key] = 1
	} else {
		delete(p.Flags, key)
	}
}

// blockCommitCountOf reports how many attackers a blocker is already
// committed to this combat (CR §509.1a) — the numeric companion to
// IsBlocking. Zero when nil / not yet blocking.
func blockCommitCountOf(p *Permanent) int {
	if p == nil || p.Flags == nil {
		return 0
	}
	return p.Flags[flagBlockCommitCount]
}

// commitBlock marks a creature as blocking and bumps its per-combat
// attacker-commit count by one (used when the engine actually applies a
// sanitized block assignment).
func commitBlock(p *Permanent) {
	if p == nil {
		return
	}
	setPermFlag(p, flagBlocking, true)
	if p.Flags == nil {
		p.Flags = map[string]int{}
	}
	p.Flags[flagBlockCommitCount]++
}

// flagCombatPhasesThisTurn (gs.Flags) counts the combat phases begun this
// turn; ResetTurnTallies clears it.
const flagCombatPhasesThisTurn = "combat_phases_this_turn"

// Canonical combat-state flag keys.
const (
	flagAttacking          = "attacking"
	flagDeclaredAttacker   = "declared_attacker_this_combat"
	flagBlocking           = "blocking"
	flagAttackedThisCombat = "attacked_this_combat"
	// flagBlockCommitCount counts how many attackers a blocker has been
	// committed to THIS combat (CR §509.1a). flagBlocking is the boolean
	// "is it blocking at all"; this is the numeric companion that lets the
	// engine enforce the per-blocker block cap for "can block an
	// additional N creatures" / "any number". Cleared at end of combat.
	flagBlockCommitCount = "block_commit_count"
	// flagDefenderSeat stores (seat + 1) of the defending player that
	// this attacker is attacking. +1 offset so flag absence (zero) is
	// distinguishable from "seat 0". CR §506.1 — each attacker chooses
	// a defending player or planeswalker it attacks. Multiplayer
	// extension: each attacker may choose a different defender.
	flagDefenderSeat = "defender_seat_p1"
	// flagEnteredAttacking tags a permanent that was placed onto the
	// battlefield IN AN ATTACKING STATE by an effect (CR §508.1g — an
	// effect that "puts a creature onto the battlefield attacking"
	// bypasses the §508.1a-§508.1f declare-attackers restrictions,
	// including defender, summoning sickness, and tapped status). The
	// creature is attacking but was not declared via §508. The
	// CombatLegality invariant honors this tag and skips its
	// defender / summoning-sickness checks for the duration of the
	// combat phase. Set by per_card handlers that mint or pull a
	// creature onto the battlefield attacking: Raph & Mikey
	// (library-dig), Brimaz, Sauron, Najeela, Kaalia, Caesar, Altair,
	// Pakal, Satya, Strefan, Winota, Geist of Saint Traft, etc.
	// Cleared by EndOfCombatStep alongside flagAttacking.
	flagEnteredAttacking = "entered_battlefield_attacking"
)

// AttackerDefender returns the seat the attacker is currently attacking.
// Returns (-1, false) if the attacker hasn't been assigned a defender.
// CR §506.1 — attacker chooses defender at declare-attackers.
func AttackerDefender(p *Permanent) (int, bool) {
	if p == nil || p.Flags == nil {
		return -1, false
	}
	v, ok := p.Flags[flagDefenderSeat]
	if !ok || v <= 0 {
		return -1, false
	}
	return v - 1, true
}

// SetAttackerDefender is the exported wrapper around setAttackerDefender,
// for per_card handlers creating tokens that enter "tapped and attacking"
// (CR §508.4 token-creation effects).
func SetAttackerDefender(p *Permanent, seatIdx int) {
	setAttackerDefender(p, seatIdx)
}

// MarkEnteredAttacking is the canonical chokepoint for per_card
// handlers that place a creature onto the battlefield in an attacking
// state via a CR §508.1g effect. Sets both flagAttacking and
// flagEnteredAttacking so the CombatLegality invariant correctly
// skips its §508.1a-§508.1f restriction checks (defender,
// summoning sickness, tapped) for the duration of the combat phase.
//
// The §508.1g carve-out: per the comprehensive rules, an effect that
// puts a creature onto the battlefield attacking does NOT route
// through §508 declare-attackers, so the creature is exempt from
// defender / summoning-sickness checks. The invariant honors this
// via flagEnteredAttacking; the per_card handler MUST set the flag
// (preferably via this helper) for the carve-out to apply.
//
// Use sites: Raph & Mikey (library-dig), Brimaz / Sauron / Najeela /
// Kaalia / Caesar / Strefan / Winota / Altair / Pakal / Satya / Geist
// of Saint Traft (minted attacking tokens). Live bug fix: Raph &
// Mikey (PR #950 docs/loki-pathological-r60.md / game 1317 Wall of
// Tanglecord); the other sites mint defender-free tokens but should
// migrate to this helper for forward-correctness (defense-in-depth
// against future per_card enhancements that copy stats from arbitrary
// permanents).
func MarkEnteredAttacking(p *Permanent) {
	if p == nil {
		return
	}
	if p.Flags == nil {
		p.Flags = map[string]int{}
	}
	p.Flags[flagAttacking] = 1
	p.Flags[flagEnteredAttacking] = 1
}

// setAttackerDefender records the defender for an attacker (§506.1).
func setAttackerDefender(p *Permanent, seatIdx int) {
	if p == nil {
		return
	}
	if p.Flags == nil {
		p.Flags = map[string]int{}
	}
	// A new defender replaces any battle / planeswalker it attacked before.
	delete(p.Flags, flagDefenderBattleTS)
	if seatIdx < 0 {
		delete(p.Flags, flagDefenderSeat)
		return
	}
	p.Flags[flagDefenderSeat] = seatIdx + 1
}

// -----------------------------------------------------------------------------
// Public accessors — convenient for tests, mirrored from Python Permanent.
// -----------------------------------------------------------------------------

// IsAttacking reports whether the permanent is currently an attacking
// creature (CR §506.4). Cleared by EndOfCombatStep.
func (p *Permanent) IsAttacking() bool { return permFlag(p, flagAttacking) }

// IsBlocking reports whether the permanent is currently a blocking
// creature (CR §509.1e). Cleared by EndOfCombatStep.
func (p *Permanent) IsBlocking() bool { return permFlag(p, flagBlocking) }

// WasDeclaredAttacker reports whether the permanent was declared as an
// attacker in the current combat (as opposed to entering tapped+attacking
// via a token creation effect — CR §508.1).
func (p *Permanent) WasDeclaredAttacker() bool { return permFlag(p, flagDeclaredAttacker) }

// -----------------------------------------------------------------------------
// CombatPhase — main entry (CR §506).
// -----------------------------------------------------------------------------

// CombatPhase runs a single combat phase end-to-end, mirroring the
// Python combat_phase(game). Callers wanting Aggravated Assault-style
// extra-combat cascades should set gs.Flags["extra_combats_pending"] and
// loop: each call here drains one pending combat if set, else runs the
// standard one. Multiple combat phases within a single turn fire
// "at beginning of combat" triggers each time.
//
// The active player is gs.Active (standard turn structure). The defending
// player is the next seat clockwise (2-player: the opponent; commander
// pods: seat (Active+1) % len(Seats) — MVP choice; multi-opponent combat
// targeting is a Phase 5+ concern).
// gatherEnteredAttackers appends to attackers every creature of seat that
// is attacking but missing from the list (put onto the battlefield
// attacking after the list was built), clearing summoning sickness as the
// declare-attackers scoop does.
func gatherEnteredAttackers(gs *GameState, seat int, attackers []*Permanent) []*Permanent {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return attackers
	}
	in := make(map[*Permanent]bool, len(attackers))
	for _, a := range attackers {
		in[a] = true
	}
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || in[p] || !permFlag(p, flagAttacking) {
			continue
		}
		p.SummoningSick = false
		attackers = append(attackers, p)
		in[p] = true
		gs.LogEvent(Event{
			Kind: "entered_attacking", Seat: seat,
			Source: p.Card.DisplayName(),
			Details: map[string]interface{}{
				"rule":              "508.4",
				"cleared_summoning": true,
			},
		})
	}
	return attackers
}

func CombatPhase(gs *GameState) {
	if gs == nil || len(gs.Seats) == 0 {
		return
	}
	attacker := gs.Active

	// Count combat phases this turn: "if it's the first combat phase of
	// the turn" (first_combat_phase; Tifa, Martial Artist) reads it. It
	// was read but never written, so every combat counted as the first.
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags[flagCombatPhasesThisTurn]++

	// §507 Beginning of combat step.
	gs.Phase, gs.Step = "combat", "begin_of_combat"
	gs.CombatBlocks = nil
	gs.LogEvent(Event{Kind: "phase_step", Seat: attacker, Details: map[string]interface{}{
		"phase": "combat", "step": "begin_of_combat",
	}})
	fireBeginningOfCombatTriggers(gs, attacker)
	FireCardTrigger(gs, "combat_begin", map[string]interface{}{
		"active_seat": attacker,
	})
	StateBasedActions(gs)
	runStepHook(gs)
	PriorityRound(gs)
	if gs.CheckEnd() {
		return
	}

	// §508 Declare attackers. DeclareAttackers now tags each attacker
	// with its chosen defending seat (§506.1) via flagDefenderSeat.
	DrainAllPools(gs, gs.Phase, gs.Step) // CR 106.4
	gs.Step = "declare_attackers"
	attackers := DeclareAttackers(gs, attacker)
	if len(attackers) == 0 {
		// §506.1 — skip to end_of_combat.
		EndOfCombatStep(gs)
		return
	}
	StateBasedActions(gs)
	runStepHook(gs)
	PriorityRound(gs)
	if gs.CheckEnd() {
		return
	}
	// The defending players' instant-speed window (combat_defense.go).
	offerCombatDefense(gs, attacker)
	if gs.CheckEnd() {
		return
	}
	// Creatures put onto the battlefield attacking by the attack triggers
	// that just resolved (mobilize Warriors, Myriad copies) are attacking
	// creatures too; DeclareAttackers gathered its list before
	// those triggers resolved (CR 508.4; tape r6 g502: Avenger of the
	// Fallen).
	attackers = gatherEnteredAttackers(gs, attacker, attackers)

	// §509 Declare blockers. Multiplayer: each defending seat gets its
	// own blocker assignment, merged into a single attacker → blockers
	// map. DeclareBlockers reads per-attacker defender from the flag.
	DrainAllPools(gs, gs.Phase, gs.Step) // CR 106.4
	gs.Step = "declare_blockers"
	blockerMap := DeclareBlockersMulti(gs, attackers)
	gs.CombatBlocks = gs.CombatBlocks[:0]
	for _, a := range attackers {
		for _, b := range blockerMap[a] {
			gs.CombatBlocks = append(gs.CombatBlocks, BlockPair{Attacker: a, Blocker: b})
		}
	}

	// AST-driven block triggers: fire for each blocker that has a
	// "block" event trigger, and for each attacker that "becomes blocked".
	fireBlockTriggers(gs, attackers, blockerMap)

	// P1P2 combat triggers: bushido (§702.45) and flanking (§702.25)
	// fire when blockers are declared.
	CheckCombatKeywordsP1P2(gs, attackers, blockerMap)

	// Combat-file blocker triggers: rampage (§702.23) and afflict (§702.130)
	// fire when blockers are declared.
	CheckCombatKeywordsCombat(gs, attackers, blockerMap)

	// CR §702.49 — Ninjutsu activation window. After blockers are
	// declared but before combat damage, the attacking player may
	// activate ninjutsu: return an unblocked attacker to hand, put
	// a ninja from hand onto the battlefield tapped and attacking.
	// Per CR §702.49a, the ninja enters "tapped and attacking" but
	// was NOT declared as an attacker, so "whenever ~ attacks"
	// triggers do NOT fire.
	attackers = CheckNinjutsuRefactored(gs, attacker, attackers, blockerMap)

	// Sneak activation window — same timing as ninjutsu (declare
	// blockers step, after blockers declared). Sneak IS a cast
	// (increments commander tax, storm, fires cast triggers) but
	// the creature enters tapped and attacking like ninjutsu.
	attackers = CheckSneak(gs, attacker, attackers, blockerMap)

	StateBasedActions(gs)
	runStepHook(gs)
	PriorityRound(gs)
	if gs.CheckEnd() {
		return
	}
	attackers = gatherEnteredAttackers(gs, attacker, attackers)

	// §510 Combat damage step(s). If any attacker or blocker has
	// first/double strike there are two steps.
	hasFS := false
	for _, a := range attackers {
		if keywordActive(gs, a, "first strike") || keywordActive(gs, a, "double strike") {
			hasFS = true
			break
		}
	}
	if !hasFS {
		for _, bs := range blockerMap {
			for _, b := range bs {
				if keywordActive(gs, b, "first strike") || keywordActive(gs, b, "double strike") {
					hasFS = true
					break
				}
			}
			if hasFS {
				break
			}
		}
	}
	if hasFS {
		DrainAllPools(gs, gs.Phase, gs.Step) // CR 106.4
		gs.Step = "first_strike_damage"
		DealCombatDamageStep(gs, attackers, blockerMap, true)
		// CR §510.1c / §704.3: SBAs fire between first-strike and regular
		// combat damage steps so creatures dropped to 0 toughness leave
		// before the second round of damage.
		StateBasedActions(gs)
		// CR §117.3: priority after first-strike damage.
		PriorityRound(gs)
		if gs.CheckEnd() {
			return
		}
	}
	DrainAllPools(gs, gs.Phase, gs.Step) // CR 106.4
	gs.Step = "combat_damage"
	DealCombatDamageStep(gs, attackers, blockerMap, false)
	// CR §704.3: SBAs fire after the combat damage step resolves.
	StateBasedActions(gs)
	// CR §117.3: priority after combat damage.
	PriorityRound(gs)
	if gs.CheckEnd() {
		return
	}

	// §511 End of combat.
	EndOfCombatStep(gs)
	// CR §704.3: run SBAs once more after end-of-combat triggers resolved.
	StateBasedActions(gs)
	// CR §117.3: priority after end-of-combat.
	PriorityRound(gs)
}

// FireBeginCombatTriggersForTest is the exported seam the PROGRESSION
// checker drives as its begin-combat stimulus (the same dispatch
// CombatPhase runs at §603.6a).
// runStepHook calls gs.StepHook, if any, then checks state-based actions
// for whatever the hook did.
func runStepHook(gs *GameState) {
	if gs.StepHook == nil || gs.CheckEnd() {
		return
	}
	gs.StepHook(gs)
	StateBasedActions(gs)
}

func FireBeginCombatTriggersForTest(gs *GameState, activeSeat int) {
	fireBeginningOfCombatTriggers(gs, activeSeat)
}

// fireBeginningOfCombatTriggers fires "at the beginning of combat"
// Triggered abilities. CR §603.6a.
//
// Scope semantics (r63 PROGRESSION widening): the parser emits the
// corpus's begin-combat triggers as Phase "combat_start_yours" (206
// cards, "at the beginning of combat on your turn") and
// "combat_start_each" (22, "at the beginning of each combat") — neither
// matched the old isCombatBeginTrigger (it knew only the bare
// "combat_start"/"begin_of_combat" spellings), so ALL of them were
// silent. "your"-scoped triggers fire only when the bearer's controller
// is the active player; "each"-scoped triggers fire on every combat, so
// the walk now covers every seat's battlefield.
func fireBeginningOfCombatTriggers(gs *GameState, activeSeat int) {
	if activeSeat < 0 || activeSeat >= len(gs.Seats) {
		return
	}
	// Snapshot — effects may spawn tokens while we iterate.
	var perms []*Permanent
	for _, seat := range gs.Seats {
		if seat == nil {
			continue
		}
		perms = append(perms, seat.Battlefield...)
	}
	for _, p := range perms {
		if p == nil || p.Card == nil || p.Card.AST == nil {
			continue
		}
		for _, ab := range p.Card.AST.Abilities {
			t, ok := ab.(*gameast.Triggered)
			if !ok {
				// Ability-word begin-combat triggers (Lieutenant, Coven,
				// Ferocious, Formidable: "at the beginning of combat on your
				// turn, if ...") sit inside a Static{ability_word} wrapper,
				// as at the upkeep / end-step site (phases.go). Without
				// the unwrap none of them ever fired (tape r4: Loyal
				// Apprentice made no Thopter).
				if t = unwrapAbilityWordTriggered(ab); t == nil {
					continue
				}
			}
			scope := combatBeginTriggerScope(&t.Trigger)
			if scope == "" || triggerFunctionsFromGraveyard(t.Raw) {
				continue
			}
			if scope == "your" && p.Controller != activeSeat {
				continue
			}
			// Judge r63 double-fire gate, missing at this site: per_card
			// owns this card's begin-combat trigger (an OnTrigger on
			// combat_begin, fired by CombatPhase right after this walk) —
			// pushing the AST effect too resolved it twice (Sam, Loyal
			// Attendant made two Food a combat; Rosa, Resolute White Mage
			// put two counters). Same gate as the upkeep/end-step
			// (phases.go) and self-ETB (etb_dispatch.go) sites.
			if PerCardOwnsTrigger(p.Card.DisplayName(), "combat_begin") {
				continue
			}
			gs.LogEvent(Event{
				Kind: "trigger_fires", Seat: p.Controller,
				Source: p.Card.DisplayName(),
				Details: map[string]interface{}{
					"event": "begin_of_combat",
					"rule":  "603.6a",
				},
			})
			if t.Effect != nil {
				// Phase 5 routing: triggered abilities go ON the stack
				// (CR §603.3a) instead of resolving inline. Priority opens
				// after the push — see PushTriggeredAbility.
				PushTriggeredAbilityNode(gs, p, t)
			}
		}
	}
}

// combatBeginTriggerScope classifies a begin-combat trigger: "" (not
// one), "your" (controller-gated — fires only on the bearer
// controller's combat), or "each" (every combat). The bare
// "combat_start"/"begin_of_combat" spellings keep their historical
// active-player-only behavior ("your").
func combatBeginTriggerScope(tr *gameast.Trigger) string {
	if tr == nil {
		return ""
	}
	if tr.Event == "phase" {
		switch tr.Phase {
		case "combat_start", "begin_of_combat", "combat_start_yours":
			return "your"
		case "combat_start_each":
			return "each"
		}
		return ""
	}
	if tr.Event == "combat_start" || tr.Event == "begin_of_combat" {
		return "your"
	}
	return ""
}

// -----------------------------------------------------------------------------
// DeclareAttackers — CR §508.
// -----------------------------------------------------------------------------

// DeclareAttackers implements the declare-attackers step for the given
// seat. Greedy MVP policy: every legal attacker attacks. Returns the
// final list of attacking creatures (including any that entered
// "tapped and attacking" via a token-creation effect — CR §508.4). Only
// DECLARED attackers fire their own "attacks" triggers (§508.1).
// LegalAttackerPool returns the creatures attackerSeat could declare as
// attackers right now: the pool DeclareAttackers offers its player.
func LegalAttackerPool(gs *GameState, attackerSeat int) []*Permanent {
	if gs == nil || attackerSeat < 0 || attackerSeat >= len(gs.Seats) || gs.Seats[attackerSeat] == nil {
		return nil
	}
	var legal []*Permanent
	for _, p := range gs.Seats[attackerSeat].Battlefield {
		if canAttackGS(gs, p) && passesCombatRestriction(gs, p) && !gs.HasKeywordOf(p, "defender") {
			legal = append(legal, p)
		}
	}
	return legal
}

func DeclareAttackers(gs *GameState, attackerSeat int) []*Permanent {
	if gs == nil || attackerSeat < 0 || attackerSeat >= len(gs.Seats) {
		return nil
	}
	seat := gs.Seats[attackerSeat]

	// Clear per-combat declaration flags so multi-combat phases (Aggravated
	// Assault) can re-fire attack triggers for the same creature.
	for _, p := range seat.Battlefield {
		setPermFlag(p, flagDeclaredAttacker, false)
	}

	// Step 1: build legal attacker pool, then delegate to Hat.
	// Note: gs.CurrentCombatRestriction may be non-empty if we're inside
	// an extra combat with an attacker restriction (e.g. Bumi Unleashed's
	// "only land creatures can attack"). passesCombatRestriction filters
	// the pool to permanents that satisfy the restriction. Empty string
	// = no restriction = filter is a no-op.
	livingOpps := gs.LivingOpponents(attackerSeat)
	var legal []*Permanent
	for _, p := range seat.Battlefield {
		// canAttack covers printed/Flags defender; the layer-granted case
		// (scaffold_keyword_grant "defender") is invisible to HasKeyword
		// but real to the engine's layer system and to the §508.1a
		// legality validator. Without this gate a creature with
		// layer-granted defender entered the legal pool, the §508.1
		// sanitizer kept it (it IS in-pool), and it ATTACKED illegally —
		// a real state bug (deep loki r63c: 52 §508.1a hits, every one a
		// granted-defender attacker). Mirror the validator's gs.HasKeywordOf.
		if canAttackGS(gs, p) && passesCombatRestriction(gs, p) && !gs.HasKeywordOf(p, "defender") {
			legal = append(legal, p)
		}
	}

	// Hat picks which creatures to attack with (§506.1).
	var chosen []*Permanent
	if seat.Hat != nil {
		chosen = seat.Hat.ChooseAttackers(gs, attackerSeat, legal)
	} else {
		for _, p := range legal {
			if gs.PowerOf(p) > 0 {
				chosen = append(chosen, p)
			}
		}
	}

	// CR §508.1 engine backstop (r62): the Hat's return was previously
	// applied UNVERIFIED — a policy bug (or any future code path handing
	// in a map) could declare a tapped / summoning-sick / defender /
	// off-pool creature and the engine would execute it; the phase-2
	// legality validator could SEE it but nothing STOPPED it. Drop any
	// entry that is nil, a duplicate, or not a member of the legal pool
	// computed above (membership is exact: every current Hat subsets its
	// input, so legal declarations are untouched by construction).
	// Dropped entries are still routed through the ride-along validator
	// so policy bugs remain visible even though they no longer execute.
	chosen = sanitizeDeclaredAttackers(gs, attackerSeat, chosen, legal)

	// CR §701.15 — Goad enforcement (must attack if able). Any legal
	// goaded creature the Hat omitted is force-added. "If able" is
	// satisfied by being in `legal` (canAttack passed). The Silent
	// Arbiter cap below may still trim, but the engine no longer
	// silently ignores the must-attack rider when a Hat returns an
	// incomplete attacker set.
	chosen = enforceGoadMustAttack(gs, chosen, legal)
	// "Each opponent must attack you ... with at least one creature each
	// combat if able" (Trove of Temptation; attack_requirement_player.go).
	chosen, forcedDefender := enforcePlayerAttackRequirements(gs, chosen, legal, livingOpps)

	// Silent Arbiter: max one attacker per combat.
	//
	// CR §509.1d: when restrictions and requirements both apply, the
	// player must choose a legal attacker set that satisfies the maximum
	// number of restrictions AND the maximum number of requirements that
	// don't conflict with those restrictions. Naively keeping chosen[0]
	// drops any goaded creature that enforceGoadMustAttack appended at
	// the tail — leaving a non-goaded creature as the sole attacker and
	// silently violating the goad "must attack if able" requirement.
	// Prefer a goaded entry from `chosen` so the requirement is honored
	// inside the restriction's 1-attacker budget.
	if len(chosen) > 1 && silentArbiterOnBattlefield(gs) {
		pick := chosen[0]
		for _, p := range chosen {
			if MustAttackIfAble(gs, p) {
				pick = p
				break
			}
		}
		chosen = []*Permanent{pick}
		gs.LogEvent(Event{
			Kind: "attack_restricted",
			Seat: attackerSeat,
			Details: map[string]interface{}{
				"reason":    "silent_arbiter",
				"max":       1,
				"goad_pref": MustAttackIfAble(gs, pick),
				"rule":      "509.1d",
			},
		})
	}

	declared := []*Permanent{}
	for _, p := range chosen {
		setPermFlag(p, flagDeclaredAttacker, true)
		setPermFlag(p, flagAttacking, true)
		setPermFlag(p, flagAttackedThisCombat, true)
		if len(livingOpps) == 0 {
			setPermFlag(p, flagDeclaredAttacker, false)
			setPermFlag(p, flagAttacking, false)
			setPermFlag(p, flagAttackedThisCombat, false)
			continue
		}
		// Hat picks which opponent each attacker targets (§506.1).
		// CR §701.15 — Goad's "attacks a player other than you if able"
		// rider: filter the goader out of the defender pool unless
		// doing so empties it. Both the default heuristic and the Hat
		// callback see the filtered list so the rule holds regardless
		// of Hat compliance.
		// "can't attack unless defending player controls ..." narrows the
		// pool to the players it may attack (self_attack_unless.go).
		effectiveOpps := filterGoaderFromDefenders(gs, p, filterAttackUnlessDefenders(gs, p, livingOpps))
		if len(effectiveOpps) == 0 {
			setPermFlag(p, flagDeclaredAttacker, false)
			setPermFlag(p, flagAttacking, false)
			setPermFlag(p, flagAttackedThisCombat, false)
			continue
		}
		def := pickAttackDefender(gs, p, effectiveOpps)
		if seat.Hat != nil {
			def = seat.Hat.ChooseAttackTarget(gs, attackerSeat, p, effectiveOpps)
		}
		if fd, ok := forcedDefender[p]; ok {
			def = fd
		}
		setAttackerDefender(p, def)
		// CR 508.1b: it may attack a planeswalker that player controls.
		if ch, ok := seat.Hat.(AttackPermanentChooser); ok && seat.Hat != nil {
			if pw := ch.ChooseAttackPermanent(gs, attackerSeat, p, def); pw != nil {
				setAttackedPlaneswalker(gs, p, pw)
			}
		}

		// Propaganda / Ghostly Prison: pay {2} per attacker or skip.
		tax := propagandaTaxFor(gs, def)
		if tax > 0 {
			if seat.ManaPool >= tax {
				seat.ManaPool -= tax
				SyncManaAfterSpend(seat)
				gs.LogEvent(Event{
					Kind:   "pay_mana",
					Seat:   attackerSeat,
					Source: "Propaganda",
					Amount: tax,
					Details: map[string]interface{}{
						"reason":   "attack_tax",
						"defender": def,
					},
				})
			} else if FundAndPayGenericCost(gs, seat, tax, "attack_tax", "Propaganda") {
				// The tax is a cost to attack, totalled and paid as
				// attackers are declared (CR 508.1h, 508.1i): the attacking
				// player may activate mana abilities for it, not only spend
				// floating mana.
				gs.LogEvent(Event{
					Kind:   "pay_mana",
					Seat:   attackerSeat,
					Source: "Propaganda",
					Amount: tax,
					Details: map[string]interface{}{
						"reason":   "attack_tax",
						"defender": def,
						"funded":   true,
					},
				})
			} else {
				setPermFlag(p, flagDeclaredAttacker, false)
				setPermFlag(p, flagAttacking, false)
				setPermFlag(p, flagAttackedThisCombat, false)
				gs.LogEvent(Event{
					Kind: "attack_prevented",
					Seat: attackerSeat,
					Details: map[string]interface{}{
						"reason":   "propaganda_cant_pay",
						"defender": def,
						"tax":      tax,
					},
				})
				continue
			}
		}

		// Ride-along legality validator (legality.go): the declaration
		// is final here and the attack-tap hasn't happened yet, so
		// Tapped still reflects pre-declaration state. The Hat's
		// ChooseAttackers return is applied UNVERIFIED above — this is
		// the only re-derivation of CR 508.1 for what was declared.
		// nil-receiver no-op when the validator is off.
		gs.Legality.ObserveAttackDeclaration(gs, attackerSeat, p)

		if !keywordActive(gs, p, "vigilance") {
			p.Tapped = true
			// Dispatch tap_event for cards like Magda, Brazen Outlaw
			// and Emmara, Soul of the Accord.
			FireCardTrigger(gs, "tap_event", map[string]interface{}{
				"seat": p.Controller,
				"perm": p,
			})
			FireTapEventASTTriggers(gs, p)
		}
		markAttackedThisTurn(gs, p)
		declared = append(declared, p)
	}
	// #1292: "attacking creatures you control have …" grants read the
	// attacking flag through the layer system; the flags just changed.
	gs.InvalidateCharacteristicsCache()
	if len(declared) > 0 {
		// §702.136 Raid — set seat-level flag so CheckRaid returns true
		// for the rest of this turn. The flag is cleared for every seat at
		// turn start (ResetTurnTallies).
		if seat.Flags == nil {
			seat.Flags = map[string]int{}
		}
		seat.Flags["attacked_this_turn"] = 1
		seat.Flags[flagAttackersThisTurn] += len(declared)
		seat.Turn.Attacked = true

		pairs := make([]map[string]interface{}, 0, len(declared))
		for _, a := range declared {
			def, _ := AttackerDefender(a)
			pairs = append(pairs, map[string]interface{}{
				"attacker":      a.Card.DisplayName(),
				"defender_seat": def,
			})
		}
		gs.LogEvent(Event{
			Kind: "declare_attackers", Seat: attackerSeat,
			Details: map[string]interface{}{"attackers": pairs},
		})
	}

	// Step 2: scoop in permanents that entered "tapped and attacking"
	// (CreateToken with e.Tapped + setPermFlag(attacking)). These are
	// attacking creatures per §508.4 but don't fire own-attack triggers.
	//
	// R60: clear SummoningSick on the scooped-in creatures. Per CR §508.4,
	// the "enters the battlefield attacking" effect grants the creature
	// license to attack this combat despite normally being §302.1
	// summoning-sick — the seven per_card handlers that produce these
	// (Raph & Mikey, Kaalia, Sauron, Strefan, Winota, Satya, ninjutsu via
	// ninja_sneak.go) all stamp `Flags["attacking"]=1` on a freshly-created
	// permanent whose SummoningSick is still true. The scoop-in is the
	// canonical "you are legally attacking" moment — without clearing SS
	// here, a mid-combat game end (TakeTurn returns early on
	// gs.CheckEnd() before EndOfCombatStep clears flagAttacking) leaves
	// the bad SS=true + attacking=true combo for checkCombatLegality to
	// flag. Bit-stable signature across r41 -> r44 -> r60 round 1/2/3 as
	// "Behemoth of Vault 0 is attacking with summoning sickness and no
	// haste" — Behemoth is the cheated-creature target in chaos games
	// where one of the seven enabler cards lives in seat 0's deck.
	attackers := append([]*Permanent{}, declared...)
	for _, p := range seat.Battlefield {
		if permFlag(p, flagAttacking) && !permFlag(p, flagDeclaredAttacker) {
			if p.SummoningSick {
				p.SummoningSick = false
			}
			attackers = append(attackers, p)
			gs.LogEvent(Event{
				Kind: "entered_attacking", Seat: attackerSeat,
				Source: p.Card.DisplayName(),
				Details: map[string]interface{}{
					"rule":              "508.4",
					"cleared_summoning": true,
				},
			})
		}
	}

	// CR §702.154a — Enlist. "As this creature attacks, you may tap a
	// nonattacking creature you control without summoning sickness; add its
	// power to this creature until end of turn." Run BEFORE the attack triggers
	// so the +power and the enlisted_this_combat flag are live when the
	// "whenever this attacks" payoffs (Aradesh) fire, and AFTER every attacker
	// is stamped attacking so the enlistee can't be one of them. Primitive was
	// complete but had no live caller — enlist was inert.
	ApplyEnlistForAttackers(gs, attackerSeat, declared)
	// CR 701.43d — exert as it attacks (keywords_exert.go).
	ApplyExertForAttackers(gs, attackerSeat, declared)

	// Step 3: fire attack triggers — only for creatures actually declared.
	// §508.1 / §603.3a. Handles both "this attacks" (self actor) and
	// "whenever a creature you control attacks" (ally actor).
	fireAttackTriggers(gs, attackerSeat, declared)

	// §702.83 — Exalted: "Whenever a creature you control attacks alone,
	// that creature gets +1/+1 until end of turn." Each instance of exalted
	// triggers separately (each permanent with exalted grants +1/+1).
	if len(declared) == 1 {
		ApplyExalted(gs, attackerSeat, declared[0])
	}

	// §702.105 — Dethrone: +1/+1 counter when attacking the player with
	// the most life. Fires after attack declaration but before blockers.
	FireDethroneTriggers(gs, attackerSeat, declared)

	// §702.101 — Battalion: "Whenever this creature and at least two other
	// creatures attack, ..." Iterates each battalion-bearing attacker and
	// fires a battalion_triggered card trigger when the controller has
	// 3+ attacking creatures total. Scans the full `attackers` slice
	// (declared + §508.4 scoop-in) so creatures that entered attacking
	// count toward the threshold.
	FireBattalionTriggers(gs, attackerSeat, attackers)

	// §702.149 — Pack Tactics: total-power sibling of Battalion. Fires
	// for each attacking pack-tactics source when the controller's
	// total attacking power is >= PackTacticsPowerThreshold (6). Power
	// reflects current Permanent.Power() so already-resolved buffs
	// (Glorious Anthem, etc.) count.
	FirePackTacticsForAttackers(gs, attackers)

	// Combat-file attack keywords: battle cry, myriad, melee, annihilator,
	// provoke. Fires after exalted so that buffs layer correctly.
	CheckAttackKeywordsCombat(gs, attackerSeat, attackers)

	return attackers
}

// canAttack mirrors Python can_attack() — CR §508.1a.
// DEPRECATED / DEAD: canAttack has no callers — canAttackGS is the live
// path. Left in place rather than deleted in the r70 keyword migration
// because removing an exported-adjacent helper is a separate change,
// but note it keeps the LAYER-BLIND p.HasKeyword deliberately: with no
// GameState there are no layers to consult. If it ever gains a caller,
// that caller should use canAttackGS instead.
func canAttack(p *Permanent) bool {
	if p == nil || !p.IsCreature() {
		return false
	}
	if p.Tapped {
		return false
	}
	// §702.26: phased-out permanents don't exist.
	if p.PhasedOut {
		return false
	}
	if p.SummoningSick && !p.HasKeyword("haste") {
		return false
	}
	if p.HasKeyword("defender") {
		return false
	}
	if p.Flags != nil && p.Flags["detained"] == 1 {
		return false
	}
	// CR 508.1a: power is not a restriction on declaring attackers.
	return true
}

// canAttackGS is canAttack with §613 layer awareness: a summoning-sick
// creature whose haste is LAYER-GRANTED (an anthem, or an incarnation
// graveyard static like Anger) — invisible to the raw p.HasKeyword path —
// may still attack. Mirrors CanBlockGS (landwalk) and the §302.6 validator
// gate in legality.go, which already union p.HasKeyword with gs.HasKeywordOf.
// canAttack (raw) is kept for the nil-gs / legacy callers.
func canAttackGS(gs *GameState, p *Permanent) bool {
	if p == nil {
		return false
	}
	// Creature-ness is read after the layers whenever there is a game: a
	// layer effect can take the creature type away (Song of the Dryads,
	// Imprisoned in the Moon) or give it (Mirage Mirror copying a
	// creature, a manland animating), and either decides whether it can
	// attack. Only the nil-gs legacy path falls back to the printed types.
	if gs != nil {
		if !gs.IsCreatureOf(p) {
			return false
		}
	} else if !p.IsCreature() {
		return false
	}
	if p.Tapped || p.PhasedOut {
		return false
	}
	if p.SummoningSick && !keywordActive(gs, p, "haste") {
		return false
	}
	if keywordActive(gs, p, "defender") {
		return false
	}
	if p.Flags != nil && p.Flags["detained"] == 1 {
		return false
	}
	// "target creature can't attack this turn" (targeted_restriction.go).
	if restrictedFromAttacking(p) {
		return false
	}
	// Kulrath Knight (§508 static): an opponent's counter-bearing creature
	// can't be declared as an attacker.
	if lockedByOpponentCounterStatic(gs, p) {
		return false
	}
	// #1292: an attached Aura/Equipment that says "can't attack" (Pacifism).
	if attachmentRestrictionsOn(gs, p).cantAttack {
		return false
	}
	// Its own printed "This creature can't attack or block.", and "can't
	// attack unless defending player controls ..." with no such opponent.
	if self := selfCombatRestrictionsOf(gs, p); self.cantAttack ||
		((self.attackOnlyIfDefenderControls != nil || len(self.attackGates) > 0) && gs != nil && len(filterAttackUnlessDefenders(gs, p, gs.LivingOpponents(p.Controller))) == 0) {
		return false
	}
	// CR 508.1a: power is not a restriction on declaring attackers.
	return true
}

// isCounterCombatLockSource reports whether a permanent's printed static is
// "Creatures your opponents control with counters on them can't attack or
// block" (Kulrath Knight, CR §509/§508 continuous combat restriction). Kept as
// a small named set so siblings with the identical wording can be added here.
func isCounterCombatLockSource(name string) bool {
	switch name {
	case "Kulrath Knight":
		return true
	}
	return false
}

// hasAnyCounter reports whether the permanent currently carries at least one
// counter of ANY kind — +1/+1, -1/-1 (Wither/Infect), stun, shield, finality,
// a keyword counter, charge, etc. Checks both the legacy Counters map and the
// Counter-DB CounterStacks store.
func hasAnyCounter(p *Permanent) bool {
	if p == nil {
		return false
	}
	for _, n := range p.Counters {
		if n > 0 {
			return true
		}
	}
	for _, st := range p.CounterStacks {
		if st.Count > 0 {
			return true
		}
	}
	return false
}

// lockedByOpponentCounterStatic reports whether creature p may neither attack
// nor block because it carries a counter and an OPPONENT of its controller has
// a Kulrath-Knight-style "creatures your opponents control with counters on
// them can't attack or block" static on the battlefield. Re-evaluated on every
// legality check, so it turns off the instant the last counter is removed or
// the source leaves play (CR §613 continuous effect).
func lockedByOpponentCounterStatic(gs *GameState, p *Permanent) bool {
	if gs == nil || p == nil || !p.IsCreature() {
		return false
	}
	if !hasAnyCounter(p) {
		return false
	}
	for _, opp := range gs.Opponents(p.Controller) {
		if opp < 0 || opp >= len(gs.Seats) {
			continue
		}
		s := gs.Seats[opp]
		if s == nil {
			continue
		}
		for _, src := range s.Battlefield {
			if src == nil || src.Card == nil || src.PhasedOut {
				continue
			}
			if isCounterCombatLockSource(src.Card.DisplayName()) {
				return true
			}
		}
	}
	return false
}

// passesCombatRestriction checks gs.CurrentCombatRestriction (set by the
// turn loop when entering a restricted extra combat) against the
// candidate attacker. Returns true when there's no restriction in
// effect, or when the candidate satisfies it.
//
// Tag values must match the strings produced by per_card handlers /
// resolveExtraCombat in `PendingExtraCombat.Restriction`. Adding a new
// tag = add a case here. Currently supported:
//
//	""                       — no restriction (vanilla extra combat)
//	"land_creatures_only"    — only attackers with the Land type
//	                           (Bumi, Unleashed's "Only land creatures
//	                           can attack during that combat phase.")
func passesCombatRestriction(gs *GameState, p *Permanent) bool {
	if gs == nil || gs.CurrentCombatRestriction == "" {
		return true
	}
	if p == nil || p.Card == nil {
		return false
	}
	switch gs.CurrentCombatRestriction {
	case "land_creatures_only":
		// "Land creature" means a permanent that is both a Land and a
		// Creature (e.g. an earthbent land via Toph's static, a
		// Dryad Arbor, or a manlands like Mutavault that's been
		// activated). Check both types.
		return p.IsCreature() && p.IsLand()
	default:
		// Unknown tag — fail closed (don't allow the attacker).
		// Forces us to add the case explicitly when introducing new
		// restriction tags, rather than silently passing through.
		return false
	}
}

// fireAttackTriggers fires "attacks" triggers. Two pools:
//
//  1. Each declared attacker's own "when/whenever this attacks" triggers.
//  2. "Whenever a creature you control attacks" triggers on OTHER
//     permanents the active player controls — fired once per attacker.
//
// Matches Python _fire_attack_triggers().
func fireAttackTriggers(gs *GameState, activeSeat int, declared []*Permanent) {
	if len(declared) == 0 {
		return
	}
	defer snapshotAttackDeclaration(gs)()
	// (1) Self-attack triggers.
	for _, atk := range declared {
		// Judge r63 double-fire gate: per_card owns this card's attack
		// trigger (Brimaz, Krenko, Geist of Saint Traft…) — the
		// FireCardTrigger("creature_attacks") below dispatches the
		// handler; pushing the AST effect too resolves the ability
		// twice. Mirrors the #1059 gate on the observer classes.
		perCardOwnsAttack := PerCardOwnsTrigger(atk.Card.DisplayName(), "creature_attacks")
		for _, ab := range iterAttackTriggers(atk.Card) {
			if perCardOwnsAttack {
				break
			}
			// "Whenever you attack" fires once per declaration, attacking
			// or not (fireYouAttackTriggers below, #1292).
			if isYouAttackTrigger(ab.Raw) {
				continue
			}
			// CR §702.171c — an "attacks while saddled" Mount trigger fires
			// only if the Mount is currently saddled. The "while saddled"
			// gate is encoded in the trigger's event name
			// (attack_while_saddled, aliased to "attack" so iterAttackTriggers
			// returns it); enforce it here so the bonus doesn't fire on an
			// UNSADDLED attack. Generic-AST Mounts (no per_card handler) were
			// firing the saddled bonus unconditionally (the per_card consumers
			// already gate on PermIsSaddled).
			if strings.Contains(strings.ToLower(ab.Trigger.Event), "saddled") && !PermIsSaddled(atk) {
				continue
			}
			// "Attacks alone" (attack_alone, aliased to "attack"): only
			// when this was the only creature declared (attacksAloneGate).
			if !attacksAloneGate(atk, ab, declared) {
				continue
			}
			// "Whenever ~ attacks for the first time each turn" (Aurelia,
			// the Warleader): not on a later combat's attack. It fired on
			// every attack, and each one added another combat.
			if strings.Contains(strings.ToLower(ab.Raw), "attacks for the first time each turn") && AttacksThisTurn(gs, atk) > 1 {
				continue
			}
			// "Whenever a goaded creature attacks" (Vengeful Ancestor)
			// fires for the bearer's own attack only when it is goaded.
			if spec := classifyAttackTrigger(ab.Raw); spec.goaded && !spec.matchesAttacker(gs, atk) {
				continue
			}
			gs.LogEvent(Event{
				Kind: "trigger_fires", Seat: atk.Controller,
				Source: atk.Card.DisplayName(),
				Details: map[string]interface{}{
					"event": "attack", "rule": "603.3a",
				},
			})
			if ab.Effect != nil {
				// Phase 5: trigger goes on the stack (CR §603.3a).
				PushTriggeredAbilityNode(gs, atk, ab)
			}
		}
		// Attack triggers granted by an attached Aura or Equipment.
		fireGrantedAttackTriggers(gs, atk)
		FireCardTrigger(gs, "creature_attacks", map[string]interface{}{
			"attacker_perm": atk,
			"attacker_seat": atk.Controller,
			"attacker_card": atk.Card,
		})
	}
	// (2) Non-self attack triggers — ally ("a creature you control
	// attacks", with or without filters), attached ("equipped/enchanted
	// creature attacks"), and any-controller ("a creature attacks")
	// classes, recovered from the trigger Raw because the parser drops
	// actor phrases. See attack_trigger_dispatch.go (r63 PROGRESSION
	// dispatch-consistency audit) — replaces the old two-substring
	// whitelist with classifier-driven dispatch; the two legacy
	// wordings keep their exact historical behavior.
	declaredSet := make(map[*Permanent]struct{}, len(declared))
	for _, a := range declared {
		declaredSet[a] = struct{}{}
	}
	if activeSeat < 0 || activeSeat >= len(gs.Seats) {
		return
	}
	fireClassifiedAttackTriggers(gs, activeSeat, declared, declaredSet)
	fireYouAttackTriggers(gs, activeSeat, declared)
	fireAttacksYouTriggers(gs, declared)
}

// pickAttackDefender returns the seat index this attacker should attack.
// Policy (mirrors Python threat-score heuristic): lowest-life living
// opponent wins; ties broken by fewest creatures (softer board), then
// APNAP order from the attacker (which livingOpps already encodes).
//
// Callers pass the pre-filtered living-opponents list; this function
// never returns a dead seat. Returns livingOpps[0] as a safe default.
func pickAttackDefender(gs *GameState, atk *Permanent, livingOpps []int) int {
	if len(livingOpps) == 0 {
		return -1
	}
	best := livingOpps[0]
	bestLife := gs.Seats[best].Life
	bestCreatures := countCreatures(gs, best)
	for _, cand := range livingOpps[1:] {
		s := gs.Seats[cand]
		if s == nil || s.Lost {
			continue
		}
		if s.Life < bestLife {
			best = cand
			bestLife = s.Life
			bestCreatures = countCreatures(gs, cand)
			continue
		}
		if s.Life == bestLife {
			cc := countCreatures(gs, cand)
			if cc < bestCreatures {
				best = cand
				bestCreatures = cc
			}
		}
	}
	return best
}

// countCreatures returns the number of creatures on seat's battlefield.
// Used by pickAttackDefender's tiebreaker.
func countCreatures(gs *GameState, seatIdx int) int {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return 0
	}
	n := 0
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p != nil && p.IsCreature() {
			n++
		}
	}
	return n
}

// iterAttackTriggers returns Triggered abilities whose trigger.event ==
// "attack". This is the SHARED enumeration used by both attack-trigger scan
// sites (the self-attack path in fireAttackTriggers and the ally/observer
// path in fireClassifiedAttackTriggers), so the ability-word unwrap lives
// here once — every site stays consistent.
//
// r63 dead-dispatch sweep (attack class): ability-word attack triggers
// (Ferocious, Formidable, Threshold, Metalcraft, Delirium, Coven, Parley —
// "Whenever this creature attacks, if [condition], …") parse to a
// Static{ability_word → Triggered} wrapper the top-level *Triggered scan
// skips, so they were inert. Unwrap them here; the ability-word condition
// rides inside the effect (a Conditional node) and is evaluated at
// resolution. Battalion is excluded (abilityWordWithDedicatedDispatch) — it
// has its own cardinality-gated dispatcher, FireBattalionTriggers.
func iterAttackTriggers(c *Card) []*gameast.Triggered {
	if c == nil || c.AST == nil {
		return nil
	}
	out := []*gameast.Triggered{}
	for _, ab := range c.AST.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok {
			t = unwrapAbilityWordTriggered(ab)
		}
		if t != nil && EventEquals(t.Trigger.Event, "attack") {
			out = append(out, t)
		}
	}
	return out
}

// -----------------------------------------------------------------------------
// DeclareBlockers — CR §509.
// -----------------------------------------------------------------------------

// DeclareBlockers assigns blockers on the defending side. Greedy policy:
// for each attacker, pick the smallest-power untapped legal blocker that
// survives AND kills (or trades with) the attacker. If nothing qualifies,
// chump-block with the smallest creature when the attacker is lethal to
// the defending player's remaining life.
//
// Returns a map keyed by attacker pointer. Keys for unblocked attackers
// are present with empty slices.
func DeclareBlockers(gs *GameState, attackers []*Permanent, defenderSeat int) map[*Permanent][]*Permanent {
	out := map[*Permanent][]*Permanent{}
	for _, a := range attackers {
		out[a] = nil
	}
	if gs == nil || defenderSeat < 0 || defenderSeat >= len(gs.Seats) {
		return out
	}

	// Delegate to Hat if available (§509.1).
	if seat := gs.Seats[defenderSeat]; seat != nil && seat.Hat != nil {
		hatMap := seat.Hat.AssignBlockers(gs, defenderSeat, attackers)
		if hatMap != nil {
			for _, a := range attackers {
				blockers := hatMap[a]
				// Ride-along legality validator: observe the RAW policy
				// output BEFORE sanitizing and BEFORE flagBlocking is
				// stamped — policy bugs stay visible in the violation
				// stream even though the engine no longer executes them.
				gs.Legality.ObserveBlockDeclaration(gs, defenderSeat, a, blockers)
				// CR §509.1 engine backstop (r62): the Hat's block map was
				// previously applied with no engine validation at all —
				// the #1028 landwalk fix stopped hats from CHOOSING
				// illegal blocks, but the engine still executed whatever
				// map it was handed. Drop entries that fail §509.1a
				// (tapped / non-creature / phased out / not the defender's
				// battlefield creature), §509.1 one-attacker-per-blocker
				// (unless its text allows more), or §509.1b evasion via
				// canBlockGS (flying / menace / landwalk / protection /
				// fear / shadow / skulk / horsemanship / Sidar Kondo);
				// then enforce §702.111b menace pairing on the survivors.
				blockers = sanitizeDeclaredBlockers(gs, defenderSeat, a, blockers)
				for _, b := range blockers {
					commitBlock(b)
				}
				out[a] = blockers
			}
			pairs := make([]map[string]interface{}, 0, len(attackers))
			for _, a := range attackers {
				names := make([]string, 0, len(out[a]))
				for _, b := range out[a] {
					names = append(names, b.Card.DisplayName())
				}
				pairs = append(pairs, map[string]interface{}{
					"attacker": a.Card.DisplayName(),
					"blockers": names,
				})
			}
			gs.LogEvent(Event{
				Kind: "blockers", Seat: defenderSeat,
				Details: map[string]interface{}{"pairs": pairs},
			})
			return out
		}
	}

	// Fallback: hardcoded greedy blocking policy.
	used := map[*Permanent]bool{} // blockers already committed
	pool := []*Permanent{}
	for _, p := range gs.Seats[defenderSeat].Battlefield {
		if p.IsCreature() && !p.Tapped {
			pool = append(pool, p)
		}
	}
	// Keep deterministic: iterate attackers in input order. For each,
	// try to find a single legal blocker that trades favorably. Menace
	// requires 2 blockers; chump unless we commit 2+.
	for _, atk := range attackers {
		if keywordActive(gs, atk, "unblockable") || restrictedFromBeingBlocked(atk) {
			continue
		}
		// Gather candidates.
		cands := []*Permanent{}
		atkProf := newAttackerBlockProfile(gs, atk)
		for _, b := range pool {
			if used[b] {
				continue
			}
			if !canBlockProfiled(gs, atkProf, atk, b) {
				continue
			}
			cands = append(cands, b)
		}
		if len(cands) == 0 {
			continue
		}

		// Menace: need 2 blockers; else skip. Layer-aware (r63).
		menace := keywordActive(gs, atk, "menace")
		if menace && len(cands) < 2 {
			continue
		}

		// Policy: pick the smallest-toughness creature that kills the
		// attacker without dying, else the smallest that trades, else
		// chump with the weakest. Mirrors Python GreedyPolicy.
		var best *Permanent
		bestScore := -1 << 30
		for _, b := range cands {
			s := scoreBlock(atk, b)
			if s > bestScore {
				bestScore = s
				best = b
			}
		}
		if best == nil {
			continue
		}
		assigned := []*Permanent{best}
		used[best] = true
		if menace {
			// Pick a second legal blocker — smallest remaining.
			var second *Permanent
			secondTough := 1 << 30
			for _, b := range cands {
				if used[b] {
					continue
				}
				if b.Toughness() < secondTough {
					secondTough = b.Toughness()
					second = b
				}
			}
			if second == nil {
				// Can't satisfy menace — unassign and skip.
				used[best] = false
				continue
			}
			assigned = append(assigned, second)
			used[second] = true
		}
		if !allDefendersBlockIfRequired(gs, defenderSeat, atk, assigned) || !blockCountAllowed(atkProf.self, len(assigned)) {
			for _, b := range assigned {
				used[b] = false
			}
			continue
		}
		gs.Legality.ObserveBlockDeclaration(gs, defenderSeat, atk, assigned)
		for _, b := range assigned {
			commitBlock(b)
		}
		out[atk] = assigned
	}

	// Log the assignment as a single event.
	pairs := make([]map[string]interface{}, 0, len(attackers))
	for _, a := range attackers {
		names := make([]string, 0, len(out[a]))
		for _, b := range out[a] {
			names = append(names, b.Card.DisplayName())
		}
		pairs = append(pairs, map[string]interface{}{
			"attacker": a.Card.DisplayName(),
			"blockers": names,
		})
	}
	gs.LogEvent(Event{
		Kind: "blockers", Seat: defenderSeat,
		Details: map[string]interface{}{"pairs": pairs},
	})
	return out
}

// DeclareBlockersMulti is the multiplayer generalization of DeclareBlockers.
// It partitions attackers by their recorded defender seat (flagDefenderSeat
// / AttackerDefender) and calls DeclareBlockers once per defender, merging
// the resulting maps into a single return value.
//
// CR §509.1a — "The defending player declares blockers." In multiplayer
// each defending player declares their own blockers; since attackers
// target specific players (§506.1), each defending seat only chooses
// blockers from the attackers targeting THEM.
//
// Attackers without a recorded defender (e.g. legacy callers that didn't
// set flagDefenderSeat) are bucketed under (gs.Active+1) % N for 2p
// compatibility — same as the old DeclareBlockers default.
func DeclareBlockersMulti(gs *GameState, attackers []*Permanent) map[*Permanent][]*Permanent {
	out := map[*Permanent][]*Permanent{}
	if gs == nil || len(attackers) == 0 {
		return out
	}
	n := len(gs.Seats)
	buckets := map[int][]*Permanent{}
	for _, atk := range attackers {
		def, ok := AttackerDefender(atk)
		if !ok || def < 0 || def >= n {
			// Legacy fallback: attack the next seat clockwise.
			def = (gs.Active + 1) % n
			setAttackerDefender(atk, def)
		}
		buckets[def] = append(buckets[def], atk)
	}
	// Determinism (r63 seed-determinism audit): `buckets` is a map keyed by
	// defender seat, so ranging it directly processes defending seats in Go's
	// randomized map-iteration order. Each DeclareBlockers call mutates blocker
	// state (commitBlock / flagBlocking), emits its own block-declaration
	// events, and consults the Hat — so an unsorted order makes the SAME seed
	// produce a different event/turn trace on every run (the hat_decision_block
	// seat order diverged in the audit harness). Walk the defender seats in
	// ascending order to pin it.
	defSeats := make([]int, 0, len(buckets))
	for defSeat := range buckets {
		defSeats = append(defSeats, defSeat)
	}
	sort.Ints(defSeats)
	for _, defSeat := range defSeats {
		partial := DeclareBlockers(gs, buckets[defSeat], defSeat)
		for k, v := range partial {
			out[k] = v
		}
	}
	// Blocking flags just changed: "unless it's attacking or blocking"
	// keyword grants (Tromokratis) read them through the layer system.
	gs.InvalidateCharacteristicsCache()
	return out
}

// CanBlock is the exported wrapper for canBlock — used by Hat
// implementations in internal/hat when enumerating legal blockers
// during AssignBlockers.
func CanBlock(attacker, blocker *Permanent) bool { return canBlockGS(nil, attacker, blocker) }

// CanBlockGS is like CanBlock but with game state for landwalk checks.
func CanBlockGS(gs *GameState, attacker, blocker *Permanent) bool {
	return canBlockGS(gs, attacker, blocker)
}

// canBlock mirrors Python can_block() — CR §509.1b. Legacy wrapper
// without game state (landwalk checks skipped).
func canBlock(attacker, blocker *Permanent) bool { return canBlockGS(nil, attacker, blocker) }

// canBlockGS mirrors Python can_block() with optional game state for
// §702.14 landwalk checks — CR §509.1b.
// attackerBlockProfile holds the parts of a block-legality check that
// depend on the ATTACKER alone. DeclareBlockers evaluates block legality
// once per (attacker, blocker) pair but iterates blockers inside a single
// attacker, so these were recomputed for every blocker (r119).
//
// LandwalkType is the expensive member: it asks keywordActive once for each
// of the five basic landwalk keywords and returns "" for the overwhelming
// majority of creatures, which made it 50% of all keywordActive time in the
// r118 DeclareBlockers profile.
//
// This is the r118 per-pair-predicate shape, and like r118 it is a CONSTANT
// FACTOR: it divides the attacker-side work by the blocker count, it does
// not change the O(pairs) shape, which is correct.
type attackerBlockProfile struct {
	flying      bool
	unblockable bool
	landwalk    string
	// self is the attacker's own printed combat restrictions, including
	// the qualified per-blocker ones (self_block_filters.go).
	self selfCombatRestrictions
}

func newAttackerBlockProfile(gs *GameState, attacker *Permanent) attackerBlockProfile {
	if attacker == nil {
		return attackerBlockProfile{}
	}
	self := selfCombatRestrictionsOf(gs, attacker)
	prof := attackerBlockProfile{
		flying:      keywordActive(gs, attacker, "flying"),
		unblockable: keywordActive(gs, attacker, "unblockable") || self.cantBeBlocked || restrictedFromBeingBlocked(attacker),
		self:        self,
	}
	// Landwalk is only consulted on the gs-bearing path; keep the gs-less
	// legacy CanBlock(nil, …) callers paying nothing for it.
	if gs != nil {
		prof.landwalk = LandwalkType(gs, attacker)
	}
	return prof
}

func canBlockGS(gs *GameState, attacker, blocker *Permanent) bool {
	return canBlockProfiled(gs, newAttackerBlockProfile(gs, attacker), attacker, blocker)
}

// canBlockProfiled is canBlockGS with the attacker-only predicates supplied
// by the caller. Callers that test many blockers against ONE attacker build
// the profile once and call this; everyone else goes through canBlockGS,
// which is unchanged in both signature and behaviour.
func canBlockProfiled(gs *GameState, prof attackerBlockProfile, attacker, blocker *Permanent) bool {
	if blocker == nil || !blocker.IsCreature() || (gs != nil && !gs.IsCreatureOf(blocker)) {
		return false
	}
	if blocker.Tapped {
		return false
	}
	// CR §701.60a: a suspected creature can't block. The designation
	// persists across turns until UnsuspectCreature (investigate) clears
	// it, so this gate fires every block-declaration check independent
	// of the until-EOT cleanup pass.
	if IsSuspected(blocker) {
		return false
	}
	// r179 (#1089 / #1119) — "can't block" restrictions. These flags were
	// WRITTEN by several cards and read by nothing, so every creature
	// told it could not block blocked anyway.
	//
	//   cant_block         the generic restriction. Written at
	//                      resolve_helpers.go:1743 and :5186 plus four
	//                      per_card handlers — all of them no-ops until
	//                      now.
	//   unleash_cant_block unleash's defining COST: a creature with a
	//                      +1/+1 counter on it can't block (Exava,
	//                      Rakdos Blood Witch). The +1/+1 upside was
	//                      applied and the cost was not, which made the
	//                      mechanic strictly better than printed.
	//
	// Checked here rather than at the writers because this is the single
	// chokepoint every block-legality decision passes through — the same
	// reasoning as the life-lock guard living in GainLife/LoseLife.
	if blocker.Flags != nil {
		if blocker.Flags["cant_block"] > 0 || blocker.Flags["unleash_cant_block"] > 0 {
			return false
		}
		// "target creature can't block this turn" (targeted_restriction.go).
		if restrictedFromBlocking(blocker) {
			return false
		}
	}
	// #1292: an attached Aura/Equipment that says "can't block" (Pacifism).
	if attachmentRestrictionsOn(gs, blocker).cantBlock {
		return false
	}
	// Its own printed "This creature can't block." (self_combat_restriction.go).
	// ... and its own "can't block creatures with <X>" / "can't block
	// unless <condition>" (self_combat_gates.go, #1468).
	if bself := selfCombatRestrictionsOf(gs, blocker); bself.cantBlock ||
		(gs != nil && !blockerMayBlockAttacker(gs, bself, blocker, attacker)) {
		return false
	}
	// #1322: "This creature can't block and can't be blocked" (Changeling
	// Outcast, exported as the static kind combat_isolated): it neither
	// blocks nor is blocked.
	if hasCombatIsolatedStatic(gs, blocker) || hasCombatIsolatedStatic(gs, attacker) {
		return false
	}
	// §702.26: phased-out permanents don't exist.
	if blocker.PhasedOut || attacker.PhasedOut {
		return false
	}
	// Kulrath Knight (§509 static): an opponent's counter-bearing creature
	// can't be declared as a blocker.
	if lockedByOpponentCounterStatic(gs, blocker) {
		return false
	}
	// Flying: blocked only by flying or reach. Layer-aware (keywordActive)
	// so a granted-flying attacker ("creatures you control have flying")
	// is blockable only by granted/printed flying or reach (r63).
	if prof.flying {
		if !(keywordActive(gs, blocker, "flying") || keywordActive(gs, blocker, "reach")) {
			return false
		}
	}
	// §702.30 — Horsemanship: blocked only by creatures with horsemanship.
	if !CanBlockP1P2(gs, attacker, blocker) {
		return false
	}
	// Combat-file evasion keywords: intimidate, fear, shadow, skulk, daunt.
	if !CanBlockCombatKeywords(gs, attacker, blocker) {
		return false
	}
	// Sidar Kondo of Jamuraa — global static: creatures with power 2 or
	// less can't be blocked by creatures with power 3 or greater. Flag is
	// set by the per_card ETB handler; we re-verify Sidar Kondo is still
	// on a battlefield before applying.
	if gs != nil && gs.Flags != nil && gs.Flags["sidar_kondo_active"] == 1 {
		if attacker.Power() <= 2 && blocker.Power() >= 3 && sidarKondoOnBattlefield(gs) {
			return false
		}
	}
	// "Cowards can't block Warriors" (Kargan Intimidator / Gornog the Red
	// Reaper) — a static block restriction. Seat-flag fast-path gate + an
	// on-battlefield re-verify of the granting permanent, mirroring the Sidar
	// Kondo wiring above. Uses layer-effective types so an until-EOT
	// "becomes a Coward" (RegisterAddTypes) is honored too.
	if gs != nil && gs.Flags != nil && gs.Flags["cowards_cant_block_warriors"] == 1 {
		if gs.HasTypeOf(attacker, "warrior") && gs.HasTypeOf(blocker, "coward") &&
			cowardBlockRestrictionActive(gs) {
			return false
		}
	}
	// Unblockable-style effects.
	if prof.unblockable {
		return false
	}
	if unblockableBySeat(attacker, blocker.Controller) {
		return false
	}
	// The attacker's own "can't be blocked by <X>" / "except by <X>".
	if gs != nil && !blockerAllowedBySelfRestrictions(gs, prof.self, attacker, blocker) {
		return false
	}
	// §702.14 — Landwalk: if attacker has landwalk and the blocker's
	// controller controls the matching land type, the attacker can't be
	// blocked by that player's creatures. Requires game state for land
	// checks — skipped when gs is nil (legacy CanBlock path).
	if gs != nil && blocker.Controller >= 0 {
		if prof.landwalk != "" && DefenderControlsLandType(gs, blocker.Controller, prof.landwalk) {
			return false
		}
	}
	// Protection on attacker from blocker's color — CR §702.16b:
	// "can't be blocked by" creatures of a color/quality the
	// attacker has protection from. Layer-aware (ColorsOf) so a blocker
	// whose color was changed reads correctly.
	if attackerHasProtectionFromGS(gs, attacker, blocker) {
		return false
	}
	// Protection on blocker from attacker — the blocker also can't
	// block if IT has protection from the attacker (§702.16e:
	// "can't block" is only relevant for the attacker side;
	// a blocker's protection doesn't prevent blocking).
	// NOTE: only attacker-side protection prevents blocking per CR.
	return true
}

// sanitizeDeclaredAttackers is the CR §508.1 engine backstop (r62): it
// filters a policy-chosen attacker list down to non-nil, non-duplicate
// members of the legal pool DeclareAttackers computed (canAttack +
// passesCombatRestriction over the controller's battlefield). Pointer
// membership is exact and cannot false-drop: every Hat builds its return
// from the legal slice it is handed, so a drop here means a genuinely
// out-of-pool declaration (policy bug or a future code path handing in a
// raw list). Dropped entries are routed through the ride-along legality
// validator so the attempt stays visible, and logged as
// attack_declaration_dropped.
func sanitizeDeclaredAttackers(gs *GameState, attackerSeat int, chosen, legal []*Permanent) []*Permanent {
	if len(chosen) == 0 {
		return chosen
	}
	inPool := make(map[*Permanent]bool, len(legal))
	for _, p := range legal {
		inPool[p] = true
	}
	kept := make([]*Permanent, 0, len(chosen))
	seen := make(map[*Permanent]bool, len(chosen))
	for _, p := range chosen {
		if p == nil {
			continue
		}
		if seen[p] {
			dropDeclaredAttacker(gs, attackerSeat, p, "duplicate attacker entry", "508.1a")
			continue
		}
		seen[p] = true
		if !inPool[p] {
			// Validator sees the attempt (re-derives 508.1/302.6/702.26
			// per checkLegalityAttackDecl) even though it won't execute.
			gs.Legality.ObserveAttackDeclaration(gs, attackerSeat, p)
			dropDeclaredAttacker(gs, attackerSeat, p, "not in the legal attacker pool (tapped / summoning-sick / defender / restriction / off-battlefield)", "508.1")
			continue
		}
		kept = append(kept, p)
	}
	return kept
}

func dropDeclaredAttacker(gs *GameState, seatIdx int, p *Permanent, reason, rule string) {
	name := "<unknown>"
	if p != nil && p.Card != nil {
		name = p.Card.DisplayName()
	}
	gs.LogEvent(Event{
		Kind:   "attack_declaration_dropped",
		Seat:   seatIdx,
		Source: name,
		Details: map[string]interface{}{
			"reason": reason,
			"rule":   rule,
		},
	})
}

// sanitizeDeclaredBlockers is the CR §509.1 engine backstop (r62): it
// filters a policy-assigned blocker set for one attacker down to entries
// that are legally able to block it RIGHT NOW, mirroring the phase-2
// validator's checkLegalityBlockDecl predicates exactly:
//
//   - §509.1a: creature, not phased out, not tapped, and on the
//     DEFENDER's battlefield (the fallback policy gets this implicitly
//     from its pool; the Hat branch previously got nothing);
//   - §509.1: not already blocking and not duplicated within this
//     assignment, unless its text allows blocking additional creatures
//     (legalityCanMultiBlock);
//   - §509.1b: canBlockGS evasion/restriction gate (flying, menace
//     count handled below, landwalk, protection, fear/intimidate,
//     shadow, skulk, horsemanship, Sidar Kondo, unblockable);
//   - §702.111b: if the attacker has menace (printed or layer-granted)
//     and exactly one blocker survives the filters, the single block is
//     illegal as a whole and is dropped too.
//
// The caller observes the RAW set through the validator before calling
// this, so dropped entries remain visible as violations.
func sanitizeDeclaredBlockers(gs *GameState, defenderSeat int, attacker *Permanent, blockers []*Permanent) []*Permanent {
	if attacker == nil || len(blockers) == 0 {
		return nil
	}
	onBF := map[*Permanent]bool{}
	if gs != nil && defenderSeat >= 0 && defenderSeat < len(gs.Seats) && gs.Seats[defenderSeat] != nil {
		for _, p := range gs.Seats[defenderSeat].Battlefield {
			onBF[p] = true
		}
	}
	kept := make([]*Permanent, 0, len(blockers))
	seen := make(map[*Permanent]bool, len(blockers))
	sdbProf := newAttackerBlockProfile(gs, attacker)
	for _, b := range blockers {
		if b == nil {
			continue
		}
		switch {
		case seen[b]:
			// CR §509.1 — same blocker+attacker pair twice is always
			// illegal, even for a creature that may block multiple
			// attackers (it still can't block ONE attacker twice).
			dropDeclaredBlocker(gs, defenderSeat, attacker, b, "blocker committed twice in one assignment", "509.1")
		case !onBF[b]:
			dropDeclaredBlocker(gs, defenderSeat, attacker, b, "blocker is not a creature on the defender's battlefield", "509.1a")
		case !b.IsCreature():
			dropDeclaredBlocker(gs, defenderSeat, attacker, b, "blocker is not a creature", "509.1a")
		case b.PhasedOut:
			dropDeclaredBlocker(gs, defenderSeat, attacker, b, "blocker is phased out", "702.26b")
		case b.Tapped:
			dropDeclaredBlocker(gs, defenderSeat, attacker, b, "blocker is tapped", "509.1a")
		case blockCommitCountOf(b) >= multiBlockCap(b):
			// CR §509.1a — committed to its maximum number of attackers
			// already (1 by default; 1+N for "block an additional N"; the
			// unlimited sentinel for "block any number").
			dropDeclaredBlocker(gs, defenderSeat, attacker, b, "blocker is already blocking the maximum number of attackers", "509.1")
		case !canBlockProfiled(gs, sdbProf, attacker, b):
			dropDeclaredBlocker(gs, defenderSeat, attacker, b, "evasion/blocking restriction unsatisfied", "509.1b")
		default:
			seen[b] = true
			kept = append(kept, b)
			continue
		}
		seen[b] = true
	}
	// §702.111b — menace: can't be blocked except by two or more.
	if len(kept) == 1 && keywordActive(gs, attacker, "menace") {
		dropDeclaredBlocker(gs, defenderSeat, attacker, kept[0], "menace attacker blocked by exactly one creature", "702.111b")
		kept = kept[:0]
	}
	if self := sdbProf.self; self.maxBlockers > 0 && len(kept) > self.maxBlockers {
		for _, b := range kept[self.maxBlockers:] {
			dropDeclaredBlocker(gs, defenderSeat, attacker, b, "attacker can't be blocked by more than that many creatures", "509.1b")
		}
		kept = kept[:self.maxBlockers]
	}
	if !blockCountAllowed(sdbProf.self, len(kept)) {
		for _, b := range kept {
			dropDeclaredBlocker(gs, defenderSeat, attacker, b, "attacker can't be blocked except by more creatures", "509.1b")
		}
		kept = kept[:0]
	}
	if len(kept) > 0 && !allDefendersBlockIfRequired(gs, defenderSeat, attacker, kept) {
		for _, b := range kept {
			dropDeclaredBlocker(gs, defenderSeat, attacker, b, "attacker can't be blocked unless all creatures defending player controls block it", "509.1b")
		}
		kept = kept[:0]
	}
	if len(kept) == 0 {
		return nil
	}
	return kept
}

// allDefendersBlockIfRequired reports whether a block of attacker by
// blockers is legal under "can't be blocked unless all creatures defending
// player controls block it" (Tromokratis): true when the attacker has no
// such restriction, or when every creature the defending player controls
// (tapped ones included) is among the blockers.
func allDefendersBlockIfRequired(gs *GameState, defenderSeat int, attacker *Permanent, blockers []*Permanent) bool {
	if !selfCombatRestrictionsOf(gs, attacker).blockedOnlyByAll {
		return true
	}
	if gs == nil || defenderSeat < 0 || defenderSeat >= len(gs.Seats) || gs.Seats[defenderSeat] == nil {
		return false
	}
	in := make(map[*Permanent]bool, len(blockers))
	for _, b := range blockers {
		in[b] = true
	}
	for _, p := range gs.Seats[defenderSeat].Battlefield {
		if p != nil && !p.PhasedOut && p.IsCreature() && !in[p] {
			return false
		}
	}
	return true
}

func dropDeclaredBlocker(gs *GameState, defenderSeat int, attacker, b *Permanent, reason, rule string) {
	bName, aName := "<unknown>", "<unknown>"
	if b != nil && b.Card != nil {
		bName = b.Card.DisplayName()
	}
	if attacker != nil && attacker.Card != nil {
		aName = attacker.Card.DisplayName()
	}
	gs.LogEvent(Event{
		Kind:   "block_declaration_dropped",
		Seat:   defenderSeat,
		Source: bName,
		Details: map[string]interface{}{
			"attacker": aName,
			"reason":   reason,
			"rule":     rule,
		},
	})
}

// scoreBlock assigns a policy score to a candidate blocker-vs-attacker.
// Higher is better. Outcomes roughly ordered:
//
//	+100 : blocker survives and kills attacker (clean kill)
//	+ 50 : trade (both die)
//	+ 10 : chump, but attacker would otherwise kill defender
//	  0 : chump with nothing to gain
//
// Ties broken toward lower toughness (save resources for next combat).
func scoreBlock(atk, b *Permanent) int {
	atkKills := incomingIsLethal(atk, b)
	blkKills := incomingIsLethal(b, atk)
	score := 0
	switch {
	case !atkKills && blkKills:
		score = 100
	case atkKills && blkKills:
		score = 50
	case atkKills && !blkKills:
		score = 10
	default:
		score = 0
	}
	// Prefer lower toughness on ties.
	score -= b.Toughness()
	return score
}

// incomingIsLethal reports whether 'src' would deal lethal damage to 'dst'
// this combat (accounting for deathtouch and current marked damage).
// incomingIsLethal keeps the layer-blind queries (p.HasKeyword, and
// src.Power() rather than gs.PowerOf) because it is AI POLICY, not
// rules enforcement: it only scores how attractive a block looks
// (scoreBlock), and neither caller has a GameState. A wrong score
// yields a suboptimal block, never an illegal game state, so it is
// deliberately NOT in the r70 migration batch — threading gs through
// the block-scoring path is its own change with its own AI
// regressions.
func incomingIsLethal(src, dst *Permanent) bool {
	if src == nil || dst == nil {
		return false
	}
	if attackerHasProtectionFrom(dst, src) {
		// dst has protection → damage prevented.
		return false
	}
	dmg := src.Power()
	if dmg <= 0 {
		return false
	}
	if src.HasKeyword("deathtouch") {
		return true
	}
	return dmg+dst.MarkedDamage >= dst.Toughness()
}

// attackerHasProtectionFrom returns true if the protected permanent has
// protection from `source` per §702.16. Checks two axes:
//
//  1. Color-based protection (§702.16b) — "protection from red", etc.
//  2. Type-based protection (§702.16) — "protection from creatures",
//     "from artifacts", "from enchantments", "from planeswalkers",
//     "from lands". Reads ProtectionTypes (keywords_combat.go) and
//     checks whether the source has any of those types.
//
// Sentinel "*" in protectionColors means "protection from everything"
// (Teferi's Protection, Progenitus) and short-circuits true.
func attackerHasProtectionFrom(protected, source *Permanent) bool {
	return attackerHasProtectionFromGS(nil, protected, source)
}

// attackerHasProtectionFromGS is the layer-aware variant: when gs is non-nil
// it reads the SOURCE's effective (CR §613 layer-5) colors via ColorsOf, so a
// creature whose color was changed by a color-changing effect (Painter's
// Servant naming the color, "becomes black", etc.) is correctly matched
// against "protection from <color>". The gs-less wrapper falls back to the
// source's printed colors for the legacy CanBlock(nil, …) / hat-heuristic
// paths that have no game state.
func attackerHasProtectionFromGS(gs *GameState, protected, source *Permanent) bool {
	if protected == nil || source == nil {
		return false
	}
	// Protection from a player (True-Name Nemesis): every object that
	// player controls (chosen_player.go).
	if hasProtectionFromPlayer(protected, source.Controller) {
		return true
	}
	// #1220: with a GameState, granted protection (a lord's "and have
	// protection from black") and creature-type protection count too.
	var prot, protTypes, protSubtypes map[string]struct{}
	if gs != nil {
		prot, protTypes, protSubtypes = protectionProfileGS(gs, protected)
	} else {
		prot, protTypes = protectionProfile(protected)
	}
	if _, any := prot["*"]; any {
		return true
	}
	if sourceHasProtectedSubtype(gs, source, protSubtypes) {
		return true
	}
	if len(prot) > 0 {
		var srcColors map[string]struct{}
		if gs != nil {
			srcColors = map[string]struct{}{}
			for _, c := range gs.ColorsOf(source) {
				srcColors[strings.ToUpper(c)] = struct{}{}
			}
		} else {
			srcColors = cardColors(source.Card)
		}
		for c := range srcColors {
			if _, hit := prot[c]; hit {
				return true
			}
		}
	}
	// Type-based protection (§702.16): protection from creatures /
	// artifacts / enchantments / planeswalkers / lands. Combat-relevant
	// types only — instant/sorcery never appear as combat sources.
	if types := protTypes; len(types) > 0 {
		if _, ok := types["creature"]; ok && source.IsCreature() {
			return true
		}
		if _, ok := types["artifact"]; ok && source.IsArtifact() {
			return true
		}
		if _, ok := types["enchantment"]; ok && source.IsEnchantment() {
			return true
		}
		if _, ok := types["planeswalker"]; ok && source.IsPlaneswalker() {
			return true
		}
		if _, ok := types["land"]; ok && source.IsLand() {
			return true
		}
	}
	return false
}

// protectionColors extracts the set of colors a permanent has protection
// from. Reads both AST keyword raw text ("protection from red") and
// runtime flags ("prot:R" on Permanent.Flags).
//
// Returns a set map whose keys are single-letter color codes:
// W, U, B, R, G — plus the sentinel "*" meaning "protection from
// everything".
func protectionColors(p *Permanent) map[string]struct{} {
	colors, _ := protectionProfile(p)
	return colors
}

// protectionProfile reads BOTH protection axes — colors (§702.16, plus the
// "*" everything sentinel) and card types — in a single pass over the
// permanent's Flags map and AST ability list, allocating nothing when the
// permanent has no protection at all.
//
// r118: DeclareBlockers evaluates attackerHasProtectionFromGS once per
// (attacker, blocker) PAIR — in canBlockGS, and again in scoreBlock ->
// incomingIsLethal with the roles swapped — but protection is a property of
// ONE permanent, not of the pair. Each call used to allocate two maps and
// walk Flags and the AST twice over. That is the r112/r116 shape (a
// per-permanent predicate evaluated per pair) with one difference worth
// stating plainly: the inner work here is O(flags), not O(board), so this
// was a CONSTANT FACTOR on an inherently quadratic path, never an exponent.
// Measured at 36% of DeclareBlockers before the change.
//
// Either returned map may be nil, which every caller handles: reading a nil
// map yields the zero value, len is 0 and range is empty. Callers must not
// write to them.
func protectionProfile(p *Permanent) (colors, types map[string]struct{}) {
	if p == nil {
		return nil, nil
	}
	addColor := func(k string) {
		if colors == nil {
			colors = map[string]struct{}{}
		}
		colors[k] = struct{}{}
	}
	addType := func(k string) {
		if types == nil {
			types = map[string]struct{}{}
		}
		types[k] = struct{}{}
	}

	for k, v := range p.Flags {
		// Type-based protection: "prot_type:creature". Note this axis has
		// never been gated on a positive value; preserved exactly.
		if rest, ok := strings.CutPrefix(k, "prot_type:"); ok {
			addType(rest)
			continue
		}
		if v <= 0 {
			continue
		}
		// Combat representation: prot:<LETTER> (Akroma, Animar,
		// Progenitus' prot:*).
		if rest, ok := strings.CutPrefix(k, "prot:"); ok {
			addColor(rest)
			continue
		}
		// Targeting representation: protection_from_<colorname>
		// (Mother of Runes, Akroma's Will). Before r63 these two flag
		// vocabularies were read by DIFFERENT code paths (combat read
		// prot:*, targeting read protection_from_*), so a card that set
		// only one was protected on only some of the axes — Akroma
		// (prot:R/B) was targetable by red/black, Mother-of-Runes grants
		// (protection_from_red) didn't stop combat damage. Fold both
		// into the canonical color set so every axis agrees.
		if rest, ok := strings.CutPrefix(k, "protection_from_"); ok {
			if rest == "everything" {
				addColor("*")
			} else if letter := colorWords[rest]; letter != "" {
				addColor(letter)
			}
		}
	}

	if p.Card == nil || p.Card.AST == nil {
		return colors, types
	}
	for _, ab := range p.Card.AST.Abilities {
		kw, ok := ab.(*gameast.Keyword)
		if !ok || strings.ToLower(kw.Name) != "protection" {
			continue
		}
		raw := kw.Raw
		if strings.Contains(raw, "from everything") {
			addColor("*")
		} else {
			for word, letter := range colorWords {
				if strings.Contains(raw, word) {
					addColor(letter)
				}
			}
		}
		// Combat-relevant types only — instant/sorcery never appear as
		// combat sources, but they are read on the targeting axis.
		for _, tw := range protectionTypeWords {
			if strings.Contains(raw, "from "+tw.printed) {
				addType(tw.key)
			}
		}
	}
	return colors, types
}

// protectionTypeWords maps each printed type word to the singular key
// callers look up. The pre-r118 code scanned both forms and derived the
// singular with a chain of TrimSuffix special cases
// ("creatures"->"creatur"->"creature", "sorceries"->"sorceri"->"sorcery");
// the table states the result directly. Both forms are still listed because
// substring containment does NOT fold them in general: "from sorceries"
// does not contain "from sorcery".
var protectionTypeWords = []struct{ printed, key string }{
	{"creature", "creature"}, {"creatures", "creature"},
	{"instant", "instant"}, {"instants", "instant"},
	{"sorcery", "sorcery"}, {"sorceries", "sorcery"},
	{"enchantment", "enchantment"}, {"enchantments", "enchantment"},
	{"artifact", "artifact"}, {"artifacts", "artifact"},
	{"planeswalker", "planeswalker"}, {"planeswalkers", "planeswalker"},
	{"land", "land"}, {"lands", "land"},
}

var colorWords = map[string]string{
	"white": "W",
	"blue":  "U",
	"black": "B",
	"red":   "R",
	"green": "G",
}

// cardColors returns the colors of a card as a set of single-letter
// codes. MVP sources: Card.Types (tests often stuff "red"/"blue" in as
// a "type" since Phase 3 hasn't built a proper color axis yet) and
// Flags via the permanent. Returns empty for colorless.
func cardColors(c *Card) map[string]struct{} {
	out := map[string]struct{}{}
	if c == nil {
		return out
	}
	// NOTE: cardColors returns the PRINTED colors and is zone-agnostic. The
	// prototype color overlay (CR §718.3b) is applied only by battlefield/stack
	// readers (BaseCharacteristics for a *Permanent), not here — a prototyped
	// card in hand/graveyard/exile has its printed color per CR §718.4.
	// Primary source: Card.Colors (populated by corpus loader).
	for _, clr := range c.Colors {
		u := strings.ToUpper(clr)
		if len(u) == 1 {
			out[u] = struct{}{}
		} else if letter, ok := colorWords[strings.ToLower(clr)]; ok {
			out[letter] = struct{}{}
		}
	}
	// Fallback: infer from type line (e.g., "red" in Types).
	if len(out) == 0 {
		for _, t := range c.Types {
			if letter, ok := colorWords[strings.ToLower(t)]; ok {
				out[letter] = struct{}{}
			}
		}
	}
	return out
}

// -----------------------------------------------------------------------------
// DealCombatDamageStep — CR §510.
// -----------------------------------------------------------------------------

// DealCombatDamageStep applies combat damage. When isFirstStrike is true,
// only creatures with first_strike or double_strike deal damage; when
// false, creatures WITHOUT first_strike deal damage and double_strikers
// deal damage a second time. Mirrors Python _deal_combat_damage_step.
func DealCombatDamageStep(gs *GameState, attackers []*Permanent, blockerMap map[*Permanent][]*Permanent, isFirstStrike bool) {
	if gs == nil {
		return
	}
	// Fog check: prevent_all_combat_damage (Fog, Clinging Mists, etc.)
	if gs.Flags != nil && gs.Flags["prevent_all_combat_damage"] > 0 {
		gs.LogEvent(Event{
			Kind:   "combat_damage_prevented",
			Source: "fog_effect",
			Details: map[string]interface{}{
				"rule": "615.1",
			},
		})
		return
	}
	if len(gs.Seats) == 0 {
		return
	}
	// CR 510.2 / 510.3a: all combat damage in the step is dealt at once,
	// and what triggered on it goes on the stack only afterwards. Collect
	// every trigger the step's damage causes in one batch; the old code
	// resolved each attacker's triggers before the next attacker dealt
	// its damage. Registered before the lifelink batch so its life-gain
	// triggers join this batch (defers run last-in, first-out).
	defer finishCombatDamageTriggerBatch(gs, BeginTriggerBatch(gs))
	// One lifelink source = one life-gain event for this damage step,
	// however many recipients it hit (combat_lifelink_batch.go).
	defer endCombatLifelinkBatch(gs, beginCombatLifelinkBatch(gs))
	fallbackDefender := (gs.Active + 1) % len(gs.Seats)

	var playerHits []CombatPlayerHit
	dealToPlayer := func(src *Permanent, amount, defender int) {
		hit := applyCombatDamageToPlayer(gs, src, amount, defender)
		if hit.Amount > 0 {
			playerHits = append(playerHits, hit)
		}
	}

	// Phase A: attackers -> blockers or defending player.
	for _, atk := range attackers {
		if !alive(gs, atk) {
			continue
		}
		if !dealsInStep(gs, atk, isFirstStrike) || assignsNoCombatDamage(atk) {
			continue
		}
		dmg := gs.PowerOf(atk)
		if dmg <= 0 {
			continue
		}
		// Battle defender path (CR §310.5-310.6): if this attacker was
		// declared against a battle, route damage to the battle's
		// defense counters via ApplyCombatDamageToBattle (see §310.6).
		// We honor blockers (if any) by falling back to the standard
		// player-target path; in real games blockers can still
		// intercept attackers pointed at a battle. The blocker
		// branch below handles that case.
		if battleTS, ok := AttackerDefenderBattle(atk); ok {
			declaredBlockers := blockerMap[atk]
			liveBlockers := make([]*Permanent, 0, len(declaredBlockers))
			for _, b := range declaredBlockers {
				if alive(gs, b) {
					liveBlockers = append(liveBlockers, b)
				}
			}
			if len(declaredBlockers) == 0 {
				// Unblocked battle-attacker — all damage to the battle.
				if battle, ok := LookupBattleByTimestamp(gs, battleTS); ok {
					applyCombatDamageToAttacked(gs, atk, dmg, battle)
				}
				continue
			}
			if len(liveBlockers) == 0 {
				// All declared blockers removed before damage. Trample
				// spills to the battle.
				if keywordActive(gs, atk, "trample") {
					if battle, ok := LookupBattleByTimestamp(gs, battleTS); ok {
						applyCombatDamageToAttacked(gs, atk, dmg, battle)
					}
				}
				continue
			}
			// Blocked battle-attacker: damage flows through blockers
			// like a normal attack. Trample remainder goes to the
			// battle. Fall through to the blocker-handling code below,
			// using a synthetic "battle defender" sentinel that the
			// post-blocker trample branch checks.
			ordered := append([]*Permanent{}, liveBlockers...)
			for i := 0; i < len(ordered)-1; i++ {
				for j := i + 1; j < len(ordered); j++ {
					if gs.ToughnessOf(ordered[j])-ordered[j].MarkedDamage <
						gs.ToughnessOf(ordered[i])-ordered[i].MarkedDamage {
						ordered[i], ordered[j] = ordered[j], ordered[i]
					}
				}
			}
			remaining := dmg
			hasTrample := keywordActive(gs, atk, "trample")
			for i, b := range ordered {
				if remaining <= 0 {
					break
				}
				give := lethalAmountGS(gs, atk, b)
				if give > remaining {
					give = remaining
				}
				// CR §510.1c — non-trample excess must be assigned to the
				// blockers, not dropped; the last blocker in order absorbs it.
				if !hasTrample && i == len(ordered)-1 {
					give = remaining
				}
				applyCombatDamageToCreature(gs, atk, give, b)
				remaining -= give
			}
			if remaining > 0 && hasTrample {
				if battle, ok := LookupBattleByTimestamp(gs, battleTS); ok {
					applyCombatDamageToAttacked(gs, atk, remaining, battle)
				}
			}
			continue
		}

		// Per-attacker defender (CR §506.1). Multiplayer generalization.
		defenderSeat, ok := AttackerDefender(atk)
		if !ok || defenderSeat < 0 || defenderSeat >= len(gs.Seats) {
			defenderSeat = fallbackDefender
		}
		// §800.4e — combat damage to a seat that has left the game is
		// not assigned. Redirect to fallback if defender is dead.
		if gs.Seats[defenderSeat] != nil && gs.Seats[defenderSeat].Lost {
			continue
		}
		declaredBlockers := blockerMap[atk]
		liveBlockers := make([]*Permanent, 0, len(declaredBlockers))
		for _, b := range declaredBlockers {
			if alive(gs, b) {
				liveBlockers = append(liveBlockers, b)
			}
		}

		if len(declaredBlockers) == 0 {
			// Unblocked — all damage to defender.
			dealToPlayer(atk, dmg, defenderSeat)
			continue
		}
		if len(liveBlockers) == 0 {
			// All declared blockers removed before damage. Trample goes
			// to defender; otherwise damage fizzles per §510.1c.
			if keywordActive(gs, atk, "trample") {
				dealToPlayer(atk, dmg, defenderSeat)
			}
			continue
		}

		// §510.1c: the attacking player assigns a damage assignment
		// order to the blockers. The attacker must assign at least
		// lethal damage to the first creature in order before moving
		// to the next. Policy: order by ascending toughness (kill the
		// weakest first, maximizing kills and trample spillover).
		ordered := append([]*Permanent{}, liveBlockers...)
		for i := 0; i < len(ordered)-1; i++ {
			for j := i + 1; j < len(ordered); j++ {
				if gs.ToughnessOf(ordered[j])-ordered[j].MarkedDamage <
					gs.ToughnessOf(ordered[i])-ordered[i].MarkedDamage {
					ordered[i], ordered[j] = ordered[j], ordered[i]
				}
			}
		}

		remaining := dmg
		hasTrample := keywordActive(gs, atk, "trample")
		for i, b := range ordered {
			if remaining <= 0 {
				break
			}
			give := lethalAmountGS(gs, atk, b)
			if give > remaining {
				give = remaining
			}
			// CR §510.1c — a non-trample attacker must assign ALL its combat
			// damage to the blockers. After lethal is assigned to each earlier
			// blocker in order, the LAST blocker absorbs the excess (overkill);
			// without this the surplus was silently dropped, under-counting
			// lifelink, infect, and "damage dealt" amounts.
			if !hasTrample && i == len(ordered)-1 {
				give = remaining
			}
			applyCombatDamageToCreature(gs, atk, give, b)
			remaining -= give
		}
		if remaining > 0 && hasTrample {
			dealToPlayer(atk, remaining, defenderSeat)
		}
	}

	// Phase B: blockers -> attackers.
	for _, atk := range attackers {
		for _, b := range blockerMap[atk] {
			if !alive(gs, b) || !alive(gs, atk) {
				continue
			}
			if !dealsInStep(gs, b, isFirstStrike) || assignsNoCombatDamage(b) {
				continue
			}
			dmg := gs.PowerOf(b)
			if dmg <= 0 {
				continue
			}
			applyCombatDamageToCreature(gs, b, dmg, atk)
		}
	}

	// Banding damage redistribution (CR §702.22j/k): With banded blockers,
	// the *defending* player chooses how each attacker's damage divides
	// among the band (§702.22j); with banded attackers, the *attacking* player
	// chooses how blocker damage divides among the band (§702.22k). MVP grouping:
	// same controller + same combat role (same defender for attackers,
	// same blocked attacker for blockers) + 2+ with the banding keyword.
	// Wither / infect paths route damage to -1/-1 counters instead of
	// MarkedDamage, so they skip this pass cleanly.
	applyBandingRedistribution(gs, attackers, blockerMap)

	if len(playerHits) > 0 {
		defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
		FireCardTrigger(gs, "combat_damage_players_step", map[string]interface{}{
			"hits": playerHits,
		})
		fireGroupCombatDamageTriggers(gs, playerHits)
	}
}

// finishCombatDamageTriggerBatch closes DealCombatDamageStep's trigger
// batch. When this step opened the outermost batch and something
// triggered, state-based actions are checked first, still inside the
// batch, so dies triggers from lethal combat damage are put on the stack
// together with the damage triggers (CR 510.3a, 704.3).
func finishCombatDamageTriggerBatch(gs *GameState, opened bool) {
	if opened && len(gs.pendingTriggers) > 0 && gs.Flags["_resolve_frame_depth"] == 0 && gs.Flags["ended"] != 1 {
		StateBasedActions(gs)
	}
	EndTriggerBatch(gs, opened)
}

// applyBandingRedistribution finds bands of creatures that took damage
// this step and reallocates their MarkedDamage to minimize kills.
// Runs at the end of DealCombatDamageStep so the post-step SBA pass
// (back in CombatPhase) sees the redistributed totals.
//
// Band detection (MVP, controller-favored):
//
//   - Banded attackers: group by (controller, defender_seat).
//   - Banded blockers: per attacker, group by controller.
//
// A group qualifies as a band if it has 2+ members and at least one
// has banding. Real Magic requires explicit band declaration at
// attack-step, but for damage-redistribution purposes "all eligible
// creatures form one band" is the controller-favored outcome — exactly
// what the rules permit if the controller declared the band.
func applyBandingRedistribution(gs *GameState, attackers []*Permanent, blockerMap map[*Permanent][]*Permanent) {
	if gs == nil {
		return
	}
	type bandKey struct {
		controller int
		defender   int
	}
	atkBands := map[bandKey][]*Permanent{}
	for _, a := range attackers {
		if !alive(gs, a) {
			continue
		}
		def, ok := AttackerDefender(a)
		if !ok {
			continue
		}
		k := bandKey{controller: a.Controller, defender: def}
		atkBands[k] = append(atkBands[k], a)
	}
	for _, band := range atkBands {
		if !bandHasBanding(gs, band) {
			continue
		}
		ApplyBandingDamageRedistribution(gs, band)
	}

	for _, atk := range attackers {
		blkGroups := map[int][]*Permanent{}
		for _, b := range blockerMap[atk] {
			if !alive(gs, b) {
				continue
			}
			blkGroups[b.Controller] = append(blkGroups[b.Controller], b)
		}
		for _, band := range blkGroups {
			if !bandHasBanding(gs, band) {
				continue
			}
			ApplyBandingDamageRedistribution(gs, band)
		}
	}
}

// bandHasBanding returns true if any creature in the group has banding.
// Band formation requires at least one creature with banding per §702.22c.
func bandHasBanding(gs *GameState, group []*Permanent) bool {
	if len(group) < 2 {
		return false
	}
	for _, p := range group {
		if HasBanding(gs, p) {
			return true
		}
	}
	return false
}

// dealsInStep decides if p deals damage in this step. First-strike step
// is for FS+DS; the regular step is for everyone WITHOUT plain FS
// (double-strikers also deal in the regular step).
func dealsInStep(gs *GameState, p *Permanent, firstStrike bool) bool {
	fs := keywordActive(gs, p, "first strike")
	ds := keywordActive(gs, p, "double strike")
	if firstStrike {
		return fs || ds
	}
	return !fs || ds
}

// alive reports whether p is still on its controller's battlefield. A
// phased-out permanent is treated as though it doesn't exist (CR 702.26b):
// it neither deals nor is dealt combat damage.
func alive(gs *GameState, p *Permanent) bool {
	if gs == nil || p == nil || p.PhasedOut {
		return false
	}
	if p.Controller < 0 || p.Controller >= len(gs.Seats) {
		return false
	}
	for _, q := range gs.Seats[p.Controller].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

// lethalAmountGS is the layer-aware variant used by DealCombatDamageStep.
func lethalAmountGS(gs *GameState, attacker, blocker *Permanent) int {
	if keywordActive(gs, attacker, "deathtouch") {
		return 1
	}
	need := gs.ToughnessOf(blocker) - blocker.MarkedDamage
	if need < 1 {
		return 1
	}
	return need
}

// CombatPlayerHit records damage actually dealt to one player in a combat
// damage step. Source subtypes and controller are captured before triggers.
type CombatPlayerHit struct {
	SourceSeat   int
	DefenderSeat int
	Amount       int
	Subtypes     []string
	// Source is the creature that dealt the damage, for group triggers
	// that filter it ("one or more Ninja or Rogue creatures you control").
	Source *Permanent
}

// applyCombatDamageToPlayer applies combat damage from src to a player
// seat, including lifelink gain and per-instance "deals combat damage
// to a player" triggers. §702.16 protection from the source's color
// prevents the damage.
func applyCombatDamageToPlayer(gs *GameState, src *Permanent, amount, seatIdx int) CombatPlayerHit {
	if amount <= 0 || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return CombatPlayerHit{}
	}
	if combatDamageDealtByPrevented(gs, src) {
		logPronounCombatPrevented(gs, src, amount, "player")
		return CombatPlayerHit{}
	}
	// §614 damage replacement (R54) — Torbran +2 to opponents,
	// Lightning stagger doubling, Kuja Flare-Star doubling, Neriv
	// ETB-this-turn doubling, Sokrates dialogue prevent-and-draw
	// run in this pass before the shared player-prevention dispatcher.
	if len(gs.DamageReplacements) > 0 && src != nil && src.Card != nil {
		ctx := &DamageContext{
			Source:     src,
			SourceName: src.Card.DisplayName(),
			TargetSeat: seatIdx,
			Kind:       DamageCombatPlayer,
			Amount:     amount,
		}
		ApplyDamageReplacement(gs, ctx)
		if ctx.Prevented || ctx.Amount <= 0 {
			return CombatPlayerHit{}
		}
		amount = ctx.Amount
	}
	// "Prevent all combat damage that would be dealt to you this turn"
	// (prevent_combat_to_you.go).
	if preventCombatDamageToYou(gs, seatIdx, amount, src) {
		return CombatPlayerHit{}
	}
	// §615: apply prevention shields before dealing combat damage.
	amount = PreventDamageToPlayer(gs, seatIdx, amount, src)
	if amount <= 0 {
		return CombatPlayerHit{}
	}
	hit := CombatPlayerHit{
		SourceSeat:   src.Controller,
		DefenderSeat: seatIdx,
		Amount:       amount,
		Subtypes:     GetEffectiveCharacteristics(gs, src).Subtypes,
		Source:       src,
	}
	// CR §704.6c / §903.10a — track commander damage. Damage is "dealt"
	// at this point (post-prevention, post-protection); both the infect
	// branch and the standard branch below count toward the 21-threshold
	// per §702.90c (the damage event still occurs, only its replacement
	// effect changes — poison counters vs life loss).
	if src.Card != nil && IsCommanderCard(gs, src.Controller, src.Card) {
		AccumulateCommanderDamage(gs, seatIdx, src.Controller, src.Card.DisplayName(), amount)
	}
	// §702.90 — Infect: damage dealt to players is dealt in the form
	// of poison counters instead of life loss.
	if HasInfect(gs, src) {
		gs.Seats[seatIdx].PoisonCounters += amount
		gs.LogEvent(Event{
			Kind: "poison", Seat: src.Controller, Target: seatIdx,
			Source: src.Card.DisplayName(), Amount: amount,
			Details: map[string]interface{}{
				"target_kind": "player",
				"combat":      true,
				"rule":        "702.90",
			},
		})
	} else {
		gs.Seats[seatIdx].Life -= amount
		gs.LogEvent(Event{
			Kind: "damage", Seat: src.Controller, Target: seatIdx,
			Source: src.Card.DisplayName(), Amount: amount,
			Details: map[string]interface{}{"target_kind": "player", "combat": true},
		})
		// Life-loss tracking: only in the non-infect path because infect
		// replaces damage with poison counters (§702.90 — no life is lost).
		gs.Seats[seatIdx].Turn.LifeLost += amount
		if gs.Seats[seatIdx].Flags == nil {
			gs.Seats[seatIdx].Flags = map[string]int{}
		}
		gs.Seats[seatIdx].Flags["lost_life_this_turn"] += amount
		gs.Seats[seatIdx].Flags["life_lost_this_turn"] += amount
		// Fire life_lost trigger so Valgavoth, Lich's Mastery, etc. react
		// to combat damage as life loss.
		FireCardTrigger(gs, "life_lost", map[string]interface{}{
			"seat":   seatIdx,
			"amount": amount,
			"source": src.Card.DisplayName(),
		})
		// Fire life_change trigger so Exquisite Blood can react to combat damage.
		FireCardTrigger(gs, "life_change", map[string]interface{}{
			"seat":   seatIdx,
			"amount": -amount,
			"source": src.Card.DisplayName(),
		})
	}
	// Set damage_taken_this_turn flag so Bloodthirst (§702.54) and similar
	// mechanics can detect that this player was dealt damage (even via infect).
	if gs.Seats[seatIdx].Flags == nil {
		gs.Seats[seatIdx].Flags = map[string]int{}
	}
	gs.Seats[seatIdx].Flags["damage_taken_this_turn"] = 1
	gs.Seats[seatIdx].Turn.DamageReceived += amount
	recordDealtDamageToPlayer(src, seatIdx) // dealt_damage_to_you.go
	if keywordActive(gs, src, "lifelink") {
		gainCombatLifelink(gs, src, amount)
	}
	// §702.165 — Toxic: in ADDITION to normal damage, the damaged player
	// gets N poison counters. Unlike infect (which replaces damage with
	// poison), toxic adds poison on top of regular damage.
	if hasToxic, n := HasToxic(src); hasToxic && n > 0 {
		gs.Seats[seatIdx].PoisonCounters += n
		gs.LogEvent(Event{
			Kind: "poison", Seat: src.Controller, Target: seatIdx,
			Source: src.Card.DisplayName(), Amount: n,
			Details: map[string]interface{}{
				"target_kind": "player",
				"combat":      true,
				"rule":        "702.165",
				"reason":      "toxic",
			},
		})
	}
	// Track that this controller had a creature deal combat damage to a
	// player this turn — enables Freerunning (§702.173a) and similar.
	if src.Controller >= 0 && src.Controller < len(gs.Seats) && gs.Seats[src.Controller] != nil {
		if gs.Seats[src.Controller].Flags == nil {
			gs.Seats[src.Controller].Flags = map[string]int{}
		}
		gs.Seats[src.Controller].Flags["creature_dealt_combat_damage_to_player"]++
		noteCombatDamageToPlayer(gs, src, seatIdx)

		// §702.74 — Prowl needs to know which specific cards dealt
		// combat damage to a player this turn so it can compare
		// creature subtypes at cast time. Append once per card per
		// turn (dedupe on src.Card) so double-strike / extra-combat
		// hits don't bloat the slice and so a small linear scan in
		// CanPayProwl stays cheap.
		if src.Card != nil {
			ctrlTurn := &gs.Seats[src.Controller].Turn
			already := false
			for _, c := range ctrlTurn.CombatDamageBy {
				if c == src.Card {
					already = true
					break
				}
			}
			if !already {
				ctrlTurn.CombatDamageBy = append(ctrlTurn.CombatDamageBy, src.Card)
			}
		}
	}
	// §721.4 — If a creature deals combat damage to the monarch, its
	// controller becomes the monarch.
	CheckMonarchCombatSteal(gs, seatIdx, src.Controller)

	// CR §722 — If a creature deals combat damage to the player with the
	// initiative, its controller takes the initiative (and ventures).
	CheckInitiativeCombatSteal(gs, seatIdx, src.Controller)

	// §702.179 — Speed advances by 1 (once per turn per dealer) when a
	// player's source deals combat damage to a player. Routed through
	// SpeedDamageReporter so every damage call site uses the same
	// canonical entry point + once-per-turn gate.
	SpeedDamageReporter(gs, src.Controller)

	// §702.112 — Renown: if this creature has renown N, isn't already
	// renowned, and just dealt combat damage to a player, put N
	// +1/+1 counters on it and mark it renowned. No-op for sources
	// without the keyword (single keyword lookup) so the per-damage
	// dispatch cost stays flat.
	ApplyRenownOnCombatDamage(gs, src, seatIdx)

	fireCombatDamageTriggers(gs, src, amount, "player", seatIdx, nil)
	return hit
}

// applyCombatDamageToCreature applies combat damage from src to another
// permanent, respecting protection, deathtouch (lethal = any), lifelink,
// and per-instance combat-damage triggers.
func applyCombatDamageToCreature(gs *GameState, src *Permanent, amount int, target *Permanent) {
	if amount <= 0 || target == nil {
		return
	}
	if combatDamageDealtByPrevented(gs, src) || combatDamageDealtToPrevented(gs, target) {
		logPronounCombatPrevented(gs, src, amount, target.Card.DisplayName())
		return
	}
	if attackerHasProtectionFromGS(gs, target, src) {
		gs.LogEvent(Event{
			Kind: "damage_prevented", Seat: src.Controller,
			Target: target.Controller, Source: src.Card.DisplayName(),
			Amount: amount,
			Details: map[string]interface{}{
				"target_card": target.Card.DisplayName(),
				"reason":      "protection",
			},
		})
		return
	}
	// §614 damage replacement (R54) — Torbran +2 to opponent
	// permanents, Kuja Flare-Star doubling on Wizards, Lightning
	// stagger doubling against the marked defender. Runs before the
	// §615 prevention shields per §616.
	if len(gs.DamageReplacements) > 0 && src != nil && src.Card != nil && target.Card != nil {
		ctx := &DamageContext{
			Source:     src,
			SourceName: src.Card.DisplayName(),
			TargetSeat: target.Controller,
			TargetPerm: target,
			Kind:       DamageCombatCreature,
			Amount:     amount,
		}
		ApplyDamageReplacement(gs, ctx)
		if ctx.Prevented || ctx.Amount <= 0 {
			return
		}
		amount = ctx.Amount
	}
	// §615: apply prevention shields before dealing combat damage.
	amount = PreventDamageToPermanent(gs, target, amount, src)
	if amount <= 0 {
		return
	}
	// §702.90 — Infect: damage dealt to creatures is dealt in the form
	// of -1/-1 counters instead of marked damage.
	if HasInfect(gs, src) {
		target.AddCounter("-1/-1", amount)
		gs.InvalidateCharacteristicsCache() // -1/-1 counters change P/T
		gs.LogEvent(Event{
			Kind: "infect_counters", Seat: src.Controller, Target: target.Controller,
			Source: src.Card.DisplayName(), Amount: amount,
			Details: map[string]interface{}{
				"target_kind": "creature",
				"target_card": target.Card.DisplayName(),
				"combat":      true,
				"rule":        "702.90",
			},
		})
		if keywordActive(gs, src, "lifelink") {
			gainCombatLifelink(gs, src, amount)
		}
		noteDamagedBy(target, src, amount)
		fireCombatDamageTriggers(gs, src, amount, "creature", target.Controller, target)
		return
	}
	// §702.80 — Wither: damage dealt to creatures is dealt in the form
	// of -1/-1 counters instead of marked damage. Unlike infect, damage
	// to players is normal (handled in applyCombatDamageToPlayer).
	if HasWither(gs, src) {
		ApplyWitherDamageToCreature(gs, src, target, amount)
		gs.InvalidateCharacteristicsCache() // -1/-1 counters change P/T
		noteDamagedBy(target, src, amount)
		if keywordActive(gs, src, "lifelink") {
			gainCombatLifelink(gs, src, amount)
		}
		fireCombatDamageTriggers(gs, src, amount, "creature", target.Controller, target)
		return
	}
	target.MarkedDamage += amount
	noteDamagedBy(target, src, amount)
	if keywordActive(gs, src, "deathtouch") && amount > 0 {
		// CR §702.2b — any nonzero damage from a deathtouch source is lethal;
		// the §704.5h SBA (sba704_5h) destroys the creature via this flag,
		// so the kill does NOT depend on marked damage reaching toughness.
		// We therefore do NOT bump MarkedDamage to toughness: the creature
		// was dealt only `amount` damage, and over-marking corrupts a
		// creature that SURVIVES the deathtouch (indestructible — §704.5h
		// skips it). Such a creature would then carry lethal marked damage
		// and be wrongly destroyed by §704.5g the moment it loses
		// indestructibility this turn. Keep MarkedDamage at the real value.
		if target.Flags == nil {
			target.Flags = map[string]int{}
		}
		target.Flags["deathtouch_damaged"] = 1
	}
	gs.LogEvent(Event{
		Kind: "damage", Seat: src.Controller, Target: target.Controller,
		Source: src.Card.DisplayName(), Amount: amount,
		Details: map[string]interface{}{
			"target_kind": "creature",
			"target_card": target.Card.DisplayName(),
			"combat":      true,
		},
	})
	if keywordActive(gs, src, "lifelink") {
		gainCombatLifelink(gs, src, amount)
	}
	fireCombatDamageTriggers(gs, src, amount, "creature", target.Controller, target)
}

// fireCombatDamageTriggers fires "whenever ~ deals combat damage"
// triggers ONCE per damage instance (CR §510.2). Double-strikers fire
// twice automatically because DealCombatDamageStep runs twice for them.
// astAbilities returns a card's AST abilities, or nil when the card has no
// AST (tokens, hand-built test cards). Ranging over the nil result is a
// safe no-op, which lets combat-damage dispatch skip the AST loop without
// short-circuiting the per_card hooks that must fire for AST-less sources.
func astAbilities(c *Card) []gameast.Ability {
	if c == nil || c.AST == nil {
		return nil
	}
	return c.AST.Abilities
}

func fireCombatDamageTriggers(gs *GameState, src *Permanent, amount int, targetKind string, targetSeat int, targetPerm *Permanent) {
	if amount <= 0 || src == nil {
		return
	}
	// Simic Basilisk / basilisk-granted ability: "Whenever this creature
	// deals combat damage to a creature, destroy that creature at end of
	// combat." Mark the target for delayed destruction.
	if targetKind == "creature" && targetPerm != nil && src.Flags != nil &&
		src.Flags["basilisk_granted"] > 0 {
		src.Flags["basilisk_combat_hit"] = 1
		if targetPerm.Flags == nil {
			targetPerm.Flags = map[string]int{}
		}
		targetPerm.Flags["basilisk_marked_destroy"] = 1
	}
	if src.Card == nil {
		return
	}
	// AST-bearing sources dispatch their own "deals combat damage"
	// Triggered abilities here. NOTE: this loop is gated on AST != nil,
	// but the per_card combat_damage_player hook below must fire
	// regardless — a token or any AST-less attacker (e.g. a Ninja token)
	// still has to trigger Yuriko / Nashi / Gonti-style watchers. Before
	// r63 the whole function early-returned on a nil AST, silently
	// swallowing every per_card combat-damage trigger for token sources.
	for _, ab := range astAbilities(src.Card) {
		t, ok := ab.(*gameast.Triggered)
		if !ok {
			// r63 dead-dispatch sweep (combat-damage class): ability-word
			// combat-damage triggers (Domain/Hellbent/Metalcraft/Threshold/
			// Council's-Dilemma — "Whenever this creature deals combat damage
			// to a player, …") parse to a Static{ability_word → Triggered}
			// wrapper the top-level *Triggered scan skips, so they were inert.
			// Unwrap; the inner event combat_damage_player aliases to
			// deals_combat_damage, so the gate below admits it. Condition
			// (domain count, hellbent empty-hand, …) rides in the effect and
			// is evaluated at resolution. Excludes ability words with a
			// dedicated dispatcher (battalion/constellation/…).
			t = unwrapAbilityWordTriggered(ab)
		}
		if t == nil {
			continue
		}
		if !EventEquals(t.Trigger.Event, "deals_combat_damage") &&
			!EventEquals(t.Trigger.Event, "deals_damage") {
			continue
		}
		// #1322: "deals combat damage to a player" must not fire for combat
		// damage to a creature (and vice versa); "is dealt damage" triggers
		// are not the dealer's; "another creature you control" excludes
		// the bearer itself.
		if !combatDamageTriggerScopeOK(t, targetKind, targetPerm) {
			continue
		}
		if combatDamageTriggerExcludesBearer(t.Raw) {
			continue
		}
		// "Whenever one or more creatures you control deal combat damage
		// to a player" is the step's event, not this creature's: it fires
		// from fireGroupCombatDamageTriggers once the step's damage is done.
		if isGroupCombatDamageTrigger(t) {
			continue
		}
		// Judge r63 double-fire gate: when per_card owns this card's
		// combat-damage-to-player trigger, the FireCardTrigger
		// ("combat_damage_player") call below dispatches the handler —
		// pushing the AST effect here too would resolve the ability
		// twice (e.g. Rev, Tithe Extractor / Gonti, Canny Acquisitor
		// minting two Treasures / two impulse-exiles for a single batch).
		// Scoped to targetKind=="player" because the per_card event only
		// fires for player damage; combat-damage-to-creature AST triggers
		// on the same card still dispatch here. Mirrors the
		// creature_attacks gate above and the #1059 observer-class gates.
		if targetKind == "player" &&
			PerCardOwnsTrigger(src.Card.DisplayName(), "combat_damage_player", "combat_damage_players_step") {
			continue
		}
		ctxTargetName := ""
		if targetPerm != nil {
			ctxTargetName = targetPerm.Card.DisplayName()
		}
		gs.LogEvent(Event{
			Kind: "trigger_fires", Seat: src.Controller,
			Source: src.Card.DisplayName(), Amount: amount,
			Target: targetSeat,
			Details: map[string]interface{}{
				"event":       "deals_combat_damage",
				"target_kind": targetKind,
				"target_card": ctxTargetName,
				"rule":        "510.2",
			},
		})
		if t.Effect != nil {
			// Phase 5: damage triggers go on the stack (CR §603.3a). SBAs
			// will fire between damage dealing and the trigger's resolution
			// per CR §510.2 → §704.3. The damaged player and the amount ride
			// along for "that player" / "that many" (trigger_event_ctx.go).
			ctxSeat := -1
			if targetKind == "player" {
				ctxSeat = targetSeat
			}
			// "Whenever this creature deals combat damage to a creature,
			// that creature's controller ..." (Death Charmer, Soul
			// Charmer): the damaged creature is the event object.
			var ctxPerm *Permanent
			if targetKind == "creature" {
				ctxPerm = targetPerm
			}
			withTriggerEventPerm(gs, ctxSeat, amount, ctxPerm, func() {
				PushTriggeredAbilityNode(gs, src, t)
			})
		}
	}
	// Auras / Equipment granting a quoted "whenever this creature deals
	// combat damage to a player, ..." (Staggering Insight;
	// attached_granted_damage_trigger.go).
	if targetKind == "player" {
		fireGrantedCombatDamageTriggers(gs, src, amount, targetSeat)
	}
	// #1290: "enchanted / equipped creature deals damage" (the plain,
	// not combat-only, wording) and the receiving side's "is dealt
	// damage" / "you're dealt damage" triggers (dealt_damage_triggers.go).
	{
		ctxSeat := -1
		if targetKind == "player" {
			ctxSeat = targetSeat
		}
		fireAttachedDealerTriggers(gs, src, amount, targetKind, ctxSeat, targetPerm, true)
		switch {
		case targetKind == "player":
			firePlayerDealtDamageTriggers(gs, src, targetSeat, amount, true)
		case targetPerm != nil:
			firePermanentDealtDamageTriggers(gs, src, targetPerm, amount, true)
		}
	}
	// #1322: observers — "whenever a creature you control deals combat
	// damage to a player" on the source controller's OTHER permanents, and
	// "whenever equipped/enchanted creature deals combat damage …" on the
	// source's attachments. The loop above only ever saw the source's own
	// triggers, so these fired solely when the bearer itself connected.
	fireCombatDamageObserverTriggers(gs, src, amount, targetKind, targetSeat, targetPerm)

	// Fire per-card trigger hooks for combat damage events so that
	// per_card handlers (Fynn, Yuriko, etc.) receive the notification.
	if targetKind == "player" {
		FireCardTrigger(gs, "combat_damage_player", map[string]interface{}{
			"source_seat":   src.Controller,
			"source_card":   src.Card.DisplayName(),
			"defender_seat": targetSeat,
			"amount":        amount,
			// source_perm / damage_seat are the richer contract a family of
			// self-gated per_card handlers (Nashi, Nine-Fingers Keene,
			// Atemsis, Calix, Captain Howler, Rex, Bello, Zeriam, Goro-Goro)
			// read to recognise "whenever ~ deals combat damage to a player".
			// Without them every one of those handlers early-returned on a
			// nil source_perm and was inert in real games (the per_card unit
			// tests passed only because they synthesised the ctx by hand).
			// damage_seat == the seat dealing the damage == src.Controller,
			// matching how those handlers compare it to perm.Controller.
			"source_perm": src,
			"damage_seat": src.Controller,
		})
	}
}

// -----------------------------------------------------------------------------
// EndOfCombatStep — CR §511 (+ §506.4 attack/block status clearing and
// §514.2 damage wear-off is cleanup step; we clear marked damage here so
// mid-turn post-combat interactions see a clean slate only for tests
// that run combat in isolation. The full cleanup step will re-clear in
// Phase 6.)
// -----------------------------------------------------------------------------

// EndOfCombatStep fires "at end of combat" triggers, clears per-combat
// flags, and expires until-end-of-combat modifications. Marked damage
// persists until the cleanup step (§514.2) — we do NOT clear it here,
// so post-combat state-based actions in Phase 6 can still see it.
//
// In some Python tests the cleanup step also runs; until Phase 6 lands,
// DealCombatDamageStep's SBA side-effect is left to the caller.
func EndOfCombatStep(gs *GameState) {
	if gs == nil {
		return
	}
	DrainAllPools(gs, gs.Phase, gs.Step) // CR 106.4
	gs.Phase, gs.Step = "combat", "end_of_combat"
	gs.CombatBlocks = nil
	gs.LogEvent(Event{Kind: "phase_step", Seat: gs.Active, Details: map[string]interface{}{
		"phase": "combat", "step": "end_of_combat",
	}})

	// Per-card hook fan-out so handlers registered via
	// r.OnTrigger("...", "end_of_combat", ...) receive the
	// notification alongside the AST trigger pass below. Carries the
	// active seat so Raid-style "on your turn" gates can filter.
	// Wired in round 37 to support Lara Croft, Tomb Raider's Raid
	// Treasure trigger; any future per_card end-of-combat hook reads
	// the same event.
	FireCardTrigger(gs, "end_of_combat", map[string]interface{}{
		"active_seat": gs.Active,
	})

	// Fire "at end of combat" triggers on any seat's battlefield.
	for seatIdx, seat := range gs.Seats {
		_ = seatIdx
		perms := append([]*Permanent{}, seat.Battlefield...)
		for _, p := range perms {
			if p == nil || p.Card == nil || p.Card.AST == nil {
				continue
			}
			for _, ab := range p.Card.AST.Abilities {
				t, ok := ab.(*gameast.Triggered)
				if !ok {
					continue
				}
				if !isEndOfCombatTrigger(&t.Trigger) {
					continue
				}
				gs.LogEvent(Event{
					Kind: "trigger_fires", Seat: p.Controller,
					Source: p.Card.DisplayName(),
					Details: map[string]interface{}{
						"event": "end_of_combat", "rule": "603.6a",
					},
				})
				if t.Effect != nil {
					// Phase 5: end-of-combat triggers go on the stack.
					PushTriggeredAbilityNode(gs, p, t)
				}
			}
		}
	}

	// Clear combat flags on every creature (§506.4).
	for _, seat := range gs.Seats {
		if seat.Flags != nil {
			delete(seat.Flags, "varina_triggered_this_combat")
		}
		for _, p := range seat.Battlefield {
			setPermFlag(p, flagAttacking, false)
			setPermFlag(p, flagDeclaredAttacker, false)
			setPermFlag(p, flagBlocking, false)
			if p.Flags != nil {
				delete(p.Flags, flagBlockCommitCount)
			}
			setPermFlag(p, flagAttackedThisCombat, false)
			setPermFlag(p, flagEnteredAttacking, false)
			// CR §702.154 — "enlisted a creature this combat" is a per-combat
			// fact; clear it here so a later combat / extra-combat doesn't read
			// a stale enlist (Aradesh's payoff gates on it).
			setPermFlag(p, "enlisted_this_combat", false)
		}
	}

	// Expire "until_end_of_combat" continuous effects (§500.5a).
	// MEDIUM #5 fix: clean ContinuousEffects in addition to Modifications.
	modsRemoved := false
	if len(gs.ContinuousEffects) > 0 {
		kept := gs.ContinuousEffects[:0]
		for _, ce := range gs.ContinuousEffects {
			if ce == nil {
				continue
			}
			if ce.Duration == "until_end_of_combat" {
				modsRemoved = true
				continue
			}
			kept = append(kept, ce)
		}
		gs.ContinuousEffects = kept
	}

	// Expire "until_end_of_combat" Modification entries.
	for _, seat := range gs.Seats {
		for _, p := range seat.Battlefield {
			if len(p.Modifications) == 0 {
				continue
			}
			kept := p.Modifications[:0]
			for _, m := range p.Modifications {
				if m.Duration == "until_end_of_combat" {
					modsRemoved = true
					continue
				}
				kept = append(kept, m)
			}
			p.Modifications = kept
		}
	}

	// Invalidate the characteristics cache so the subsequent SBA pass
	// sees updated P/T values. Without this, a creature whose toughness
	// was buffed "until end of combat" (e.g. Stitcher's Supplier at 1/1
	// + a +2/+2 buff) could remain on the battlefield at 0 toughness
	// because the SBA reads stale cached characteristics.
	// Also unconditional now: attacking flags were cleared, and
	// attacking-scoped keyword grants (#1292) must stop applying.
	_ = modsRemoved
	gs.InvalidateCharacteristicsCache()
}

func isEndOfCombatTrigger(tr *gameast.Trigger) bool {
	if tr == nil {
		return false
	}
	if tr.Event == "phase" && (tr.Phase == "end_of_combat" || tr.Phase == "combat_end") {
		return true
	}
	if tr.Event == "end_of_combat" || tr.Event == "combat_end" {
		return true
	}
	return false
}

// ---------------------------------------------------------------------------
// Ninjutsu — CR §702.49 (legacy wrapper)
// ---------------------------------------------------------------------------

// CheckNinjutsu is the backward-compatible entry point. It delegates to
// CheckNinjutsuRefactored in ninja_sneak.go which uses the shared
// FindUnblockedAttacker / BounceUnblockedAttacker helpers.
//
// Deprecated: use CheckNinjutsuRefactored directly for new code.
func CheckNinjutsu(gs *GameState, attackerSeat int, attackers []*Permanent, blockerMap map[*Permanent][]*Permanent) []*Permanent {
	return CheckNinjutsuRefactored(gs, attackerSeat, attackers, blockerMap)
}

// removePermanentFromSlice removes a permanent from a slice by pointer.
func removePermanentFromSlice(slice []*Permanent, p *Permanent) []*Permanent {
	for i, x := range slice {
		if x == p {
			return append(slice[:i], slice[i+1:]...)
		}
	}
	return slice
}

// sidarKondoOnBattlefield returns true if any Sidar Kondo of Jamuraa is
// on a battlefield. Reads the flag set by the per_card ETB handler.
func sidarKondoOnBattlefield(gs *GameState) bool {
	if gs == nil || gs.Flags == nil || gs.Flags["sidar_kondo_active"] == 0 {
		return false
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p != nil && p.Card != nil && p.Card.DisplayName() == "Sidar Kondo of Jamuraa" {
				return true
			}
		}
	}
	return false
}

// MarkCowardsCantBlockWarriors stamps the shared "Cowards can't block
// Warriors" static markers for `perm` (Kargan Intimidator / Gornog the Red
// Reaper): a seat-flag fast-path gate plus the per-permanent grant flag that
// cowardBlockRestrictionActive scans for. Mirrors the Sidar Kondo flag wiring.
func MarkCowardsCantBlockWarriors(gs *GameState, perm *Permanent) {
	if gs == nil || perm == nil {
		return
	}
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags["cowards_cant_block_warriors"] = 1
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	perm.Flags["grants_cowards_cant_block_warriors"] = 1
}

// cowardBlockRestrictionActive re-verifies that a permanent granting the
// "Cowards can't block Warriors" static is still on a battlefield (the
// gs.Flags gate can outlive its source). Mirrors sidarKondoOnBattlefield.
func cowardBlockRestrictionActive(gs *GameState) bool {
	if gs == nil {
		return false
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p != nil && p.Flags != nil && p.Flags["grants_cowards_cant_block_warriors"] == 1 {
				return true
			}
		}
	}
	return false
}

// enforceGoadMustAttack adds any goaded creatures from `legal` that the
// Hat omitted from `chosen` back into the attacker set. CR §701.15
// requires the goaded creature to attack each combat if able; "able"
// here is satisfied by membership in `legal` (canAttack passed and the
// combat restriction lets it through). Returns the augmented list.
//
// Preserves order: chosen attackers first, then force-added goaded
// creatures in the order they appear in `legal`.
func enforceGoadMustAttack(gs *GameState, chosen, legal []*Permanent) []*Permanent {
	if gs == nil || len(legal) == 0 {
		return chosen
	}
	inChosen := make(map[*Permanent]struct{}, len(chosen))
	for _, p := range chosen {
		inChosen[p] = struct{}{}
	}
	out := chosen
	for _, p := range legal {
		if _, ok := inChosen[p]; ok {
			continue
		}
		if !MustAttackIfAble(gs, p) {
			continue
		}
		if len(opponentAttackRequirements(gs, p.Controller)) > 0 {
			legalDefenders := filterAttackUnlessDefenders(gs, p, gs.LivingOpponents(p.Controller))
			if len(freeRequirementDefenders(gs, p, legalDefenders)) == 0 {
				continue // CR 508.1d: no requirement to pay to attack
			}
			gs.LogEvent(Event{Kind: "attack_requirement_forced", Seat: p.Controller, Source: p.Card.DisplayName(), Details: map[string]interface{}{"rule": "508.1d", "reason": "must_attack_if_able"}})
			out = append(out, p)
			continue
		}
		gs.LogEvent(Event{
			Kind:   "goad_force_attack",
			Seat:   p.Controller,
			Source: p.Card.DisplayName(),
			Details: map[string]interface{}{
				"rule":   "701.15",
				"reason": "must_attack_if_able",
			},
		})
		out = append(out, p)
	}
	return out
}

// filterGoaderFromDefenders applies the §701.15 "attacks a player other
// than you if able" rider to a defender pool. Returns livingOpps minus
// the goader, unless filtering would empty the slice (the "if able"
// escape — if the goader is the only living opponent, the goaded
// creature is allowed to attack them).
//
// Non-goaded creatures pass through unchanged.
func filterGoaderFromDefenders(gs *GameState, perm *Permanent, livingOpps []int) []int {
	if gs == nil || perm == nil || len(livingOpps) == 0 {
		return livingOpps
	}
	if req := opponentAttackRequirements(gs, perm.Controller); len(req) > 0 {
		return opponentRequirementDefenders(gs, perm, livingOpps, req)
	}
	if !IsGoaded(perm, gs.Turn) {
		return livingOpps
	}
	// CR §701.15b — the goaded creature must attack a player other than ANY
	// player who goaded it, if able. Filter out every active goader; fall back
	// to the legacy single goader if no per-goader set was stamped.
	goaders := activeGoaders(perm, gs.Turn)
	if len(goaders) == 0 {
		if g, ok := GoadedBySeat(perm, gs.Turn); ok {
			goaders = []int{g}
		}
	}
	if len(goaders) == 0 {
		return livingOpps
	}
	isGoader := func(seat int) bool {
		for _, g := range goaders {
			if g == seat {
				return true
			}
		}
		return false
	}
	filtered := make([]int, 0, len(livingOpps))
	for _, opp := range livingOpps {
		if isGoader(opp) {
			continue
		}
		filtered = append(filtered, opp)
	}
	// "If able" escape: if filtering out all goaders leaves no legal defender,
	// the creature may attack a goader after all.
	if len(filtered) == 0 {
		return livingOpps
	}
	return filtered
}

// silentArbiterOnBattlefield returns true if any Silent Arbiter is on
// a battlefield. Reads the flag set by per_card ETB handler.
func silentArbiterOnBattlefield(gs *GameState) bool {
	if gs == nil || gs.Flags == nil || gs.Flags["silent_arbiter_active"] == 0 {
		return false
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p != nil && p.Card != nil && p.Card.DisplayName() == "Silent Arbiter" {
				return true
			}
		}
	}
	return false
}

// propagandaTaxFor returns the mana tax to attack a specific defending
// seat (Propaganda, Ghostly Prison, etc.). Scans the defender's
// battlefield for propaganda-type permanents.
func propagandaTaxFor(gs *GameState, defendingSeat int) int {
	if gs == nil || defendingSeat < 0 || defendingSeat >= len(gs.Seats) {
		return 0
	}
	seat := gs.Seats[defendingSeat]
	if seat == nil {
		return 0
	}
	tax := attackTaxUntilNextTurn(gs, defendingSeat)
	for _, p := range seat.Battlefield {
		tax += printedAttackTax(gs, p)
	}
	return tax
}
