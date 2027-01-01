package astload

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// optional_if_you_do.go — "you may sacrifice another creature. If you do,
// put a number of +1/+1 counters on this creature equal to the sacrificed
// creature's power." (Rhovanion Rampager and ~80 more).
//
// The exporter glues the second sentence into the sacrifice filter's base
// ("creature. if you do, put a number of +1/+1 counters ..."), so the
// filter matched nothing real and the reward never happened. This splits
// it back: the Optional_ sacrifices the named permanent ("another" kept),
// and a did_prior_action Conditional after it runs the reward text when
// the sacrifice happened.

const ifYouDoGlue = ". if you do, "

func postProcessOptionalIfYouDo(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Triggered:
			a.Effect = splitOptionalIfYouDo(a.Effect, a.Raw)
		case *gameast.Activated:
			a.Effect = splitOptionalIfYouDo(a.Effect, a.Raw)
		}
	}
}

func splitOptionalIfYouDo(e gameast.Effect, raw string) gameast.Effect {
	switch x := e.(type) {
	case *gameast.Sequence:
		if x == nil {
			return e
		}
		var items []gameast.Effect
		for _, it := range x.Items {
			s := splitOptionalIfYouDo(it, raw)
			if seq, ok := s.(*gameast.Sequence); ok && seq != it {
				items = append(items, seq.Items...)
			} else {
				items = append(items, s)
			}
		}
		x.Items = items
		return x
	case *gameast.Optional_:
		if x == nil {
			return e
		}
		sac, ok := x.Body.(*gameast.Sacrifice)
		if !ok || sac == nil {
			return e
		}
		head, reward, ok := strings.Cut(sac.Query.Base, ifYouDoGlue)
		if !ok || strings.TrimSpace(head) == "" || strings.TrimSpace(reward) == "" {
			return e
		}
		q := sac.Query
		q.Base = strings.TrimSpace(head)
		if strings.Contains(strings.ToLower(raw), "sacrifice another") {
			q.Extra = append(append([]string(nil), q.Extra...), "another")
		}
		body := *sac
		body.Query = q
		return &gameast.Sequence{Items: []gameast.Effect{
			&gameast.Optional_{Body: &body},
			&gameast.Conditional{
				Condition: &gameast.Condition{Kind: "did_prior_action"},
				Body:      &gameast.ModificationEffect{ModKind: "parsed_effect_residual", Args: []interface{}{strings.TrimSpace(reward)}},
			},
		}}
	}
	return e
}
