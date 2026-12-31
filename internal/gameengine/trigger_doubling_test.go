package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Source-based trigger doubling (trigger_doubling.go): "If a triggered
// ability of <X> you control triggers, it triggers an additional time."
// Roaming Throne logged "trigger doubling not yet implemented" (tape r11
// g1006); Katara / Clara doubled only ETB triggers. Row is the verbatim
// prod ast_dataset.jsonl entry.
const roamingThroneRow = `{"name": "Roaming Throne", "oracle_text": "Ward {2}\nAs this creature enters, choose a creature type.\nThis creature is the chosen type in addition to its other types.\nIf a triggered ability of another creature you control of the chosen type triggers, it triggers an additional time.", "type_line": "Artifact Creature — Golem", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Roaming Throne", "abilities": [{"__ast_type__": "Keyword", "name": "ward", "args": ["{2}"], "raw": "ward {2}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this creature enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chosen_type_added", "args": [], "layer": "4"}, "raw": "this creature is the chosen type in addition to its other types"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["a triggered ability of another creature you control of the chosen type triggers", "it triggers an additional time"], "layer": null}, "raw": "if a triggered ability of another creature you control of the chosen type triggers, it triggers an additional time"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func roamingThroneGame(t *testing.T, chosen string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(roamingThroneRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Roaming Throne")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 6, 1
	throne := addBattlefieldWithAST(gs, 1, "Roaming Throne", 4, 4, ast, "artifact", "creature", "golem")
	throne.ChosenCreatureType = chosen
	return gs, throne
}

// drawTrigger is a generic "whenever ~ attacks, draw a card" ability.
func drawTrigger() *gameast.Triggered {
	return &gameast.Triggered{
		Trigger: gameast.Trigger{Event: "attack"},
		Effect:  &gameast.Draw{Count: *gameast.NumInt(1), Target: gameast.Filter{Base: "self"}},
		Raw:     "whenever this creature attacks, draw a card",
	}
}

func triggerFormations(gs *GameState, from int, source string) int {
	n := 0
	for _, ev := range gs.EventLog[from:] {
		if ev.Kind == "triggered_ability" && ev.Source == source {
			n++
		}
	}
	return n
}

func TestRoamingThrone_DoublesChosenTypeCreaturesTriggers(t *testing.T) {
	gs, _ := roamingThroneGame(t, "elf")
	elf := addBattlefield(gs, 1, "Llanowar Elves", 1, 1, "creature", "elf", "druid")
	trig := drawTrigger()
	elf.Card.AST = &gameast.CardAST{Name: "Llanowar Elves", Abilities: []gameast.Ability{trig}}
	n0 := len(gs.EventLog)
	PushTriggeredAbilityNode(gs, elf, trig)
	if got := triggerFormations(gs, n0, "Llanowar Elves"); got != 2 {
		t.Fatalf("the Elf's trigger formed %d time(s) under Roaming Throne (chosen: elf), want 2", got)
	}
}

func TestRoamingThrone_FilterStillApplies(t *testing.T) {
	cases := []struct {
		name  string
		seat  int
		types []string
	}{
		{"other creature type", 1, []string{"creature", "goblin"}},
		{"opponent's elf", 2, []string{"creature", "elf"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gs, _ := roamingThroneGame(t, "elf")
			p := addBattlefield(gs, tc.seat, "Subject", 1, 1, tc.types...)
			trig := drawTrigger()
			p.Card.AST = &gameast.CardAST{Name: "Subject", Abilities: []gameast.Ability{trig}}
			n0 := len(gs.EventLog)
			PushTriggeredAbilityNode(gs, p, trig)
			if got := triggerFormations(gs, n0, "Subject"); got != 1 {
				t.Fatalf("trigger formed %d time(s), want 1", got)
			}
		})
	}
	// "another": the Throne's own triggers are not doubled.
	gs, throne := roamingThroneGame(t, "golem")
	trig := drawTrigger()
	n0 := len(gs.EventLog)
	PushTriggeredAbilityNode(gs, throne, trig)
	if got := triggerFormations(gs, n0, "Roaming Throne"); got != 1 {
		t.Fatalf("Roaming Throne's own trigger formed %d time(s), want 1", got)
	}
}

// Event- and source-based doublers each add one: Panharmonicon + Roaming
// Throne on a chosen-type creature's ETB trigger is three triggers.
func TestRoamingThrone_StacksAdditivelyWithPanharmonicon(t *testing.T) {
	gs, _ := roamingThroneGame(t, "elf")
	pan := addBattlefield(gs, 1, "Panharmonicon", 0, 0, "artifact")
	RegisterPanharmonicon(gs, pan)
	etb := &gameast.Triggered{
		Trigger: gameast.Trigger{Event: "etb"},
		Effect:  &gameast.Draw{Count: *gameast.NumInt(1), Target: gameast.Filter{Base: "self"}},
		Raw:     "when this creature enters, draw a card",
	}
	elf := addBattlefield(gs, 1, "Elvish Visionary", 1, 1, "creature", "elf", "shaman")
	elf.Card.AST = &gameast.CardAST{Name: "Elvish Visionary", Abilities: []gameast.Ability{etb}}
	n0 := len(gs.EventLog)
	FirePermanentETBTriggers(gs, elf)
	if got := triggerFormations(gs, n0, "Elvish Visionary"); got != 3 {
		t.Fatalf("the ETB trigger formed %d time(s) with Panharmonicon + Roaming Throne, want 3", got)
	}
}

func TestSourceTriggerDoublers_ParseFamily(t *testing.T) {
	mk := func(raw string) *Card {
		return &Card{Name: "Doubler", AST: &gameast.CardAST{Name: "Doubler", Abilities: []gameast.Ability{
			&gameast.Static{Raw: raw, Modification: &gameast.Modification{ModKind: "if_intervening_tail"}},
		}}}
	}
	for raw, want := range map[string]int{
		"if a triggered ability of an ally you control triggers, that ability triggers an additional time":                         1, // Katara
		"if a triggered ability of another elemental you control triggers, it triggers an additional time":                         1, // Twinflame Travelers
		"if a triggered ability of a legendary creature you control triggers, that ability triggers an additional time":            1, // Annie Joins Up
		"if a triggered ability of a ninja creature you control triggers, that ability triggers an additional time":                1, // Splinter
		"if a triggered ability of equipped creature triggers, that ability triggers an additional time":                           0, // Wizard's Staff: prowess_instances.go
		"if a triggered ability of a creature you control with power 2 or less triggers, that ability triggers an additional time": 1, // Delney: the power bound is read now
	} {
		if got := len(sourceTriggerDoublersOf(mk(raw))); got != want {
			t.Errorf("%q: %d doubler(s), want %d", raw, got, want)
		}
	}
}
