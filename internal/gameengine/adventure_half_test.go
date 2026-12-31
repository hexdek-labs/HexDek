package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Casting an Adventurer card as its Adventure (CR 715.3b/715.3d): the half
// is cast as a spell with its own cost, type and text, resolves, and is
// exiled with the creature castable from exile. CastAdventure used to pay,
// exile and grant without casting the half, so Stomp dealt no damage.
// Rows are verbatim export entries; four seats.
const adventureRows = `{"name": "Bonecrusher Giant // Stomp", "oracle_text": "Whenever this creature becomes the target of a spell, this creature deals 2 damage to that spell's controller.", "type_line": "Creature — Giant // Instant — Adventure", "mana_cost": "{2}{R} // {1}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Bonecrusher Giant // Stomp", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "becomes_target", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "cast_trigger_tail", "args": ["a spell, this creature deals 2 damage to that spell's controller"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature becomes the target of a spell, this creature deals 2 damage to that spell's controller"}, {"__ast_type__": "Keyword", "name": "adventure", "args": ["{1}{R}"], "raw": "Instant — Adventure"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": [{"__ast_type__": "CardAST", "name": "Stomp", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": [{"__ast_type__": "Replacement", "kind": "replacement", "trigger_event": "damage_prevention", "replacement": {"__ast_type__": "Modification", "kind": "suppress_prevention", "args": [], "layer": null}}, "damage can't be prevented this turn", "no_prevent"], "layer": null}, "raw": "damage can't be prevented this turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 2 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}]}, "faces": [{"name": "Stomp", "oracle_text": "Damage can't be prevented this turn. Stomp deals 2 damage to any target.", "type_line": "Instant — Adventure", "mana_cost": "{1}{R}"}]}
{"name": "Lovestruck Beast // Heart's Desire", "oracle_text": "This creature can't attack unless you control a 1/1 creature.\nCreate a 1/1 white Human creature token. (Then exile this card. You may cast the creature later from exile.)", "type_line": "Creature — Beast Noble // Sorcery — Adventure", "mana_cost": "{2}{G} // {G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Lovestruck Beast // Heart's Desire", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["conditional_attack", "this creature can't attack unless"], "layer": null}, "raw": "this creature can't attack unless you control a 1/1 creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["white", "human"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "create a 1/1 white human creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func adventureCard(t *testing.T, name string, owner int) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(adventureRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return &Card{Name: name, Owner: owner, AST: ast}
}

func TestAdventure_StompThenGiantFromExile(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(715)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
	}
	c := adventureCard(t, "Bonecrusher Giant // Stomp", 0)
	c.ManaCostString, c.CMC, c.Types, c.TypeLine = "{2}{R} // {1}{R}", 3, []string{"creature", "giant"}, "creature — giant"
	c.AltFaceTypeLine, c.BasePower, c.BaseToughness = "instant — adventure", 4, 3
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
	AddMana(gs, gs.Seats[0], "R", 2, "probe")
	if err := CastAdventureTargets(gs, 0, c, -1, []Target{{Kind: TargetKindSeat, Seat: 2}}); err != nil {
		t.Fatalf("cast Stomp: %v", err)
	}
	DrainStack(gs)
	if gs.Seats[2].Life != 38 {
		t.Fatalf("Stomp should deal 2 to seat 2, life=%d", gs.Seats[2].Life)
	}
	if len(gs.Seats[0].Exile) != 1 || gs.Seats[0].Exile[0] != c {
		t.Fatalf("a resolved Adventure is exiled, exile=%v graveyard=%v", gs.Seats[0].Exile, gs.Seats[0].Graveyard)
	}
	if c.DisplayName() != "Bonecrusher Giant // Stomp" || c.ManaCostString != "{2}{R} // {1}{R}" || !cardHasType(c, "creature") {
		t.Fatalf("off the stack the card is the Giant again: %q %q %v", c.DisplayName(), c.ManaCostString, c.Types)
	}
	AddMana(gs, gs.Seats[0], "R", 3, "probe")
	if _, err := CastFromZone(gs, 0, c, ZoneExile, NewAdventureCreatureCastPermission(3), nil); err != nil {
		t.Fatalf("cast the Giant from exile: %v", err)
	}
	DrainStack(gs)
	found := false
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == c {
			found = true
		}
	}
	if !found {
		t.Fatal("the Giant should be on the battlefield")
	}
}

// Sibling (not on the benchmark): Lovestruck Beast's sorcery Adventure,
// Heart's Desire ("Create a 1/1 white Human creature token."). The 2026
// export carries no Adventure face for this row, so the face is built here
// from the printed text.
func TestAdventure_HeartsDesireSorcery(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(716)), nil)
	gs.Active, gs.Phase, gs.Step = 3, "main", "precombat_main"
	c := adventureCard(t, "Lovestruck Beast // Heart's Desire", 3)
	c.ManaCostString, c.CMC, c.Types, c.TypeLine = "{2}{G} // {G}", 3, []string{"creature", "beast", "noble"}, "creature — beast noble"
	c.AltFaceTypeLine, c.BasePower, c.BaseToughness = "sorcery — adventure", 5, 5
	c.AST.Faces = []*gameast.CardAST{{Name: "Heart's Desire", Abilities: []gameast.Ability{
		&gameast.Static{Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{
			&gameast.CreateToken{Count: gameast.NumberOrRef{IsInt: true, Int: 1}, PT: &[2]int{1, 1}, Types: []string{"white", "human"}},
		}}, Raw: "create a 1/1 white human creature token"},
	}}}
	gs.Seats[3].Hand = append(gs.Seats[3].Hand, c)
	AddMana(gs, gs.Seats[3], "G", 1, "probe")
	if err := CastAdventure(gs, 3, c, -1); err != nil {
		t.Fatalf("cast Heart's Desire: %v", err)
	}
	DrainStack(gs)
	humans := 0
	for _, p := range gs.Seats[3].Battlefield {
		if strings.Contains(strings.ToLower(p.Card.Name), "human") {
			humans++
		}
	}
	if humans != 1 || len(gs.Seats[3].Exile) != 1 {
		t.Fatalf("Heart's Desire makes a Human and is exiled: humans=%d exile=%d", humans, len(gs.Seats[3].Exile))
	}
}
