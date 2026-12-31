package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Choose target <permanent>." then "... it": the choosing sentence was an
// unresolved residual, so "it" in the next sentence fell back to the
// ability's source. Rows are verbatim export entries; 4 seats.
const chooseTargetRows = `
{"name": "Forge of Heroes", "oracle_text": "{T}: Add {C}.\n{T}: Choose target commander that entered this turn. Put a +1/+1 counter on it if it's a creature and a loyalty counter on it if it's a planeswalker.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Forge of Heroes", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["choose target commander that entered this turn"], "layer": null}, "timing_restriction": null, "raw": "{t}: choose target commander that entered this turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "put a +1/+1 counter on it if it's a creature and a loyalty counter on it if it's a planeswalker"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func chooseTargetGame(t *testing.T, name string, types ...string) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(chooseTargetRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(127)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	return gs, addBattlefieldWithAST(gs, 0, name, 0, 0, ast, types...)
}

func TestChooseTarget_ForgeOfHeroesCountersTheCommander(t *testing.T) {
	gs, forge := chooseTargetGame(t, "Forge of Heroes", "land")
	kytheon := addBattlefield(gs, 0, "Kytheon, Hero of Akros", 2, 1, "creature", "legendary")
	if err := ActivateAbility(gs, 0, forge, 1, []Target{{Kind: TargetKindPermanent, Permanent: kytheon, Seat: 0}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	if kytheon.Counters["+1/+1"] != 1 || forge.Counters["+1/+1"] != 0 {
		t.Fatalf("the counter goes on the chosen commander: Kytheon %d, Forge %d", kytheon.Counters["+1/+1"], forge.Counters["+1/+1"])
	}
}

// Sibling (not on the benchmark): Stardew Valley's "{3}, {T}: Choose target
// permanent you control." names the announced permanent for the rest of
// the ability ("... that permanent"), whatever the source.
func TestChooseTarget_StardewValleyNamesThePermanent(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(131)), nil)
	valley := addBattlefield(gs, 0, "Stardew Valley", 0, 0, "land")
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	item := &StackItem{Kind: "activated", Controller: 0, Source: valley,
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: bear, Seat: 0}}}
	gs.resolvingItems = append(gs.resolvingItems, item)
	frame := pushPronounFrame(gs)
	if !resolveChooseTargetText(gs, valley, "choose target permanent you control") {
		t.Fatal("the choosing sentence resolves")
	}
	if got := pronounReferent(gs, gameast.Filter{Base: "it"}); got != bear {
		t.Fatalf("\"it\" now names the chosen permanent, got %v", got)
	}
	popPronounFrame(gs, frame)
	gs.resolvingItems = gs.resolvingItems[:len(gs.resolvingItems)-1]
	if resolveChooseTargetText(gs, valley, "choose a creature type") {
		t.Fatal("a choice that is not a target is not this sentence")
	}
}
