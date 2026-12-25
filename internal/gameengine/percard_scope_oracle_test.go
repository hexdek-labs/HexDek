package gameengine

import "testing"

// The oracle-text fallback of the per_card trigger gate drops reminder
// text, so a keyword's reminder ("Exalted (Whenever a creature you
// control attacks alone, ...)") is not read as a per_card trigger.
func TestPerCardOracleTexts_DropsReminderText(t *testing.T) {
	got := perCardOracleTexts("Exalted (Whenever a creature you control attacks alone, that creature gets +1/+1 until end of turn.)\nWhenever Coram attacks, each player mills a card.")
	if len(got) != 2 || got[0] != "exalted" || got[1] != "whenever coram attacks, each player mills a card." {
		t.Fatalf("oracle texts = %q", got)
	}
}
