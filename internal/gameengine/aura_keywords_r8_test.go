package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r8 g702 (Lyse Hext): Super-Soldier Serum's first strike and
// vigilance, and Unquestioned Authority's protection from creatures, were
// never applied. AST shapes from the prod dataset.

func TestAuraKeywords_SuperSoldierSerum(t *testing.T) {
	gs := newTestGame(t, 2)
	lyse := addBattlefield(gs, 0, "Lyse Hext", 2, 2, "creature")
	serum := addBattlefield(gs, 0, "Super-Soldier Serum", 0, 0, "enchantment", "aura")
	serum.AttachedTo = lyse
	serum.Card.AST = &gameast.CardAST{Name: "Super-Soldier Serum", Abilities: []gameast.Ability{
		&gameast.Static{
			Modification: &gameast.Modification{ModKind: "aura_buff", Args: []interface{}{2, 2}},
			Raw:          "enchanted creature gets +2/+2, has first strike and vigilance, and is a legendary soldier in addition to its other types",
		},
	}}
	RegisterContinuousEffectsForPermanent(gs, serum)
	gs.InvalidateCharacteristicsCache()
	if gs.PowerOf(lyse) != 4 {
		t.Fatalf("Lyse power %d, want 4", gs.PowerOf(lyse))
	}
	for _, kw := range []string{"first strike", "vigilance"} {
		if !gs.HasKeywordOf(lyse, kw) {
			t.Errorf("Lyse lacks %s from Super-Soldier Serum", kw)
		}
	}
}

func TestAuraKeywords_UnquestionedAuthorityProtectionFromCreatures(t *testing.T) {
	gs := newTestGame(t, 2)
	lyse := addBattlefield(gs, 0, "Lyse Hext", 2, 2, "creature")
	ua := addBattlefield(gs, 0, "Unquestioned Authority", 0, 0, "enchantment", "aura")
	ua.AttachedTo = lyse
	ua.Card.AST = &gameast.CardAST{Name: "Unquestioned Authority", Abilities: []gameast.Ability{
		&gameast.Static{
			Modification: &gameast.Modification{ModKind: "aura_grant", Args: []interface{}{
				"protection from creatures", map[string]interface{}{"base": "enchanted_creature"}}},
			Raw: "enchanted creature has protection from creatures",
		},
	}}
	RegisterContinuousEffectsForPermanent(gs, ua)
	gs.InvalidateCharacteristicsCache()
	vet := addBattlefield(gs, 1, "Lunarch Veteran", 1, 1, "creature")
	if !attackerHasProtectionFromGS(gs, lyse, vet) {
		t.Fatal("Lyse should have protection from creatures")
	}
	if got := parseAttachmentKeywords("protection from white and from black"); len(got) != 2 ||
		got[0] != "protection from white" || got[1] != "protection from black" {
		t.Fatalf("protection list parsed as %v", got)
	}
}
