package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Animations the exporter left as text: "target land you control becomes a
// 4/4 Elemental creature with haste until end of turn" (Clan Guildmage),
// "until end of turn, target creature or Vehicle becomes an artifact
// creature with base power and toughness 4/5" (Suit Up). Rows from a
// candidate export of main; 4 seats.
const animateTextRows = `
{"name": "Suit Up", "oracle_text": "Until end of turn, target creature or Vehicle becomes an artifact creature with base power and toughness 4/5.\nDraw a card.", "type_line": "Instant", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Suit Up", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["until end of turn, target creature or vehicle becomes an artifact creature with base power and toughness 4/5"], "layer": null}], "layer": null}, "raw": "until end of turn, target creature or vehicle becomes an artifact creature with base power and toughness 4/5"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Clan Guildmage", "oracle_text": "{1}{R}, {T}: Target creature can't block this turn.\n{2}{G}, {T}: Target land you control becomes a 4/4 Elemental creature with haste until end of turn. It's still a land.", "type_line": "Creature — Human Shaman", "mana_cost": "{R}{G}", "cmc": 2.0, "colors": ["G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Clan Guildmage", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "restriction", "args": ["target creature can't block this turn"], "layer": null}, "timing_restriction": null, "raw": "{1}{r}, {t}: target creature can't block this turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["target land you control becomes a 4/4 elemental creature with haste until end of turn"], "layer": null}, "timing_restriction": null, "raw": "{2}{g}, {t}: target land you control becomes a 4/4 elemental creature with haste until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "type_add_still", "args": ["land"], "layer": null}, "raw": "it's still a land"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func animateTextAST(t *testing.T, name string) *Card {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(animateTextRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return &Card{Name: name, AST: ast}
}

func TestAnimateText_ClanGuildmageLand(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(1301)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	mage := addBattlefield(gs, 0, "Clan Guildmage", 2, 2, "creature")
	mage.Card.AST = animateTextAST(t, "Clan Guildmage").AST
	forest := addBattlefield(gs, 0, "Forest", 0, 0, "land", "forest")
	gs.Seats[0].ManaPool = 5
	if err := ActivateAbility(gs, 0, mage, 1, []Target{{Kind: TargetKindPermanent, Permanent: forest, Seat: 0}}); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if !gs.IsCreatureOf(forest) || gs.PowerOf(forest) != 4 || gs.ToughnessOf(forest) != 4 || !gs.HasKeywordOf(forest, "haste") {
		t.Fatalf("the Forest is a 4/4 haste creature: creature=%v %d/%d haste=%v", gs.IsCreatureOf(forest), gs.PowerOf(forest), gs.ToughnessOf(forest), gs.HasKeywordOf(forest, "haste"))
	}
	if !gs.HasTypeOf(forest, "land") {
		t.Fatal("still a land")
	}
}

// Sibling: Suit Up, base power and toughness 4/5 on a creature.
func TestAnimateText_SuitUp(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(1302)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for i := 0; i < 5; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Filler", Owner: 0, Types: []string{"land"}})
	}
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	card := animateTextAST(t, "Suit Up")
	card.Owner, card.Types = 0, []string{"instant"}
	PushStackItem(gs, &StackItem{Controller: 0, Card: card, Kind: "spell", Effect: CollectSpellEffectOf(card),
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: bear, Seat: 0}}})
	ResolveStackTop(gs)
	if gs.PowerOf(bear) != 4 || gs.ToughnessOf(bear) != 5 || !gs.HasTypeOf(bear, "artifact") {
		t.Fatalf("a 4/5 artifact creature: %d/%d artifact=%v", gs.PowerOf(bear), gs.ToughnessOf(bear), gs.HasTypeOf(bear, "artifact"))
	}
}
