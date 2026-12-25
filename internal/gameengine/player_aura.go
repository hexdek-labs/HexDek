package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine/per_card/specs"
)

var enchantPlayerPattern = regexp.MustCompile("(?i)\\benchant player([.\\n(]|$)")

func isPlayerAura(card *Card) bool {
	if card == nil || !cardHasType(card, "aura") {
		return false
	}
	if specs.PlayerAura(card.DisplayName()) {
		return true
	}
	// An Aura Curse enchants a player. Eight Curses export as a single
	// "<long-tail:curse_of_...>" node with no Enchant keyword, so Curse of
	// Bounty was cast with no player, entered unattached and went to the
	// graveyard (tape r8 g701 #96-#102).
	if cardHasType(card, "curse") {
		return true
	}
	if card.AST != nil {
		for _, ability := range card.AST.Abilities {
			if keyword, ok := ability.(*gameast.Keyword); ok && keyword != nil &&
				strings.EqualFold(strings.TrimSpace(keyword.Name), "enchant player") {
				return true
			}
			// "<per-card:enchant_player>" / "<per-card:enchant_opponent>"
			// (Overwhelming Splendor, Maddening Hex, Tenuous Truce).
			if st, ok := ability.(*gameast.Static); ok && st != nil {
				if raw := strings.ToLower(st.Raw); strings.Contains(raw, "enchant_player") || strings.Contains(raw, "enchant_opponent") {
					return true
				}
			}
		}
	}
	return enchantPlayerPattern.MatchString(OracleTextLower(card))
}

func legalEnchantedPlayer(gs *GameState, seat int) bool {
	return gs != nil && seat >= 0 && seat < len(gs.Seats) && gs.Seats[seat] != nil &&
		!SeatHasLeftGame(gs, seat) && gs.Seats[seat].Flags["protection_from_everything"] == 0
}

// EnchantedPlayer returns the current player attachment when it remains
// legal. The stored seat uses one-based encoding so an absent flag is empty.
func EnchantedPlayer(gs *GameState, aura *Permanent) (int, bool) {
	if aura == nil {
		return -1, false
	}
	seat := aura.Flags["attached_player_seat"] - 1
	return seat, legalEnchantedPlayer(gs, seat)
}

func attachAuraToPlayer(gs *GameState, aura *Permanent, seat int) {
	if !legalEnchantedPlayer(gs, seat) {
		return
	}
	if aura.Flags == nil {
		aura.Flags = map[string]int{}
	}
	aura.Flags["attached_player_seat"] = seat + 1
}

func playerAuraAttachmentChoices(gs *GameState) []Target {
	var legal []Target
	for seat := range gs.Seats {
		if legalEnchantedPlayer(gs, seat) {
			legal = append(legal, Target{Kind: TargetKindSeat, Seat: seat})
		}
	}
	return legal
}

func choosePlayerAuraAttachment(gs *GameState, controller int, targeted bool, legal []Target) []Target {
	if len(legal) == 0 {
		return nil
	}
	chosen := legal[0]
	if pilot := gs.Seats[controller].Hat; pilot != nil {
		choice := pilot.ChooseTarget(gs, controller, gameast.Filter{Base: "player", Targeted: targeted}, legal)
		if targetInLegalSet(choice, legal) {
			chosen = choice
		}
	}
	return []Target{chosen}
}

func attachPlayerAuraEnteringWithoutCast(gs *GameState, aura *Permanent) {
	if !isPlayerAura(aura.Card) || aura.Flags["attached_player_seat"] != 0 || SeatHasLeftGame(gs, aura.Controller) {
		return
	}
	if targets := choosePlayerAuraAttachment(gs, aura.Controller, false, playerAuraAttachmentChoices(gs)); len(targets) != 0 {
		attachAuraToPlayer(gs, aura, targets[0].Seat)
	}
}
