package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

func TestEffectKindUnread(t *testing.T) {
	if !EffectKindUnread(nil, "zz_no_such_kind", nil) {
		t.Error("an unknown kind has no reader")
	}
	if EffectKindUnread(nil, "manifest_typed", []interface{}{1}) {
		t.Error("manifest_typed is read")
	}
}

func TestSpellWithoutBody(t *testing.T) {
	dead := &gameast.CardAST{Name: "Dead", Abilities: []gameast.Ability{&gameast.Static{
		Modification: &gameast.Modification{ModKind: "zz_no_such_kind"}, Raw: "something"}}}
	if !SpellWithoutBody(dead) {
		t.Error("a spell whose only static is not a body has no body")
	}
	live := &gameast.CardAST{Name: "Live", Abilities: []gameast.Ability{&gameast.Static{
		Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{&gameast.Draw{Count: *gameast.NumInt(1)}}}, Raw: "draw a card"}}}
	if SpellWithoutBody(live) {
		t.Error("draw a card is a body")
	}
}
