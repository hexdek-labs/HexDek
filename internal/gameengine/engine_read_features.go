package gameengine

import (
	"sort"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// engine_read_features.go — what the engine can read from a card's AST.
//
// A data change (a re-export, an exporter change) can move a line into a
// shape the engine no longer consumes: the 2026-12-29 re-export turned
// "Lands you control have '{T}: Add one mana of any color.'" from the
// Activated grant node granted_mana.go reads into a raw parsed_tail
// string, and 19 cards silently lost their mana (#1996). EngineReadFeatures
// lists, per card, the shapes the engine actually consumes, so two
// datasets can be compared for what the engine could read before and
// cannot read now (cmd/hexdek-astdiff).
//
// The list is deliberately coarse and conservative: a feature appears only
// when an engine reader recognizes the node, never for raw text the
// engine only logs (parsed_tail, parsed_effect_residual, custom, ...).

// rawTextModKinds hold clause text the engine does not structurally read.
var rawTextModKinds = map[string]bool{
	"parsed_tail": true, "parsed_effect_residual": true, "untyped_effect": true,
	"custom": true, "cast_trigger_tail": true, "conditional_static": true,
	"if_intervening_tail": true, "with_modifier": true,
}

// EngineReadFeatures returns the sorted engine-consumed features of card.
func EngineReadFeatures(card *Card) []string {
	if card == nil || card.AST == nil {
		return nil
	}
	set := map[string]bool{}
	if astHasManaGrant(card.AST) {
		set["mana_grant"] = true
	}
	if typedSpellBodyEffect(card) != nil {
		set["spell_body"] = true
	}
	for _, ab := range card.AST.Abilities {
		switch a := ab.(type) {
		case *gameast.Keyword:
			set["keyword:"+strings.ToLower(strings.TrimSpace(a.Name))] = true
		case *gameast.Triggered:
			if a.Effect != nil {
				set["trigger:"+strings.ToLower(a.Trigger.Event)+":"+a.Effect.Kind()] = true
			}
		case *gameast.Activated:
			// A quoted grant cut at the ':' (`<subject> has "{t}`) is not
			// activatable (#1256); the mana ones are read as mana_grant.
			quoted := false
			for _, x := range a.Cost.Extra {
				if strings.Contains(x, `"`) {
					quoted = true
				}
			}
			if a.Effect != nil && !quoted {
				set["activated:"+a.Effect.Kind()] = true
			}
		case *gameast.Static:
			if a.Modification == nil {
				continue
			}
			k := a.Modification.ModKind
			if rawTextModKinds[k] {
				continue
			}
			if k == "typed_spell_effect" || k == "spell_effect" {
				if len(a.Modification.Args) > 0 {
					if e, ok := a.Modification.Args[0].(gameast.Effect); ok && e != nil {
						set["spell_effect:"+e.Kind()] = true
					}
				}
				continue
			}
			if k == "ability_word" && len(a.Modification.Args) >= 2 {
				if sub, _ := a.Modification.Args[1].(string); sub != "" && sub != "raw" && sub != "condition_only" {
					set["ability_word:"+sub] = true
				}
				continue
			}
			set["static:"+k] = true
		}
	}
	out := make([]string, 0, len(set))
	for f := range set {
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}

// FeatureCorpus is the subset of astload.Corpus the diff needs.
type FeatureCorpus interface {
	Names() []string
	Get(name string) (*gameast.CardAST, bool)
}

// EngineReadDiff is the result of DiffEngineReadFeatures.
type EngineReadDiff struct {
	Compared      int
	LostCards     []string
	GainedCards   []string
	LostByFeature map[string][]string
}

// DiffEngineReadFeatures compares the engine-read features of every card
// present in both corpora.
func DiffEngineReadFeatures(oldC, newC FeatureCorpus) EngineReadDiff {
	d := EngineReadDiff{LostByFeature: map[string][]string{}}
	for _, name := range oldC.Names() {
		oa, ok := oldC.Get(name)
		if !ok || oa == nil {
			continue
		}
		na, ok := newC.Get(name)
		if !ok || na == nil {
			continue
		}
		d.Compared++
		of := EngineReadFeatures(&Card{Name: name, AST: oa})
		nf := EngineReadFeatures(&Card{Name: name, AST: na})
		in := map[string]bool{}
		for _, f := range nf {
			in[f] = true
		}
		was := map[string]bool{}
		lost := false
		for _, f := range of {
			was[f] = true
			if !in[f] {
				d.LostByFeature[f] = append(d.LostByFeature[f], name)
				lost = true
			}
		}
		if lost {
			d.LostCards = append(d.LostCards, name)
		}
		for _, f := range nf {
			if !was[f] {
				d.GainedCards = append(d.GainedCards, name)
				break
			}
		}
	}
	return d
}
