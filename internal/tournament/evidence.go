package tournament

import (
	"encoding/json"
	"slices"

	"github.com/hexdek/hexdek/internal/deckparser"
	"github.com/hexdek/hexdek/internal/gameengine"
)

type evidenceSeat struct {
	Seat     int      `json:"seat"`
	Life     int      `json:"life"`
	Lost     bool     `json:"lost"`
	Library  int      `json:"library"`
	Lands    int      `json:"lands"`
	Hand     []string `json:"hand"`
	Nonlands int      `json:"nonlands"`
}

type evidenceTurn struct {
	Turn          int            `json:"turn"`
	Round         int            `json:"round"`
	Active        int            `json:"active"`
	EventsThrough int            `json:"events_through"`
	Seats         []evidenceSeat `json:"seats"`
}

type evidenceEvent struct {
	Kind    string                     `json:"kind"`
	Seat    int                        `json:"seat"`
	Target  int                        `json:"target"`
	Source  string                     `json:"source"`
	Amount  int                        `json:"amount"`
	Details map[string]json.RawMessage `json:"details,omitempty"`
	Omitted []string                   `json:"omitted_details,omitempty"`
}

type gameEvidence struct {
	Schema         string          `json:"schema"`
	Game           int             `json:"game"`
	Seed           int64           `json:"seed"`
	Winner         int             `json:"winner"`
	EndReason      string          `json:"end_reason"`
	Crash          bool            `json:"crash"`
	RecordedEvents int             `json:"recorded_events"`
	TotalEvents    int64           `json:"total_events"`
	DeckIndices    []int           `json:"deck_indices"`
	Commanders     []string        `json:"commanders"`
	Opening        evidenceTurn    `json:"opening"`
	Turns          []evidenceTurn  `json:"turns"`
	Events         []evidenceEvent `json:"events"`
}

func evidenceForOutcome(out GameOutcome, decks []*deckparser.TournamentDeck, masterSeed int64, seats int) *gameEvidence {
	row := out.evidence
	if row == nil {
		row = &gameEvidence{}
	}
	row.Schema = "hexdek-edh-evidence/v1"
	row.Game = out.GameIdx
	row.Seed = masterSeed + int64(out.GameIdx)*1000 + 1
	row.Winner = out.Winner
	row.EndReason = out.EndReason
	row.Crash = out.CrashErr != ""
	for seat := 0; seat < seats; seat++ {
		index := (seat + out.Rot) % seats
		row.DeckIndices = append(row.DeckIndices, index)
		row.Commanders = append(row.Commanders, decks[index].CommanderName)
	}
	return row
}

func evidenceSnapshot(gs *gameengine.GameState, turn, round, active int) evidenceTurn {
	row := evidenceTurn{Turn: turn, Round: round, Active: active, EventsThrough: len(gs.EventLog)}
	for index, seat := range gs.Seats {
		if seat == nil {
			continue
		}
		state := evidenceSeat{Seat: index, Life: seat.Life, Lost: seat.Lost, Library: len(seat.Library)}
		for _, card := range seat.Hand {
			if card == nil {
				continue
			}
			state.Hand = append(state.Hand, card.DisplayName())
			if !gameengine.CardHasTypeExact(card, "land") {
				state.Nonlands++
			}
		}
		for _, perm := range seat.Battlefield {
			if perm != nil && !perm.PhasedOut && gs.HasTypeOf(perm, "land") {
				state.Lands++
			}
		}
		row.Seats = append(row.Seats, state)
	}
	return row
}

func evidenceEvents(events []gameengine.Event) []evidenceEvent {
	rows := make([]evidenceEvent, 0, len(events))
	for _, ev := range events {
		row := evidenceEvent{Kind: ev.Kind, Seat: ev.Seat, Target: ev.Target, Source: ev.Source, Amount: ev.Amount}
		if len(ev.Details) > 0 {
			row.Details = make(map[string]json.RawMessage)
			for key, value := range ev.Details {
				// Skip runtime pointers and retain scalar and list evidence.
				switch value.(type) {
				case nil, bool, string, int, int64, uint64, float64, []string, []int, [][]string, []bool, []float64:
					data, err := json.Marshal(value)
					if err == nil {
						row.Details[key] = data
						continue
					}
				}
				row.Omitted = append(row.Omitted, key)
			}
			slices.Sort(row.Omitted)
		}
		rows = append(rows, row)
	}
	return rows
}
