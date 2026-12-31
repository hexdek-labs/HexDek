package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// pronoun_quoted_grant.go — "Create a 0/1 colorless Eldrazi Spawn creature
// token. It has 'Sacrifice this token: Add {C}.'" (Growth Spasm, Nest
// Invader, Awakening Zone, Pawn of Ulamog, Brood Butcher + ~20), "Create a
// 2/2 red Dragon creature token with flying. It has '{R}: This creature
// gets +1/+0 until end of turn.'" (Brood Keeper), "It has 'When this
// token dies, it deals 1 damage to any target.'" (Make Mischief), "Put a
// ghostform counter on up to one target nontoken creature. It gains 'When
// this creature dies ...'" (Kaya the Inexorable).
//
// The exporter files the second sentence as a pronoun_quoted_grant static
// carrying the quoted ability parsed like a printed one, after the ability
// (or spell sentence) that made or chose the object. Nothing read it: the
// Spawn tokens had no mana ability, Brood Keeper's Dragon no firebreathing.
// The sentence is now a later sentence of that ability
// (continuation_statics.go, spell_body_sentences.go): the abilities go on
// the tokens the ability just created, or else on the object it just acted
// on, for as long as that object stays on the battlefield ("until end of
// turn" makes it the end of the turn). They ride on the permanent's own
// AST like borrowed and granted abilities (borrowed_activated.go).

const pronounQuotedGrantKind = "pronoun_quoted_grant"

// pronounGrantSubjects are the subjects that name the object the sentence
// before acted on.
var pronounGrantSubjects = []string{"it has ", "it gains ", "those tokens have ", "they have ", "they gain ",
	"the token has ", "that token has ", "the creature gains ", "that creature gains "}

// pronounQuotedGrantEffect is the effect of a pronoun_quoted_grant static
// read as a later sentence, or nil.
func pronounQuotedGrantEffect(st *gameast.Static) gameast.Effect {
	if st == nil || st.Condition != nil || st.Modification == nil || st.Modification.ModKind != pronounQuotedGrantKind {
		return nil
	}
	raw := strings.ToLower(strings.TrimSpace(st.Raw))
	ok := false
	for _, p := range pronounGrantSubjects {
		if strings.HasPrefix(raw, p) {
			ok = true
			break
		}
	}
	if !ok || strings.Contains(raw, "perpetually") {
		return nil
	}
	var abilities []interface{}
	for _, a := range st.Modification.Args {
		switch v := a.(type) {
		case *gameast.Activated:
			if v != nil && v.Effect != nil {
				abilities = append(abilities, v)
			}
		case *gameast.Triggered:
			if v != nil && v.Effect != nil {
				abilities = append(abilities, v)
			}
		case *gameast.Static, []interface{}:
			// A quoted static, or a rider this part doesn't read.
			return nil
		}
	}
	if len(abilities) == 0 {
		return nil
	}
	eot := strings.Contains(raw, "until end of turn")
	if eot && strings.Count(raw, "until end of turn") == 1 && strings.Contains(raw, "\"") {
		// "until end of turn" inside the quotes is the ability's own
		// duration, not the grant's.
		if i := strings.LastIndex(raw, "\""); i >= 0 && !strings.Contains(raw[i:], "until end of turn") {
			eot = false
		}
	}
	return &gameast.ModificationEffect{ModKind: pronounQuotedGrantKind, Args: []interface{}{eot, abilities}}
}

func resolvePronounQuotedGrant(gs *GameState, src *Permanent, e *gameast.ModificationEffect) bool {
	if gs == nil || e == nil || len(e.Args) < 2 {
		return false
	}
	eot, _ := e.Args[0].(bool)
	list, _ := e.Args[1].([]interface{})
	var abilities []gameast.Ability
	for _, x := range list {
		if a, ok := x.(gameast.Ability); ok {
			abilities = append(abilities, a)
		}
	}
	if len(abilities) == 0 {
		return false
	}
	var refs []*Permanent
	if ch := currentChain(gs); ch != nil && len(ch.createdTokens) > 0 {
		refs = append(refs, ch.createdTokens...)
	} else if p := chainReferentPermanent(gs); p != nil {
		refs = []*Permanent{p}
	}
	granted := false
	for _, p := range refs {
		if p == nil || p.Card == nil || !permanentOnBattlefield(gs, p) {
			continue
		}
		if eot {
			GrantTempAbilities(gs, p, abilities)
		} else {
			grantKeptAbilities(gs, p, abilities)
		}
		granted = true
		gs.LogEvent(Event{
			Kind: "grant_ability", Seat: p.Controller, Source: sourceName(src),
			Details: map[string]interface{}{"target_card": p.Card.DisplayName(), "abilities": len(abilities), "until_end_of_turn": eot},
		})
	}
	return granted
}

// grantKeptAbilities gives p the abilities for as long as it stays on the
// battlefield.
func grantKeptAbilities(gs *GameState, p *Permanent, abilities []gameast.Ability) {
	if gs == nil || p == nil || p.Card == nil || len(abilities) == 0 {
		return
	}
	if p.Card.AST == nil {
		p.Card.AST = &gameast.CardAST{Name: p.Card.Name, GrantShell: true}
	}
	p.KeptAbilities = append(p.KeptAbilities, abilities...)
	refreshBorrowedActivated(gs, p)
}
