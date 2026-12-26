package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r12 g1102 #392 (Daybreak Coronet on a creature with no other Aura)
// and g1106 #176 (Moonlit Meditation with no artifact or creature): both
// Auras were cast with nothing legal to enchant. Verbatim prod rows.
const auraClauseRows = `{"name": "Daybreak Coronet", "oracle_text": "Enchant creature with another Aura attached to it\nEnchanted creature gets +3/+3 and has first strike, vigilance, and lifelink. (Damage dealt by the creature also causes its controller to gain that much life.)", "type_line": "Enchantment — Aura", "mana_cost": "{W}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Daybreak Coronet", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature with another aura attached to it", "args": [], "raw": "enchant creature with another aura attached to it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_buff_grant", "args": [3, 3, "first strike, vigilance, and lifelink", {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature gets +3/+3 and has first strike, vigilance, and lifelink"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Moonlit Meditation", "oracle_text": "Enchant artifact or creature you control\nThe first time you would create one or more tokens each turn, you may instead create that many tokens that are copies of enchanted permanent.", "type_line": "Enchantment — Aura", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Moonlit Meditation", "abilities": [{"__ast_type__": "Keyword", "name": "enchant artifact or creature you control", "args": [], "raw": "enchant artifact or creature you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "first_time_create_tokens_instead", "args": [], "layer": null}, "raw": "the first time you would create one or more tokens each turn, you may instead create that many tokens that are copies of enchanted permanent"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func auraClauseCard(t *testing.T, name string, owner int) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(auraClauseRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return &Card{Name: name, Owner: owner, Types: []string{"enchantment", "aura"}, AST: ast,
		ManaCostString: "{2}{W}", CMC: 3, Colors: []string{"W"}}
}

func auraGame(t *testing.T) *GameState {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 13, 2, "main", "precombat_main"
	return gs
}

func TestAuraClauseGate_MoonlitMeditationNeedsYourArtifactOrCreature(t *testing.T) {
	gs := auraGame(t)
	addBattlefield(gs, 1, "Opposing Bear", 2, 2, "creature")
	card := auraClauseCard(t, "Moonlit Meditation", 2)
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, card)
	AddMana(gs, gs.Seats[2], "W", 1, "test")
	AddMana(gs, gs.Seats[2], "C", 2, "test")
	if err := CastSpell(gs, 2, card, nil); err == nil {
		t.Fatal("Moonlit Meditation was cast with no artifact or creature you control")
	}
	mine := addBattlefield(gs, 2, "My Bear", 2, 2, "creature")
	if err := CastSpell(gs, 2, card, nil); err != nil {
		t.Fatalf("Moonlit Meditation refused with a creature you control: %v", err)
	}
	DrainStack(gs)
	var aura *Permanent
	for _, p := range gs.Seats[2].Battlefield {
		if p.Card == card {
			aura = p
		}
	}
	if aura == nil || aura.AttachedTo != mine {
		t.Fatal("Moonlit Meditation did not enchant the creature you control")
	}
}

func TestAuraClauseGate_DaybreakCoronetNeedsAnotherAura(t *testing.T) {
	gs := auraGame(t)
	lyse := addBattlefield(gs, 2, "Lyse Hext", 2, 2, "creature")
	card := auraClauseCard(t, "Daybreak Coronet", 2)
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, card)
	AddMana(gs, gs.Seats[2], "W", 1, "test")
	AddMana(gs, gs.Seats[2], "C", 2, "test")
	if err := CastSpell(gs, 2, card, nil); err == nil {
		t.Fatal("Daybreak Coronet was cast onto a creature with no other Aura")
	}
	other := addBattlefield(gs, 2, "Ethereal Armor", 0, 0, "enchantment", "aura")
	other.AttachedTo = lyse
	if err := CastSpell(gs, 2, card, nil); err != nil {
		t.Fatalf("Daybreak Coronet refused with another Aura on Lyse: %v", err)
	}
	DrainStack(gs)
	var aura *Permanent
	for _, p := range gs.Seats[2].Battlefield {
		if p.Card == card {
			aura = p
		}
	}
	if aura == nil || aura.AttachedTo != lyse {
		t.Fatal("Daybreak Coronet did not enchant the creature with the other Aura")
	}
}
