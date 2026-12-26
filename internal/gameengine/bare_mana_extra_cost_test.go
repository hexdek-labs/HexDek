package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "{2}, {T}: ..." exported with Cost.Mana null and "{2}" left in
// Cost.Extra, which ActivateAbility does not charge: the ability was free
// (Elixir of Immortality, Demolition Field, Reckoner Bankbuster + 27).
// Verbatim prod row.
const elixirOfImmortalityRow = `{"name": "Elixir of Immortality", "oracle_text": "{2}, {T}: You gain 5 life. Shuffle this artifact and your graveyard into their owner's library.", "type_line": "Artifact", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Elixir of Immortality", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["{2}"]}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["<per-card:elixir_immortality_5_life_shuffle_grave>"], "layer": null}, "timing_restriction": null, "raw": "<per-card:elixir_immortality_5_life_shuffle_grave>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func elixirGame(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(elixirOfImmortalityRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Elixir of Immortality")
	if !ok {
		t.Fatal("no Elixir of Immortality row")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 7, 0, "main", "precombat_main"
	elixir := addBattlefield(gs, 0, "Elixir of Immortality", 0, 0, "artifact")
	elixir.Card.AST = ast
	return gs, elixir
}

func TestBareManaExtraCost_IsPaid(t *testing.T) {
	gs, elixir := elixirGame(t)
	AddMana(gs, gs.Seats[0], "C", 2, "test")
	if err := ActivateAbility(gs, 0, elixir, 0, nil); err != nil {
		t.Fatal(err)
	}
	if gs.Seats[0].ManaPool != 0 {
		t.Fatalf("mana pool %d after activation, want 0: the {2} was not paid", gs.Seats[0].ManaPool)
	}
}

func TestBareManaExtraCost_UnpayableRefused(t *testing.T) {
	gs, elixir := elixirGame(t)
	if err := ActivateAbility(gs, 0, elixir, 0, nil); err == nil {
		t.Fatal("activated a {2} ability with an empty mana pool")
	}
	if elixir.Tapped {
		t.Fatal("the refused activation tapped the Elixir")
	}
}
