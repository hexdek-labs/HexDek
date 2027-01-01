package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// spell_body_sentences.go — the later sentences of an instant or sorcery
// (#1293).
//
// The parser splits a multi-sentence spell into one Static per sentence:
//
//	Torrent of Souls   Static{tse: Reanimate}   Static{ctp_controls_buff}
//	Seed Spark         Static{tse: Destroy}     Static{if_intervening_tail: {G} spent → 2 Saprolings}
//	"Gain 3 life. Draw a card."  Static{tse: GainLife}  Static{tse: Draw}
//
// typedSpellBodyEffect returned the FIRST body only, so every later
// sentence was skipped: 1,659 of the 6,977 non-split instants/sorceries in
// the 2026-12 export carry a second typed_spell_effect, and 488 more
// sentences are if_intervening_tail gates. The same split on a
// permanent's triggered/activated ability is already resolved by
// continuation_statics.go; this is that rule for spells.
//
// What is added after the first body, in printed order:
//   - typed_spell_effect / spell_effect sentences (typed Effect, or a
//     promotable Modification body);
//   - if_intervening_tail sentences whose condition the engine can
//     actually evaluate (spellTailEvaluable). Others stay out, as before:
//     the handler assumes an unknown condition true, and turning ~450
//     unevaluable riders on unconditionally would be its own bug.
//
// Not touched: modal spells (bulleted modes, modal headers — the following
// statics are modes, not sentences), statics carrying their own Condition,
// and everything after a Triggered/Activated node (sentences there belong
// to that ability). A per_card OnResolve still replaces the whole body.

// spellBodyWithSentences returns the spell body: the first body (at index
// first) plus the following sentences. With nothing to add it returns
// firstEff unchanged.
func spellBodyWithSentences(ast *gameast.CardAST, first int, firstEff gameast.Effect) gameast.Effect {
	if ast == nil || first < 0 || first >= len(ast.Abilities) || spellHasModes(ast) {
		return firstEff
	}
	// An evaluable gate printed BEFORE the first body ("If {U}{B} was spent
	// to cast this spell, search ... . Return up to two ..." — Mythos of
	// Brokkos) is a sentence of the spell too (#1260).
	var items []gameast.Effect
	for j := 0; j < first; j++ {
		switch a := ast.Abilities[j].(type) {
		case *gameast.Keyword:
			if eff := spellKeywordSentence(a); eff != nil {
				items = append(items, eff)
			}
		case *gameast.Static:
			if a.Modification != nil && (a.Modification.ModKind == "if_intervening_tail" || leadingResidualSentence(a)) {
				if eff := spellSentenceEffect(a); eff != nil {
					items = append(items, eff)
				}
			}
			// A one-shot sentence printed before the typed body ("Creatures
			// you control get +0/+1 until end of turn. They get an
			// additional +0/+2 ... unless any player pays {2}." — Rhystic
			// Shield): the allowlisted bare spell-body kinds.
			if a.Modification != nil && a.Condition == nil && bareStaticSpellBodies[a.Modification.ModKind] &&
				!isSpellStatementTail(a) {
				items = append(items, &gameast.ModificationEffect{ModKind: a.Modification.ModKind, Args: a.Modification.Args})
			}
		case *gameast.Triggered, *gameast.Activated:
			items = nil
		}
	}
	items = append(items, firstEff)
	for j := first + 1; j < len(ast.Abilities); j++ {
		switch a := ast.Abilities[j].(type) {
		case *gameast.Keyword:
			if eff := spellKeywordSentence(a); eff != nil {
				items = append(items, eff)
			}
		case *gameast.Static:
			if bindDelayedRider(items, a) {
				continue // "… at the beginning of the next end step" (delayed_rider.go)
			}
			if eff := spellSentenceEffect(a); eff != nil {
				items = append(items, eff)
			}
		default:
			// A Triggered/Activated node: what follows is its text.
			j = len(ast.Abilities)
		}
	}
	if len(items) == 1 {
		return firstEff
	}
	return &gameast.Sequence{Items: items}
}

// spellKeywordSentence: a keyword action the parser split off as its own
// Keyword node is a sentence of the spell. "The Ring tempts you." on
// Ringsight, Soothing of Sméagol, Claim the Precious and ten more spells
// exported this way, and the spell never tempted (tape r3 g201 #1153, g206
// #563-#564). Other keywords on a spell (flashback, kicker, cycling ...)
// are not sentences and stay out.
func spellKeywordSentence(kw *gameast.Keyword) gameast.Effect {
	if kw == nil {
		return nil
	}
	name := strings.ToLower(strings.TrimSpace(kw.Name))
	switch name {
	case "the ring tempts you":
		return &gameast.ModificationEffect{ModKind: "ring_tempts"}
	}
	// Keyword actions written as their own sentence ("Surveil 2.",
	// "Investigate.", "Amass Orcs 2.", "Proliferate.", "Manifest the top
	// card of your library."): the shared keyword_action resolver.
	for _, ka := range spellKeywordActions {
		if name == ka || strings.HasPrefix(name, ka+" ") {
			raw := strings.ToLower(strings.TrimSpace(kw.Raw))
			if raw == "" {
				raw = name
			}
			return &gameast.ModificationEffect{ModKind: "keyword_action", Args: []interface{}{raw}}
		}
	}
	return nil
}

var spellKeywordActions = []string{"scry", "surveil", "investigate", "proliferate", "populate", "bolster", "amass", "manifest"}

// keywordOnlySpellBody is the body of an instant or sorcery whose every
// sentence is a keyword action (Soul Summons: "Manifest the top card of
// your library."), or nil.
func keywordOnlySpellBody(ast *gameast.CardAST) gameast.Effect {
	if ast == nil {
		return nil
	}
	var items []gameast.Effect
	for _, ab := range ast.Abilities {
		switch a := ab.(type) {
		case *gameast.Keyword:
			if eff := spellKeywordSentence(a); eff != nil {
				items = append(items, eff)
			}
		case *gameast.Static:
			if a.Modification != nil && (a.Modification.ModKind == "typed_spell_effect" || a.Modification.ModKind == "spell_effect") {
				return nil
			}
		case *gameast.Triggered, *gameast.Activated:
			return nil
		}
	}
	switch len(items) {
	case 0:
		return nil
	case 1:
		return items[0]
	}
	return &gameast.Sequence{Items: items}
}

// spellSentenceEffect converts one later sentence into an effect, or nil
// when it is not a sentence of the spell body.
func spellSentenceEffect(st *gameast.Static) gameast.Effect {
	if eff := remainsExiledStaticEffect(st); eff != nil {
		return eff // #1190
	}
	if eff := itsControllerLifeEffect(st); eff != nil {
		return eff // "Its controller gains 4 life" (its_controller_life.go)
	}
	if eff := clashWinTailEffect(st); eff != nil {
		return eff // "Clash with an opponent. If you win, ..." (clash_if_you_win.go)
	}
	if eff := pronounQuotedGrantEffect(st); eff != nil {
		return eff // "It has 'Sacrifice this token: Add {C}.'" (pronoun_quoted_grant.go)
	}
	if eff := chainControllerEffect(st); eff != nil {
		return eff // "Its controller creates a 3/3 Ape" (chain_controller_clause.go)
	}
	// "For each blue instant card revealed this way, that player discards
	// that card unless they pay 4 life" after Sirocco's reveal
	// (for_each_unless_rider.go); the exporter also files the rider as the
	// static's for_each condition.
	if st != nil && st.Modification != nil && st.Modification.ModKind == "for_each_rider" && len(st.Modification.Args) >= 2 &&
		reForEachUnless.MatchString(strings.TrimRight(strings.ToLower(strings.TrimSpace(modArgString(st.Modification.Args, 1))), ". ")) {
		return &gameast.ModificationEffect{ModKind: st.Modification.ModKind, Args: st.Modification.Args}
	}
	if st == nil || st.Modification == nil || st.Condition != nil {
		return nil
	}
	m := st.Modification
	// #1260 — Torrent of Souls' "creatures target player controls get
	// +2/+0 and gain haste until end of turn if {R} was spent" (no args).
	if m.ModKind == "ctp_controls_buff" {
		if eff := ctpControlsBuffEffect(st.Raw); eff != nil {
			return gateSpentClause(eff, st.Raw)
		}
		return nil
	}
	if eff := pronounCombatPreventionEffect(st); eff != nil {
		return eff
	}
	if m.ModKind == "pronoun_stun" {
		// "Tap target creature. It doesn't untap during its
		// controller's next untap step." (Sleep of the Dead, Rush of
		// Ice, Ojutai's Breath ...)
		return &gameast.ModificationEffect{ModKind: "pronoun_stun"}
	}
	// "After this main phase, there is an additional combat phase followed
	// by an additional main phase." (Relentless Assault, Seize the Day;
	// extra_combat_sentence.go).
	if eff := extraCombatSentenceEffect(st); eff != nil {
		return eff
	}
	if len(m.Args) == 0 {
		return nil
	}
	switch m.ModKind {
	case "typed_spell_effect", "spell_effect":
		if eff := textSpellSentence(st); eff != nil {
			return eff // "~ deals 2 damage divided as you choose ..." (stack.go)
		}
		switch a := m.Args[0].(type) {
		case gameast.Effect:
			if a == nil {
				return nil
			}
			return gateSpentClause(massBuffSpellBody(a, st.Raw), st.Raw)
		case *gameast.Modification:
			if a != nil && a.ModKind != "" && promotableSpellBodyKind(a.ModKind) {
				return gateSpentClause(&gameast.ModificationEffect{ModKind: a.ModKind, Args: a.Args}, st.Raw)
			}
		}
	case "parsed_tail", "opp_cant_cast":
		// "Players can't cast creature or planeswalker spells until the
		// end of your next turn." after Single Combat's first sentence
		// (cast_ban.go). Other parsed_tail sentences stay out.
		if txt, ok := m.Args[0].(string); ok && (m.ModKind == "opp_cant_cast" || strings.Contains(txt, "can't cast")) {
			return &gameast.ModificationEffect{ModKind: m.ModKind, Args: m.Args}
		}
	case "chain_controller_may":
		// "Its controller may search their library for a basic land
		// card ..." (Assassin's Trophy, Erode; chain_controller_basic_search.go).
		if chainControllerBasicSearchArgs(m.ModKind, m.Args) {
			return &gameast.ModificationEffect{ModKind: m.ModKind, Args: m.Args}
		}
	case "winnowing":
		return &gameast.ModificationEffect{ModKind: m.ModKind}
	case "chain_possessive_controller":
		// #1322: "That creature's controller creates a 3/3 green Frog
		// Lizard creature token." (Rapid Hybridization)
		return &gameast.ModificationEffect{ModKind: m.ModKind, Args: m.Args}
	case "if_intervening_tail":
		if spellTailEvaluable(m.Args[0]) {
			return &gameast.ModificationEffect{ModKind: m.ModKind, Args: m.Args}
		}
		// "If you control a Wizard, draw a card" (if_tail_decidable.go).
		if eff := abilityIfTailEffect(st); eff != nil {
			return eff
		}
	}
	return nil
}

// spellTailEvaluable: the tail's condition is one interveningTailAllows can
// decide for a resolving spell (castModeSatisfied's known modes).
func spellTailEvaluable(cond interface{}) bool {
	if _, ok := spentColorsTailCondition(cond); ok {
		return true // #1260
	}
	if isPrevActionResponseTail(cond) {
		return true // "if they do" after a counter-unless (counter_unless_riders.go)
	}
	if _, ok := controlsTypeTailCondition(cond); ok {
		return true // Unlicensed Disintegration (tape r10 g905)
	}
	if _, ok := cardTypeCheckArg(cond); ok {
		return true // Flare of Faith "if it's a Human" (tape r12 g1102)
	}
	if _, ok := targetMVTailCondition(cond); ok {
		return true // Seedship Impact (tape r11 g1003)
	}
	mode, ok := castModeConditionArg(cond)
	if !ok {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "kicked", "bargained", "madness_cost_paid", "surge_cost_paid",
		"from_graveyard", "from_exile", "from_hand":
		return true
	}
	return false
}

// spellHasModes: bulleted modes or a modal header anywhere on the card.
func spellHasModes(ast *gameast.CardAST) bool {
	for _, ab := range ast.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok {
			continue
		}
		raw := strings.TrimSpace(st.Raw)
		if strings.HasPrefix(raw, "•") || strings.HasPrefix(raw, "- ") {
			return true
		}
		if st.Modification == nil {
			continue
		}
		if strings.HasPrefix(st.Modification.ModKind, "modal") || strings.Contains(st.Modification.ModKind, "spree") {
			return true
		}
		if len(st.Modification.Args) > 0 {
			if inner, ok := st.Modification.Args[0].(*gameast.Modification); ok && inner != nil &&
				(strings.HasPrefix(inner.ModKind, "modal") || strings.Contains(inner.ModKind, "spree")) {
				return true
			}
			if eff, ok := st.Modification.Args[0].(gameast.Effect); ok && isModalHeaderEffect(eff) {
				return true
			}
		}
	}
	return false
}

// leadingResidualSentence: a spell sentence printed before the first typed
// body that the exporter kept as a residual ("Sacrifice any number of
// permanents. You gain 2 life for each permanent sacrificed this way" —
// Renounce; the typed second sentence used to resolve alone, with nothing
// sacrificed).
func leadingResidualSentence(st *gameast.Static) bool {
	m := st.Modification
	if m == nil || (m.ModKind != "typed_spell_effect" && m.ModKind != "spell_effect") || len(m.Args) == 0 {
		return false
	}
	inner, ok := m.Args[0].(*gameast.Modification)
	return ok && inner != nil && inner.ModKind != "" && promotableSpellBodyKind(inner.ModKind)
}

// isSpellStatementTail: a parsed_tail that states something about the
// spell rather than doing something ("This spell can't be copied",
// "Ghostfire is colorless", "Choose one ...", an ability word header).
func isSpellStatementTail(a *gameast.Static) bool {
	if a.Modification.ModKind != "parsed_tail" {
		return false
	}
	t := strings.ToLower(strings.TrimSpace(modArgString(a.Modification.Args, 0)))
	for _, p := range []string{"this spell", "~ is ", "~ can't", "choose ", "as an additional cost", "descend", "if "} {
		if strings.HasPrefix(t, p) {
			return true
		}
	}
	return strings.Contains(t, " — ")
}
