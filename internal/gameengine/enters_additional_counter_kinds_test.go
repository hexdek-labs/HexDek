package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Enters with an additional counter" variants the #1858 part did not read:
// a non-+1/+1 counter (Tayam, Luminous Enigma: vigilance), a type union
// with a mana-value split (Thunderous Velocipede: 1 counter if mana value
// 4 or less, else 3) and a graveyard source (Dearly Departed). The
// creature entered with no counter. 4 seats; verbatim prod
// ast_dataset.jsonl rows.

func eacKindsAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(eacKindsRows)))
	if err != nil {
		t.Fatal(err)
	}
	a, _ := c.Get(name)
	if a == nil {
		t.Fatalf("no AST for %s", name)
	}
	return a
}

func eacKindsGame() *GameState {
	gs := NewGameState(4, rand.New(rand.NewSource(89)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
	}
	return gs
}

func eacKindsCast(t *testing.T, gs *GameState, seat int, c *Card) *Permanent {
	t.Helper()
	gs.Active = seat
	gs.Seats[seat].Hand = append(gs.Seats[seat].Hand, c)
	AddMana(gs, gs.Seats[seat], "any", 8, "test")
	if err := CastSpell(gs, seat, c, nil); err != nil {
		t.Fatalf("cast %s: %v", c.Name, err)
	}
	DrainStack(gs)
	for _, p := range gs.Seats[seat].Battlefield {
		if p.Card == c {
			return p
		}
	}
	t.Fatalf("%s did not enter", c.Name)
	return nil
}

func TestEntersAdditionalCounter_ThunderousVelocipede(t *testing.T) {
	gs := eacKindsGame()
	addBattlefieldWithAST(gs, 0, "Thunderous Velocipede", 5, 5, eacKindsAST(t, "Thunderous Velocipede"), "artifact", "vehicle")
	small := eacKindsCast(t, gs, 0, &Card{Name: "Small", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2, CMC: 2})
	big := eacKindsCast(t, gs, 0, &Card{Name: "Big", Owner: 0, Types: []string{"creature"}, BasePower: 5, BaseToughness: 5, CMC: 6})
	cart := eacKindsCast(t, gs, 0, &Card{Name: "Cart", Owner: 0, Types: []string{"artifact", "vehicle"}, BasePower: 3, BaseToughness: 3, CMC: 3})
	relic := eacKindsCast(t, gs, 0, &Card{Name: "Relic", Owner: 0, Types: []string{"artifact"}, CMC: 2})
	opp := eacKindsCast(t, gs, 2, &Card{Name: "Opp", Owner: 2, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2, CMC: 2})
	for _, c := range []struct {
		p    *Permanent
		want int
	}{{small, 1}, {big, 3}, {cart, 1}, {relic, 0}, {opp, 0}} {
		if got := c.p.Counters["+1/+1"]; got != c.want {
			t.Errorf("%s: %d +1/+1 counters, want %d", c.p.Card.Name, got, c.want)
		}
	}
}

func TestEntersAdditionalCounter_DearlyDepartedFromTheGraveyard(t *testing.T) {
	gs := eacKindsGame()
	gs.Seats[0].Graveyard = []*Card{{Name: "Dearly Departed", Owner: 0, AST: eacKindsAST(t, "Dearly Departed"), Types: []string{"creature", "spirit"}}}
	human := eacKindsCast(t, gs, 0, &Card{Name: "Human", Owner: 0, Types: []string{"creature", "human"}, BasePower: 1, BaseToughness: 1, CMC: 1})
	elf := eacKindsCast(t, gs, 0, &Card{Name: "Elf", Owner: 0, Types: []string{"creature", "elf"}, BasePower: 1, BaseToughness: 1, CMC: 1})
	oppHuman := eacKindsCast(t, gs, 3, &Card{Name: "Opp Human", Owner: 3, Types: []string{"creature", "human"}, BasePower: 1, BaseToughness: 1, CMC: 1})
	if human.Counters["+1/+1"] != 1 {
		t.Errorf("Human: %d +1/+1 counters, want 1", human.Counters["+1/+1"])
	}
	if elf.Counters["+1/+1"] != 0 || oppHuman.Counters["+1/+1"] != 0 {
		t.Errorf("non-Human / opponent's Human got a counter (%d, %d)", elf.Counters["+1/+1"], oppHuman.Counters["+1/+1"])
	}
	// On the battlefield it does nothing.
	gs2 := eacKindsGame()
	addBattlefieldWithAST(gs2, 0, "Dearly Departed", 5, 5, eacKindsAST(t, "Dearly Departed"), "creature", "spirit")
	h2 := eacKindsCast(t, gs2, 0, &Card{Name: "Human", Owner: 0, Types: []string{"creature", "human"}, BasePower: 1, BaseToughness: 1, CMC: 1})
	if h2.Counters["+1/+1"] != 0 {
		t.Errorf("Dearly Departed on the battlefield gave a counter")
	}
}

func TestEntersAdditionalCounter_TayamVigilanceCounter(t *testing.T) {
	gs := eacKindsGame()
	addBattlefieldWithAST(gs, 0, "Tayam, Luminous Enigma", 3, 3, eacKindsAST(t, "Tayam, Luminous Enigma"), "legendary", "creature")
	x := eacKindsCast(t, gs, 0, &Card{Name: "Bear", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2, CMC: 2})
	if x.Counters["vigilance"] != 1 {
		t.Fatalf("vigilance counters %d, want 1 (counters %v)", x.Counters["vigilance"], x.Counters)
	}
	if !gs.HasKeywordOf(x, "vigilance") {
		t.Errorf("a vigilance counter did not give vigilance")
	}
}

const eacKindsRows = `
{"name": "Thunderous Velocipede", "oracle_text": "Trample\nEach other Vehicle and creature you control enters with an additional +1/+1 counter on it if its mana value is 4 or less. Otherwise, it enters with three additional +1/+1 counters on it.\nCrew 3", "type_line": "Artifact — Vehicle", "mana_cost": "{1}{G}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Thunderous Velocipede", "abilities": [{"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["its mana value is 4 or less"]}, "body": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["each other vehicle and creature you control enters with an additional +1/+1 counter on it"], "layer": null}, "else_body": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["it enters with three additional +1/+1 counters on it"], "layer": null}}], "layer": null}, "raw": "each other vehicle and creature you control enters with an additional +1/+1 counter on it if its mana value is 4 or less. otherwise, it enters with three additional +1/+1 counters on it"}, {"__ast_type__": "Keyword", "name": "crew", "args": [3], "raw": "crew 3"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Dearly Departed", "oracle_text": "Flying\nAs long as this creature is in your graveyard, each Human creature you control enters with an additional +1/+1 counter on it.", "type_line": "Creature — Spirit", "mana_cost": "{4}{W}{W}", "cmc": 6.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Dearly Departed", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as this creature is in your graveyard, each human creature you control enters with an additional +1/+1 counter on it"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as this creature is in your graveyard, each human creature you control enters with an additional +1/+1 counter on it"], "layer": null}, "raw": "as long as this creature is in your graveyard, each human creature you control enters with an additional +1/+1 counter on it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tayam, Luminous Enigma", "oracle_text": "Each other creature you control enters with an additional vigilance counter on it.\n{3}, Remove three counters from among creatures you control: Mill three cards, then return a permanent card with mana value 3 or less from your graveyard to the battlefield.", "type_line": "Legendary Creature — Nightmare Beast", "mana_cost": "{1}{W}{B}{G}", "cmc": 4.0, "colors": ["B", "G", "W"], "ast": {"__ast_type__": "CardAST", "name": "Tayam, Luminous Enigma", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["each other creature you control enters with an additional vigilance counter on it"], "layer": null}, "raw": "each other creature you control enters with an additional vigilance counter on it"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["remove three counters from among creatures you control"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["mill three cards, then return a permanent card with mana value 3 or less from your graveyard to the battlefield"], "layer": null}, "timing_restriction": null, "raw": "{3}, remove three counters from among creatures you control: mill three cards, then return a permanent card with mana value 3 or less from your graveyard to the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
