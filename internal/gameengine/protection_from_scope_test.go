package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Target creature gains protection from the color of your choice until
// end of turn": the spell had no body. Rows from a candidate export of
// main; 4 seats; the opponents' creatures are red.
const protectionScopeRows = `
{"name": "Stave Off", "oracle_text": "Target creature gains protection from the color of your choice until end of turn.", "type_line": "Instant", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Stave Off", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "protection_from_scope", "args": ["target creature", "the color of your choice"], "layer": null}, "raw": "target creature gains protection from the color of your choice until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Apostle's Blessing", "oracle_text": "({W/P} can be paid with either {W} or 2 life.)\nTarget artifact or creature you control gains protection from artifacts or from the color of your choice until end of turn.", "type_line": "Instant", "mana_cost": "{1}{W/P}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Apostle's Blessing", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "protection_from_scope", "args": ["target artifact or creature you control", "artifacts or from the color of your choice"], "layer": null}, "raw": "target artifact or creature you control gains protection from artifacts or from the color of your choice until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func protectionScopeCast(t *testing.T, name string) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(protectionScopeRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(1101)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for s := 1; s < 4; s++ {
		dragon := addBattlefield(gs, s, "Shivan Dragon", 5, 5, "creature")
		dragon.Card.Colors = []string{"R"}
		dragon.Card.ManaCostString = "{4}{R}{R}"
	}
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	card := &Card{Name: name, Owner: 0, Types: []string{"instant"}, AST: ast}
	PushStackItem(gs, &StackItem{Controller: 0, Card: card, Kind: "spell", Effect: CollectSpellEffectOf(card),
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: bear, Seat: 0}}})
	ResolveStackTop(gs)
	return gs, bear
}

func hasGrantedProtection(p *Permanent) string {
	for _, a := range p.GrantedAbilities {
		if strings.HasPrefix(a, "protection from ") {
			return a
		}
	}
	return ""
}

func TestProtectionScope_StaveOff(t *testing.T) {
	gs, bear := protectionScopeCast(t, "Stave Off")
	if hasGrantedProtection(bear) == "" {
		t.Fatal("the Bears gain protection from a color")
	}
	colors, _, _ := protectionProfileGS(gs, bear)
	if len(colors) != 1 {
		t.Fatalf("protection from one color, got %v", colors)
	}
}

// Sibling: Apostle's Blessing, "protection from artifacts or from the color
// of your choice".
func TestProtectionScope_ApostlesBlessing(t *testing.T) {
	_, bear := protectionScopeCast(t, "Apostle's Blessing")
	if hasGrantedProtection(bear) == "" {
		t.Fatal("the Bears gain protection")
	}
}
