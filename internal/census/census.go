// Package census measures how much of the card corpus the compiler
// (scripts/export_ast_dataset.py + the internal/astload load-time
// fix-ups) has turned into typed parts, and what is left.
//
// It reads the corpus through astload — the same loader the engine
// uses, so every postProcess* fix-up is applied — and classifies every
// ability of every card:
//
//   - placeholder: the exporter replaced the ability (often the whole
//     card) with a `custom` static or a "<per-card:…>" / "<long-tail:…>"
//     marker. It works only if a per_card handler implements it.
//   - residual / untyped: a fallback node (parsed_effect_residual,
//     parsed_tail, untyped_effect, conditional_effect, UnknownEffect, …)
//     holding clause text the parser could not type. At an effect
//     position (trigger, activation, spell body) the engine's runtime
//     text matcher may still claim it; the census asks that matcher
//     (gameengine.ProbeResidualText) and counts a claimed clause as
//     handled. A fallback static on a permanent has no text matcher and
//     always counts as unresolved.
//
// Per card it reports the worst status and whether a per_card handler is
// registered; per cluster (ability kind + trigger event or cost shape +
// effect kinds) it reports card count and unresolved count; and it mines
// the most common normalized phrasings of the unresolved clauses so one
// compiler rule can be written per phrase family.
//
// The census is an offline tool (cmd/hexdek-census). Nothing in this
// package runs during a game.
package census

import (
	"reflect"
	"sort"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Card statuses, worst first.
const (
	StatusPlaceholder = "placeholder"  // has a custom / marker placeholder ability
	StatusUnresolved  = "unresolved"   // has a fallback clause nothing claims
	StatusTextMatched = "text_matched" // fallback clauses, all claimed by the runtime text matcher
	StatusClean       = "clean"        // every ability typed
)

// Fallback reasons for one clause.
const (
	ReasonPlaceholder = "placeholder"
	ReasonResidual    = "residual"
	ReasonUntyped     = "untyped"
	// ReasonUnread: a typed node the engine has no reader for (an effect
	// kind that falls to the unhandled default, or an instant/sorcery with
	// no spell body).
	ReasonUnread = "unread"
)

// Row is the per-card metadata the census needs that the CardAST does not
// carry (astload keeps OracleText only for placeholder cards).
type Row struct {
	Name       string
	OracleText string
	TypeLine   string
}

// Input bundles everything Analyze needs. Handlers is the set of
// per_card-normalized names with a registered handler; Normalize is the
// per_card name normalizer; Probe is the runtime text matcher (nil =
// treat every fallback clause as unresolved).
type Input struct {
	Cards     []*gameast.CardAST
	Rows      map[string]Row // keyed by CardAST.Name
	Handlers  map[string]bool
	Normalize func(string) string
	Probe     func(string) bool
	// StaticProbe reports whether a permanent's fallback static with this
	// text is registered as a continuous effect (nil = never).
	StaticProbe func(string) bool
	// TailContinues reports whether the engine reads an if_intervening_tail
	// Static as a later sentence of the ability before it
	// (gameengine.IfTailContinues).
	TailContinues func(*gameast.Static) bool
	// InsteadRiders lists a spell's text riders the engine reads as
	// "instead" riders (gameengine.InsteadRiderTexts).
	InsteadRiders func(*gameast.CardAST) []string
	// SpellBodies lists the ability-word sentences the engine resolves by
	// text as a spell's body (gameengine.AbilityWordSpellBodies).
	SpellBodies func(*gameast.CardAST) []string
	// EffectKindUnread reports an effect kind with no engine reader
	// (gameengine.EffectKindUnread).
	EffectKindUnread func(card *gameast.CardAST, kind string, args []interface{}) bool
	// SpellWithoutBody reports an instant/sorcery the engine resolves doing
	// nothing (gameengine.SpellWithoutBody).
	SpellWithoutBody func(*gameast.CardAST) bool
}

// Clause is one fallback node inside an ability.
type Clause struct {
	Reason  string `json:"reason"`
	Kind    string `json:"kind"`
	Text    string `json:"text"`
	Claimed bool   `json:"claimed"` // runtime text matcher claims it
	// Granted: the clause sits in an activated (or, for a group grant,
	// triggered) ability a static grants to other objects
	// (grantedActivatedKinds); the engine resolves it when that ability
	// resolves, through the text matcher.
	Granted bool `json:"granted,omitempty"`
}

// grantedActivatedKinds are the statics whose quoted activated abilities
// the engine gives to the objects they name (gameengine
// granted_group_activated.go).
var grantedActivatedKinds = map[string]bool{
	"group_quoted_ability_grant": true, "aura_inline_ability": true, "equip_inline_ability": true,
	// "It has '<ability>'" after a token maker (gameengine
	// pronoun_quoted_grant.go).
	"pronoun_quoted_grant": true,
}

// AbilityReport is one non-clean ability of a card.
type AbilityReport struct {
	Index     int      `json:"index"`
	Signature string   `json:"signature"`
	Raw       string   `json:"raw,omitempty"`
	Clauses   []Clause `json:"clauses"`
}

// CardReport is the census row for one card.
type CardReport struct {
	Name       string          `json:"name"`
	TypeLine   string          `json:"type_line,omitempty"`
	Status     string          `json:"status"`
	HasHandler bool            `json:"has_handler"`
	Abilities  []AbilityReport `json:"abilities,omitempty"`
	// Dropped is text the exporter could not place (parse_errors).
	Dropped []string `json:"dropped,omitempty"`
}

// Cluster is one ability signature.
type Cluster struct {
	Signature       string `json:"signature"`
	Cards           int    `json:"cards"`
	UnresolvedCards int    `json:"unresolved_cards"`
	Example         string `json:"example"`
}

// Phrase is one normalized unresolved clause shape.
type Phrase struct {
	Phrase   string   `json:"phrase"`
	Family   string   `json:"family"` // ability kind / event the clause sits under
	Cards    int      `json:"cards"`
	Examples []string `json:"examples"`
}

// Headline holds the burn-down numbers.
type Headline struct {
	Cards                     int `json:"cards"`
	Clean                     int `json:"clean"`
	TextMatched               int `json:"text_matched"`
	Unresolved                int `json:"unresolved"`
	Placeholder               int `json:"placeholder"`
	PlaceholderWithHandler    int `json:"placeholder_with_handler"`
	PlaceholderWithoutHandler int `json:"placeholder_without_handler"`
	// CardsNotFullyCompiled = Placeholder + Unresolved: cards with at
	// least one ability the compiler did not turn into parts and the
	// engine's text matcher does not claim.
	CardsNotFullyCompiled int `json:"cards_not_fully_compiled"`
	// HandlerOverUnresolved: cards with a per_card handler that also
	// carry a placeholder or unclaimed clause (the handler may be what
	// implements it).
	HandlerOverUnresolved int `json:"handler_over_unresolved"`
	HandlersRegistered    int `json:"handlers_registered"`
	HandlersMatched       int `json:"handlers_matched_to_corpus"`
	ResidualCards         int `json:"cards_with_residual_node"`
	UntypedCards          int `json:"cards_with_untyped_node"`
	CustomModCards        int `json:"cards_with_custom_static"`
	// StrictResidualCards: cards with a parsed_effect_residual or
	// untyped_effect node (the 2026-10-16 baseline metric, 5,917).
	StrictResidualCards int `json:"cards_with_residual_or_untyped_effect"`
	// DroppedTextCards: cards with parse_errors (text in no ability).
	DroppedTextCards int `json:"cards_with_dropped_text"`
	// UnreadKindCards: cards with a typed effect kind the engine has no
	// reader for; NoSpellBodyCards: instants/sorceries with no spell body.
	UnreadKindCards  int `json:"cards_with_unread_kind"`
	NoSpellBodyCards int `json:"spells_without_body"`
}

// Report is the full census.
type Report struct {
	Headline Headline     `json:"headline"`
	Clusters []Cluster    `json:"clusters"`
	Phrases  []Phrase     `json:"phrases"`
	Cards    []CardReport `json:"cards"`
}

// Analyze runs the census.
func Analyze(in Input) *Report {
	rep := &Report{}
	h := &rep.Headline
	h.HandlersRegistered = len(in.Handlers)
	matchedHandlers := map[string]bool{}
	type clAcc struct {
		cards, unresolved map[string]bool
		example           string
	}
	clusters := map[string]*clAcc{}
	type phAcc struct {
		family   string
		cards    map[string]bool
		examples []string
	}
	phrases := map[string]*phAcc{}
	staticCache := map[string]bool{}
	// staticRegistered: a permanent's whole fallback static the engine
	// registers as a continuous effect (in.StaticProbe).
	staticRegistered := func(ab gameast.Ability, spell bool, c Clause) bool {
		st, ok := ab.(*gameast.Static)
		if !ok || spell || in.StaticProbe == nil || st.Condition != nil || st.Modification == nil ||
			st.Modification.ModKind != c.Kind || c.Kind != "parsed_tail" {
			return false
		}
		if v, ok := staticCache[st.Raw]; ok {
			return v
		}
		v := in.StaticProbe(st.Raw)
		staticCache[st.Raw] = v
		return v
	}
	probeCache := map[string]bool{}
	probe := func(s string) bool {
		if in.Probe == nil || s == "" {
			return false
		}
		if v, ok := probeCache[s]; ok {
			return v
		}
		v := in.Probe(s)
		probeCache[s] = v
		return v
	}

	for _, card := range in.Cards {
		if card == nil {
			continue
		}
		row := in.Rows[card.Name]
		h.Cards++
		cr := CardReport{Name: card.Name, TypeLine: row.TypeLine, Status: StatusClean}
		if in.Normalize != nil {
			for _, k := range handlerKeys(card.Name, in.Normalize) {
				if in.Handlers[k] {
					cr.HasHandler = true
					matchedHandlers[k] = true
				}
			}
		}
		spell := isSpellType(row.TypeLine)
		riderText := map[string]bool{}
		if spell && in.InsteadRiders != nil {
			for _, t := range in.InsteadRiders(card) {
				riderText[t] = true
			}
		}
		spellBodies := map[string]bool{}
		if spell && in.SpellBodies != nil {
			for _, b := range in.SpellBodies(card) {
				spellBodies[b] = true
			}
		}
		var sawResidual, sawUntyped, sawCustom, sawStrict, sawUnread bool
		if spell && in.SpellWithoutBody != nil && in.SpellWithoutBody(card) {
			h.NoSpellBodyCards++
			cr.Status = worse(cr.Status, StatusUnresolved)
			cr.Dropped = append(cr.Dropped, "no spell body")
			key := "no_body\x00instant or sorcery with no spell body"
			pa := phrases[key]
			if pa == nil {
				pa = &phAcc{family: "no_body", cards: map[string]bool{}}
				phrases[key] = pa
			}
			pa.cards[card.Name] = true
			if len(pa.examples) < 5 {
				pa.examples = append(pa.examples, card.Name)
			}
		}
		// inRun: the previous abilities are a trigger or activation
		// followed only by typed_spell_effect statics, so a
		// typed_spell_effect static here is a later sentence of that
		// ability (gameengine continuation_statics.go) and resolves.
		inRun := false
		for i, ab := range allAbilities(card) {
			continuation := false
			switch a := ab.(type) {
			case *gameast.Triggered, *gameast.Activated:
				inRun = true
			case *gameast.Static:
				if a.Modification != nil && (a.Modification.ModKind == "typed_spell_effect" || isClashWinTail(a) ||
					(in.TailContinues != nil && in.TailContinues(a))) {
					continuation = inRun
				} else {
					inRun = false
				}
			default:
				inRun = false
			}
			sig := Signature(ab)
			acc := clusters[sig]
			if acc == nil {
				acc = &clAcc{cards: map[string]bool{}, unresolved: map[string]bool{}, example: card.Name}
				clusters[sig] = acc
			}
			acc.cards[card.Name] = true
			clauses := abilityClauses(ab)
			if in.EffectKindUnread != nil {
				for _, ek := range effectPositionKinds(ab, spell) {
					k := ek.kind
					if _, isRes := residualModKinds[k]; !isRes && k != "custom" && in.EffectKindUnread(card, k, ek.args) {
						clauses = append(clauses, Clause{Reason: ReasonUnread, Kind: k, Text: "unread kind " + k})
						sawUnread = true
					}
				}
			}
			// An ability-word sentence on an instant or sorcery is a spell
			// sentence the engine reads as text (gameengine
			// spell_ability_word_body.go).
			if st, ok := ab.(*gameast.Static); ok && spell && in.SpellBodies != nil && st.Modification != nil &&
				st.Modification.ModKind == "ability_word" && len(st.Modification.Args) >= 3 {
				if body, _ := st.Modification.Args[2].(string); spellBodies[strings.TrimSpace(body)] {
					clauses = append(clauses, Clause{Reason: ReasonResidual, Kind: "parsed_tail", Text: strings.TrimSpace(body)})
				}
			}
			if len(clauses) == 0 {
				continue
			}
			ar := AbilityReport{Index: i, Signature: sig, Raw: abilityRaw(ab)}
			unresolved := false
			for _, c := range clauses {
				switch c.Reason {
				case ReasonPlaceholder:
					sawCustom = true
					unresolved = true
					cr.Status = worse(cr.Status, StatusPlaceholder)
				default:
					if c.Reason == ReasonResidual {
						sawResidual = true
					} else if c.Reason != ReasonUnread {
						sawUntyped = true
					}
					if c.Kind == "parsed_effect_residual" || c.Kind == "untyped_effect" {
						sawStrict = true
					}
					if (probeable(ab, spell) || continuation || c.Granted) && probedKinds[c.Kind] && probe(c.Text) || riderText[c.Text] ||
						staticRegistered(ab, spell, c) {
						c.Claimed = true
						cr.Status = worse(cr.Status, StatusTextMatched)
					} else {
						unresolved = true
						cr.Status = worse(cr.Status, StatusUnresolved)
						ph := NormalizePhrase(c.Text)
						if ph != "" {
							key := Family(ab) + "\x00" + ph
							pa := phrases[key]
							if pa == nil {
								pa = &phAcc{family: Family(ab), cards: map[string]bool{}}
								phrases[key] = pa
							}
							if !pa.cards[card.Name] {
								pa.cards[card.Name] = true
								if len(pa.examples) < 5 {
									pa.examples = append(pa.examples, card.Name)
								}
							}
						}
					}
				}
				ar.Clauses = append(ar.Clauses, c)
			}
			if unresolved {
				acc.unresolved[card.Name] = true
			}
			cr.Abilities = append(cr.Abilities, ar)
		}
		// Text the exporter could not place in any ability (parse_errors)
		// is dropped: the engine never sees it. Before this the census
		// counted such a card as fully compiled when its other abilities
		// were typed.
		if len(card.ParseErrors) > 0 {
			h.DroppedTextCards++
			cr.Dropped = append([]string(nil), card.ParseErrors...)
			cr.Status = worse(cr.Status, StatusUnresolved)
			for _, pe := range card.ParseErrors {
				ph := NormalizePhrase(pe)
				if ph == "" {
					continue
				}
				key := "dropped\x00" + ph
				pa := phrases[key]
				if pa == nil {
					pa = &phAcc{family: "dropped", cards: map[string]bool{}}
					phrases[key] = pa
				}
				if !pa.cards[card.Name] {
					pa.cards[card.Name] = true
					if len(pa.examples) < 5 {
						pa.examples = append(pa.examples, card.Name)
					}
				}
			}
		}
		if sawUnread {
			h.UnreadKindCards++
		}
		if sawResidual {
			h.ResidualCards++
		}
		if sawUntyped {
			h.UntypedCards++
		}
		if sawCustom {
			h.CustomModCards++
		}
		if sawStrict {
			h.StrictResidualCards++
		}
		switch cr.Status {
		case StatusClean:
			h.Clean++
		case StatusTextMatched:
			h.TextMatched++
		case StatusUnresolved:
			h.Unresolved++
		case StatusPlaceholder:
			h.Placeholder++
			if cr.HasHandler {
				h.PlaceholderWithHandler++
			} else {
				h.PlaceholderWithoutHandler++
			}
		}
		if cr.HasHandler && (cr.Status == StatusPlaceholder || cr.Status == StatusUnresolved) {
			h.HandlerOverUnresolved++
		}
		rep.Cards = append(rep.Cards, cr)
	}
	h.CardsNotFullyCompiled = h.Placeholder + h.Unresolved
	h.HandlersMatched = len(matchedHandlers)

	for sig, acc := range clusters {
		rep.Clusters = append(rep.Clusters, Cluster{Signature: sig, Cards: len(acc.cards), UnresolvedCards: len(acc.unresolved), Example: acc.example})
	}
	sort.Slice(rep.Clusters, func(i, j int) bool {
		a, b := rep.Clusters[i], rep.Clusters[j]
		if a.UnresolvedCards != b.UnresolvedCards {
			return a.UnresolvedCards > b.UnresolvedCards
		}
		if a.Cards != b.Cards {
			return a.Cards > b.Cards
		}
		return a.Signature < b.Signature
	})
	for key, pa := range phrases {
		ph := key[strings.IndexByte(key, 0)+1:]
		rep.Phrases = append(rep.Phrases, Phrase{Phrase: ph, Family: pa.family, Cards: len(pa.cards), Examples: pa.examples})
	}
	sort.Slice(rep.Phrases, func(i, j int) bool {
		a, b := rep.Phrases[i], rep.Phrases[j]
		if a.Cards != b.Cards {
			return a.Cards > b.Cards
		}
		if a.Family != b.Family {
			return a.Family < b.Family
		}
		return a.Phrase < b.Phrase
	})
	sort.Slice(rep.Cards, func(i, j int) bool { return rep.Cards[i].Name < rep.Cards[j].Name })
	return rep
}

var statusRank = map[string]int{StatusClean: 0, StatusTextMatched: 1, StatusUnresolved: 2, StatusPlaceholder: 3}

func worse(a, b string) string {
	if statusRank[b] > statusRank[a] {
		return b
	}
	return a
}

// handlerKeys returns the registry keys a card can be found under: its
// full name and, for "Front // Back", the front face.
func handlerKeys(name string, norm func(string) string) []string {
	keys := []string{norm(name)}
	if i := strings.Index(name, " // "); i > 0 {
		keys = append(keys, norm(name[:i]))
	}
	return keys
}

func isSpellType(typeLine string) bool {
	front := typeLine
	if i := strings.Index(front, " // "); i >= 0 {
		front = front[:i]
	}
	tl := strings.ToLower(front)
	return strings.Contains(tl, "instant") || strings.Contains(tl, "sorcery")
}

// allAbilities returns the card's abilities plus those of its
// alternative-characteristics faces (Adventure / Omen halves).
func allAbilities(card *gameast.CardAST) []gameast.Ability {
	out := append([]gameast.Ability{}, card.Abilities...)
	for _, f := range card.Faces {
		if f != nil {
			out = append(out, f.Abilities...)
		}
	}
	return out
}

// probeable reports whether a fallback clause of ab sits where the
// engine resolves it through resolveResidualByText: a trigger, an
// activation, or an instant/sorcery spell body.
func probeable(ab gameast.Ability, spell bool) bool {
	switch ab.(type) {
	case *gameast.Triggered, *gameast.Activated:
		return true
	case *gameast.Static:
		return spell
	}
	return false
}

func abilityRaw(ab gameast.Ability) string {
	switch a := ab.(type) {
	case *gameast.Static:
		return a.Raw
	case *gameast.Triggered:
		return a.Raw
	case *gameast.Activated:
		return a.Raw
	case *gameast.Keyword:
		return a.Raw
	}
	return ""
}

// probedKinds are the fallback kinds the engine routes to
// resolveResidualByText (resolveModificationEffect). cast_trigger_tail is
// only logged, conditional_effect has its own matcher, and an
// UnknownEffect is only logged, so a clause of those kinds is never
// claimed.
var probedKinds = map[string]bool{
	"parsed_effect_residual": true, "parsed_tail": true, "untyped_effect": true, "if_intervening_tail": true,
}

// residualModKinds are the fallback kinds that carry clause text the
// parser did not type. "custom" is handled separately as a placeholder.
var residualModKinds = map[string]string{
	"parsed_effect_residual": ReasonResidual,
	"parsed_tail":            ReasonResidual,
	"if_intervening_tail":    ReasonResidual,
	"cast_trigger_tail":      ReasonResidual,
	"conditional_effect":     ReasonResidual,
	"untyped_effect":         ReasonUntyped,
}

// abilityClauses returns the fallback clauses inside one ability.
func abilityClauses(ab gameast.Ability) []Clause {
	if st, ok := ab.(*gameast.Static); ok {
		if st.Modification != nil && st.Modification.ModKind == "custom" {
			return []Clause{{Reason: ReasonPlaceholder, Kind: "custom", Text: st.Raw}}
		}
		if strings.HasPrefix(strings.TrimSpace(st.Raw), "<") {
			return []Clause{{Reason: ReasonPlaceholder, Kind: "marker", Text: st.Raw}}
		}
	}
	if raw := strings.TrimSpace(abilityRaw(ab)); strings.HasPrefix(raw, "<") {
		if _, kw := ab.(*gameast.Keyword); !kw {
			return []Clause{{Reason: ReasonPlaceholder, Kind: "marker", Text: raw}}
		}
	}
	var out []Clause
	if st, ok := ab.(*gameast.Static); ok && st.Condition == nil && st.Modification != nil && grantedActivatedKinds[st.Modification.ModKind] {
		// Mirrors the engine's reader: a group grant with a tail rider is
		// not read, and an attached grant's ability naming "~" (the Aura
		// or Equipment) stays off the creature.
		rider := false
		for _, a := range st.Modification.Args {
			if _, ok := a.([]interface{}); ok {
				rider = true
			}
		}
		attached := st.Modification.ModKind == "aura_inline_ability" || st.Modification.ModKind == "equip_inline_ability"
		var rest []interface{}
		for _, a := range st.Modification.Args {
			if act, ok := a.(*gameast.Activated); ok && act != nil {
				granted := !rider && !(attached && strings.Contains(act.Raw, "~"))
				for _, c := range abilityClauses(act) {
					c.Granted = granted
					out = append(out, c)
				}
				continue
			}
			// A granted triggered ability rides on the recipients too
			// (refreshGrantedTriggers), or for an attached grant's attack /
			// combat damage / untap trigger is dispatched from its text.
			if trig, ok := a.(*gameast.Triggered); ok && trig != nil {
				granted := !rider && !(attached && strings.Contains(trig.Raw, "~"))
				for _, c := range abilityClauses(trig) {
					c.Granted = granted
					out = append(out, c)
				}
				continue
			}
			rest = append(rest, a)
		}
		walk(reflect.ValueOf(rest), clauseVisitor(&out))
		return out
	}
	walk(reflect.ValueOf(ab), clauseVisitor(&out))
	return out
}

// clauseVisitor appends the fallback clauses walk visits to out.
func clauseVisitor(out *[]Clause) func(kind string, args []interface{}, unknownText string, isUnknown bool) {
	return func(kind string, args []interface{}, unknownText string, isUnknown bool) {
		if isUnknown {
			*out = append(*out, Clause{Reason: ReasonUntyped, Kind: "unknown_effect", Text: unknownText})
			return
		}
		if r, ok := residualModKinds[kind]; ok {
			text := firstString(args)
			// if_intervening_tail is (condition, body): the body is what
			// the engine resolves from text.
			if kind == "if_intervening_tail" && len(args) >= 2 {
				if b, ok := args[1].(string); ok {
					text = b
				}
			}
			*out = append(*out, Clause{Reason: r, Kind: kind, Text: text})
		}
	}
}

func firstString(args []interface{}) string {
	for _, a := range args {
		if s, ok := a.(string); ok {
			return s
		}
	}
	return ""
}

var (
	modType      = reflect.TypeOf(gameast.Modification{})
	modEffType   = reflect.TypeOf(gameast.ModificationEffect{})
	unknownType  = reflect.TypeOf(gameast.UnknownEffect{})
	filterType   = reflect.TypeOf(gameast.Filter{})
	effectIfaceT = reflect.TypeOf((*gameast.Effect)(nil)).Elem()
)

// walk visits every Modification / ModificationEffect / UnknownEffect
// reachable from v.
func walk(v reflect.Value, visit func(kind string, args []interface{}, unknownText string, isUnknown bool)) {
	switch v.Kind() {
	case reflect.Interface, reflect.Ptr:
		if v.IsNil() {
			return
		}
		walk(v.Elem(), visit)
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			walk(v.Index(i), visit)
		}
	case reflect.Map:
		for _, k := range v.MapKeys() {
			walk(v.MapIndex(k), visit)
		}
	case reflect.Struct:
		switch v.Type() {
		case filterType:
			return
		case modType:
			m := v.Interface().(gameast.Modification)
			visit(m.ModKind, m.Args, "", false)
		case modEffType:
			m := v.Interface().(gameast.ModificationEffect)
			visit(m.ModKind, m.Args, "", false)
		case unknownType:
			u := v.Interface().(gameast.UnknownEffect)
			visit("", nil, u.RawText, true)
			return
		}
		for i := 0; i < v.NumField(); i++ {
			if !v.Type().Field(i).IsExported() {
				continue
			}
			walk(v.Field(i), visit)
		}
	}
}

// Signature is the cluster key: ability kind + trigger event or cost
// shape + up to three sorted effect kinds.
func Signature(ab gameast.Ability) string {
	switch a := ab.(type) {
	case *gameast.Keyword:
		name := strings.ToLower(a.Name)
		if i := strings.IndexAny(name, " {"); i > 0 {
			name = name[:i]
		}
		return "keyword|" + name
	case *gameast.Triggered:
		return "trig|" + a.Trigger.Event + "|" + effectKinds(a.Effect)
	case *gameast.Activated:
		return "act|" + costShape(a.Cost) + "|" + effectKinds(a.Effect)
	case *gameast.Static:
		if a.Modification == nil {
			return "static||"
		}
		return "static||" + effectKinds(a.Modification)
	}
	return "other"
}

func effectKinds(root interface{}) string {
	seen := map[string]bool{}
	var collect func(v reflect.Value)
	collect = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Interface, reflect.Ptr:
			if v.IsNil() {
				return
			}
			if v.Type().Implements(effectIfaceT) {
				if e, ok := v.Interface().(gameast.Effect); ok {
					switch x := e.(type) {
					case *gameast.ModificationEffect:
						seen["mod:"+x.ModKind] = true
					case *gameast.Sequence, *gameast.Choice, *gameast.Optional_, *gameast.Conditional:
					default:
						seen[e.Kind()] = true
					}
				}
			}
			collect(v.Elem())
		case reflect.Slice, reflect.Array:
			for i := 0; i < v.Len(); i++ {
				collect(v.Index(i))
			}
		case reflect.Struct:
			switch v.Type() {
			case filterType:
				return
			case modType:
				seen["mod:"+v.Interface().(gameast.Modification).ModKind] = true
			}
			for i := 0; i < v.NumField(); i++ {
				if v.Type().Field(i).IsExported() {
					collect(v.Field(i))
				}
			}
		}
	}
	collect(reflect.ValueOf(root))
	kinds := make([]string, 0, len(seen))
	for k := range seen {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	if len(kinds) > 3 {
		kinds = kinds[:3]
	}
	return strings.Join(kinds, "/")
}

func costShape(c gameast.Cost) string {
	var p []string
	if c.Mana != nil {
		p = append(p, "mana")
	}
	if c.Tap {
		p = append(p, "tap")
	}
	if c.Untap {
		p = append(p, "untap")
	}
	if c.Sacrifice != nil {
		p = append(p, "sacrifice")
	}
	if c.Discard != nil {
		p = append(p, "discard")
	}
	if c.PayLife != nil {
		p = append(p, "pay_life")
	}
	if c.ExileSelf {
		p = append(p, "exile_self")
	}
	if c.ReturnSelfToHand {
		p = append(p, "return_self")
	}
	if c.RemoveCountersN != nil {
		p = append(p, "remove_counters")
	}
	if len(c.Extra) > 0 {
		p = append(p, "extra")
	}
	if len(p) == 0 {
		return "free"
	}
	return strings.Join(p, "+")
}

// Family names the position a clause sits in, for phrase grouping.
func Family(ab gameast.Ability) string {
	switch a := ab.(type) {
	case *gameast.Triggered:
		return "trig:" + a.Trigger.Event
	case *gameast.Activated:
		return "act"
	case *gameast.Static:
		return "static"
	}
	return "other"
}

// isClashWinTail: "If you win, <effect>" after a clash (gameengine
// clash_if_you_win.go reads it as a later sentence of the ability).
func isClashWinTail(st *gameast.Static) bool {
	if st == nil || st.Condition != nil || st.Modification == nil || st.Modification.ModKind != "if_intervening_tail" ||
		len(st.Modification.Args) < 2 {
		return false
	}
	cond, ok := st.Modification.Args[0].(*gameast.Modification)
	if !ok || cond == nil || cond.ModKind != "state_flag_check" || len(cond.Args) == 0 {
		return false
	}
	flag, _ := cond.Args[0].(string)
	return flag == "you_win"
}

// effectPositionKinds lists the effect-position Modification kinds of ab: the
// effect of a trigger or activation, and for a spell the body a
// typed_spell_effect / spell_effect static wraps.
type effectNode struct {
	kind string
	args []interface{}
}

func effectPositionKinds(ab gameast.Ability, spell bool) []effectNode {
	var out []effectNode
	visit := func(kind string, args []interface{}, _ string, isUnknown bool) {
		if !isUnknown && kind != "" {
			out = append(out, effectNode{kind, args})
		}
	}
	switch a := ab.(type) {
	case *gameast.Triggered:
		walkEffectsTop(a.Effect, visit)
	case *gameast.Activated:
		walkEffectsTop(a.Effect, visit)
	case *gameast.Static:
		if spell && a.Modification != nil && (a.Modification.ModKind == "typed_spell_effect" || a.Modification.ModKind == "spell_effect") &&
			len(a.Modification.Args) > 0 {
			if m, ok := a.Modification.Args[0].(*gameast.Modification); ok && m != nil {
				out = append(out, effectNode{m.ModKind, m.Args})
			} else if e, ok := a.Modification.Args[0].(gameast.Effect); ok {
				walkEffectsTop(e, visit)
			}
		}
	}
	return out
}

// walkEffectsTop visits the ModificationEffect nodes of an effect tree
// (through Sequence / Choice / Optional / Conditional), not the
// Modifications nested inside their arguments.
func walkEffectsTop(e gameast.Effect, visit func(kind string, args []interface{}, unknownText string, isUnknown bool)) {
	switch x := e.(type) {
	case nil:
	case *gameast.ModificationEffect:
		if x != nil {
			visit(x.ModKind, x.Args, "", false)
		}
	case *gameast.Sequence:
		if x != nil {
			for _, it := range x.Items {
				walkEffectsTop(it, visit)
			}
		}
	case *gameast.Optional_:
		if x != nil {
			walkEffectsTop(x.Body, visit)
		}
	case *gameast.Conditional:
		if x != nil {
			walkEffectsTop(x.Body, visit)
			walkEffectsTop(x.ElseBody, visit)
		}
	}
}

