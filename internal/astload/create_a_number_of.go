package astload

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// postProcessCreateANumberOf types "create a number of <token> tokens equal
// to <its | this creature's> <power | toughness>".
//
// The exporter leaves the sentence as an untyped_effect, which the residual
// resolver does not create tokens for. Riders of the Mark ("... return it
// to its owner's hand. If you do, create a number of 1/1 white Human
// Soldier creature tokens equal to its toughness") bounced and made
// nothing. The loader rebuilds a CreateToken whose count is the
// object_stat amount var_amounts.go already binds for "equal to its
// power/toughness". Only the object-stat wordings are taken: other counted
// phrases ("the number of opponents you have", "the result") stay as
// they were, because an amount the engine cannot evaluate must not turn
// into a token count.
func postProcessCreateANumberOf(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Triggered:
			a.Effect = rewriteCreateANumberOf(a.Effect)
		case *gameast.Activated:
			a.Effect = rewriteCreateANumberOf(a.Effect)
		}
	}
}

var createANumberOfRE = regexp.MustCompile(`^create a number of (tapped )?(?:(\d+)/(\d+) )?([a-z ]+?) tokens?(?: with ([a-z, ]+?))? (equal to (?:its|this creature's|~'s) (?:power|toughness))$`)

var tokenColorWords = map[string]string{"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G"}

func rewriteCreateANumberOf(eff gameast.Effect) gameast.Effect {
	switch e := eff.(type) {
	case *gameast.Sequence:
		if e != nil {
			for i, it := range e.Items {
				e.Items[i] = rewriteCreateANumberOf(it)
			}
		}
	case *gameast.Conditional:
		if e != nil {
			e.Body = rewriteCreateANumberOf(e.Body)
			e.ElseBody = rewriteCreateANumberOf(e.ElseBody)
		}
	case *gameast.ModificationEffect:
		if e == nil || e.ModKind != "untyped_effect" || len(e.Args) == 0 {
			return eff
		}
		raw, _ := e.Args[0].(string)
		if ct := createANumberOfToken(strings.ToLower(strings.TrimSpace(raw))); ct != nil {
			return ct
		}
	}
	return eff
}

func createANumberOfToken(raw string) *gameast.CreateToken {
	m := createANumberOfRE.FindStringSubmatch(raw)
	if m == nil {
		return nil
	}
	sa := varAmountScaling(m[6], false)
	if sa == nil {
		return nil
	}
	ct := &gameast.CreateToken{Count: *gameast.NumScaling(sa), Tapped: m[1] != ""}
	words := strings.Fields(m[4])
	if m[2] != "" {
		p, err1 := strconv.Atoi(m[2])
		t, err2 := strconv.Atoi(m[3])
		if err1 != nil || err2 != nil {
			return nil
		}
		ct.PT = &[2]int{p, t}
		if len(words) == 0 || words[len(words)-1] != "creature" {
			return nil
		}
		words = words[:len(words)-1]
		for _, w := range words {
			if c, ok := tokenColorWords[w]; ok {
				ct.Color = append(ct.Color, c)
			} else if w != "colorless" {
				ct.Types = append(ct.Types, w)
			}
		}
	} else {
		// A predefined noncreature token: "treasure", "food", "clue".
		if len(words) != 1 {
			return nil
		}
		switch words[0] {
		case "treasure", "food", "clue", "blood", "gold", "map":
			ct.Types = []string{words[0], "artifact", "token"}
		default:
			return nil
		}
	}
	if m[5] != "" {
		for _, k := range strings.FieldsFunc(strings.ReplaceAll(m[5], " and ", ","), func(r rune) bool { return r == ',' }) {
			if k = strings.TrimSpace(k); k != "" {
				ct.Keywords = append(ct.Keywords, k)
			}
		}
	}
	return ct
}
