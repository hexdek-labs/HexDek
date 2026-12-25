package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape review r2 (P2): "another X enters" / "whenever an artifact enters"
// triggers fired off the bearer's OWN entry and never off the permanents
// they watch. Each case puts a watcher on the battlefield the way a real
// game does (FirePermanentETBTriggers), then enters other permanents, and
// counts the watcher's "gain 1 life" resolutions.

func subjectWatcherCard(name string, types []string, event, raw string) *Card {
	return &Card{
		Name: name, Owner: 0, Types: types, BasePower: 1, BaseToughness: 1,
		AST: &gameast.CardAST{Name: name, Abilities: []gameast.Ability{
			&gameast.Triggered{
				Trigger: gameast.Trigger{Event: event},
				Effect: &gameast.GainLife{
					Amount: gameast.NumberOrRef{IsInt: true, Int: 1},
					Target: gameast.Filter{Base: "self"},
				},
				Raw: raw,
			},
		}},
	}
}

func subjectEnter(gs *GameState, seat int, c *Card) *Permanent {
	c.Owner = seat
	p := &Permanent{
		Card: c, Controller: seat, Owner: seat,
		Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{},
	}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	FirePermanentETBTriggers(gs, p)
	for i := 0; i < 50 && len(gs.Stack) > 0; i++ {
		ResolveStackTop(gs)
	}
	return p
}

func subjectGame() *GameState {
	gs := NewGameState(2, rand.New(rand.NewSource(7)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for _, s := range gs.Seats {
		s.Life = 20
	}
	return gs
}

func TestETBSubjectScope_WatcherOwnEntryAndOthers(t *testing.T) {
	cases := []struct {
		name          string
		watcherTypes  []string
		event, raw    string
		wantSelf      int // life gained when the watcher itself enters
		otherSeat     int
		otherTypes    []string
		wantFromOther int // life gained when the other permanent enters
	}{
		// --- the reviewer's cards: must NOT see their own entry ---
		{"essence warden: another creature, any controller", []string{"creature"},
			"another_creature_enters", "whenever another creature enters, you gain 1 life",
			0, 1, []string{"creature"}, 1},
		{"binding mummy: another zombie you control", []string{"creature", "zombie"},
			"another_subtype_enters", "whenever another zombie you control enters, you may tap target artifact or creature",
			0, 0, []string{"creature", "zombie"}, 1},
		{"binding mummy ignores an opponent's zombie", []string{"creature", "zombie"},
			"another_subtype_enters", "whenever another zombie you control enters, you may tap target artifact or creature",
			0, 1, []string{"creature", "zombie"}, 0},
		{"leonin elder: an artifact enters (watcher is not an artifact)", []string{"creature"},
			"artifact_etb", "whenever an artifact enters, you may gain 1 life",
			0, 1, []string{"artifact"}, 1},
		{"leonin elder ignores a non-artifact", []string{"creature"},
			"artifact_etb", "whenever an artifact enters, you may gain 1 life",
			0, 1, []string{"creature"}, 0},
		{"a dies-wording aliased to etb never fires on entry", []string{"enchantment"},
			"nontoken_ally_event", "whenever a nontoken creature you control dies, draw a card",
			0, 0, []string{"creature"}, 0},
		{"opponent-only wording", []string{"creature"},
			"opp_creature_event", "whenever a creature an opponent controls enters, you gain 1 life",
			0, 1, []string{"creature"}, 1},
		{"opponent-only wording ignores your own creature", []string{"creature"},
			"opp_creature_event", "whenever a creature an opponent controls enters, you gain 1 life",
			0, 0, []string{"creature"}, 0},
		{"another creature you control: not an opponent's", []string{"creature"},
			"another_typed_enters", "whenever another creature you control enters, you gain 1 life",
			0, 1, []string{"creature"}, 0},
		{"another creature you control: yes for yours", []string{"creature"},
			"another_typed_enters", "whenever another creature you control enters, you gain 1 life",
			0, 0, []string{"creature"}, 1},

		// --- legitimate self-triggers keep firing ---
		{"when this creature enters", []string{"creature"},
			"etb", "when this creature enters, you gain 1 life",
			1, 0, []string{"creature"}, 0},
		{"when ~ enters", []string{"creature"},
			"etb", "when ~ enters, you gain 1 life",
			1, 0, []string{"creature"}, 0},
		{"whenever a creature you control enters (on a creature) sees itself and others", []string{"creature"},
			"tribe_you_control_etb", "whenever a creature you control enters, you gain 1 life",
			1, 0, []string{"creature"}, 1},
		{"whenever a creature enters (on a creature) sees itself and any creature", []string{"creature"},
			"creature_etb_any", "whenever a creature enters, you gain 1 life",
			1, 1, []string{"creature"}, 1},
		{"whenever a creature you control enters (on an enchantment) does not see itself", []string{"enchantment"},
			"tribe_you_control_etb", "whenever a creature you control enters, you gain 1 life",
			0, 0, []string{"creature"}, 1},
		{"a graveyard-only ability never fires on the battlefield", []string{"creature", "spirit"},
			"tribe_you_control_etb", "whenever a spirit you control enters, you may pay {2}{w}. if you do, return this card from your graveyard to the battlefield",
			0, 0, []string{"creature", "spirit"}, 0},
		{"whenever this creature or another creature you control enters", []string{"creature"},
			"etb_or_another", "whenever this creature or another creature you control enters, you gain 1 life",
			1, 0, []string{"creature"}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gs := subjectGame()
			w := subjectWatcherCard("Watcher", tc.watcherTypes, tc.event, tc.raw)
			subjectEnter(gs, 0, w)
			if got := gs.Seats[0].Life - 20; got != tc.wantSelf {
				t.Fatalf("watcher's own entry: gained %d, want %d", got, tc.wantSelf)
			}
			before := gs.Seats[0].Life
			subjectEnter(gs, tc.otherSeat, &Card{Name: "Other", Types: tc.otherTypes, BasePower: 1, BaseToughness: 1})
			if got := gs.Seats[0].Life - before; got != tc.wantFromOther {
				t.Fatalf("other permanent entering: gained %d, want %d", got, tc.wantFromOther)
			}
		})
	}
}

// The cast path (resolvePermanentSpellETB) shares the self gate.
func TestETBSubjectScope_CastEssenceWardenDoesNotSeeItself(t *testing.T) {
	gs := subjectGame()
	seat := gs.Seats[0]
	w := subjectWatcherCard("Essence Warden", []string{"creature"},
		"another_creature_enters", "whenever another creature enters, you gain 1 life")
	w.CMC, w.ManaCostString = 1, "{G}"
	seat.Hand = []*Card{w}
	AddMana(gs, seat, "G", 1, "Forest")
	if err := CastSpell(gs, 0, w, nil); err != nil {
		t.Fatalf("cast failed: %v", err)
	}
	DrainStack(gs)
	if seat.Life != 20 {
		t.Fatalf("Essence Warden gained %d life off its own entry", seat.Life-20)
	}
}

// Purphoros below devotion 5 is not a creature, so it entering must not
// trigger "whenever a creature you control enters" (Impact Tremors, tape
// g104 #1313) or "another creature you control" (Molten Gatekeeper, g105
// #783).
func TestETBSubjectScope_NonCreatureGodDoesNotTriggerCreatureWatchers(t *testing.T) {
	for _, tc := range []struct{ event, raw string }{
		{"tribe_you_control_etb", "whenever a creature you control enters, this enchantment deals 1 damage to each opponent"},
		{"another_typed_enters", "whenever another creature you control enters, this creature deals 1 damage to each opponent"},
	} {
		gs := subjectGame()
		subjectEnter(gs, 0, subjectWatcherCard("Watcher", []string{"enchantment"}, tc.event, tc.raw))
		god := &Card{
			Name: "Test God", Types: []string{"legendary", "enchantment", "creature", "god"},
			TypeLine: "Legendary Enchantment Creature — God", ManaCostString: "{3}{R}",
			BasePower: 6, BaseToughness: 5, Colors: []string{"R"},
			AST: &gameast.CardAST{Name: "Test God", Abilities: []gameast.Ability{
				&gameast.Static{Modification: &gameast.Modification{
					ModKind: "devotion_gated_not_creature",
					Args:    []interface{}{[]interface{}{"red"}, "five"},
				}, Raw: "as long as your devotion to red is less than five, ~ isn't a creature"},
			}},
		}
		subjectEnter(gs, 0, god)
		if gs.Seats[0].Life != 20 {
			t.Fatalf("%s: non-creature god entering triggered the watcher (life %d)", tc.event, gs.Seats[0].Life)
		}
	}
}

func TestETBSubjectFromRaw_Classification(t *testing.T) {
	cases := []struct {
		raw  string
		kind etbSubjectKind
		who  string
		excl bool
	}{
		{"when this creature enters, draw a card", etbSubjSelf, "", false},
		{"when wan shi tong enters, scry 2", etbSubjSelf, "", false},
		{"whenever another creature enters, you gain 1 life", etbSubjObserver, "any", true},
		{"whenever a land enters under an opponent's control, ~ deals 2 damage", etbSubjObserver, "opp", false},
		{"whenever one or more other creatures you control enter, draw a card", etbSubjObserver, "you", true},
		{"whenever a nontoken creature you control dies, draw a card", etbSubjNotEnter, "", false},
		// Dual self + ally: an observer spec flagged dualSelf (the self walk fires on the bearer's own entry).
		{"whenever this creature or another creature you control enters, scry 1", etbSubjObserver, "you", true},
		{"landfall — whenever a land you control enters, you gain 1 life", etbSubjObserver, "you", false},
	}
	for _, tc := range cases {
		s := etbSubjectFromRaw(tc.raw, "Wan Shi Tong, Librarian")
		if s.kind != tc.kind || (tc.kind == etbSubjObserver && (s.who != tc.who || s.excludesSelf != tc.excl)) {
			t.Errorf("%q: got kind=%d who=%q excl=%v", tc.raw, s.kind, s.who, s.excludesSelf)
		}
	}
}
