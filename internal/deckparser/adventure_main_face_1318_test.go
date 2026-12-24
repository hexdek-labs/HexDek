package deckparser

import (
	"os"
	"path/filepath"
	"testing"
)

// adventure_main_face_1318_test.go — #1318 remainder. My Precious ("Legendary
// Artifact — Equipment // Instant — Adventure") got the Instant type from
// the whole type line, so the AI cast the Equipment in its draw step. An
// Adventurer / Omen card is only its main face outside the stack; split
// cards keep both halves.

func TestMeta_AdventureAndOmenUseTheMainFace(t *testing.T) {
	rows := `{"name":"My Precious // Allure of Power","type_line":"Legendary Artifact — Equipment // Instant — Adventure","mana_cost":"{3} // {1}{B}","cmc":3}
{"name":"Bonecrusher Giant // Stomp","type_line":"Creature — Giant // Instant — Adventure","mana_cost":"{2}{R} // {1}{R}","cmc":3}
{"name":"Omen Probe // Omen Spell","type_line":"Creature — Dragon // Sorcery — Omen","mana_cost":"{4}{G} // {1}{G}","cmc":5}
{"name":"Commit // Memory","type_line":"Instant // Sorcery — Aftermath","mana_cost":"{3}{U} // {4}{U}{U}","cmc":10}
{"name":"Fire // Ice","type_line":"Instant // Instant","mana_cost":"{1}{R} // {1}{U}","cmc":4}
`
	path := filepath.Join(t.TempDir(), "m.jsonl")
	if err := os.WriteFile(path, []byte(rows), 0o644); err != nil {
		t.Fatal(err)
	}
	meta, err := LoadMetaFromJSONL(path)
	if err != nil {
		t.Fatal(err)
	}
	has := func(ts []string, w string) bool {
		for _, x := range ts {
			if x == w {
				return true
			}
		}
		return false
	}
	for _, name := range []string{"My Precious // Allure of Power", "Bonecrusher Giant // Stomp"} {
		m := meta.Get(name)
		if m == nil {
			t.Fatalf("%s not loaded", name)
		}
		if has(m.Types, "instant") || has(m.Types, "adventure") {
			t.Errorf("%s types %v include the Adventure half", name, m.Types)
		}
		if m.TypeLine != "Legendary Artifact — Equipment" && m.TypeLine != "Creature — Giant" {
			t.Errorf("%s type line %q should be the main face", name, m.TypeLine)
		}
	}
	if m := meta.Get("Omen Probe // Omen Spell"); m == nil || has(m.Types, "sorcery") {
		t.Errorf("Omen card kept the Omen half's type: %+v", m)
	}
	if m := meta.Get("Commit // Memory"); m == nil || !has(m.Types, "instant") || !has(m.Types, "sorcery") {
		t.Errorf("split card should keep both halves: %+v", m)
	}
	if m := meta.Get("Fire // Ice"); m == nil || !has(m.Types, "instant") {
		t.Errorf("split card lost its type: %+v", m)
	}
}
