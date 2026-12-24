package astload

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// token_tapped_1321_test.go — #1321. "Create a tapped Mutavault token"
// exported CreateToken{tapped:false}.

func tokenRow(name, raw, types string) string {
	return `{"name":"` + name + `","ast":{"__ast_type__":"CardAST","name":"` + name + `","abilities":[` +
		`{"__ast_type__":"Triggered","trigger":{"__ast_type__":"Trigger","event":"etb","actor":null,"target_filter":null,"phase":null,"controller":null,"condition":null},` +
		`"effect":{"__ast_type__":"CreateToken","kind":"create_token","count":1,"pt":null,"types":[` + types + `],"color":[],"keywords":[],"is_copy_of":null,"legendary":false,"tapped":false},` +
		`"intervening_if":null,"timing_restriction":null,"raw":"` + raw + `"}],"parse_errors":[],"fully_parsed":true,"faces":[]}}`
}

func TestTokenTapped_RecoveredFromText(t *testing.T) {
	c := r140Load(t,
		tokenRow("Explorer Probe", "when this creature enters, create a tapped mutavault token", `"mutavault"`),
		tokenRow("Plain Probe", "when this creature enters, create a treasure token", `"treasure"`),
	)
	get := func(name string) *gameast.CreateToken {
		card, ok := c.Get(name)
		if !ok {
			t.Fatalf("%s not loaded", name)
		}
		return card.Abilities[0].(*gameast.Triggered).Effect.(*gameast.CreateToken)
	}
	if !get("Explorer Probe").Tapped {
		t.Fatal("'create a tapped mutavault token' loaded untapped")
	}
	if get("Plain Probe").Tapped {
		t.Fatal("an untapped token was made tapped")
	}
}
