package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Verbatim prod rows.
const archetypeCourageR16Rows = `{"name": "Knighthood", "oracle_text": "Creatures you control have first strike.", "type_line": "Enchantment", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Knighthood", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "keyword_grant", "args": ["first strike"], "layer": null}, "raw": "creatures you control have first strike"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Archetype of Courage", "oracle_text": "Creatures you control have first strike.\nCreatures your opponents control lose first strike and can't have or gain first strike.", "type_line": "Enchantment Creature — Human Soldier", "mana_cost": "{1}{W}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Archetype of Courage", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "keyword_grant", "args": ["first strike"], "layer": null}, "raw": "creatures you control have first strike"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "opp_lose_kw", "args": ["first strike", "first strike"], "layer": null}, "raw": "creatures your opponents control lose first strike and can't have or gain first strike"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Tape r16 g1502 T42-T43: after S1 cast Archetype of Courage ("Creatures
// your opponents control lose first strike and can't have or gain first
// strike"), S3's Construct (first strike from an Aura) still dealt damage
// in the first-strike step (#1833, #1880). opp_lose_kw had no handler.
func TestArchetypeOfCourageR16_OpponentsLoseAndCantGainFirstStrike(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(archetypeCourageR16Rows))
	if err != nil {
		t.Fatal(err)
	}
	archAST, _ := corpus.Get("Archetype of Courage")
	knightAST, _ := corpus.Get("Knighthood")
	gs := newTestGame(t, 4)
	// S3 is the active player, so its grant applies before S1's effects
	// in APNAP order and after them by timestamp.
	gs.Turn, gs.Active, gs.Phase, gs.Step = 42, 3, "main", "precombat_main"
	arch := addBattlefieldWithAST(gs, 1, "Archetype of Courage", 2, 2, archAST, "enchantment", "creature", "human", "soldier")
	RegisterContinuousEffectsForPermanent(gs, arch)
	knighthood := addBattlefieldWithAST(gs, 3, "Knighthood", 0, 0, knightAST, "enchantment")
	RegisterContinuousEffectsForPermanent(gs, knighthood)
	printed := addBattlefield(gs, 3, "Printed First Striker", 2, 2, "creature")
	SetKeywordFlags(gs, printed, "first strike")
	plain := addBattlefield(gs, 2, "Plain Bear", 2, 2, "creature")
	mine := addBattlefield(gs, 1, "S1 Bear", 2, 2, "creature")

	for _, p := range []*Permanent{printed, plain} {
		if gs.HasKeywordOf(p, "first strike") {
			t.Fatalf("%s (an opponent's creature) has first strike under Archetype of Courage", p.Card.Name)
		}
	}
	for _, p := range gs.Seats[3].Battlefield {
		if p.IsCreature() && gs.HasKeywordOf(p, "first strike") {
			t.Fatalf("%s gained first strike from its controller's Knighthood; it can't have or gain it", p.Card.Name)
		}
	}
	if !gs.HasKeywordOf(mine, "first strike") || !gs.HasKeywordOf(arch, "first strike") {
		t.Fatal("Archetype of Courage's controller's creatures should have first strike")
	}
}
