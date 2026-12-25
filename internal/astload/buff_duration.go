package astload

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// buff_duration.go — "creatures you control get +1/+1 and gain vigilance
// and haste until end of turn" (Glacier Godmaw; tape r8 g704 #1418-#1421:
// the +1/+1 was logged duration=permanent while the keyword grants in the
// same sentence were end-of-turn).
//
// When a pump shares its sentence with a keyword grant, the exporter gives
// the Buff duration "permanent" and the trailing "until end of turn" only
// to the grant. 44 corpus abilities do this (Garruk Wildspeaker's −4,
// Jubilation, Kamahl, Heart of Krosa, Sarkhan Vol, Goblin Bushwhacker,
// Flame-Kin Zealot, ...), so each one handed out a permanent anthem. A
// one-shot "gets +N/+N" in an ability whose sentence says "until end of
// turn" lasts until end of turn.

func postProcessBuffDuration(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		buffDurationAbility(ab)
	}
	for _, f := range card.Faces {
		postProcessBuffDuration(f)
	}
}

func buffDurationAbility(ab gameast.Ability) {
	switch a := ab.(type) {
	case *gameast.Triggered:
		bindBuffDuration(a.Effect, a.Raw)
	case *gameast.Activated:
		bindBuffDuration(a.Effect, a.Raw)
	case *gameast.Static:
		if a.Modification == nil {
			return
		}
		switch a.Modification.ModKind {
		case "typed_spell_effect", "spell_effect":
			for _, arg := range a.Modification.Args {
				if eff, ok := arg.(gameast.Effect); ok {
					bindBuffDuration(eff, a.Raw)
				}
			}
		case "ability_word":
			// Landfall / Raid / ... wrap the trigger: Args[2].
			for _, arg := range a.Modification.Args {
				if inner, ok := arg.(gameast.Ability); ok {
					buffDurationAbility(inner)
				}
			}
		}
	}
}

func bindBuffDuration(eff gameast.Effect, raw string) {
	switch e := eff.(type) {
	case *gameast.Buff:
		if e.Duration != "permanent" {
			return
		}
		low := strings.ToLower(raw)
		if !strings.Contains(low, "until end of turn") || strings.Contains(low, "until your next turn") ||
			strings.Contains(low, "for as long as") {
			return
		}
		e.Duration = "until_end_of_turn"
	case *gameast.Sequence:
		for _, it := range e.Items {
			bindBuffDuration(it, raw)
		}
	case *gameast.Choice:
		for _, it := range e.Options {
			bindBuffDuration(it, raw)
		}
	case *gameast.Optional_:
		bindBuffDuration(e.Body, raw)
	case *gameast.Conditional:
		bindBuffDuration(e.Body, raw)
		bindBuffDuration(e.ElseBody, raw)
	}
}
