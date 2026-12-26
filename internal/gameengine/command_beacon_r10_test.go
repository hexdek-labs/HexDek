package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r10 g904: Command Beacon was sacrificed to put Sin into its owner's
// hand, and the commander-zone redirect (CR 903.9b, an owner's "may")
// sent it straight back to the command zone, so the land did nothing. In
// a real commander game the redirect is registered for every commander;
// the r6 test ran without it. Row is the verbatim prod ast_dataset.jsonl
// entry.
const commandBeaconR10Row = `
{"name": "Command Beacon", "oracle_text": "{T}: Add {C}.\n{T}, Sacrifice this land: Put your commander into your hand from the command zone.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Command Beacon", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["put your commander into your hand from the command zone"], "layer": null}, "timing_restriction": null, "raw": "{t}, sacrifice this land: put your commander into your hand from the command zone"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestCommandBeacon_CommanderGameRedirectDoesNotUndoIt(t *testing.T) {
	gs := newCommanderGame(t, 4, "A", "B", "Sin, Spira's Punishment", "D")
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(commandBeaconR10Row)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Command Beacon")
	cmdr := gs.Seats[2].CommandZone[0]
	gs.Active = 2
	beacon := addBattlefield(gs, 2, "Command Beacon", 0, 0, "land")
	beacon.Card.AST = ast
	if err := ActivateAbility(gs, 2, beacon, 1, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	inHand := false
	for _, c := range gs.Seats[2].Hand {
		inHand = inHand || c == cmdr
	}
	if !inHand {
		t.Fatalf("the commander is not in its owner's hand (command zone %d cards)", len(gs.Seats[2].CommandZone))
	}
}

// The redirect still applies to a commander bounced from the battlefield.
func TestCommandBeacon_RedirectStillAppliesFromTheBattlefield(t *testing.T) {
	gs := newCommanderGame(t, 4, "A", "B", "Sin, Spira's Punishment", "D")
	cmdr := gs.Seats[2].CommandZone[0]
	gs.Seats[2].CommandZone = nil
	p := &Permanent{Card: cmdr, Controller: 2, Owner: 2, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[2].Battlefield = append(gs.Seats[2].Battlefield, p)
	BouncePermanent(gs, p, nil, "hand")
	inCZ := false
	for _, c := range gs.Seats[2].CommandZone {
		inCZ = inCZ || c == cmdr
	}
	if !inCZ {
		t.Fatal("a bounced commander was not redirected to the command zone")
	}
}
