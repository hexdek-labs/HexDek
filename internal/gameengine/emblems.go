package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// emblems.go — planeswalker emblems (CR 114).
//
// "You get an emblem with '…'" parses to Modification{emblem_typed,
// [text]}. It had no resolve case: every ultimate that made an emblem
// flagged a parser_gap and the emblem never existed (Tezzeret, Cruel
// Captain 19,424 · Elspeth, Sun's Champion 13,228 · Jace, Vryn's Prodigy
// 11,464 · Professor Dellian Fel 10,507 · Lukka 8,509 · Kaito 7,125 ·
// Chandra, Torch of Defiance 6,100 · Chandra, Spark Hunter 5,736 ·
// Tezzeret, Betrayer of Flesh 5,537 … live observations).
//
// An emblem (CR 114.1) lives in the command zone, has only the abilities
// in its text, and can't be removed. gs.Emblems records each one. The
// emblem text is matched against the shapes the engine can execute:
//
//   - static anthems / keyword grants ("creatures you control get +2/+2
//     and have flying", "ninjas you control get +1/+1", "lands you control
//     have indestructible") → §613 continuous effects with no source
//     permanent, so nothing ever unregisters them (emblems are permanent);
//   - triggered abilities on spell cast / life gain / permanent ETB /
//     artifact tapped / beginning of combat → dispatched from
//     FireCardTrigger alongside the per_card handlers.
//
// Unrecognised emblem text still creates the emblem (it exists per the
// rules) but keeps reporting the parser gap so the census sees it.

// Emblem is one emblem in a player's command zone.
type Emblem struct {
	Owner  int
	Source string // the planeswalker that created it
	Text   string // lowercase emblem text
}

var (
	reEmblemAnthem    = regexp.MustCompile(`^(creatures|(\w+)s) you control get \+(\d+)/\+(\d+)(?: and have ([a-z ,]+))?$`)
	reEmblemHaveKw    = regexp.MustCompile(`^(creatures|lands|artifacts, creatures, enchantments, and lands) you control have ([a-z ,]+)$`)
	reEmblemCastDmg   = regexp.MustCompile(`^whenever you cast (a|a noncreature) spell, this emblem deals (\d+) damage to any target$`)
	reEmblemCastMill  = regexp.MustCompile(`^whenever you cast a spell, target opponent mills (\w+) cards$`)
	reEmblemArtifactD = regexp.MustCompile(`^whenever an artifact you control enters, this emblem deals (\d+) damage to any target$`)
)

// emblemTextSupported reports whether the engine executes this emblem text.
func emblemTextSupported(t string) bool {
	switch {
	case reEmblemAnthem.MatchString(t), reEmblemHaveKw.MatchString(t),
		reEmblemCastDmg.MatchString(t), reEmblemCastMill.MatchString(t),
		reEmblemArtifactD.MatchString(t):
		return true
	}
	switch t {
	case "whenever you cast a spell, exile target permanent",
		"whenever you gain life, target opponent loses that much life",
		"whenever a creature you control enters, it deals damage equal to its power to any target",
		"whenever an artifact you control becomes tapped, draw a card":
		return true
	}
	if strings.HasPrefix(t, "at the beginning of combat on your turn, put three +1/+1 counters on target artifact you control") {
		return true
	}
	if t == "you have no maximum hand size" {
		return true
	}
	_, ok := parseEmblemGenericTrigger(t)
	return ok
}

func normalizeEmblemText(raw string) string {
	t := strings.ToLower(strings.TrimSpace(raw))
	t = strings.Trim(t, "\"'. ")
	return t
}

// CreateEmblem gives `owner` an emblem with the given text and applies its
// static abilities. Returns whether the text is one the engine executes.
func CreateEmblem(gs *GameState, owner int, source, raw string) bool {
	if gs == nil || owner < 0 || owner >= len(gs.Seats) {
		return false
	}
	text := normalizeEmblemText(raw)
	em := &Emblem{Owner: owner, Source: source, Text: text}
	gs.Emblems = append(gs.Emblems, em)
	registerEmblemStatics(gs, em)
	if text == "you have no maximum hand size" && gs.Seats[owner] != nil {
		// Read by seatHasNoMaxHandSize (Reliquary Tower convention).
		if gs.Seats[owner].Flags == nil {
			gs.Seats[owner].Flags = map[string]int{}
		}
		gs.Seats[owner].Flags["no_max_hand_size"]++
	}
	gs.LogEvent(Event{
		Kind:   "emblem_created",
		Seat:   owner,
		Source: source,
		Details: map[string]interface{}{
			"text": text,
			"rule": "114.1",
		},
	})
	return emblemTextSupported(text)
}

func emblemKeywords(list string) []string {
	var kws []string
	list = strings.ReplaceAll(list, " and ", ",")
	for _, part := range strings.Split(list, ",") {
		if kw := strings.TrimSpace(part); grantableKeywordVocab[kw] {
			kws = append(kws, kw)
		}
	}
	return kws
}

func registerEmblemStatics(gs *GameState, em *Emblem) {
	owner := em.Owner
	ts := gs.NextTimestamp()
	if m := reEmblemAnthem.FindStringSubmatch(em.Text); m != nil {
		pow, _ := strconv.Atoi(m[3])
		tough, _ := strconv.Atoi(m[4])
		sub := m[2] // "" for "creatures"
		match := func(perm *Permanent, chars *Characteristics) bool {
			if perm == nil || perm.Controller != owner || !charsHaveType(chars.Types, "creature") {
				return false
			}
			return sub == "" || effectiveHasSubtype(perm, chars, sub)
		}
		gs.RegisterContinuousEffect(&ContinuousEffect{
			Layer: LayerPT, Sublayer: "c", Timestamp: ts,
			SourceCardName: em.Source + " emblem", ControllerSeat: owner,
			Predicate: func(_ *GameState, t *Permanent) bool { return t != nil && t.Controller == owner },
			ApplyFn: func(_ *GameState, perm *Permanent, chars *Characteristics) {
				if match(perm, chars) {
					chars.Power += pow
					chars.Toughness += tough
				}
			},
		})
		for _, kw := range emblemKeywords(m[5]) {
			kw := kw
			gs.RegisterContinuousEffect(&ContinuousEffect{
				Layer: LayerAbility, Timestamp: ts,
				SourceCardName: em.Source + " emblem", ControllerSeat: owner,
				Predicate: func(_ *GameState, t *Permanent) bool { return t != nil && t.Controller == owner },
				ApplyFn: func(_ *GameState, perm *Permanent, chars *Characteristics) {
					if match(perm, chars) {
						addKeywordOnce(chars, kw)
					}
				},
			})
		}
		return
	}
	if m := reEmblemHaveKw.FindStringSubmatch(em.Text); m != nil {
		types := map[string][]string{
			"creatures": {"creature"},
			"lands":     {"land"},
			"artifacts, creatures, enchantments, and lands": {"artifact", "creature", "enchantment", "land"},
		}[m[1]]
		for _, kw := range emblemKeywords(m[2]) {
			kw := kw
			gs.RegisterContinuousEffect(&ContinuousEffect{
				Layer: LayerAbility, Timestamp: ts,
				SourceCardName: em.Source + " emblem", ControllerSeat: owner,
				Predicate: func(_ *GameState, t *Permanent) bool { return t != nil && t.Controller == owner },
				ApplyFn: func(_ *GameState, _ *Permanent, chars *Characteristics) {
					for _, ty := range types {
						if charsHaveType(chars.Types, ty) {
							addKeywordOnce(chars, kw)
							return
						}
					}
				},
			})
		}
	}
}

func addKeywordOnce(chars *Characteristics, kw string) {
	for _, k := range chars.Keywords {
		if strings.EqualFold(k, kw) {
			return
		}
	}
	chars.Keywords = append(chars.Keywords, kw)
}

// fireEmblemTriggers runs every emblem's triggered ability that matches a
// FireCardTrigger event. Called from FireCardTrigger.
func fireEmblemTriggers(gs *GameState, event string, ctx map[string]interface{}) {
	if gs == nil || len(gs.Emblems) == 0 {
		return
	}
	for _, em := range append([]*Emblem(nil), gs.Emblems...) {
		if gs.CheckEnd() {
			return
		}
		if em == nil || em.Owner < 0 || em.Owner >= len(gs.Seats) || gs.Seats[em.Owner] == nil || gs.Seats[em.Owner].Lost {
			continue
		}
		runEmblemTrigger(gs, em, event, ctx)
	}
}

func emblemCtxInt(ctx map[string]interface{}, key string) (int, bool) {
	v, ok := ctx[key].(int)
	return v, ok
}

func runEmblemTrigger(gs *GameState, em *Emblem, event string, ctx map[string]interface{}) {
	owner := em.Owner
	name := em.Source + " emblem"
	if g, ok := parseEmblemGenericTrigger(em.Text); ok {
		runEmblemGenericTrigger(gs, em, g, event, ctx)
		return
	}
	switch event {
	case "spell_cast":
		caster, ok := emblemCtxInt(ctx, "caster_seat")
		if !ok || caster != owner {
			return
		}
		card, _ := ctx["card"].(*Card)
		if m := reEmblemCastDmg.FindStringSubmatch(em.Text); m != nil {
			if m[1] == "a noncreature" && cardHasType(card, "creature") {
				return
			}
			n, _ := strconv.Atoi(m[2])
			if opp := lowestLifeOpponent(gs, owner); opp >= 0 {
				DealDamage(gs, opp, n, name)
			}
			return
		}
		if m := reEmblemCastMill.FindStringSubmatch(em.Text); m != nil {
			n := wordToCount(m[1])
			if n == 0 {
				n, _ = strconv.Atoi(m[1])
			}
			if opp := lowestLifeOpponent(gs, owner); opp >= 0 {
				MillBatch(gs, []int{opp}, n, nil)
			}
			return
		}
		if em.Text == "whenever you cast a spell, exile target permanent" {
			var best *Permanent
			for _, opp := range gs.Opponents(owner) {
				for _, p := range gs.Seats[opp].Battlefield {
					if p != nil && p.Card != nil && CanBeTargetedBy(gs, p, owner) &&
						(best == nil || ManaCostOf(p.Card) > ManaCostOf(best.Card)) {
						best = p
					}
				}
			}
			if best != nil {
				ExilePermanent(gs, best, nil)
			}
		}
	case "life_gained":
		seat, ok := emblemCtxInt(ctx, "seat")
		amount, _ := emblemCtxInt(ctx, "amount")
		if !ok || seat != owner || amount <= 0 || em.Text != "whenever you gain life, target opponent loses that much life" {
			return
		}
		if opp := lowestLifeOpponent(gs, owner); opp >= 0 {
			LoseLife(gs, opp, amount, name)
		}
	case "permanent_etb":
		perm, _ := ctx["perm"].(*Permanent)
		if perm == nil || perm.Controller != owner {
			return
		}
		if em.Text == "whenever a creature you control enters, it deals damage equal to its power to any target" && gs.IsCreatureOf(perm) {
			if p := gs.PowerOf(perm); p > 0 {
				if opp := lowestLifeOpponent(gs, owner); opp >= 0 {
					DealDamage(gs, opp, p, perm.Card.DisplayName())
				}
			}
			return
		}
		if m := reEmblemArtifactD.FindStringSubmatch(em.Text); m != nil && perm.IsArtifact() {
			n, _ := strconv.Atoi(m[1])
			if opp := lowestLifeOpponent(gs, owner); opp >= 0 {
				DealDamage(gs, opp, n, name)
			}
		}
	case "tap_event":
		perm, _ := ctx["perm"].(*Permanent)
		if perm == nil || perm.Controller != owner || !perm.IsArtifact() ||
			em.Text != "whenever an artifact you control becomes tapped, draw a card" {
			return
		}
		DrawN(gs, owner, 1, nil)
	case "combat_begin":
		active, ok := emblemCtxInt(ctx, "active_seat")
		if !ok || active != owner ||
			!strings.HasPrefix(em.Text, "at the beginning of combat on your turn, put three +1/+1 counters on target artifact you control") {
			return
		}
		var best *Permanent
		for _, p := range gs.Seats[owner].Battlefield {
			if p != nil && p.IsArtifact() && (best == nil || ManaCostOf(p.Card) > ManaCostOf(best.Card)) {
				best = p
			}
		}
		if best == nil {
			return
		}
		if !gs.IsCreatureOf(best) {
			// "If it's not a creature, it becomes a 0/0 Robot artifact
			// creature" — permanently, so the counters keep it alive.
			best.Card.Types = append(best.Card.Types, "creature", "robot")
			best.Card.BasePower, best.Card.BaseToughness = 0, 0
		}
		PutCountersTriggered(gs, best, "+1/+1", 3, nil)
		gs.InvalidateCharacteristicsCache()
	}
}
