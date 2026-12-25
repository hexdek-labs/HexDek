package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// The Vivid cycle's abilities export as bare parsed_tail statics ("where
// X is the number of colors among permanents you control" defeats the
// trigger grammar), so none of them did anything. Rows are the verbatim
// prod ast_dataset.jsonl entries.
const vividRows = `
{"name": "Shinestriker", "oracle_text": "Flying\nVivid — When this creature enters, draw cards equal to the number of colors among permanents you control.", "type_line": "Creature — Elemental", "mana_cost": "{4}{U}{U}", "cmc": 6.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Shinestriker", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["vivid - when this creature enters, draw cards equal to the number of colors among permanents you control"], "layer": null}, "raw": "vivid - when this creature enters, draw cards equal to the number of colors among permanents you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Explosive Prodigy", "oracle_text": "Vivid — When this creature enters, it deals X damage to target creature an opponent controls, where X is the number of colors among permanents you control.", "type_line": "Creature — Elemental Sorcerer", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Explosive Prodigy", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["vivid - when this creature enters, it deals x damage to target creature an opponent controls, where x is the number of colors among permanents you control"], "layer": null}, "raw": "vivid - when this creature enters, it deals x damage to target creature an opponent controls, where x is the number of colors among permanents you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Shimmercreep", "oracle_text": "Menace (This creature can't be blocked except by two or more creatures.)\nVivid — When this creature enters, each opponent loses X life and you gain X life, where X is the number of colors among permanents you control.", "type_line": "Creature — Elemental", "mana_cost": "{4}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Shimmercreep", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["vivid - when this creature enters, each opponent loses x life and you gain x life, where x is the number of colors among permanents you control"], "layer": null}, "raw": "vivid - when this creature enters, each opponent loses x life and you gain x life, where x is the number of colors among permanents you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kithkeeper", "oracle_text": "Vivid — When this creature enters, create X 1/1 green and white Kithkin creature tokens, where X is the number of colors among permanents you control.\nTap three untapped creatures you control: This creature gets +3/+0 and gains flying until end of turn.", "type_line": "Creature — Elemental", "mana_cost": "{6}{W}", "cmc": 7.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Kithkeeper", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["vivid - when this creature enters, create x 1/1 green and white kithkin creature tokens, where x is the number of colors among permanents you control"], "layer": null}, "raw": "vivid - when this creature enters, create x 1/1 green and white kithkin creature tokens, where x is the number of colors among permanents you control"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["tap three untapped creatures you control"]}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Buff", "kind": "buff", "power": 3, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "flying", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}]}, "timing_restriction": null, "raw": "tap three untapped creatures you control: this creature gets +3/+0 and gains flying until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Glister Bairn", "oracle_text": "Vivid — At the beginning of combat on your turn, another target creature you control gets +X/+X until end of turn, where X is the number of colors among permanents you control.", "type_line": "Creature — Ouphe", "mana_cost": "{2}{G/U}{G/U}{G/U}", "cmc": 5.0, "colors": ["G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Glister Bairn", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["vivid - at the beginning of combat on your turn, another target creature you control gets +x/+x until end of turn, where x is the number of colors among permanents you control"], "layer": null}, "raw": "vivid - at the beginning of combat on your turn, another target creature you control gets +x/+x until end of turn, where x is the number of colors among permanents you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wildvine Pummeler", "oracle_text": "Vivid — This spell costs {1} less to cast for each color among permanents you control.\nReach, trample", "type_line": "Creature — Giant Berserker", "mana_cost": "{6}{G}", "cmc": 7.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Wildvine Pummeler", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "cost_reduce_per_color_among", "args": [1, "permanents you control"], "layer": null}, "raw": "vivid - this spell costs {1} less to cast for each color among permanents you control"}, {"__ast_type__": "Keyword", "name": "reach", "args": [], "raw": "reach"}, {"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Aurora Awakener", "oracle_text": "Trample\nVivid — When this creature enters, reveal cards from the top of your library until you reveal X permanent cards, where X is the number of colors among permanents you control. Put any number of those permanent cards onto the battlefield, then put the rest of the revealed cards on the bottom of your library in a random order.", "type_line": "Creature — Giant Druid", "mana_cost": "{6}{G}", "cmc": 7.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Aurora Awakener", "abilities": [{"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["vivid - when this creature enters, reveal cards from the top of your library until you reveal x permanent cards, where x is the number of colors among permanents you control"], "layer": null}, "raw": "vivid - when this creature enters, reveal cards from the top of your library until you reveal x permanent cards, where x is the number of colors among permanents you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["put any number of those permanent cards onto the battlefield, then put the rest of the revealed cards on the bottom of your library in a random order"], "layer": null}], "layer": null}, "raw": "put any number of those permanent cards onto the battlefield, then put the rest of the revealed cards on the bottom of your library in a random order"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Elemental Spectacle", "oracle_text": "Vivid — Create a number of 5/5 red and green Elemental creature tokens equal to the number of colors among permanents you control. Then you gain life equal to the number of creatures you control.", "type_line": "Sorcery", "mana_cost": "{5}{G}", "cmc": 6.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Elemental Spectacle", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["vivid - create a number of 5/5 red and green elemental creature tokens equal to the number of colors among permanents you control. then you gain life equal to the number of creatures you control"], "layer": null}, "raw": "vivid - create a number of 5/5 red and green elemental creature tokens equal to the number of colors among permanents you control. then you gain life equal to the number of creatures you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Prismabasher", "oracle_text": "Trample\nVivid — When this creature enters, up to X target creatures you control get +X/+X until end of turn, where X is the number of colors among permanents you control.", "type_line": "Creature — Elemental", "mana_cost": "{4}{G}{G}", "cmc": 6.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Prismabasher", "abilities": [{"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["vivid - when this creature enters, up to x target creatures you control get +x/+x until end of turn, where x is the number of colors among permanents you control"], "layer": null}, "raw": "vivid - when this creature enters, up to x target creatures you control get +x/+x until end of turn, where x is the number of colors among permanents you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

// vividGame: seat 0 controls three permanents of three colors (green, blue,
// black), so X = 3 once the Vivid card itself (green) is added.
func vividGame(t *testing.T, name string, types ...string) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(vividRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for _, s := range gs.Seats {
		s.Life = 40
	}
	for i, col := range []string{"G", "U", "B"} {
		p := addPerm(gs, 0, "Colored Thing "+string(rune('A'+i)), "artifact")
		p.Card.Colors = []string{col}
	}
	if len(types) == 0 {
		return gs, nil
	}
	p := addPerm(gs, 0, name, types...)
	p.Card.AST = ast
	p.Card.Colors = []string{"G"}
	p.Card.BasePower, p.Card.BaseToughness = 4, 4
	return gs, p
}

func vividEnter(gs *gameengine.GameState, p *gameengine.Permanent) {
	gameengine.FirePermanentETBTriggers(gs, p)
	gameengine.DrainStack(gs)
}

func TestVivid_ShinestrikerDrawsX(t *testing.T) {
	gs, p := vividGame(t, "Shinestriker", "creature")
	addLibrary(gs, 0, "A", "B", "C", "D", "E")
	vividEnter(gs, p)
	if got := len(gs.Seats[0].Hand); got != 3 {
		t.Fatalf("drew %d, want 3", got)
	}
}

func TestVivid_ExplosiveProdigyDealsXToAnOpposingCreature(t *testing.T) {
	gs, p := vividGame(t, "Explosive Prodigy", "creature")
	ogre := addPerm(gs, 1, "Ogre", "creature")
	ogre.Card.BasePower, ogre.Card.BaseToughness = 3, 3
	vividEnter(gs, p)
	for _, q := range gs.Seats[1].Battlefield {
		if q == ogre {
			t.Fatal("the 3/3 opposing creature survived 3 damage")
		}
	}
}

func TestVivid_ShimmercreepDrainsX(t *testing.T) {
	gs, p := vividGame(t, "Shimmercreep", "creature")
	vividEnter(gs, p)
	if gs.Seats[1].Life != 37 || gs.Seats[0].Life != 43 {
		t.Fatalf("life %d / %d, want 43 / 37", gs.Seats[0].Life, gs.Seats[1].Life)
	}
}

func TestVivid_KithkeeperMakesXKithkin(t *testing.T) {
	gs, p := vividGame(t, "Kithkeeper", "creature")
	vividEnter(gs, p)
	n := 0
	for _, q := range gs.Seats[0].Battlefield {
		if q.IsToken() && permIsType(q, "kithkin") {
			n++
		}
	}
	if n != 3 {
		t.Fatalf("%d Kithkin, want 3", n)
	}
}

func TestVivid_PrismabasherPumpsUpToXOfYourCreatures(t *testing.T) {
	gs, p := vividGame(t, "Prismabasher", "creature")
	bear := addPerm(gs, 0, "Bear", "creature")
	bear.Card.BasePower, bear.Card.BaseToughness = 2, 2
	vividEnter(gs, p)
	if got := gs.PowerOf(bear); got != 5 {
		t.Fatalf("Bear power %d, want 5 (+3/+3)", got)
	}
}

func TestVivid_AuroraAwakenerPutsXPermanentCardsOntoTheBattlefield(t *testing.T) {
	gs, p := vividGame(t, "Aurora Awakener", "creature")
	lib := []*gameengine.Card{
		{Name: "Bolt", Owner: 0, Types: []string{"instant"}},
		{Name: "Elf", Owner: 0, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1},
		{Name: "Forest", Owner: 0, Types: []string{"basic", "land"}},
		{Name: "Shock", Owner: 0, Types: []string{"instant"}},
		{Name: "Ring", Owner: 0, Types: []string{"artifact"}},
		{Name: "Bear", Owner: 0, Types: []string{"creature"}},
	}
	gs.Seats[0].Library = append(gs.Seats[0].Library, lib...)
	before := len(gs.Seats[0].Battlefield)
	vividEnter(gs, p)
	if got := len(gs.Seats[0].Battlefield) - before; got != 3 {
		t.Fatalf("%d permanents entered, want 3 (Elf, Forest, Ring)", got)
	}
	if got := len(gs.Seats[0].Library); got != 3 {
		t.Fatalf("library %d, want 3 (Bolt and Shock on the bottom, Bear untouched)", got)
	}
	if gs.Seats[0].Library[0].Name != "Bear" {
		t.Fatalf("top of library is %s, want Bear (revealed cards go to the bottom)", gs.Seats[0].Library[0].Name)
	}
}

func TestVivid_GlisterBairnPumpsAnotherCreatureAtCombat(t *testing.T) {
	gs, p := vividGame(t, "Glister Bairn", "creature")
	bear := addPerm(gs, 0, "Bear", "creature")
	bear.Card.BasePower, bear.Card.BaseToughness = 2, 2
	gs.Phase, gs.Step = "combat", "beginning_of_combat"
	gameengine.FireCardTrigger(gs, "combat_begin", map[string]interface{}{"active_seat": 0})
	gameengine.DrainStack(gs)
	if got := gs.PowerOf(bear); got != 5 {
		t.Fatalf("Bear power %d, want 5", got)
	}
	if got := gs.PowerOf(p); got != 4 {
		t.Fatalf("Glister Bairn pumped itself (power %d)", got)
	}
}

func TestVivid_ElementalSpectacleMakesXElementalsAndGainsLife(t *testing.T) {
	gs, _ := vividGame(t, "Elemental Spectacle")
	corpus, _ := astload.LoadReader(strings.NewReader(strings.TrimSpace(vividRows)))
	ast, _ := corpus.Get("Elemental Spectacle")
	card := &gameengine.Card{Name: "Elemental Spectacle", Owner: 0, AST: ast, Types: []string{"sorcery"}, Colors: []string{"G"}}
	fireOnResolve(gs, &gameengine.StackItem{Controller: 0, Card: card, Kind: "spell"})
	n := 0
	for _, q := range gs.Seats[0].Battlefield {
		if q.IsToken() && permIsType(q, "elemental") {
			n++
		}
	}
	if n != 3 {
		t.Fatalf("%d Elementals, want 3", n)
	}
	if gs.Seats[0].Life != 43 {
		t.Fatalf("life %d, want 43 (three creatures)", gs.Seats[0].Life)
	}
}

func TestVivid_WildvinePummelerCostsLessPerColor(t *testing.T) {
	gs, _ := vividGame(t, "Wildvine Pummeler")
	corpus, _ := astload.LoadReader(strings.NewReader(strings.TrimSpace(vividRows)))
	ast, _ := corpus.Get("Wildvine Pummeler")
	card := &gameengine.Card{Name: "Wildvine Pummeler", Owner: 0, AST: ast, Types: []string{"creature"}, CMC: 7}
	red := 0
	for _, m := range gameengine.ScanCostModifiers(gs, card, 0) {
		if m.Kind == gameengine.CostModReduction {
			red += m.Amount
		}
	}
	if red != 3 {
		t.Fatalf("reduction %d, want 3 (three colors among your permanents)", red)
	}
}
