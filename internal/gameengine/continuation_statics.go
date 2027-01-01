package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// continuation_statics.go — the later sentences of a triggered or
// activated ability.
//
// The parser frequently splits a multi-sentence ability: the first
// sentence becomes the Triggered/Activated node's effect, and each further
// sentence becomes its OWN top-level Static whose modification is
// typed_spell_effect:
//
//	Faerie Formation   Activated{… create a 1/1 Faerie}   Static{tse: Draw}
//	Crowd of True Believers  Triggered{…}                  Static{tse: GainLife}
//	Professional Face-Breaker Triggered{exile top card}    Static{tse: may_play_exiled}
//
// A Static on a permanent is only ever registered as a continuous effect,
// and typed_spell_effect is not a continuous kind, so those sentences
// never happened (~1,100 corpus nodes: draws, life gain, tutors, counters,
// untaps, token makers, "you may play that card this turn" …). A spell
// effect sentence printed on a permanent can only belong to one of its
// triggered/activated abilities, so the run of typed_spell_effect Statics
// that directly follows an ability is resolved as part of that ability.
// Modal bullets ("• …") are not continuations (they are modes) and stop
// the run, as does any other ability.

// continuationEffects returns the effects of the typed_spell_effect
// Statics directly following abilities[idx].
func continuationEffects(ast *gameast.CardAST, idx int) []gameast.Effect {
	if ast == nil || idx < 0 || idx >= len(ast.Abilities) {
		return nil
	}
	// A modal header's following statics are its MODES, not a second
	// sentence (modal_header.go chooses among them).
	switch a := ast.Abilities[idx].(type) {
	case *gameast.Triggered:
		if isModalHeaderEffect(a.Effect) {
			return nil
		}
	case *gameast.Activated:
		if isModalHeaderEffect(a.Effect) {
			return nil
		}
	}
	var out []gameast.Effect
	for j := idx + 1; j < len(ast.Abilities); j++ {
		st, ok := ast.Abilities[j].(*gameast.Static)
		if ok {
			// "… at the beginning of the next end step" defers the
			// sentence before it (delayed_rider.go).
			if bindDelayedRider(out, st) {
				continue
			}
			if eff := remainsExiledStaticEffect(st); eff != nil {
				out = append(out, eff)
				continue
			}
			// "Prevent all combat damage that would be dealt to and dealt
			// by that creature this turn" (Maze of Ith;
			// pronoun_combat_prevention.go).
			if eff := pronounCombatPreventionEffect(st); eff != nil {
				out = append(out, eff)
				continue
			}
			// "After this main phase, there is an additional combat phase
			// ..." (Aggravated Assault; extra_combat_sentence.go).
			if eff := extraCombatSentenceEffect(st); eff != nil {
				out = append(out, eff)
				continue
			}
			// "Its controller gains/loses N life" (its_controller_life.go).
			if eff := itsControllerLifeEffect(st); eff != nil {
				out = append(out, eff)
				continue
			}
			// "It doesn't untap during its controller's next untap step"
			// (Frost Titan, Junk Winder, Tamiyo): the thing the ability
			// just tapped.
			if st.Modification != nil && st.Modification.ModKind == "pronoun_stun" && st.Condition == nil {
				out = append(out, &gameast.ModificationEffect{ModKind: "pronoun_stun"})
				continue
			}
			// "If you can't, sacrifice this artifact" / "If the player
			// doesn't, ..." / "If you do, ..." after the ability's action
			// (prior_action_tail.go): decided by whether that action
			// happened.
			// "If you win, ..." after "clash with an opponent"
			// (clash_if_you_win.go).
			if eff := clashWinTailEffect(st); eff != nil {
				out = append(out, eff)
				continue
			}
			// "If both targets are still legal as this ability resolves,
			// ..." (Goblin Welder; both_targets_tail.go).
			if eff := bothTargetsTailEffect(st); eff != nil {
				out = append(out, eff)
				continue
			}
			if st.Modification != nil && st.Modification.ModKind == "if_intervening_tail" && st.Condition == nil &&
				len(st.Modification.Args) >= 2 {
				if _, affirm, ok := prevActionResponseArg(st.Modification.Args[0]); ok {
					if body, _ := st.Modification.Args[1].(string); body != "" {
						out = append(out, &gameast.ModificationEffect{ModKind: priorActionTailKind, Args: []interface{}{affirm, body}})
						continue
					}
				}
			}
			// "If it was a creature card, create a 1/1 ... token"
			// (General's Enforcer; card_type_check_tail.go).
			if st.Modification != nil && st.Modification.ModKind == "if_intervening_tail" && st.Condition == nil &&
				len(st.Modification.Args) >= 2 {
				if _, ok := cardTypeCheckArg(st.Modification.Args[0]); ok {
					out = append(out, &gameast.ModificationEffect{ModKind: st.Modification.ModKind, Args: st.Modification.Args})
					continue
				}
				// "If the result is 12, ..." after "roll a d12" (Sword of
				// Hours; roll_result_gate.go).
				if c, ok := st.Modification.Args[0].(string); ok && isRollResultCondition(c) {
					out = append(out, &gameast.ModificationEffect{ModKind: st.Modification.ModKind, Args: st.Modification.Args})
					continue
				}
			}
			// "If you control an Angel, you gain 5 life" (Scroll of
			// Avacyn): a condition answered from the board
			// (if_tail_decidable.go).
			if eff := abilityIfTailEffect(st); eff != nil {
				out = append(out, eff)
				continue
			}
			// "Its controller may search their library for a basic land
			// card ..." (Ghost Quarter; chain_controller_basic_search.go).
			if st.Modification != nil && st.Condition == nil &&
				chainControllerBasicSearchArgs(st.Modification.ModKind, st.Modification.Args) {
				out = append(out, &gameast.ModificationEffect{ModKind: st.Modification.ModKind, Args: st.Modification.Args})
				continue
			}
			// "You may put a land card from among them into your hand"
			// after a reveal (Satyr Wayfinder; reveal_land_pick.go).
			if st.Modification != nil && st.Modification.ModKind == "fetch_land_tail" && st.Condition == nil &&
				revealLandPickRaw(st.Raw) {
				out = append(out, &gameast.ModificationEffect{ModKind: revealLandPickKind, Args: []interface{}{st.Raw}})
				continue
			}
			// "Transform Arlinn Kord." after "0: Create a 2/2 green Wolf
			// creature token." (tape r14 g1303 #1381, g1305 #1375: the Wolf
			// was made and Arlinn never transformed).
			if st.Modification != nil && st.Modification.ModKind == "transform_self" && st.Condition == nil &&
				len(st.Modification.Args) == 0 {
				if lr := strings.ToLower(strings.TrimSpace(st.Raw)); lr == "transform ~" || strings.HasPrefix(lr, "transform this ") {
					out = append(out, &gameast.ModificationEffect{ModKind: "transform_self"})
					continue
				}
			}
			// "It has 'Sacrifice this token: Add {C}.'" after a token
			// maker (pronoun_quoted_grant.go).
			if eff := pronounQuotedGrantEffect(st); eff != nil {
				out = append(out, eff)
				continue
			}
			// #1322: "That creature's controller gains life equal to its
			// power" (Solitude) continues the ability before it.
			if st.Modification != nil && st.Modification.ModKind == "chain_possessive_controller" && st.Condition == nil {
				out = append(out, &gameast.ModificationEffect{ModKind: st.Modification.ModKind, Args: st.Modification.Args})
				continue
			}
			// "Its controller creates a 3/3 Ape" / "discards a card"
			// (chain_controller_clause.go).
			if eff := chainControllerEffect(st); eff != nil {
				out = append(out, eff)
				continue
			}
		}
		if !ok || st.Modification == nil || st.Modification.ModKind != "typed_spell_effect" ||
			len(st.Modification.Args) == 0 || st.Condition != nil {
			break
		}
		raw := strings.TrimSpace(st.Raw)
		if strings.HasPrefix(raw, "•") || strings.HasPrefix(raw, "- ") {
			break
		}
		// "Assassins, Mercenaries, and Rogues you control have deathtouch
		// and '...'" (Mari, the Killing Quill) is a static grant, not a
		// later sentence of the trigger before it: running it as one made
		// two Treasures every time that trigger resolved.
		if lr := strings.ToLower(raw); (strings.Contains(lr, " you control have ") || strings.Contains(lr, " you control has ")) &&
			!strings.Contains(lr, "until end of turn") {
			break
		}
		switch a := st.Modification.Args[0].(type) {
		case gameast.Effect:
			out = append(out, a)
		case *gameast.Modification:
			if a != nil && a.ModKind != "" && promotableSpellBodyKind(a.ModKind) {
				out = append(out, &gameast.ModificationEffect{ModKind: a.ModKind, Args: a.Args})
			}
		}
	}
	return out
}

// abilityIndex returns the index of ab in the card's AST, or -1.
func abilityIndex(ast *gameast.CardAST, ab gameast.Ability) int {
	if ast == nil || ab == nil {
		return -1
	}
	for i, a := range ast.Abilities {
		if a == ab {
			return i
		}
		// An ability-word trigger lives inside its Static wrapper
		// (unwrapAbilityWordTriggered); its later sentences follow the
		// wrapper.
		if st, ok := a.(*gameast.Static); ok && st.Modification != nil &&
			st.Modification.ModKind == "ability_word" && len(st.Modification.Args) >= 3 {
			if inner, ok := st.Modification.Args[2].(*gameast.Triggered); ok && gameast.Ability(inner) == ab {
				return i
			}
		}
	}
	return -1
}

// resolveContinuations resolves the continuation sentences of the ability
// at idx on src's card.
func resolveContinuations(gs *GameState, src *Permanent, idx int) {
	if gs == nil || src == nil || src.Card == nil {
		return
	}
	resolveContinuationsFrom(gs, src, src.Card.AST, idx)
}

// resolveContinuationsFrom resolves the continuation sentences of the
// ability at idx in ast: the AST the ability was printed in, which an
// ability that turns its own permanent into a copy of something else
// (becomes_copy.go) has replaced by the time its later sentences run.
func resolveContinuationsFrom(gs *GameState, src *Permanent, ast *gameast.CardAST, idx int) {
	if gs == nil || src == nil || src.Card == nil {
		return
	}
	conts := continuationEffects(ast, idx)
	if len(conts) == 0 {
		return
	}
	// The did_prior_action channel (prior_action_r179.go) runs through
	// the continuation sentences as through a Sequence: each one reads
	// the verdict of the sentence before it, the first one the ability's
	// own action. Only the named reporting kinds publish a verdict.
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	savedPrior := gs.Flags[flagPriorActionOutcome]
	defer func() { gs.Flags[flagPriorActionOutcome] = savedPrior }()
	prev := abilityEffectAt(ast, idx)
	for _, eff := range conts {
		if gs.CheckEnd() {
			return
		}
		if priorActionReportingKind(prev) {
			gs.Flags[flagPriorActionOutcome] = gs.Flags[flagEffectOutcome]
		} else {
			gs.Flags[flagPriorActionOutcome] = int(PriorActionUnknown)
		}
		gs.Flags[flagEffectOutcome] = int(PriorActionUnknown)
		ResolveEffect(gs, src, eff)
		prev = eff
	}
}

// abilityEffectAt is the effect of the triggered or activated ability at
// idx, or nil.
func abilityEffectAt(ast *gameast.CardAST, idx int) gameast.Effect {
	if ast == nil || idx < 0 || idx >= len(ast.Abilities) {
		return nil
	}
	switch a := ast.Abilities[idx].(type) {
	case *gameast.Triggered:
		return a.Effect
	case *gameast.Activated:
		return a.Effect
	case *gameast.Static:
		if a.Modification != nil && a.Modification.ModKind == "ability_word" && len(a.Modification.Args) >= 3 {
			if tr, ok := a.Modification.Args[2].(*gameast.Triggered); ok {
				return tr.Effect
			}
		}
	}
	return nil
}
