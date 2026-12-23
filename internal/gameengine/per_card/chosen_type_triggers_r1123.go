package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// chosen_type_triggers_r1123.go — "of the chosen type" triggered abilities
// (#1123 follow-up to the chosen-creature-type primitive).
//
// The cards below parse to trigger shapes the generic dispatch cannot
// run: the cast observers' raw-wording matcher has no "a spell of the
// chosen type," filter (fail-closed → never fired), the effect node is a
// `cast_trigger_tail` / `untyped_effect` that resolves as a silent no-op,
// and Kindred Discovery's "enters or attacks" actor phrase is unknown to
// both the ETB and attack classifiers. Each reads the source permanent's
// Permanent.ChosenCreatureType through the engine's membership helpers.
//
//	Chronicle of Victory    — Whenever you cast a spell of the chosen type, draw a card.
//	Vanquisher's Banner     — Whenever you cast a creature spell of the chosen type, draw a card.
//	Reflections of Littjara — Whenever you cast a spell of the chosen type, copy that spell.
//	Kindred Discovery       — Whenever a creature you control of the chosen type enters or attacks, draw a card.
//
// Door of Destinies' charge-counter trigger lives in tribal_lords.go.

func registerChosenTypeTriggers1123(r *Registry) {
	r.OnTrigger("Chronicle of Victory", "spell_cast", chronicleOfVictoryCast)
	r.OnTrigger("Vanquisher's Banner", "spell_cast", vanquishersBannerCast)
	r.OnTrigger("Reflections of Littjara", "spell_cast", reflectionsOfLittjaraCast)
	r.OnTrigger("Kindred Discovery", "permanent_etb", kindredDiscoveryETB)
	r.OnTrigger("Kindred Discovery", "creature_attacks", kindredDiscoveryAttack)
}

// chosenTypeOwnCast returns the cast spell when the cast is by perm's
// controller and the spell is perm's chosen creature type; nil otherwise.
func chosenTypeOwnCast(perm *gameengine.Permanent, ctx map[string]interface{}) *gameengine.Card {
	if perm == nil || ctx == nil || perm.ChosenCreatureType == "" {
		return nil
	}
	caster, ok := ctx["caster_seat"].(int)
	if !ok || caster != perm.Controller {
		return nil
	}
	card, _ := ctx["card"].(*gameengine.Card)
	if card == nil || card == perm.Card {
		return nil
	}
	if !gameengine.CardIsCreatureType(card, perm.ChosenCreatureType) {
		return nil
	}
	return card
}

func chronicleOfVictoryCast(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	card := chosenTypeOwnCast(perm, ctx)
	if gs == nil || card == nil {
		return
	}
	gameengine.DrawN(gs, perm.Controller, 1, perm)
	emit(gs, "chronicle_of_victory_draw", perm.Card.DisplayName(), map[string]interface{}{
		"seat": perm.Controller, "spell": card.DisplayName(), "chosen_type": perm.ChosenCreatureType,
	})
}

func vanquishersBannerCast(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	card := chosenTypeOwnCast(perm, ctx)
	if gs == nil || card == nil || !gameengine.CardHasTypeExact(card, "creature") {
		return
	}
	gameengine.DrawN(gs, perm.Controller, 1, perm)
	emit(gs, "vanquishers_banner_draw", perm.Card.DisplayName(), map[string]interface{}{
		"seat": perm.Controller, "spell": card.DisplayName(), "chosen_type": perm.ChosenCreatureType,
	})
}

// reflectionsOfLittjaraCast copies the triggering spell. A copy of a
// permanent spell resolves as a token (the copy StackItem carries
// IsCopy, which the permanent-spell resolver honors).
func reflectionsOfLittjaraCast(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "reflections_of_littjara_copy"
	card := chosenTypeOwnCast(perm, ctx)
	if gs == nil || card == nil {
		return
	}
	// A copy of a permanent spell becomes a token (CR 707.10c-shaped).
	// Cast triggers fire before the spell's StackItem is pushed (see
	// CastSpell), so the stack-copy route cannot find it; mint the token
	// copy directly, the same way Riku of Two Reflections does.
	if isPermanentSpellCard(card) {
		tokenCard := gameengine.MintTokenAsCopyOf(gs, card, perm.Controller, "")
		if tokenCard == nil {
			emitFail(gs, slug, perm.Card.DisplayName(), "token_mint_failed", map[string]interface{}{
				"spell": card.DisplayName(),
			})
			return
		}
		tokenCard.IsCopy = true
		if enterBattlefieldWithETB(gs, perm.Controller, tokenCard, false) == nil {
			emitFail(gs, slug, perm.Card.DisplayName(), "token_create_failed", map[string]interface{}{
				"spell": card.DisplayName(),
			})
			return
		}
		gs.LogEvent(gameengine.Event{
			Kind:    "create_token_copy",
			Seat:    perm.Controller,
			Source:  perm.Card.DisplayName(),
			Amount:  1,
			Details: map[string]interface{}{"slug": slug, "copy_of": card.DisplayName()},
		})
		return
	}
	var orig *gameengine.StackItem
	for i := len(gs.Stack) - 1; i >= 0; i-- {
		if si := gs.Stack[i]; si != nil && si.Card == card && !si.IsCopy {
			orig = si
			break
		}
	}
	if orig == nil {
		emitFail(gs, slug, perm.Card.DisplayName(), "spell_not_on_stack", map[string]interface{}{
			"spell": card.DisplayName(),
		})
		return
	}
	copyItem := &gameengine.StackItem{
		Controller: perm.Controller,
		Card:       gameengine.MintSpellCopy(gs, card),
		Effect:     orig.Effect,
		Kind:       orig.Kind,
		IsCopy:     true,
	}
	if len(orig.Targets) > 0 {
		copyItem.Targets = append([]gameengine.Target(nil), orig.Targets...)
	}
	gameengine.PushStackItem(gs, copyItem)
	gs.LogEvent(gameengine.Event{
		Kind:   "copy_spell",
		Seat:   perm.Controller,
		Source: perm.Card.DisplayName(),
		Details: map[string]interface{}{
			"slug":    slug,
			"copied":  card.DisplayName(),
			"is_copy": true,
		},
	})
}

func kindredDiscoveryDraw(gs *gameengine.GameState, perm, creature *gameengine.Permanent, why string) {
	if gs == nil || perm == nil || creature == nil || perm.ChosenCreatureType == "" {
		return
	}
	if creature.Controller != perm.Controller || !gs.IsCreatureOf(creature) {
		return
	}
	if !gameengine.PermanentIsCreatureType(gs, creature, perm.ChosenCreatureType) {
		return
	}
	gameengine.DrawN(gs, perm.Controller, 1, perm)
	emit(gs, "kindred_discovery_draw", perm.Card.DisplayName(), map[string]interface{}{
		"seat": perm.Controller, "creature": creature.Card.DisplayName(), "why": why,
		"chosen_type": perm.ChosenCreatureType,
	})
}

func kindredDiscoveryETB(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	entering, _ := ctx["perm"].(*gameengine.Permanent)
	if entering == perm {
		return
	}
	kindredDiscoveryDraw(gs, perm, entering, "enters")
}

func kindredDiscoveryAttack(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	atk, _ := ctx["attacker_perm"].(*gameengine.Permanent)
	kindredDiscoveryDraw(gs, perm, atk, "attacks")
}

// isPermanentSpellCard reports whether a spell card resolves as a
// permanent (creature, artifact, enchantment, planeswalker, battle, land).
func isPermanentSpellCard(c *gameengine.Card) bool {
	for _, t := range []string{"creature", "artifact", "enchantment", "planeswalker", "battle", "land"} {
		if gameengine.CardHasTypeExact(c, t) {
			return true
		}
	}
	return false
}
