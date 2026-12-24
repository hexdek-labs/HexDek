package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1381 — "Whenever ~ enters or attacks" cards whose per_card OnETB
// handler does the enter half: the parsed trigger must not do it again.
// Rows are verbatim prod ast_dataset.jsonl entries.
const enterOrAttack1381Rows = `
{"name": "Omo, Queen of Vesuva", "oracle_text": "Whenever Omo enters or attacks, put an everything counter on each of up to one target land and up to one target creature.\nEach land with an everything counter on it is every land type in addition to its other types.\nEach nonland creature with an everything counter on it is every creature type.", "type_line": "Legendary Creature — Shapeshifter Noble", "mana_cost": "{2}{G/U}", "cmc": 3.0, "colors": ["G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Omo, Queen of Vesuva", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "everything", "target": {"__ast_type__": "Filter", "base": "of", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever omo enters or attacks, put an everything counter on each of up to one target land and up to one target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["each land with an everything counter on it is every land type in addition to its other types"], "layer": null}, "raw": "each land with an everything counter on it is every land type in addition to its other types"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "changeling_static", "args": [], "layer": null}, "raw": "each nonland creature with an everything counter on it is every creature type"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Grizzly Bears", "oracle_text": "", "type_line": "Creature — Bear", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Grizzly Bears", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sidisi, Brood Tyrant", "oracle_text": "Whenever Sidisi enters or attacks, mill three cards.\nWhenever one or more creature cards are put into your graveyard from your library, create a 2/2 black Zombie creature token.", "type_line": "Legendary Creature — Snake Shaman", "mana_cost": "{1}{B}{G}{U}", "cmc": 4.0, "colors": ["B", "G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Sidisi, Brood Tyrant", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Mill", "kind": "mill", "count": 3, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ enters or attacks, mill three cards"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_cards_to_zone", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["from your library, create a 2/2 black zombie creature token"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more creature cards are put into your graveyard from your library, create a 2/2 black zombie creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Lightning Bolt", "oracle_text": "Lightning Bolt deals 3 damage to any target.", "type_line": "Instant", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Lightning Bolt", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 3 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sol Ring", "oracle_text": "{T}: Add {C}{C}.", "type_line": "Artifact", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Sol Ring", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}{c}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kefka, Court Mage // Kefka, Ruler of Ruin", "oracle_text": "Whenever Kefka enters or attacks, each player discards a card. Then you draw a card for each card type among cards discarded this way.\n{8}: Each opponent sacrifices a permanent of their choice. Transform Kefka. Activate only as a sorcery.\nFlying\nWhenever an opponent loses life during your turn, you draw that many cards.", "type_line": "Legendary Creature — Human Wizard // Legendary Creature — Avatar Wizard", "mana_cost": "", "cmc": 5.0, "colors": ["B", "R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Kefka, Court Mage // Kefka, Ruler of Ruin", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Discard", "kind": "discard", "count": 1, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "discarder"}, {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["you draw a card for each card type among cards discarded this way"], "layer": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ enters or attacks, each player discards a card. then you draw a card for each card type among cards discarded this way"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{8}", "generic": 8, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "each_opponent"}, "timing_restriction": "sorcery", "raw": "{8}: each opponent sacrifices a permanent of their choice"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, "raw": "transform ~"}, {"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opponent_loses_life", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["during your turn, you draw that many cards"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent loses life during your turn, you draw that many cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Anikthea, Hand of Erebos", "oracle_text": "Menace\nOther enchantment creatures you control have menace.\nWhenever Anikthea enters or attacks, exile up to one target non-Aura enchantment card from your graveyard. Create a token that's a copy of that card, except it's a 3/3 black Zombie creature in addition to its other types.", "type_line": "Legendary Enchantment Creature — Demigod", "mana_cost": "{2}{W}{B}{G}", "cmc": 5.0, "colors": ["B", "G", "W"], "ast": {"__ast_type__": "CardAST", "name": "Anikthea, Hand of Erebos", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_you_control_have", "args": ["other enchantment creatures", "menace"], "layer": null}, "raw": "other enchantment creatures you control have menace"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "non", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ enters or attacks, exile up to one target non-aura enchantment card from your graveyard"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CopyPermanent", "kind": "copy_permanent", "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "as_token": true}], "layer": null}, "raw": "create a token that's a copy of that card, except it's a 3/3 black zombie creature in addition to its other types"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Korvold, Fae-Cursed King", "oracle_text": "Flying\nWhenever Korvold enters or attacks, sacrifice another permanent.\nWhenever you sacrifice a permanent, put a +1/+1 counter on Korvold and draw a card.", "type_line": "Legendary Creature — Dragon Noble", "mana_cost": "{2}{B}{R}{G}", "cmc": 5.0, "colors": ["B", "G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Korvold, Fae-Cursed King", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ enters or attacks, sacrifice another permanent"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "sacrifice_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you sacrifice a permanent, put a +1/+1 counter on ~ and draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Forest", "oracle_text": "({T}: Add {G}.)", "type_line": "Basic Land — Forest", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Forest", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Bruse Tarl, Boorish Herder", "oracle_text": "Whenever Bruse Tarl enters or attacks, target creature you control gains double strike and lifelink until end of turn.\nPartner (You can have two commanders if both have partner.)", "type_line": "Legendary Creature — Human Ally", "mana_cost": "{2}{R}{W}", "cmc": 4.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Bruse Tarl, Boorish Herder", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "double strike and lifelink", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ tarl enters or attacks, target creature you control gains double strike and lifelink until end of turn"}, {"__ast_type__": "Keyword", "name": "partner", "args": [], "raw": "partner"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

var enterOrAttack1381PT = map[string][2]int{
	"Grizzly Bears": {2, 2}, "Sidisi, Brood Tyrant": {3, 3}, "Korvold, Fae-Cursed King": {4, 4},
	"Kefka, Court Mage // Kefka, Ruler of Ruin": {4, 5}, "Omo, Queen of Vesuva": {1, 5},
	"Anikthea, Hand of Erebos": {4, 4}, "Bruse Tarl, Boorish Herder": {3, 3},
}

func enterOrAttack1381Card(t *testing.T, corpus *astload.Corpus, name string, owner int) *gameengine.Card {
	t.Helper()
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	types := map[string][]string{
		"Grizzly Bears": {"creature", "bear"}, "Forest": {"basic", "land", "forest"},
		"Sol Ring": {"artifact"}, "Lightning Bolt": {"instant"},
	}[name]
	if types == nil {
		types = []string{"legendary", "creature"}
	}
	c := &gameengine.Card{Name: name, AST: ast, Owner: owner, Types: append([]string(nil), types...)}
	if pt, ok := enterOrAttack1381PT[name]; ok {
		c.BasePower, c.BaseToughness = pt[0], pt[1]
	}
	return c
}

// enterOrAttack1381Enter builds a two-seat board (two Grizzly Bears, a
// Forest and a Sol Ring each; three cards in hand and twenty in library),
// puts name onto seat 0's battlefield and resolves everything it
// triggers.
func enterOrAttack1381Enter(t *testing.T, name string) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(enterOrAttack1381Rows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := gameengine.NewGameState(2, rand.New(rand.NewSource(7)), nil)
	gs.Cards = corpus
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	for s := 0; s < 2; s++ {
		for i := 0; i < 20; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, enterOrAttack1381Card(t, corpus, []string{"Grizzly Bears", "Forest"}[i%2], s))
		}
		for _, n := range []string{"Grizzly Bears", "Forest", "Lightning Bolt"} {
			gs.Seats[s].Hand = append(gs.Seats[s].Hand, enterOrAttack1381Card(t, corpus, n, s))
		}
		for _, n := range []string{"Grizzly Bears", "Grizzly Bears", "Forest", "Sol Ring"} {
			c := enterOrAttack1381Card(t, corpus, n, s)
			gs.Seats[s].Battlefield = append(gs.Seats[s].Battlefield, &gameengine.Permanent{
				Card: c, Controller: s, Owner: s, Timestamp: gs.NextTimestamp(),
				Counters: map[string]int{}, Flags: map[string]int{}})
		}
	}
	p := &gameengine.Permanent{Card: enterOrAttack1381Card(t, corpus, name, 0), Controller: 0, Owner: 0,
		Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}, SummoningSick: true}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	gameengine.FirePermanentETBTriggers(gs, p)
	gameengine.DrainStack(gs)
	return gs, p
}

func TestEnterOrAttack1381_SidisiMillsThreeOnce(t *testing.T) {
	gs, _ := enterOrAttack1381Enter(t, "Sidisi, Brood Tyrant")
	if got := 20 - len(gs.Seats[0].Library); got != 3 {
		t.Fatalf("Sidisi entering milled %d cards, want 3", got)
	}
}

func TestEnterOrAttack1381_KefkaEachPlayerDiscardsOnce(t *testing.T) {
	gs, _ := enterOrAttack1381Enter(t, "Kefka, Court Mage // Kefka, Ruler of Ruin")
	if got := len(gs.Seats[1].Graveyard); got != 1 {
		t.Fatalf("the opponent discarded %d cards to Kefka entering, want 1", got)
	}
}

func TestEnterOrAttack1381_KorvoldSacrificesOnce(t *testing.T) {
	gs, _ := enterOrAttack1381Enter(t, "Korvold, Fae-Cursed King")
	// 4 permanents + Korvold, minus the one it sacrifices.
	if got := len(gs.Seats[0].Battlefield); got != 4 {
		t.Fatalf("seat 0 has %d permanents after Korvold entered, want 4 (one sacrificed)", got)
	}
}

func TestEnterOrAttack1381_OmoPutsTwoEverythingCounters(t *testing.T) {
	gs, _ := enterOrAttack1381Enter(t, "Omo, Queen of Vesuva")
	n := 0
	for _, s := range gs.Seats {
		for _, p := range s.Battlefield {
			n += p.Counters["everything"]
		}
	}
	if n != 2 {
		t.Fatalf("Omo entering placed %d everything counters, want 2 (one land, one creature)", n)
	}
}

func TestEnterOrAttack1381_AniktheaLeavesOpponentsAlone(t *testing.T) {
	gs, _ := enterOrAttack1381Enter(t, "Anikthea, Hand of Erebos")
	if got := len(gs.Seats[1].Battlefield); got != 4 {
		t.Fatalf("opponent has %d permanents after Anikthea entered, want 4 (it exiles from your own graveyard)", got)
	}
	if got := len(gs.Seats[1].Exile); got != 0 {
		t.Fatalf("opponent exile has %d cards, want 0", got)
	}
}

func TestEnterOrAttack1381_BruseTarlOneCreatureUntilEndOfTurn(t *testing.T) {
	gs, _ := enterOrAttack1381Enter(t, "Bruse Tarl, Boorish Herder")
	count := func() int {
		n := 0
		for _, p := range gs.Seats[0].Battlefield {
			if p.IsCreature() && gs.HasKeywordOf(p, "double_strike") {
				n++
			}
		}
		return n
	}
	if got := count(); got != 1 {
		t.Fatalf("%d creatures have double strike after Bruse Tarl entered, want 1 (one target)", got)
	}
	gameengine.ScanExpiredDurations(gs, "ending", "cleanup")
	gs.InvalidateCharacteristicsCache()
	if got := count(); got != 0 {
		t.Fatalf("%d creatures still have double strike after the cleanup step, want 0", got)
	}
}
