package astload

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// placeholder_sentences.go — one rebuild part for placeholder spells.
//
// The exporter wrote ~330 instants and sorceries as a lone
// "<per-card:…>" / "<long-tail:…>" placeholder with no handler behind
// it, so the spell resolved and did nothing (lane 28/30 corpus probes,
// #1847). Many of them are built only from sentences the engine already
// runs when the exporter parses them on other cards. This pass reads the
// spell's oracle text one sentence at a time and rebuilds the spell from
// the same nodes the exporter writes for those sentences elsewhere. It
// rebuilds a spell only when EVERY sentence is understood; a spell with
// one sentence it doesn't know is left exactly as exported, so a half
// spell is never produced.
//
// Sentence groups (each rule is one row in placeholderSentenceRules):
//   - temporary reanimation: "Return <target creature card | the top
//     creature card> of/from your graveyard to the battlefield. That
//     creature gains haste. Exile/Sacrifice it at the beginning of the
//     next end step." (Goryo's Vengeance, Shallow Grave, Corpse Dance,
//     Footsteps of the Goryo)
//   - threaten-style steal: "Gain control of target creature [until end
//     of turn]. Untap that creature. It gains haste until end of turn.
//     [Sacrifice it at the beginning of the next end step.]" (Slave of
//     Bolas, Unexpected Request, Harness by Force — one target; its strive
//     cost for more targets is not charged). Unexpected Request's optional
//     "you may attach an Equipment" is declined.
//
// Lines that are not sentences of the spell's effect:
//   - "Buyback {N}" becomes the buyback keyword the engine already reads;
// Whole-line groups: Tempting offer (placeholderTemptingOffer) and
// friend-or-foe (placeholderFriendOrFoe).
//   - "Splice onto Arcane {…}" is dropped (the engine has no splice; the
//     card loses only an option it never had).

// placeholderMarkerText is the delayed-trigger marker the exporter writes
// after "sacrifice it" / "exile it" (delayed_rider.go binds the two).
const placeholderNextEndStep = "at the beginning of the next end step"

type placeholderSentenceRule struct {
	re    *regexp.Regexp
	build func(m []string) []gameast.Effect
}

var placeholderSentenceRules = []placeholderSentenceRule{
	// "Return target [legendary] creature card from your graveyard to the
	// battlefield." / "Return the top creature card of your graveyard to
	// the battlefield."
	{
		re: regexp.MustCompile(`^return (target (legendary )?creature card from|the top creature card of) your graveyard to the battlefield$`),
		build: func(m []string) []gameast.Effect {
			q := gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true}
			if m[2] != "" {
				q.Extra = append(q.Extra, "legendary")
			}
			if strings.HasPrefix(m[1], "the top") {
				q.Targeted = false
				q.Extra = append(q.Extra, "top_of_graveyard")
			}
			return []gameast.Effect{&gameast.Reanimate{
				Query: q, FromZone: "your_graveyard", Destination: "battlefield", Controller: "you",
			}}
		},
	},
	// "Gain control of target creature [until end of turn]." (Slave of
	// Bolas, Unexpected Request). "Gain control of any number of target
	// creatures until end of turn" (Harness by Force) takes one target: the
	// strive cost for more is not charged, so more would be free.
	{
		re: regexp.MustCompile(`^gain control of (?:target creature|any number of target creatures)( until end of turn)?$`),
		build: func(m []string) []gameast.Effect {
			dur := "permanent"
			if m[1] != "" {
				dur = "until_end_of_turn"
			}
			return []gameast.Effect{&gameast.GainControl{
				Target:   gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true},
				Duration: dur,
			}}
		},
	},
	// "Gain control of all creatures [with power N or greater/less] until
	// end of turn." (Mob Rule's modes). The until-end-of-turn steal
	// already untaps each creature and lets it attack this turn
	// (resolveGainControl), so the "Untap those creatures. They gain haste
	// until end of turn." that follows is folded into it (placeholderLine).
	{
		re: regexp.MustCompile(`^gain control of all creatures(?: with (power|toughness) (\d+) or (greater|less))? until end of turn$`),
		build: func(m []string) []gameast.Effect {
			f := gameast.Filter{Base: "creature", Quantifier: "all"}
			if m[1] != "" {
				n, _ := strconv.Atoi(m[2])
				op := "<="
				if m[3] == "greater" {
					op = ">="
				}
				f.Extra = []string{StatExtra(m[1], op, n)}
			}
			return []gameast.Effect{&gameast.GainControl{Target: f, Duration: "until_end_of_turn"}}
		},
	},
	// "Untap that creature." / "Untap those creatures."
	{
		re: regexp.MustCompile(`^untap (?:that creature|those creatures|it)$`),
		build: func(m []string) []gameast.Effect {
			return []gameast.Effect{&gameast.UntapEffect{Target: gameast.Filter{Base: "that_creature", Quantifier: "one"}}}
		},
	},
	// Optional riders the spell may decline ("you may"), and a strive
	// reminder that costs nothing with one target: no effect.
	{
		re:    regexp.MustCompile(`^(?:you may attach an equipment you control to that creature|if you do, unattach it at the beginning of the next end step|strive — this spell costs \{[0-9a-z]+\}(?:\{[0-9a-z]+\})* more to cast for each target beyond the first)$`),
		build: func(m []string) []gameast.Effect { return []gameast.Effect{placeholderSkip{}} },
	},
	// "That creature gains haste [until end of turn]." — folded into the
	// Reanimate before it (see placeholderFoldHaste), else granted to the
	// creature the spell acted on.
	{
		re:    regexp.MustCompile(`^(?:that creature|it|those creatures|they|that token|the token|those tokens) gains? haste(?: until end of turn)?$`),
		build: func(m []string) []gameast.Effect { return []gameast.Effect{placeholderHaste{}} },
	},
	// "Create a token that's a copy of [another] target nonlegendary
	// creature you control[, except it has haste]." / "Create five tokens
	// that are copies of …" (Kiki-Jiki, Orthion, Cogwork Assembler).
	// "…, except it's an artifact in addition to its other types" (Molten
	// Duplication) adds the type to the copy (CR 707.9b).
	{
		re: regexp.MustCompile(`^create (a token that's a copy|two tokens that are copies|three tokens that are copies|four tokens that are copies|five tokens that are copies) of (another )?target (.+?)(, except it has haste|, except it's an artifact in addition to its other types)?$`),
		build: func(m []string) []gameast.Effect {
			f, ok := libraryTuckFilter(m[3])
			if !ok {
				return nil
			}
			if m[2] != "" {
				f.Extra = append(f.Extra, "another")
			}
			n := map[string]int{"a token that's a copy": 1, "two tokens that are copies": 2, "three tokens that are copies": 3,
				"four tokens that are copies": 4, "five tokens that are copies": 5}[m[1]]
			ct := &gameast.CreateToken{Count: *gameast.NumInt(n), IsCopyOf: &f}
			switch m[4] {
			case ", except it has haste":
				ct.Keywords = []string{"haste"}
			case ", except it's an artifact in addition to its other types":
				ct.Types = []string{"artifact"}
			}
			return []gameast.Effect{ct}
		},
	},
	// "Activate only as a sorcery." — the activated ability's timing.
	{
		re:    regexp.MustCompile(`^activate only as a sorcery$`),
		build: func(m []string) []gameast.Effect { return []gameast.Effect{placeholderSorcery{}} },
	},
	// "Exile it / Sacrifice that creature at the beginning of the next end
	// step." — the action plus the delayed_trigger marker.
	{
		re: regexp.MustCompile(`^(exile|sacrifice) (?:it|that creature|them|that token|those tokens) ` + placeholderNextEndStep + `$`),
		build: func(m []string) []gameast.Effect {
			that := gameast.Filter{Base: "that_thing", Quantifier: "one"}
			var act gameast.Effect = &gameast.Exile{Target: that}
			if m[1] == "sacrifice" {
				act = &gameast.Sacrifice{Query: that, Actor: "controller"}
			}
			return []gameast.Effect{act, placeholderMarker{}}
		},
	},
	// "Return each creature card with mana value X or less from your
	// graveyard to the battlefield." (Rally the Ancestors) — every match;
	// the X bound is read at resolution (mana_value<=x).
	{
		re: regexp.MustCompile(`^return each creature card with mana value x or less from your graveyard to the battlefield$`),
		build: func(m []string) []gameast.Effect {
			return []gameast.Effect{&gameast.Reanimate{
				Query:    gameast.Filter{Base: "creature", Quantifier: "all", Extra: []string{ManaValueAtMostX}},
				FromZone: "your_graveyard", Destination: "battlefield", Controller: "you",
			}}
		},
	},
	// "Return X target creature cards from your graveyard to the
	// battlefield." (Wake the Dead) — up to X, chosen at resolution.
	{
		re: regexp.MustCompile(`^return x target creature cards from your graveyard to the battlefield$`),
		build: func(m []string) []gameast.Effect {
			return []gameast.Effect{&gameast.Reanimate{
				Query:    gameast.Filter{Base: "creature", Quantifier: "n", Count: gameast.NumStr("x")},
				FromZone: "your_graveyard", Destination: "battlefield", Controller: "you",
			}}
		},
	},
	// "Exile / Sacrifice those creatures at the beginning of your next
	// upkeep / the next end step." — every creature the spell returned.
	{
		re: regexp.MustCompile(`^(exile|sacrifice) those creatures (at the beginning of (?:your next upkeep|the next end step))$`),
		build: func(m []string) []gameast.Effect {
			those := gameast.Filter{Base: "that_thing", Quantifier: "all"}
			var act gameast.Effect = &gameast.Exile{Target: those}
			if m[1] == "sacrifice" {
				act = &gameast.Sacrifice{Query: those, Actor: "controller"}
			}
			return []gameast.Effect{act, placeholderMarker{at: m[2]}}
		},
	},
	// "Exile <this spell>." — the spell exiles itself as it resolves.
	{
		re: regexp.MustCompile(`^exile ~$`),
		build: func(m []string) []gameast.Effect {
			return []gameast.Effect{&gameast.Exile{Target: gameast.Filter{Base: "self", Quantifier: "one"}}}
		},
	},
	// "Cast this spell only during combat on an opponent's turn." (Wake
	// the Dead) — read by CastTimingRestrictionOK.
	{
		re: regexp.MustCompile(`^cast this spell only during combat on an opponent's turn$`),
		build: func(m []string) []gameast.Effect {
			return []gameast.Effect{placeholderCastTiming{text: m[0]}}
		},
	},
}

// ManaValueAtMostX is the Extra marker for "with mana value X or less":
// the engine bounds the filter by the spell's X at resolution.
const ManaValueAtMostX = "mana_value<=x"

// placeholderHaste / placeholderMarker are build-time stand-ins: the haste
// rider is folded into the effect before it, the marker becomes the
// delayed_trigger Static the exporter writes.
type placeholderHaste struct{ gameast.UnknownEffect }
type placeholderMarker struct {
	gameast.UnknownEffect
	// at is the marker text; "" means the next end step.
	at string
}

// placeholderCastTiming is "Cast this spell only during …": the
// cast_timing_restriction Static the exporter writes elsewhere.
type placeholderCastTiming struct {
	gameast.UnknownEffect
	text string
}
type placeholderSkip struct{ gameast.UnknownEffect }
type placeholderSorcery struct{ gameast.UnknownEffect }

var placeholderBuybackRE = regexp.MustCompile(`^buyback (\{[0-9a-z]+\})$`)
var placeholderReminderRE = regexp.MustCompile(`\s*\([^)]*\)`)

func postProcessPlaceholderSentences(card *gameast.CardAST, name, oracle, typeLine string) {
	if card == nil || len(card.Abilities) == 0 {
		return
	}
	tl := strings.ToLower(typeLine)
	if !strings.Contains(tl, "instant") && !strings.Contains(tl, "sorcery") {
		postProcessPlaceholderActivated(card, name, oracle)
		return
	}
	for _, ab := range card.Abilities {
		if !isPlaceholderAbility(ab) {
			return
		}
	}
	text := strings.ToLower(strings.ReplaceAll(oracle, "’", "'"))
	if n := strings.ToLower(strings.TrimSpace(name)); n != "" {
		text = strings.ReplaceAll(text, n, "~")
	}
	if ab := placeholderModal(text); ab != nil {
		card.Abilities = []gameast.Ability{ab}
		return
	}
	var out []gameast.Ability
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(placeholderReminderRE.ReplaceAllString(line, ""))
		switch {
		case line == "":
			continue
		case strings.HasPrefix(line, "splice onto arcane "):
			continue
		}
		if m := placeholderBuybackRE.FindStringSubmatch(line); m != nil {
			out = append(out, &gameast.Keyword{Name: "buyback", Args: []interface{}{m[1]}, Raw: line})
			continue
		}
		if ab := placeholderTemptingOffer(line); ab != nil {
			out = append(out, ab)
			continue
		}
		if ab := placeholderFriendOrFoe(line); ab != nil {
			out = append(out, ab)
			continue
		}
		abs, ok := placeholderLine(line)
		if !ok {
			return
		}
		out = append(out, abs...)
	}
	if len(out) == 0 {
		return
	}
	card.Abilities = out
}

// "Tempting offer — <base>. Each opponent may <the same>. For each opponent
// who does, <the base again for you>." (Tempt with Discovery, Bunnies,
// Vengeance, Immortality, Reflections). The base becomes a
// "tempting_offer" effect that the engine resolves through
// ResolveTemptingOffer (keywords_tempting_offer.go): once for the caster,
// once for each accepting opponent and once more for the caster per
// accepting opponent.
var placeholderTemptingOfferRE = regexp.MustCompile(`^tempting offer — (.+?)\. (?:then )?each opponent may [^.]+\. for each opponent who (?:does|searches a library this way), [^.]+(?:\. then each player who searched a library this way shuffles)?\.?$`)

var placeholderTemptBases = []struct {
	re    *regexp.Regexp
	build func(m []string) gameast.Effect
}{
	{regexp.MustCompile(`^search your library for a land card and put it onto the battlefield$`), func(m []string) gameast.Effect {
		return &gameast.Tutor{Query: gameast.Filter{Base: "land_card", Quantifier: "one"}, Destination: "battlefield",
			Count: *gameast.NumInt(1), ShuffleAfter: true}
	}},
	{regexp.MustCompile(`^draw a card and create a 1/1 white rabbit creature token$`), func(m []string) gameast.Effect {
		pt := [2]int{1, 1}
		return &gameast.Sequence{Items: []gameast.Effect{
			&gameast.Draw{Count: *gameast.NumInt(1), Target: gameast.Filter{Base: "self", Quantifier: "one"}},
			&gameast.CreateToken{Count: *gameast.NumInt(1), PT: &pt, Types: []string{"rabbit"}, Color: []string{"W"}},
		}}
	}},
	{regexp.MustCompile(`^create x 1/1 red elemental creature tokens with haste$`), func(m []string) gameast.Effect {
		pt := [2]int{1, 1}
		return &gameast.CreateToken{Count: *gameast.NumStr("x"), PT: &pt, Types: []string{"elemental"}, Color: []string{"R"}, Keywords: []string{"haste"}}
	}},
	{regexp.MustCompile(`^return a creature card from your graveyard to the battlefield$`), func(m []string) gameast.Effect {
		return &gameast.Reanimate{Query: gameast.Filter{Base: "creature", Quantifier: "one"}, FromZone: "your_graveyard",
			Destination: "battlefield", Controller: "you"}
	}},
}

func placeholderTemptingOffer(line string) gameast.Ability {
	m := placeholderTemptingOfferRE.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	for _, b := range placeholderTemptBases {
		if bm := b.re.FindStringSubmatch(m[1]); bm != nil {
			return &gameast.Static{
				Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{
					&gameast.ModificationEffect{ModKind: "tempting_offer", Args: []interface{}{b.build(bm)}},
				}},
				Raw: line,
			}
		}
	}
	return nil
}

// placeholderLine rebuilds one oracle line; ok=false when any of its
// sentences is not understood.
func placeholderLine(line string) ([]gameast.Ability, bool) {
	var out []gameast.Ability
	massSteal := false
	for _, s := range strings.Split(strings.TrimSuffix(line, "."), ". ") {
		s = strings.TrimSpace(s)
		effs, ok := placeholderSentence(s)
		if !ok {
			return nil, false
		}
		for _, e := range effs {
			if gc, ok := e.(*gameast.GainControl); ok && gc.Target.Quantifier == "all" && gc.Duration == "until_end_of_turn" {
				massSteal = true
			}
			if massSteal {
				// Untapping the stolen creatures and their haste come
				// with the until-end-of-turn steal itself.
				if _, ok := e.(placeholderHaste); ok {
					continue
				}
				if u, ok := e.(*gameast.UntapEffect); ok && u.Target.Base == "that_creature" {
					continue
				}
			}
			switch e.(type) {
			case placeholderSkip:
			case placeholderSorcery:
				out = append(out, placeholderSorceryStatic)
			case placeholderHaste:
				if !placeholderFoldHaste(out) {
					out = append(out, &gameast.Static{
						Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{&gameast.GrantAbility{
							AbilityName: "haste",
							Target:      gameast.Filter{Base: "that_creature", Quantifier: "one"},
							Duration:    "until_end_of_turn",
						}}},
						Raw: s,
					})
				}
			case placeholderMarker:
				at := e.(placeholderMarker).at
				if at == "" {
					at = placeholderNextEndStep
				}
				out = append(out, &gameast.Static{
					Modification: &gameast.Modification{ModKind: "delayed_trigger", Args: []interface{}{at}},
					Raw:          at,
				})
			case placeholderCastTiming:
				out = append(out, &gameast.Static{
					Modification: &gameast.Modification{ModKind: "cast_timing_restriction", Args: []interface{}{e.(placeholderCastTiming).text}},
					Raw:          s,
				})
			default:
				out = append(out, &gameast.Static{
					Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{e}},
					Raw:          s,
				})
			}
		}
	}
	return out, true
}

func placeholderSentence(s string) ([]gameast.Effect, bool) {
	for _, r := range placeholderSentenceRules {
		if m := r.re.FindStringSubmatch(s); m != nil {
			if effs := r.build(m); len(effs) > 0 {
				return effs, true
			}
		}
	}
	return nil, false
}

// placeholderFoldHaste gives the creature the previous sentence returned
// haste (Reanimate's "haste" modification, granted until end of turn —
// the creature leaves at the end step anyway).
func placeholderFoldHaste(out []gameast.Ability) bool {
	if len(out) == 0 {
		return false
	}
	st, ok := out[len(out)-1].(*gameast.Static)
	if !ok || st.Modification == nil || len(st.Modification.Args) == 0 {
		return false
	}
	if r, ok := st.Modification.Args[0].(*gameast.Reanimate); ok {
		r.WithModifications = append(r.WithModifications, "haste")
		return true
	}
	if ct, ok := st.Modification.Args[0].(*gameast.CreateToken); ok && ct.IsCopyOf != nil {
		for _, k := range ct.Keywords {
			if k == "haste" {
				return true
			}
		}
		ct.Keywords = append(ct.Keywords, "haste")
		return true
	}
	return false
}

// placeholderSorceryStatic marks "Activate only as a sorcery." inside a
// rebuilt line; postProcessPlaceholderActivated turns it into the
// ability's timing restriction.
var placeholderSorceryStatic = &gameast.Static{Modification: &gameast.Modification{ModKind: "placeholder_sorcery_timing"}}

var placeholderActivatedRE = regexp.MustCompile(`^((?:\{[0-9wubrgcx]\})*)(?:, )?(\{t\})?: (.+)$`)
var placeholderManaSymRE = regexp.MustCompile(`\{([0-9wubrgcx])\}`)

// postProcessPlaceholderActivated rebuilds a permanent whose activated
// ability the exporter wrote as a placeholder ("{T}: Create a token
// that's a copy of target nonlegendary creature you control, except it
// has haste. Sacrifice it at the beginning of the next end step." —
// Kiki-Jiki). Each oracle line must be either a keyword line the card
// already carries as Keyword nodes, or "<mana and/or {T}>: <sentences>"
// with every sentence understood; otherwise the card stays as exported.
// The first sentence is the ability's effect and the rest follow it as
// the continuation statics the exporter writes for parsed abilities.
func postProcessPlaceholderActivated(card *gameast.CardAST, name, oracle string) {
	var kept []gameast.Ability
	keywords := map[string]bool{}
	placeholders := 0
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Keyword:
			keywords[strings.ToLower(strings.TrimSpace(a.Name))] = true
			kept = append(kept, ab)
		default:
			if !isPlaceholderAbility(ab) {
				return
			}
			placeholders++
		}
	}
	if placeholders == 0 || len(card.Faces) > 0 {
		return
	}
	text := strings.ToLower(strings.ReplaceAll(oracle, "’", "'"))
	if n := strings.ToLower(strings.TrimSpace(name)); n != "" {
		text = strings.ReplaceAll(text, n, "~")
	}
	var built []gameast.Ability
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(placeholderReminderRE.ReplaceAllString(line, ""))
		if line == "" {
			continue
		}
		if placeholderKeywordLine(line, keywords) {
			continue
		}
		// "<this> has all activated abilities of ..." (borrow_activated.go).
		if b := borrowStatic(line); b != nil {
			built = append(built, b)
			continue
		}
		m := placeholderActivatedRE.FindStringSubmatch(line)
		if m == nil || (m[1] == "" && m[2] == "") {
			return
		}
		abs, ok := placeholderLine(m[3])
		if !ok || len(abs) == 0 {
			return
		}
		first, ok := abs[0].(*gameast.Static)
		if !ok || first.Modification == nil || first.Modification.ModKind != "typed_spell_effect" {
			return
		}
		eff, ok := first.Modification.Args[0].(gameast.Effect)
		if !ok {
			return
		}
		act := &gameast.Activated{Effect: eff, Raw: line}
		if m[1] != "" {
			mc := &gameast.ManaCost{}
			for _, sym := range placeholderManaSymRE.FindAllStringSubmatch(m[1], -1) {
				ms := gameast.ManaSymbol{Raw: "{" + sym[1] + "}"}
				switch c := sym[1]; {
				case c == "x":
					ms.IsX = true
				case c >= "0" && c <= "9":
					ms.Generic = int(c[0] - '0')
				default:
					ms.Color = []string{strings.ToUpper(c)}
				}
				mc.Symbols = append(mc.Symbols, ms)
			}
			act.Cost.Mana = mc
		}
		act.Cost.Tap = m[2] != ""
		built = append(built, act)
		for _, ab := range abs[1:] {
			if ab == placeholderSorceryStatic {
				act.TimingRestriction = "sorcery"
				continue
			}
			built = append(built, ab)
		}
	}
	if len(built) == 0 {
		return
	}
	card.Abilities = append(kept, built...)
}

// placeholderKeywordLine: "Haste" / "Flying, haste" — every keyword is
// already a Keyword node on the card.
func placeholderKeywordLine(line string, have map[string]bool) bool {
	for _, k := range strings.Split(line, ",") {
		if !have[strings.TrimSpace(k)] {
			return false
		}
	}
	return true
}

// "For each player, choose friend or foe. Each friend <F>. Each foe <G>."
// (Pir's Whim, Virtus's Maneuver). The caster chooses itself as a friend
// and every opponent as a foe — a legal choice for each player and the
// one that wins the exchange — so the line becomes "<F> for you; each
// opponent <G>".
var placeholderFriendOrFoeRE = regexp.MustCompile(`^for each player, choose friend or foe\. each friend ([^.]+)\. each foe ([^.]+)\.?$`)

var placeholderFriendEffects = map[string]func() gameast.Effect{
	"searches their library for a land card, puts it onto the battlefield tapped, then shuffles": func() gameast.Effect {
		return &gameast.Tutor{Query: gameast.Filter{Base: "land_card", Quantifier: "one"}, Destination: "battlefield_tapped",
			Count: *gameast.NumInt(1), ShuffleAfter: true}
	},
	"returns a creature card from their graveyard to their hand": func() gameast.Effect {
		return &gameast.Recurse{Query: gameast.Filter{Base: "creature", Quantifier: "one"}, FromZone: "your_graveyard", Destination: "hand"}
	},
	// Regna's Sanction.
	"puts a +1/+1 counter on each creature they control": func() gameast.Effect {
		return &gameast.CounterMod{Op: "put", Count: *gameast.NumInt(1), CounterKind: "+1/+1",
			Target: gameast.Filter{Base: "creature", Quantifier: "each", YouControl: true}}
	},
	// Zndrsplt's Judgment.
	"creates a token that's a copy of a creature they control": func() gameast.Effect {
		return &gameast.CreateToken{Count: *gameast.NumInt(1), IsCopyOf: &gameast.Filter{Base: "creature", Quantifier: "one", YouControl: true}}
	},
}

var placeholderFoeEffects = map[string]func() gameast.Effect{
	"sacrifices an artifact or enchantment of their choice": func() gameast.Effect {
		return &gameast.Sacrifice{Query: gameast.Filter{Base: "artifact or enchantment", Quantifier: "one"}, Actor: "each_opponent"}
	},
	"sacrifices a creature of their choice": func() gameast.Effect {
		return &gameast.Sacrifice{Query: gameast.Filter{Base: "creature", Quantifier: "one"}, Actor: "each_opponent"}
	},
	// Regna's Sanction / Zndrsplt's Judgment: each opponent chooses
	// among its own creatures (engine each_opponent_choices.go).
	"chooses one untapped creature they control, then taps the rest": func() gameast.Effect {
		return &gameast.ModificationEffect{ModKind: "each_opponent_taps_all_but_one"}
	},
	"returns a creature they control to its owner's hand": func() gameast.Effect {
		return &gameast.ModificationEffect{ModKind: "each_opponent_returns_own_creature"}
	},
}

func placeholderFriendOrFoe(line string) gameast.Ability {
	m := placeholderFriendOrFoeRE.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	friend, ok1 := placeholderFriendEffects[m[1]]
	foe, ok2 := placeholderFoeEffects[m[2]]
	if !ok1 || !ok2 {
		return nil
	}
	return &gameast.Static{
		Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{
			&gameast.Sequence{Items: []gameast.Effect{friend(), foe()}},
		}},
		Raw: line,
	}
}

// placeholderModal rebuilds a "Choose one —" spell whose every mode is
// built from understood sentences (Mob Rule): one Choice, one option per
// bullet, each option the mode's effects in order. Any line it doesn't
// understand leaves the spell as exported.
func placeholderModal(text string) gameast.Ability {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(placeholderReminderRE.ReplaceAllString(line, ""))
		if line != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) < 3 || lines[0] != "choose one —" {
		return nil
	}
	ch := &gameast.Choice{Pick: *gameast.NumInt(1)}
	raw := lines[0]
	for _, line := range lines[1:] {
		mode, ok := strings.CutPrefix(line, "• ")
		if !ok {
			return nil
		}
		abs, ok := placeholderLine(mode)
		if !ok || len(abs) == 0 {
			return nil
		}
		var items []gameast.Effect
		for _, ab := range abs {
			st, ok := ab.(*gameast.Static)
			if !ok || st.Modification == nil || st.Modification.ModKind != "typed_spell_effect" || len(st.Modification.Args) != 1 {
				return nil // delayed riders and timing markers are not modal parts
			}
			e, ok := st.Modification.Args[0].(gameast.Effect)
			if !ok {
				return nil
			}
			items = append(items, e)
		}
		if len(items) == 1 {
			ch.Options = append(ch.Options, items[0])
		} else {
			ch.Options = append(ch.Options, &gameast.Sequence{Items: items})
		}
		raw += " • " + mode + " ;"
	}
	return &gameast.Static{
		Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{ch}},
		Raw:          strings.TrimSuffix(raw, " ;"),
	}
}
