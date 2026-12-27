package gameengine

import (
	"regexp"
	"strings"
	"sync"

	"github.com/hexdek/hexdek/internal/gameast"
)

// percard_trigger_scope.go — does a per_card trigger handler's printed
// ability trigger on THIS event at all?
//
// Per-card OnTrigger handlers listen on global events ("upkeep",
// "creature_attacks", "spell_cast", "permanent_etb") and check "is this
// mine?" inside the handler body. The trigger bridge pushes the handler
// onto the stack BEFORE that body runs, so a "your upkeep" card put a
// trigger on the stack in every player's upkeep that then resolved doing
// nothing (tape review r2 P1: The One Ring 21 phantom triggers in one
// game, Rafiq 44, Coram 45; issue #1277 for the cast family). Whether an
// ability triggers is decided when the event happens (CR 603.2), not when
// it resolves.
//
// The printed trigger condition still says whose event it watches. This
// file reads it from the card's ability text and answers one question:
// can a handler on this event be skipped because the event belongs to the
// wrong player? It answers yes only when EVERY trigger condition on the
// card that could match the event is scoped to the same side (all "your
// upkeep", or all "an opponent casts"). Anything else — no matching
// condition found, a mixed card, unparsed text, a per-card placeholder —
// keeps the historical push, so a handler implementing an effect the text
// does not show is never silenced.

type perCardScope uint8

// perCardScope is a set of requirements every matching trigger condition
// on the card shares. Zero means "push as before".
const (
	perCardScopeUnknown perCardScope = 0
	perCardScopeYou     perCardScope = 1 << 0 // only the controller's events
	perCardScopeOpp     perCardScope = 1 << 1 // only opponents' events
	// The bearer itself is the subject ("whenever ~ attacks", "when ~
	// dies"): another creature's event never triggers it (#1465: Coram
	// and Sin triggered once per attacking creature).
	perCardScopeSelf perCardScope = 1 << 2
	// "Attacks alone" (CR 506.5): only when the attacker was the only
	// creature declared (#1465: Rafiq on multi-creature attacks).
	perCardScopeAlone perCardScope = 1 << 3
	// "Equipped creature attacks": only the creature it is attached to.
	perCardScopeEquipped perCardScope = 1 << 4
	// "Whenever you attack" triggers once per declaration, but the
	// per_card event fires once per attacking creature: only the first
	// declared attacker's event triggers it (#1465: Varina).
	perCardScopeOncePerAttack perCardScope = 1 << 5
)

const perCardScopeSeatMask = perCardScopeYou | perCardScopeOpp

type perCardScopeKey struct {
	ast   *gameast.CardAST
	event string
}

var perCardScopeMemo sync.Map // perCardScopeKey -> perCardScope

// perCardScopeEventClass maps a per-card event to the ctx key naming the
// seat whose event it is, and the trigger-text family that can match it.
func perCardScopeEventClass(event string) (seatKey, family string) {
	switch event {
	case "upkeep", "upkeep_controller":
		return "active_seat", "phase:upkeep"
	case "draw_step":
		return "active_seat", "phase:draw step"
	case "end_step":
		return "active_seat", "phase:end step"
	case "combat_begin":
		return "active_seat", "phase:combat"
	case "creature_attacks", "attack":
		return "attacker_seat", "attack"
	case "combat_damage_player", "deals_combat_damage":
		return "source_seat", "combat damage"
	case "spell_cast", "creature_spell_cast", "noncreature_spell_cast",
		"instant_or_sorcery_cast", "spell_cast_by_opponent":
		return "caster_seat", "cast"
	case "permanent_etb", "nonland_permanent_etb":
		return "controller_seat", "enter"
	case "die", "dies", "creature_dies":
		return "controller_seat", "die"
	case "player_would_draw":
		return "draw_seat", "draw"
	case "card_drawn":
		return "drawer_seat", "draw"
	case "card_discarded":
		return "discarder_seat", "discard"
	case "artifact_sacrificed", "creature_sacrificed", "permanent_sacrificed", "food_sacrificed":
		// The sacrificed permanent's controller is the one who sacrificed it.
		return "controller_seat", "sacrifice"
	}
	return "", ""
}

// PerCardTriggerOutOfScope reports whether a per-card trigger handler on
// perm should NOT be put on the stack for this event, because the card's
// printed trigger conditions for the event all belong to the other side
// of the table. Conservative: false whenever in doubt.
func PerCardTriggerOutOfScope(gs *GameState, perm *Permanent, event string, ctx map[string]interface{}) bool {
	if gs == nil || perm == nil || ctx == nil {
		return false
	}
	// A Saga's chapter abilities trigger only on its own lore counters:
	// another player's Saga getting a lore counter put S3's Urza's Saga
	// chapter handler on the stack (tape r16 g1503 #163, #250).
	if event == "lore_counter_added" {
		p, ok := ctx["perm"].(*Permanent)
		return ok && p != perm
	}
	if perm.Card == nil || perm.Card.AST == nil {
		return false
	}
	seatKey, family := perCardScopeEventClass(event)
	if seatKey == "" {
		return false
	}
	seat, ok := ctx[seatKey].(int)
	if !ok {
		return false
	}
	// "Whenever ANOTHER creature you control enters" never triggers off
	// the bearer's own entry (Purphoros, tape g103 #1692).
	if family == "enter" {
		ent, _ := ctx["perm"].(*Permanent)
		if ent == perm && perCardEnterExcludesSelf(perm.Card) {
			return true
		}
		// "Whenever a land you control enters" never triggers off a
		// creature, nor "another creature" off a land (#1465: Tireless
		// Tracker, Purphoros on fetchlands).
		if ent != nil && perCardEnterTypeMismatch(gs, perm, ent) {
			return true
		}
		if ent != nil && perCardChosenTypeMismatch(gs, perm, family, ent) {
			return true
		}
		// "Whenever a nontoken creature you control enters" never
		// triggers off a token (lane 30: Lonis, Preston, The Great Henge,
		// Anafenza, Kin-Tree Spirit put a do-nothing trigger on the stack
		// for every token, the tape r17 Guardian Project shape).
		if ent != nil && perCardSubjectMismatch(perm, family, ent) {
			return true
		}
	}
	scope := perCardEventScope(perm.Card, event, family)
	switch scope & perCardScopeSeatMask {
	case perCardScopeYou:
		if seat != perm.Controller {
			return true
		}
	case perCardScopeOpp:
		if seat == perm.Controller {
			return true
		}
	}
	switch family {
	case "phase:upkeep", "phase:draw step", "phase:end step", "phase:combat":
		// "At the beginning of your upkeep, if an opponent is the
		// monarch, ..." — a false intervening if means the ability does
		// not trigger (CR 603.4; #1465: Queen Marchesa).
		if perCardPhaseInterveningIfFalse(gs, perm, family) {
			return true
		}
	case "attack":
		atk, _ := ctx["attacker_perm"].(*Permanent)
		if atk == nil {
			return false
		}
		if scope&perCardScopeSelf != 0 && atk != perm {
			return true
		}
		if perCardChosenTypeMismatch(gs, perm, family, atk) {
			return true
		}
		if scope&perCardScopeEquipped != 0 && perm.AttachedTo != nil && atk != perm.AttachedTo {
			return true
		}
		if scope&perCardScopeAlone != 0 && !attacksAlone(gs, atk) {
			return true
		}
		if scope&perCardScopeOncePerAttack != 0 && atk.WasDeclaredAttacker() && firstDeclaredAttacker(gs, atk.Controller) != atk {
			return true
		}
	case "cast":
		if perCardCastSubjectMismatch(gs, perm, ctx) {
			return true
		}
	case "combat damage":
		// "Whenever ~ deals combat damage to a player" (Varchild) and
		// "whenever equipped creature deals ..." (Sword of Feast and
		// Famine): only the bearer's / the equipped creature's damage
		// triggers it, and an unattached Equipment never triggers (tape
		// r11 g1002: the Sword triggered on other players' creatures
		// while unequipped, Varchild on every attacker).
		src, _ := ctx["source_perm"].(*Permanent)
		if src == nil {
			return false
		}
		if scope&perCardScopeSelf != 0 && src != perm {
			return true
		}
		if scope&perCardScopeEquipped != 0 && (perm.AttachedTo == nil || src != perm.AttachedTo) {
			return true
		}
	case "die":
		dying, _ := ctx["perm"].(*Permanent)
		if dying != nil && scope&perCardScopeSelf != 0 && dying != perm {
			return true
		}
		// "Whenever equipped creature dies": the Equipment was unattached
		// as the creature left (detachAll), so look back at what it was
		// attached to (CR 603.10a; #1465 r5: Skullclamp on every death).
		if dying != nil && scope&perCardScopeEquipped != 0 && dying != perm.AttachedTo && dying != perm.DetachedFrom {
			return true
		}
		if dying != nil && perCardSubjectMismatch(perm, family, dying) {
			return true
		}
	case "sacrifice":
		if sacd, _ := ctx["perm"].(*Permanent); sacd != nil && perCardSubjectMismatch(perm, family, sacd) {
			return true
		}
	}
	return false
}

// perCardSubjectMismatch reports whether every die / sacrifice trigger
// condition on perm's card names an object subj isn't: "another black
// creature you control dies" (Teysa, Orzhov Scion fired for white
// creatures and herself), "you sacrifice a Clue" (Tireless Tracker fired
// for its own sacrifice; tape r9 g802, g804). The subject phrase is read
// with the enters-subject parser (etbSubjectFromRaw), which knows types,
// colours, subtypes, token/nontoken, legendary, "another" and the
// controller clause. A condition it can't read keeps the push.
func perCardSubjectMismatch(perm *Permanent, family string, subj *Permanent) bool {
	if perm == nil || perm.Card == nil || subj == nil || subj.Card == nil || len(subj.Card.Types) == 0 {
		return false
	}
	texts, ok := perCardScopeTexts(perm.Card)
	if !ok {
		return false
	}
	name := strings.ToLower(perm.Card.DisplayName())
	short := name
	if i := strings.IndexByte(short, ','); i > 0 {
		short = short[:i]
	}
	found := 0
	for _, t := range texts {
		for _, cond := range triggerConditions(t) {
			if _, matches := classifyCondition(cond, family, name, short); !matches {
				continue
			}
			subject, ok := strings.CutPrefix(cond, "whenever ")
			if !ok {
				if subject, ok = strings.CutPrefix(cond, "when "); !ok {
					return false
				}
			}
			var filter string
			switch family {
			case "die":
				f, ok := strings.CutSuffix(subject, " dies")
				if !ok {
					return false
				}
				filter = f
			case "enter":
				i := strings.Index(subject, " enter")
				if i < 0 {
					return false
				}
				filter = subject[:i]
			case "sacrifice":
				f, ok := strings.CutPrefix(subject, "you sacrifice ")
				if !ok {
					return false
				}
				filter = f + " you control"
			default:
				return false
			}
			if !subjectFilterWordsKnown(filter) {
				return false
			}
			spec := etbSubjectFromRaw("whenever "+filter+" enters", perm.Card.DisplayName())
			if spec.kind != etbSubjObserver {
				return false
			}
			if spec.dualSelf && subj == perm {
				return false // "~ or another creature you control dies"
			}
			if spec.excludesSelf && subj == perm {
				found++
				continue
			}
			m, ok := spec.matches(subj)
			if !ok || m {
				return false
			}
			found++
		}
	}
	return found > 0
}

// attacksAlone reports whether atk was the only creature its controller
// declared as an attacker this combat (CR 506.5). Creatures put onto the
// battlefield attacking were never declared and don't count.
func attacksAlone(gs *GameState, atk *Permanent) bool {
	if !atk.WasDeclaredAttacker() || atk.Controller < 0 || atk.Controller >= len(gs.Seats) || gs.Seats[atk.Controller] == nil {
		return false
	}
	n := 0
	for _, p := range gs.Seats[atk.Controller].Battlefield {
		if p != nil && p.WasDeclaredAttacker() {
			n++
		}
	}
	return n == 1
}

// firstDeclaredAttacker returns the first creature (battlefield order) seat
// declared as an attacker this combat.
func firstDeclaredAttacker(gs *GameState, seat int) *Permanent {
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return nil
	}
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.WasDeclaredAttacker() {
			return p
		}
	}
	return nil
}

// perCardEnterTypes are the card types an "enters" trigger subject can
// name ("a land you control", "another creature", "an artifact or
// creature").
var perCardEnterTypes = []string{"creature", "land", "artifact", "enchantment", "planeswalker", "battle"}

// perCardEnterCond is one "enters" trigger condition's subject: the
// bearer itself, or a permanent of one of types (any type when nil).
type perCardEnterCond struct {
	self     bool
	types    []string
	subtypes []string // "another Zombie you control": singular spellings
}

// perCardEnterSubtypeRE is a subject naming one creature subtype:
// "another zombie you control", "a goblin", "one or more other elves".
var perCardEnterSubtypeRE = regexp.MustCompile(`^(?:a|an|another|one or more|one or more other) ([a-z]+)(?: you control| an opponent controls)?$`)

// perCardEnterNotSubtype are nouns that subject pattern can carry that are
// not creature subtypes.
var perCardEnterNotSubtype = map[string]bool{
	"permanent": true, "permanents": true, "token": true, "tokens": true, "nontoken": true,
	"card": true, "cards": true, "player": true, "opponent": true, "spell": true,
}

var perCardEnterCondMemo sync.Map // *gameast.CardAST -> []perCardEnterCond (nil = unknown)

// perCardEnterTypeMismatch reports whether no "enters" trigger condition
// on perm's card can match ent: each one names the bearer itself (and ent
// is something else) or card types ent does not have. Any condition with
// no card type ("a permanent", "an Elf", "a token") keeps the trigger.
func perCardEnterTypeMismatch(gs *GameState, perm, ent *Permanent) bool {
	conds := perCardEnterConds(perm.Card)
	if len(conds) == 0 {
		return false
	}
	for _, c := range conds {
		if c.self {
			if ent == perm {
				return false
			}
			continue
		}
		if len(c.subtypes) > 0 {
			chars := GetEffectiveCharacteristics(gs, ent)
			for _, st := range c.subtypes {
				if charsHaveSubtype(chars, st) || cardHasCreatureType(ent.Card, st) || hasSubtypeWord(ent, chars, st) {
					return false
				}
			}
			continue
		}
		if len(c.types) == 0 {
			return false
		}
		for _, ty := range c.types {
			if ent.hasType(ty) || (ty == "enchantment" && ent.IsEnchantment()) {
				return false
			}
		}
	}
	return true
}

func perCardEnterConds(card *Card) []perCardEnterCond {
	if v, ok := perCardEnterCondMemo.Load(card.AST); ok {
		return v.([]perCardEnterCond)
	}
	var out []perCardEnterCond
	texts, ok := perCardScopeTexts(card)
	if ok {
		name := strings.ToLower(card.DisplayName())
		short := name
		if i := strings.IndexByte(short, ','); i > 0 {
			short = short[:i]
		}
	scan:
		for _, t := range texts {
			for _, cond := range triggerConditions(t) {
				subject := strings.TrimPrefix(strings.TrimPrefix(cond, "whenever "), "when ")
				i := strings.Index(subject, " enter")
				if subject == cond || i < 0 {
					continue
				}
				head := subject[:i]
				if perCardSelfOnly(head, name, short) {
					out = append(out, perCardEnterCond{self: true})
					continue
				}
				var types []string
				for _, w := range strings.Fields(head) {
					w = strings.TrimSuffix(w, "s")
					for _, ty := range perCardEnterTypes {
						if w == ty {
							types = append(types, ty)
						}
					}
				}
				if len(types) == 0 {
					if m := perCardEnterSubtypeRE.FindStringSubmatch(head); m != nil && !perCardEnterNotSubtype[m[1]] {
						out = append(out, perCardEnterCond{subtypes: singularCandidates(m[1])})
						continue
					}
					out = nil // an untyped subject: can't rule anything out
					break scan
				}
				out = append(out, perCardEnterCond{types: types})
			}
		}
	}
	perCardEnterCondMemo.Store(card.AST, out)
	return out
}

// perCardSelfOnly reports whether a trigger subject names the bearer and
// nothing else ("~ enters or attacks" yes; "~ or another creature you
// control attacks" no).
func perCardSelfOnly(subject, name, short string) bool {
	if !perCardSelfRef(subject, name, short) {
		return false
	}
	for _, other := range []string{" or another", " or other", " or a ", " or an ", " or one ", " and/or ", "another "} {
		if strings.Contains(subject, other) {
			return false
		}
	}
	return true
}

// perCardSelfRef reports whether a trigger subject names the bearer.
func perCardSelfRef(subject, name, short string) bool {
	return strings.HasPrefix(subject, "~") || strings.HasPrefix(subject, "this ") ||
		(name != "" && strings.HasPrefix(subject, name)) ||
		(len(short) >= 3 && strings.HasPrefix(subject, short+" ")) || subject == short
}

// perCardEnterExcludesSelf reports whether every "enters" trigger
// condition on the card is an "another …" / "other …" wording.
func perCardEnterExcludesSelf(card *Card) bool {
	key := perCardScopeKey{ast: card.AST, event: "\x00enter-excludes-self"}
	if v, ok := perCardScopeMemo.Load(key); ok {
		return v.(perCardScope) == perCardScopeYou
	}
	texts, ok := perCardScopeTexts(card)
	found, excl := 0, 0
	if ok {
		for _, t := range texts {
			for _, cond := range triggerConditions(t) {
				subject := strings.TrimPrefix(strings.TrimPrefix(cond, "whenever "), "when ")
				if subject == cond || !strings.Contains(subject, " enter") {
					continue
				}
				found++
				if strings.HasPrefix(subject, "another ") || strings.HasPrefix(subject, "one or more other ") ||
					strings.HasPrefix(subject, "other ") {
					excl++
				}
			}
		}
	}
	res := perCardScopeUnknown
	if ok && found > 0 && excl == found {
		res = perCardScopeYou
	}
	perCardScopeMemo.Store(key, res)
	return res == perCardScopeYou
}

func perCardEventScope(card *Card, event, family string) perCardScope {
	key := perCardScopeKey{ast: card.AST, event: event}
	if v, ok := perCardScopeMemo.Load(key); ok {
		return v.(perCardScope)
	}
	s := computePerCardEventScope(card, family)
	perCardScopeMemo.Store(key, s)
	return s
}

// perCardScopeTexts returns the lowercased text of every ability on the
// card; ok=false when the text is not trustworthy (parse errors, a
// per-card placeholder).
func perCardScopeTexts(card *Card) ([]string, bool) {
	texts, ok := perCardASTTexts(card)
	if !ok && card.AST.OracleText != "" {
		return perCardOracleTexts(card.AST.OracleText), true
	}
	return texts, ok
}

// perCardOracleTexts splits printed oracle text into lowercased ability
// lines with reminder text removed (a keyword's reminder — "Exalted
// (Whenever a creature you control attacks alone, ...)" — is the
// engine's keyword, not a per_card trigger).
func perCardOracleTexts(oracle string) []string {
	var out []string
	for _, line := range strings.Split(strings.ToLower(oracle), "\n") {
		var b strings.Builder
		depth := 0
		for _, r := range line {
			switch {
			case r == '(':
				depth++
			case r == ')' && depth > 0:
				depth--
			case depth == 0:
				b.WriteRune(r)
			}
		}
		if t := strings.TrimSpace(b.String()); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func perCardASTTexts(card *Card) ([]string, bool) {
	ast := card.AST
	if len(ast.ParseErrors) > 0 {
		return nil, false
	}
	var texts []string
	for _, ab := range ast.Abilities {
		raw := ""
		switch a := ab.(type) {
		case *gameast.Triggered:
			raw = a.Raw
		case *gameast.Static:
			raw = a.Raw
			if a.Modification != nil && a.Modification.ModKind == "custom" {
				return nil, false
			}
		case *gameast.Activated:
			raw = a.Raw
		case *gameast.Keyword:
			// Cumulative upkeep is "at the beginning of your upkeep".
			if strings.HasPrefix(strings.ToLower(a.Name), "cumulative upkeep") {
				raw = "at the beginning of your upkeep, cumulative upkeep"
			}
		}
		raw = strings.ToLower(strings.TrimSpace(raw))
		if strings.HasPrefix(raw, "<") {
			// "<per-card:…>" / "<long-tail:…>": the real text is not here.
			return nil, false
		}
		if raw != "" {
			texts = append(texts, raw)
		}
	}
	return texts, true
}

func computePerCardEventScope(card *Card, family string) perCardScope {
	texts, ok := perCardScopeTexts(card)
	if !ok {
		return perCardScopeUnknown
	}
	name := strings.ToLower(card.DisplayName())
	short := name
	if i := strings.IndexByte(short, ','); i > 0 {
		short = short[:i]
	}
	found, you, opp := 0, 0, 0
	shared := perCardScopeSelf | perCardScopeAlone | perCardScopeEquipped | perCardScopeOncePerAttack
	for _, t := range texts {
		for _, cond := range triggerConditions(t) {
			s, matches := classifyCondition(cond, family, name, short)
			if !matches {
				continue
			}
			found++
			switch s & perCardScopeSeatMask {
			case perCardScopeYou:
				you++
			case perCardScopeOpp:
				opp++
			default:
				return perCardScopeUnknown
			}
			shared &= s
		}
	}
	switch {
	case found == 0:
		return perCardScopeUnknown
	case you == found:
		return perCardScopeYou | shared
	case opp == found:
		return perCardScopeOpp | shared
	}
	return perCardScopeUnknown
}

// triggerConditions returns every trigger condition ("at the beginning of
// …", "whenever …", "when …" up to the next comma) in one ability's text,
// including ones quoted inside a granted ability.
func triggerConditions(t string) []string {
	var out []string
	for _, lead := range []string{"at the beginning of ", "whenever ", "when "} {
		rest := t
		for {
			i := strings.Index(rest, lead)
			if i < 0 {
				break
			}
			c := rest[i:]
			if j := strings.IndexAny(c, ",."); j >= 0 {
				c = c[:j]
			}
			out = append(out, c)
			rest = rest[i+len(lead):]
		}
	}
	return out
}

// classifyCondition reports whether cond can match the event family, and
// if so whose event it watches.
func classifyCondition(cond, family, name, short string) (perCardScope, bool) {
	selfRef := func(subject string) bool {
		return perCardSelfRef(subject, name, short)
	}
	if kw, ok := strings.CutPrefix(family, "phase:"); ok {
		rest, isPhase := strings.CutPrefix(cond, "at the beginning of ")
		if !isPhase || !strings.Contains(rest, kw) {
			return perCardScopeUnknown, false
		}
		switch {
		case strings.HasPrefix(rest, "your "), strings.Contains(rest, kw+" on your turn"):
			return perCardScopeYou, true
		case strings.HasPrefix(rest, "each opponent's "), strings.HasPrefix(rest, "each opponent’s "):
			return perCardScopeOpp, true
		}
		return perCardScopeUnknown, true
	}
	subject := ""
	switch {
	case strings.HasPrefix(cond, "whenever "):
		subject = cond[len("whenever "):]
	case strings.HasPrefix(cond, "when "):
		subject = cond[len("when "):]
	default:
		return perCardScopeUnknown, false
	}
	switch family {
	case "attack":
		if !strings.Contains(subject, "attack") {
			return perCardScopeUnknown, false
		}
		switch {
		case strings.Contains(subject, "attacks you") || strings.Contains(subject, "attack you"):
			return perCardScopeOpp, true
		case strings.Contains(subject, "opponent") || strings.Contains(subject, "a player") ||
			strings.Contains(subject, "enchanted") || strings.Contains(subject, "each player"):
			return perCardScopeUnknown, true
		case strings.HasPrefix(subject, "you attack") || strings.Contains(subject, "you control") ||
			selfRef(subject) || strings.HasPrefix(subject, "equipped creature"):
			s := perCardScopeYou
			if perCardSelfOnly(subject, name, short) {
				s |= perCardScopeSelf
			}
			if strings.HasPrefix(subject, "equipped creature") {
				s |= perCardScopeEquipped
			}
			if strings.Contains(subject, "attacks alone") {
				s |= perCardScopeAlone
			}
			if strings.HasPrefix(subject, "you attack") {
				s |= perCardScopeOncePerAttack
			}
			return s, true
		}
		return perCardScopeUnknown, true
	case "combat damage":
		head, ok := strings.CutSuffix(subject, " deals combat damage to a player")
		if !ok {
			if !strings.Contains(subject, "combat damage") {
				return perCardScopeUnknown, false
			}
			return perCardScopeUnknown, true
		}
		switch {
		case perCardSelfOnly(head, name, short):
			return perCardScopeYou | perCardScopeSelf, true
		case head == "equipped creature":
			return perCardScopeYou | perCardScopeEquipped, true
		}
		return perCardScopeUnknown, true
	case "die":
		if !strings.HasSuffix(subject, " dies") && !strings.HasSuffix(subject, " die") {
			return perCardScopeUnknown, false
		}
		switch {
		case strings.HasSuffix(subject, "an opponent controls dies") || strings.HasSuffix(subject, "your opponents control dies") ||
			strings.HasSuffix(subject, "your opponents control die") || strings.HasSuffix(subject, "you don't control dies"):
			return perCardScopeOpp, true
		case perCardSelfOnly(subject, name, short):
			return perCardScopeYou | perCardScopeSelf, true
		case subject == "equipped creature dies":
			return perCardScopeYou | perCardScopeEquipped, true
		case strings.HasSuffix(subject, " you control dies") || strings.HasSuffix(subject, " you control die"):
			return perCardScopeYou, true
		}
		return perCardScopeUnknown, true
	case "draw", "discard":
		verb := " draw"
		if family == "discard" {
			verb = " discard"
		}
		if !strings.Contains(" "+subject, verb) {
			return perCardScopeUnknown, false
		}
		switch {
		case strings.HasPrefix(subject, "you"+verb):
			return perCardScopeYou, true
		case strings.HasPrefix(subject, "an opponent"+verb), strings.HasPrefix(subject, "each opponent"+verb),
			strings.HasPrefix(subject, "one or more opponents"+verb):
			return perCardScopeOpp, true
		}
		return perCardScopeUnknown, true
	case "sacrifice":
		if !strings.Contains(" "+subject, " sacrifice") {
			return perCardScopeUnknown, false
		}
		switch {
		case strings.HasPrefix(subject, "you sacrifice"):
			return perCardScopeYou, true
		case strings.HasPrefix(subject, "an opponent sacrifices"), strings.HasPrefix(subject, "one or more opponents sacrifice"):
			return perCardScopeOpp, true
		}
		return perCardScopeUnknown, true
	case "cast":
		if !strings.Contains(subject, " cast") && !strings.HasPrefix(subject, "cast") {
			return perCardScopeUnknown, false
		}
		switch {
		case strings.HasPrefix(subject, "you cast"):
			return perCardScopeYou, true
		case strings.HasPrefix(subject, "an opponent casts"), strings.HasPrefix(subject, "each opponent casts"),
			strings.HasPrefix(subject, "one or more opponents cast"):
			return perCardScopeOpp, true
		}
		return perCardScopeUnknown, true
	case "enter":
		if !strings.Contains(subject, " enter") {
			return perCardScopeUnknown, false
		}
		switch {
		case strings.Contains(subject, "an opponent controls") || strings.Contains(subject, "an opponent's control") ||
			strings.Contains(subject, "an opponent’s control") || strings.Contains(subject, "opponents control"):
			return perCardScopeOpp, true
		case strings.Contains(subject, " or another") && !strings.Contains(subject, "you control"):
			return perCardScopeUnknown, true
		case strings.Contains(subject, "you control") || strings.Contains(subject, "under your control"):
			return perCardScopeYou, true
		case selfRef(subject) && !strings.Contains(subject, " or "):
			return perCardScopeYou, true
		}
		return perCardScopeUnknown, true
	}
	return perCardScopeUnknown, false
}

// perCardPhaseInterveningIfFalse reports whether every trigger condition
// on perm's card that matches this step carries an intervening "if" that
// is false right now. Any matching condition without one (or one the
// evaluator cannot answer) keeps the trigger.
func perCardPhaseInterveningIfFalse(gs *GameState, perm *Permanent, family string) bool {
	texts, ok := perCardScopeTexts(perm.Card)
	if !ok {
		return false
	}
	name := strings.ToLower(perm.Card.DisplayName())
	short := name
	if i := strings.IndexByte(short, ','); i > 0 {
		short = short[:i]
	}
	matching := 0
	for _, t := range texts {
		for _, cond := range triggerConditions(t) {
			if _, m := classifyCondition(cond, family, name, short); m {
				matching++
			}
		}
	}
	if matching == 0 {
		return false
	}
	falseIfs := 0
	for _, ab := range perm.Card.AST.Abilities {
		trig, ok := ab.(*gameast.Triggered)
		if !ok {
			trig = unwrapAbilityWordTriggered(ab)
		}
		if trig == nil {
			continue
		}
		raw := strings.ToLower(strings.TrimSpace(trig.Raw))
		m := 0
		for _, cond := range triggerConditions(raw) {
			if _, ok := classifyCondition(cond, family, name, short); ok {
				m++
			}
		}
		if m == 0 {
			continue
		}
		if m != 1 || !interveningIfFalseAtTrigger(gs, perm, trig) {
			return false
		}
		falseIfs++
	}
	return falseIfs == matching
}

// perCardChosenTypeMismatch reports whether every trigger condition on
// perm's card matching this family is about a creature "of the chosen
// type" and subj isn't one (tape r7 g606: Kindred Discovery, Artificer
// chosen, triggered for every creature entering or attacking). A card
// with no chosen type yet, or any matching condition without the
// rider, keeps the push.
func perCardChosenTypeMismatch(gs *GameState, perm *Permanent, family string, subj *Permanent) bool {
	ct := perm.ChosenCreatureType
	if ct == "" || subj == nil {
		return false
	}
	texts, ok := perCardScopeTexts(perm.Card)
	if !ok {
		return false
	}
	name := strings.ToLower(perm.Card.DisplayName())
	short := name
	if i := strings.IndexByte(short, ','); i > 0 {
		short = short[:i]
	}
	found := 0
	for _, t := range texts {
		for _, cond := range triggerConditions(t) {
			if _, matches := classifyCondition(cond, family, name, short); !matches {
				continue
			}
			if !strings.Contains(cond, " of the chosen type") {
				return false
			}
			found++
		}
	}
	return found > 0 && !PermanentIsCreatureType(gs, subj, ct)
}

// subjectFilterWordsKnown: every word of a die / sacrifice subject filter
// is one the enters-subject parser reads with full meaning (articles,
// "another"/"other", card types, colours, token/nontoken, legendary,
// non-<x>, the controller clause, one creature or artifact subtype). Any
// other word ("dealt damage by ~ this turn", "with power 2 or less") keeps
// the push.
func subjectFilterWordsKnown(filter string) bool {
	known := map[string]bool{
		"a": true, "an": true, "another": true, "other": true, "one": true, "or": true, "more": true,
		"you": true, "control": true, "token": true, "nontoken": true, "legendary": true,
		"creature": true, "creatures": true, "artifact": true, "artifacts": true, "enchantment": true,
		"enchantments": true, "land": true, "lands": true, "planeswalker": true, "permanent": true,
		"white": true, "blue": true, "black": true, "red": true, "green": true,
		"clue": true, "food": true, "treasure": true, "blood": true, "map": true,
		"equipment": true, "vehicle": true, "aura": true,
	}
	subtypes := 0
	for _, w := range strings.Fields(filter) {
		switch {
		case known[w]:
		case strings.HasPrefix(w, "non") && len(w) > 3:
		case isCreatureTypeWord(strings.TrimSuffix(w, "s")) || isCreatureTypeWord(w):
			subtypes++
		default:
			return false
		}
	}
	return subtypes <= 1
}
