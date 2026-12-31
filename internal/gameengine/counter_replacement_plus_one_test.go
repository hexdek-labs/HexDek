package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "If one or more counters would be put on an artifact or creature you
// control, that many plus one of each of those kinds of counters are put on
// that permanent instead." Only Hardened Scales, Conclave Mentor and Ozolith
// were registered (by name), so Winding Constrictor and every other card
// with the same replacement added nothing. Rows are verbatim export entries.
const counterPlusOneRows = `
{"name": "Winding Constrictor", "oracle_text": "If one or more counters would be put on an artifact or creature you control, that many plus one of each of those kinds of counters are put on that permanent instead.\nIf you would get one or more counters, you get that many plus one of each of those kinds of counters instead.", "type_line": "Creature — Snake", "mana_cost": "{B}{G}", "cmc": 2.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Winding Constrictor", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": ["if one or more counters would be put"], "layer": null}, "raw": "if one or more counters would be put on an artifact or creature you control, that many plus one of each of those kinds of counters are put on that permanent instead"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["you would get one or more counters", "you get that many plus one of each of those kinds of counters instead"], "layer": null}, "raw": "if you would get one or more counters, you get that many plus one of each of those kinds of counters instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kami of Whispered Hopes", "oracle_text": "If one or more +1/+1 counters would be put on a permanent you control, that many plus one +1/+1 counters are put on that permanent instead.\n{T}: Add X mana of any one color, where X is this creature's power.", "type_line": "Creature — Spirit", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Kami of Whispered Hopes", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "counters_would_be_put", "args": ["+1/+1", "a_permanent_you_control"], "layer": null}, "that many plus one +1/+1 counters are put on that permanent instead"], "layer": null}, "raw": "if one or more +1/+1 counters would be put on a permanent you control, that many plus one +1/+1 counters are put on that permanent instead"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add x mana of any one color, where x is this creature's power"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func counterPlusOneGame(t *testing.T, name string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(counterPlusOneRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(122)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	p := addBattlefieldWithAST(gs, 0, name, 2, 3, ast, "creature")
	RegisterReplacementsForPermanent(gs, p)
	return gs, p
}

func TestCounterPlusOne_WindingConstrictor(t *testing.T) {
	gs, _ := counterPlusOneGame(t, "Winding Constrictor")
	ballista := addBattlefield(gs, 0, "Walking Ballista", 0, 0, "artifact", "creature")
	if n := PutCountersTriggered(gs, ballista, "+1/+1", 2, ballista); n != 3 {
		t.Fatalf("two +1/+1 counters on an artifact creature you control become three, got %d", n)
	}
	rock := addBattlefield(gs, 0, "Everflowing Chalice", 0, 0, "artifact")
	if n := PutCountersTriggered(gs, rock, "charge", 1, rock); n != 2 {
		t.Fatalf("any kind of counter on an artifact you control gets one more, got %d", n)
	}
	theirs := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature")
	if n := PutCountersTriggered(gs, theirs, "+1/+1", 1, theirs); n != 1 {
		t.Fatalf("an opponent's creature is unchanged, got %d", n)
	}
	land := addBattlefield(gs, 0, "Forest", 0, 0, "land")
	if n := PutCountersTriggered(gs, land, "+1/+1", 1, land); n != 1 {
		t.Fatalf("a land is not an artifact or creature, got %d", n)
	}
}

// Sibling (not on the benchmark): Kami of Whispered Hopes adds one to
// +1/+1 counters on any permanent you control, and only +1/+1 counters.
func TestCounterPlusOne_KamiOfWhisperedHopes(t *testing.T) {
	gs, _ := counterPlusOneGame(t, "Kami of Whispered Hopes")
	land := addBattlefield(gs, 0, "Forest", 0, 0, "land")
	if n := PutCountersTriggered(gs, land, "+1/+1", 1, land); n != 2 {
		t.Fatalf("a +1/+1 counter on a permanent you control becomes two, got %d", n)
	}
	rock := addBattlefield(gs, 0, "Everflowing Chalice", 0, 0, "artifact")
	if n := PutCountersTriggered(gs, rock, "charge", 1, rock); n != 1 {
		t.Fatalf("other kinds of counters are unchanged, got %d", n)
	}
}
