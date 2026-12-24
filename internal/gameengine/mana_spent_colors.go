package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Colours of mana spent to cast a spell (#1260).
//
// "If {B} was spent to cast this spell" / "if {R}{R} was spent to cast it"
// (Torrent of Souls, the Shadowmoor/Eventide hybrids, the Elemental
// Incarnations, the Mythos cycle) ask which colours paid for the spell. The
// engine kept only a total (gs.LastCastManaSpent), so these gates were
// either assumed true (the reanimate half of Torrent always fired) or
// failed closed (Vibrance's ETBs never fired).
//
// The record is taken from the typed pool: what left each bucket between
// the start of payment and the moment the spell goes on the stack. Mana of
// any colour spent from the "any" bucket is kept as a wildcard: the engine
// never picked a colour for it, and the player would have picked the one
// that counts, so it may stand in for any one missing colour pip.

const manaSpentMetaKey = "mana_spent_colors"

// manaSpentFlagPrefix keys the record on an entered permanent's Flags
// ("mana_spent_W" ...), plus manaSpentRecordedFlag to tell "nothing of that
// colour was spent" from "no record" (a permanent that was not cast).
const (
	manaSpentFlagPrefix   = "mana_spent_"
	manaSpentRecordedFlag = "mana_spent_recorded"
)

var manaSpentBuckets = []string{"W", "U", "B", "R", "G", "C", "any"}

// snapshotPool copies the seat's typed pool (including restricted mana) at
// the start of a payment.
func snapshotPool(seat *Seat) ColoredManaPool {
	if seat == nil {
		return ColoredManaPool{}
	}
	p := *EnsureTypedPool(seat)
	p.Restricted = append([]RestrictedMana(nil), p.Restricted...)
	return p
}

func restrictedByColor(p ColoredManaPool) map[string]int {
	out := map[string]int{}
	for _, r := range p.Restricted {
		c := strings.ToUpper(r.Color)
		if c == "" {
			c = "any"
		}
		out[c] += r.Amount
	}
	return out
}

// manaSpentSince is what left the seat's pool since `before`, per colour.
func manaSpentSince(before ColoredManaPool, seat *Seat) map[string]int {
	after := snapshotPool(seat)
	out := poolSpendBreakdown(before, after)
	rb, ra := restrictedByColor(before), restrictedByColor(after)
	for c, n := range rb {
		if d := n - ra[c]; d > 0 {
			out[c] += d
		}
	}
	return out
}

// stampManaSpent records the colours on the spell's StackItem.
func stampManaSpent(item *StackItem, spent map[string]int) {
	if item == nil {
		return
	}
	if item.CostMeta == nil {
		item.CostMeta = map[string]interface{}{}
	}
	rec := map[string]int{}
	for k, v := range spent {
		if v > 0 {
			rec[k] = v
		}
	}
	item.CostMeta[manaSpentMetaKey] = rec
}

func itemManaSpent(item *StackItem) (map[string]int, bool) {
	if item == nil || item.CostMeta == nil {
		return nil, false
	}
	rec, ok := item.CostMeta[manaSpentMetaKey].(map[string]int)
	return rec, ok
}

// MirrorManaSpentToPermanent copies the record onto the permanent a spell
// becomes, so its "when this enters, if {R} was spent to cast it" triggers
// can read it. No-op for copies and uncast permanents (no record).
func MirrorManaSpentToPermanent(item *StackItem, perm *Permanent) {
	rec, ok := itemManaSpent(item)
	if !ok || perm == nil {
		return
	}
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	perm.Flags[manaSpentRecordedFlag] = 1
	for _, b := range manaSpentBuckets {
		if n := rec[b]; n > 0 {
			perm.Flags[manaSpentFlagPrefix+b] = n
		}
	}
}

// manaSpentFor finds the record for the object `src` stands for: the
// resolving spell itself (instants/sorceries resolve through a transient
// permanent), else the permanent's mirrored flags.
func manaSpentFor(gs *GameState, src *Permanent) (map[string]int, bool) {
	if item := currentResolvingSpell(gs, src); item != nil {
		if rec, ok := itemManaSpent(item); ok {
			return rec, true
		}
	}
	if src == nil || src.Flags == nil || src.Flags[manaSpentRecordedFlag] == 0 {
		return nil, false
	}
	rec := map[string]int{}
	for _, b := range manaSpentBuckets {
		if n := src.Flags[manaSpentFlagPrefix+b]; n > 0 {
			rec[b] = n
		}
	}
	return rec, true
}

// colorsSpentSatisfied: every required pip is covered by mana of that
// colour, with "any" mana standing in for missing pips.
func colorsSpentSatisfied(rec, need map[string]int) bool {
	deficit := 0
	for c, n := range need {
		if have := rec[c]; have < n {
			deficit += n - have
		}
	}
	return deficit <= rec["any"]
}

// spentColorsRE matches the condition text: "{w}{u} was spent to cast this
// spell", "{r} was spent to cast it", "{g}{g} was spent to cast ~". The
// leading "if " is optional.
var spentColorsRE = regexp.MustCompile(`^(?:if\s+)?((?:\{[wubrgc]\})+)\s+was\s+spent\s+to\s+cast\s+(?:it|this spell|this creature|this permanent|~)\s*[.,]?$`)

var spentPipRE = regexp.MustCompile(`\{([wubrgc])\}`)

// parseSpentColors reads the required pips off a condition clause.
func parseSpentColors(text string) (map[string]int, bool) {
	m := spentColorsRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(text)))
	if m == nil {
		return nil, false
	}
	need := map[string]int{}
	for _, p := range spentPipRE.FindAllStringSubmatch(m[1], -1) {
		need[strings.ToUpper(p[1])]++
	}
	return need, len(need) > 0
}

// spentColorsAllow evaluates a parsed requirement for `src`. decided is
// false when there is no record to answer from (the caller keeps its old
// behaviour).
func spentColorsAllow(gs *GameState, src *Permanent, need map[string]int) (allow, decided bool) {
	rec, ok := manaSpentFor(gs, src)
	if !ok {
		return false, false
	}
	return colorsSpentSatisfied(rec, need), true
}

// spentColorsTailCondition reads an if_intervening_tail condition argument
// that asks about spent colours: a colored_mana_spent_check Modification
// (args ["R"]) or the raw clause "{w}{u} was spent to cast this spell".
func spentColorsTailCondition(arg interface{}) (map[string]int, bool) {
	if s, ok := arg.(string); ok {
		return parseSpentColors(s)
	}
	kind, args, ok := modShape(arg)
	if !ok || kind != "colored_mana_spent_check" || len(args) == 0 {
		return nil, false
	}
	need := map[string]int{}
	for _, a := range args {
		s, _ := a.(string)
		for _, ch := range strings.ToUpper(strings.Trim(s, "{} ")) {
			if strings.ContainsRune("WUBRGC", ch) {
				need[string(ch)]++
			}
		}
	}
	return need, len(need) > 0
}

// trailingSpentClauseRE splits "<effect> if {b} was spent to cast this
// spell" (Torrent of Souls, Repel Intruders, Batwing Brume): one effect
// gated by one trailing condition.
var trailingSpentClauseRE = regexp.MustCompile(`^(.*\S)\s+if\s+((?:\{[wubrgc]\})+)\s+was\s+spent\s+to\s+cast\s+this\s+spell\.?$`)

// trailingSpentCondition returns the requirement of a raw spell sentence
// whose ONLY condition is one trailing "if {X} was spent to cast this
// spell". Sentences with two conditions ("... if {R} was spent ... and ...
// if {G} was spent") or an "or" ("if it's a creature or if ...") are left
// alone: one gate cannot express them.
func trailingSpentCondition(raw string) (map[string]int, bool) {
	low := strings.ToLower(strings.TrimSpace(raw))
	if strings.Count(low, "was spent") != 1 {
		return nil, false
	}
	m := trailingSpentClauseRE.FindStringSubmatch(low)
	if m == nil || strings.HasSuffix(m[1], " or") {
		return nil, false
	}
	return parseSpentColors(m[2] + " was spent to cast this spell")
}

// colorsSpentCondKind is the structured Condition for "if {X}{Y} was spent
// to cast it": Args are the required colour letters, one per pip.
const colorsSpentCondKind = "colors_spent"

func spentCondition(need map[string]int) *gameast.Condition {
	var args []interface{}
	for _, c := range []string{"W", "U", "B", "R", "G", "C"} {
		for i := 0; i < need[c]; i++ {
			args = append(args, c)
		}
	}
	return &gameast.Condition{Kind: colorsSpentCondKind, Args: args}
}

func needFromCondition(c *gameast.Condition) map[string]int {
	need := map[string]int{}
	if c == nil {
		return need
	}
	for _, a := range c.Args {
		if s, ok := a.(string); ok && s != "" {
			need[strings.ToUpper(s)]++
		}
	}
	return need
}

// evalColorsSpent answers a colors_spent condition. No record (a permanent
// that was not cast, a copy) means no mana was spent, so the answer is no.
func evalColorsSpent(gs *GameState, src *Permanent, c *gameast.Condition) bool {
	allow, decided := spentColorsAllow(gs, src, needFromCondition(c))
	return decided && allow
}

// gateSpentClause wraps a spell sentence that ends in one "if {X} was
// spent to cast this spell" (Torrent of Souls, Repel Intruders, Batwing
// Brume) in that condition. A residual-text body also loses the clause, so
// the text resolver sees just the effect.
func gateSpentClause(eff gameast.Effect, raw string) gameast.Effect {
	need, ok := trailingSpentCondition(raw)
	if !ok || eff == nil {
		return eff
	}
	if me, ok := eff.(*gameast.ModificationEffect); ok && me != nil && me.ModKind == "parsed_effect_residual" && len(me.Args) > 0 {
		if s, ok := me.Args[0].(string); ok {
			if m := trailingSpentClauseRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(s))); m != nil {
				args := append([]interface{}{m[1]}, me.Args[1:]...)
				eff = &gameast.ModificationEffect{ModKind: me.ModKind, Args: args}
			}
		}
	}
	return &gameast.Conditional{Condition: spentCondition(need), Body: eff}
}

// ctpControlsBuffRE: "creatures target player controls get +2/+0 and gain
// haste until end of turn" (Torrent of Souls' ctp_controls_buff, exported
// with empty args).
var ctpControlsBuffRE = regexp.MustCompile(`^creatures target player controls get ([+-]\d+)/([+-]\d+)(?: and gain ([a-z ,]+?))? until end of turn`)

// ctpControlsBuffEffect builds the pump from the raw sentence. The target
// player is the caster: the buff only helps its controller's creatures,
// so that is the choice a player makes.
func ctpControlsBuffEffect(raw string) gameast.Effect {
	m := ctpControlsBuffRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(raw)))
	if m == nil {
		return nil
	}
	pow, _ := strconv.Atoi(strings.TrimPrefix(m[1], "+"))
	tough, _ := strconv.Atoi(strings.TrimPrefix(m[2], "+"))
	items := []gameast.Effect{&gameast.ModificationEffect{ModKind: "anthem", Args: []interface{}{pow, tough}}}
	if m[3] != "" {
		var kws []interface{}
		for _, k := range strings.FieldsFunc(strings.ReplaceAll(m[3], " and ", ","), func(r rune) bool { return r == ',' }) {
			if k = strings.TrimSpace(k); k != "" {
				kws = append(kws, k)
			}
		}
		if len(kws) > 0 {
			items = append(items, &gameast.ModificationEffect{ModKind: "creatures_gain_keyword_eot", Args: kws})
		}
	}
	if len(items) == 1 {
		return items[0]
	}
	return &gameast.Sequence{Items: items}
}
