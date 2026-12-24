package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// "When this creature enters, sacrifice it unless {G} was spent to cast
// it." (#1260: Plaxmanta, Crypt Champion, Court Hussar, Squealing Devil,
// Azorius Herald, Patagia Viper).
//
// The exporter drops the "unless" clause: the ETB is a bare Sacrifice whose
// query is "target creature", so the creature was always sacrificed (or,
// with other creatures around, some other creature was). The loader
// restores the card's meaning: sacrifice THIS creature, unless the named
// colour was spent. The condition is the engine's "colors_spent" kind
// (gameengine/mana_spent_colors.go): Args are the required colour letters.

var spentUnlessSacrificeRE = regexp.MustCompile(`sacrifice (?:it|this creature|~) unless ((?:\{[wubrgc]\})+) was spent to cast (?:it|this creature|~)\.?$`)

var spentUnlessPipRE = regexp.MustCompile(`\{([wubrgc])\}`)

func postProcessSpentUnlessSacrifice(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok || t == nil {
			continue
		}
		sac, ok := t.Effect.(*gameast.Sacrifice)
		if !ok || sac == nil {
			continue
		}
		m := spentUnlessSacrificeRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(t.Raw)))
		if m == nil {
			continue
		}
		var args []interface{}
		for _, p := range spentUnlessPipRE.FindAllStringSubmatch(m[1], -1) {
			args = append(args, strings.ToUpper(p[1]))
		}
		self := *sac
		self.Query = gameast.Filter{Base: "self", Quantifier: "one"}
		t.Effect = &gameast.Conditional{
			Condition: &gameast.Condition{Kind: "colors_spent", Args: args},
			ElseBody:  &self,
		}
	}
	for _, f := range card.Faces {
		postProcessSpentUnlessSacrifice(f)
	}
}
