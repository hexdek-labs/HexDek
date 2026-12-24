package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "As long as this creature is paired with another creature, each of those
// creatures gets +4/+4" (Wolfir Silverheart) was a raw-text static nothing
// read: the pair dealt printed damage (tape r3 g203 #1179-#1183). Rows are
// verbatim prod ast_dataset.jsonl entries.
const soulbondRows = `
{"name": "Wingcrafter", "oracle_text": "Soulbond (You may pair this creature with another unpaired creature when either enters. They remain paired for as long as you control both of them.)\nAs long as this creature is paired with another creature, both creatures have flying.", "type_line": "Creature — Human Wizard", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Wingcrafter", "abilities": [{"__ast_type__": "Keyword", "name": "soulbond", "args": [], "raw": "soulbond"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as this creature is paired with another creature, both creatures have flying"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as this creature is paired with another creature, both creatures have flying"], "layer": null}, "raw": "as long as this creature is paired with another creature, both creatures have flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wolfir Silverheart", "oracle_text": "Soulbond (You may pair this creature with another unpaired creature when either enters. They remain paired for as long as you control both of them.)\nAs long as this creature is paired with another creature, each of those creatures gets +4/+4.", "type_line": "Creature — Wolf Warrior", "mana_cost": "{3}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Wolfir Silverheart", "abilities": [{"__ast_type__": "Keyword", "name": "soulbond", "args": [], "raw": "soulbond"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as this creature is paired with another creature, each of those creatures gets +4/+4"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as this creature is paired with another creature, each of those creatures gets +4/+4"], "layer": null}, "raw": "as long as this creature is paired with another creature, each of those creatures gets +4/+4"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func soulbondAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(soulbondRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func castSoulbond(t *testing.T, gs *GameState, name string, pow, tough int, cmc int) *Permanent {
	t.Helper()
	card := &Card{Name: name, Owner: 0, Types: []string{"creature"}, CMC: cmc,
		BasePower: pow, BaseToughness: tough, AST: soulbondAST(t, name)}
	sbCast(t, gs, card, cmc)
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == card {
			return p
		}
	}
	t.Fatalf("%s did not enter", name)
	return nil
}

func TestSoulbond_WolfirSilverheartPairGetsPlus4(t *testing.T) {
	gs := sbGame(t)
	stalker := addBattlefield(gs, 0, "Oakshade Stalker", 3, 3, "creature")
	wolfir := castSoulbond(t, gs, "Wolfir Silverheart", 4, 4, 5)
	if !IsPaired(wolfir) || !IsPaired(stalker) {
		t.Fatal("Wolfir Silverheart did not pair with the Stalker")
	}
	if got := gs.PowerOf(wolfir); got != 8 {
		t.Errorf("paired Wolfir Silverheart power %d, want 8", got)
	}
	if got := gs.PowerOf(stalker); got != 7 {
		t.Errorf("paired Oakshade Stalker power %d, want 7", got)
	}
	// The pair breaks when the partner leaves; the bonus goes with it.
	DestroyPermanent(gs, stalker, nil)
	if got := gs.PowerOf(wolfir); got != 4 {
		t.Errorf("unpaired Wolfir Silverheart power %d, want 4", got)
	}
}

func TestSoulbond_WingcrafterPairHasFlying(t *testing.T) {
	gs := sbGame(t)
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	other := addBattlefield(gs, 1, "Opposing Bear", 2, 2, "creature")
	wing := castSoulbond(t, gs, "Wingcrafter", 1, 1, 3)
	if !gs.HasKeywordOf(bear, "flying") || !gs.HasKeywordOf(wing, "flying") {
		t.Errorf("Wingcrafter's pair should both have flying (bear=%v, wingcrafter=%v)",
			gs.HasKeywordOf(bear, "flying"), gs.HasKeywordOf(wing, "flying"))
	}
	if gs.HasKeywordOf(other, "flying") {
		t.Errorf("an unpaired opposing creature gained flying")
	}
}
