package specs

import "strings"

// MilledReturn identifies a card milled this turn and the destination for
// returning it under the ability controller's control.
type MilledReturn struct {
	CardType    string
	Destination string
	Cause       string
}

// Activation declares custom announcement requirements that were omitted
// by the parsed ability. The engine owns validation and payment.
type Activation struct {
	SacrificeCreature bool
	TargetPlayer      bool
	MilledReturn       MilledReturn
}

func ActivatedAbility(name string, index int) Activation {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "altar of dementia":
		if index == 0 {
			return Activation{SacrificeCreature: true, TargetPlayer: true}
		}
	case "tato farmer":
		if index == 1 {
			return Activation{MilledReturn: MilledReturn{
				CardType: "land", Destination: "battlefield_tapped", Cause: "tato_farmer",
			}}
		}
	}
	return Activation{}
}
