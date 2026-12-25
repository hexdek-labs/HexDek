package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// graveyard_return.go — "return target [X] card from your graveyard to
// your hand" (Regrowth, Raise Dead, Gravedigger, ~60 cards).
//
// The exporter renders it as a Bounce whose target filter has lost "card
// ... from your graveyard" (Regrowth: base "card"; Raise Dead: base
// "creature"), so the engine looked for a permanent on the battlefield
// and returned nothing (tape r5 g403: Regrowth with three cards in the
// graveyard). Mark that Bounce's target "from_graveyard" (and whose
// graveyard) so the resolver and the cast gate search the graveyard.

var graveyardReturnRE = regexp.MustCompile(`\breturn (?:up to one )?(?:another )?target ([a-z ,/-]*?)cards?(?: with mana value (\d+) or (less|greater))? from (your|target player's|an opponent's|a) graveyard to (?:your|its owner's|their owner's) hand\b`)

// courtMonarchBattlefieldRE: Court of Ardenvale's "If you're the monarch,
// return that permanent card to the battlefield instead."
var courtMonarchBattlefieldRE = regexp.MustCompile(`\bif you're the monarch, return that (?:permanent )?card to the battlefield instead\b`)

var bounceType = reflect.TypeOf(&gameast.Bounce{})

func postProcessGraveyardReturn(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		raw := ""
		switch a := ab.(type) {
		case *gameast.Activated:
			raw = a.Raw
		case *gameast.Triggered:
			raw = a.Raw
		case *gameast.Static:
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" {
				raw = a.Raw
			}
		}
		m := graveyardReturnRE.FindStringSubmatch(strings.ToLower(raw))
		if m == nil {
			continue
		}
		var bounces []*gameast.Bounce
		collectBounces(reflect.ValueOf(ab), &bounces, 0)
		if len(bounces) != 1 || !bounces[0].Target.Targeted {
			continue
		}
		f := &bounces[0].Target
		marked := false
		for _, e := range f.Extra {
			marked = marked || e == "from_graveyard"
		}
		if marked {
			continue
		}
		f.Extra = append(f.Extra, "from_graveyard")
		// "target permanent card with mana value 3 or less" (Court of
		// Ardenvale; tape r8 g702 bounced opponents' permanents 8 times
		// because the rider broke this match).
		if m[2] != "" && f.ManaValueOp == "" {
			n := 0
			for _, ch := range m[2] {
				n = n*10 + int(ch-'0')
			}
			f.ManaValue = &n
			f.ManaValueOp = "<="
			if m[3] == "greater" {
				f.ManaValueOp = ">="
			}
		}
		if cardHasCourtMonarchBattlefield(card) {
			f.Extra = append(f.Extra, "monarch_to_battlefield")
		}
		switch m[4] {
		case "your":
			f.YouControl = true
		case "an opponent's":
			f.OpponentControls = true
		}
	}
	for _, f := range card.Faces {
		postProcessGraveyardReturn(f)
	}
}

func collectBounces(v reflect.Value, out *[]*gameast.Bounce, depth int) {
	if depth > 24 || !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.Interface:
		if v.IsNil() {
			return
		}
		collectBounces(v.Elem(), out, depth+1)
	case reflect.Pointer:
		if v.IsNil() {
			return
		}
		if v.Type() == bounceType {
			*out = append(*out, v.Interface().(*gameast.Bounce))
			return
		}
		collectBounces(v.Elem(), out, depth+1)
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				collectBounces(v.Field(i), out, depth+1)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			collectBounces(v.Index(i), out, depth+1)
		}
	}
}

// cardHasCourtMonarchBattlefield reports the Court's monarch upgrade
// sentence ("if you're the monarch, return that permanent card to the
// battlefield instead"), exported as a separate if_intervening_tail.
func cardHasCourtMonarchBattlefield(card *gameast.CardAST) bool {
	for _, ab := range card.Abilities {
		if st, ok := ab.(*gameast.Static); ok && courtMonarchBattlefieldRE.MatchString(strings.ToLower(st.Raw)) {
			return true
		}
	}
	return false
}
