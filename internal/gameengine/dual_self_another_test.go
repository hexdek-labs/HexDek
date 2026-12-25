package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Whenever this creature or another <X> dies / enters" exports as the
// bucket events self_and_another / self_and, which were aliased to
// {etb, attack}: the trigger fired when the bearer entered and whenever it
// attacked, and never for its real event (Darksteel Splicer, #1468;
// Midnight Entourage, Vengeful Dead, Sethron and ~75 more). Rows are
// verbatim prod ast_dataset.jsonl entries.
const dualSelfRows = `
{"name": "Midnight Entourage", "oracle_text": "Other Aetherborn you control get +1/+1.\nWhenever this creature or another Aetherborn you control dies, you draw a card and you lose 1 life.", "type_line": "Creature — Aetherborn Rogue", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Midnight Entourage", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "other_yours_anthem", "args": [1, 1], "layer": null}, "raw": "other aetherborn you control get +1/+1"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_and_another", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["aetherborn you control dies, you draw a card and you lose 1 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature or another aetherborn you control dies, you draw a card and you lose 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Vengeful Dead", "oracle_text": "Whenever this creature or another Zombie dies, each opponent loses 1 life.", "type_line": "Creature — Zombie", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Vengeful Dead", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_and_another", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["zombie dies, each opponent loses 1 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature or another zombie dies, each opponent loses 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Darksteel Splicer", "oracle_text": "Whenever this creature or another nontoken Phyrexian you control enters, create X 3/3 colorless Phyrexian Golem artifact creature tokens, where X is the number of opponents you have.\nGolems you control have indestructible.", "type_line": "Creature — Phyrexian Artificer", "mana_cost": "{6}{W}", "cmc": 7.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Darksteel Splicer", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_and_another", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["nontoken phyrexian you control enters, create x 3/3 colorless phyrexian golem artifact creature tokens, where x is the number of opponents you have"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature or another nontoken phyrexian you control enters, create x 3/3 colorless phyrexian golem artifact creature tokens, where x is the number of opponents you have"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["golems you control have indestructible"], "layer": null}, "raw": "golems you control have indestructible"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sethron, Hurloon General", "oracle_text": "Whenever Sethron or another nontoken Minotaur you control enters, create a 2/3 red Minotaur creature token.\n{2}{B/R}: Minotaurs you control get +1/+0 and gain menace and haste until end of turn. ({B/R} can be paid with either {B} or {R}.)", "type_line": "Legendary Creature — Minotaur Warrior", "mana_cost": "{3}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Sethron, Hurloon General", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_and", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["another nontoken minotaur you control enters, create a 2/3 red minotaur creature token"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ or another nontoken minotaur you control enters, create a 2/3 red minotaur creature token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b/r}", "generic": 0, "color": ["B", "R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["minotaurs you control get +1/+0 and gain menace and haste until end of turn"], "layer": null}, "timing_restriction": null, "raw": "{2}{b/r}: minotaurs you control get +1/+0 and gain menace and haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Splinter, the Mentor", "oracle_text": "Menace\nWhenever Splinter or another nontoken creature you control leaves the battlefield, create a Mutagen token.\nPartner—Character select (You can have two commanders if both have this ability.)", "type_line": "Legendary Creature — Mutant Ninja Rat", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Splinter, the Mentor", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_and", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["another nontoken creature you control leaves the battlefield, create a mutagen token"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ or another nontoken creature you control leaves the battlefield, create a mutagen token"}, {"__ast_type__": "Keyword", "name": "partner-character", "args": [], "raw": "partner-character select"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func dualSelfAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(dualSelfRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func dualSelfGame(t *testing.T, seats int) *GameState {
	t.Helper()
	gs := NewGameState(seats, rand.New(rand.NewSource(11)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for s := 0; s < seats; s++ {
		for i := 0; i < 10; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Library Card", Owner: s})
		}
	}
	return gs
}

func dualSelfEnter(gs *GameState, p *Permanent) {
	FirePermanentETBTriggers(gs, p)
	DrainStack(gs)
}

func TestDualSelf_MidnightEntourageDiesNotEnters(t *testing.T) {
	gs := dualSelfGame(t, 2)
	ent := addBattlefieldWithAST(gs, 0, "Midnight Entourage", 3, 2, dualSelfAST(t, "Midnight Entourage"), "creature", "aetherborn", "rogue")
	hand := len(gs.Seats[0].Hand)
	dualSelfEnter(gs, ent)
	fireAttackTriggers(gs, 0, []*Permanent{ent})
	DrainStack(gs)
	if got := len(gs.Seats[0].Hand) - hand; got != 0 {
		t.Fatalf("Midnight Entourage drew %d entering and attacking, want 0", got)
	}

	other := addBattlefield(gs, 0, "Other Aetherborn", 1, 1, "creature", "aetherborn")
	DestroyPermanent(gs, other, nil)
	DrainStack(gs)
	if got := len(gs.Seats[0].Hand) - hand; got != 1 || gs.Seats[0].Life != 19 {
		t.Fatalf("another aetherborn you control died: drew %d, life %d; want 1 card and 19 life", got, gs.Seats[0].Life)
	}

	theirs := addBattlefield(gs, 1, "Their Aetherborn", 1, 1, "creature", "aetherborn")
	DestroyPermanent(gs, theirs, nil)
	DrainStack(gs)
	if got := len(gs.Seats[0].Hand) - hand; got != 1 {
		t.Fatalf("an opponent's aetherborn dying drew a card (%d total)", got)
	}

	DestroyPermanent(gs, ent, nil)
	DrainStack(gs)
	if got := len(gs.Seats[0].Hand) - hand; got != 2 {
		t.Fatalf("Midnight Entourage dying drew %d in total, want 2", got)
	}
}

func TestDualSelf_VengefulDeadAnyZombie(t *testing.T) {
	gs := dualSelfGame(t, 3)
	vd := addBattlefieldWithAST(gs, 0, "Vengeful Dead", 3, 2, dualSelfAST(t, "Vengeful Dead"), "creature", "zombie")
	dualSelfEnter(gs, vd)
	if gs.Seats[1].Life != 20 {
		t.Fatalf("Vengeful Dead's trigger fired on its own entry (life %d)", gs.Seats[1].Life)
	}
	z := addBattlefield(gs, 2, "Opposing Zombie", 2, 2, "creature", "zombie")
	DestroyPermanent(gs, z, nil)
	DrainStack(gs)
	if gs.Seats[1].Life != 19 || gs.Seats[2].Life != 19 {
		t.Fatalf("a Zombie died: opponents at %d/%d, want 19/19", gs.Seats[1].Life, gs.Seats[2].Life)
	}
	h := addBattlefield(gs, 2, "Opposing Human", 2, 2, "creature", "human")
	DestroyPermanent(gs, h, nil)
	DrainStack(gs)
	if gs.Seats[1].Life != 19 {
		t.Fatalf("a non-Zombie died and Vengeful Dead triggered (life %d)", gs.Seats[1].Life)
	}
}

func dualSelfGolems(gs *GameState) int {
	n := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() && cardHasType(p.Card, "golem") {
			n++
		}
	}
	return n
}

func TestDualSelf_DarksteelSplicerSelfAndAnotherPhyrexian(t *testing.T) {
	gs := dualSelfGame(t, 4)
	sp := addBattlefieldWithAST(gs, 0, "Darksteel Splicer", 3, 3, dualSelfAST(t, "Darksteel Splicer"), "creature", "phyrexian", "artificer")
	dualSelfEnter(gs, sp)
	if got := dualSelfGolems(gs); got != 3 {
		t.Fatalf("Darksteel Splicer entering made %d Golems with three opponents, want 3", got)
	}
	fireAttackTriggers(gs, 0, []*Permanent{sp})
	DrainStack(gs)
	if got := dualSelfGolems(gs); got != 3 {
		t.Fatalf("Darksteel Splicer attacking made Golems (%d total)", got)
	}
	ph := addBattlefield(gs, 0, "Phyrexian Ally", 2, 2, "creature", "phyrexian")
	dualSelfEnter(gs, ph)
	if got := dualSelfGolems(gs); got != 6 {
		t.Fatalf("another nontoken Phyrexian entering: %d Golems in total, want 6", got)
	}
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature", "bear")
	dualSelfEnter(gs, bear)
	if got := dualSelfGolems(gs); got != 6 {
		t.Fatalf("a non-Phyrexian entering made Golems (%d total)", got)
	}
}

func TestDualSelf_SethronAnotherNontokenMinotaur(t *testing.T) {
	gs := dualSelfGame(t, 2)
	se := addBattlefieldWithAST(gs, 0, "Sethron, Hurloon General", 3, 3, dualSelfAST(t, "Sethron, Hurloon General"), "creature", "minotaur", "warrior", "legendary")
	dualSelfEnter(gs, se)
	minos := func() int {
		n := 0
		for _, p := range gs.Seats[0].Battlefield {
			if p.IsToken() && cardHasType(p.Card, "minotaur") {
				n++
			}
		}
		return n
	}
	if got := minos(); got != 1 {
		t.Fatalf("Sethron entering made %d Minotaur tokens, want 1", got)
	}
	m := addBattlefield(gs, 0, "Another Minotaur", 2, 3, "creature", "minotaur")
	dualSelfEnter(gs, m)
	if got := minos(); got != 2 {
		t.Fatalf("another nontoken Minotaur entering: %d Minotaur tokens, want 2", got)
	}
}

func TestDualSelf_SplinterLeavesIsQuietOnEntry(t *testing.T) {
	gs := dualSelfGame(t, 2)
	sp := addBattlefieldWithAST(gs, 0, "Splinter, the Mentor", 2, 3, dualSelfAST(t, "Splinter, the Mentor"), "creature", "rat", "legendary")
	before := len(gs.Seats[0].Battlefield)
	dualSelfEnter(gs, sp)
	fireAttackTriggers(gs, 0, []*Permanent{sp})
	DrainStack(gs)
	if got := len(gs.Seats[0].Battlefield); got != before {
		t.Fatalf("Splinter's leaves-the-battlefield trigger made a token on entry/attack (%d permanents, want %d)", got, before)
	}
}
