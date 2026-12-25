package gameengine

import "strings"

// construct_token_scaling.go — the 0/0 Construct artifact creature token
// "with 'This creature gets +1/+1 for each artifact you control.'"
//
// Urza's Saga, Urza, Lord High Artificer, Urza, Chief Artificer, Karn,
// Scion of Urza, Urza's Command, Digsite Engineer and Simulacrum
// Synthesizer all make this token. The quoted ability never reached the
// token: the AST CreateToken carries no quoted text, Urza, Lord High
// Artificer only set a flag nothing read, and Urza's Saga / Urza, Chief
// Artificer baked the artifact count into the base P/T once at creation.
// Tape r4 (g304, g305): Urza's Construct died as a 0/0 with three
// artifacts out, and the Saga Construct fought as a 1/1 while its
// controller's artifact count grew.
//
// Every 0/0 Construct creature token printed makes exactly this token,
// so a token that is a 0/0 artifact creature Construct gets a layer-7c
// self-boost of +N/+N, N = artifacts its controller controls (itself
// included), read live.

func isScalingConstructToken(p *Permanent) bool {
	if p == nil || p.Card == nil || !p.IsToken() {
		return false
	}
	if p.Card.BasePower != 0 || p.Card.BaseToughness != 0 {
		return false
	}
	construct, artifact, creature := false, false, false
	for _, t := range p.Card.Types {
		switch strings.ToLower(t) {
		case "construct":
			construct = true
		case "artifact":
			artifact = true
		case "creature":
			creature = true
		}
	}
	return construct && artifact && creature
}

// constructArtifactCount counts the artifacts p's controller controls.
// Printed types are read (not layer-aware characteristics) so computing
// this token's P/T never re-enters the layer system for itself.
func constructArtifactCount(gs *GameState, p *Permanent) int {
	if gs == nil || p == nil || p.Controller < 0 || p.Controller >= len(gs.Seats) || gs.Seats[p.Controller] == nil {
		return 0
	}
	n := 0
	for _, q := range gs.Seats[p.Controller].Battlefield {
		if q == nil || q.Card == nil || q.PhasedOut {
			continue
		}
		for _, t := range q.Card.Types {
			if strings.EqualFold(t, "artifact") {
				n++
				break
			}
		}
	}
	return n
}

func registerConstructArtifactScaling(gs *GameState, p *Permanent) {
	if gs == nil || !isScalingConstructToken(p) {
		return
	}
	target := p
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer:          LayerPT,
		Sublayer:       "c",
		Timestamp:      gs.NextTimestamp(),
		SourcePerm:     target,
		SourceCardName: target.Card.DisplayName(),
		ControllerSeat: target.Controller,
		HandlerID:      "construct_artifacts:" + itoaLayers(target.Timestamp),
		ApplyFn: func(g *GameState, q *Permanent, chars *Characteristics) {
			if q != target {
				return
			}
			n := constructArtifactCount(g, q)
			chars.Power += n
			chars.Toughness += n
		},
	})
	gs.InvalidateCharacteristicsCache()
}
