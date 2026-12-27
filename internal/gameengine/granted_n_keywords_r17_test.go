package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Verbatim prod rows.
const grantedNKeywordRows = `{"name": "Eldrazi Conscription", "oracle_text": "Enchant creature\nEnchanted creature gets +10/+10 and has trample and annihilator 2. (Whenever it attacks, defending player sacrifices two permanents of their choice.)", "type_line": "Kindred Enchantment — Eldrazi Aura", "mana_cost": "{8}", "cmc": 8.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Eldrazi Conscription", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_buff_grant", "args": [10, 10, "trample and annihilator 2", {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature gets +10/+10 and has trample and annihilator 2"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Lost Monarch of Ifnir", "oracle_text": "Afflict 3 (Whenever this creature becomes blocked, defending player loses 3 life.)\nOther Zombies you control have afflict 3.\nAt the beginning of your second main phase, if a player was dealt combat damage by a Zombie this turn, mill three cards, then you may return a creature card from your graveyard to your hand.", "type_line": "Creature — Zombie Noble", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Lost Monarch of Ifnir", "abilities": [{"__ast_type__": "Keyword", "name": "afflict", "args": [3], "raw": "afflict 3"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_you_control_have", "args": ["other zombies", "afflict 3"], "layer": null}, "raw": "other zombies you control have afflict 3"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "beginning_of_ordinal_step", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if a player was dealt combat damage by a zombie this turn, mill three cards, then you may return a creature card from your graveyard to your hand"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your second main phase, if a player was dealt combat damage by a zombie this turn, mill three cards, then you may return a creature card from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func grantedNKeywordAST(t *testing.T, name string) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(grantedNKeywordRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row %s", name)
	}
	return &Card{Name: name, AST: ast}
}

// Tape r17 g1605 #1939-#1962: Hollowhenge Overlord enchanted with Eldrazi
// Conscription ("gets +10/+10 and has trample and annihilator 2")
// attacked S2; the +10 and trample applied, annihilator never triggered.
func TestEldraziConscriptionR17_GrantsAnnihilatorTwo(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 36, 1, "combat", "declare_attackers"
	overlord := addBattlefield(gs, 1, "Hollowhenge Overlord", 4, 4, "creature", "wolf")
	ec := grantedNKeywordAST(t, "Eldrazi Conscription")
	aura := addBattlefieldWithAST(gs, 1, "Eldrazi Conscription", 0, 0, ec.AST, "kindred", "enchantment", "eldrazi", "aura")
	aura.AttachedTo = overlord
	RegisterContinuousEffectsForPermanent(gs, aura)
	for i := 0; i < 4; i++ {
		addBattlefield(gs, 2, "Rock", 0, 0, "artifact")
	}
	if !gs.HasKeywordOf(overlord, "trample") {
		t.Fatal("the enchanted creature lacks trample (control)")
	}
	if got := GetAnnihilatorN(gs, overlord); got != 2 {
		t.Fatalf("annihilator N = %d, want 2", got)
	}
	setAttackerDefender(overlord, 2)
	FireAnnihilatorTriggers(gs, []*Permanent{overlord})
	if got := len(gs.Seats[2].Battlefield); got != 2 {
		t.Fatalf("defending player has %d permanents, want 2 (sacrificed two)", got)
	}
}

// Tape r17 g1604 #1849-#1851: Varina, Lich Queen (a Zombie) was blocked
// while Lost Monarch of Ifnir ("Other Zombies you control have afflict
// 3") was on the battlefield, and the defending player lost no life.
func TestLostMonarchR17_GrantsAfflictThree(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 42, 1, "combat", "declare_blockers"
	lm := grantedNKeywordAST(t, "Lost Monarch of Ifnir")
	monarch := addBattlefieldWithAST(gs, 1, "Lost Monarch of Ifnir", 4, 4, lm.AST, "creature", "zombie", "noble")
	RegisterContinuousEffectsForPermanent(gs, monarch)
	varina := addBattlefield(gs, 1, "Varina, Lich Queen", 4, 4, "legendary", "creature", "zombie", "wizard")
	varina.Card.TypeLine = "Legendary Creature \u2014 Zombie Wizard"
	blocker := addBattlefield(gs, 0, "Vile Entomber", 2, 2, "creature", "zombie", "warlock")
	if got := GetAfflictN(gs, varina); got != 3 {
		t.Fatalf("Varina's afflict N = %d, want 3", got)
	}
	setAttackerDefender(varina, 0)
	life := gs.Seats[0].Life
	FireAfflictTriggers(gs, map[*Permanent][]*Permanent{varina: {blocker}})
	if got := life - gs.Seats[0].Life; got != 3 {
		t.Fatalf("defending player lost %d life, want 3", got)
	}
	// Lost Monarch's own printed afflict 3 is unchanged by its grant
	// ("other Zombies").
	if got := GetAfflictN(gs, monarch); got != 3 {
		t.Fatalf("Lost Monarch's own afflict N = %d, want 3", got)
	}
}
