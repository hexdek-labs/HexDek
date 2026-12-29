package tournament

import (
	"fmt"
	"io"
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// WatchGame, when set, receives every finished game with its full event log.
// Set it before a run starts; it is called from the worker goroutines.
var WatchGame func(gameIdx int, gs *gameengine.GameState, winner int)

var gameLogKinds = map[string]string{
	"cast": "casts", "play_land": "plays", "activate_ability": "uses", "draw": "draws", "destroy": "destroyed:",
	"sacrifice": "sacrifices", "exile": "exiled:", "suspect": "suspects", "goad_apply": "goaded:", "create_token": "creates",
	"damage_prevented": "damage prevented by", "gain_control": "takes control of", "lose_life": "loses life", "gain_life": "gains life",
	"counter_spell": "countered:", "encore": "encores", "crew": "crews", "equip": "equips", "attach": "attaches",
}

// WriteGameLog prints one game as readable text: a heading per turn, then what
// each player did.
func WriteGameLog(w io.Writer, gs *gameengine.GameState, winner int) {
	name := func(i int) string {
		if i < 0 || i >= len(gs.Seats) {
			return "-"
		}
		if n := gs.Seats[i].CommanderNames; len(n) > 0 {
			return strings.SplitN(strings.SplitN(n[0], ",", 2)[0], " ", 2)[0]
		}
		return fmt.Sprint("seat ", i)
	}
	turn := 0
	for _, e := range gs.EventLog {
		d := e.Details
		s := func(k string) string { v, _ := d[k].(string); return v }
		switch e.Kind {
		case "pod_turn":
			turn++
			fmt.Fprintf(w, "\n=== turn %d, round %d: %s ===  life", turn, e.Amount, name(e.Seat))
			for i, l := range d["life"].([]int) {
				fmt.Fprintf(w, "  %s %d", name(i), l)
			}
			fmt.Fprintln(w)
		case "declare_attackers":
			ps, _ := d["attackers"].([]map[string]interface{})
			for _, p := range ps {
				def, _ := p["defender_seat"].(int)
				fmt.Fprintf(w, "  %s attacks %s with %v\n", name(e.Seat), name(def), p["attacker"])
			}
		case "blockers":
			if ps, ok := d["pairs"].([]map[string]interface{}); ok {
				for _, p := range ps {
					if bs, _ := p["blockers"].([]string); len(bs) > 0 {
						fmt.Fprintf(w, "    %v blocked by %s\n", p["attacker"], strings.Join(bs, ", "))
					}
				}
			}
		case "damage":
			to := s("target_card")
			if s("target_kind") == "player" {
				to = name(e.Target)
			}
			fmt.Fprintf(w, "    %s deals %d to %s\n", e.Source, e.Amount, to)
		case "seat_eliminated":
			fmt.Fprintf(w, "  *** %s is out (%s)\n", name(e.Seat), s("reason"))
		default:
			if verb, ok := gameLogKinds[e.Kind]; ok {
				what := e.Source
				if t := s("target") + s("attached_to"); t != "" && (e.Kind == "equip" || e.Kind == "attach") {
					what += " to " + t
				}
				if t := s("target_card"); t != "" && t != what {
					what = strings.TrimSpace(t + " <- " + what)
				}
				if e.Amount > 0 && e.Kind != "cast" && e.Kind != "play_land" {
					what += fmt.Sprintf(" (%d)", e.Amount)
				}
				fmt.Fprintf(w, "  %s %s %s\n", name(e.Seat), verb, strings.TrimSuffix(what, " <- "))
			}
		}
	}
	fmt.Fprintf(w, "\nWinner: %s\n", name(winner))
}

func logPodTurn(gs *gameengine.GameState) {
	life := make([]int, len(gs.Seats))
	for i, s := range gs.Seats {
		life[i] = s.Life
	}
	gs.LogEvent(gameengine.Event{Kind: "pod_turn", Seat: gs.Active, Amount: gs.Flags["table_round"],
		Details: map[string]interface{}{"life": life}})
}
