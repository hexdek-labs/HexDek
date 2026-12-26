package gameengine

// copy_pauses_statics.go — a permanent that becomes a copy of something
// else loses its own abilities: the copy effect overwrites its copiable
// values, abilities included (CR 707.2, layer 1 in 613.1a). Its static
// abilities therefore stop generating effects while the copy lasts (and
// resume if a temporary copy ends).
//
// The engine registered a permanent's statics as continuous effects when
// it entered and kept applying them after it became a copy: a Benalish
// Marshal that became a copy of Grizzly Bears kept giving your other
// creatures +1/+1. Effects resolved earlier from its triggered or
// activated abilities are not abilities of the permanent and keep
// applying (CR 611.2c), so only permanent-duration effects named after
// the permanent's own card and registered before the copy are paused.

type copyPause struct {
	ts   int    // timestamp of the latest copy effect on the permanent
	name string // the permanent's own (pre-copy) card name
}

// activeCopyPauses maps each permanent with a live layer-1 copy effect to
// its pause record. nil when there are none (the common case).
func activeCopyPauses(gs *GameState) map[*Permanent]copyPause {
	var out map[*Permanent]copyPause
	for _, ce := range gs.ContinuousEffects {
		if ce == nil || ce.Layer != LayerCopy || ce.SourcePerm == nil || ce.SourcePerm.Card == nil {
			continue
		}
		p := ce.SourcePerm
		name := p.Card.DisplayName()
		if p.OriginalCard != nil {
			name = p.OriginalCard.DisplayName()
		}
		if out == nil {
			out = map[*Permanent]copyPause{}
		}
		if cur, ok := out[p]; !ok || ce.Timestamp > cur.ts {
			out[p] = copyPause{ts: ce.Timestamp, name: name}
		}
	}
	return out
}

// pausedByCopy reports whether ce is a static-ability effect of a
// permanent that has since become a copy of something else.
func pausedByCopy(ce *ContinuousEffect, pauses map[*Permanent]copyPause) bool {
	if pauses == nil || ce == nil || ce.Layer == LayerCopy || ce.SourcePerm == nil {
		return false
	}
	pa, ok := pauses[ce.SourcePerm]
	if !ok || ce.Timestamp > pa.ts {
		return false
	}
	if ce.Duration != "" && ce.Duration != DurationPermanent {
		return false
	}
	return ce.SourceCardName == pa.name
}
