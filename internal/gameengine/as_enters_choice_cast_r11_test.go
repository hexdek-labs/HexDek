package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r11 g1001 #39-#44 (Cover of Darkness), g1003 #453-#458 (Urza's
// Incubator), g1006 #260-#268 (Roaming Throne): "As this enters, choose a
// creature type" is a replacement effect (made as the permanent enters),
// but a CAST permanent also put the etb_as node on the stack as an ETB
// trigger. The r8 fix gated only the non-cast entry path
// (FirePermanentETBTriggers); resolvePermanentSpellETB, the path every
// normally-cast permanent takes, still pushed it. Row is the verbatim
// prod ast_dataset.jsonl entry.
const coverOfDarknessRow = `{"name": "Cover of Darkness", "oracle_text": "As this enchantment enters, choose a creature type.\nCreatures of the chosen type have fear. (They can't be blocked except by artifact creatures and/or black creatures.)", "type_line": "Enchantment", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Cover of Darkness", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this enchantment enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["creatures of the chosen type have fear"], "layer": null}, "raw": "creatures of the chosen type have fear"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestAsEntersChoice_CastPermanentPushesNoTrigger(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(coverOfDarknessRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Cover of Darkness")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 4, 2
	gs.Phase, gs.Step = "main", "precombat_main"
	addBattlefield(gs, 2, "Gravecrawler", 2, 1, "creature", "zombie")
	card := &Card{Name: "Cover of Darkness", Owner: 2, Types: []string{"enchantment"}, AST: ast, CMC: 2, Colors: []string{"B"}}
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, card)
	AddMana(gs, gs.Seats[2], "B", 2, "probe")
	n0 := len(gs.EventLog)
	if err := CastSpell(gs, 2, card, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)

	var perm *Permanent
	for _, p := range gs.Seats[2].Battlefield {
		if p != nil && p.Card == card {
			perm = p
		}
	}
	if perm == nil {
		t.Fatal("Cover of Darkness did not resolve onto the battlefield")
	}
	if perm.ChosenCreatureType == "" {
		t.Fatal("Cover of Darkness entered without a chosen creature type")
	}
	for _, ev := range gs.EventLog[n0:] {
		if ev.Kind == "triggered_ability" && ev.Source == "Cover of Darkness" {
			t.Fatalf("Cover of Darkness put a triggered ability on the stack as it entered (%v); 'as this enters' is not a trigger", ev.Details)
		}
	}
}
