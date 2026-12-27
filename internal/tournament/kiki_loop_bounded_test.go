package tournament

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// Stability: Kiki-Jiki, Mirror Breaker gets a real activated ability
// (astload placeholder_sentences.go). With Deceiver Exarch untapping it,
// the AI can loop it. A full AI-driven turn must finish in bounded time:
// the per-turn token-copy cap ends the game as a loop draw. 4 seats;
// verbatim prod ast_dataset.jsonl rows.
func TestKikiJikiExarchLoop_AITurnIsBounded(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(kikiLoopRows)))
	if err != nil {
		t.Fatal(err)
	}
	kiki, _ := c.Get("Kiki-Jiki, Mirror Breaker")
	exarch, _ := c.Get("Deceiver Exarch")
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(53)), nil)
	gs.Turn, gs.Active = 6, 0
	for i := range gs.Seats {
		gs.Seats[i].Hat = hat.NewYggdrasilHat(nil, 0)
		for j := 0; j < 10; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &gameengine.Card{Name: "Mountain", Types: []string{"basic", "land", "mountain"}, Owner: i})
		}
	}
	add := func(name string, ast *gameast.CardAST, pow, tou int, types ...string) {
		card := &gameengine.Card{Name: name, Owner: 0, Types: types, BasePower: pow, BaseToughness: tou, AST: ast}
		p := &gameengine.Permanent{Card: card, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	}
	add("Kiki-Jiki, Mirror Breaker", kiki, 2, 2, "legendary", "creature", "goblin", "shaman")
	add("Deceiver Exarch", exarch, 1, 4, "creature", "phyrexian", "cleric")
	done := make(chan struct{})
	go func() {
		defer close(done)
		TakeTurn(gs)
	}()
	select {
	case <-done:
	case <-time.After(90 * time.Second):
		t.Fatal("an AI turn with Kiki-Jiki + Deceiver Exarch did not finish in 90s")
	}
	t.Logf("permanents on seat 0: %d, ended=%d", len(gs.Seats[0].Battlefield), gs.Flags["ended"])
}

const kikiLoopRows = `
{"name": "Kiki-Jiki, Mirror Breaker", "oracle_text": "Haste\n{T}: Create a token that's a copy of target nonlegendary creature you control, except it has haste. Sacrifice it at the beginning of the next end step.", "type_line": "Legendary Creature — Goblin Shaman", "mana_cost": "{2}{R}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Kiki-Jiki, Mirror Breaker", "abilities": [{"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "Haste"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["kiki_jiki_mirror_breaker"], "layer": null}, "raw": "<per-card:kiki_jiki_mirror_breaker>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Deceiver Exarch", "oracle_text": "Flash (You may cast this spell any time you could cast an instant.)\nWhen this creature enters, choose one —\n• Untap target permanent you control.\n• Tap target permanent an opponent controls.", "type_line": "Creature — Phyrexian Cleric", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Deceiver Exarch", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": true, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "pick": 1, "or_more": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, choose one — • untap target permanent you control. ; • tap target permanent an opponent controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
