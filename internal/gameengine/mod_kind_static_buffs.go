package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// mod_kind_static_buffs.go — generic handlers for static continuous
// self-buff scaffold KINDS that previously fell through inert.
//
// Worker hex-dev-5, category: STATIC + continuous effects.
//
// These Modification kinds sit on Static abilities whose `layer` field
// is null in the dataset, so registerASTStaticEffects (layers.go) skipped
// them at its `Layer == ""` gate before reaching the switch. The gate is
// relaxed via staticKindAllowedLayerless (below) for the specific kinds
// we implement, and the cases register §613 continuous effects through
// the existing registerAnthemPT primitive — so combat / SBA / any
// gs.PowerOf / gs.ToughnessOf query reflects the buff.

// staticKindAllowedLayerless lists Modification kinds that
// registerASTStaticEffects should process even though the parser left
// their `layer` tag empty. Keeping this allowlist explicit means the
// `Layer == ""` skip still protects every other (genuinely Layer-tagged)
// static path from accidental processing.
func staticKindAllowedLayerless(kind string) bool {
	switch kind {
	case "self_buff", "self_calculated_pt",
		// commander_anthem (Background "commander creatures you own …",
		// CR §702.124e) — the parser leaves its layer tag empty, so the
		// §613 gate skipped it entirely and the grant was fully inert.
		"commander_anthem",
		// "attacking creatures you control have <keyword>" (#1292) —
		// layer-less in the export; all seven corpus nodes are plain grants.
		"attacking_ally_have_kw",
		// "each other creature you control that's a <type> or <type> gets
		// +1/+1" — the types are read from the raw text
		// (eachOtherTypedAnthemTypes), not from args.
		"each_other_typed_creature_anthem":
		return true
	default:
		return false
	}
}

// layerlessAnthemKinds are the P/T anthem kinds the exporter never
// layer-tags and whose handlers read the exported args correctly (#1220).
// The tribal kinds (other_yours_anthem, other_tribe_anthem,
// tribe_global_pt, tri_tribe_anthem, tribe_*_have) are deliberately NOT
// here: their exported args don't carry the tribe in the position the
// handlers read, so opening the gate would buff the wrong creatures.
var layerlessAnthemKinds = map[string]bool{
	"anthem":                    true, // Glorious Anthem, Elesh Norn, Benalish Marshal
	"token_anthem":              true, // Intangible Virtue, Illness in the Ranks
	"other_creatures_global_pt": true, // Kaervek, the Spiteful
}

// staticAllowedLayerless reports whether a layer-less Static should still
// be registered. A one-shot "until end of turn" effect the exporter filed
// as a Static on a permanent (Black Panther, Bolg) must not become a
// permanent anthem.
func staticAllowedLayerless(st *gameast.Static) bool {
	if st == nil || st.Modification == nil {
		return false
	}
	kind := st.Modification.ModKind
	if staticKindAllowedLayerless(kind) {
		return true
	}
	if !layerlessAnthemKinds[kind] {
		return false
	}
	// A conditional or scaling rider ("for each experience counter you
	// have", "as long as you control an Equipment", "if ...") is not in the
	// exported args, so registering the bare P/T would apply it flat and
	// unconditionally (Minthara, Call for Unity, Weapons Trainer, Angelic
	// Voices). Those stay inert until the rider is modelled.
	raw := strings.ToLower(st.Raw)
	for _, rider := range []string{"until end of turn", "this turn", "for each", "as long as", " if ", "where ", "during "} {
		if strings.Contains(raw, rider) {
			return false
		}
	}
	return true
}

// registerSelfBuffStatic implements the `self_buff` kind: "this creature
// gets +X/+Y" as an always-on static (CR §613 layer 7c). 144/165 corpus
// uses carry integer (power, toughness) args (Sedge Sliver +1/+1,
// Isleback Spawn +4/+8); the remaining 21 are scaling "+1/+0 for each …"
// shapes whose args are a raw string — extractPT yields (0,0) for those,
// and we skip the no-op registration, leaving them for a future scaling
// handler.
//
// A rider in the raw text ("for each Aura attached to it", "as long as you
// control a Swamp") is read by registerSelfBuffRider (self_buff_riders.go)
// so the bonus scales or gates live; a rider it doesn't understand keeps
// the flat bonus.
func registerSelfBuffStatic(gs *GameState, p *Permanent, args []interface{}, raw string) {
	pow, tough := extractPT(args, 0, 0)
	if pow == 0 && tough == 0 {
		return // "for each" scaling shape (string arg) — not handled here
	}
	if registerSelfBuffRider(gs, p, pow, tough, raw) {
		return
	}
	src := p
	registerAnthemPT(gs, p, pow, tough, "ast-self-buff", func(_ *GameState, t *Permanent) bool {
		return t == src
	})
}
