package gameengine

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// observer_raw_dispatch.go — raw-aware observer-trigger classification
// (r63 PROGRESSION widening; the same recover-from-raw pattern as
// attack_trigger_dispatch.go and triggerControllerMatchesRaw).
//
// The parser drops trigger ACTOR phrases, so the corpus's observer-class
// triggers (cast_filtered/cast_any/opp_cast ~1,000; another_typed_enters/
// tribe_you_control_etb/etb_or_another ~290) arrive with Actor == nil.
// Both observer walks gated on `isSelfTrigger` (nil actor ⇒ self by
// convention) and on a non-nil Actor for filter matching — so the
// entire observer dispatch was DEAD for these families: Ajani's Welcome
// never gained life, Archmage of Runes never drew. The PROGRESSION
// checker's phase-3 widening exposed the class.
//
// The event NAME carries the observer semantics; the type/color/spell
// filters are recovered from the raw oracle text fail-closed —
// unrecognized wordings keep the historical (silent) behavior rather
// than guessing.

// observerOnlyEvents are trigger events that are NEVER self-triggers —
// their bearers observe someone else's action.
var observerOnlyEvents = map[string]bool{
	"another_typed_enters":   true,
	"tribe_you_control_etb":  true,
	"another_typed_etb":      true,
	// Typed-ETB observers ("whenever an artifact/enchantment you control
	// enters, ...") arrive Actor==nil; without registration here
	// isSelfTrigger misclassifies them as self-triggers and the observer
	// walk skips them, leaving them inert despite observerETBMatchesByRaw
	// matching their Raw correctly (r63 typed-ETB observer fix).
	"artifact_you_control_enters":    true,
	"enchantment_you_control_enters": true,
	"ally_etb":               true,
	"creature_etb_any":       true,
	"cast_filtered":          true,
	"cast_any":               true,
	"cast_spell":             true,
	"any_player_cast":        true,
	"opp_cast":               true,
	"cast_color_spell":       true,
	// "whenever you cast a spell with mana value 4 or greater" (Ascendant
	// Packleader) and "whenever you cast a colorless spell" (Kozilek's
	// Sentinel): observer cast events the self-trigger default made inert
	// (cast_mana_value_rider.go).
	"cast_mana_value":     true,
	"cast_color_filtered": true,
	"another_typed_dies":     true,
	"tribe_you_control_dies": true,
	"creature_dies":          true,
	"another_creature_dies":  true,
	"another_creature_dies_any": true,
	// "whenever an enchantment you control is put into a graveyard from
	// the battlefield" (ally_type_to_graveyard.go owns its dispatch).
	"ally_type_to_gy_from_bf": true,
}

// observerDeathEvents are the die-family observer events whose nil-Actor
// "whenever a/another creature you control dies" wording the parser drops —
// matched from the raw oracle text (r63 PROGRESSION saturation fix).
var observerDeathEvents = map[string]bool{
	"creature_dies":             true,
	"another_creature_dies":     true,
	"another_creature_dies_any": true,
	"tribe_you_control_dies":    true,
	"another_typed_dies":        true,
}

func isObserverDeathEvent(event string) bool {
	return observerDeathEvents[strings.ToLower(strings.TrimSpace(event))]
}

// deathRawSpec is the recovered "a creature dies" observer filter.
type deathRawSpec struct {
	anyController bool   // "a creature dies" — no controller gate (Blood Artist)
	excludesSelf  bool   // "another ..."
	nontoken      bool   // "a nontoken creature you control dies"
	opponentOnly  bool   // "a creature an opponent controls dies"
	subtype       string // single-token subtype ("angel") or ""
	// withCounter: "... with a +1/+1 counter on it dies" (Rayblade
	// Trooper). counterKind is the named kind, "" for "a counter" / "one
	// or more counters" (any kind). Checked against the dying
	// permanent's last-known counters.
	withCounter bool
	counterKind string
	// withoutKeyword: "a creature you control without flying dies"
	// (Luminous Broodmoth): the dying permanent lacked the keyword.
	withoutKeyword string
}

// deathWithCounterRE matches the counter qualifier of a death trigger's
// actor: "with a +1/+1 counter on it", "with an impostor counter on it",
// "with a counter on it", "with one or more counters on it".
var deathWithCounterRE = regexp.MustCompile(`\s+with (?:a|an|one or more) (?:([a-z0-9+/-]+) )?counters? on it\b`)

// deathWithoutKeywordRE matches "without <keyword>" right before "dies".
var deathWithoutKeywordRE = regexp.MustCompile(`\s+without (flying|first strike|double strike|deathtouch|haste|trample|vigilance|reach|lifelink|menace|defender) dies\b`)

// deathSpecFromRaw recovers the observer-death filter from the oracle
// wording. ok=false ⇒ unrecognized (conditional/compound actors the parser
// drops) ⇒ caller must NOT fire.
func deathSpecFromRaw(raw string) (deathRawSpec, bool) {
	r := strings.ToLower(raw)
	// "a [nontoken] creature you control with a +1/+1 counter on it dies"
	// (Rayblade Trooper; tape r11 g1005 #1511): peel the counter
	// qualifier off the trigger clause, match the rest as usual, and
	// check the counter against the dying permanent.
	withCounter, counterKind := false, ""
	if i := strings.Index(r, ","); i > 0 {
		if m := deathWithCounterRE.FindStringSubmatchIndex(r[:i]); m != nil {
			withCounter = true
			if m[2] >= 0 {
				counterKind = r[m[2]:m[3]]
			}
			r = r[:m[0]] + r[m[1]:]
		}
	}
	withoutKw := ""
	if i := strings.Index(r, ","); i > 0 {
		if m := deathWithoutKeywordRE.FindStringSubmatchIndex(r[:i]); m != nil {
			withoutKw = r[m[2]:m[3]]
			r = r[:m[0]] + " dies" + r[m[1]:]
		}
	}
	spec, ok := deathSpecFromRawUnqualified(r)
	if ok && withCounter {
		spec.withCounter, spec.counterKind = true, counterKind
	}
	if ok {
		spec.withoutKeyword = withoutKw
	}
	return spec, ok
}

func deathSpecFromRawUnqualified(r string) (deathRawSpec, bool) {
	none := deathRawSpec{}
	// Conditional / compound actors the parser silently drops — fail closed
	// rather than over-fire (Blood Artist-adjacent "with a +1/+1 counter",
	// "power or toughness 1 or less", "dealt damage by ~", "or planeswalker").
	// Only the trigger clause (up to the first comma) names the actor; the
	// effect text after it ("create a token with ...") must not block the
	// trigger (#1292: Luminous Broodmoth, Myrkul, Remembrance, Gutter
	// Grime — 30 corpus death triggers were silent).
	clause := r
	if i := strings.Index(r, ","); i > 0 {
		clause = r[:i]
	}
	if strings.Contains(clause, " with ") || strings.Contains(clause, "power or toughness") ||
		strings.Contains(clause, "dealt damage") || strings.Contains(clause, "or planeswalker") ||
		strings.Contains(clause, "named ") || strings.Contains(clause, " token ") {
		return none, false
	}
	if i := strings.Index(r, "whenever another "); i >= 0 {
		rest := r[i+len("whenever another "):]
		if strings.HasPrefix(rest, "creature you control dies") {
			return deathRawSpec{excludesSelf: true}, true
		}
		if strings.HasPrefix(rest, "nontoken creature you control dies") {
			return deathRawSpec{excludesSelf: true, nontoken: true}, true
		}
		if j := strings.Index(rest, " you control dies"); j > 0 {
			word := rest[:j]
			if !strings.Contains(word, " ") {
				return deathRawSpec{excludesSelf: true, subtype: word}, true
			}
		}
		// Any controller: "another creature dies", "another nontoken
		// creature dies", "another zombie dies" (Vengeful Dead,
		// Rotlung Reanimator, Minotaur, Roxxon CEO).
		switch {
		case strings.HasPrefix(rest, "creature dies"):
			return deathRawSpec{excludesSelf: true, anyController: true}, true
		case strings.HasPrefix(rest, "nontoken creature dies"):
			return deathRawSpec{excludesSelf: true, anyController: true, nontoken: true}, true
		}
		if j := strings.Index(rest, " dies"); j > 0 {
			word := rest[:j]
			if !strings.Contains(word, " ") {
				return deathRawSpec{excludesSelf: true, anyController: true, subtype: word}, true
			}
		}
		return none, false
	}
	for _, lead := range []string{"whenever a ", "whenever an "} {
		if i := strings.Index(r, lead); i >= 0 {
			rest := r[i+len(lead):]
			if strings.HasPrefix(rest, "creature dies") {
				return deathRawSpec{anyController: true}, true
			}
			if strings.HasPrefix(rest, "creature an opponent controls dies") {
				return deathRawSpec{anyController: true, opponentOnly: true}, true
			}
			if strings.HasPrefix(rest, "nontoken creature you control dies") {
				return deathRawSpec{nontoken: true}, true
			}
			if j := strings.Index(rest, " you control dies"); j > 0 {
				word := rest[:j]
				if word == "creature" {
					return deathRawSpec{}, true
				}
				if !strings.Contains(word, " ") {
					return deathRawSpec{subtype: word}, true
				}
			}
			return none, false
		}
	}
	return none, false
}

// observerDeathMatchesByRaw matches a nil-Actor observer-death trigger
// against the dying permanent, recovering the filter from the raw wording.
func observerDeathMatchesByRaw(trig *gameast.Triggered, observer, dying *Permanent) bool {
	spec, ok := deathSpecFromRaw(trig.Raw)
	if !ok || dying == nil {
		return false
	}
	if !dying.IsCreature() && (dying.Card == nil || !cardHasType(dying.Card, "creature")) {
		if spec.subtype == "" {
			return false
		}
	}
	if !spec.anyController && dying.Controller != observer.Controller {
		return false
	}
	if spec.opponentOnly && dying.Controller == observer.Controller {
		return false
	}
	if spec.excludesSelf && dying == observer {
		return false
	}
	if spec.nontoken && dying.IsToken() {
		return false
	}
	if spec.withoutKeyword != "" && dying.HasKeyword(spec.withoutKeyword) {
		return false
	}
	if spec.withCounter {
		has := false
		for kind, n := range dying.Counters {
			if n > 0 && (spec.counterKind == "" || kind == spec.counterKind) {
				has = true
				break
			}
		}
		if !has {
			return false
		}
	}
	if spec.subtype != "" {
		if dying.Card == nil ||
			(!cardHasSubtype(dying.Card, spec.subtype) && !dying.hasType(spec.subtype)) {
			return false
		}
	}
	return true
}

// observerDualDeathMatches matches the observer half of a "whenever this
// creature or another <X> dies" trigger (event die_or_another) against
// another permanent dying; the bearer's own death is the self walk's.
func observerDualDeathMatches(trig *gameast.Triggered, observer, dying *Permanent) bool {
	if trig == nil || observer == nil || dying == nil || observer == dying {
		return false
	}
	r := strings.ToLower(trig.Raw)
	head := r
	if i := strings.Index(r, ","); i > 0 {
		head = r[:i]
	}
	i := strings.Index(head, " or another ")
	if i < 0 {
		return false
	}
	synth := &gameast.Triggered{Raw: "whenever " + r[i+len(" or "):]}
	return observerDeathMatchesByRaw(synth, observer, dying)
}

// dualSelfObserverEvents fire BOTH when the bearer itself acts and when
// an ally does ("whenever ~ or another creature you control enters").
var dualSelfObserverEvents = map[string]bool{
	"etb_or_another": true,
}

// isObserverClassEvent reports whether the event name denotes an
// observer (or dual self+observer) trigger despite a nil Actor.
func isObserverClassEvent(event string) bool {
	e := strings.ToLower(strings.TrimSpace(event))
	return observerOnlyEvents[e] || dualSelfObserverEvents[e]
}

// allyETBRawSpec is the recovered "ally enters" filter.
type allyETBRawSpec struct {
	includesSelf bool
	excludesSelf bool   // "another ..."
	subtype      string // single-token subtype ("zombie") or ""
	colorLetter  string // "G" etc. or ""
}

var observerColorWords = map[string]string{
	"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G",
}

// allyETBSpecFromRaw recovers the ally-ETB filter from the oracle
// wording. ok=false means unrecognized — caller must NOT fire.
func allyETBSpecFromRaw(raw string) (allyETBRawSpec, bool) {
	r := strings.ToLower(raw)
	none := allyETBRawSpec{}
	if strings.Contains(r, "or another creature you control enters") {
		return allyETBRawSpec{includesSelf: true}, true
	}
	if i := strings.Index(r, "whenever another "); i >= 0 {
		rest := r[i+len("whenever another "):]
		if strings.HasPrefix(rest, "creature you control enters") {
			return allyETBRawSpec{excludesSelf: true}, true
		}
		if j := strings.Index(rest, " creature you control enters"); j > 0 {
			word := rest[:j]
			if !strings.Contains(word, " ") {
				if letter, isColor := observerColorWords[word]; isColor {
					return allyETBRawSpec{excludesSelf: true, colorLetter: letter}, true
				}
				return allyETBRawSpec{excludesSelf: true, subtype: word}, true
			}
		}
		return none, false
	}
	for _, lead := range []string{"whenever a ", "whenever an "} {
		if i := strings.Index(r, lead); i >= 0 {
			rest := r[i+len(lead):]
			if j := strings.Index(rest, " you control enters"); j > 0 {
				word := rest[:j]
				if word == "creature" {
					return allyETBRawSpec{includesSelf: true}, true
				}
				if !strings.Contains(word, " ") {
					return allyETBRawSpec{subtype: word}, true
				}
			}
			return none, false
		}
	}
	return none, false
}

// observerETBMatchesByRaw matches a nil-Actor ally-ETB trigger against
// the entering permanent. Controller-gated by construction (every
// recognized wording is a "you control" form).
func observerETBMatchesByRaw(trig *gameast.Triggered, observer, entering *Permanent) bool {
	spec, ok := allyETBSpecFromRaw(trig.Raw)
	if !ok {
		return false
	}
	if entering.Controller != observer.Controller {
		return false
	}
	if spec.excludesSelf && entering == observer {
		return false
	}
	if !entering.IsCreature() {
		// All recognized wordings are creature-scoped; subtype forms
		// ("a zombie you control") still require the type below.
		if spec.subtype == "" {
			return false
		}
	}
	if spec.subtype != "" {
		if entering.Card == nil ||
			(!cardHasSubtype(entering.Card, spec.subtype) && !entering.hasType(spec.subtype)) {
			return false
		}
	}
	if spec.colorLetter != "" {
		found := false
		if entering.Card != nil {
			for _, c := range entering.Card.Colors {
				if strings.EqualFold(c, spec.colorLetter) {
					found = true
					break
				}
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// castRawSpec is the recovered cast-trigger scope+filter.
type castRawSpec struct {
	who    string // "you" / "any" / "opp"
	filter string // "any" / "noncreature" / "iss" / "creature" / "artifact" / "enchantment"
	// turn / zone: a qualifier after the spell phrase ("a spell during an
	// opponent's turn", "a spell from your graveyard"); "" = none.
	turn string // "opp" / "yours"
	zone string // "graveyard" / "exile" / "hand" / "nonhand"
}

// castQualifiers are the phrases after the spell phrase that gate a cast
// trigger by whose turn it is or the zone the spell was cast from (Dream
// Spoilers, Thalia's Geistcaller, Vega, Appa). They are cut from the
// wording before the spell phrase is read.
var castQualifiers = []struct{ phrase, turn, zone string }{
	{" during an opponent's turn,", "opp", ""},
	{" during an opponent’s turn,", "opp", ""},
	{" during your turn,", "yours", ""},
	{" from anywhere other than your hand,", "", "nonhand"},
	{" from anywhere other than their hand,", "", "nonhand"},
	{" from your graveyard,", "", "graveyard"},
	{" from a graveyard,", "", "graveyard"},
	{" from exile,", "", "exile"},
	{" from your hand,", "", "hand"},
	{" from their hand,", "", "hand"},
}

// castSpecFromRaw recovers who/filter from the oracle wording.
// ok=false ⇒ unrecognized ⇒ caller must NOT fire (mana-value riders,
// from-exile clauses, copy clauses all fail closed).
func castSpecFromRaw(raw string) (castRawSpec, bool) {
	r := strings.ToLower(raw)
	none := castRawSpec{}
	var who, rest string
	switch {
	case strings.Contains(r, "whenever you cast "):
		who = "you"
		rest = r[strings.Index(r, "whenever you cast ")+len("whenever you cast "):]
	case strings.Contains(r, "whenever a player casts "):
		who = "any"
		rest = r[strings.Index(r, "whenever a player casts ")+len("whenever a player casts "):]
	case strings.Contains(r, "whenever an opponent casts "):
		who = "opp"
		rest = r[strings.Index(r, "whenever an opponent casts ")+len("whenever an opponent casts "):]
	default:
		return none, false
	}
	// "a spell with mana value 4 or greater," (Ascendant Packleader, Up
	// the Beanstalk): the rider is checked by castManaValueRiderOK; drop
	// it here so the spell phrase matches. A rider it can't read fails
	// closed.
	if i := strings.Index(rest, " with mana value "); i >= 0 {
		rider, ok := castManaValueRiderSpan(rest, i)
		if !ok {
			return none, false
		}
		if _, _, ok := parseCastManaValueRider(rider); !ok && !castManaValueEqualCountersRE.MatchString(rider) {
			return none, false
		}
		rest = rest[:i] + rest[i+len(rider):]
	}
	var turn, zone string
	for _, q := range castQualifiers {
		if i := strings.Index(rest, q.phrase); i >= 0 && !strings.Contains(rest[:i], ",") {
			rest = rest[:i] + "," + rest[i+len(q.phrase):]
			if q.turn != "" {
				turn = q.turn
			}
			if q.zone != "" {
				zone = q.zone
			}
		}
	}
	var filter string
	// "your second spell each turn," (Cosmogrand Zenith), "your first
	// spell during each opponent's turn,": an ordinal over the caster's
	// spells this turn (tape r9 g801: Zenith never triggered).
	// "a player / an opponent casts their second spell each turn," (Ledger
	// Shredder; the Reckless-Spite-style opponent punishers): the same
	// ordinal over the caster's spells this turn.
	if who == "any" || who == "opp" {
		for _, o := range []struct{ word, n string }{{"first", "1"}, {"second", "2"}, {"third", "3"}} {
			if strings.HasPrefix(rest, "their "+o.word+" spell each turn,") {
				return castRawSpec{who: who, filter: "ordinal:" + o.n + ":any"}, true
			}
			// "an opponent casts their first noncreature spell each turn,"
			// (Esper Sentinel, The Frightful Four, The Queen of Dale): the
			// ordinal counts the caster's noncreature spells this turn.
			if strings.HasPrefix(rest, "their "+o.word+" noncreature spell each turn,") {
				return castRawSpec{who: who, filter: "ordinal:" + o.n + ":any:noncreature"}, true
			}
		}
	}
	if who == "you" {
		for _, o := range []struct{ word, n string }{{"first", "1"}, {"second", "2"}, {"third", "3"}} {
			// "your first noncreature spell each turn," (Valeria Richards).
			if strings.HasPrefix(rest, "your "+o.word+" noncreature spell each turn,") {
				return castRawSpec{who: who, filter: "ordinal:" + o.n + ":any:noncreature"}, true
			}
		}
	}
	if who == "you" {
		for _, o := range []struct {
			word string
			n    string
		}{{"first", "1"}, {"second", "2"}, {"third", "3"}} {
			for _, sc := range []struct{ tail, scope string }{
				{" spell each turn,", "any"},
				{" spell during each of your turns,", "yours"},
				{" spell during each opponent's turn,", "opp"},
				{" spell during each opponent’s turn,", "opp"},
			} {
				if strings.HasPrefix(rest, "your "+o.word+sc.tail) {
					return castRawSpec{who: who, filter: "ordinal:" + o.n + ":" + sc.scope}, true
				}
			}
		}
	}
	switch {
	case strings.HasPrefix(rest, "a spell,"):
		filter = "any"
	case strings.HasPrefix(rest, "a noncreature spell,"):
		filter = "noncreature"
	case strings.HasPrefix(rest, "an instant or sorcery spell,"):
		filter = "iss"
	case strings.HasPrefix(rest, "a creature spell,"):
		filter = "creature"
	case strings.HasPrefix(rest, "an artifact spell,"):
		filter = "artifact"
	case strings.HasPrefix(rest, "an enchantment spell,"):
		filter = "enchantment"
	case strings.HasPrefix(rest, "a multicolored spell,"):
		filter = "multicolored"
	case strings.HasPrefix(rest, "a white spell,"):
		filter = "color:W"
	case strings.HasPrefix(rest, "a blue spell,"):
		filter = "color:U"
	case strings.HasPrefix(rest, "a black spell,"):
		filter = "color:B"
	case strings.HasPrefix(rest, "a red spell,"):
		filter = "color:R"
	case strings.HasPrefix(rest, "a green spell,"):
		filter = "color:G"
	default:
		// "a Zombie spell," (Diregraf Colossus), "a Dragon spell,", "a
		// legendary creature spell,": one creature subtype, or words the
		// cast-subject reader knows (percard_cast_subject.go). Tape r9
		// g804: Diregraf Colossus never made a Zombie.
		// Cut at the end of the spell phrase, not its first comma: "a
		// Lesson, Saga, or Shrine spell, put ..." (Guru Pathik).
		what, _, ok := strings.Cut(rest, " spell,")
		what += " spell"
		if !ok {
			return none, false
		}
		what = strings.TrimPrefix(strings.TrimPrefix(what, "an "), "a ")
		words, ok := strings.CutSuffix(what, " spell")
		if !ok || words == "" {
			return none, false
		}
		if !strings.Contains(words, " ") && isCreatureTypeWord(words) {
			filter = "subtype:" + words
			break
		}
		// "an Aura or Equipment spell", "a Lesson, Saga, or Shrine spell":
		// any one of the listed alternatives ('|' in the filter).
		alts := castWordAlternatives(words)
		for _, alt := range alts {
			if _, known := spellHasAllWords(&Card{}, strings.Fields(alt)); !known {
				return none, false
			}
		}
		filter = "words:" + strings.Join(alts, "|")
	}
	return castRawSpec{who: who, filter: filter, turn: turn, zone: zone}, true
}

// castWordAlternatives splits "aura, equipment, or vehicle" / "aura or
// equipment" into its alternatives; a single phrase is one alternative.
func castWordAlternatives(words string) []string {
	w := strings.ReplaceAll(words, ", or ", ", ")
	w = strings.ReplaceAll(w, " or ", ", ")
	var out []string
	for _, a := range strings.Split(w, ",") {
		if a = strings.TrimSpace(a); a != "" {
			out = append(out, a)
		}
	}
	return out
}

// observerCastMatchesByRaw matches a nil-Actor cast trigger against the
// cast (caster seat + spell card).
func observerCastMatchesByRaw(gs *GameState, trig *gameast.Triggered, observer *Permanent, casterSeat int, card *Card) bool {
	spec, ok := castSpecFromRaw(trig.Raw)
	if !ok {
		return false
	}
	switch spec.who {
	case "you":
		if casterSeat != observer.Controller {
			return false
		}
	case "opp":
		if casterSeat == observer.Controller {
			return false
		}
	}
	// "during an opponent's turn" / "during your turn" are the trigger
	// controller's point of view.
	switch spec.turn {
	case "opp":
		if gs.Active == observer.Controller {
			return false
		}
	case "yours":
		if gs.Active != observer.Controller {
			return false
		}
	}
	if spec.zone != "" && !castZoneMatches(castZoneOf(gs, card), spec.zone) {
		return false
	}
	switch spec.filter {
	case "noncreature":
		return !cardHasTypeInZone(card, "stack", "creature")
	case "iss":
		return cardHasType(card, "instant") || cardHasType(card, "sorcery")
	case "creature":
		return cardHasTypeInZone(card, "stack", "creature")
	case "artifact":
		return cardHasType(card, "artifact")
	case "enchantment":
		return cardHasType(card, "enchantment")
	case "multicolored":
		return card != nil && len(card.Colors) >= 2
	}
	if sub, ok2 := strings.CutPrefix(spec.filter, "subtype:"); ok2 {
		return card != nil && CardIsCreatureType(card, sub)
	}
	if words, ok2 := strings.CutPrefix(spec.filter, "words:"); ok2 {
		if card == nil {
			return false
		}
		for _, alt := range strings.Split(words, "|") {
			if m, _ := spellHasAllWords(card, strings.Fields(alt)); m {
				return true
			}
		}
		return false
	}
	if ord, ok2 := strings.CutPrefix(spec.filter, "ordinal:"); ok2 {
		n, scope, _ := strings.Cut(ord, ":")
		scope, kind, _ := strings.Cut(scope, ":")
		if casterSeat < 0 || casterSeat >= len(gs.Seats) || gs.Seats[casterSeat] == nil {
			return false
		}
		count := gs.Seats[casterSeat].Turn.SpellsCast
		if kind == "noncreature" {
			if card == nil || cardHasType(card, "creature") {
				return false
			}
			count = 0
			for _, rec := range gs.Seats[casterSeat].Turn.Casts {
				if !slices.Contains(rec.Types, "creature") {
					count++
				}
			}
		}
		if strconv.Itoa(count) != n {
			return false
		}
		switch scope {
		case "yours":
			return gs.Active == casterSeat
		case "opp":
			return gs.Active != casterSeat
		}
		return true
	}
	if letter, ok2 := strings.CutPrefix(spec.filter, "color:"); ok2 {
		if card == nil {
			return false
		}
		for _, c := range card.Colors {
			if strings.EqualFold(c, letter) {
				return true
			}
		}
		return false
	}
	return true // "any"
}

// isDualLeaveEvent reports the "whenever this creature or another <X>
// leaves the battlefield / is returned to your hand" events that astload's
// dual_self_another pass writes (#1483).
func isDualLeaveEvent(event string) bool {
	return event == "ltb_or_another" || event == "bounce_or_another"
}

// dualLeaveMatches decides whether a dual leaves / returned-to-hand trigger
// on observer fires for leaving moving to toZone. self is true when leaving
// is the bearer itself (the self walk). The filter is recovered from the raw
// head, fail-closed:
//
//	Splinter, the Mentor   "~ or another nontoken creature you control leaves the battlefield"
//	Three Tree Scribe      "this creature or another creature you control leaves the battlefield without dying"
//	Stormfront Riders      "this creature or another creature is returned to your hand from the battlefield"
func dualLeaveMatches(trig *gameast.Triggered, observer, leaving *Permanent, toZone string, self bool) bool {
	if trig == nil || observer == nil || leaving == nil || toZone == "battlefield" {
		return false
	}
	r := strings.ToLower(trig.Raw)
	head := r
	if i := strings.Index(r, ","); i > 0 {
		head = r[:i]
	}
	i := strings.Index(head, " or another ")
	if i < 0 {
		return false
	}
	rest := head[i+len(" or another "):]
	var filter string
	switch {
	case strings.Contains(rest, " leaves the battlefield"):
		j := strings.Index(rest, " leaves the battlefield")
		filter = rest[:j]
		tail := strings.TrimSpace(rest[j+len(" leaves the battlefield"):])
		switch tail {
		case "":
		case "without dying":
			if toZone == "graveyard" {
				return false
			}
		default:
			return false
		}
	case strings.Contains(rest, " is returned to your hand"):
		filter = rest[:strings.Index(rest, " is returned to your hand")]
		if toZone != "hand" {
			return false
		}
		owner := leaving.Owner
		if leaving.Card != nil {
			owner = leaving.Card.Owner
		}
		if owner != observer.Controller {
			return false
		}
	default:
		return false
	}
	words := strings.Fields(filter)
	youControl := false
	if n := len(words); n >= 2 && words[n-2] == "you" && words[n-1] == "control" {
		youControl = true
		words = words[:n-2]
	}
	nontoken := false
	if len(words) > 0 && words[0] == "nontoken" {
		nontoken = true
		words = words[1:]
	}
	if len(words) != 1 {
		return false
	}
	if self {
		return leaving == observer
	}
	if leaving == observer {
		return false
	}
	if youControl && leaving.Controller != observer.Controller {
		return false
	}
	if nontoken && leaving.IsToken() {
		return false
	}
	switch kind := words[0]; kind {
	case "permanent":
	case "creature", "artifact", "enchantment", "land", "planeswalker":
		if !leaving.hasType(kind) && (leaving.Card == nil || !cardHasType(leaving.Card, kind)) {
			return false
		}
	default:
		if leaving.Card == nil ||
			(!cardHasSubtype(leaving.Card, kind) && !leaving.hasType(kind)) {
			return false
		}
	}
	return true
}

// isOpponentCreatureDiesRaw: "whenever a creature an opponent controls
// dies, ..." (26 corpus cards, filed under opp_creature_event).
func isOpponentCreatureDiesRaw(raw string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(raw)), "whenever a creature an opponent controls dies,")
}

var reDiedObjectToughnessLess = regexp.MustCompile(`^its toughness was less than (\d+)$`)

// diedObjectStatGate evaluates an intervening "if its toughness was less
// than N" on a death trigger against the creature that died (last known
// information: its counters stay on the permanent). ok=false when the
// trigger has no such clause.
func diedObjectStatGate(raw string, dying *Permanent) (ok, holds bool) {
	r := strings.ToLower(raw)
	i := strings.Index(r, " dies, if ")
	if i < 0 || dying == nil {
		return false, false
	}
	clause := r[i+len(" dies, if "):]
	if j := strings.Index(clause, ","); j >= 0 {
		clause = clause[:j]
	}
	return evalDiedObjectToughness(strings.TrimSpace(clause), dying)
}

func evalDiedObjectToughness(clause string, dying *Permanent) (ok, holds bool) {
	m := reDiedObjectToughnessLess.FindStringSubmatch(clause)
	if m == nil || dying == nil {
		return false, false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return false, false
	}
	return true, dying.Toughness() < n
}

// castZoneOf is the zone the spell on the stack was cast from ("" when it
// is not found or was cast from the hand).
func castZoneOf(gs *GameState, card *Card) string {
	for i := len(gs.Stack) - 1; i >= 0; i-- {
		if it := gs.Stack[i]; it != nil && it.Card == card {
			return it.CastZone
		}
	}
	return ""
}

func castZoneMatches(castZone, want string) bool {
	fromHand := castZone == "" || castZone == "hand"
	switch want {
	case "hand":
		return fromHand
	case "nonhand":
		return !fromHand
	default:
		return castZone == want
	}
}
