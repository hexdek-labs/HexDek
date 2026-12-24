package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Modified creatures you control have lifelink" (Envoy of the Ancestors)
// exports as a raw parsed_tail static nothing read: Envoy (with a +1/+1
// counter) and Veteran Ice Climber dealt 5 combat damage and S1 stayed at
// 38 life (tape r3 g201 #472-#473). The row is the verbatim prod
// ast_dataset.jsonl entry.
const envoyRow = `{"name": "Envoy of the Ancestors", "oracle_text": "Outlast {W} ({W}, {T}: Put a +1/+1 counter on this creature. Outlast only as a sorcery.)\nModified creatures you control have lifelink. (Equipment, Auras you control, and counters are modifications.)", "type_line": "Creature — Human Cleric", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Envoy of the Ancestors", "abilities": [{"__ast_type__": "Keyword", "name": "outlast", "args": ["{w}"], "raw": "outlast {w}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["modified creatures you control have lifelink"], "layer": null}, "raw": "modified creatures you control have lifelink"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestModifiedGrant_EnvoyGivesModifiedCreaturesLifelink(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(envoyRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Envoy of the Ancestors")
	gs := newFixtureGame(t)
	envoy := addBattlefieldWithAST(gs, 0, "Envoy of the Ancestors", 2, 2, ast, "creature", "human", "cleric")
	countered := addBattlefield(gs, 0, "Veteran Ice Climber", 1, 3, "creature")
	countered.Counters["+1/+1"] = 1
	equipped := addBattlefield(gs, 0, "Equipped Bear", 2, 2, "creature")
	eq := addBattlefield(gs, 0, "Sword of Hours", 0, 0, "artifact", "equipment")
	eq.AttachedTo = equipped
	enchantedByOpp := addBattlefield(gs, 0, "Cursed Bear", 2, 2, "creature")
	curse := addBattlefield(gs, 1, "Opponent's Aura", 0, 0, "enchantment", "aura")
	curse.AttachedTo = enchantedByOpp
	plain := addBattlefield(gs, 0, "Plain Bear", 2, 2, "creature")
	oppModified := addBattlefield(gs, 1, "Opposing Bear", 2, 2, "creature")
	oppModified.Counters["+1/+1"] = 2
	RegisterContinuousEffectsForPermanent(gs, envoy)
	gs.InvalidateCharacteristicsCache()

	for _, p := range []*Permanent{countered, equipped} {
		if !gs.HasKeywordOf(p, "lifelink") {
			t.Errorf("%s is modified and should have lifelink", p.Card.Name)
		}
	}
	for _, p := range []*Permanent{envoy, plain, enchantedByOpp, oppModified} {
		if gs.HasKeywordOf(p, "lifelink") {
			t.Errorf("%s is not a modified creature you control but has lifelink", p.Card.Name)
		}
	}
}
