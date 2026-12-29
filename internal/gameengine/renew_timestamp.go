package gameengine

// renew_timestamp.go — a permanent that gets a new timestamp keeps the
// cards it holds in exile.
//
// A transform (CR 613.7g), turning face up (613.7f) or, in this engine,
// a control change gives the permanent a new timestamp. Cards it exiled "until it leaves
// the battlefield" (Banishing Light, Oblivion Ring, Journey to Nowhere,
// Banisher Priest) and the exile-discovery keys of Knowledge Pool / River
// Song's Diary are linked by the old one (Card.ExiledByTimestamp), so after
// the change they pointed at no permanent: ExileLinkageIntegrity reported
// "linked to source timestamp N which is no longer on any battlefield"
// for a stolen or transformed exiler that was still on the battlefield.
// The return itself follows the permanent's LinkedExile pointers and
// already worked.

// renewTimestamp gives p a new timestamp and moves every exile link keyed
// on the old one to it.
func renewTimestamp(gs *GameState, p *Permanent) {
	if gs == nil || p == nil {
		return
	}
	old := p.Timestamp
	p.Timestamp = gs.NextTimestamp()
	if old == 0 {
		return
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, c := range s.Exile {
			if c != nil && c.ExiledByTimestamp == old {
				c.ExiledByTimestamp = p.Timestamp
			}
		}
	}
	for _, c := range p.LinkedExile {
		if c != nil && c.ExiledByTimestamp == old {
			c.ExiledByTimestamp = p.Timestamp
		}
	}
}
