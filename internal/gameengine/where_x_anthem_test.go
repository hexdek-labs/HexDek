package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r18 g1704 #1135/#1453: with Knowledge Is Power ("Creatures you
// control get +X/+X, where X is the number of cards you've drawn this
// turn") on the battlefield and three cards drawn that turn, Varina still
// hit for her base 4. The parsed_tail "where X is" anthem registered
// nothing; and the seat flag the draw-count riders read was never written.
// Verbatim prod rows, 4 seats, real draws through DrawCards.
func TestWhereXAnthems(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(whereXAnthemRows))
	if err != nil {
		t.Fatal(err)
	}
	newGame := func() *GameState {
		gs := NewGameState(4, rand.New(rand.NewSource(18)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 1, 33, "main", "precombat_main"
		for s := range gs.Seats {
			for i := 0; i < 10; i++ {
				gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "lib", Owner: s})
			}
		}
		return gs
	}
	perm := func(gs *GameState, seat int, name string, pow int, types ...string) *Permanent {
		c := &Card{Name: name, Owner: seat, Types: types, BasePower: pow, BaseToughness: pow}
		if ast, ok := corpus.Get(name); ok {
			c.AST = ast
		}
		p := &Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(),
			Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
		RegisterContinuousEffectsForPermanent(gs, p)
		return p
	}

	// Knowledge Is Power: +X/+X to its controller's creatures only.
	gs := newGame()
	perm(gs, 1, "Knowledge Is Power", 0, "enchantment")
	varina := perm(gs, 1, "Varina, Lich Queen", 4, "legendary", "creature")
	opp := perm(gs, 2, "Opposing Bear", 2, "creature")
	if got := gs.PowerOf(varina); got != 4 {
		t.Errorf("Knowledge Is Power, no draws: Varina power %d, want 4", got)
	}
	DrawCards(gs, 1, 3, nil)
	DrawCards(gs, 2, 1, nil)
	gs.InvalidateCharacteristicsCache()
	if p, tt := gs.PowerOf(varina), gs.ToughnessOf(varina); p != 7 || tt != 7 {
		t.Errorf("Knowledge Is Power, 3 drawn: Varina %d/%d, want 7/7", p, tt)
	}
	if got := gs.PowerOf(opp); got != 2 {
		t.Errorf("Knowledge Is Power buffed an opponent's creature: power %d, want 2", got)
	}

	// Messenger Hawk: +2/+0 as long as you've drawn two or more this turn.
	gs = newGame()
	hawk := perm(gs, 1, "Messenger Hawk", 1, "creature")
	DrawCards(gs, 1, 1, nil)
	gs.InvalidateCharacteristicsCache()
	if got := gs.PowerOf(hawk); got != 1 {
		t.Errorf("Messenger Hawk, 1 drawn: power %d, want 1", got)
	}
	DrawCards(gs, 1, 1, nil)
	gs.InvalidateCharacteristicsCache()
	if got := gs.PowerOf(hawk); got != 3 {
		t.Errorf("Messenger Hawk, 2 drawn: power %d, want 3", got)
	}

	// Exoskeletal Armor / Nighthowler: creature cards in ALL graveyards.
	for _, name := range []string{"Exoskeletal Armor", "Nighthowler"} {
		gs = newGame()
		bearer := perm(gs, 1, "Bearer", 2, "creature")
		aura := perm(gs, 1, name, 0, "enchantment", "aura")
		aura.AttachedTo = bearer
		for s := 0; s < 4; s++ {
			gs.Seats[s].Graveyard = append(gs.Seats[s].Graveyard,
				&Card{Name: "gy creature", Owner: s, Types: []string{"creature"}},
				&Card{Name: "gy instant", Owner: s, Types: []string{"instant"}})
		}
		gs.InvalidateCharacteristicsCache()
		if p, tt := gs.PowerOf(bearer), gs.ToughnessOf(bearer); p != 6 || tt != 6 {
			t.Errorf("%s: enchanted 2/2 is %d/%d with 4 creature cards in graveyards, want 6/6", name, p, tt)
		}
	}
}

const whereXAnthemRows = `{"name": "Exoskeletal Armor", "oracle_text": "Enchant creature\nEnchanted creature gets +X/+X, where X is the number of creature cards in all graveyards.", "type_line": "Enchantment — Aura", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Exoskeletal Armor", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["enchanted creature gets +x/+x, where x is the number of creature cards in all graveyards"], "layer": null}, "raw": "enchanted creature gets +x/+x, where x is the number of creature cards in all graveyards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Messenger Hawk", "oracle_text": "Flying\nWhen this creature enters, create a Clue token. (It's an artifact with \"{2}, Sacrifice this token: Draw a card.\")\nThis creature gets +2/+0 as long as you've drawn two or more cards this turn.", "type_line": "Creature — Bird Scout", "mana_cost": "{2}{U/B}", "cmc": 3.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "Messenger Hawk", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["clue", "artifact", "token"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, create a clue token"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_buff", "args": [2, 0], "layer": null}, "raw": "this creature gets +2/+0 as long as you've drawn two or more cards this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Nighthowler", "oracle_text": "Bestow {2}{B}{B} (If you cast this card for its bestow cost, it's an Aura spell with enchant creature. It becomes a creature again if it's not attached.)\nThis creature and enchanted creature each get +X/+X, where X is the number of creature cards in all graveyards.", "type_line": "Enchantment Creature — Horror", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Nighthowler", "abilities": [{"__ast_type__": "Keyword", "name": "bestow", "args": ["{2}{b}{b}"], "raw": "bestow {2}{b}{b}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["this creature and enchanted creature each get +x/+x, where x is the number of creature cards in all graveyards"], "layer": null}, "raw": "this creature and enchanted creature each get +x/+x, where x is the number of creature cards in all graveyards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Knowledge Is Power", "oracle_text": "Creatures you control get +X/+X, where X is the number of cards you've drawn this turn.", "type_line": "Enchantment", "mana_cost": "{3}{W}{U}", "cmc": 5.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Knowledge Is Power", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["creatures you control get +x/+x, where x is the number of cards you've drawn this turn"], "layer": null}, "raw": "creatures you control get +x/+x, where x is the number of cards you've drawn this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
