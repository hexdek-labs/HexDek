package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/deckparser"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// Tape r18 g1703 / g1705: Kessig Naturalist and Oakshade Stalker
// (daybound) entered and day/night never started, so they never became
// night or transformed. A daybound permanent entering makes it day (CR
// 702.145d); a turn whose active player cast no spells makes it night
// next turn, and daybound permanents transform. 4 seats; rows are
// verbatim prod ast_dataset.jsonl, faces as oracle-cards.json prints them.
type dayFace struct {
	name, tl, text, cost string
	p, t                 int
}

func daybound(t *testing.T, name string, front, back dayFace, cost string, cmc int, atNight bool) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(dayboundRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row %q", name)
	}
	card := &gameengine.Card{Name: name, AST: ast, Owner: 0, Types: []string{"creature"}, TypeLine: "Creature", CMC: cmc, ManaCostString: cost}
	md := &deckparser.CardMeta{Name: name, Layout: "transform", FaceMetas: []deckparser.FaceMeta{
		{Name: front.name, TypeLine: front.tl, OracleText: front.text, ManaCost: front.cost, Power: front.p, Toughness: front.t},
		{Name: back.name, TypeLine: back.tl, OracleText: back.text, Power: back.p, Toughness: back.t},
	}}
	deckparser.AttachTransformFaces(card, md)
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(18)), nil)
	gs.EventPolicy = gameengine.EventLogFull
	for i, s := range gs.Seats {
		s.Hat = &hat.GreedyHat{}
		s.Library = []*gameengine.Card{{Name: "Library Card", Owner: i}, {Name: "Library Card", Owner: i}}
	}
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 9, "main", "precombat_main"
	gs.Seats[0].Hand = []*gameengine.Card{card}
	if atNight {
		gs.DayNight = gameengine.DayNightNight
	}
	gameengine.AddMana(gs, gs.Seats[0], "any", cmc, "probe")
	if err := gameengine.CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	var perm *gameengine.Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == card {
			perm = p
		}
	}
	if perm == nil {
		t.Fatalf("%s did not enter", name)
	}
	if atNight {
		// CR 702.145c: front face up with daybound at night -> it turns
		// over as it arrives.
		if !perm.Transformed || gs.PowerOf(perm) != back.p {
			t.Fatalf("%s entered at night front face up: transformed=%v power=%d", name, perm.Transformed, gs.PowerOf(perm))
		}
		return
	}
	if !gameengine.IsDay(gs) {
		t.Fatalf("%s (daybound) entered and it did not become day (state %q)", name, gs.DayNight)
	}
	// The next active player casts no spells on its turn: it becomes night
	// as the following turn begins, and the daybound permanent transforms.
	gs.SpellsCastByActiveLastTurn = 0
	gameengine.EvaluateDayNightAtTurnStart(gs)
	if !gameengine.IsNight(gs) {
		t.Fatalf("a turn with no spells cast did not make it night (state %q)", gs.DayNight)
	}
	if !perm.Transformed || gs.PowerOf(perm) != back.p {
		t.Fatalf("%s did not transform at night: transformed=%v power=%d", name, perm.Transformed, gs.PowerOf(perm))
	}
}

func TestDayboundR18_KessigNaturalist(t *testing.T) {
	daybound(t, "Kessig Naturalist // Lord of the Ulvenwald",
		dayFace{"Kessig Naturalist", "Creature — Human Werewolf", "Whenever this creature attacks, add {R} or {G}. Until end of turn, you don't lose this mana as steps and phases end.\nDaybound (If a player casts no spells during their own turn, it becomes night next turn.)", "{R}{G}", 2, 2},
		dayFace{"Lord of the Ulvenwald", "Creature — Werewolf", "Other Wolves and Werewolves you control get +1/+1.\nWhenever this creature attacks, add {R} or {G}. Until end of turn, you don't lose this mana as steps and phases end.\nNightbound (If a player casts at least two spells during their own turn, it becomes day next turn.)", "", 3, 3},
		"{R}{G}", 2, false)
}

func TestDayboundR18_OakshadeStalker(t *testing.T) {
	daybound(t, "Oakshade Stalker // Moonlit Ambusher",
		dayFace{"Oakshade Stalker", "Creature — Human Ranger Werewolf", "You may cast this spell as though it had flash if you pay {2} more to cast it.\nDaybound (If a player casts no spells during their own turn, it becomes night next turn.)", "{2}{G}", 3, 3},
		dayFace{"Moonlit Ambusher", "Creature — Werewolf", "Nightbound (If a player casts at least two spells during their own turn, it becomes day next turn.)", "", 6, 3},
		"{2}{G}", 3, false)
}

// Cast while it is already night, Oakshade Stalker enters as Moonlit
// Ambusher.
func TestDayboundR18_OakshadeStalkerAtNight(t *testing.T) {
	daybound(t, "Oakshade Stalker // Moonlit Ambusher",
		dayFace{"Oakshade Stalker", "Creature — Human Ranger Werewolf", "You may cast this spell as though it had flash if you pay {2} more to cast it.\nDaybound (If a player casts no spells during their own turn, it becomes night next turn.)", "{2}{G}", 3, 3},
		dayFace{"Moonlit Ambusher", "Creature — Werewolf", "Nightbound (If a player casts at least two spells during their own turn, it becomes day next turn.)", "", 6, 3},
		"{2}{G}", 3, true)
}

const dayboundRows = `{"name": "Oakshade Stalker // Moonlit Ambusher", "oracle_text": "You may cast this spell as though it had flash if you pay {2} more to cast it.\nDaybound (If a player casts no spells during their own turn, it becomes night next turn.)\nNightbound (If a player casts at least two spells during their own turn, it becomes day next turn.)", "type_line": "Creature — Human Ranger Werewolf // Creature — Werewolf", "mana_cost": "", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Oakshade Stalker // Moonlit Ambusher", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "grant_flash_self", "args": [], "layer": null}, "raw": "you may cast this spell as though it had flash if you pay {2} more to cast it"}, {"__ast_type__": "Keyword", "name": "daybound", "args": [], "raw": "daybound"}, {"__ast_type__": "Keyword", "name": "nightbound", "args": [], "raw": "nightbound"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kessig Naturalist // Lord of the Ulvenwald", "oracle_text": "Whenever this creature attacks, add {R} or {G}. Until end of turn, you don't lose this mana as steps and phases end.\nDaybound (If a player casts no spells during their own turn, it becomes night next turn.)\nOther Wolves and Werewolves you control get +1/+1.\nWhenever this creature attacks, add {R} or {G}. Until end of turn, you don't lose this mana as steps and phases end.\nNightbound (If a player casts at least two spells during their own turn, it becomes day next turn.)", "type_line": "Creature — Human Werewolf // Creature — Werewolf", "mana_cost": "", "cmc": 2.0, "colors": ["G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Kessig Naturalist // Lord of the Ulvenwald", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{R}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{G}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "pick": 1, "or_more": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, add {r} or {g}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "mana_retention", "args": [], "layer": null}, "raw": "until end of turn, you don't lose this mana as steps and phases end"}, {"__ast_type__": "Keyword", "name": "daybound", "args": [], "raw": "daybound"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "multi_tribe_anthem", "args": [], "layer": null}, "raw": "other wolves and werewolves you control get +1/+1"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{R}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{G}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "pick": 1, "or_more": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, add {r} or {g}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "mana_retention", "args": [], "layer": null}, "raw": "until end of turn, you don't lose this mana as steps and phases end"}, {"__ast_type__": "Keyword", "name": "nightbound", "args": [], "raw": "nightbound"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
