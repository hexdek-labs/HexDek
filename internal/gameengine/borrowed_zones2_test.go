package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// The borrow part's last two zones (astload borrow_activated.go,
// borrowed_activated.go): Skill Borrower borrows from the top card of
// its controller's library when it is an artifact or creature card;
// Mairsil borrows from the cards it caged, each copy limited to once
// each turn (CR §602.5c). Verbatim live 2026-12-29 rows, 4 seats.
func borrow2Corpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(borrow2Rows))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func borrow2Card(t *testing.T, c *astload.Corpus, name string, owner int, types ...string) *Card {
	t.Helper()
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return &Card{Name: name, AST: ast, Owner: owner, Types: types, BasePower: 2, BaseToughness: 2}
}

func borrow2Activated(p *Permanent) []*gameast.Activated {
	base := printedAST(p)
	var out []*gameast.Activated
	for _, ab := range p.Card.AST.Abilities[len(base.Abilities):] {
		if a, ok := ab.(*gameast.Activated); ok {
			out = append(out, a)
		}
	}
	return out
}

func TestBorrowLibraryTop_SkillBorrower(t *testing.T) {
	c := borrow2Corpus(t)
	gs := NewGameState(4, rand.New(rand.NewSource(37)), nil)
	sb := &Permanent{Card: borrow2Card(t, c, "Skill Borrower", 1, "creature"), Controller: 1, Owner: 1,
		Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, sb)
	gs.Seats[1].Library = []*Card{borrow2Card(t, c, "Rod of Ruin", 1, "artifact")}
	RefreshBorrowedActivated(gs, 1)
	if got := borrow2Activated(sb); len(got) != 1 || !strings.Contains(got[0].Raw, "1 damage") {
		t.Fatalf("Skill Borrower with Rod of Ruin on top borrowed %d abilities, want the Rod's", len(got))
	}
	gs.Seats[1].Library = []*Card{{Name: "Island", Owner: 1, Types: []string{"land"}, AST: &gameast.CardAST{Name: "Island"}}}
	RefreshBorrowedActivated(gs, 1)
	if got := borrow2Activated(sb); len(got) != 0 {
		t.Errorf("Skill Borrower kept %d abilities with a land on top", len(got))
	}
}

func TestBorrowCaged_Mairsil(t *testing.T) {
	c := borrow2Corpus(t)
	gs := NewGameState(4, rand.New(rand.NewSource(37)), nil)
	m := &Permanent{Card: borrow2Card(t, c, "Mairsil, the Pretender", 1, "legendary", "creature"), Controller: 1, Owner: 1,
		Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, m)
	caged := borrow2Card(t, c, "Prodigal Sorcerer", 1, "creature", "cage_counter")
	loose := borrow2Card(t, c, "Rod of Ruin", 1, "artifact")
	theirs := borrow2Card(t, c, "Prodigal Sorcerer", 2, "creature", "cage_counter")
	gs.Seats[1].Exile = []*Card{caged, loose}
	gs.Seats[2].Exile = []*Card{theirs}
	RefreshBorrowedActivated(gs, 1)
	got := borrow2Activated(m)
	if len(got) != 1 || !strings.Contains(got[0].Raw, "this creature deals 1 damage") {
		t.Fatalf("Mairsil borrowed %d abilities, want the caged Sorcerer's alone", len(got))
	}
	if got[0].TimingRestriction != "once_per_turn" {
		t.Errorf("Mairsil's borrowed ability has restriction %q, want once_per_turn", got[0].TimingRestriction)
	}
}

const borrow2Rows = `{"name": "Prodigal Sorcerer", "oracle_text": "{T}: This creature deals 1 damage to any target.", "type_line": "Creature — Human Wizard Sorcerer", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Prodigal Sorcerer", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{t}: this creature deals 1 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Skill Borrower", "oracle_text": "Play with the top card of your library revealed.\nAs long as the top card of your library is an artifact or creature card, this creature has all activated abilities of that card. (If any of the abilities use that card's name, use this creature's name instead.)", "type_line": "Artifact Creature — Human Wizard", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Skill Borrower", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "top_card_revealed", "args": [], "layer": null}, "raw": "play with the top card of your library revealed"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as the top card of your library is an artifact or creature card, this creature has all activated abilities of that card"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as the top card of your library is an artifact or creature card, this creature has all activated abilities of that card"], "layer": null}, "raw": "as long as the top card of your library is an artifact or creature card, this creature has all activated abilities of that card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rod of Ruin", "oracle_text": "{3}, {T}: This artifact deals 1 damage to any target.", "type_line": "Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Rod of Ruin", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{3}, {t}: this artifact deals 1 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mairsil, the Pretender", "oracle_text": "When Mairsil enters, you may exile an artifact or creature card from your hand or graveyard and put a cage counter on it.\nMairsil has all activated abilities of all cards you own in exile with cage counters on them. You may activate each of those abilities only once each turn.", "type_line": "Legendary Creature — Human Wizard", "mana_cost": "{1}{U}{B}{R}", "cmc": 4.0, "colors": ["B", "R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Mairsil, the Pretender", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may exile an artifact or creature card from your hand or graveyard and put a cage counter on it"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, you may exile an artifact or creature card from your hand or graveyard and put a cage counter on it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["~ has all activated abilities of all cards you own in exile with cage counters on them"], "layer": null}, "raw": "~ has all activated abilities of all cards you own in exile with cage counters on them"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may activate each of those abilities only once each turn"], "layer": null}], "layer": null}, "raw": "you may activate each of those abilities only once each turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
