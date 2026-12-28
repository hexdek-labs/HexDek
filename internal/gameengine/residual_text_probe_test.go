package gameengine

import "testing"

// The census probe must agree with the runtime matcher: a clause the
// residual dispatcher resolves is claimed, nonsense is not, and a probe
// never leaks state between calls.
func TestProbeResidualText(t *testing.T) {
	if !ProbeResidualText("you gain 3 life") {
		t.Errorf("'you gain 3 life' should be claimed by the residual matcher")
	}
	if ProbeResidualText("zzqx the frobnicator wibbles") {
		t.Errorf("nonsense text must not be claimed")
	}
	if ProbeResidualText("") {
		t.Errorf("empty text must not be claimed")
	}
}
