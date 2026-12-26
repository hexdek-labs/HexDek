package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1372 remainder: Emiel the Blessed's per_card OnActivated handler
// flickered the creature itself and then the parsed "{3}: Exile another
// target creature you control, then return it to the battlefield under its
// owner's control" flickered it again (two ETBs per activation). The
// handler also implemented an ability the card doesn't have ("if it was
// returned by Emiel, you may pay {G}{W}. If you do, create a 3/3 green
// Beast creature token"), charging 2 more mana for a Beast, and returned
// the creature under Emiel's controller instead of its owner. The parsed
// ability does the printed thing, so the handler is gone.

func emielGame(t *testing.T) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(emielRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Emiel the Blessed")
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(7)), nil)
	gs.Cards = corpus
	gs.EventPolicy = gameengine.EventLogFull
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	e := &gameengine.Permanent{Card: &gameengine.Card{Name: "Emiel the Blessed", AST: ast, Owner: 0, Types: []string{"legendary", "creature", "unicorn"}, BasePower: 4, BaseToughness: 4},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, e)
	return gs, e
}

func emielAddCreature(gs *gameengine.GameState, owner, controller int, name string) *gameengine.Permanent {
	p := &gameengine.Permanent{Card: &gameengine.Card{Name: name, Owner: owner, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2},
		Controller: controller, Owner: owner, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[controller].Battlefield = append(gs.Seats[controller].Battlefield, p)
	return p
}

func TestEmiel_FlickersOnceForThreeAndMakesNoBeast(t *testing.T) {
	gs, e := emielGame(t)
	bear := emielAddCreature(gs, 0, 0, "Bear")
	gameengine.AddMana(gs, gs.Seats[0], "C", 6, "test")
	if err := gameengine.ActivateAbility(gs, 0, e, 0, []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: bear}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	gameengine.DrainStack(gs)
	flickers := 0
	for _, ev := range gs.EventLog {
		if ev.Kind == "flicker" {
			flickers++
		}
	}
	if flickers != 1 {
		t.Errorf("%d flickers, want 1", flickers)
	}
	for _, p := range gs.Seats[0].Battlefield {
		if strings.Contains(strings.ToLower(p.Card.DisplayName()), "beast") {
			t.Errorf("a %s was created; Emiel makes no tokens", p.Card.DisplayName())
		}
	}
	if got := gs.Seats[0].Mana.Total(); got != 3 {
		t.Errorf("%d mana left of 6, want 3 (only {3} paid)", got)
	}
}

func TestEmiel_ReturnsAStolenCreatureToItsOwner(t *testing.T) {
	gs, e := emielGame(t)
	stolen := emielAddCreature(gs, 2, 0, "Borrowed Bear")
	gameengine.AddMana(gs, gs.Seats[0], "C", 3, "test")
	if err := gameengine.ActivateAbility(gs, 0, e, 0, []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: stolen}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	gameengine.DrainStack(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == stolen.Card {
			t.Fatal("the flickered creature came back under Emiel's controller, not its owner")
		}
	}
	found := false
	for _, p := range gs.Seats[2].Battlefield {
		if p.Card == stolen.Card {
			found = true
		}
	}
	if !found {
		t.Fatal("the flickered creature is not on its owner's battlefield")
	}
}

// Verbatim prod ast_dataset.jsonl rows.
const emielRow = `
{"name": "Emiel the Blessed", "oracle_text": "{3}: Exile another target creature you control, then return it to the battlefield under its owner's control.\nWhenever another creature you control enters, you may pay {G/W}. If you do, put a +1/+1 counter on it. If it's a Unicorn, put two +1/+1 counters on it instead. ({G/W} can be paid with either {G} or {W}.)", "type_line": "Legendary Creature — Unicorn", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Emiel the Blessed", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["other"]}, "until": null, "face_down": false}, {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "that_card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}]}, "timing_restriction": null, "raw": "{3}: exile another target creature you control, then return it to the battlefield under its owner's control"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_typed_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["pay {g/w}"]}, "body": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another creature you control enters, you may pay {g/w}. if you do, put a +1/+1 counter on it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["it's a unicorn", "put two +1/+1 counters on it instead"], "layer": null}, "raw": "if it's a unicorn, put two +1/+1 counters on it instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
