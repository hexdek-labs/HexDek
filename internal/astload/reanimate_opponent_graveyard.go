package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// reanimate_opponent_graveyard.go — "Put target creature card from an
// opponent's graveyard onto the battlefield under your control." (Gruesome
// Encore, Ashen Powder, Macabre Mockery, Puppeteer Clique, Crime).
//
// The exporter leaves the sentence as parsed_effect_residual text that no
// resolver reads, so the spell or trigger did nothing; Gruesome Encore's
// end-step "exile it" then had no referent (delayed_rider_no_referent).
// This rebuilds it as a Reanimate with FromZone "opponent_graveyard",
// which resolveReanimate reads from the opponents' graveyards and puts
// under the controller's control.

var reanimateOpponentGraveyardRE = regexp.MustCompile(`^put target (creature|creature or enchantment|artifact or creature) card from an opponent's graveyard onto the battlefield under your control$`)

func postProcessReanimateOpponentGraveyard(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Triggered:
			if r := reanimateOpponentGraveyardNode(a.Effect); r != nil {
				a.Effect = r
			}
		case *gameast.Activated:
			if r := reanimateOpponentGraveyardNode(a.Effect); r != nil {
				a.Effect = r
			}
		case *gameast.Static:
			if a.Modification == nil || a.Modification.ModKind != "typed_spell_effect" || len(a.Modification.Args) != 1 {
				continue
			}
			if r := reanimateOpponentGraveyardNode(a.Modification.Args[0]); r != nil {
				a.Modification.Args[0] = r
			}
		}
	}
	for _, f := range card.Faces {
		postProcessReanimateOpponentGraveyard(f)
	}
}

func reanimateOpponentGraveyardNode(node interface{}) *gameast.Reanimate {
	var kind string
	var args []interface{}
	switch m := node.(type) {
	case *gameast.Modification:
		if m == nil {
			return nil
		}
		kind, args = m.ModKind, m.Args
	case *gameast.ModificationEffect:
		if m == nil {
			return nil
		}
		kind, args = m.ModKind, m.Args
	default:
		return nil
	}
	if kind != "parsed_effect_residual" || len(args) == 0 {
		return nil
	}
	txt, _ := args[0].(string)
	m := reanimateOpponentGraveyardRE.FindStringSubmatch(strings.TrimSpace(strings.ToLower(txt)))
	if m == nil {
		return nil
	}
	return &gameast.Reanimate{
		Query:       gameast.Filter{Base: m[1], Quantifier: "one", Targeted: true},
		FromZone:    "opponent_graveyard",
		Destination: "battlefield",
		Controller:  "you",
	}
}
