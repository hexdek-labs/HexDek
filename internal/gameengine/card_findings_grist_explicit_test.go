package gameengine

import "testing"

func TestCardFindings_GristExplicitZones(t *testing.T) {
	c := auditGristCard(t)
	for _, zone := range []string{"hand", "library", "graveyard", "exile", "command_zone", "stack"} {
		v := cardForZoneCharacteristics(c, zone)
		if !CardHasTypeInZone(c, zone, "creature") || !CardHasTypeInZone(c, zone, "planeswalker") || !CardHasCreatureSubtypeInZone(c, zone, "insect") || v.BasePower != 1 || v.BaseToughness != 1 {
			t.Errorf("%s: incorrect zone view", zone)
		}
	}
	for _, zone := range []string{"battlefield", "unknown"} {
		if CardHasTypeInZone(c, zone, "creature") || CardHasCreatureSubtypeInZone(c, zone, "insect") || cardForZoneCharacteristics(c, zone) != c {
			t.Errorf("%s: erroneous outside-zone characteristic", zone)
		}
	}
	c.FaceDown = true
	if CardHasTypeInZone(c, "exile", "creature") {
		t.Error("face-down card gained creature type")
	}
}
