package per_card

import "testing"

func TestReturnOfTheWildspeaker_DrawsByGreatestNonHumanPower(t *testing.T) {
	auditWildspeakerGame(t, 0, true)
}
func TestReturnOfTheWildspeaker_NoNonHumanNoDraw(t *testing.T) {
	auditWildspeakerGame(t, 0, false)
}
