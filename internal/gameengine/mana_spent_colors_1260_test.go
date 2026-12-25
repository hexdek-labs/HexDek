package gameengine

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1260 — "if {C} was spent to cast this spell / it". Rows verbatim from
// the prod dataset (2026-12).

const spentRowPlaxmanta = `{"name": "Plaxmanta", "oracle_text": "Flash\nWhen this creature enters, creatures you control gain shroud until end of turn. (They can't be the targets of spells or abilities.)\nWhen this creature enters, sacrifice it unless {G} was spent to cast it.", "type_line": "Creature — Beast", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Plaxmanta", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "shroud", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, creatures you control gain shroud until end of turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, sacrifice it unless {g} was spent to cast it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

const spentRowTorrentOfSouls = `{"name": "Torrent of Souls", "oracle_text": "Return up to one target creature card from your graveyard to the battlefield if {B} was spent to cast this spell. Creatures target player controls get +2/+0 and gain haste until end of turn if {R} was spent to cast this spell. (Do both if {B}{R} was spent.)", "type_line": "Sorcery", "mana_cost": "{4}{B/R}", "cmc": 5.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Torrent of Souls", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}], "layer": null}, "raw": "return up to one target creature card from your graveyard to the battlefield if {b} was spent to cast this spell"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ctp_controls_buff", "args": [], "layer": null}, "raw": "creatures target player controls get +2/+0 and gain haste until end of turn if {r} was spent to cast this spell"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

const spentRowVibrance = `{"name": "Vibrance", "oracle_text": "When this creature enters, if {R}{R} was spent to cast it, this creature deals 3 damage to any target.\nWhen this creature enters, if {G}{G} was spent to cast it, search your library for a land card, reveal it, put it into your hand, then shuffle. You gain 2 life.\nEvoke {R/G}{R/G}", "type_line": "Creature — Elemental Incarnation", "mana_cost": "{3}{R/G}{R/G}", "cmc": 5.0, "colors": ["G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Vibrance", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["{r}{r} was spent to cast it"]}, "body": {"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, if {r}{r} was spent to cast it, this creature deals 3 damage to any target"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["{g}{g} was spent to cast it"]}, "body": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "land", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": true, "reveal": true, "rest": null}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, if {g}{g} was spent to cast it, search your library for a land card, reveal it, put it into your hand, then shuffle"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain 2 life"}, {"__ast_type__": "Keyword", "name": "evoke", "args": ["{r/g}{r/g}"], "raw": "evoke {r/g}{r/g}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

const spentRowSeedSpark = `{"name": "Seed Spark", "oracle_text": "Destroy target artifact or enchantment. If {G} was spent to cast this spell, create two 1/1 green Saproling creature tokens.", "type_line": "Instant", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Seed Spark", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target artifact or enchantment"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "colored_mana_spent_check", "args": ["G"], "layer": null}, "create two 1/1 green saproling creature tokens"], "layer": null}, "raw": "if {g} was spent to cast this spell, create two 1/1 green saproling creature tokens"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

const spentRowMythosOfBrokkos = `{"name": "Mythos of Brokkos", "oracle_text": "If {U}{B} was spent to cast this spell, search your library for a card, put that card into your graveyard, then shuffle.\nReturn up to two permanent cards from your graveyard to your hand.", "type_line": "Sorcery", "mana_cost": "{2}{G}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Mythos of Brokkos", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["{u}{b} was spent to cast this spell", "search your library for a card, put that card into your graveyard, then shuffle"], "layer": null}, "raw": "if {u}{b} was spent to cast this spell, search your library for a card, put that card into your graveyard, then shuffle"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Recurse", "kind": "recurse", "query": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "up_to_n", "count": 2, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "your_graveyard", "destination": "hand"}], "layer": null}, "raw": "return up to two permanent cards from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

const spentRowRepelIntruders = `{"name": "Repel Intruders", "oracle_text": "Create two 1/1 white Kithkin Soldier creature tokens if {W} was spent to cast this spell. Counter up to one target creature spell if {U} was spent to cast this spell. (Do both if {W}{U} was spent.)", "type_line": "Instant", "mana_cost": "{3}{W/U}", "cmc": 4.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Repel Intruders", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create two 1/1 white kithkin soldier creature tokens if {w} was spent to cast this spell"], "layer": null}], "layer": null}, "raw": "create two 1/1 white kithkin soldier creature tokens if {w} was spent to cast this spell"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["split: effect per color spent"], "layer": null}], "layer": null}, "raw": "counter up to one target creature spell if {u} was spent to cast this spell"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`


type spentRowMeta struct {
	Name     string `json:"name"`
	TypeLine string `json:"type_line"`
	ManaCost string `json:"mana_cost"`
	CMC      float64 `json:"cmc"`
}

// spentCard builds a hand card from an exported row.
func spentCard(t *testing.T, gs *GameState, seat int, row string) *Card {
	t.Helper()
	var meta spentRowMeta
	if err := json.Unmarshal([]byte(row), &meta); err != nil {
		t.Fatalf("row: %v", err)
	}
	c, err := astload.LoadReader(strings.NewReader(row))
	if err != nil {
		t.Fatalf("load %s: %v", meta.Name, err)
	}
	ast, ok := c.Get(meta.Name)
	if !ok {
		t.Fatalf("%s not loaded", meta.Name)
	}
	types := []string{}
	tl := strings.ToLower(meta.TypeLine)
	for _, ty := range []string{"creature", "instant", "sorcery", "artifact", "enchantment"} {
		if strings.Contains(tl, ty) {
			types = append(types, ty)
		}
	}
	card := &Card{Name: meta.Name, Owner: seat, Types: types, AST: ast,
		ManaCostString: meta.ManaCost, CMC: int(meta.CMC)}
	gs.Seats[seat].Hand = append(gs.Seats[seat].Hand, card)
	return card
}

// fillPool sets the seat's typed pool from a colour string ("RRGGx": x =
// colourless).
func fillPool(gs *GameState, seat int, colors string) {
	s := gs.Seats[seat]
	p := EnsureTypedPool(s)
	*p = ColoredManaPool{}
	for _, ch := range colors {
		switch ch {
		case 'W':
			p.W++
		case 'U':
			p.U++
		case 'B':
			p.B++
		case 'R':
			p.R++
		case 'G':
			p.G++
		case 'x':
			p.C++
		case '*':
			p.Any++
		}
	}
	s.ManaPool = p.Total()
}

func newSpentGame(t *testing.T) *GameState {
	t.Helper()
	gs := newFixtureGame(t)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "precombat_main", ""
	return gs
}

func countTokensOf(gs *GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsToken() {
			n++
		}
	}
	return n
}

// Seed Spark ({3}{W}): "Destroy target artifact or enchantment. If {G} was
// spent to cast this spell, create two 1/1 green Saproling creature tokens."
func TestManaSpent_SeedSpark(t *testing.T) {
	for _, tc := range []struct {
		pool  string
		wantT int
	}{{"Wxxx", 0}, {"WGxx", 2}} {
		gs := newSpentGame(t)
		card := spentCard(t, gs, 0, spentRowSeedSpark)
		addBattlefield(gs, 1, "Ornithopter", 0, 2, "artifact") // a legal target (#1291 cast gate)
		fillPool(gs, 0, tc.pool)
		if err := CastSpell(gs, 0, card, nil); err != nil {
			t.Fatalf("%s: cast: %v", tc.pool, err)
		}
		DrainStack(gs)
		if got := countTokensOf(gs, 0); got != tc.wantT {
			t.Errorf("Seed Spark paid with %s: %d Saprolings, want %d", tc.pool, got, tc.wantT)
		}
	}
}

// Torrent of Souls ({4}{B/R}): reanimate if {B} was spent; creatures target
// player controls get +2/+0 and haste if {R} was spent.
func TestManaSpent_TorrentOfSouls(t *testing.T) {
	for _, tc := range []struct {
		pool          string
		wantReanimate bool
		wantBuff      bool
	}{
		{"Rxxxx", false, true},
		{"Bxxxx", true, false},
		{"BRxxx", true, true},
	} {
		gs := newSpentGame(t)
		bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
		dead := &Card{Name: "Hill Giant", Owner: 0, Types: []string{"creature"}, BasePower: 3, BaseToughness: 3}
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, dead)
		card := spentCard(t, gs, 0, spentRowTorrentOfSouls)
		fillPool(gs, 0, tc.pool)
		if err := CastSpell(gs, 0, card, nil); err != nil {
			t.Fatalf("%s: cast: %v", tc.pool, err)
		}
		DrainStack(gs)
		reanimated := false
		for _, p := range gs.Seats[0].Battlefield {
			if p.Card == dead {
				reanimated = true
			}
		}
		buffed := gs.PowerOf(bear) == 4 && gs.HasKeywordOf(bear, "haste")
		if reanimated != tc.wantReanimate {
			t.Errorf("Torrent paid with %s: reanimated=%v, want %v", tc.pool, reanimated, tc.wantReanimate)
		}
		if buffed != tc.wantBuff {
			t.Errorf("Torrent paid with %s: bear %d power haste=%v, want buffed=%v", tc.pool, gs.PowerOf(bear), gs.HasKeywordOf(bear, "haste"), tc.wantBuff)
		}
	}
}

// Vibrance ({3}{R/G}{R/G}): "When this creature enters, if {R}{R} was spent
// to cast it, this creature deals 3 damage to any target."
func TestManaSpent_VibranceETB(t *testing.T) {
	for _, tc := range []struct {
		pool    string
		wantDmg bool
	}{{"RRxxx", true}, {"RGxxx", false}} {
		gs := newSpentGame(t)
		card := spentCard(t, gs, 0, spentRowVibrance)
		card.BasePower, card.BaseToughness = 4, 4
		fillPool(gs, 0, tc.pool)
		if err := CastSpell(gs, 0, card, nil); err != nil {
			t.Fatalf("%s: cast: %v", tc.pool, err)
		}
		DrainStack(gs)
		dealt := gs.Seats[1].Life < 20
		if dealt != tc.wantDmg {
			t.Errorf("Vibrance paid with %s: opponent life %d, want damage=%v", tc.pool, gs.Seats[1].Life, tc.wantDmg)
		}
	}
}

// Plaxmanta ({1}{U}): "When this creature enters, sacrifice it unless {G}
// was spent to cast it."
func TestManaSpent_PlaxmantaSacrifice(t *testing.T) {
	for _, tc := range []struct {
		pool     string
		wantKept bool
	}{{"Ux", false}, {"UG", true}} {
		gs := newSpentGame(t)
		card := spentCard(t, gs, 0, spentRowPlaxmanta)
		card.BasePower, card.BaseToughness = 2, 2
		fillPool(gs, 0, tc.pool)
		if err := CastSpell(gs, 0, card, nil); err != nil {
			t.Fatalf("%s: cast: %v", tc.pool, err)
		}
		DrainStack(gs)
		kept := false
		for _, p := range gs.Seats[0].Battlefield {
			if p.Card == card {
				kept = true
			}
		}
		if kept != tc.wantKept {
			t.Errorf("Plaxmanta paid with %s: on battlefield=%v, want %v", tc.pool, kept, tc.wantKept)
		}
	}
}

// Repel Intruders ({3}{W/U}): two Kithkin if {W} was spent.
func TestManaSpent_RepelIntrudersTokens(t *testing.T) {
	for _, tc := range []struct {
		pool  string
		wantT int
	}{{"Uxxx", 0}, {"Wxxx", 2}} {
		gs := newSpentGame(t)
		card := spentCard(t, gs, 0, spentRowRepelIntruders)
		fillPool(gs, 0, tc.pool)
		if err := CastSpell(gs, 0, card, nil); err != nil {
			t.Fatalf("%s: cast: %v", tc.pool, err)
		}
		DrainStack(gs)
		if got := countTokensOf(gs, 0); got != tc.wantT {
			t.Errorf("Repel Intruders paid with %s: %d tokens, want %d", tc.pool, got, tc.wantT)
		}
	}
}

// Mythos of Brokkos ({2}{G}{G}): the "If {U}{B} was spent" sentence is
// printed BEFORE the main body.
func TestManaSpent_MythosOfBrokkosLeadingTail(t *testing.T) {
	for _, tc := range []struct {
		pool       string
		wantSearch bool
	}{{"GGxx", false}, {"GGUB", true}} {
		gs := newSpentGame(t)
		gs.Seats[0].Library = []*Card{{Name: "l1", Owner: 0, Types: []string{"instant"}}, {Name: "l2", Owner: 0, Types: []string{"instant"}}, {Name: "l3", Owner: 0, Types: []string{"instant"}}}
		card := spentCard(t, gs, 0, spentRowMythosOfBrokkos)
		fillPool(gs, 0, tc.pool)
		if err := CastSpell(gs, 0, card, nil); err != nil {
			t.Fatalf("%s: cast: %v", tc.pool, err)
		}
		DrainStack(gs)
		searched := len(gs.Seats[0].Library) == 2
		if searched != tc.wantSearch {
			t.Errorf("Mythos of Brokkos paid with %s: library %d, want searched=%v", tc.pool, len(gs.Seats[0].Library), tc.wantSearch)
		}
	}
}

// A Vibrance that was not cast (no mana spent) never meets "if {R}{R} was
// spent to cast it".
func TestManaSpent_UncastPermanentHasNoRecord(t *testing.T) {
	gs := newSpentGame(t)
	card := spentCard(t, gs, 0, spentRowVibrance)
	gs.Seats[0].Hand = nil
	p := &Permanent{Card: card, Controller: 0, Owner: 0, Flags: map[string]int{}, Counters: map[string]int{}, Timestamp: gs.NextTimestamp()}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	FirePermanentETBTriggers(gs, p)
	DrainStack(gs)
	if gs.Seats[1].Life != 20 {
		t.Errorf("uncast Vibrance dealt damage (opponent life %d)", gs.Seats[1].Life)
	}
}

// Mana of any colour (the "any" bucket) can stand in for the missing pip:
// the player would have produced the colour that counts.
func TestManaSpent_AnyColourManaCounts(t *testing.T) {
	gs := newSpentGame(t)
	card := spentCard(t, gs, 0, spentRowSeedSpark)
	addBattlefield(gs, 1, "Ornithopter", 0, 2, "artifact") // a legal target (#1291 cast gate)
	fillPool(gs, 0, "W*xx")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)
	if got := countTokensOf(gs, 0); got != 2 {
		t.Errorf("Seed Spark paid with any-colour mana: %d Saprolings, want 2", got)
	}
}

func TestManaSpent_ColorsSatisfied(t *testing.T) {
	for _, tc := range []struct {
		rec  map[string]int
		need map[string]int
		want bool
	}{
		{map[string]int{"R": 1}, map[string]int{"R": 1}, true},
		{map[string]int{"R": 1}, map[string]int{"R": 2}, false},
		{map[string]int{"R": 1, "any": 1}, map[string]int{"R": 2}, true},
		{map[string]int{"W": 1, "U": 1}, map[string]int{"W": 1, "U": 1}, true},
		{map[string]int{"W": 1}, map[string]int{"W": 1, "U": 1}, false},
		{map[string]int{}, map[string]int{"C": 1}, false},
	} {
		if got := colorsSpentSatisfied(tc.rec, tc.need); got != tc.want {
			t.Errorf("colorsSpentSatisfied(%v, %v) = %v, want %v", tc.rec, tc.need, got, tc.want)
		}
	}
	for txt, want := range map[string]bool{
		"{r}{r} was spent to cast it":            true,
		"if {w}{u} was spent to cast this spell": true,
		"at least three mana was spent":          false,
	} {
		if _, ok := parseSpentColors(txt); ok != want {
			t.Errorf("parseSpentColors(%q) ok=%v, want %v", txt, ok, want)
		}
	}
	for raw, want := range map[string]bool{
		"return up to one target creature card from your graveyard to the battlefield if {b} was spent to cast this spell": true,
		"destroy target nonland permanent if it's a creature or if {g}{w} was spent to cast this spell":                    false,
		"~ deals 3 damage to each creature without flying if {r} was spent to cast this spell and 3 damage to each creature with flying if {g} was spent to cast this spell": false,
	} {
		if _, ok := trailingSpentCondition(raw); ok != want {
			t.Errorf("trailingSpentCondition(%q) ok=%v, want %v", raw, ok, want)
		}
	}
}
