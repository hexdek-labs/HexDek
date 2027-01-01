package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// modal_header.go — "choose one / up to one / up to X —" on a triggered or
// activated ability (modal_header_typed).
//
// The parser emits the header as Modification{modal_header_typed, [N] |
// ["up_to", N] | ["up_to", "x"]} and each mode as a following
// "• …" Static typed_spell_effect, with any second sentence of a mode as a
// further non-bullet Static (Ertai's "Its controller draws a card"). The
// header had no resolve case (parser_gap; Aetheric Amplifier 17,194 ·
// Moxite Refinery 10,869 · SOLDIER Military Program 7,986 · Dreamshackle
// Geist 4,529 · Biblioplex Tomekeeper 3,409 · Skinshifter 1,720 …) and the
// mode statics never resolve on a permanent, so every such ability did
// nothing.
//
// The resolver finds its own header in the source's AST, collects the
// modes, and asks the controller which to run (ModeSetChooser) among the
// modes whose leading effect has something to act on (an opposing spell
// to counter, a legal target); "up to N" may choose none. The chosen
// modes run in printed order.

type abilityMode struct {
	effects []gameast.Effect
}

func isModalHeaderEffect(e gameast.Effect) bool {
	me, ok := e.(*gameast.ModificationEffect)
	return ok && me != nil && strings.HasPrefix(me.ModKind, "modal_header")
}

func staticBodyEffect(st *gameast.Static) gameast.Effect {
	if st == nil || st.Modification == nil {
		return nil
	}
	m := st.Modification
	if m.ModKind == "typed_spell_effect" && len(m.Args) > 0 {
		switch a := m.Args[0].(type) {
		case gameast.Effect:
			return a
		case *gameast.Modification:
			if a != nil && a.ModKind != "" {
				return &gameast.ModificationEffect{ModKind: a.ModKind, Args: a.Args}
			}
		}
		return nil
	}
	if m.ModKind == "" {
		return nil
	}
	return &gameast.ModificationEffect{ModKind: m.ModKind, Args: m.Args}
}

// collectAbilityModes returns the bulleted modes following abilities[idx].
func collectAbilityModes(ast *gameast.CardAST, idx int) []abilityMode {
	var modes []abilityMode
	for j := idx + 1; j < len(ast.Abilities); j++ {
		st, ok := ast.Abilities[j].(*gameast.Static)
		if !ok {
			break
		}
		raw := strings.TrimSpace(st.Raw)
		if strings.HasPrefix(raw, "•") {
			m := abilityMode{}
			if eff := staticBodyEffect(st); eff != nil {
				m.effects = append(m.effects, eff)
			}
			modes = append(modes, m)
			continue
		}
		if len(modes) == 0 {
			continue // preamble ("if you control a commander, choose both")
		}
		if eff := staticBodyEffect(st); eff != nil {
			last := &modes[len(modes)-1]
			last.effects = append(last.effects, eff)
		}
	}
	return modes
}

// modeApplicable is the greedy "does this mode have something to act on"
// check, on the mode's leading effect.
func modeApplicable(gs *GameState, src *Permanent, m abilityMode) bool {
	if len(m.effects) == 0 {
		return false
	}
	seat := controllerSeat(src)
	switch e := m.effects[0].(type) {
	case *gameast.CounterSpell:
		return topCounterableSpell(gs, seat) != nil
	case *gameast.Destroy:
		return len(PickTargetHarmful(gs, src, e.Target)) > 0
	case *gameast.Exile:
		return len(PickTargetHarmful(gs, src, e.Target)) > 0
	case *gameast.Bounce:
		return len(PickTarget(gs, src, e.Target)) > 0
	case *gameast.TapEffect:
		return len(PickTargetHarmful(gs, src, e.Target)) > 0
	case *gameast.ModificationEffect:
		if e.ModKind == "parsed_effect_residual" {
			txt := strings.ToLower(modArgString(e.Args, 0))
			if strings.Contains(txt, "target") && strings.Contains(txt, "creature") {
				for i, s := range gs.Seats {
					if s == nil {
						continue
					}
					for _, p := range s.Battlefield {
						if p != nil && gs.IsCreatureOf(p) && (i != seat || !strings.Contains(txt, "opponent")) {
							return true
						}
					}
				}
				return false
			}
		}
	}
	return true
}

func resolveModalHeader(gs *GameState, src *Permanent, e *gameast.ModificationEffect) bool {
	if gs == nil || src == nil || src.Card == nil || src.Card.AST == nil {
		return false
	}
	ast := src.Card.AST
	idx := -1
	for i, ab := range ast.Abilities {
		switch a := ab.(type) {
		case *gameast.Triggered:
			if a.Effect == gameast.Effect(e) {
				idx = i
			}
		case *gameast.Activated:
			if a.Effect == gameast.Effect(e) {
				idx = i
			}
		}
		if idx >= 0 {
			break
		}
	}
	if idx < 0 {
		return false
	}
	modes := collectAbilityModes(ast, idx)
	if len(modes) == 0 {
		return false
	}
	pick := 1
	upTo := false
	if len(e.Args) > 0 {
		if s, ok := e.Args[0].(string); ok && strings.EqualFold(s, "up_to") {
			upTo = true
		}
		if n, ok := asIntLayer(e.Args[len(e.Args)-1]); ok && n > 0 {
			pick = n
		} else if s, ok := e.Args[len(e.Args)-1].(string); ok && strings.EqualFold(s, "x") {
			pick = gs.Flags["x"]
		}
	}
	// The controller chooses the modes (CR 700.2b) through the mode-set
	// decision (mode_set_choice.go): exactly pick of the modes with
	// something to act on, or any number up to pick for "choose up to".
	req := ModeSetRequest{Card: src.Card, Modes: make([]gameast.Effect, len(modes)), Min: pick, Max: pick}
	if upTo {
		req.Min = 0
	}
	for i, m := range modes {
		switch len(m.effects) {
		case 0:
		case 1:
			req.Modes[i] = m.effects[0]
		default:
			req.Modes[i] = &gameast.Sequence{Items: m.effects}
		}
		if modeApplicable(gs, src, m) {
			req.Legal = append(req.Legal, i)
		}
	}
	chosen := chooseModeSet(gs, controllerSeat(src), req)
	executed := 0
	for _, i := range chosen {
		if gs.CheckEnd() {
			break
		}
		for _, eff := range modes[i].effects {
			resolveModeOption(gs, src, eff)
		}
		executed++
	}
	gs.LogEvent(Event{
		Kind:   "modal_ability",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Details: map[string]interface{}{
			"modes":    len(modes),
			"pick":     pick,
			"up_to":    upTo,
			"chosen":   chosen,
			"executed": executed,
		},
	})
	return true
}
