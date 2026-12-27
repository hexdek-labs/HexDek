package gameengine

import (
	"reflect"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// token_created_ast.go — "Whenever you create a token, ..." AST triggers.
//
// token_created reached per_card handlers only: the parsed "whenever you
// create a token" / "one or more (creature) tokens" / "create or sacrifice
// a token" triggers of cards without a handler never fired. Mirkwood Bats
// ("Whenever you create or sacrifice a token, each opponent loses 1 life")
// saw ten tokens made and sacrificed and nobody lost life (tape r20 g1902,
// r21). Rosie Cotton, Staff of the Storyteller.
//
// One token-creation event fires each matching trigger once. A trigger
// whose effect itself creates tokens is left alone: firing it from the
// event it causes would re-trigger without bound (Akim, the Soaring Wind's
// "for the first time each turn" is not modelled).

var tokenCreatedRawHeads = []struct {
	head          string
	creaturesOnly bool
}{
	{"whenever you create a token,", false},
	{"whenever you create one or more tokens,", false},
	{"whenever you create or sacrifice a token,", false},
	{"whenever you create a creature token,", true},
	{"whenever you create one or more creature tokens,", true},
}

var createTokenType = reflect.TypeOf(&gameast.CreateToken{})

// effectCreatesTokens reports whether a CreateToken node is reachable from v.
func effectCreatesTokens(v reflect.Value, depth int) bool {
	if depth > 24 || !v.IsValid() {
		return false
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return false
		}
		if v.Type() == createTokenType {
			return true
		}
		return effectCreatesTokens(v.Elem(), depth+1)
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() && effectCreatesTokens(v.Field(i), depth+1) {
				return true
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			if effectCreatesTokens(v.Index(i), depth+1) {
				return true
			}
		}
	}
	return false
}

// fireTokenCreatedASTTriggers fires the "whenever you create a token"
// triggers of the creating player's permanents for one token-creation
// event (ctx from the token_created dispatch).
func fireTokenCreatedASTTriggers(gs *GameState, ctx map[string]interface{}) {
	if gs == nil || ctx == nil {
		return
	}
	seat, ok := ctx["controller_seat"].(int)
	if !ok || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	creature := false
	if types, ok := ctx["types"].([]string); ok {
		for _, t := range types {
			if strings.EqualFold(t, "creature") {
				creature = true
			}
		}
	}
	for _, p := range append([]*Permanent(nil), gs.Seats[seat].Battlefield...) {
		if p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut || p.Controller != seat {
			continue
		}
		for _, ab := range p.Card.AST.Abilities {
			trig, ok := ab.(*gameast.Triggered)
			if !ok || trig.Effect == nil {
				continue
			}
			raw := strings.ToLower(strings.TrimSpace(trig.Raw))
			matched := false
			for _, h := range tokenCreatedRawHeads {
				if strings.HasPrefix(raw, h.head) && (!h.creaturesOnly || creature) {
					matched = true
					break
				}
			}
			if !matched || effectCreatesTokens(reflect.ValueOf(trig.Effect), 0) {
				continue
			}
			if PerCardOwnsTrigger(p.Card.DisplayName(), "token_created") {
				continue
			}
			gs.LogEvent(Event{
				Kind: "trigger_fires", Seat: p.Controller,
				Source: p.Card.DisplayName(),
				Details: map[string]interface{}{"event": "token_created", "rule": "603.2"},
			})
			PushTriggeredAbilityNode(gs, p, trig)
		}
	}
}
