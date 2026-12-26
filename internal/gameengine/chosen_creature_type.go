package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// chosen_creature_type.go — the "choose a creature type" primitive (#1123).
//
// "As this enters, choose a creature type" + a later "... of the chosen
// type" reader is one mechanic shared by the type-choosing lands (Cavern
// of Souls, Unclaimed Territory, Secluded Courtyard) and the tribal
// payoffs (Patchwork Banner, Urza's Incubator, Vanquisher's Banner,
// Metallic Mimic, Adaptive Automaton, Door of Destinies, ...). Before
// this file the parser's `choose_creature_type_typed` node fell through
// resolveModificationEffect's default (a parser_gap on every resolution)
// and the legacy `choose_type` case picked a random type, logged it, and
// stored it nowhere. No reader could consult the choice, so every
// "of the chosen type" clause was inert.
//
// The choice now lives on Permanent.ChosenCreatureType:
//   - ApplyAsEntersChooseCreatureType makes the choice as the permanent
//     enters (the "As ~ enters" replacement shape), on both the cast path
//     and the non-cast ETB path, BEFORE its statics register and before
//     any ETB trigger reads it.
//   - The resolve case for `choose_creature_type_typed` / `choose_type`
//     keeps an existing choice (the etb_as trigger still goes on the
//     stack via the etb alias) and chooses only when none was made yet
//     ("When this enters, choose a creature type" — Selfless Safewright).
//   - Readers (layers.go / cost_modifiers.go) read the field dynamically
//     inside their ApplyFn / scan, so a choice made after registration is
//     still honored.

// creatureTypeSkipWords are type-line words that are never creature
// subtypes (card types, supertypes, and engine bookkeeping tags).
var creatureTypeSkipWords = map[string]bool{
	"creature": true, "legendary": true, "token": true, "artifact": true,
	"enchantment": true, "land": true, "instant": true, "sorcery": true,
	"planeswalker": true, "battle": true, "kindred": true, "tribal": true,
	"snow": true, "basic": true, "world": true, "ongoing": true,
	"face_down": true, "": true,
}

// cardCreatureSubtypes returns the lowercase creature subtypes printed on a
// creature (or kindred) card, from its type line when present, else from
// Card.Types. Returns nil for non-creature, non-kindred cards.
func cardCreatureSubtypes(c *Card) []string {
	if c == nil {
		return nil
	}
	tl := strings.ToLower(c.TypeLine)
	isCreature := strings.Contains(tl, "creature") || strings.Contains(tl, "kindred") || strings.Contains(tl, "tribal")
	if !isCreature {
		for _, t := range c.Types {
			lt := strings.ToLower(t)
			if lt == "creature" || lt == "kindred" || lt == "tribal" {
				isCreature = true
				break
			}
		}
	}
	if !isCreature {
		return nil
	}
	var out []string
	if i := strings.Index(tl, "—"); i >= 0 {
		rest := tl[i+len("—"):]
		// A DFC type line carries " // " between faces; keep the front.
		if j := strings.Index(rest, "//"); j >= 0 {
			rest = rest[:j]
		}
		for _, w := range strings.Fields(rest) {
			if !creatureTypeSkipWords[w] {
				out = append(out, w)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	for _, t := range c.Types {
		lt := strings.ToLower(t)
		if creatureTypeSkipWords[lt] || strings.Contains(lt, ":") || strings.Contains(lt, " ") {
			continue
		}
		out = append(out, lt)
	}
	return out
}

// ChooseCreatureTypeForSeat picks the creature type a seat names for a
// "choose a creature type" effect: the most common creature subtype among
// the creature cards the seat has access to (battlefield, command zone,
// hand, library, graveyard). Ties break on first appearance in that scan
// order, so the result is deterministic (no map-iteration dependence —
// the Morophon flake class). Falls back to "human" when the seat has no
// typed creatures at all.
func ChooseCreatureTypeForSeat(gs *GameState, seatIdx int) string {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return "human"
	}
	seat := gs.Seats[seatIdx]
	counts := map[string]int{}
	var order []string
	bump := func(c *Card, weight int) {
		for _, st := range cardCreatureSubtypes(c) {
			if _, ok := counts[st]; !ok {
				order = append(order, st)
			}
			counts[st] += weight
		}
	}
	// Permanents already in play and the commander count double: they are
	// the cards the payoff will actually touch soonest.
	for _, p := range seat.Battlefield {
		if p != nil && p.Card != nil && !p.IsToken() {
			bump(p.Card, 2)
		}
	}
	for _, c := range seat.CommandZone {
		bump(c, 2)
	}
	for _, c := range seat.Hand {
		bump(c, 1)
	}
	for _, c := range seat.Library {
		bump(c, 1)
	}
	for _, c := range seat.Graveyard {
		bump(c, 1)
	}
	best, bestN := "", 0
	for _, t := range order {
		if counts[t] > bestN {
			best, bestN = t, counts[t]
		}
	}
	if best == "" {
		return "human"
	}
	return best
}

// SetChosenCreatureType records a creature-type choice on a permanent and
// logs it. Invalidates the characteristics cache: chosen-type statics read
// the field inside their ApplyFn.
func SetChosenCreatureType(gs *GameState, perm *Permanent, creatureType string) {
	if perm == nil || creatureType == "" {
		return
	}
	perm.ChosenCreatureType = strings.ToLower(creatureType)
	if gs == nil {
		return
	}
	gs.InvalidateCharacteristicsCache()
	gs.LogEvent(Event{
		Kind:   "choose_type",
		Seat:   perm.Controller,
		Source: sourceName(perm),
		Details: map[string]interface{}{
			"chosen_type": perm.ChosenCreatureType,
		},
	})
}

// isChooseCreatureTypeKind reports whether a Modification kind is the
// parser's "choose a creature type" node.
func isChooseCreatureTypeKind(kind string) bool {
	return kind == "choose_creature_type_typed" || kind == "choose_type"
}

// hasAsEntersChooseCreatureType reports whether the card carries an
// "As this enters, choose a creature type" ability (etb_as trigger shape).
func hasAsEntersChooseCreatureType(ast *gameast.CardAST) bool {
	if ast == nil {
		return false
	}
	for _, ab := range ast.Abilities {
		trig, ok := ab.(*gameast.Triggered)
		if !ok || trig.Trigger.Event != "etb_as" {
			continue
		}
		if me, ok := trig.Effect.(*gameast.ModificationEffect); ok && isChooseCreatureTypeKind(me.ModKind) {
			return true
		}
	}
	return false
}

// ApplyAsEntersChooseCreatureType makes the "As this enters, choose a
// creature type" choice as the permanent enters, so its statics and any
// ETB trigger see the type from the first moment it is on the
// battlefield. Idempotent: an existing choice is kept.
func ApplyAsEntersChooseCreatureType(gs *GameState, perm *Permanent) {
	if perm == nil || perm.Card == nil || perm.ChosenCreatureType != "" {
		return
	}
	if !hasAsEntersChooseCreatureType(perm.Card.AST) {
		return
	}
	SetChosenCreatureType(gs, perm, ChooseCreatureTypeForSeat(gs, perm.Controller))
}

// resolveChooseCreatureType is the resolve-time case for the parser's
// choose-a-creature-type node. An as-enters choice already made is kept;
// otherwise ("When this enters, choose a creature type") choose now.
func resolveChooseCreatureType(gs *GameState, src *Permanent) {
	if src == nil {
		// A spell with no permanent source: nothing can read the choice
		// later, but log it so the resolution is visible.
		gs.LogEvent(Event{Kind: "choose_type", Details: map[string]interface{}{
			"chosen_type": ChooseCreatureTypeForSeat(gs, gs.Active),
		}})
		return
	}
	if src.ChosenCreatureType != "" {
		return
	}
	SetChosenCreatureType(gs, src, ChooseCreatureTypeForSeat(gs, controllerSeat(src)))
}

// permHasCreatureType is the chosen-type membership test for a permanent:
// its printed subtypes, any layer-4 grant already applied to the
// in-progress chars (CR 613.8 dependency, same as the tribal lords), or
// changeling (every creature type).
func permHasCreatureType(perm *Permanent, chars *Characteristics, creatureType string) bool {
	if perm == nil || creatureType == "" {
		return false
	}
	if charsHaveSubtype(chars, creatureType) {
		return true
	}
	if cardHasCreatureType(perm.Card, creatureType) {
		return true
	}
	if chars != nil {
		for _, kw := range chars.Keywords {
			if strings.EqualFold(kw, "changeling") {
				return true
			}
		}
	}
	return false
}

// cardHasCreatureType reports whether a card (in any zone, e.g. a spell
// being cast) is the given creature type: printed subtype or changeling.
func cardHasCreatureType(c *Card, creatureType string) bool {
	if c == nil || creatureType == "" {
		return false
	}
	want := strings.ToLower(creatureType)
	for _, st := range cardCreatureSubtypes(c) {
		if st == want {
			return true
		}
	}
	return cardHasKeyword(c, "changeling")
}

// chosenTypeScalingCounter returns the counter kind for "+X/+Y for each
// <kind> counter on this <permanent>" anthems (Door of Destinies, Banner
// of Kinship), or "" for a flat anthem.
func chosenTypeScalingCounter(raw string) string {
	r := strings.ToLower(raw)
	i := strings.Index(r, "for each ")
	if i < 0 {
		return ""
	}
	rest := r[i+len("for each "):]
	j := strings.Index(rest, " counter on ")
	if j <= 0 {
		return ""
	}
	return strings.TrimSpace(rest[:j])
}

// chosenTypeGrantedKeywords parses the "... and have first strike and
// trample" tail of a chosen-type anthem (Chronicle of Victory) or the
// "creatures of the chosen type have fear" grant (Cover of Darkness).
func chosenTypeGrantedKeywords(raw string) []string {
	r := strings.ToLower(raw)
	i := strings.Index(r, " have ")
	if i < 0 {
		return nil
	}
	tail := r[i+len(" have "):]
	if k := strings.IndexAny(tail, ".\n;("); k >= 0 {
		tail = tail[:k]
	}
	tail = strings.ReplaceAll(tail, " and ", ",")
	var kws []string
	seen := map[string]bool{}
	for _, part := range strings.Split(tail, ",") {
		kw := strings.TrimSpace(part)
		if grantableKeywordVocab[kw] && !seen[kw] {
			seen[kw] = true
			kws = append(kws, kw)
		}
	}
	return kws
}

// registerChosenTypeAnthem registers "[Other] creatures you control of the
// chosen type get +X/+Y [for each <kind> counter on this] [and have
// <keywords>]" (anthem_chosen / tribal_anthem_chosen). The chosen type is
// read from src at apply time.
func registerChosenTypeAnthem(gs *GameState, src *Permanent, pow, tough int, other bool, raw, disc string) {
	scaleKind := chosenTypeScalingCounter(raw)
	pred := func(_ *GameState, t *Permanent) bool {
		if t == nil || t.Controller != src.Controller {
			return false
		}
		return !other || t != src
	}
	if pow != 0 || tough != 0 {
		applyFn := func(_ *GameState, perm *Permanent, chars *Characteristics) {
			if !charsHaveType(chars.Types, "creature") {
				return
			}
			if !permHasCreatureType(perm, chars, src.ChosenCreatureType) {
				return
			}
			mult := 1
			if scaleKind != "" {
				mult = src.Counters[scaleKind]
			}
			chars.Power += pow * mult
			chars.Toughness += tough * mult
		}
		gs.RegisterContinuousEffect(&ContinuousEffect{
			Layer: LayerPT, Sublayer: "c",
			Timestamp:      src.Timestamp,
			SourcePerm:     src,
			SourceCardName: src.Card.DisplayName(),
			ControllerSeat: src.Controller,
			HandlerID:      layerHandlerKey(disc, src),
			Predicate:      pred,
			ApplyFn:        applyFn,
		})
	}
	for _, kw := range chosenTypeGrantedKeywords(raw) {
		registerChosenTypeKeywordGrant(gs, src, kw, disc+"-kw-"+kw, pred)
	}
}

// registerChosenTypeKeywordGrant is the layer-6 keyword grant gated on the
// source's chosen creature type.
func registerChosenTypeKeywordGrant(gs *GameState, src *Permanent, kw, disc string, pred func(*GameState, *Permanent) bool) {
	applyFn := func(_ *GameState, perm *Permanent, chars *Characteristics) {
		if !charsHaveType(chars.Types, "creature") {
			return
		}
		if !permHasCreatureType(perm, chars, src.ChosenCreatureType) {
			return
		}
		for _, existing := range chars.Keywords {
			if strings.EqualFold(existing, kw) {
				return
			}
		}
		chars.Keywords = append(chars.Keywords, kw)
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer:          LayerAbility,
		Timestamp:      src.Timestamp,
		SourcePerm:     src,
		SourceCardName: src.Card.DisplayName(),
		ControllerSeat: src.Controller,
		HandlerID:      layerHandlerKey(disc, src),
		Predicate:      pred,
		ApplyFn:        applyFn,
	})
}

// registerChosenTypeAdded registers the layer-4 "[this creature | creatures
// you control] [is | are] the chosen type in addition to [its | their]
// other types" effect.
func registerChosenTypeAdded(gs *GameState, src *Permanent, selfOnly bool, disc string) {
	pred := func(_ *GameState, t *Permanent) bool {
		if selfOnly {
			return t == src
		}
		return t != nil && t.Controller == src.Controller
	}
	applyFn := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		ct := src.ChosenCreatureType
		if ct == "" || !charsHaveType(chars.Types, "creature") {
			return
		}
		for _, s := range chars.Subtypes {
			if strings.EqualFold(s, ct) {
				return
			}
		}
		chars.Subtypes = append(chars.Subtypes, ct)
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer:          LayerType,
		Timestamp:      src.Timestamp,
		SourcePerm:     src,
		SourceCardName: src.Card.DisplayName(),
		ControllerSeat: src.Controller,
		HandlerID:      layerHandlerKey(disc, src),
		Predicate:      pred,
		ApplyFn:        applyFn,
	})
}

// registerChosenTypeStatic handles the chosen-type static shapes in
// registerASTStaticEffects. Returns true when it recognized the static.
// Runs BEFORE the layer gate: the parser leaves `layer` null on most of
// these (anthem_chosen, parsed_tail).
func registerChosenTypeStatic(gs *GameState, p *Permanent, st *gameast.Static) bool {
	if st == nil || st.Modification == nil {
		return false
	}
	mod := st.Modification
	raw := strings.ToLower(st.Raw)
	switch mod.ModKind {
	case "anthem_chosen":
		pow, tough := extractPT(mod.Args, 1, 1)
		registerChosenTypeAnthem(gs, p, pow, tough, false, raw, "ast-anthem-chosen")
		return true
	case "tribal_anthem_chosen":
		pow, tough := extractPT(mod.Args, 1, 1)
		registerChosenTypeAnthem(gs, p, pow, tough, true, raw, "ast-tribal-anthem-chosen")
		return true
	case "chosen_type_added":
		registerChosenTypeAdded(gs, p, true, "ast-chosen-type-added")
		return true
	case "parsed_tail":
		if !strings.Contains(raw, "chosen type") {
			return false
		}
		txt := raw
		if len(mod.Args) > 0 {
			if s, ok := mod.Args[0].(string); ok && s != "" {
				txt = strings.ToLower(s)
			}
		}
		switch {
		case strings.HasPrefix(txt, "creatures you control are the chosen type in addition to their other types"):
			// Arcane Adaptation / Leyline of Transformation (battlefield
			// half; the off-battlefield "same is true" rider is separate).
			registerChosenTypeAdded(gs, p, false, "ast-chosen-type-added-yours")
			return true
		case strings.HasPrefix(txt, "creatures of the chosen type have "):
			// Cover of Darkness — every creature of the type, any controller.
			for _, kw := range chosenTypeGrantedKeywords(txt) {
				registerChosenTypeKeywordGrant(gs, p, kw, "ast-chosen-type-kw-"+kw,
					func(_ *GameState, t *Permanent) bool { return t != nil })
			}
			return true
		}
	}
	return false
}

// appendChosenTypeCostReduce applies `cost_reduction_chosen` statics on a
// battlefield permanent to a spell being cast:
//
//	Urza's Incubator — "Creature spells of the chosen type cost {2} less
//	                    to cast." (every player's creature spells)
//	Gathering Stone  — "Spells you cast of the chosen type cost {1} less
//	                    to cast." (its controller only)
func appendChosenTypeCostReduce(mods []CostModifier, card *Card, perm *Permanent, seatIdx int) []CostModifier {
	if perm == nil || perm.Card == nil || perm.Card.AST == nil || perm.ChosenCreatureType == "" {
		return mods
	}
	for _, ab := range perm.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "cost_reduction_chosen" {
			continue
		}
		amt := 0
		if len(st.Modification.Args) > 0 {
			if n, ok := asIntLayer(st.Modification.Args[0]); ok {
				amt = n
			}
		}
		if amt <= 0 {
			continue
		}
		raw := strings.ToLower(st.Raw)
		if strings.Contains(raw, "you cast") && perm.Controller != seatIdx {
			continue
		}
		if strings.Contains(raw, "creature spells") && !cardHasTypeInZone(card, "stack", "creature") {
			continue
		}
		if !CardIsCreatureType(card, perm.ChosenCreatureType) {
			continue
		}
		mods = append(mods, CostModifier{
			Kind:   CostModReduction,
			Amount: amt,
			Source: perm.Card.DisplayName(),
		})
	}
	return mods
}

// CardIsCreatureType is the exported spell-side membership test for
// "a spell of the chosen type" readers in per_card: printed creature
// subtype (creature or kindred card) or changeling.
func CardIsCreatureType(c *Card, creatureType string) bool {
	return CardHasCreatureSubtypeInZone(c, "stack", creatureType)
}

// PermanentIsCreatureType is the exported battlefield membership test,
// layer-aware (a layer-4 grant such as Arcane Adaptation counts).
func PermanentIsCreatureType(gs *GameState, perm *Permanent, creatureType string) bool {
	if perm == nil || creatureType == "" {
		return false
	}
	var chars *Characteristics
	if gs != nil {
		chars = GetEffectiveCharacteristics(gs, perm)
	}
	return permHasCreatureType(perm, chars, creatureType)
}

// isAsEntersChoiceMadeOnEntry: an "As this enters, choose a creature type"
// or "choose a card name" node, which ApplyAsEntersChooseCreatureType /
// ApplyAsEntersChooseCardName resolve as the permanent enters.
func isAsEntersChoiceMadeOnEntry(trig *gameast.Triggered) bool {
	if trig == nil || trig.Trigger.Event != "etb_as" {
		return false
	}
	me, ok := trig.Effect.(*gameast.ModificationEffect)
	return ok && (isChooseCreatureTypeKind(me.ModKind) || me.ModKind == "choose_card_name_typed")
}
