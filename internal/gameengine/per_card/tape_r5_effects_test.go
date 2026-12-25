package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape review r5 (#1465 pattern 3): these resolved doing nothing — their
// text parsed to residual / tail nodes no resolver reads. Rows are the
// verbatim prod ast_dataset.jsonl entries.
const tapeR5EffectRows = `
{"name": "Peer into the Abyss", "oracle_text": "Target player draws cards equal to half the number of cards in their library and loses half their life. Round up each time.", "type_line": "Sorcery", "mana_cost": "{4}{B}{B}{B}", "cmc": 7.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Peer into the Abyss", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["target player draws cards equal to half the number of cards in their library and loses half their life"], "layer": null}], "layer": null}, "raw": "target player draws cards equal to half the number of cards in their library and loses half their life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "round_each_time", "args": ["up"], "layer": null}, "raw": "round up each time"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Lich Lord of Unx", "oracle_text": "{U}{B}, {T}: Create a 1/1 blue and black Zombie Wizard creature token.\n{U}{U}{B}{B}: Target player loses X life and mills X cards, where X is the number of Zombies you control.", "type_line": "Creature — Zombie Wizard", "mana_cost": "{1}{U}{B}", "cmc": 3.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "Lich Lord of Unx", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["blue", "and", "black", "zombie", "wizard"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{u}{b}, {t}: create a 1/1 blue and black zombie wizard creature token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["target player loses x life and mills x cards, where x is the number of zombies you control"], "layer": null}, "timing_restriction": null, "raw": "{u}{u}{b}{b}: target player loses x life and mills x cards, where x is the number of zombies you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Killing Wave", "oracle_text": "For each creature, its controller sacrifices it unless they pay X life.", "type_line": "Sorcery", "mana_cost": "{X}{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Killing Wave", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["creature"]}, "modification": {"__ast_type__": "Modification", "kind": "for_each_rider", "args": ["creature", "its controller sacrifices it unless they pay x life"], "layer": null}, "raw": "for each creature, its controller sacrifices it unless they pay x life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Midnight Tilling", "oracle_text": "Mill four cards, then you may return a permanent card from among them to your hand. (To mill four cards, put the top four cards of your library into your graveyard.)", "type_line": "Instant", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Midnight Tilling", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["mill four cards, then you may return a permanent card from among them to your hand"], "layer": null}], "layer": null}, "raw": "mill four cards, then you may return a permanent card from among them to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Extract from Darkness", "oracle_text": "Each player mills two cards. Then you put a creature card from a graveyard onto the battlefield under your control.", "type_line": "Sorcery", "mana_cost": "{3}{U}{B}", "cmc": 5.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "Extract from Darkness", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["each player mills two cards. then you put a creature card from a graveyard onto the battlefield under your control"], "layer": null}, "raw": "each player mills two cards. then you put a creature card from a graveyard onto the battlefield under your control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func tapeR5AST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(tapeR5EffectRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %s", name)
	}
	return ast
}

func castTapeR5(t *testing.T, gs *gameengine.GameState, name, cost string, cmc int, x int, mana map[string]int) {
	t.Helper()
	spell := &gameengine.Card{Name: name, Owner: 0, Types: []string{"sorcery"}, CMC: cmc, ManaCostString: cost, AST: tapeR5AST(t, name)}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, spell)
	for c, n := range mana {
		gameengine.AddMana(gs, gs.Seats[0], c, n, "test")
	}
	if x > 0 {
		gameengine.InvokeResolveHook(gs, &gameengine.StackItem{Controller: 0, Card: spell, ChosenX: x})
		return
	}
	if err := gameengine.CastSpell(gs, 0, spell, nil); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	gameengine.DrainStack(gs)
}

func TestTapeR5_MidnightTillingMillsAndReturnsAPermanent(t *testing.T) {
	gs := newGame(t, 2)
	gs.Phase, gs.Step = "main", "precombat_main"
	addLibrary(gs, 0, "Opt", "Forest", "Bonesplitter", "Shock", "Spare")
	for _, c := range gs.Seats[0].Library {
		switch c.Name {
		case "Forest":
			c.Types = []string{"land"}
		case "Bonesplitter":
			c.Types, c.CMC, c.ManaCostString = []string{"artifact"}, 1, "{1}"
		default:
			c.Types = []string{"instant"}
		}
	}
	castTapeR5(t, gs, "Midnight Tilling", "{1}{G}", 2, 0, map[string]int{"G": 2})
	if len(gs.Seats[0].Library) != 1 {
		t.Fatalf("library %d after milling four from five, want 1", len(gs.Seats[0].Library))
	}
	found := false
	for _, c := range gs.Seats[0].Hand {
		found = found || c.Name == "Bonesplitter"
	}
	if !found {
		t.Fatal("Midnight Tilling did not return the milled permanent card (Bonesplitter) to hand")
	}
}

func TestTapeR5_PeerIntoTheAbyssDrawsAndLosesHalf(t *testing.T) {
	gs := newGame(t, 2)
	gs.Phase, gs.Step = "main", "precombat_main"
	gs.Seats[0].Life = 31
	addLibrary(gs, 0, "A", "B", "C", "D", "E")
	castTapeR5(t, gs, "Peer into the Abyss", "{4}{B}{B}{B}", 7, 0, map[string]int{"B": 7})
	if len(gs.Seats[0].Hand) != 3 {
		t.Fatalf("drew %d of 5, want 3 (half, rounded up)", len(gs.Seats[0].Hand))
	}
	if gs.Seats[0].Life != 15 {
		t.Fatalf("life %d from 31, want 15 (lose 16, half rounded up)", gs.Seats[0].Life)
	}
}

func TestTapeR5_ExtractFromDarknessReanimatesUnderYourControl(t *testing.T) {
	gs := newGame(t, 2)
	gs.Phase, gs.Step = "main", "precombat_main"
	addLibrary(gs, 0, "A", "B")
	addLibrary(gs, 1, "C", "D")
	dragon := &gameengine.Card{Name: "Shivan Dragon", Owner: 1, Types: []string{"creature"}, CMC: 6, ManaCostString: "{4}{R}{R}", BasePower: 5, BaseToughness: 5}
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, dragon)
	castTapeR5(t, gs, "Extract from Darkness", "{3}{U}{B}", 5, 0, map[string]int{"U": 1, "B": 1, "C": 3})
	if len(gs.Seats[0].Library) != 0 || len(gs.Seats[1].Library) != 0 {
		t.Fatal("each player did not mill two")
	}
	got := false
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == dragon {
			got = true
			if p.Owner != 1 {
				t.Fatalf("reanimated Dragon owner %d, want 1", p.Owner)
			}
		}
	}
	if !got {
		t.Fatal("Extract from Darkness did not put the opponent's creature card onto your battlefield")
	}
}

func TestTapeR5_KillingWaveSacrificesUnlessPaid(t *testing.T) {
	gs := newGame(t, 2)
	gs.Seats[0].Life, gs.Seats[1].Life = 40, 12
	mine := addPerm(gs, 0, "Big Thing", "creature")
	mine.Card.CMC, mine.Card.BaseToughness = 5, 5
	theirs := addPerm(gs, 1, "Small Thing", "creature")
	theirs.Card.BaseToughness = 1
	castTapeR5(t, gs, "Killing Wave", "{X}{B}", 1, 3, nil)
	for _, p := range gs.Seats[1].Battlefield {
		if p == theirs {
			t.Fatal("the low-life opponent kept its creature without paying")
		}
	}
	kept := false
	for _, p := range gs.Seats[0].Battlefield {
		kept = kept || p == mine
	}
	if !kept || gs.Seats[0].Life != 37 {
		t.Fatalf("caster kept=%v life=%d, want kept and 37 (paid 3)", kept, gs.Seats[0].Life)
	}
}

func TestTapeR5_LichLordDrainsAndMills(t *testing.T) {
	gs := newGame(t, 2)
	gs.Seats[1].Life = 20
	addLibrary(gs, 1, "A", "B", "C")
	lich := addPerm(gs, 0, "Lich Lord of Unx", "creature", "zombie", "wizard")
	lich.Card.AST = tapeR5AST(t, "Lich Lord of Unx")
	lich.Card.BaseToughness = 3
	z := addPerm(gs, 0, "Zombie Token", "creature", "zombie")
	z.Card.BaseToughness = 2
	gameengine.AddMana(gs, gs.Seats[0], "U", 2, "test")
	gameengine.AddMana(gs, gs.Seats[0], "B", 2, "test")
	if err := gameengine.ActivateAbility(gs, 0, lich, lichLordDrainAbilityIdx, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	gameengine.DrainStack(gs)
	if gs.Seats[1].Life != 18 || len(gs.Seats[1].Library) != 1 {
		t.Fatalf("opponent life %d library %d, want 18 and 1 (X = 2 Zombies)", gs.Seats[1].Life, len(gs.Seats[1].Library))
	}
}
