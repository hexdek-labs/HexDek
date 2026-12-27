package gameengine

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Mob Rule was two <per-card:…> placeholders with no handler (it did
// nothing). astload placeholder_sentences.go now rebuilds a "Choose one —"
// spell whose modes are understood sentences (placeholderModal) and reads
// "Gain control of all creatures with power 4 or greater / 3 or less until
// end of turn" as a mass until-end-of-turn steal (which untaps and hastes
// what it takes). 4 seats; verbatim prod row; bounded by a deadline.

func mobRuleCast(t *testing.T, oppBoards [][2]int) (*GameState, [][]*Permanent, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(mobRuleRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Mob Rule")
	if ast == nil {
		t.Fatal("no AST for Mob Rule")
	}
	gs := NewGameState(4, rand.New(rand.NewSource(1919)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	perms := make([][]*Permanent, 4)
	for i := range gs.Seats {
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
		if i == 0 {
			continue
		}
		land := addBattlefield(gs, i, "Opponent Mountain", 0, 0, "land", "basic", "mountain")
		land.Owner, land.Card.Owner = i, i
		for _, pt := range oppBoards {
			p := addBattlefield(gs, i, "Opponent Creature", pt[0], pt[1], "creature")
			p.Owner, p.Card.Owner = i, i
			p.Tapped = true
			perms[i] = append(perms[i], p)
		}
	}
	mine := addBattlefield(gs, 0, "My Giant", 6, 6, "creature")
	card := &Card{Name: "Mob Rule", AST: ast, Owner: 0, Types: []string{"sorcery"}, CMC: 6}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "any", 8, "test")
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := CastSpell(gs, 0, card, nil); err != nil {
			t.Errorf("cast: %v", err)
			return
		}
		DrainStack(gs)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Mob Rule did not finish resolving in 10s")
	}
	return gs, perms, mine
}

func TestPlaceholderModal_MobRuleAST(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(mobRuleRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Mob Rule")
	if len(ast.Abilities) != 1 {
		t.Fatalf("%d abilities, want 1 modal spell body", len(ast.Abilities))
	}
	st, _ := ast.Abilities[0].(*gameast.Static)
	if st == nil || st.Modification == nil || len(st.Modification.Args) != 1 {
		t.Fatalf("not a typed spell body: %#v", ast.Abilities[0])
	}
	ch, _ := st.Modification.Args[0].(*gameast.Choice)
	if ch == nil || len(ch.Options) != 2 {
		t.Fatalf("not a two-mode Choice: %#v", st.Modification.Args[0])
	}
	want := []string{"power>=4", "power<=3"}
	for i, opt := range ch.Options {
		gc, _ := opt.(*gameast.GainControl)
		if gc == nil || gc.Target.Quantifier != "all" || gc.Duration != "until_end_of_turn" ||
			len(gc.Target.Extra) != 1 || gc.Target.Extra[0] != want[i] {
			t.Errorf("mode %d: %#v, want an until-end-of-turn steal of all creatures with %s", i+1, opt, want[i])
		}
	}
}

// Opponents each have a tapped 5/5 and a tapped 2/2. Whichever mode the
// caster picks, it takes every creature of that mode and nothing else
// (not the other size, not a land), untapped and able to attack.
func TestPlaceholderModal_MobRuleStealsOneSizeClass(t *testing.T) {
	gs, perms, mine := mobRuleCast(t, [][2]int{{5, 5}, {2, 2}})
	if mine.Controller != 0 {
		t.Errorf("the caster lost its own creature")
	}
	bigs, smalls := 0, 0
	for i := 1; i < 4; i++ {
		for _, p := range perms[i] {
			if p.Controller != 0 {
				continue
			}
			if p.Tapped || p.SummoningSick {
				t.Errorf("a stolen %d/%d is tapped=%v sick=%v, want untapped and able to attack", p.Card.BasePower, p.Card.BaseToughness, p.Tapped, p.SummoningSick)
			}
			if p.Card.BasePower >= 4 {
				bigs++
			} else {
				smalls++
			}
		}
		for _, p := range gs.Seats[0].Battlefield {
			if p.IsLand() {
				t.Errorf("the caster took a land")
			}
		}
	}
	if !((bigs == 3 && smalls == 0) || (bigs == 0 && smalls == 3)) {
		t.Errorf("stole %d creatures with power >= 4 and %d with power <= 3; want all of one mode and none of the other", bigs, smalls)
	}
}

// A mass steal with no matching creature takes nothing: the single-target
// "steal any opponent permanent" fallback must not fire (it took a land).
func TestPlaceholderModal_MobRuleEmptyModeStealsNothing(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(mobRuleRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Mob Rule")
	st, _ := ast.Abilities[0].(*gameast.Static)
	if st == nil || st.Modification == nil || len(st.Modification.Args) == 0 {
		t.Fatal("Mob Rule has no modal spell body")
	}
	ch, _ := st.Modification.Args[0].(*gameast.Choice)
	if ch == nil || len(ch.Options) == 0 {
		t.Fatal("Mob Rule has no modes")
	}
	gs := NewGameState(4, rand.New(rand.NewSource(1920)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := 1; i < 4; i++ {
		land := addBattlefield(gs, i, "Opponent Mountain", 0, 0, "land", "basic", "mountain")
		land.Owner, land.Card.Owner = i, i
		p := addBattlefield(gs, i, "Opponent Bear", 2, 2, "creature")
		p.Owner, p.Card.Owner = i, i
	}
	src := addBattlefield(gs, 0, "Mob Rule", 0, 0, "sorcery")
	ResolveEffect(gs, src, ch.Options[0]) // power 4 or greater: none
	for i := 1; i < 4; i++ {
		if n := len(gs.Seats[i].Battlefield); n != 2 {
			t.Errorf("seat %d has %d permanents left, want 2 (nothing matched power >= 4)", i, n)
		}
	}
}

const mobRuleRow = `
{"name": "Mob Rule", "oracle_text": "Choose one —\n• Gain control of all creatures with power 4 or greater until end of turn. Untap those creatures. They gain haste until end of turn.\n• Gain control of all creatures with power 3 or less until end of turn. Untap those creatures. They gain haste until end of turn.", "type_line": "Sorcery", "mana_cost": "{4}{R}{R}", "cmc": 6.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Mob Rule", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["mob_rule_choose_power_4_plus_steal"], "layer": null}, "raw": "<per-card:mob_rule_choose_power_4_plus_steal>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["mob_rule_choose_power_3_or_less_steal"], "layer": null}, "raw": "<per-card:mob_rule_choose_power_3_or_less_steal>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
