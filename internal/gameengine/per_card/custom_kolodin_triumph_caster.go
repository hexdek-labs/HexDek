package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerKolodinTriumphCasterCustom wires Kolodin's "Mounts and
// Vehicles you control have haste" anthem. The gen_*.go handler
// covers the per-ETB saddle / artifact-creature riders; its
// "_haste_static_handled_by_ast_keyword_pipeline" partial covers the
// haste anthem, which the AST keyword pipeline does NOT actually
// apply (Mount/Vehicle aren't first-class haste targets in the
// keyword pipeline). Stamping the flag here makes the haste real.
// kolodinHasteMarker is this anthem's source identity in the r87
// refcount (keyword_flag_grants_r87.go), replacing the old
// Flags["kw:haste_from_kolodin"] provenance tag — which the layer fold
// took verbatim into chars.Keywords as a keyword named
// "haste_from_kolodin". Haste is among the most-shared granted keywords
// on a board, so colliding with another grantor is this handler's
// ordinary case, not an edge one.
const kolodinHasteMarker = "kolodin_mount_vehicle_haste"

func registerKolodinTriumphCasterCustom(r *Registry) {
	r.OnETB("Kolodin, Triumph Caster", kolodinRefreshAnthemOnETB)
	r.OnStateHook("Kolodin, Triumph Caster", "permanent_etb", kolodinRefreshAnthemOnEvent)
	r.OnTrigger("Kolodin, Triumph Caster", "permanent_ltb", kolodinOwnLTB)
}

func kolodinRefreshAnthemOnETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	kolodinRefreshMountVehicleHaste(gs, perm)
}

func kolodinRefreshAnthemOnEvent(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	kolodinRefreshMountVehicleHaste(gs, perm)
}

func kolodinRefreshMountVehicleHaste(gs *gameengine.GameState, perm *gameengine.Permanent) {
	const slug = "kolodin_mount_vehicle_haste_refresh"
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	seat := gs.Seats[perm.Controller]
	if seat == nil {
		return
	}
	stamped := 0
	for _, p := range seat.Battlefield {
		if p == nil || p == perm || p.Card == nil {
			continue
		}
		isMount := cardHasSubtype(p.Card, "mount")
		isVehicle := cardHasSubtype(p.Card, "vehicle") || cardHasType(p.Card, "vehicle")
		if !isMount && !isVehicle {
			continue
		}
		gameengine.GrantKeywordFlag(p, "haste", kolodinHasteMarker)
		stamped++
	}
	if stamped > 0 {
		gs.InvalidateCharacteristicsCache()
		emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
			"seat":    perm.Controller,
			"stamped": stamped,
		})
	}
}

// ---------------------------------------------------------------------------
// r65 — static anthem stamps outlived their own source.
//
// The anthem is applied by stamping Flags["kw:<name>"] onto each
// matching creature, with a provenance marker recording who stamped it.
// The refresh function was registered for permanent_etb AND
// permanent_ltb, so when the ANTHEM SOURCE ITSELF left the battlefield
// the handler re-ran and RE-STAMPED instead of stripping: the buff
// survived its source for the rest of the game.
//
// The provenance marker existed precisely to make the strip possible;
// nothing ever performed it. Fixed by following the in-repo canonical
// shape (brudiclad_telchor_engineer.go): a dedicated own-LTB handler
// that compares ctx["perm"] against the source and strips the grants it
// owns, falling through to the ordinary recompute when some OTHER
// permanent is the one leaving.
// ---------------------------------------------------------------------------

func kolodinOwnLTB(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	if leaving, _ := ctx["perm"].(*gameengine.Permanent); leaving == perm {
		kolodinStripMountVehicleHaste(gs, perm)
		return
	}
	kolodinRefreshMountVehicleHaste(gs, perm)
}

// kolodinStripMountVehicleHaste drops only the haste grants this
// Kolodin stamped.
func kolodinStripMountVehicleHaste(gs *gameengine.GameState, perm *gameengine.Permanent) {
	const slug = "kolodin_mount_vehicle_haste_strip"
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	seat := gs.Seats[perm.Controller]
	if seat == nil {
		return
	}
	stripped := 0
	for _, p := range seat.Battlefield {
		if p == nil || p == perm || p.Flags == nil {
			continue
		}
		if !gameengine.HasKeywordFlagGrant(p, "haste", kolodinHasteMarker) {
			continue
		}
		gameengine.RevokeKeywordFlag(p, "haste", kolodinHasteMarker)
		stripped++
	}
	if stripped > 0 {
		gs.InvalidateCharacteristicsCache()
	}
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat": perm.Controller, "stripped": stripped,
	})
}
