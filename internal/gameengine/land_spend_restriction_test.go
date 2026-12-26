package gameengine

import "testing"

// The "spend this mana only to cast ..." texts below are the raw
// mana_restriction statics of land rows in prod ast_dataset.jsonl.
func TestLandSpendTag(t *testing.T) {
	cases := map[string]string{
		"spend this mana only to cast an artifact spell":                                                                                          "spend_spell:artifact",
		"spend this mana only to cast artifact spells":                                                                                            "spend_spell:artifact",
		"spend this mana only to cast a creature spell":                                                                                           "spend_spell:creature",
		"spend this mana only to cast colorless eldrazi spells or activate abilities of colorless eldrazi":                                        "spend_spell:colorless+eldrazi",
		"spend this mana only to cast a cleric, rogue, warrior, or wizard spell or to activate an ability of a cleric, rogue, warrior, or wizard": "spend_spell:cleric|rogue|warrior|wizard",
		"spend this mana only to cast an instant or sorcery spell":                                                                                "spend_spell:instant|sorcery",
		"spend this mana only to cast a dragon spell or an omen spell":                                                                            "spend_spell:dragon|omen",
		"spend this mana only to cast a time lord or alien spell or activate an ability of a time lord or alien":                                  "spend_spell:time+lord|alien",
		"spend this mana only to cast an assassin spell or a spell that has freerunning, or to activate an ability of an assassin source":         "spend_spell:assassin|kw:freerunning",
		"spend this mana only to cast a spell with devoid":                                                                                        "spend_spell:kw:devoid",
		"spend this mana only to cast legendary spells":                                                                                           "spend_spell:legendary",
		"spend this mana only to cast a multicolored spell":                                                                                       "spend_spell:multicolored",
		"spend this mana only to cast phyrexian creature spells":                                                                                  "spend_spell:phyrexian+creature",
		// Not modelled: left as it was.
		"spend this mana only to cast a creature spell of the chosen type, and that spell can't be countered": "",
		"spend this mana only to cast a creature spell of the chosen type":                                    "",
		"spend this mana only to cast kicked spells":                                                          "",
		"spend this mana only to cast your second spell in a turn":                                            "",
		"spend this mana only to activate abilities of land sources":                                          "",
	}
	for raw, want := range cases {
		if got := landSpendTag(raw); got != want {
			t.Errorf("landSpendTag(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestSpendTagAllowsDescribedSpell(t *testing.T) {
	eldrazi := &Card{Name: "E", Types: []string{"creature", "eldrazi"}, TypeLine: "Creature — Eldrazi", ManaCostString: "{4}"}
	coloured := &Card{Name: "F", Types: []string{"creature", "eldrazi"}, TypeLine: "Creature — Eldrazi", ManaCostString: "{3}{G}", Colors: []string{"G"}}
	if !RestrictionAllows("spend_spell:colorless+eldrazi", SpellSpendType(eldrazi), true) {
		t.Error("colorless Eldrazi refused")
	}
	if RestrictionAllows("spend_spell:colorless+eldrazi", SpellSpendType(coloured), true) {
		t.Error("green Eldrazi allowed")
	}
	if RestrictionAllows("spend_spell:artifact", "activated", false) {
		t.Error("artifact-spell mana paid for an activation")
	}
}
