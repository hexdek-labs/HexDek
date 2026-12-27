package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Verbatim prod rows.
const mayAttachEnteringRows = `{"name": "Magitek Scythe", "oracle_text": "A Test of Your Reflexes! — When this Equipment enters, you may attach it to target creature you control. If you do, that creature gains first strike until end of turn and must be blocked this turn if able.\nEquipped creature gets +2/+1.\nEquip {2}", "type_line": "Artifact — Equipment", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Magitek Scythe", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["a test of your reflexes! - when this equipment enters, you may attach it to target creature you control"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Modification", "kind": "keyword_grant_loss", "args": ["that creature gains first strike until end of turn and must be blocked this turn if able"], "layer": null}, "else_body": null}]}], "layer": null}, "raw": "a test of your reflexes! - when this equipment enters, you may attach it to target creature you control. if you do, that creature gains first strike until end of turn and must be blocked this turn if able"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [2, 1, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +2/+1"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{2}"], "raw": "equip {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Bonesplitter", "oracle_text": "Equipped creature gets +2/+0.\nEquip {1}", "type_line": "Artifact — Equipment", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Bonesplitter", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [2, 0, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +2/+0"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{1}"], "raw": "equip {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sigarda's Aid", "oracle_text": "You may cast Aura and Equipment spells as though they had flash.\nWhenever an Equipment you control enters, you may attach it to target creature you control.", "type_line": "Enchantment", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Sigarda's Aid", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "grant_flash_spells", "args": ["aura and equipment spells"], "layer": null}, "raw": "you may cast aura and equipment spells as though they had flash"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "optional_effect", "args": ["you may attach it to target creature you control"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an equipment you control enters, you may attach it to target creature you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hammer of Nazahn", "oracle_text": "Whenever Hammer of Nazahn or another Equipment you control enters, you may attach that Equipment to target creature you control.\nEquipped creature gets +2/+0 and has indestructible.\nEquip {4}", "type_line": "Legendary Artifact — Equipment", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Hammer of Nazahn", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_or_another", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "optional_effect", "args": ["you may attach that equipment to target creature you control"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ or another equipment you control enters, you may attach that equipment to target creature you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff_grant", "args": [2, 0, "indestructible", {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +2/+0 and has indestructible"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{4}"], "raw": "equip {4}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func mayAttachCast(t *testing.T, gs *GameState, seat int, name string, types ...string) *Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(mayAttachEnteringRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get(name)
	c := &Card{Name: name, Owner: seat, Types: types, TypeLine: strings.Join(types, " "), AST: ast, CMC: 1, ManaCostString: "{1}"}
	gs.Seats[seat].Hand = append(gs.Seats[seat].Hand, c)
	AddMana(gs, gs.Seats[seat], "C", 1, "test")
	if err := CastSpell(gs, seat, c, nil); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	DrainStack(gs)
	for _, p := range gs.Seats[seat].Battlefield {
		if p.Card == c {
			return p
		}
	}
	t.Fatalf("%s did not enter", name)
	return nil
}

// Tape r16 g1502 #1041, #1226: Sigarda's Aid ("Whenever an Equipment you
// control enters, you may attach it to target creature you control")
// logged optional_effect resolved=false and the AI then paid the equip
// cost by hand.
func TestSigardasAidR16_AttachesTheEnteringEquipment(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(mayAttachEnteringRows))
	if err != nil {
		t.Fatal(err)
	}
	aidAST, _ := corpus.Get("Sigarda's Aid")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 29, 3, "main", "precombat_main"
	addBattlefieldWithAST(gs, 3, "Sigarda's Aid", 0, 0, aidAST, "enchantment")
	lyse := addBattlefield(gs, 3, "Lyse Hext", 2, 2, "creature", "human", "cleric")
	addBattlefield(gs, 1, "Opposing Giant", 7, 7, "creature", "giant")
	bs := mayAttachCast(t, gs, 3, "Bonesplitter", "artifact", "equipment")
	if bs.AttachedTo != lyse {
		t.Fatalf("Bonesplitter attached to %v, want S3's Lyse Hext", bs.AttachedTo)
	}
}

// Tape r15 g1402 #452: Hammer of Nazahn ("Whenever Hammer of Nazahn or
// another Equipment you control enters, you may attach that Equipment to
// target creature you control") never attached itself.
func TestHammerOfNazahnR15_AttachesItselfOnEntering(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 21, 0, "main", "precombat_main"
	king := addBattlefield(gs, 0, "King of the Oathbreakers", 3, 3, "creature", "spirit", "noble")
	addBattlefield(gs, 2, "Opposing Giant", 7, 7, "creature", "giant")
	hammer := mayAttachCast(t, gs, 0, "Hammer of Nazahn", "legendary", "artifact", "equipment")
	if hammer.AttachedTo != king {
		t.Fatalf("Hammer of Nazahn attached to %v, want S0's King of the Oathbreakers", hammer.AttachedTo)
	}
}
