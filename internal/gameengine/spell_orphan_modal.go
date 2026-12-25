package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// spell_orphan_modal.go — modal instants and sorceries the exporter wrote
// as a bare "choose one / choose three" header followed by "• ..." mode
// statics (modal_header_orphan): the Will cycle (Akroma's, Jeska's,
// Kamahl's, Will of the Abzan, ...), the Confluences, Go Nuts!, Molten
// Collapse, Inscriptions, See Double, Widow's Bite, ...
//
// The spell body was taken to be the first typed_spell_effect, so every
// one of these spells always resolved its FIRST mode and never let its
// controller choose (CR 700.2a: the modes are chosen as the spell is
// cast), and a Will never got both modes with a commander out.
//
// The body is now a Choice over the modes, chosen through the Hat
// (resolveChoice): "choose one" picks one, "choose three" picks three,
// "you may choose the same mode more than once" lets a mode repeat (CR
// 700.2d), and "if you control a commander ..., you may choose both
// instead" picks both when the caster controls a commander (checked as
// the spell resolves, not as it is cast). Other "choose both instead"
// conditions (kicked, teamwork, descended) are not evaluated and pick one.

var orphanModalPick = map[string]int{
	"choose one":   1,
	"choose two":   2,
	"choose three": 3,
	"choose four":  4,
}

// orphanModalSpellBody returns the spell body for an orphan-header modal
// spell, or nil when the card isn't one this recognises.
func orphanModalSpellBody(ast *gameast.CardAST) gameast.Effect {
	if ast == nil {
		return nil
	}
	hdr := -1
	pick := 0
	for i, ab := range ast.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil {
			continue
		}
		if st.Modification.ModKind == "modal_header_orphan" {
			n, known := orphanModalPick[strings.ToLower(strings.TrimSpace(modArgStringAbility(st.Modification.Args, 0)))]
			if !known {
				return nil
			}
			hdr, pick = i, n
			break
		}
		// A spell body printed before the header ("Destroy target
		// creature, then choose one —") is a different shape.
		if st.Modification.ModKind == "typed_spell_effect" || st.Modification.ModKind == "spell_effect" {
			return nil
		}
	}
	if hdr < 0 {
		return nil
	}
	modes := collectAbilityModes(ast, hdr)
	if len(modes) < 2 {
		return nil
	}
	repeatable, bothWithCommander := false, false
	for j := hdr + 1; j < len(ast.Abilities); j++ {
		st, ok := ast.Abilities[j].(*gameast.Static)
		if !ok {
			break
		}
		raw := strings.ToLower(st.Raw)
		if strings.HasPrefix(strings.TrimSpace(raw), "•") {
			break
		}
		if st.Modification != nil && st.Modification.ModKind == "modes_repeatable" {
			repeatable = true
		}
		if strings.Contains(raw, "control a commander") && strings.Contains(raw, "choose both") {
			bothWithCommander = true
		}
	}
	var options []gameast.Effect
	for _, m := range modes {
		switch len(m.effects) {
		case 0:
			options = append(options, &gameast.Sequence{})
		case 1:
			options = append(options, m.effects[0])
		default:
			options = append(options, &gameast.Sequence{Items: m.effects})
		}
	}
	choice := func(n int) gameast.Effect {
		opts := options
		if repeatable {
			// resolveChoice never picks the same option twice; offering
			// each mode n times lets one be chosen up to n times.
			opts = nil
			for _, o := range options {
				for k := 0; k < n; k++ {
					opts = append(opts, o)
				}
			}
		}
		return &gameast.Choice{Options: opts, Pick: *gameast.NumInt(n)}
	}
	if bothWithCommander && pick == 1 {
		return &gameast.Conditional{
			Condition: &gameast.Condition{Kind: "you_control_commander"},
			Body:      choice(len(options)),
			ElseBody:  choice(1),
		}
	}
	return choice(pick)
}

func modArgStringAbility(args []interface{}, i int) string {
	if i < 0 || i >= len(args) {
		return ""
	}
	s, _ := args[i].(string)
	return s
}
