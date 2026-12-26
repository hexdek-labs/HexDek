package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r11 g1001 #836-#839: Imprisoned in the Moon ("Enchant creature,
// land, or planeswalker. Enchanted permanent is a colorless land ...")
// was on S3's Servo token, which then became a land, and the engine put
// the Aura into the graveyard with aura_enchant_clause_violated: the
// enchant check read only the FIRST listed type (creature). A land is a
// legal object for this Aura. Row is the verbatim prod ast_dataset entry.
const imprisonedInTheMoonRow = `{"name": "Imprisoned in the Moon", "oracle_text": "Enchant creature, land, or planeswalker\nEnchanted permanent is a colorless land with \"{T}: Add {C}\" and loses all other card types and abilities.", "type_line": "Enchantment — Aura", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Imprisoned in the Moon", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "enchant_multi_type", "args": ["creature, land, or planeswalker"], "layer": null}, "raw": "enchant creature, land, or planeswalker"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["enchanted permanent is a colorless land with \"{t}"]}, "effect": {"__ast_type__": "Modification", "kind": "add_mana_effect", "args": ["add {c}\" and loses all other card types and abilities"], "layer": null}, "timing_restriction": null, "raw": "enchanted permanent is a colorless land with \"{t}: add {c}\" and loses all other card types and abilities"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func imprisonedGame(t *testing.T, targetTypes ...string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(imprisonedInTheMoonRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Imprisoned in the Moon")
	gs := newTestGame(t, 4)
	target := addTestPerm(gs, 3, "Servo", targetTypes...)
	aura := addBattlefieldWithAST(gs, 1, "Imprisoned in the Moon", 0, 0, ast, "enchantment", "aura")
	aura.AttachedTo = target
	return gs, aura
}

func auraStillOnBattlefield(gs *GameState, aura *Permanent) bool {
	for _, p := range gs.Seats[aura.Controller].Battlefield {
		if p == aura {
			return true
		}
	}
	return false
}

func TestImprisonedInTheMoon_StaysOnALand(t *testing.T) {
	gs, aura := imprisonedGame(t, "land")
	sba704_5m(gs)
	if !auraStillOnBattlefield(gs, aura) {
		t.Fatal("Imprisoned in the Moon was put into the graveyard while enchanting a land (enchant creature, land, or planeswalker)")
	}
}

func TestImprisonedInTheMoon_StaysOnAPlaneswalker(t *testing.T) {
	gs, aura := imprisonedGame(t, "planeswalker")
	sba704_5m(gs)
	if !auraStillOnBattlefield(gs, aura) {
		t.Fatal("Imprisoned in the Moon fell off a planeswalker")
	}
}

// Control: an object of none of the listed types is still illegal.
func TestImprisonedInTheMoon_FallsOffAnArtifact(t *testing.T) {
	gs, aura := imprisonedGame(t, "artifact")
	sba704_5m(gs)
	if auraStillOnBattlefield(gs, aura) {
		t.Fatal("Imprisoned in the Moon stayed attached to a plain artifact")
	}
}

func TestParseEnchantKinds_MultiTypeClause(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(imprisonedInTheMoonRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Imprisoned in the Moon")
	got := parseEnchantKinds(&Card{Name: "Imprisoned in the Moon", AST: ast})
	if strings.Join(got, ",") != "creature,land,planeswalker" {
		t.Fatalf("parseEnchantKinds = %v, want [creature land planeswalker]", got)
	}
}
