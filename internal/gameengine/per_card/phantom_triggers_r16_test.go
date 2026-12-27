package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Verbatim prod rows.
const phantomR16Rows = `{"name": "Bonesplitter", "oracle_text": "Equipped creature gets +2/+0.\nEquip {1}", "type_line": "Artifact — Equipment", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Bonesplitter", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [2, 0, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +2/+0"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{1}"], "raw": "equip {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Urza's Saga", "oracle_text": "(As this Saga enters and after your draw step, add a lore counter. Sacrifice after III.)\nI — This Saga gains \"{T}: Add {C}.\"\nII — This Saga gains \"{2}, {T}: Create a 0/0 colorless Construct artifact creature token with 'This token gets +1/+1 for each artifact you control.'\"\nIII — Search your library for an artifact card with mana cost {0} or {1}, put it onto the battlefield, then shuffle.", "type_line": "Enchantment Land — Urza's Saga", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Urza's Saga", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["i - this saga gains \"{t}"]}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "i - this saga gains \"{t}: add {c}.\""}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["ii - this saga gains \"{2}"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [0, 0], "types": ["construct"], "color": ["colorless"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "ii - this saga gains \"{2}, {t}: create a 0/0 colorless construct artifact creature token with 'this token gets +1/+1 for each artifact you control.'\""}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["III", "search your library for an artifact card with mana cost {0} or {1}, put it onto the battlefield, then shuffle"], "layer": null}, "raw": "iii - search your library for an artifact card with mana cost {0} or {1}, put it onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Awaken the Honored Dead", "oracle_text": "(As this Saga enters and after your draw step, add a lore counter. Sacrifice after III.)\nI — Destroy target nonland permanent.\nII — Mill three cards.\nIII — You may discard a card. When you do, return target creature or land card from your graveyard to your hand.", "type_line": "Enchantment — Saga", "mana_cost": "{B}{G}{U}", "cmc": 3.0, "colors": ["B", "G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Awaken the Honored Dead", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["I", "destroy target nonland permanent"], "layer": null}, "raw": "i - destroy target nonland permanent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["II", "mill three cards"], "layer": null}, "raw": "ii - mill three cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["III", "you may discard a card"], "layer": null}, "raw": "iii - you may discard a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["III", "when you do, return target creature or land card from your graveyard to your hand"], "layer": null}, "raw": "iii - when you do, return target creature or land card from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Opt", "oracle_text": "Scry 1. (Look at the top card of your library. You may put that card on the bottom.)\nDraw a card.", "type_line": "Instant", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Opt", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Scry", "kind": "scry", "count": 1}], "layer": null}, "raw": "scry 1"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sram, Senior Edificer", "oracle_text": "Whenever you cast an Aura, Equipment, or Vehicle spell, draw a card.", "type_line": "Legendary Creature — Dwarf Advisor", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Sram, Senior Edificer", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "cast_trigger_tail", "args": ["an aura, equipment, or vehicle spell, draw a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast an aura, equipment, or vehicle spell, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tireless Provisioner", "oracle_text": "Landfall — Whenever a land you control enters, create a Food token or a Treasure token. (Food is an artifact with \"{2}, {T}, Sacrifice this token: You gain 3 life.\" Treasure is an artifact with \"{T}, Sacrifice this token: Add one mana of any color.\")", "type_line": "Creature — Elf Scout", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Tireless Provisioner", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["landfall", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["food token or a treasure"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a land you control enters, create a food token or a treasure token"}], "layer": null}, "raw": "landfall - whenever a land you control enters, create a food token or a treasure token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func phantomR16AST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(phantomR16Rows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return ast
}

// Tape r16 g1502: Sram, Senior Edificer ("Whenever you cast an Aura,
// Equipment, or Vehicle spell, draw a card") went on the stack for
// Cyclonic Rift, March of Swirling Mist, Lyse Hext and three more spells,
// and each resolved drawing nothing.
func TestSramR16_OnlyAuraEquipmentVehicleSpellsTrigger(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 12, 3, "main", "precombat_main"
	sram := addPerm(gs, 3, "Sram, Senior Edificer", "legendary", "creature", "dwarf", "advisor")
	sram.Card.AST = phantomR16AST(t, "Sram, Senior Edificer")
	sram.Card.BasePower, sram.Card.BaseToughness = 2, 2
	addLibrary(gs, 3, "A", "B", "C", "D")
	opt := &gameengine.Card{Name: "Opt", Owner: 3, Types: []string{"instant"}, TypeLine: "instant", AST: phantomR16AST(t, "Opt"), CMC: 1, ManaCostString: "{U}"}
	gs.Seats[3].Hand = append(gs.Seats[3].Hand, opt)
	gameengine.AddMana(gs, gs.Seats[3], "U", 1, "probe")
	if err := gameengine.CastSpell(gs, 3, opt, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	if got := perCardPushes(gs, "Sram, Senior Edificer"); got != 0 {
		t.Fatalf("Sram put %d trigger(s) on the stack for an instant, want 0", got)
	}
	bs := &gameengine.Card{Name: "Bonesplitter", Owner: 3, Types: []string{"artifact", "equipment"}, TypeLine: "artifact — equipment", AST: phantomR16AST(t, "Bonesplitter"), CMC: 1, ManaCostString: "{1}"}
	gs.Seats[3].Hand = append(gs.Seats[3].Hand, bs)
	gameengine.AddMana(gs, gs.Seats[3], "C", 1, "probe")
	hand := len(gs.Seats[3].Hand) - 1
	if err := gameengine.CastSpell(gs, 3, bs, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	if got := perCardPushes(gs, "Sram, Senior Edificer"); got != 1 {
		t.Fatalf("Sram triggered %d time(s) for an Equipment spell, want 1", got)
	}
	if len(gs.Seats[3].Hand) != hand+1 {
		t.Fatalf("Sram's controller has %d cards in hand, want %d after the draw", len(gs.Seats[3].Hand), hand+1)
	}
}

// Tape r16 g1503 #163, #250: S0's Awaken the Honored Dead getting lore
// counters put S3's Urza's Saga chapter handler on the stack, and at #254
// it ran Urza's Saga's chapter II for S3.
func TestUrzasSagaR16_AnotherSagasLoreCounterDoesNotTriggerIt(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 13, 0, "main", "precombat_main"
	urza := addPerm(gs, 3, "Urza's Saga", "enchantment", "land", "urza's", "saga")
	urza.Card.AST = phantomR16AST(t, "Urza's Saga")
	urza.AddCounter("lore", 1)
	awaken := addPerm(gs, 0, "Awaken the Honored Dead", "enchantment", "saga")
	awaken.Card.AST = phantomR16AST(t, "Awaken the Honored Dead")
	gameengine.AddLoreCounters(gs, awaken, 1)
	gameengine.DrainStack(gs)
	if got := perCardPushes(gs, "Urza's Saga"); got != 0 {
		t.Fatalf("Urza's Saga put %d trigger(s) on the stack for another player's Saga, want 0", got)
	}
}

// Tape r16 g1504 #502: Varina, Lich Queen ("Whenever you attack with one
// or more Zombies") triggered when S1 attacked with Tireless Provisioner
// alone.
func TestVarinaR16_NoTriggerForAnAttackWithoutZombies(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 20, 1, "combat", "declare_attackers"
	scopeOracleCard(t, gs, 1, "Varina, Lich Queen")
	prov := addPerm(gs, 1, "Tireless Provisioner", "creature", "elf", "scout")
	prov.Card.AST = phantomR16AST(t, "Tireless Provisioner")
	prov.Card.BasePower, prov.Card.BaseToughness = 3, 2
	declare(prov)
	addLibrary(gs, 1, "A", "B")
	fireAttack(gs, prov)
	gameengine.DrainStack(gs)
	if got := perCardPushes(gs, "Varina, Lich Queen"); got != 0 {
		t.Fatalf("Varina put %d trigger(s) on the stack for an attack with no Zombie, want 0", got)
	}
}

// Tape r16 g1502 #664: King of the Oathbreakers' phase-in ability
// triggered when an opponent's Alesha phased in.
func TestKingOathbreakersR16_OpponentPhasingInDoesNotTrigger(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 30, 1, "beginning", "untap"
	king := addPerm(gs, 0, kingOathbreakersName, "legendary", "creature", "spirit", "noble")
	king.Card.BasePower, king.Card.BaseToughness = 3, 3
	king.Card.AST = &gameast.CardAST{Name: kingOathbreakersName, Abilities: []gameast.Ability{
		&gameast.Static{Raw: "<long-tail:king_of_the_oathbreakers>", Modification: &gameast.Modification{ModKind: "custom", Args: []interface{}{"king_of_the_oathbreakers"}}},
	}}
	alesha := addPerm(gs, 1, "Alesha, Who Laughs at Fate", "legendary", "creature", "human", "warrior")
	alesha.Card.BasePower, alesha.Card.BaseToughness = 2, 2
	gameengine.PhaseOut(gs, alesha)
	gameengine.PhaseIn(gs, alesha)
	gameengine.DrainStack(gs)
	if got := perCardPushes(gs, kingOathbreakersName); got != 0 {
		t.Fatalf("King put %d trigger(s) on the stack when an opponent's creature phased in, want 0", got)
	}
}
