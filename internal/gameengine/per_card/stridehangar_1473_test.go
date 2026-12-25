package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1473 (tape r4 g305): Stridehangar Automaton did nothing — no Thopter
// with the Gremlin or Construct tokens, and "Thopters you control get
// +1/+1" (a bare parsed_tail) registered no anthem. The parsed_tail lord
// fix also covers ~25 cards such as Liliana's Mastery. Rows are the
// verbatim prod ast_dataset.jsonl entries.
const stridehangarRows = `
{"name": "Stridehangar Automaton", "oracle_text": "Thopters you control get +1/+1.\nIf one or more artifact tokens would be created under your control, those tokens plus an additional 1/1 colorless Thopter artifact creature token with flying are created instead.", "type_line": "Artifact Creature — Construct", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Stridehangar Automaton", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["thopters you control get +1/+1"], "layer": null}, "raw": "thopters you control get +1/+1"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["one or more artifact tokens would be created under your control", "those tokens plus an additional 1/1 colorless thopter artifact creature token with flying are created instead"], "layer": null}, "raw": "if one or more artifact tokens would be created under your control, those tokens plus an additional 1/1 colorless thopter artifact creature token with flying are created instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Liliana's Mastery", "oracle_text": "Zombies you control get +1/+1.\nWhen this enchantment enters, create two 2/2 black Zombie creature tokens.", "type_line": "Enchantment", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Liliana's Mastery", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["zombies you control get +1/+1"], "layer": null}, "raw": "zombies you control get +1/+1"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 2, "pt": [2, 2], "types": ["black", "zombie"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment enters, create two 2/2 black zombie creature tokens"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func stridehangarPerm(t *testing.T, gs *gameengine.GameState, seat int, name string) *gameengine.Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(stridehangarRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %s", name)
	}
	p := addPerm(gs, seat, name, "artifact", "creature", "construct")
	p.Card.AST = ast
	p.Card.BasePower, p.Card.BaseToughness = 2, 2
	gameengine.FirePermanentETBTriggers(gs, p)
	gs.InvalidateCharacteristicsCache()
	return p
}

func thopters(gs *gameengine.GameState, seat int) []*gameengine.Permanent {
	var out []*gameengine.Permanent
	for _, p := range gs.Seats[seat].Battlefield {
		if p.IsToken() && p.Card.Name == "Thopter Token" {
			out = append(out, p)
		}
	}
	return out
}

func TestStridehangar1473_ArtifactTokenBringsAThopter(t *testing.T) {
	gs := newGame(t, 2)
	stridehangarPerm(t, gs, 0, "Stridehangar Automaton")
	gameengine.CreateClueToken(gs, 0)
	th := thopters(gs, 0)
	if len(th) != 1 {
		t.Fatalf("%d Thopters after creating a Clue, want 1", len(th))
	}
	if !gs.HasKeywordOf(th[0], "flying") {
		t.Fatal("the Thopter lacks flying")
	}
	if p, tg := gs.PowerOf(th[0]), gs.ToughnessOf(th[0]); p != 2 || tg != 2 {
		t.Fatalf("Thopter is %d/%d, want 2/2 (1/1 + 'Thopters you control get +1/+1')", p, tg)
	}
	if got := perCardStackPushes(gs, "Stridehangar Automaton"); got != 0 {
		t.Fatalf("Stridehangar put %d abilities on the stack; it is a replacement effect", got)
	}
}

func TestStridehangar1473_NoThopterForNonArtifactOrOpponentsTokens(t *testing.T) {
	gs := newGame(t, 2)
	stridehangarPerm(t, gs, 0, "Stridehangar Automaton")
	gameengine.CreateCreatureToken(gs, 0, "Soldier Token", []string{"creature", "soldier"}, 1, 1)
	gameengine.CreateClueToken(gs, 1)
	if n := len(thopters(gs, 0)) + len(thopters(gs, 1)); n != 0 {
		t.Fatalf("%d Thopters for a nonartifact token / an opponent's Clue, want 0", n)
	}
}

func TestParsedTailLord1473_LilianasMasteryAnthem(t *testing.T) {
	gs := newGame(t, 2)
	stridehangarPerm(t, gs, 0, "Liliana's Mastery")
	z := addPerm(gs, 0, "Walking Corpse", "creature", "zombie")
	z.Card.TypeLine = "Creature — Zombie"
	z.Card.BasePower, z.Card.BaseToughness = 2, 2
	other := addPerm(gs, 0, "Grizzly Bears", "creature", "bear")
	other.Card.TypeLine = "Creature — Bear"
	other.Card.BasePower, other.Card.BaseToughness = 2, 2
	theirs := addPerm(gs, 1, "Opposing Zombie", "creature", "zombie")
	theirs.Card.TypeLine = "Creature — Zombie"
	theirs.Card.BasePower, theirs.Card.BaseToughness = 2, 2
	gs.InvalidateCharacteristicsCache()
	if gs.PowerOf(z) != 3 || gs.ToughnessOf(z) != 3 {
		t.Fatalf("your Zombie is %d/%d, want 3/3", gs.PowerOf(z), gs.ToughnessOf(z))
	}
	if gs.PowerOf(other) != 2 || gs.PowerOf(theirs) != 2 {
		t.Fatalf("non-Zombie %d, opponent's Zombie %d: want both unbuffed (2)", gs.PowerOf(other), gs.PowerOf(theirs))
	}
}
