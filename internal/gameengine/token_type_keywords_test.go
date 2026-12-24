package gameengine

import "testing"

// per_card token makers list keywords among a token's types (Queen
// Marchesa: "creature", "assassin", "pip:B", "deathtouch", "haste"), and
// nothing reads a keyword from Card.Types, so the Assassin token had no
// deathtouch: it dealt 1 damage to Lyse Hext and Ulrich and both survived
// (tape r3 g202 #1776, g205 #1503).
func TestTokenTypeKeywords_AssassinHasDeathtouchAndHaste(t *testing.T) {
	gs := newFixtureGame(t)
	tok := CreateCreatureToken(gs, 0, "Assassin Token",
		[]string{"creature", "assassin", "pip:B", "deathtouch", "haste"}, 1, 1)
	if tok == nil {
		t.Fatal("no token")
	}
	if !gs.HasKeywordOf(tok, "deathtouch") {
		t.Errorf("Assassin token has no deathtouch")
	}
	if !gs.HasKeywordOf(tok, "haste") {
		t.Errorf("Assassin token has no haste")
	}
	for _, ty := range tok.Card.Types {
		if ty == "deathtouch" || ty == "haste" {
			t.Errorf("keyword %q left among the token's types %v", ty, tok.Card.Types)
		}
	}
	if !tok.IsCreature() || !tok.hasType("assassin") {
		t.Errorf("token lost its real types: %v", tok.Card.Types)
	}
}

// Combat reads keywords through keywordActive.
func TestTokenTypeKeywords_CombatSeesDeathtouch(t *testing.T) {
	gs := newFixtureGame(t)
	tok := CreateCreatureToken(gs, 0, "Assassin Token",
		[]string{"creature", "assassin", "pip:B", "deathtouch", "haste"}, 1, 1)
	if !keywordActive(gs, tok, "deathtouch") {
		t.Fatal("combat does not see the token's deathtouch")
	}
}
