package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Umbra armor (CR 702.89a): "If enchanted permanent would be destroyed,
// instead remove all damage marked on it and destroy this Aura." Nothing
// implemented it, so the creature died beside its Umbra. Rows are
// verbatim; four seats.
const umbraRows = `{"name": "Wrath of God", "oracle_text": "Destroy all creatures. They can't be regenerated.", "type_line": "Sorcery", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Wrath of God", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy all creatures"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_regen_tail", "args": [], "layer": null}, "raw": "they can't be regenerated"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Bear Umbra", "oracle_text": "Enchant creature\nEnchanted creature gets +2/+2 and has \"Whenever this creature attacks, untap all lands you control.\"\nUmbra armor (If enchanted creature would be destroyed, instead remove all damage from it and destroy this Aura.)", "type_line": "Enchantment — Aura", "mana_cost": "{2}{G}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Bear Umbra", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_buff_grant", "args": [2, 2, "\"whenever this creature attacks, untap all lands you control.\"", {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature gets +2/+2 and has \"whenever this creature attacks, untap all lands you control.\""}, {"__ast_type__": "Keyword", "name": "umbra armor", "args": [], "raw": "umbra armor"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hyena Umbra", "oracle_text": "Enchant creature\nEnchanted creature gets +1/+1 and has first strike.\nUmbra armor (If enchanted creature would be destroyed, instead remove all damage from it and destroy this Aura.)", "type_line": "Enchantment — Aura", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Hyena Umbra", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_buff_grant", "args": [1, 1, "first strike", {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature gets +1/+1 and has first strike"}, {"__ast_type__": "Keyword", "name": "umbra armor", "args": [], "raw": "umbra armor"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func umbraGame(t *testing.T, umbra string) (*GameState, *Permanent, *Permanent, func(string) *Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(umbraRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(7029)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	elf := addBattlefield(gs, 1, "Llanowar Elves", 1, 1, "creature", "elf")
	ua, ok := corpus.Get(umbra)
	if !ok {
		t.Fatalf("fixture missing %q", umbra)
	}
	aura := addBattlefieldWithAST(gs, 1, umbra, 0, 0, ua, "enchantment", "aura")
	aura.AttachedTo = elf
	get := func(n string) *Card {
		a, ok := corpus.Get(n)
		if !ok {
			t.Fatalf("fixture missing %q", n)
		}
		return &Card{Name: n, Owner: 0, AST: a, Types: []string{"sorcery"}}
	}
	return gs, elf, aura, get
}

func onBF(gs *GameState, p *Permanent) bool {
	for _, s := range gs.Seats {
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}

func TestUmbraArmor_BearUmbraSavesFromWrath(t *testing.T) {
	gs, elf, aura, get := umbraGame(t, "Bear Umbra")
	wurm := addBattlefield(gs, 2, "Craw Wurm", 6, 4, "creature")
	wrath := get("Wrath of God")
	PushStackItem(gs, &StackItem{Kind: "spell", Card: wrath, Controller: 0, Effect: collectSpellEffect(wrath)})
	ResolveStackTop(gs)
	StateBasedActions(gs)
	if !onBF(gs, elf) || onBF(gs, aura) || onBF(gs, wurm) {
		t.Fatalf("Wrath (can't be regenerated): the Elves stay, Bear Umbra and the Wurm go (elf=%v umbra=%v wurm=%v)",
			onBF(gs, elf), onBF(gs, aura), onBF(gs, wurm))
	}
}

// Sibling (not on the benchmark): Hyena Umbra against lethal damage.
func TestUmbraArmor_HyenaUmbraLethalDamage(t *testing.T) {
	gs, elf, aura, _ := umbraGame(t, "Hyena Umbra")
	elf.MarkedDamage = 5
	StateBasedActions(gs)
	if !onBF(gs, elf) || onBF(gs, aura) {
		t.Fatalf("lethal damage: Hyena Umbra is destroyed instead (elf=%v umbra=%v)", onBF(gs, elf), onBF(gs, aura))
	}
	if elf.MarkedDamage != 0 {
		t.Fatalf("its damage is removed, marked=%d", elf.MarkedDamage)
	}
}
