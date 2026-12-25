package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1465 (tape r4): the per_card trigger gate reads a card's printed
// trigger conditions from its AST text, but Coram and Sauron export as a
// "<long-tail:...>" placeholder, so the gate could not read them and
// Coram's "Whenever Coram attacks" handler went on the stack for every
// attacking creature (67 empty triggers in six games). astload now keeps
// the oracle text for placeholder cards and the gate falls back to it.
// Varina's "Whenever you attack with one or more Zombies" triggered once
// per attacking creature: "whenever you attack" is once per declaration.
// Rows are the verbatim prod ast_dataset.jsonl entries.
const scopeOracleRows = `
{"name": "Coram, the Undertaker", "oracle_text": "Coram gets +X/+0, where X is the greatest power among creature cards in all graveyards.\nWhenever Coram attacks, each player mills a card.\nDuring each of your turns, you may play a land and cast a spell from among cards in graveyards that were put there from libraries this turn.", "type_line": "Legendary Creature — Human Warrior", "mana_cost": "{1}{B}{R}{G}", "cmc": 4.0, "colors": ["B", "G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Coram, the Undertaker", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["coram_the_undertaker"], "layer": null}, "raw": "<long-tail:coram_the_undertaker>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sauron, the Necromancer", "oracle_text": "Menace\nWhenever Sauron attacks, exile target creature card from your graveyard. Create a tapped and attacking token that's a copy of that card, except it's a 3/3 black Wraith with menace. At the beginning of the next end step, exile that token unless Sauron is your Ring-bearer.", "type_line": "Legendary Creature — Avatar Horror", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Sauron, the Necromancer", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["sauron_the_necromancer"], "layer": null}, "raw": "<long-tail:sauron_the_necromancer>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Varina, Lich Queen", "oracle_text": "Whenever you attack with one or more Zombies, draw that many cards, then discard that many cards. You gain that much life.\n{2}, Exile two cards from your graveyard: Create a tapped 2/2 black Zombie creature token.", "type_line": "Legendary Creature — Zombie Wizard", "mana_cost": "{1}{W}{U}{B}", "cmc": 4.0, "colors": ["B", "U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Varina, Lich Queen", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "with_modifier", "args": ["with one or more zombies, draw that many cards, then discard that many cards"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you attack with one or more zombies, draw that many cards, then discard that many cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain that much life"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["exile two cards from your graveyard"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [2, 2], "types": ["zombie"], "color": ["B"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": true}, "timing_restriction": null, "raw": "{2}, exile two cards from your graveyard: create a tapped 2/2 black zombie creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func scopeOracleCard(t *testing.T, gs *gameengine.GameState, seat int, name string) *gameengine.Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(scopeOracleRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %s", name)
	}
	p := addPerm(gs, seat, name, "legendary", "creature")
	p.Card.AST = ast
	p.Card.BaseToughness = 3
	return p
}

func TestScopeOracle1465_PlaceholderCoramOnlyOnItsOwnAttack(t *testing.T) {
	gs := newGame(t, 2)
	coram := scopeOracleCard(t, gs, 0, "Coram, the Undertaker")
	if coram.Card.AST.OracleText == "" {
		t.Fatal("astload kept no oracle text for a placeholder card")
	}
	bear := addPerm(gs, 0, "Grizzly Bears", "creature")
	bear.Card.BaseToughness = 2
	declare(coram, bear)
	addLibrary(gs, 0, "A", "B", "C")
	addLibrary(gs, 1, "D", "E", "F")
	fireAttack(gs, bear)
	if got := perCardPushes(gs, "Coram, the Undertaker"); got != 0 {
		t.Fatalf("Coram put %d trigger(s) on the stack when another creature attacked, want 0", got)
	}
	fireAttack(gs, coram)
	if got := perCardPushes(gs, "Coram, the Undertaker"); got != 1 {
		t.Fatalf("Coram triggered %d time(s) when it attacked, want 1", got)
	}
	if len(gs.Seats[1].Graveyard) != 1 {
		t.Fatalf("opponent milled %d, want 1", len(gs.Seats[1].Graveyard))
	}
}

func TestScopeOracle1465_VarinaOncePerAttack(t *testing.T) {
	gs := newGame(t, 2)
	varina := scopeOracleCard(t, gs, 0, "Varina, Lich Queen")
	z1 := addPerm(gs, 0, "Zombie A", "creature", "zombie")
	z2 := addPerm(gs, 0, "Zombie B", "creature", "zombie")
	z1.Card.BaseToughness, z2.Card.BaseToughness = 2, 2
	declare(z1, z2)
	addLibrary(gs, 0, "A", "B", "C", "D")
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, &gameengine.Card{Name: "X", Owner: 0}, &gameengine.Card{Name: "Y", Owner: 0})
	fireAttack(gs, z1)
	fireAttack(gs, z2)
	if got := perCardPushes(gs, "Varina, Lich Queen"); got != 1 {
		t.Fatalf("Varina put %d trigger(s) on the stack for one two-Zombie attack, want 1", got)
	}
	_ = varina
}
