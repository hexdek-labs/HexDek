package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// etb_subject_scope.go — who an "enters" trigger is watching.
//
// The parser drops the trigger's actor phrase, and ~20 different event
// names alias to "etb" (event_aliases.go). Two dispatch walks consume
// them:
//
//   - the SELF walk (FirePermanentETBTriggers / resolvePermanentSpellETB)
//     pushes every etb-aliased trigger on the ENTERING permanent;
//   - the OBSERVER walk (fireObserverETBTriggers) pushes the triggers of
//     every OTHER permanent that watches the entry.
//
// The self walk only skipped the event names listed in observerOnlyEvents,
// so every other observer wording fired off the card's OWN entry: Essence
// Warden ("whenever another creature enters") gained life when it entered,
// Binding Mummy ("another Zombie you control") tapped something, Leonin
// Elder ("whenever an artifact enters") gained life entering as a
// non-artifact, and a few aliases are not entry triggers at all
// (Remembrance's "whenever a nontoken creature you control dies" aliases
// to etb and fired when Remembrance entered). Meanwhile the observer walk
// only recognized "... you control enters" wordings, so the same cards
// never saw the OTHER creatures they were printed to watch.
//
// The trigger's raw text still says who is watched. etbSubjectFromRaw
// recovers it, and both walks consult the same spec:
//
//	self walk:     fire iff the entering permanent itself satisfies the
//	               subject ("a creature you control" on a creature: yes;
//	               "another ..." : never; "an artifact" on a non-artifact: no)
//	observer walk: fire iff a DIFFERENT permanent satisfies it.
//
// Unrecognized wordings return etbSubjUnknown and keep the historical
// behaviour of each walk (fail toward what the engine already did).

type etbSubjectKind uint8

const (
	etbSubjUnknown  etbSubjectKind = iota // keep the walk's historical behaviour
	etbSubjSelf                           // "when ~ enters", "when this creature enters"
	etbSubjObserver                       // "whenever a/another <filter> enters"
	etbSubjNotEnter                       // the trigger is not about entering at all
)

type etbSubjectSpec struct {
	kind         etbSubjectKind
	who          string // "you", "opp", "any"
	excludesSelf bool   // "another ..." / "one or more other ..."
	types        []string
	subtype      string
	color        string // WUBRG letter
	nontoken     bool
	tokenOnly    bool
	legendary    bool
	nonland      bool
	noncreature  bool
	// qualified marks a filter with a rider this matcher cannot evaluate
	// ("with power 2 or less", "of the chosen type", "from your
	// graveyard", "this turn", "or planeswalker" …).
	qualified bool
	// stat: "with power 4 or greater" (Garruk's Uprising), "with mana
	// value 3 or less" — statKind is "power", "toughness" or "mana value";
	// statGE says "or greater" (else "or less").
	statKind string
	statN    int
	statGE   bool
	// anyTypes: "a creature or artifact", "an artifact or enchantment" —
	// the permanent needs ONE of these card types (types needs all).
	anyTypes []string
	// dualSelf: "whenever ~ or another <filter> enters" — fires on the
	// bearer's own entry AND on another permanent matching the filter.
	dualSelf bool
}

var etbSubjectCardTypes = map[string]bool{
	"creature": true, "artifact": true, "enchantment": true, "land": true,
	"planeswalker": true, "battle": true, "permanent": true,
}

// etbSubjectRiderWords are filter words this matcher does not evaluate;
// a filter containing one is "qualified" (fail toward history).
var etbSubjectRiderWords = map[string]bool{
	"or": true, "and": true, "and/or": true, "of": true, "the": true, "with": true,
	"chosen": true, "type": true, "that": true, "colorless": true, "multicolored": true,
	"monocolored": true, "basic": true, "snow": true, "face-down": true, "attacking": true,
	"tapped": true, "untapped": true, "your": true, "commander": true, "named": true,
	"power": true, "toughness": true, "mana": true, "value": true, "less": true,
	"greater": true, "more": true, "card": true, "cards": true, "historic": true,
	"outlaw": true, "artifact,": true, "creature,": true,
}

var etbSubjectColorWords = map[string]string{
	"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G",
}

// etbTriggerHead returns the lowercased trigger condition (the text
// before the first comma), the ability-word prefix stripped.
func etbTriggerHead(raw string) string {
	r := strings.ToLower(strings.TrimSpace(raw))
	if i := strings.Index(r, " — "); i >= 0 && i < 40 && !strings.Contains(r[:i], ",") {
		r = strings.TrimSpace(r[i+len(" — "):])
	}
	if i := strings.IndexByte(r, ','); i >= 0 {
		r = r[:i]
	}
	return strings.TrimSpace(r)
}

// etbSubjectFromRaw classifies a trigger's raw text. cardName is the
// bearer's name (raw text sometimes keeps the name instead of "~").
func etbSubjectFromRaw(raw, cardName string) etbSubjectSpec {
	head := etbTriggerHead(raw)
	if head == "" || strings.HasPrefix(head, "<") {
		return etbSubjectSpec{}
	}
	var subject string
	switch {
	case strings.HasPrefix(head, "whenever "):
		subject = head[len("whenever "):]
	case strings.HasPrefix(head, "when "):
		subject = head[len("when "):]
	default:
		// "As this enters …" and anything else: not a trigger head this
		// classifier understands.
		return etbSubjectSpec{}
	}
	entersWord := strings.Contains(head, " enter") || strings.Contains(head, "comes into play") ||
		strings.Contains(head, "onto the battlefield")

	name := strings.ToLower(strings.TrimSpace(cardName))
	short := name
	if i := strings.IndexByte(short, ','); i > 0 {
		short = short[:i]
	}
	isSelfRef := strings.HasPrefix(subject, "~") || strings.HasPrefix(subject, "this ") ||
		(name != "" && strings.HasPrefix(subject, name)) ||
		(short != "" && len(short) >= 3 && strings.HasPrefix(subject, short))
	if isSelfRef {
		// "whenever ~ or another <filter> enters" is a dual self+ally
		// trigger: the self walk fires on the bearer's own entry and the
		// observer walk on another permanent matching <filter>. A dual
		// trigger about something other than entering ("~ or another
		// creature you control dies") is not an entry trigger at all; it
		// used to fire off the bearer's own entry.
		if i := strings.Index(subject, " or another "); i >= 0 {
			inner := etbSubjectFromRaw("whenever "+subject[i+len(" or "):], "")
			switch inner.kind {
			case etbSubjObserver:
				inner.dualSelf = true
				return inner
			case etbSubjNotEnter:
				return inner
			}
			return etbSubjectSpec{}
		}
		if strings.Contains(subject, " or one or more other ") {
			return etbSubjectSpec{}
		}
		if !entersWord {
			return etbSubjectSpec{kind: etbSubjNotEnter}
		}
		return etbSubjectSpec{kind: etbSubjSelf}
	}

	rest := ""
	excludes := false
	plural := false
	for _, lead := range []string{"one or more other ", "another ", "other ", "one or more ", "an ", "a "} {
		if strings.HasPrefix(subject, lead) {
			rest = subject[len(lead):]
			excludes = strings.Contains(lead, "other")
			plural = strings.HasPrefix(lead, "one or more") || lead == "other "
			break
		}
	}
	if rest == "" {
		return etbSubjectSpec{}
	}
	if !entersWord {
		return etbSubjectSpec{kind: etbSubjNotEnter}
	}

	spec := etbSubjectSpec{kind: etbSubjObserver, who: "any", excludesSelf: excludes}
	// Controller clause.
	for _, c := range []struct{ phrase, who string }{
		{" you control", "you"},
		{" under your control", "you"},
		{" an opponent controls", "opp"},
		{" under an opponent's control", "opp"},
		{" under an opponent’s control", "opp"},
		{" your opponents control", "opp"},
	} {
		if strings.Contains(rest, c.phrase) {
			spec.who = c.who
			rest = strings.Replace(rest, c.phrase, "", 1)
		}
	}
	// "with power N or greater/less" and friends: a stat bound the matcher
	// checks; anything else after "with" stays a rider.
	if m := etbSubjectStatRE.FindStringSubmatchIndex(rest); m != nil {
		spec.statKind = rest[m[2]:m[3]]
		spec.statN, _ = strconv.Atoi(rest[m[4]:m[5]])
		spec.statGE = rest[m[6]:m[7]] == "greater"
		rest = rest[:m[0]] + rest[m[1]:]
	}
	// The filter is everything before the entry verb.
	verbAt := -1
	for _, v := range []string{" enters", " enter", " comes into play", " is put onto the battlefield", " are put onto the battlefield"} {
		if i := strings.Index(rest, v); i >= 0 && (verbAt < 0 || i < verbAt) {
			verbAt = i
		}
	}
	if verbAt < 0 {
		return etbSubjectSpec{}
	}
	after := strings.TrimSpace(rest[verbAt:])
	filter := strings.TrimSpace(rest[:verbAt])
	// "enters the battlefield" / "enters" alone are plain; anything else
	// after the verb is a rider ("from your graveyard", "this turn",
	// "during your turn", "or attacks", "untapped").
	for _, v := range []string{"enters", "enter", "comes into play", "is put onto the battlefield", "are put onto the battlefield"} {
		if strings.HasPrefix(after, v) {
			after = after[len(v):]
			break
		}
	}
	after = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(after), "the battlefield"))
	if after != "" {
		spec.qualified = true
	}
	words := strings.Fields(filter)
	if len(words) == 0 {
		return etbSubjectSpec{}
	}
	// "creature or artifact" (Weftstalker Ardent): a disjunction of two
	// card types.
	if len(words) == 3 && words[1] == "or" && etbSubjectCardTypes[words[0]] && etbSubjectCardTypes[words[2]] &&
		words[0] != "permanent" && words[2] != "permanent" {
		spec.anyTypes = []string{words[0], words[2]}
		words = nil
	}
	for _, w := range words {
		switch {
		case etbSubjectCardTypes[w]:
			if w != "permanent" {
				spec.types = append(spec.types, w)
			}
		case w == "creatures" || w == "artifacts" || w == "lands" || w == "permanents" || w == "enchantments":
			if t := strings.TrimSuffix(w, "s"); t != "permanent" {
				spec.types = append(spec.types, t)
			}
		case w == "nontoken":
			spec.nontoken = true
		case w == "token" || w == "tokens":
			spec.tokenOnly = true
		case w == "legendary":
			spec.legendary = true
		case w == "nonland":
			spec.nonland = true
		case w == "noncreature":
			spec.noncreature = true
		case etbSubjectColorWords[w] != "":
			if spec.color != "" {
				spec.qualified = true
			}
			spec.color = etbSubjectColorWords[w]
		case etbSubjectRiderWords[w] || strings.HasPrefix(w, "non") || strings.ContainsAny(w, "/-'’0123456789\""):
			spec.qualified = true
		default:
			// One single-word subtype is understood ("zombie", "elf",
			// "shrine"); anything more is a rider.
			if spec.subtype != "" {
				spec.qualified = true
			}
			st := w
			if plural {
				switch {
				case strings.HasSuffix(st, "ves"):
					st = strings.TrimSuffix(st, "ves") + "f"
				case strings.HasSuffix(st, "s"):
					st = strings.TrimSuffix(st, "s")
				}
			}
			spec.subtype = st
		}
	}
	return spec
}

// matches reports whether p satisfies the subject's filter (type, token,
// colour, subtype), ignoring controller and "another". ok=false means a
// rider the matcher cannot evaluate.
func (s etbSubjectSpec) matches(p *Permanent) (match bool, ok bool) {
	if p == nil || p.Card == nil {
		return false, true
	}
	for _, t := range s.types {
		if t == "creature" {
			if !p.IsCreature() {
				return false, true
			}
			continue
		}
		if !p.hasType(t) {
			return false, true
		}
	}
	if len(s.anyTypes) > 0 {
		hit := false
		for _, t := range s.anyTypes {
			if (t == "creature" && p.IsCreature()) || (t != "creature" && p.hasType(t)) {
				hit = true
				break
			}
		}
		if !hit {
			return false, true
		}
	}
	if s.nontoken && p.IsToken() {
		return false, true
	}
	if s.tokenOnly && !p.IsToken() {
		return false, true
	}
	if s.legendary && !p.IsLegendary() {
		return false, true
	}
	if s.nonland && p.IsLand() {
		return false, true
	}
	if s.noncreature && p.IsCreature() {
		return false, true
	}
	if s.subtype != "" {
		if !cardHasSubtype(p.Card, s.subtype) && !p.hasType(s.subtype) {
			return false, true
		}
		// A subtype-only filter ("a Zombie you control") still names
		// creatures/permanents of that subtype; nothing more to check.
	}
	if s.color != "" {
		found := false
		for _, c := range p.Card.Colors {
			if strings.EqualFold(c, s.color) {
				found = true
				break
			}
		}
		if !found {
			return false, true
		}
	}
	if s.statKind != "" {
		v := 0
		switch s.statKind {
		case "power":
			v = p.Power()
		case "toughness":
			v = p.Toughness()
		default:
			v = p.Card.EffectiveCMC()
		}
		if (s.statGE && v < s.statN) || (!s.statGE && v > s.statN) {
			return false, true
		}
	}
	if s.qualified {
		return true, false
	}
	return true, true
}

var etbSubjectStatRE = regexp.MustCompile(` with (power|toughness|mana value) (\d+) or (greater|less)`)

// controllerOK reports whether entering's controller satisfies the
// subject's controller clause from observer's point of view.
func (s etbSubjectSpec) controllerOK(observer, entering *Permanent) bool {
	switch s.who {
	case "you":
		return entering.Controller == observer.Controller
	case "opp":
		return entering.Controller != observer.Controller
	}
	return true
}

// selfETBTriggerFires decides whether a triggered ability on the entering
// permanent fires off that permanent's own entry. Shared by the cast path
// (resolvePermanentSpellETB) and the non-cast path
// (FirePermanentETBTriggers).
func selfETBTriggerFires(perm *Permanent, trig *gameast.Triggered) bool {
	if trig == nil || !EventEquals(trig.Trigger.Event, "etb") {
		return false
	}
	ev := strings.ToLower(strings.TrimSpace(trig.Trigger.Event))
	if graveyardOnlyTrigger(trig.Raw) {
		return false
	}
	// A structured observer actor ("whenever a legendary creature you
	// control with mana value 4 or greater enters", Faramir) fires off the
	// bearer's own entry only if the bearer itself matches it (tape r7
	// g606: Faramir, mana value 3, made itself the monarch).
	if trig.Trigger.Actor != nil && perm != nil && perm.Card != nil &&
		etbSubjectFromRaw(trig.Raw, perm.Card.DisplayName()).kind == etbSubjObserver {
		return observerETBMatches(trig, perm, perm)
	}
	if trig.Trigger.Actor == nil && perm != nil && perm.Card != nil {
		spec := etbSubjectFromRaw(trig.Raw, perm.Card.DisplayName())
		switch spec.kind {
		case etbSubjNotEnter:
			// "whenever a nontoken creature you control dies" and
			// friends alias to etb; they are not entry triggers.
			if !dualSelfObserverEvents[ev] {
				return false
			}
		case etbSubjObserver:
			if spec.dualSelf {
				return true
			}
			if spec.excludesSelf || spec.who == "opp" {
				return false
			}
			m, ok := spec.matches(perm)
			if !ok {
				// A rider we cannot read ("with power 4 or greater"):
				// keep the historical gate below.
				break
			}
			return m
		}
	}
	// Historical gate: observer-class events ("another_typed_enters",
	// "tribe_you_control_etb", …) are not self-triggers; dual events
	// ("etb_or_another") are.
	if isObserverClassEvent(ev) && !dualSelfObserverEvents[ev] {
		return false
	}
	return true
}

// observerETBMatchesBySubject matches a nil-actor observer trigger whose
// raw subject etbSubjectFromRaw understood. handled=false means the
// wording was not recognized and the caller should fall back to its
// historical matcher.
func observerETBMatchesBySubject(trig *gameast.Triggered, observer, entering *Permanent) (match, handled bool) {
	if trig == nil || observer == nil || observer.Card == nil || entering == nil {
		return false, false
	}
	if graveyardOnlyTrigger(trig.Raw) {
		return false, true
	}
	spec := etbSubjectFromRaw(trig.Raw, observer.Card.DisplayName())
	switch spec.kind {
	case etbSubjNotEnter, etbSubjSelf:
		return false, true
	case etbSubjObserver:
	default:
		return false, false
	}
	if observer == entering {
		return false, true
	}
	if !spec.controllerOK(observer, entering) {
		return false, true
	}
	m, ok := spec.matches(entering)
	if !ok {
		return false, false
	}
	return m, true
}

// refreshDevotionGateFor applies the Theros-god devotion toggle to one
// entering permanent before its entry is announced. The SBA refresh runs
// after the ETB cascade, so a god entering below its devotion threshold
// was still a creature when "whenever a creature you control enters"
// observers (Impact Tremors, Molten Gatekeeper) looked at it.
func refreshDevotionGateFor(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	letters, th, ok := findDevotionGatedNotCreature(p.Card.AST)
	if !ok {
		return
	}
	applyOneDevotionGate(gs, p, letters, th)
}

// graveyardOnlyTrigger reports an ability that returns "this card from
// your graveyard": it functions only while the card is in the graveyard
// (Vanguard of the Restless, Bloodghast-style), never on the battlefield.
func graveyardOnlyTrigger(raw string) bool {
	r := strings.ToLower(raw)
	return strings.Contains(r, "this card from your graveyard") || strings.Contains(r, "~ from your graveyard to the battlefield")
}

var etbHeadManaValueRE = regexp.MustCompile(`with mana value (\d+) or (greater|less)`)

// etbHeadManaValueAllows applies a "with mana value N or greater/less"
// rider in the trigger condition, which the exporter drops from the actor
// filter (Faramir, Steward of Gondor). True when there is no such rider or
// the actor filter already carries a structured mana-value test.
func etbHeadManaValueAllows(trig *gameast.Triggered, entering *Permanent) bool {
	if trig == nil || entering == nil || entering.Card == nil {
		return true
	}
	if a := trig.Trigger.Actor; a != nil && a.ManaValueOp != "" && a.ManaValue != nil {
		return true
	}
	m := etbHeadManaValueRE.FindStringSubmatch(etbTriggerHead(trig.Raw))
	if m == nil {
		return true
	}
	n, _ := strconv.Atoi(m[1])
	mv := manaCostOf(entering.Card)
	if m[2] == "greater" {
		return mv >= n
	}
	return mv <= n
}
