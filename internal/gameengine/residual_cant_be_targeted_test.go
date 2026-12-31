package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Target creature can't be the target of spells or abilities your
// opponents control this turn." (Vines of Vastwood, row from a candidate
// export with its per-card placeholder removed; Doom Blade live). 4 seats.
const vinesRows = `
{"name": "Vines of Vastwood", "oracle_text": "Kicker {G} (You may pay an additional {G} as you cast this spell.)\nTarget creature can't be the target of spells or abilities your opponents control this turn. If this spell was kicked, that creature gets +4/+4 until end of turn.", "type_line": "Instant", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Vines of Vastwood", "abilities": [{"__ast_type__": "Keyword", "name": "kicker", "args": ["{g}"], "raw": "kicker {g}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["target creature can't be the target of spells or abilities your opponents control this turn"], "layer": null}], "layer": null}, "raw": "target creature can't be the target of spells or abilities your opponents control this turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_mode_check", "args": ["kicked"], "layer": null}, "that creature gets +4/+4 until end of turn"], "layer": null}, "raw": "if this spell was kicked, that creature gets +4/+4 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Doom Blade", "oracle_text": "Destroy target nonblack creature.", "type_line": "Instant", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Doom Blade", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": ["B"], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target nonblack creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestCantBeTargetedEOT_VinesFizzlesDoomBlade(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(vinesRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(179)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	bears := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature")
	bladeAST, _ := c.Get("Doom Blade")
	vinesAST, _ := c.Get("Vines of Vastwood")
	blade := &Card{Name: "Doom Blade", Owner: 0, Types: []string{"instant"}, AST: bladeAST}
	vines := &Card{Name: "Vines of Vastwood", Owner: 1, Types: []string{"instant"}, AST: vinesAST}
	tgt := []Target{{Kind: TargetKindPermanent, Permanent: bears, Seat: 1}}
	PushStackItem(gs, &StackItem{Controller: 0, Card: blade, Kind: "spell", Targets: tgt, Effect: CollectSpellEffectOf(blade)})
	PushStackItem(gs, &StackItem{Controller: 1, Card: vines, Kind: "spell", Targets: tgt, Effect: CollectSpellEffectOf(vines)})
	ResolveStackTop(gs) // Vines
	if !gs.HasKeywordOf(bears, "hexproof") {
		t.Fatal("the Bears can't be targeted by seat 0 this turn")
	}
	ResolveStackTop(gs) // Doom Blade: its only target is illegal now
	if !permanentOnBattlefield(gs, bears) {
		t.Fatal("Doom Blade does nothing")
	}
	gs.Phase, gs.Step = "ending", "cleanup"
	ScanExpiredDurations(gs, gs.Phase, gs.Step)
	ExpireKeywordGrantsEOT(gs)
	gs.InvalidateCharacteristicsCache()
	if gs.HasKeywordOf(bears, "hexproof") {
		t.Fatal("it lasts this turn only")
	}
}
