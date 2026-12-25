package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r8 g704: Kheru Goldkeeper's Renew ("{2}{B}{G}{U}, Exile this card
// from your graveyard: ...") was activated while Kheru was on the
// battlefield, exiling the permanent. Row from the prod ast_dataset.jsonl.
const kheruGoldkeeperRow = `{"name": "Kheru Goldkeeper", "oracle_text": "Flying\nWhenever one or more cards leave your graveyard during your turn, create a Treasure token. (It's an artifact with \"{T}, Sacrifice this token: Add one mana of any color.\")\nRenew — {2}{B}{G}{U}, Exile this card from your graveyard: Put two +1/+1 counters and a flying counter on target creature. Activate only as a sorcery.", "type_line": "Creature — Dragon", "mana_cost": "{1}{B}{G}{U}", "cmc": 4.0, "colors": ["B", "G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Kheru Goldkeeper", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "one_or_more_typed_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["your graveyard during your turn, create a treasure token"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more cards leave your graveyard during your turn, create a treasure token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": true, "return_self_to_hand": false, "remove_counters": null, "extra": ["renew - {2}{b}{g}{u}"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["put two +1/+1 counters and a flying counter on target creature"], "layer": null}, "timing_restriction": "sorcery", "raw": "renew - {2}{b}{g}{u}, exile this card from your graveyard: put two +1/+1 counters and a flying counter on target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestKheruGoldkeeper_RenewNotFromTheBattlefield(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(kheruGoldkeeperRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Kheru Goldkeeper")
	if !ok {
		t.Fatal("no Kheru Goldkeeper row")
	}
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 3, 0, "main", "precombat_main"
	k := addBattlefield(gs, 0, "Kheru Goldkeeper", 3, 3, "creature")
	k.Card.AST = ast
	renew := -1
	for i := range ast.Abilities {
		if graveyardOnlyActivated(k, i) {
			renew = i
		}
	}
	if renew < 0 {
		t.Fatal("Renew not recognised as a graveyard-only ability")
	}
	if ActivationLimitAllows(gs, k, renew) {
		t.Fatal("Renew is activatable from the battlefield")
	}
}
