package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1442: the remaining per_card "whenever one or more creatures ... deal
// combat damage to a player" handlers ran on combat_damage_player (once per
// creature that connected) and de-duplicated once per turn, so every extra
// creature left an empty trigger on the stack and a second combat the same
// turn did nothing. They now run on the combat damage step event, like
// Rev / Gonti / Grim Hireling (#1423). Each test is a real combat damage
// step with two qualifying attackers, run twice.

const alelaGroupRows = `
{"name": "Alela, Cunning Conqueror", "oracle_text": "Flying\nWhenever you cast your first spell during each opponent's turn, create a 1/1 black Faerie Rogue creature token with flying.\nWhenever one or more Faeries you control deal combat damage to a player, goad target creature that player controls.", "type_line": "Legendary Creature — Faerie Warlock", "mana_cost": "{2}{U}{B}", "cmc": 4.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "Alela, Cunning Conqueror", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "ordinal_trigger_tail", "args": ["your first spell during each opponent's turn, create a 1/1 black faerie rogue creature token with flying"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast your first spell during each opponent's turn, create a 1/1 black faerie rogue creature token with flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "group_combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "goad", "args": [{"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more faeries you control deal combat damage to a player, goad target creature that player controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func groupTwoCombats(gs *gameengine.GameState, attackers ...*gameengine.Permanent) {
	none := map[*gameengine.Permanent][]*gameengine.Permanent{}
	gameengine.DealCombatDamageStep(gs, attackers, none, false)
	for _, a := range attackers {
		a.Tapped = false
	}
	gameengine.DealCombatDamageStep(gs, attackers, none, false)
}

func groupTokensNamed(gs *gameengine.GameState, seat int, sub string) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsToken() && p.Card != nil && cardHasType(p.Card, sub) {
			n++
		}
	}
	return n
}

func TestOliviaOpulentOutlaw_OneTreasurePerCombat(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	addCombatSource(gs, 0, "Olivia, Opulent Outlaw")
	a := groupCDAttacker(gs, 0, 1, "Rogue A", 2)
	a.Card.Types = append(a.Card.Types, "rogue")
	b := groupCDAttacker(gs, 0, 1, "Pirate B", 2)
	b.Card.Types = append(b.Card.Types, "pirate")
	c := groupCDAttacker(gs, 0, 1, "Bear C", 2)

	none := map[*gameengine.Permanent][]*gameengine.Permanent{}
	gameengine.DealCombatDamageStep(gs, []*gameengine.Permanent{a, b, c}, none, false)
	if got := countStackPushes(gs, "Olivia, Opulent Outlaw"); got != 1 {
		t.Errorf("Olivia went on the stack %d times for one damaged player, want 1", got)
	}
	if got := countTreasuresOnBattlefield(gs, 0); got != 1 {
		t.Fatalf("first combat: %d Treasures, want 1", got)
	}
	gameengine.DealCombatDamageStep(gs, []*gameengine.Permanent{a, b, c}, none, false)
	if got := countTreasuresOnBattlefield(gs, 0); got != 2 {
		t.Fatalf("second combat: %d Treasures in total, want 2", got)
	}
}

func TestGoroGoroAndSatoru_DragonPerCombatFromCreaturesThatEntered(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	addCombatSource(gs, 0, "Goro-Goro and Satoru")
	a := groupCDAttacker(gs, 0, 1, "Fresh A", 2)
	a.SummoningSick = true
	b := groupCDAttacker(gs, 0, 1, "Fresh B", 2)
	b.SummoningSick = true
	groupTwoCombats(gs, a, b)
	if got := groupTokensNamed(gs, 0, "dragon"); got != 2 {
		t.Errorf("%d Dragon Spirits after two combats, want 2 (one per combat)", got)
	}

	// Seat 1's Goro-Goro: the handler read a damage_seat key the event
	// never carried, so it only ever worked for seat 0.
	gs = newGame(t, 2)
	gs.Turn, gs.Active = 4, 1
	addCombatSource(gs, 1, "Goro-Goro and Satoru")
	c := groupCDAttacker(gs, 1, 0, "Fresh C", 2)
	c.SummoningSick = true
	gameengine.DealCombatDamageStep(gs, []*gameengine.Permanent{c}, map[*gameengine.Permanent][]*gameengine.Permanent{}, false)
	if got := groupTokensNamed(gs, 1, "dragon"); got != 1 {
		t.Errorf("seat 1's Goro-Goro made %d Dragon Spirits, want 1", got)
	}

	// Creatures that did not enter this turn don't count.
	gs = newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	addCombatSource(gs, 0, "Goro-Goro and Satoru")
	d := groupCDAttacker(gs, 0, 1, "Old D", 2)
	gameengine.DealCombatDamageStep(gs, []*gameengine.Permanent{d}, map[*gameengine.Permanent][]*gameengine.Permanent{}, false)
	if got := groupTokensNamed(gs, 0, "dragon"); got != 0 {
		t.Errorf("a creature that didn't enter this turn made %d Dragon Spirits", got)
	}
}

func TestPrimoTheUnbounded_FractalSizedByDamageEachCombat(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	addCombatSource(gs, 0, "Primo, the Unbounded")
	a := groupCDAttacker(gs, 0, 1, "Zero A", 0)
	a.Counters = map[string]int{"+1/+1": 3}
	b := groupCDAttacker(gs, 0, 1, "Zero B", 0)
	b.Counters = map[string]int{"+1/+1": 2}
	none := map[*gameengine.Permanent][]*gameengine.Permanent{}
	gameengine.DealCombatDamageStep(gs, []*gameengine.Permanent{a, b}, none, false)
	gameengine.DrainStack(gs)
	if got := countStackPushes(gs, "Primo, the Unbounded"); got != 1 {
		t.Errorf("Primo went on the stack %d times for one damaged player, want 1", got)
	}
	var fractals []*gameengine.Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p != nil && p.IsToken() && cardHasType(p.Card, "fractal") {
			fractals = append(fractals, p)
		}
	}
	if len(fractals) != 1 || fractals[0].Counters["+1/+1"] != 5 {
		n := -1
		if len(fractals) == 1 {
			n = fractals[0].Counters["+1/+1"]
		}
		t.Errorf("%d Fractals (counters %d), want 1 Fractal with 5 counters", len(fractals), n)
	}
}

func TestTifaMartialArtist_TriggersOnPower7DamageDealers(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	addCombatSource(gs, 0, "Tifa, Martial Artist")
	// A 7-power creature that doesn't deal combat damage, and a small one
	// that does: the old gate fired on the bystander.
	big := addCombatSource(gs, 0, "Bystander Giant")
	big.Card.BasePower = 7
	small := groupCDAttacker(gs, 0, 1, "Small", 2)
	small.Tapped = true
	gameengine.DealCombatDamageStep(gs, []*gameengine.Permanent{small}, map[*gameengine.Permanent][]*gameengine.Permanent{}, false)
	gameengine.DrainStack(gs)
	if len(gs.PendingExtraCombats) != 0 || !small.Tapped {
		t.Error("Tifa triggered though no creature with power 7 or greater dealt combat damage")
	}

	gs = newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	addCombatSource(gs, 0, "Tifa, Martial Artist")
	a := groupCDAttacker(gs, 0, 1, "Giant A", 7)
	b := groupCDAttacker(gs, 0, 1, "Giant B", 8)
	a.Tapped, b.Tapped = true, true
	gameengine.DealCombatDamageStep(gs, []*gameengine.Permanent{a, b}, map[*gameengine.Permanent][]*gameengine.Permanent{}, false)
	gameengine.DrainStack(gs)
	if got := countStackPushes(gs, "Tifa, Martial Artist"); got != 1 {
		t.Errorf("Tifa went on the stack %d times for one damaged player, want 1", got)
	}
	if a.Tapped || b.Tapped {
		t.Error("Tifa did not untap the creatures")
	}
	if len(gs.PendingExtraCombats) != 1 {
		t.Errorf("%d extra combats pending after the first combat, want 1", len(gs.PendingExtraCombats))
	}
}

func TestNellyBorca_SharedDrawOncePerStep(t *testing.T) {
	gs := newGame(t, 3)
	gs.Turn, gs.Active = 3, 1
	addCombatSource(gs, 0, "Nelly Borca, Impulsive Accuser")
	for s := 0; s < 3; s++ {
		for i := 0; i < 5; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &gameengine.Card{Name: "Card", Owner: s})
		}
	}
	a := groupCDAttacker(gs, 1, 2, "Opp A", 2)
	b := groupCDAttacker(gs, 1, 2, "Opp B", 2)
	groupTwoCombats(gs, a, b)
	if got := len(gs.Seats[0].Hand); got != 2 {
		t.Errorf("Nelly's controller drew %d cards over two combats, want 2", got)
	}
	if got := len(gs.Seats[1].Hand); got != 2 {
		t.Errorf("the attacking player drew %d cards over two combats, want 2", got)
	}
	if got := len(gs.Seats[2].Hand); got != 0 {
		t.Errorf("the damaged player drew %d cards, want 0", got)
	}
}

// Alela's handler tapped a nonland permanent, which isn't on the card.
// With it gone the generic group dispatcher runs the printed "goad target
// creature that player controls".
func TestAlelaCunningConqueror_FaerieDamageGoads(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(alelaGroupRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Alela, Cunning Conqueror")
	if !ok {
		t.Fatal("no AST row")
	}
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	alela := addCombatSource(gs, 0, "Alela, Cunning Conqueror")
	alela.Card.AST = ast
	victim := addCombatSource(gs, 1, "Opp Bear")
	a := groupCDAttacker(gs, 0, 1, "Faerie A", 1)
	a.Card.Types = append(a.Card.Types, "faerie")
	b := groupCDAttacker(gs, 0, 1, "Faerie B", 1)
	b.Card.Types = append(b.Card.Types, "faerie")
	gameengine.DealCombatDamageStep(gs, []*gameengine.Permanent{a, b}, map[*gameengine.Permanent][]*gameengine.Permanent{}, false)
	gameengine.DrainStack(gs)
	if !gameengine.IsGoaded(victim, gs.Turn) {
		t.Error("the damaged player's creature was not goaded")
	}
	if victim.Tapped {
		t.Error("Alela tapped a permanent; the card goads")
	}
}
