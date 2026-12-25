package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1465 (tape r4): Adriana's per_card handler pumped every attacking
// creature once per attacking creature on top of the engine's melee, and
// Ardenn's "at the beginning of combat on your turn" handler was
// registered on the upkeep. Rows are the verbatim prod ast_dataset.jsonl
// entries.
const adrianaArdennRows = `
{"name": "Ardenn, Intrepid Archaeologist", "oracle_text": "At the beginning of combat on your turn, you may attach any number of Auras and Equipment you control to target permanent or player.\nPartner (You can have two commanders if both have partner.)", "type_line": "Legendary Creature — Kor Scout", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Ardenn, Intrepid Archaeologist", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "combat_start_yours", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "optional_effect", "args": ["you may attach any number of auras and equipment you control to target permanent or player"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of combat on your turn, you may attach any number of auras and equipment you control to target permanent or player"}, {"__ast_type__": "Keyword", "name": "partner", "args": [], "raw": "partner"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Adriana, Captain of the Guard", "oracle_text": "Melee (Whenever this creature attacks, it gets +1/+1 until end of turn for each opponent you attacked this combat.)\nOther creatures you control have melee. (If a creature has multiple instances of melee, each triggers separately.)", "type_line": "Legendary Creature — Human Knight", "mana_cost": "{3}{R}{W}", "cmc": 5.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Adriana, Captain of the Guard", "abilities": [{"__ast_type__": "Keyword", "name": "melee", "args": [], "raw": "melee"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "keyword_grant", "args": ["melee", "other"], "layer": null}, "raw": "other creatures you control have melee"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func adrianaArdennCard(t *testing.T, gs *gameengine.GameState, name string) *gameengine.Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(adrianaArdennRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %s", name)
	}
	p := addPerm(gs, 0, name, "legendary", "creature")
	p.Card.AST = ast
	p.Card.BasePower, p.Card.BaseToughness = 2, 4
	gameengine.FirePermanentETBTriggers(gs, p)
	gs.InvalidateCharacteristicsCache()
	return p
}

// Two creatures attack two different opponents: melee (granted by
// Adriana) gives each +2/+2 — once.
func TestAdriana1465_MeleeAppliesOnce(t *testing.T) {
	gs := newGame(t, 4)
	adrianaArdennCard(t, gs, "Adriana, Captain of the Guard")
	a := addPerm(gs, 0, "Knight A", "creature", "knight")
	b := addPerm(gs, 0, "Knight B", "creature", "knight")
	for i, p := range []*gameengine.Permanent{a, b} {
		p.Card.BasePower, p.Card.BaseToughness = 2, 2
		p.Flags["declared_attacker_this_combat"] = 1
		p.Flags["attacking"] = 1
		gameengine.SetAttackerDefender(p, i+1)
	}
	attackers := []*gameengine.Permanent{a, b}
	gameengine.ApplyMelee(gs, 0, attackers)
	for _, p := range attackers {
		fireAttack(gs, p)
	}
	for _, p := range attackers {
		if got := p.Power(); got != 4 {
			t.Fatalf("%s power %d after attacking two opponents with melee, want 4 (2 + 2)", p.Card.Name, got)
		}
	}
	if got := perCardPushes(gs, "Adriana, Captain of the Guard"); got != 0 {
		t.Fatalf("Adriana put %d trigger(s) on the stack, want 0 (melee is the engine's keyword)", got)
	}
}

func TestArdenn1465_AttachesAtBeginningOfCombatNotUpkeep(t *testing.T) {
	gs := newGame(t, 2)
	adrianaArdennCard(t, gs, "Ardenn, Intrepid Archaeologist")
	bear := addPerm(gs, 0, "Grizzly Bears", "creature")
	bear.Card.BasePower, bear.Card.BaseToughness = 3, 3
	sword := addPerm(gs, 0, "Bonesplitter", "artifact", "equipment")
	for _, seat := range []int{0, 1} {
		gs.Active = seat
		gameengine.FireCardTrigger(gs, "upkeep", map[string]interface{}{"active_seat": seat})
	}
	if sword.AttachedTo != nil {
		t.Fatal("Ardenn attached equipment during an upkeep")
	}
	if got := perCardPushes(gs, "Ardenn, Intrepid Archaeologist"); got != 0 {
		t.Fatalf("Ardenn put %d trigger(s) on the stack in upkeeps, want 0", got)
	}
	gs.Active = 1
	gameengine.FireCardTrigger(gs, "combat_begin", map[string]interface{}{"active_seat": 1})
	if got := perCardPushes(gs, "Ardenn, Intrepid Archaeologist"); got != 0 {
		t.Fatalf("Ardenn triggered %d time(s) at an opponent's beginning of combat, want 0", got)
	}
	gs.Active = 0
	gameengine.FireCardTrigger(gs, "combat_begin", map[string]interface{}{"active_seat": 0})
	if got := perCardPushes(gs, "Ardenn, Intrepid Archaeologist"); got != 1 {
		t.Fatalf("Ardenn triggered %d time(s) at its controller's beginning of combat, want 1", got)
	}
	if sword.AttachedTo != bear {
		t.Fatal("Ardenn did not attach Bonesplitter at the beginning of combat")
	}
}
