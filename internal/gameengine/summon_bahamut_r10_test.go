package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r10 g904: Summon: Bahamut's chapter IV ("Mega Flare — This creature
// deals damage equal to the total mana value of other permanents you
// control to each opponent") dealt 9 to each opponent; its controller's
// other permanents totalled 3 (Hedron Crab 1, a 2-drop, lands), and 9 is
// Bahamut's own mana value. Rows are verbatim prod ast_dataset.jsonl
// entries.
const bahamutRows = `
{"name": "Hall of Heliod's Generosity", "oracle_text": "{T}: Add {C}.\n{1}{W}, {T}: Put target enchantment card from your graveyard on top of your library.", "type_line": "Legendary Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Hall of Heliod's Generosity", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "top_of_library"}, "timing_restriction": null, "raw": "{1}{w}, {t}: put target enchantment card from your graveyard on top of your library"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hedron Crab", "oracle_text": "Landfall — Whenever a land you control enters, target player mills three cards. (They put the top three cards of their library into their graveyard.)", "type_line": "Creature — Crab", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Hedron Crab", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["landfall", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Mill", "kind": "mill", "count": 3, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a land you control enters, target player mills three cards"}], "layer": null}, "raw": "landfall - whenever a land you control enters, target player mills three cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Castle Ardenvale", "oracle_text": "This land enters tapped unless you control a Plains.\n{T}: Add {W}.\n{2}{W}{W}, {T}: Create a 1/1 white Human creature token.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Castle Ardenvale", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "etb_tapped_unless", "args": ["you control a plains"]}, "modification": {"__ast_type__": "Modification", "kind": "etb_tapped_unless", "args": ["you control a plains"], "layer": null}, "raw": "this land enters tapped unless you control a plains"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {w}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["white", "human"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{2}{w}{w}, {t}: create a 1/1 white human creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Summon: Bahamut", "oracle_text": "(As this Saga enters and after your draw step, add a lore counter. Sacrifice after IV.)\nI, II — Destroy up to one target nonland permanent.\nIII — Draw two cards.\nIV — Mega Flare — This creature deals damage equal to the total mana value of other permanents you control to each opponent.\nFlying", "type_line": "Enchantment Creature — Saga Dragon", "mana_cost": "{9}", "cmc": 9.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Summon: Bahamut", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": [["I", "II"], "destroy up to one target nonland permanent"], "layer": null}, "raw": "i, ii - destroy up to one target nonland permanent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["III", "draw two cards"], "layer": null}, "raw": "iii - draw two cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["IV", "mega flare - this creature deals damage equal to the total mana value of other permanents you control to each opponent"], "layer": null}, "raw": "iv - mega flare - this creature deals damage equal to the total mana value of other permanents you control to each opponent"}, {"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestSummonBahamut_MegaFlareCountsOnlyOtherPermanents(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(bahamutRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Summon: Bahamut")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 3
	for _, s := range gs.Seats {
		s.Life = 40
	}
	baha := addBattlefield(gs, 3, "Summon: Bahamut", 9, 9, "enchantment", "creature", "saga", "dragon")
	baha.Card.AST = ast
	baha.Card.CMC = 9
	baha.Card.ManaCostString = "{9}"
	crab := addBattlefield(gs, 3, "Hedron Crab", 0, 2, "creature", "crab")
	crab.Card.CMC = 1
	crab.Card.ManaCostString = "{U}"
	two := addBattlefield(gs, 3, "The Ancient One", 2, 2, "creature")
	two.Card.CMC = 2
	two.Card.ManaCostString = "{U}{B}"
	// Lands have mana value 0, even ones whose activated abilities cost
	// mana (those costs were summed into the count).
	for _, name := range []string{"Castle Ardenvale", "Hall of Heliod's Generosity"} {
		land := addBattlefield(gs, 3, name, 0, 0, "land")
		land.Card.AST, _ = corpus.Get(name)
	}
	baha.Counters["lore"] = 3
	AddLoreCounters(gs, baha, 1)
	DrainStack(gs)
	for i := 0; i < 3; i++ {
		if gs.Seats[i].Life != 37 {
			t.Fatalf("seat %d at %d life, want 37 (other permanents total MV 3)", i, gs.Seats[i].Life)
		}
	}
	if gs.Seats[3].Life != 40 {
		t.Fatalf("controller at %d life, want 40", gs.Seats[3].Life)
	}
}
