package gameengine

import (
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// instead_rider.go — ability-word "instead" riders (one shared part for
// every ability word).
//
//	Tragic Slip     Target creature gets -1/-1 until end of turn.
//	                Morbid — That creature gets -13/-13 until end of turn
//	                instead if a creature died this turn.
//	Grizzly Fate    Create two 2/2 green Bear creature tokens.
//	                Threshold — Create four ... instead if there are seven
//	                or more cards in your graveyard.
//
// The exporter writes the rider as Static{condition: <word>, ability_word
// [<word>, "instead", <Effect>]} (scripts/extensions/ability_words.py).
// When the spell resolves and the word's condition holds for its
// controller (abilityWordConditionHolds — the shared condition registry),
// the replacement effect resolves in place of the spell body it follows:
// the typed spell effect printed just before it. A replacement that names
// the original object by a pronoun ("that creature") takes the original
// effect's target, so it acts on the target announced when the spell was
// cast; if the original is not targeted there is nothing safe to bind and
// the spell resolves unchanged.

// insteadRider is one parsed rider on a spell.
type insteadRider struct {
	word string
	main gameast.Effect // the typed spell body it replaces
	repl gameast.Effect
	// castMode, when set, is the condition instead of an ability word:
	// "If this spell was kicked, create five of those tokens instead"
	// (Rite of Replication; cast_mode_r137.go).
	castMode string
	// tailArgs, when set, is an if_intervening_tail condition read by the
	// shared tail evaluator ("If you control four or more creatures, that
	// creature gets +4/+4 until end of turn instead" — For the Family).
	tailArgs []interface{}
	// text is the rider's printed clause when it is a text node (the
	// census counts it as read).
	text string
}

// spellInsteadRiders lists card's instead riders paired with the body each
// replaces.
func spellInsteadRiders(card *Card) []insteadRider {
	if card == nil || card.AST == nil {
		return nil
	}
	var out []insteadRider
	var lastBody gameast.Effect
	for _, ab := range card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil {
			continue
		}
		m := st.Modification
		switch m.ModKind {
		case "typed_spell_effect", "spell_effect":
			if len(m.Args) > 0 {
				if e, ok := m.Args[0].(gameast.Effect); ok {
					lastBody = e
				}
			}
		case "if_intervening_tail":
			// "If this spell was kicked / cast from a graveyard, create
			// <N> of those tokens instead": the token body with count N.
			if len(m.Args) < 2 || lastBody == nil {
				continue
			}
			mode, isMode := castModeConditionArg(m.Args[0])
			text, _ := m.Args[1].(string)
			main, repl := insteadTokenCountVariant(lastBody, text)
			if repl == nil {
				main, repl = insteadNumericVariant(lastBody, text)
			}
			if repl == nil {
				continue
			}
			r := insteadRider{main: main, repl: repl, text: text}
			if isMode {
				r.castMode = mode
			} else if _, _, isCount := controlsCountTailCondition(m.Args[0]); isCount {
				r.tailArgs = m.Args
			} else {
				continue
			}
			out = append(out, r)
		case "ability_word":
			if len(m.Args) < 3 || lastBody == nil {
				continue
			}
			sub, _ := m.Args[1].(string)
			word, _ := m.Args[0].(string)
			if word == "" {
				continue
			}
			word = strings.ToLower(strings.TrimSpace(word))
			if sub == "condition_only" {
				// The current export keeps the rider as raw text. A rider
				// that restates the body with other numbers ("~ deals 5
				// damage instead", "that creature gets -13/-13 until end
				// of turn instead") is the body with those numbers.
				text, _ := m.Args[2].(string)
				if main, repl := insteadNumericVariant(lastBody, text); repl != nil {
					out = append(out, insteadRider{word: word, main: main, repl: repl, text: text})
				}
				continue
			}
			repl, ok := m.Args[2].(gameast.Effect)
			if sub != "instead" || !ok || repl == nil {
				continue
			}
			out = append(out, insteadRider{word: word, main: lastBody, repl: repl})
		}
	}
	return out
}

// InsteadRiderTexts lists the text riders of an instant or sorcery the
// engine reads as instead riders (the corpus census asks it).
func InsteadRiderTexts(ast *gameast.CardAST) []string {
	if ast == nil {
		return nil
	}
	var out []string
	for _, r := range spellInsteadRiders(&Card{Name: ast.Name, Types: []string{"instant"}, AST: ast}) {
		if r.text != "" {
			out = append(out, r.text)
		}
	}
	return out
}

// applyInsteadRiders returns the spell effect to resolve: eff with each
// rider whose condition holds swapped in for the body it replaces.
func applyInsteadRiders(gs *GameState, item *StackItem, eff gameast.Effect) gameast.Effect {
	if gs == nil || eff == nil || item == nil {
		return eff
	}
	card, seat := item.Card, item.Controller
	for _, r := range spellInsteadRiders(card) {
		if r.castMode != "" {
			if ok, known := castModeSatisfied(item, r.castMode); !ok || !known {
				continue
			}
		} else if r.tailArgs != nil {
			src := &Permanent{Card: card, Controller: seat, Owner: card.Owner, Flags: map[string]int{}}
			if allow, decided := interveningTailAllows(gs, src, r.tailArgs); !allow || !decided {
				continue
			}
		} else if !abilityWordConditionHolds(gs, seat, r.word) {
			continue
		}
		repl := bindInsteadTarget(r.main, r.repl)
		if repl == nil {
			continue
		}
		if swapped, ok := replaceEffectNode(eff, r.main, repl); ok {
			gs.LogEvent(Event{
				Kind:   "instead_rider",
				Seat:   seat,
				Source: card.DisplayName(),
				Details: map[string]interface{}{
					"ability_word": r.word,
					"cast_mode":    r.castMode,
					"rule":         "614.1a",
				},
			})
			eff = swapped
		}
	}
	return eff
}

// abilityWordConditionHolds evaluates an ability word's condition for
// seat through the shared registry (activationConditionLabels).
func abilityWordConditionHolds(gs *GameState, seat int, word string) bool {
	if fn, ok := activationConditionLabels[strings.ToLower(strings.TrimSpace(word))]; ok && fn != nil {
		return fn(gs, seat)
	}
	return false
}

// pronounTargetBases are the filter bases the grammar gives a pronoun that
// names the original effect's object ("that creature", "that player").
var pronounTargetBases = map[string]bool{
	"that": true, "self": true, "it": true, "that_creature": true,
	"that_player": true, "that_permanent": true, "those": true,
}

// bindInsteadTarget gives the replacement the original effect's target
// when the replacement names it by a pronoun. nil when that is unsafe
// (the original effect has no targeted filter to inherit).
func bindInsteadTarget(main, repl gameast.Effect) gameast.Effect {
	rt, rok := effectTargetFilter(repl)
	if !rok {
		return repl
	}
	mt, mok := effectTargetFilter(main)
	if mok && reflect.DeepEqual(mt, rt) {
		return repl
	}
	pronoun := pronounTargetBases[strings.ToLower(rt.Base)]
	for _, x := range rt.Extra {
		if strings.EqualFold(x, "that") {
			pronoun = true
		}
	}
	if !pronoun || rt.Targeted {
		return repl
	}
	if !mok || !mt.Targeted {
		return nil
	}
	return withEffectTarget(repl, mt)
}

// effectTargetFilter reads an effect's Target filter, if it has one.
func effectTargetFilter(e gameast.Effect) (gameast.Filter, bool) {
	v := reflect.ValueOf(e)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return gameast.Filter{}, false
	}
	f := v.Elem().FieldByName("Target")
	if !f.IsValid() || f.Type() != reflect.TypeOf(gameast.Filter{}) {
		return gameast.Filter{}, false
	}
	return f.Interface().(gameast.Filter), true
}

// withEffectTarget returns a copy of e with its Target filter set to t.
func withEffectTarget(e gameast.Effect, t gameast.Filter) gameast.Effect {
	v := reflect.ValueOf(e)
	cp := reflect.New(v.Elem().Type())
	cp.Elem().Set(v.Elem())
	cp.Elem().FieldByName("Target").Set(reflect.ValueOf(t))
	out, ok := cp.Interface().(gameast.Effect)
	if !ok {
		return nil
	}
	return out
}

// replaceEffectNode returns tree with the node old replaced by repl (by
// identity), descending into sequences. ok=false when old is not in tree.
func replaceEffectNode(tree, old, repl gameast.Effect) (gameast.Effect, bool) {
	if tree == old {
		return repl, true
	}
	seq, ok := tree.(*gameast.Sequence)
	if !ok {
		return tree, false
	}
	for i, it := range seq.Items {
		if sub, ok := replaceEffectNode(it, old, repl); ok {
			items := append([]gameast.Effect(nil), seq.Items...)
			items[i] = sub
			return &gameast.Sequence{Items: items}, true
		}
	}
	return tree, false
}

// Raw-text instead riders that restate the spell body with new numbers.
var (
	reInsteadDamage  = regexp.MustCompile(`^~ deals (\d+) damage(?: to (?:that|target|any) [a-z ]+)?$`)
	reInsteadBuff    = regexp.MustCompile(`^(?:that creature|target creature|creatures you control) gets? ([+-]\d+)/([+-]\d+) until end of turn$`)
	reInsteadTokens  = regexp.MustCompile(`^create (\w+) (?:of those tokens|[a-z0-9/ ]+ tokens?)$`)
	reInsteadLife    = regexp.MustCompile(`^(?:you|that player) gains? (\d+) life$`)
	reInsteadDraw    = regexp.MustCompile(`^draw (\w+) cards?$`)
	reInsteadCounter = regexp.MustCompile(`^put (\w+) (\+1/\+1) counters? on that creature$`)
	// "search your library for a creature or land card, reveal it, put it
	// into your hand, then shuffle" (Traverse the Ulvenwald, Infernal
	// Tutor, Demonic Counsel): the body's tutor with another query.
	reInsteadTutor = regexp.MustCompile(`^search your library for (?:an? |any )((?:[a-z ]+? )?)cards?(?:, reveal it)?, put (?:it|that card) into your hand, then shuffle$`)
)

// insteadTutorBases are the card kinds a tutor rider may name, as the
// tutor filter spells them.
var insteadTutorBases = map[string]string{
	"": "card", "creature": "creature", "land": "land", "creature or land": "creature or land",
	"artifact": "artifact", "enchantment": "enchantment", "instant or sorcery": "instant or sorcery",
	"basic land": "basic land", "artifact or enchantment": "artifact or enchantment",
}

// insteadRiderClause strips the condition and the word "instead" from a raw
// rider: "if <cond>, X instead" / "if <cond>, instead X" / "X instead if
// <cond>" all give X. The condition is the ability word's own.
func insteadRiderClause(text string) string {
	s := strings.TrimSpace(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(text)), "."))
	if strings.HasPrefix(s, "if ") {
		i := strings.Index(s, ", ")
		if i < 0 {
			return ""
		}
		s = s[i+2:]
	} else if i := strings.Index(s, " instead if "); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSpace(strings.TrimPrefix(s, "instead "))
	s = strings.TrimSpace(strings.TrimSuffix(s, " instead"))
	// "If this spell was kicked, it deals 4 damage instead" (Burst
	// Lightning): on a spell's rider "it" is the spell.
	if rest, ok := strings.CutPrefix(s, "it deals "); ok {
		s = "~ deals " + rest
	}
	return s
}

func insteadCount(w string) (int, bool) {
	if n, err := strconv.Atoi(w); err == nil {
		return n, true
	}
	return wordToInt(w)
}

// insteadNumericVariant builds the replacement for a raw-text rider that is
// the spell body with different numbers. main is the node replaced (the
// body itself, or its one node of the matching kind inside a sequence);
// repl is nil when the rider is anything else.
func insteadNumericVariant(body gameast.Effect, text string) (main, repl gameast.Effect) {
	clause := insteadRiderClause(text)
	if body == nil || clause == "" {
		return nil, nil
	}
	pick := func(match func(gameast.Effect) bool) gameast.Effect {
		if match(body) {
			return body
		}
		seq, ok := body.(*gameast.Sequence)
		if !ok {
			return nil
		}
		var found gameast.Effect
		for _, it := range seq.Items {
			if match(it) {
				if found != nil {
					return nil // ambiguous
				}
				found = it
			}
		}
		return found
	}
	num := func(n int) gameast.NumberOrRef { return gameast.NumberOrRef{IsInt: true, Int: n} }
	if m := reInsteadDamage.FindStringSubmatch(clause); m != nil {
		if e, ok := pick(func(e gameast.Effect) bool { _, ok := e.(*gameast.Damage); return ok }).(*gameast.Damage); ok {
			n, _ := strconv.Atoi(m[1])
			cp := *e
			cp.Amount = num(n)
			return e, &cp
		}
	}
	if m := reInsteadBuff.FindStringSubmatch(clause); m != nil {
		if e, ok := pick(func(e gameast.Effect) bool { _, ok := e.(*gameast.Buff); return ok }).(*gameast.Buff); ok {
			p, _ := strconv.Atoi(m[1])
			t, _ := strconv.Atoi(m[2])
			cp := *e
			cp.Power, cp.Toughness = p, t
			cp.X, cp.PowerX, cp.ToughnessX = nil, 0, 0
			return e, &cp
		}
	}
	if m := reInsteadTokens.FindStringSubmatch(clause); m != nil {
		if e, ok := pick(func(e gameast.Effect) bool { _, ok := e.(*gameast.CreateToken); return ok }).(*gameast.CreateToken); ok {
			if n, ok := insteadCount(m[1]); ok {
				cp := *e
				cp.Count = num(n)
				return e, &cp
			}
		}
	}
	if m := reInsteadLife.FindStringSubmatch(clause); m != nil {
		if e, ok := pick(func(e gameast.Effect) bool { _, ok := e.(*gameast.GainLife); return ok }).(*gameast.GainLife); ok {
			n, _ := strconv.Atoi(m[1])
			cp := *e
			cp.Amount = num(n)
			return e, &cp
		}
	}
	if m := reInsteadDraw.FindStringSubmatch(clause); m != nil {
		if e, ok := pick(func(e gameast.Effect) bool { _, ok := e.(*gameast.Draw); return ok }).(*gameast.Draw); ok {
			if n, ok := insteadCount(m[1]); ok {
				cp := *e
				cp.Count = num(n)
				return e, &cp
			}
		}
	}
	if m := reInsteadCounter.FindStringSubmatch(clause); m != nil {
		if e, ok := pick(func(e gameast.Effect) bool {
			c, ok := e.(*gameast.CounterMod)
			return ok && c.CounterKind == m[2]
		}).(*gameast.CounterMod); ok {
			if n, ok := insteadCount(m[1]); ok {
				cp := *e
				cp.Count = num(n)
				return e, &cp
			}
		}
	}
	if m := reInsteadTutor.FindStringSubmatch(clause); m != nil {
		kind := strings.TrimSpace(m[1])
		if kind == "card" {
			kind = ""
		}
		if base, known := insteadTutorBases[kind]; known {
			if e, ok := pick(func(e gameast.Effect) bool {
				t, ok := e.(*gameast.Tutor)
				return ok && t.Destination == "hand"
			}).(*gameast.Tutor); ok {
				cp := *e
				cp.Query = gameast.Filter{Base: base, Quantifier: "one"}
				return e, &cp
			}
		}
	}
	return nil, nil
}

var reInsteadTokenCount = regexp.MustCompile(`^create ([a-z]+|\d+) of those tokens instead\.?$`)

// insteadTokenCountVariant reads "create <N> of those tokens instead" as
// the token-making body (the body itself, or its one CreateToken) with
// count N.
func insteadTokenCountVariant(body gameast.Effect, text string) (main, repl gameast.Effect) {
	m := reInsteadTokenCount.FindStringSubmatch(strings.ToLower(strings.TrimSpace(text)))
	if m == nil || body == nil {
		return nil, nil
	}
	n, ok := wordToInt(m[1])
	if !ok {
		if v, err := strconv.Atoi(m[1]); err == nil {
			n, ok = v, true
		}
	}
	if !ok || n <= 0 {
		return nil, nil
	}
	var ct *gameast.CreateToken
	switch b := body.(type) {
	case *gameast.CreateToken:
		ct = b
	case *gameast.Sequence:
		for _, it := range b.Items {
			if c, isCT := it.(*gameast.CreateToken); isCT {
				if ct != nil {
					return nil, nil // ambiguous
				}
				ct = c
			}
		}
	}
	if ct == nil {
		return nil, nil
	}
	cp := *ct
	cp.Count = gameast.NumberOrRef{IsInt: true, Int: n}
	return ct, &cp
}

var reInsteadSelfTokenCopy = regexp.MustCompile(`^create a token that's a copy of (?:this creature|this permanent|~) instead\.?$`)

// applyTriggerInsteadRider swaps a triggered ability's effect for the
// "If <condition>, <effect> instead" sentence that follows it when the
// condition holds as it resolves (CR 614.1a):
//
//	Scute Swarm  "Landfall — Whenever a land you control enters, create a
//	              1/1 green Insect creature token. If you control six or
//	              more lands, create a token that's a copy of this creature
//	              instead."
//
// The condition is read by the shared if-tail evaluator; an undecidable
// one leaves the ability as printed.
func applyTriggerInsteadRider(gs *GameState, src *Permanent, trig *gameast.Triggered, eff gameast.Effect) gameast.Effect {
	if gs == nil || src == nil || src.Card == nil || src.Card.AST == nil || trig == nil || eff == nil {
		return eff
	}
	idx := abilityIndex(src.Card.AST, trig)
	if idx < 0 || idx+1 >= len(src.Card.AST.Abilities) {
		return eff
	}
	st, ok := src.Card.AST.Abilities[idx+1].(*gameast.Static)
	if !ok || st.Modification == nil || st.Modification.ModKind != "if_intervening_tail" || st.Condition != nil ||
		len(st.Modification.Args) < 2 {
		return eff
	}
	text, _ := st.Modification.Args[1].(string)
	text = strings.ToLower(strings.TrimSpace(text))
	if !strings.HasSuffix(strings.TrimSuffix(text, "."), " instead") {
		return eff
	}
	var main, repl gameast.Effect
	switch {
	case reInsteadSelfTokenCopy.MatchString(text):
		main = eff
		repl = &gameast.CopyPermanent{Target: gameast.Filter{Base: "self"}, AsToken: true}
	default:
		if m, r := insteadTokenCountVariant(eff, text); r != nil {
			main, repl = m, r
		} else if m, r := insteadNumericVariant(eff, text); r != nil {
			main, repl = m, r
		}
	}
	if repl == nil {
		return eff
	}
	allow, decided := interveningTailAllows(gs, src, st.Modification.Args)
	if !decided || !allow {
		return eff
	}
	swapped, ok := replaceEffectNode(eff, main, repl)
	if !ok {
		return eff
	}
	gs.LogEvent(Event{
		Kind:   "instead_rider",
		Seat:   src.Controller,
		Source: src.Card.DisplayName(),
		Details: map[string]interface{}{
			"trigger": true,
			"rule":    "614.1a",
		},
	})
	return swapped
}
