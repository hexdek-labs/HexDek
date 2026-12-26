package gameengine

// r60 — pin the SourceTimestamp source-LTB reap path on the
// resolveResidualByText impulse_play grant. The structured "impulse_play"
// modification arm in resolve_helpers.go got SourceTimestamp stamped in
// r60 round 2 (line ~1570) so ExpireSourceGrants can reap on source-LTB
// before EOT cleanup. Its sibling — the residual-text branch at line
// ~4823 — was left without SourceTimestamp, leaving EOT cleanup as the
// only path. EOT cleanup is skipped when:
//   - the game ends mid-combat (CheckEnd flushes via the game-end purge
//     added in PR #106, but only if reached)
//   - the SBA cap fires a mandatory-loop draw (sba.go:158-172)
//   - a player concedes mid-priority and seat elimination runs before
//     cleanup
//
// In any of those paths the grant survives past its declared expiry and
// the ZoneCastGrantExpiry invariant fires. The fix mirrors the
// structured arm: stamp `perm.SourceTimestamp = src.Timestamp` so
// ExpireSourceGrants(gs, src.Timestamp) on the source's LTB reaps.

import "testing"

// TestResidualImpulsePlay_StampsSourceTimestamp asserts the residual-text
// arm wires SourceTimestamp on the registered grant, mirroring the
// structured impulse_play arm.
func TestResidualImpulsePlay_StampsSourceTimestamp(t *testing.T) {
	gs := r59MakeGameState(4)
	exileCard := &Card{Name: "Exiled Card", Owner: 0}
	gs.Seats[0].Exile = []*Card{exileCard}
	src := r59NewSourcePerm(gs, 0, "Outpost Siege")

	if !resolveResidualByText(gs, src, "you may play that card this turn") {
		t.Fatalf("residual-text impulse_play branch should match the phrase")
	}
	grant := gs.ZoneCastGrants[exileCard]
	if grant == nil {
		t.Fatalf("grant missing from ZoneCastGrants")
	}
	if grant.SourceTimestamp != src.Timestamp {
		t.Errorf("SourceTimestamp: want %d (matches source perm), got %d",
			src.Timestamp, grant.SourceTimestamp)
	}
}

// TestResidualImpulsePlay_OutlivesSourceUntilCleanup: the residual-text
// "you may play that card this turn" grant survives its source leaving the
// battlefield and ends at end-of-turn cleanup (#1190, CR 611.2a). It used
// to be reaped on the source's LTB.
func TestResidualImpulsePlay_OutlivesSourceUntilCleanup(t *testing.T) {
	gs := r59MakeGameState(4)
	exileCard := &Card{Name: "Exiled Card", Owner: 0}
	gs.Seats[0].Exile = []*Card{exileCard}
	src := r59NewSourcePerm(gs, 0, "Outpost Siege")

	if !resolveResidualByText(gs, src, "you may play that card this turn") {
		t.Fatalf("residual-text impulse_play branch should match the phrase")
	}

	// Source leaves the battlefield mid-turn (pre-EOT). The standard
	// LTB plumbing calls ExpireSourceGrants with the source's Timestamp.
	// #1190: "you may play that card this turn" lasts the turn whatever
	// happens to its source (CR 611.2a); end-of-turn cleanup ends it.
	ExpireSourceGrants(gs, src.Timestamp)
	if _, still := gs.ZoneCastGrants[exileCard]; !still {
		t.Errorf("residual-text this-turn grant was reaped when its source left")
	}
	ExpireZoneCastGrants(gs)
	if _, still := gs.ZoneCastGrants[exileCard]; still {
		t.Errorf("residual-text this-turn grant survived end-of-turn cleanup")
	}
}

// TestResidualImpulsePlay_GameEndsBeforeEOT_InvariantClean simulates the
// mandatory-loop draw / mid-combat game-end shape where EOT cleanup is
// skipped. With the SourceTimestamp fix the source-LTB reap (or the
// game-end purge in CheckEnd) clears the grant before the invariant
// scans for leaks. The test exercises the source-LTB path since both
// paths share the same SourceTimestamp dependency.
func TestResidualImpulsePlay_GameEndsBeforeEOT_InvariantClean(t *testing.T) {
	gs := r59MakeGameState(4)
	exileCard := &Card{Name: "Exiled Card", Owner: 0}
	gs.Seats[0].Exile = []*Card{exileCard}
	src := r59NewSourcePerm(gs, 0, "Outpost Siege")

	if !resolveResidualByText(gs, src, "you may play that card this turn") {
		t.Fatalf("residual-text impulse_play branch should match the phrase")
	}

	// Source dies before EOT cleanup gets a chance to run. The grant
	// outlives it (#1190, CR 611.2a).
	ExpireSourceGrants(gs, src.Timestamp)

	// The turn advances without cleanup (the skipped-cleanup shapes).
	// The untap-step backstop reaps the expired grant before anything
	// can use it, so the invariant stays clean.
	gs.Turn = 6
	SweepLeakedZoneCastGrants(gs)
	if err := checkZoneCastGrantExpiry(gs); err != nil {
		t.Errorf("ZoneCastGrantExpiry should be clean after the untap backstop: %v", err)
	}
}

// TestResidualImpulsePlay_AsLongAsExiled_NoSourceTimestamp confirms the
// "for as long as it remains exiled" branch is not reaped by the source
// leaving the battlefield: it is a while_in_zone grant (#1190) whose
// cleanup is the card leaving exile. (This test previously asserted an
// empty Duration and tolerated the source-LTB reap; #1190 showed that
// reap is wrong — the permission's duration is tied to the card staying
// in exile, not to the source.)
func TestResidualImpulsePlay_AsLongAsExiled_NoSourceTimestamp(t *testing.T) {
	gs := r59MakeGameState(4)
	exileCard := &Card{Name: "Heist Card", Owner: 1}
	gs.Seats[0].Exile = []*Card{exileCard}
	src := r59NewSourcePerm(gs, 0, "Gonti, Lord of Luxury")

	if !resolveResidualByText(gs, src, "you may play it for as long as it remains exiled") {
		t.Fatalf("residual-text as-long-as-exiled branch should match the phrase")
	}
	grant := gs.ZoneCastGrants[exileCard]
	if grant == nil {
		t.Fatalf("grant missing from ZoneCastGrants")
	}
	if grant.Duration != GrantWhileInZone {
		t.Errorf("Duration: want %q (no turn clock), got %q", GrantWhileInZone, grant.Duration)
	}
	ExpireSourceGrants(gs, src.Timestamp)
	if _, ok := gs.ZoneCastGrants[exileCard]; !ok {
		t.Errorf("as-long-as-exiled grant reaped when its source left the battlefield")
	}
	if err := checkZoneCastGrantExpiry(gs); err != nil {
		t.Errorf("invariant flags a live while-exiled grant: %v", err)
	}
}

