package judge

import "testing"

func TestCardFindings_GristJudgeCommander(t *testing.T) {
	card := DeckCard{Name: "Grist, the Hunger Tide", CanonicalName: "Grist, the Hunger Tide", Resolved: true, TypeLine: "Legendary Planeswalker \u2014 Grist", OracleText: "As long as Grist isn't on the battlefield, it's a 1/1 Insect creature in addition to its other types.\n+1: Create a 1/1 black and green Insect creature token, then mill a card. If an Insect card was milled this way, put a loyalty counter on Grist and repeat this process.\n−2: You may sacrifice a creature. When you do, destroy target creature or planeswalker.\n−5: Each opponent loses life equal to the number of creature cards in your graveyard."}
	if !checkDeckCommander(card).Valid {
		t.Error("AUDIT_MISMATCH: valid Grist commander rejected")
	}
	card.Name = "Other Walker"
	card.CanonicalName = card.Name
	card.OracleText = "+1: Draw a card."
	if checkDeckCommander(card).Valid {
		t.Error("AUDIT_MISMATCH: ordinary planeswalker accepted")
	}
}
