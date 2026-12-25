package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerAlelaCunningConqueror wires Alela, Cunning Conqueror.
//
// Oracle text (Scryfall, verified 2026-05-02):
//
//	Flying. Whenever you cast your first spell during each opponent's
//	turn, create a 1/1 black Faerie Rogue creature token with flying.
//	Whenever one or more Faeries you control deal combat damage to a
//	player, goad target creature that player controls.
//
// Implementation:
//
//   - OnTrigger("spell_cast"): fires on every spell cast. Gate on:
//     (a) caster_seat == perm.Controller (Alela's controller is casting),
//     (b) gs.Active != perm.Controller (it's an opponent's turn), and
//     (c) perm.Flags["alela_cast_this_turn"] != gs.Turn (first spell only).
//     When the gate passes, stamp the flag and mint a 1/1 black Faerie
//     Rogue with flying via CreateCreatureToken + Flags["kw:flying"].
//
//   - The Faerie combat-damage trigger is NOT handled here. This handler
//     used to tap or untap a nonland permanent, which is not the card's
//     text (#1442). With no per_card registration, the generic group
//     combat-damage dispatcher (combat_damage_group_triggers.go) runs the
//     parsed "goad target creature that player controls".
//
// Token spec:
//
//	Name="Faerie Rogue", Power=1, Toughness=1, Colors=["B"],
//	Types=["token","creature","faerie","rogue"], Keywords=["flying"].
func registerAlelaCunningConqueror(r *Registry) {
	r.OnTrigger("Alela, Cunning Conqueror", "spell_cast", alelaCunningConquerorSpellCast)
}

// alelaCunningConquerorSpellCast creates a 1/1 black Faerie Rogue with flying
// the first time Alela's controller casts a spell on each opponent's turn.
func alelaCunningConquerorSpellCast(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "alela_cunning_conqueror_faerie_token"
	if gs == nil || perm == nil || ctx == nil {
		return
	}

	casterSeat, _ := ctx["caster_seat"].(int)
	if casterSeat != perm.Controller {
		return
	}

	// Only triggers during an opponent's turn.
	if gs.Active == perm.Controller {
		return
	}

	// Only fires once per opponent's turn (first spell gate).
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	if perm.Flags["alela_cast_this_turn"] == gs.Turn {
		return
	}
	perm.Flags["alela_cast_this_turn"] = gs.Turn

	// Mint the 1/1 black Faerie Rogue token with flying.
	tok := gameengine.CreateCreatureToken(
		gs,
		perm.Controller,
		"Faerie Rogue",
		[]string{"creature", "faerie", "rogue"},
		1, 1,
	)
	if tok != nil {
		if tok.Flags == nil {
			tok.Flags = map[string]int{}
		}
		gameengine.SetKeywordFlags(gs, tok, "flying")
		if tok.Card != nil {
			tok.Card.Colors = []string{"B"}
		}
	}

	spellName := ""
	if c, ok := ctx["card"].(*gameengine.Card); ok && c != nil {
		spellName = c.DisplayName()
	}
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":       perm.Controller,
		"active":     gs.Active,
		"spell_name": spellName,
		"token":      "Faerie Rogue",
		"flying":     true,
	})
}
