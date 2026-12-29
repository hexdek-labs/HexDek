package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/deckparser"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func twoSeatState() *gameengine.GameState {
	gs := gameengine.NewGameState(2, rand.New(rand.NewSource(1)), nil)
	gs.EventPolicy = gameengine.EventLogNone
	gs.Turn, gs.Phase, gs.Step = 3, "main", "precombat_main"
	return gs
}

// Each frame carries the board as it stood right after that event.
func TestRecorder_BoardSnapshotPerEvent(t *testing.T) {
	gs := twoSeatState()
	rec := NewRecorder(2)
	gs.EventTap = rec.Tap
	gs.Seats[1].Life = 40
	gs.LogEvent(gameengine.Event{Kind: "draw", Seat: 0, Source: "Island", Amount: 1})
	gs.Seats[1].Life = 37
	gs.LogEvent(gameengine.Event{Kind: "damage", Seat: 0, Target: 1, Source: "Shock", Amount: 3})
	if len(rec.Steps) != 2 {
		t.Fatalf("frames = %d, want 2", len(rec.Steps))
	}
	if !strings.Contains(rec.Steps[0].Board["S1"], "life=40") || !strings.Contains(rec.Steps[1].Board["S1"], "life=37") {
		t.Fatalf("boards do not track the live state: %q / %q", rec.Steps[0].Board["S1"], rec.Steps[1].Board["S1"])
	}
	if rec.Steps[1].Turn != 3 || rec.Steps[1].Phase != "main/precombat_main" {
		t.Fatalf("frame position = T%d %s", rec.Steps[1].Turn, rec.Steps[1].Phase)
	}
	// Target 0 is the engine default for "no target": hidden on a draw,
	// shown on damage.
	if strings.Contains(rec.Steps[0].Text, "-> S0") {
		t.Fatalf("draw frame shows a default target: %q", rec.Steps[0].Text)
	}
	if !strings.Contains(rec.Steps[1].Text, "-> S1") {
		t.Fatalf("damage frame lost its target: %q", rec.Steps[1].Text)
	}
}

// The cast picker's candidate block becomes "chose X; passed over: ...";
// a choice with no trace says so instead of inventing options.
func TestRecorder_DecisionsAndUnrecordedChoices(t *testing.T) {
	gs := twoSeatState()
	rec := NewRecorder(2)
	log0 := []string{}
	rec.DecisionLogs[0] = &log0
	gs.EventTap = rec.Tap

	log0 = append(log0,
		"[R1.1] CAST eval seat=0 pos=0.1 intRisk=0.00 (board=0.1)",
		"  candidate: Sol Ring                            heuristic=0.900 ucb=1.200",
		"  candidate: Arcane Signet                       heuristic=0.500 ucb=0.800",
		"  candidate: Lightning Greaves                   rollout=0.1 heuristic=0.2 blended=0.1 ucb=0.300",
		"  → CAST Sol Ring (ucb=1.200, pick=0/3)",
	)
	gs.LogEvent(gameengine.Event{Kind: "pay_mana", Seat: 0, Source: "Sol Ring", Amount: 1})
	gs.LogEvent(gameengine.Event{Kind: "cast", Seat: 0, Source: "Sol Ring"})
	gs.LogEvent(gameengine.Event{Kind: "play_land", Seat: 1, Source: "Forest"})

	if len(rec.Steps) != 3 {
		t.Fatalf("frames = %d, want 3", len(rec.Steps))
	}
	pay, cast, land := rec.Steps[0], rec.Steps[1], rec.Steps[2]
	want := "S0 cast-choice: chose Sol Ring; passed over: Arcane Signet, Lightning Greaves"
	if len(pay.Decisions) != 1 || pay.Decisions[0] != want {
		t.Fatalf("decisions on pay frame = %q, want [%q] (score-only trace lines dropped)", pay.Decisions, want)
	}
	if len(cast.Decisions) != 1 || cast.Decisions[0] != "S0 cast: see decision at frame #0" {
		t.Fatalf("cast frame should point at its decision, got %q", cast.Decisions)
	}
	if len(land.Decisions) != 1 || land.Decisions[0] != "S1 play_land: choice not recorded" {
		t.Fatalf("unrecorded choice not flagged: %q", land.Decisions)
	}
}

func TestRecorder_HidesBookkeepingUnlessAllEvents(t *testing.T) {
	for _, all := range []bool{false, true} {
		gs := twoSeatState()
		rec := NewRecorder(2)
		rec.AllEvents = all
		gs.EventTap = rec.Tap
		gs.LogEvent(gameengine.Event{Kind: "priority_pass", Seat: 1})
		gs.LogEvent(gameengine.Event{Kind: "trigger_evaluated", Seat: -1, Details: map[string]interface{}{"capped": "no_handlers"}})
		gs.LogEvent(gameengine.Event{Kind: "trigger_evaluated", Seat: 0, Source: "Bottomless Pit"})
		want := 1
		if all {
			want = 3
		}
		if len(rec.Steps) != want {
			t.Fatalf("AllEvents=%v: frames = %d, want %d", all, len(rec.Steps), want)
		}
	}
}

func sampleTape() *Tape {
	b := func(s0, s1 string) map[string]string { return map[string]string{"S0": s0, "S1": s1, "stack": "(none)"} }
	return &Tape{
		Header: []string{"seed: 1"},
		Steps: []Step{
			{N: 0, Turn: 1, Phase: "beginning/untap", Active: 0, Seat: -1, Kind: "start", Text: "start", Board: b("life=40 | bf: (none)", "life=40 | bf: (none)")},
			{N: 1, Turn: 1, Phase: "main/precombat_main", Active: 0, Seat: 0, Kind: "play_land", Text: `play_land "Forest"`,
				Decisions: []string{"S0 play_land: choice not recorded"}, Board: b("life=40 | bf: Forest", "life=40 | bf: (none)")},
			{N: 2, Turn: 2, Phase: "main/precombat_main", Active: 1, Seat: 1, Kind: "damage", Text: `damage "Shock" -> S0 amt=2`,
				Board: b("life=38 | bf: Forest", "life=40 | bf: (none)")},
			{N: 3, Turn: 3, Phase: "main/precombat_main", Active: 0, Seat: 0, Kind: "play_land", Text: `play_land "Forest"`,
				Board: b("life=38 | bf: Forest, Forest", "life=40 | bf: (none)")},
		},
		Footer: []string{cardTextHeading + " (1 cards) ==", "Forest  []  [Basic Land — Forest]"},
	}
}

// The writer prints only changed board lines; the reader must rebuild
// the full board at every frame.
func TestTape_RoundTripRebuildsFullBoard(t *testing.T) {
	orig := sampleTape()
	var buf bytes.Buffer
	if err := WriteTape(&buf, orig); err != nil {
		t.Fatal(err)
	}
	if strings.Count(buf.String(), "@S1 ") != 1 {
		t.Fatalf("unchanged S1 line should print once, tape:\n%s", buf.String())
	}
	got, err := ReadTape(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Steps) != len(orig.Steps) {
		t.Fatalf("frames = %d, want %d", len(got.Steps), len(orig.Steps))
	}
	for i := range orig.Steps {
		o, g := orig.Steps[i], got.Steps[i]
		if !reflect.DeepEqual(o.Board, g.Board) || o.Turn != g.Turn || o.Seat != g.Seat || o.Kind != g.Kind ||
			o.Text != g.Text || !reflect.DeepEqual(o.Decisions, g.Decisions) {
			t.Fatalf("frame %d differs after round trip:\n got %+v\nwant %+v", i, g, o)
		}
	}
	if !reflect.DeepEqual(got.Header, orig.Header) || !reflect.DeepEqual(got.Footer, orig.Footer) {
		t.Fatalf("header/footer lost: %q / %q", got.Header, got.Footer)
	}
	if got.FindTurn(2) != 2 || got.FindTurn(9) != -1 {
		t.Fatalf("FindTurn wrong: %d %d", got.FindTurn(2), got.FindTurn(9))
	}
}

func TestREPL_StepsForwardBackAndJumps(t *testing.T) {
	tape := sampleTape()
	var out bytes.Buffer
	REPL(strings.NewReader("n\nn\nb\nt 3\ng 0\n/ damage\nnt\nq\n"), &out, tape, 0)
	var shown []string
	for _, ln := range strings.Split(out.String(), "\n") {
		if i := strings.Index(ln, ">> #"); i >= 0 {
			shown = append(shown, strings.Fields(ln[i+3:])[0])
		}
	}
	want := []string{"#0", "#1", "#2", "#1", "#3", "#0", "#2", "#3"}
	if !reflect.DeepEqual(shown, want) {
		t.Fatalf("frames shown = %v, want %v\n%s", shown, want, out.String())
	}
	// The full board (both seats) is rendered at the chosen frame, even
	// where the tape text omitted unchanged lines.
	if !strings.Contains(out.String(), "@S1 life=40") || !strings.Contains(out.String(), "@S0 life=38 | bf: Forest, Forest") {
		t.Fatalf("full board missing:\n%s", out.String())
	}
}

func vanillaDeck(seat int) *deckparser.TournamentDeck {
	cmd := &gameengine.Card{Name: fmt.Sprintf("Commander %d", seat), Types: []string{"legendary", "creature"},
		TypeLine: "Legendary Creature — Bear", BasePower: 2, BaseToughness: 2, CMC: 2, ManaCostString: "{1}{G}", Colors: []string{"G"}}
	var lib []*gameengine.Card
	for i := 0; i < 99; i++ {
		if i%2 == 0 {
			lib = append(lib, &gameengine.Card{Name: "Forest", Types: []string{"basic", "land"}, TypeLine: "Basic Land — Forest"})
		} else {
			lib = append(lib, &gameengine.Card{Name: "Grizzly Bears", Types: []string{"creature"}, TypeLine: "Creature — Bear",
				BasePower: 2, BaseToughness: 2, CMC: 2, ManaCostString: "{1}{G}", Colors: []string{"G"}})
		}
	}
	return &deckparser.TournamentDeck{CommanderName: cmd.Name, CommanderCards: []*gameengine.Card{cmd}, Library: lib}
}

// A real game through the tournament turn driver produces a tape whose
// frames advance through turns, show lands landing on the battlefield,
// and end with the adjudicated result.
func TestRecordGame_ProducesScrubbableTape(t *testing.T) {
	tape, err := RecordGame(GameConfig{Decks: []*deckparser.TournamentDeck{vanillaDeck(0), vanillaDeck(1)},
		Seed: 3, MaxTurns: 6, HatBudget: 0})
	if err != nil {
		t.Fatal(err)
	}
	if tape.Steps[len(tape.Steps)-1].Kind != "end" {
		t.Fatalf("last frame = %q, want end", tape.Steps[len(tape.Steps)-1].Kind)
	}
	lands, lastTurn := 0, 0
	for _, s := range tape.Steps {
		if s.Turn < lastTurn {
			t.Fatalf("frame #%d goes back in time: T%d after T%d", s.N, s.Turn, lastTurn)
		}
		lastTurn = s.Turn
		if s.Kind == "play_land" {
			lands++
			if !strings.Contains(s.Board[fmt.Sprintf("S%d", s.Seat)], "bf: Forest") &&
				!strings.Contains(s.Board[fmt.Sprintf("S%d", s.Seat)], ", Forest") {
				t.Fatalf("frame #%d play_land but Forest not on battlefield: %q", s.N, s.Board[fmt.Sprintf("S%d", s.Seat)])
			}
		}
	}
	if lands < 2 || lastTurn < 6 {
		t.Fatalf("lands played = %d, last turn = %d; want >=2 lands over 6 turns", lands, lastTurn)
	}
	var buf bytes.Buffer
	if err := WriteTape(&buf, tape); err != nil {
		t.Fatal(err)
	}
	back, err := ReadTape(&buf)
	if err != nil || len(back.Steps) != len(tape.Steps) {
		t.Fatalf("re-read: err=%v frames %d vs %d", err, len(back.Steps), len(tape.Steps))
	}
	if i := back.FindTurn(4); i < 0 || back.Steps[i].Turn != 4 {
		t.Fatalf("cannot jump to turn 4 (got %d)", i)
	}
}

// Table rules and deck plans change the game only when asked for, and the
// header says so.
func TestRecordGame_PodOptionsAreOptIn(t *testing.T) {
	record := func(rules, plans bool) string {
		nelly := vanillaDeck(1)
		nelly.CommanderName = "Nelly Borca, Impulsive Accuser"
		tape, err := RecordGame(GameConfig{Decks: []*deckparser.TournamentDeck{vanillaDeck(0), nelly, vanillaDeck(2)},
			Seed: 3, MaxTurns: 45, TableRules: rules, DeckPlans: plans})
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err := WriteTape(&buf, tape); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}
	// Without a mulligan the tape starts at turn 1.
	frames := func(s string) string { return s[strings.Index(s, "== TURN "):] }

	def, rules, plans := record(false, false), record(true, false), record(false, true)
	if strings.Contains(def, "table rules") || strings.Contains(def, "deck plan") {
		t.Fatal("default tape claims pod options")
	}
	if !strings.Contains(rules, "table rules: on") || frames(rules) == frames(def) {
		t.Fatal("table rules missing from the header or without effect on the game")
	}
	if n := strings.Count(plans, "deck plan"); n != 1 {
		t.Fatalf("want exactly one planned seat, got %d", n)
	}
}
