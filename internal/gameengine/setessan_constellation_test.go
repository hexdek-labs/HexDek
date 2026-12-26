package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r14 g1306 #892, #1172: Setessan Champion's constellation ("Whenever
// an enchantment you control enters, put a +1/+1 counter on this creature
// and draw a card") never fired for Brave the Sands or Well Rested.
// Verbatim prod rows.
const setessanRows = `{"name": "Setessan Champion", "oracle_text": "Constellation — Whenever an enchantment you control enters, put a +1/+1 counter on this creature and draw a card.", "type_line": "Creature — Human Warrior", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Setessan Champion", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["constellation", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enchantment_you_control_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an enchantment you control enters, put a +1/+1 counter on this creature and draw a card"}], "layer": null}, "raw": "constellation - whenever an enchantment you control enters, put a +1/+1 counter on this creature and draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Well Rested", "oracle_text": "Enchant creature\nEnchanted creature has \"Whenever this creature becomes untapped, put two +1/+1 counters on it, then you gain 2 life and draw a card. This ability triggers only once each turn.\"", "type_line": "Enchantment — Aura", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Well Rested", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_inline_ability", "args": ["whenever this creature becomes untapped, put two +1/+1 counters on it, then you gain 2 life and draw a card. this ability triggers only once each turn.", {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature has \"whenever this creature becomes untapped, put two +1/+1 counters on it, then you gain 2 life and draw a card. this ability triggers only once each turn.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gremlin Tamer", "oracle_text": "Eerie — Whenever an enchantment you control enters and whenever you fully unlock a Room, create a 1/1 red Gremlin creature token.", "type_line": "Creature — Human Scout", "mana_cost": "{W}{U}", "cmc": 2.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Gremlin Tamer", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["eerie", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enchantment_you_control_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "orphaned_conjunction", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an enchantment you control enters and"}], "layer": null}, "raw": "eerie - whenever an enchantment you control enters and"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "fully_unlock_room", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["red", "gremlin"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you fully unlock a room, create a 1/1 red gremlin creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func setessanGame(t *testing.T) (*GameState, *Permanent, *astload.Corpus) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(setessanRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Setessan Champion")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 33, 0, "main", "precombat_main"
	for seat := 0; seat < 4; seat++ {
		for i := 0; i < 5; i++ {
			gs.Seats[seat].Library = append(gs.Seats[seat].Library, &Card{Name: "Lib", Owner: seat, Types: []string{"instant"}})
		}
	}
	champ := addBattlefield(gs, 0, "Setessan Champion", 1, 3, "creature", "human", "druid")
	champ.Card.AST = ast
	return gs, champ, corpus
}

func TestSetessanChampion_EnchantmentEntersTriggers(t *testing.T) {
	gs, champ, _ := setessanGame(t)
	hand := len(gs.Seats[0].Hand)
	ench := addBattlefield(gs, 0, "Brave the Sands", 0, 0, "enchantment")
	FirePermanentETBTriggers(gs, ench)
	DrainStack(gs)
	if champ.Counters["+1/+1"] != 1 {
		t.Fatalf("Setessan Champion has %d +1/+1 counters, want 1", champ.Counters["+1/+1"])
	}
	if len(gs.Seats[0].Hand) != hand+1 {
		t.Fatalf("hand %d -> %d, want one card drawn", hand, len(gs.Seats[0].Hand))
	}
}

func TestSetessanChampion_CastEnchantmentTriggers(t *testing.T) {
	gs, champ, _ := setessanGame(t)
	hand := len(gs.Seats[0].Hand)
	ench := &Card{Name: "Brave the Sands", Owner: 0, Types: []string{"enchantment"}, TypeLine: "enchantment", CMC: 2, ManaCostString: "{1}{W}"}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, ench)
	AddMana(gs, gs.Seats[0], "W", 1, "test")
	AddMana(gs, gs.Seats[0], "C", 1, "test")
	if err := CastSpell(gs, 0, ench, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if champ.Counters["+1/+1"] != 1 {
		t.Fatalf("Setessan Champion has %d +1/+1 counters after a cast enchantment entered, want 1", champ.Counters["+1/+1"])
	}
	if len(gs.Seats[0].Hand) != hand+1 {
		t.Fatalf("hand %d -> %d, want one card drawn", hand, len(gs.Seats[0].Hand))
	}
}

func TestSetessanChampion_CastAuraTriggers(t *testing.T) {
	gs, champ, corpus := setessanGame(t)
	wrAST, _ := corpus.Get("Well Rested")
	hand := len(gs.Seats[0].Hand)
	aura := &Card{Name: "Well Rested", Owner: 0, Types: []string{"enchantment", "aura"}, TypeLine: "enchantment \u2014 aura", AST: wrAST, CMC: 2, ManaCostString: "{1}{W}"}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, aura)
	AddMana(gs, gs.Seats[0], "W", 1, "test")
	AddMana(gs, gs.Seats[0], "C", 1, "test")
	if err := CastSpell(gs, 0, aura, []Target{{Kind: TargetKindPermanent, Permanent: champ, Seat: 0}}); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if champ.Counters["+1/+1"] != 1 {
		t.Fatalf("Setessan Champion has %d +1/+1 counters after Well Rested entered, want 1", champ.Counters["+1/+1"])
	}
	if len(gs.Seats[0].Hand) != hand+1 {
		t.Fatalf("hand %d -> %d, want one card drawn", hand, len(gs.Seats[0].Hand))
	}
}
