package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Verbatim prod rows.
const skyclaveR16Rows = `{"name": "Nazgûl", "oracle_text": "Deathtouch\nWhen this creature enters, the Ring tempts you.\nWhenever the Ring tempts you, put a +1/+1 counter on each Wraith you control.\nA deck can have up to nine cards named Nazgûl.", "type_line": "Creature — Wraith Knight", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Nazgûl", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "ring_tempts_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, the ring tempts you"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ring_tempts_you", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "wraith", "quantifier": "each", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever the ring tempts you, put a +1/+1 counter on each wraith you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "deck_can_have_up_to", "args": ["nine"], "layer": null}, "raw": "a deck can have up to nine cards named ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sol Ring", "oracle_text": "{T}: Add {C}{C}.", "type_line": "Artifact", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Sol Ring", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}{c}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Atraxa, Grand Unifier", "oracle_text": "Flying, vigilance, deathtouch, lifelink\nWhen Atraxa enters, reveal the top ten cards of your library. For each card type, you may put a card of that type from among the revealed cards into your hand. Put the rest on the bottom of your library in a random order. (Artifact, battle, creature, enchantment, instant, land, planeswalker, and sorcery are card types.)", "type_line": "Legendary Creature — Phyrexian Angel", "mana_cost": "{3}{G}{W}{U}{B}", "cmc": 7.0, "colors": ["B", "G", "U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Atraxa, Grand Unifier", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Reveal", "kind": "reveal", "source": "library_top", "count": 10, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, reveal the top ten cards of your library"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["card type"]}, "modification": {"__ast_type__": "Modification", "kind": "for_each_rider", "args": ["card type", "you may put a card of that type from among the revealed cards into your hand"], "layer": null}, "raw": "for each card type, you may put a card of that type from among the revealed cards into your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "library_bottom", "args": [], "layer": null}, "raw": "put the rest on the bottom of your library in a random order"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Skyclave Apparition", "oracle_text": "When this creature enters, exile up to one target nonland, nontoken permanent you don't control with mana value 4 or less.\nWhen this creature leaves the battlefield, the exiled card's owner creates an X/X blue Illusion creature token, where X is the mana value of the exiled card.", "type_line": "Creature — Kor Spirit", "mana_cost": "{1}{W}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Skyclave Apparition", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "nonland", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, exile up to one target nonland, nontoken permanent you don't control with mana value 4 or less"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "type_leaves_battlefield", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["the exiled card's owner creates an x/x blue illusion creature token, where x is the mana value of the exiled card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature leaves the battlefield, the exiled card's owner creates an x/x blue illusion creature token, where x is the mana value of the exiled card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Tape r16 g1503 #1498-#1502: Skyclave Apparition died with a Nazgûl
// (mana value 3) exiled under it, and the leaves-the-battlefield trigger
// resolved as an untyped_effect: S2 never got its 3/3 Illusion. The
// exported ETB filter also dropped "nontoken", "you don't control" and
// "mana value 4 or less".
func TestSkyclaveApparitionR16_ExilesAndLeavesAnIllusion(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(skyclaveR16Rows))
	if err != nil {
		t.Fatal(err)
	}
	get := func(n string) *gameengine.Card {
		ast, ok := corpus.Get(n)
		if !ok {
			t.Fatalf("no row %s", n)
		}
		return &gameengine.Card{Name: n, AST: ast}
	}
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 37, 1, "main", "precombat_main"
	nazgul := addPerm(gs, 2, "Nazgûl", "creature", "wraith", "knight")
	nazgul.Card.AST = get("Nazgûl").AST
	nazgul.Card.CMC, nazgul.Card.ManaCostString = 3, "{2}{B}"
	nazgul.Card.BasePower, nazgul.Card.BaseToughness = 1, 2
	atraxa := addPerm(gs, 3, "Atraxa, Grand Unifier", "legendary", "creature", "phyrexian", "angel")
	atraxa.Card.AST = get("Atraxa, Grand Unifier").AST
	atraxa.Card.CMC, atraxa.Card.ManaCostString = 7, "{3}{G}{W}{U}{B}"
	atraxa.Card.BasePower, atraxa.Card.BaseToughness = 7, 7
	own := addPerm(gs, 1, "Sol Ring", "artifact")
	own.Card.AST = get("Sol Ring").AST
	own.Card.CMC, own.Card.ManaCostString = 1, "{1}"

	sky := get("Skyclave Apparition")
	sky.Owner, sky.Types, sky.TypeLine = 1, []string{"creature", "kor", "spirit"}, "creature — kor spirit"
	sky.CMC, sky.ManaCostString, sky.BasePower, sky.BaseToughness = 3, "{1}{W}{W}", 2, 2
	gs.Seats[1].Hand = append(gs.Seats[1].Hand, sky)
	gameengine.AddMana(gs, gs.Seats[1], "W", 3, "probe")
	if err := gameengine.CastSpell(gs, 1, sky, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	onBF := func(seat int, p *gameengine.Permanent) bool {
		for _, q := range gs.Seats[seat].Battlefield {
			if q == p {
				return true
			}
		}
		return false
	}
	if onBF(2, nazgul) {
		t.Fatal("Skyclave Apparition did not exile the opponent's mana value 3 Nazgûl")
	}
	if !onBF(3, atraxa) || !onBF(1, own) {
		t.Fatal("Skyclave Apparition exiled a mana value 7 permanent or its controller's own permanent")
	}
	var skyPerm *gameengine.Permanent
	for _, p := range gs.Seats[1].Battlefield {
		if p.Card == sky {
			skyPerm = p
		}
	}
	if skyPerm == nil {
		t.Fatal("Skyclave Apparition is not on the battlefield")
	}
	gameengine.DestroyPermanent(gs, skyPerm, nil)
	gameengine.DrainStack(gs)
	var illusion *gameengine.Permanent
	for _, p := range gs.Seats[2].Battlefield {
		if p.IsToken() && strings.Contains(p.Card.Name, "Illusion") {
			illusion = p
		}
	}
	if illusion == nil {
		t.Fatal("the Nazgûl's owner (S2) got no Illusion token when Skyclave Apparition left the battlefield")
	}
	if illusion.Power() != 3 || illusion.Toughness() != 3 {
		t.Fatalf("Illusion is %d/%d, want 3/3", illusion.Power(), illusion.Toughness())
	}
	for _, ev := range gs.EventLog {
		if ev.Kind == "untyped_effect" && ev.Source == "Skyclave Apparition" {
			t.Fatal("the leaves-the-battlefield ability also went on the stack as an untyped_effect that does nothing")
		}
	}
}
