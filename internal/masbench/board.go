// Package masbench runs the rules boards of the external mas-benchmark
// (github.com/wylieconlon/mas-benchmark, boards under CC BY 4.0) on the
// HexDek engine. A board is a frozen four-player Commander game, a script
// of moves and facts that must hold afterwards. The harness builds the
// GameState from the board, plays the script through the engine's own
// entry points (CastSpell, ActivateAbility, CombatPhase, ...), answers the
// engine's questions from the script, and reads the facts back.
//
// A board the harness cannot drive (unknown card, unsupported move) is a
// HARNESS-GAP, never an engine miss.
package masbench

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Board is one rules board. Unknown fields are ignored.
type Board struct {
	ID       string          `json:"id"`
	Set      string          `json:"set"`
	Kind     string          `json:"kind"`
	Area     string          `json:"area"`
	About    string          `json:"about"`
	Why      string          `json:"why"`
	Turn     int             `json:"turn"`
	Active   int             `json:"active"`
	Phase    string          `json:"phase"`
	Players  []Player        `json:"players"`
	Script   []Move          `json:"script"`
	CheckAt  string          `json:"check_at"`
	Expect   []json.RawMessage `json:"expect"`
	Rules    []string        `json:"rules"`
	Tests    []string        `json:"tests"`
	Choices  []string        `json:"choices"`
	Needs    []string        `json:"needs"`
	// Decides is the seat whose own computer player makes every choice
	// (decision boards, plays.json); nil on rules boards.
	Decides *int `json:"decides"`
	// Asks is "make the play" or "avoid the mistake" (decision boards).
	Asks string `json:"asks"`
}

// Player is one seat of a board.
type Player struct {
	Life            int                `json:"life"`
	Hand            []string           `json:"hand"`
	Library         []string           `json:"library"`
	Graveyard       []string           `json:"graveyard"`
	Exile           []string           `json:"exile"`
	Command         []string           `json:"command"`
	Commanders      []string           `json:"commanders"`
	Battlefield     []PermSpec         `json:"battlefield"`
	CommanderCasts  map[string]int     `json:"commander_casts"`
	CommanderDamage []CommanderDamage  `json:"commander_damage"`
	Poison          int                `json:"poison"`
	LandsPlayed     int                `json:"lands_played"`
}

// CommanderDamage is combat damage a seat has already taken from a commander.
type CommanderDamage struct {
	From   int    `json:"from"`
	Card   string `json:"card"`
	Damage int    `json:"damage"`
}

// PermSpec is a permanent on a board's battlefield.
type PermSpec struct {
	Name       string         `json:"name"`
	ID         string         `json:"id"`
	Tapped     bool           `json:"tapped"`
	Sick       bool           `json:"sick"`
	Counters   map[string]int `json:"counters"`
	AttachedTo string         `json:"attached_to"`
	Owner      *int           `json:"owner"`
	Token      *TokenSpec     `json:"token"`
}

// TokenSpec describes a token permanent.
type TokenSpec struct {
	Types     string   `json:"types"`
	Power     int      `json:"power"`
	Toughness int      `json:"toughness"`
	Colors    string   `json:"colors"`
	Keywords  []string `json:"keywords"`
}

// Move is one scripted move.
type Move struct {
	Do           string        `json:"do"`
	Seat         int           `json:"seat"`
	Card         string        `json:"card"`
	Targets      []string      `json:"targets"`
	X            *int          `json:"x"`
	How          string        `json:"how"`
	From         string        `json:"from"`
	InResponseTo string        `json:"in_response_to"`
	Choices      []string      `json:"choices"`
	Ability      string        `json:"ability"`
	Attackers    []AttackSpec  `json:"attackers"`
	Blocks       []BlockSpec   `json:"blocks"`
	Turn         int           `json:"turn"`
	Step         string        `json:"step"`
	Refused      bool          `json:"refused"`
}

// AttackSpec declares one attacker.
type AttackSpec struct {
	ID       string `json:"id"`
	Defender string `json:"defender"`
}

// BlockSpec declares one block.
type BlockSpec struct {
	Blocker  string `json:"blocker"`
	Attacker string `json:"attacker"`
}

// Fact is one expected fact. AnyOf, when set, holds alternative fact lists.
type Fact struct {
	Fact     string          `json:"fact"`
	Seat     *int            `json:"seat"`
	Seats    []int           `json:"seats"`
	Card     string          `json:"card"`
	Kind     string          `json:"kind"`
	Is       json.RawMessage `json:"is"`
	AtLeast  *int            `json:"at_least"`
	AtMost   *int            `json:"at_most"`
	AnyOf    [][]Fact        `json:"any_of"`
}

// Facts decodes the board's expect list.
func (b *Board) Facts() ([]Fact, error) {
	out := make([]Fact, 0, len(b.Expect))
	for _, raw := range b.Expect {
		var f Fact
		if err := json.Unmarshal(raw, &f); err != nil {
			return nil, fmt.Errorf("%s: expect: %w", b.ID, err)
		}
		out = append(out, f)
	}
	return out, nil
}

// LoadBoards reads a rules.json file (a JSON array of boards).
func LoadBoards(path string) ([]*Board, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var boards []*Board
	if err := json.Unmarshal(data, &boards); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return boards, nil
}

// moveStep is the step a move happens in when the script names none.
func (m *Move) moveStep() string {
	if m.Step != "" {
		return normStep(m.Step)
	}
	switch m.Do {
	case "attack":
		return "attackers"
	case "block":
		return "blockers"
	}
	return "main1"
}

// normStep maps the board's step words onto the harness's step names.
func normStep(s string) string {
	switch strings.ToLower(s) {
	case "combat_begin", "begin_combat", "beginning_of_combat":
		return "combat_begin"
	case "attackers", "declare_attackers":
		return "attackers"
	case "blockers", "declare_blockers":
		return "blockers"
	case "damage", "combat_damage":
		return "damage"
	case "end", "end_step":
		return "end"
	case "upkeep":
		return "upkeep"
	case "draw":
		return "draw"
	case "main2", "postcombat_main":
		return "main2"
	case "main1", "precombat_main", "main":
		return "main1"
	case "cleanup":
		return "cleanup"
	}
	return strings.ToLower(s)
}
