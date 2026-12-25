package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Modal spells exported as a bare "choose one / choose three" header plus
// "• ..." mode statics resolved only their first mode, with no choice
// (#1399: Akroma's Will). Rows are verbatim prod ast_dataset.jsonl
// entries (2026-10-16 export).
const orphanModalRows = `
{"name": "Fiery Confluence", "oracle_text": "Choose three. You may choose the same mode more than once.\n• Fiery Confluence deals 1 damage to each creature.\n• Fiery Confluence deals 2 damage to each opponent.\n• Destroy target artifact.", "type_line": "Sorcery", "mana_cost": "{2}{R}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Fiery Confluence", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "modal_header_orphan", "args": ["choose three"], "layer": null}, "raw": "choose three"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "modes_repeatable", "args": [], "layer": null}, "raw": "you may choose the same mode more than once"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "• ~ deals 1 damage to each creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "• ~ deals 2 damage to each opponent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "• destroy target artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Akroma's Will", "oracle_text": "Choose one. If you control a commander as you cast this spell, you may choose both instead.\n• Creatures you control gain flying, vigilance, and double strike until end of turn.\n• Creatures you control gain lifelink, indestructible, and protection from each color until end of turn.", "type_line": "Instant", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Akroma's Will", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "modal_header_orphan", "args": ["choose one"], "layer": null}, "raw": "choose one"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["if you control a commander"], "layer": null}, "raw": "if you control a commander as you cast this spell, you may choose both instead"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "creatures_gain_keyword_eot", "args": ["flying", "vigilance", "double strike"], "layer": "6"}], "layer": null}, "raw": "• creatures you control gain flying, vigilance, and double strike until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "creatures_gain_keyword_eot", "args": ["lifelink", "indestructible", "protection from each color"], "layer": "6"}], "layer": null}, "raw": "• creatures you control gain lifelink, indestructible, and protection from each color until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func orphanModalCard(t *testing.T, name, typ string) *Card {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(orphanModalRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return &Card{Name: name, Owner: 0, Types: []string{typ}, ManaCostString: "{1}", CMC: 1, AST: ast}
}

// Akroma's Will without a commander: one mode. With a commander: both.
func TestOrphanModal_AkromasWillBothModesOnlyWithCommander(t *testing.T) {
	gs := sbGame(t)
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature", "bear")
	sbCast(t, gs, orphanModalCard(t, "Akroma's Will", "instant"), 1)
	fly, life := gs.HasKeywordOf(bear, "flying"), gs.HasKeywordOf(bear, "lifelink")
	if fly == life {
		t.Fatalf("no commander: want exactly one mode, got flying=%v lifelink=%v", fly, life)
	}

	gs = sbGame(t)
	gs.CommanderFormat = true
	gs.Seats[0].CommanderNames = []string{"Commander Bear"}
	cmdr := addBattlefield(gs, 0, "Commander Bear", 2, 2, "legendary", "creature", "bear")
	sbCast(t, gs, orphanModalCard(t, "Akroma's Will", "instant"), 1)
	if !gs.HasKeywordOf(cmdr, "flying") || !gs.HasKeywordOf(cmdr, "lifelink") {
		t.Fatalf("with a commander: want both modes, got flying=%v lifelink=%v",
			gs.HasKeywordOf(cmdr, "flying"), gs.HasKeywordOf(cmdr, "lifelink"))
	}
}

// Fiery Confluence chooses three modes, repeats allowed. With no Hat the
// fallback takes the first three offered: the first mode three times.
func TestOrphanModal_ConfluenceResolvesThreeModes(t *testing.T) {
	gs := sbGame(t)
	ox := addBattlefield(gs, 1, "Ox", 5, 5, "creature")
	sbCast(t, gs, orphanModalCard(t, "Fiery Confluence", "sorcery"), 1)
	if ox.MarkedDamage != 3 {
		t.Fatalf("Ox was dealt %d damage, want 3 (three modes chosen)", ox.MarkedDamage)
	}
}

func TestOrphanModal_BodyShape(t *testing.T) {
	c := orphanModalCard(t, "Fiery Confluence", "sorcery")
	ch, ok := orphanModalSpellBody(c.AST).(*gameast.Choice)
	if !ok || ch.Pick.Int != 3 || len(ch.Options) != 9 {
		t.Fatalf("want a pick-3 Choice over three modes offered three times each, got %#v", orphanModalSpellBody(c.AST))
	}
}
