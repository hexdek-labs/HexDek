package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

func ltbHookPerm(raws ...string) *Permanent {
	ast := &gameast.CardAST{Name: "Probe"}
	for _, r := range raws {
		ast.Abilities = append(ast.Abilities, &gameast.Static{Raw: r, Modification: &gameast.Modification{ModKind: "parsed_tail"}})
	}
	return &Permanent{Card: &Card{Name: "Probe", AST: ast}}
}

func TestPerCardLTBIsStateHook_Classification(t *testing.T) {
	for raw, want := range map[string]bool{
		"when this creature enters, exile target creature an opponent controls until this creature leaves the battlefield":   true,
		"if a red or artifact source you control would deal damage to an opponent, it deals that much damage plus 1 instead": true,
		"when this creature leaves the battlefield, return the exiled card to the battlefield under its owner's control":     false,
		"whenever another creature you control leaves the battlefield, draw a card":                                          false,
		"when this creature dies, create a 1/1 token":                                                                        false,
		"whenever a nontoken creature is put into a graveyard from the battlefield, you gain 1 life":                         false,
	} {
		if got := PerCardLTBIsStateHook(ltbHookPerm(raw)); got != want {
			t.Errorf("%q: state hook=%v, want %v", raw, got, want)
		}
	}
	if PerCardLTBIsStateHook(&Permanent{Card: &Card{Name: "No AST"}}) {
		t.Error("a card without an AST must keep the trigger")
	}
}
