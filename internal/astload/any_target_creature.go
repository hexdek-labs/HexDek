package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// any_target_creature.go — "you may have it deal 2 damage to target
// creature [that player controls]" (Skirk Commando, Snapping Thragg, Spark
// Mage, Igneous Elemental, Razormane Masticore, Sand Strangler, Lys Alana
// Bowmaster, Geistcatcher's Rig) decodes its target as Filter{base:
// any_target}, so the damage went to a player's face instead of a
// creature (lane 28 probe: Spark Mage hit seat 1's life). When the text
// names "target creature" (and never "any target"), the one any_target
// filter is a creature filter.

var anyTargetCreatureRE = regexp.MustCompile(`\bdeal [^.]*?damage to target creature\b`)

func recoverAnyTargetCreature(raw string, root interface{}) {
	r := strings.ToLower(raw)
	if strings.Contains(r, "any target") || !anyTargetCreatureRE.MatchString(r) ||
		strings.Contains(r, "target creature or ") || strings.Contains(r, "target creatures") {
		return
	}
	var fs []*gameast.Filter
	targetedFilters(reflect.ValueOf(root), &fs, 0)
	var hits []*gameast.Filter
	for _, f := range fs {
		if f.Base == "any_target" {
			hits = append(hits, f)
		}
	}
	if len(hits) != 1 {
		return
	}
	hits[0].Base = "creature"
}

func postProcessAnyTargetCreature(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Triggered:
			recoverAnyTargetCreature(a.Raw, a)
		case *gameast.Activated:
			recoverAnyTargetCreature(a.Raw, a)
		}
	}
	for _, f := range card.Faces {
		postProcessAnyTargetCreature(f)
	}
}
