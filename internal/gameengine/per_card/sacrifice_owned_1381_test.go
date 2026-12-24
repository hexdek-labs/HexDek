package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// "Whenever you sacrifice a <thing>" cards with a per_card handler on the
// sacrifice event: the parsed trigger must not run the ability a second
// time. FireSacrificeASTTriggers skipped per_card-owned cards only when
// the handler was registered on the bare "sacrifice" event, but these
// handlers listen on permanent_sacrificed / artifact_sacrificed /
// food_sacrificed, so both ran (Korvold drew two cards per sacrifice).
// Rows are verbatim prod ast_dataset.jsonl entries.
const sacOwned1381Rows = `
{"name": "Szarel, Genesis Shepherd", "oracle_text": "Flying\nYou may play lands from your graveyard.\nWhenever you sacrifice another nontoken permanent during your turn, put a number of +1/+1 counters equal to Szarel's power on up to one other target creature.", "type_line": "Legendary Creature — Insect Druid", "mana_cost": "{2}{B}{R}{G}", "cmc": 5.0, "colors": ["B", "G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Szarel, Genesis Shepherd", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "play_lands_from_zone", "args": ["graveyard"], "layer": null}, "raw": "you may play lands from your graveyard"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "sacrifice_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["permanent during your turn, put a number of +1/+1 counters equal to ~'s power on up to one other target creature"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you sacrifice another nontoken permanent during your turn, put a number of +1/+1 counters equal to ~'s power on up to one other target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Captain Lannery Storm", "oracle_text": "Haste\nWhenever Captain Lannery Storm attacks, create a Treasure token. (It's an artifact with \"{T}, Sacrifice this token: Add one mana of any color.\")\nWhenever you sacrifice a Treasure, Captain Lannery Storm gets +1/+0 until end of turn.", "type_line": "Legendary Creature — Human Pirate", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Captain Lannery Storm", "abilities": [{"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["treasure", "artifact", "token"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ attacks, create a treasure token"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "sacrifice_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you sacrifice a treasure, ~ gets +1/+0 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Crime Novelist", "oracle_text": "Whenever you sacrifice an artifact, put a +1/+1 counter on this creature and add {R}.", "type_line": "Creature — Goblin Bard", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Crime Novelist", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "sacrifice_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you sacrifice an artifact, put a +1/+1 counter on this creature and add {r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Savra, Queen of the Golgari", "oracle_text": "Whenever you sacrifice a black creature, you may pay 2 life. If you do, each other player sacrifices a creature of their choice.\nWhenever you sacrifice a green creature, you may gain 2 life.", "type_line": "Legendary Creature — Elf Shaman", "mana_cost": "{2}{B}{G}", "cmc": 4.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Savra, Queen of the Golgari", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "sacrifice_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["creature, you may pay 2 life"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "each_other_player"}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you sacrifice a black creature, you may pay 2 life. if you do, each other player sacrifices a creature of their choice"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "sacrifice_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["creature, you may gain 2 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you sacrifice a green creature, you may gain 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Nuka-Cola Vending Machine", "oracle_text": "{1}, {T}: Create a Food token. (It's an artifact with \"{2}, {T}, Sacrifice this token: You gain 3 life.\")\nWhenever you sacrifice a Food, create a tapped Treasure token. (It's an artifact with \"{T}, Sacrifice this token: Add one mana of any color.\")", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Nuka-Cola Vending Machine", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["food", "artifact", "token"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{1}, {t}: create a food token"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "sacrifice_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["treasure"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": true}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you sacrifice a food, create a tapped treasure token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hearthhull, the Worldseed", "oracle_text": "Station (Tap another creature you control: Put charge counters equal to its power on this Spacecraft. Station only as a sorcery. It's an artifact creature at 8+.)\n2+ | {1}, {T}, Sacrifice a land: Draw two cards. You may play an additional land this turn.\n8+ | Flying, vigilance, haste\nWhenever you sacrifice a land, each opponent loses 2 life.", "type_line": "Legendary Artifact — Spacecraft", "mana_cost": "{1}{B}{R}{G}", "cmc": 4.0, "colors": ["B", "G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Hearthhull, the Worldseed", "abilities": [{"__ast_type__": "Keyword", "name": "station", "args": [], "raw": "station"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "land", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["2+ | {1}"]}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "2+ | {1}, {t}, sacrifice a land: draw two cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "extra_land_drop", "args": [1], "layer": null}], "layer": null}, "raw": "you may play an additional land this turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "station_level_ability", "args": [8, "flying, vigilance, haste"], "layer": null}, "raw": "8+ | flying, vigilance, haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "sacrifice_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you sacrifice a land, each opponent loses 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Korvold, Fae-Cursed King", "oracle_text": "Flying\nWhenever Korvold enters or attacks, sacrifice another permanent.\nWhenever you sacrifice a permanent, put a +1/+1 counter on Korvold and draw a card.", "type_line": "Legendary Creature — Dragon Noble", "mana_cost": "{2}{B}{R}{G}", "cmc": 5.0, "colors": ["B", "G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Korvold, Fae-Cursed King", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ enters or attacks, sacrifice another permanent"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "sacrifice_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you sacrifice a permanent, put a +1/+1 counter on ~ and draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tireless Tracker", "oracle_text": "Landfall — Whenever a land you control enters, investigate. (Create a Clue token. It's an artifact with \"{2}, Sacrifice this token: Draw a card.\")\nWhenever you sacrifice a Clue, put a +1/+1 counter on this creature.", "type_line": "Creature — Human Scout", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Tireless Tracker", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["landfall", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["clue"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a land you control enters, investigate"}], "layer": null}, "raw": "landfall - whenever a land you control enters, investigate"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "sacrifice_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you sacrifice a clue, put a +1/+1 counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

type sacOwnedFixture struct {
	gs  *gameengine.GameState
	src *gameengine.Permanent
}

func sacOwnedSetup(t *testing.T, name string, pt [2]int, types ...string) sacOwnedFixture {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(sacOwned1381Rows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	gs := gameengine.NewGameState(2, rand.New(rand.NewSource(7)), nil)
	gs.Cards = corpus
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	for s := 0; s < 2; s++ {
		for i := 0; i < 10; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &gameengine.Card{Name: "Forest", Owner: s, Types: []string{"basic", "land", "forest"}})
		}
		sacOwnedAdd(gs, s, &gameengine.Card{Name: "Grizzly Bears", Owner: s, Types: []string{"creature", "bear"}, Colors: []string{"G"}, BasePower: 2, BaseToughness: 2})
	}
	c := &gameengine.Card{Name: name, AST: ast, Owner: 0, Types: append([]string(nil), types...), BasePower: pt[0], BaseToughness: pt[1]}
	return sacOwnedFixture{gs: gs, src: sacOwnedAdd(gs, 0, c)}
}

func sacOwnedAdd(gs *gameengine.GameState, seat int, c *gameengine.Card) *gameengine.Permanent {
	p := &gameengine.Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(),
		Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	return p
}

func sacOwnedToken(gs *gameengine.GameState, kind string) *gameengine.Permanent {
	return sacOwnedAdd(gs, 0, &gameengine.Card{Name: kind + " Token", Owner: 0,
		Types: []string{"token", "artifact", strings.ToLower(kind)}, TypeLine: "Token Artifact — " + kind})
}

func (f sacOwnedFixture) sacrifice(p *gameengine.Permanent) {
	gameengine.SacrificePermanent(f.gs, p, "test")
	gameengine.DrainStack(f.gs)
}

func TestSacOwned1381_KorvoldDrawsOncePerSacrifice(t *testing.T) {
	f := sacOwnedSetup(t, "Korvold, Fae-Cursed King", [2]int{4, 4}, "legendary", "creature", "dragon")
	f.sacrifice(sacOwnedToken(f.gs, "Clue"))
	if got := len(f.gs.Seats[0].Hand); got != 1 {
		t.Errorf("Korvold drew %d cards for one sacrifice, want 1", got)
	}
	if got := f.src.Counters["+1/+1"]; got != 1 {
		t.Errorf("Korvold has %d +1/+1 counters after one sacrifice, want 1", got)
	}
	for _, p := range f.gs.Seats[1].Battlefield {
		if n := p.Counters["+1/+1"]; n != 0 {
			t.Errorf("opponent's %s got %d +1/+1 counters from Korvold", p.Card.DisplayName(), n)
		}
	}
}

func TestSacOwned1381_TirelessTrackerOneCounterPerClue(t *testing.T) {
	f := sacOwnedSetup(t, "Tireless Tracker", [2]int{3, 2}, "creature", "human", "scout")
	f.sacrifice(sacOwnedToken(f.gs, "Clue"))
	if got := f.src.Counters["+1/+1"]; got != 1 {
		t.Errorf("Tireless Tracker has %d +1/+1 counters after one Clue, want 1", got)
	}
}

func TestSacOwned1381_NukaColaOneTreasurePerFood(t *testing.T) {
	f := sacOwnedSetup(t, "Nuka-Cola Vending Machine", [2]int{0, 0}, "artifact")
	f.sacrifice(sacOwnedToken(f.gs, "Food"))
	n := 0
	for _, p := range f.gs.Seats[0].Battlefield {
		if strings.Contains(strings.ToLower(p.Card.DisplayName()+" "+p.Card.TypeLine+" "+strings.Join(p.Card.Types, " ")), "treasure") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("Nuka-Cola made %d Treasures for one Food, want 1", n)
	}
}

func TestSacOwned1381_HearthhullDrainsTwoPerLand(t *testing.T) {
	f := sacOwnedSetup(t, "Hearthhull, the Worldseed", [2]int{0, 0}, "legendary", "artifact", "spacecraft")
	land := sacOwnedAdd(f.gs, 0, &gameengine.Card{Name: "Forest", Owner: 0, Types: []string{"basic", "land", "forest"}})
	start := f.gs.Seats[1].Life
	f.sacrifice(land)
	if got := start - f.gs.Seats[1].Life; got != 2 {
		t.Errorf("opponent lost %d life for one land sacrifice, want 2", got)
	}
}

func TestSacOwned1381_LanneryStormPlusOnePerTreasure(t *testing.T) {
	f := sacOwnedSetup(t, "Captain Lannery Storm", [2]int{2, 2}, "legendary", "creature", "human", "pirate")
	f.sacrifice(sacOwnedToken(f.gs, "Treasure"))
	f.gs.InvalidateCharacteristicsCache()
	if got := f.src.Power(); got != 3 {
		t.Errorf("Captain Lannery Storm has power %d after one Treasure, want 3", got)
	}
}

func TestSacOwned1381_CrimeNovelistOneCounterPerArtifact(t *testing.T) {
	f := sacOwnedSetup(t, "Crime Novelist", [2]int{1, 1}, "creature", "goblin", "bard")
	f.sacrifice(sacOwnedToken(f.gs, "Clue"))
	if got := f.src.Counters["+1/+1"]; got != 1 {
		t.Errorf("Crime Novelist has %d +1/+1 counters after one artifact, want 1", got)
	}
}

func TestSacOwned1381_SavraGainsTwoPerGreenCreature(t *testing.T) {
	f := sacOwnedSetup(t, "Savra, Queen of the Golgari", [2]int{2, 2}, "legendary", "creature", "elf", "shaman")
	start := f.gs.Seats[0].Life
	f.sacrifice(f.gs.Seats[0].Battlefield[0]) // the green Grizzly Bears
	if got := f.gs.Seats[0].Life - start; got != 2 {
		t.Errorf("Savra gained %d life for one green creature, want 2", got)
	}
}
