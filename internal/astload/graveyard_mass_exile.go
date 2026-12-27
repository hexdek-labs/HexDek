package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// graveyard_mass_exile.go — tape r19 g1804: Necromancer's Covenant
// ("exile all creature cards from target player's graveyard") exiled every
// creature on every battlefield, its controller's commander included.
//
// The exporter renders "exile all <type> cards from <whose> graveyard" as
// an Exile of "all <type>" with the graveyard dropped, which the engine
// reads as the permanents on the battlefield: Necromancer's Covenant, Crypt
// Incursion, Shadow of the Enemy, Honor the Fallen, Ghastly Conscription,
// Zombie Mob, Yggdrasil, Rebirth Engine and Saprazzan Bailiff were board
// wipes, and the base "card" ones (Kaya, Geist Hunter's −6, Lantern of the
// Lost) reached the graveyard search but exiled a single card. Mark the
// Exile "from_graveyard" with whose graveyard: YouControl / OpponentControls
// as graveyard_exile.go does, or "all_graveyards" / "target_player_graveyard"
// (gameengine exileFromGraveyard). Cards with a further qualifier the mark
// can't carry ("other than basic land cards", "that were put there from the
// battlefield this turn") are left alone.

var graveyardMassExileRE = regexp.MustCompile(`\bexile all ([a-z ,]*?)cards? (?:from|in) (your|target player's|target opponent's|an opponent's|each opponent's|all) graveyards?(?:$|[.,;]| then\b)`)

func postProcessGraveyardMassExile(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		raw := ""
		switch a := ab.(type) {
		case *gameast.Activated:
			raw = a.Raw
		case *gameast.Triggered:
			raw = a.Raw
		case *gameast.Static:
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" {
				raw = a.Raw
			}
		}
		low := strings.ToLower(raw)
		m := graveyardMassExileRE.FindStringSubmatch(low)
		if m == nil || strings.Contains(low, "other than") || strings.Contains(low, "that were put there") {
			continue
		}
		var exiles []*gameast.Exile
		collectExiles(reflect.ValueOf(ab), &exiles, 0)
		if len(exiles) != 1 {
			continue
		}
		f := &exiles[0].Target
		if f.Targeted || (f.Quantifier != "all" && f.Quantifier != "each") {
			continue
		}
		marked := false
		for _, e := range f.Extra {
			marked = marked || e == "from_graveyard"
		}
		if marked {
			continue
		}
		f.Extra = append(f.Extra, "from_graveyard")
		switch m[2] {
		case "your":
			f.YouControl = true
		case "an opponent's", "each opponent's":
			f.OpponentControls = true
			if m[2] == "an opponent's" {
				f.Extra = append(f.Extra, "target_player_graveyard")
			}
		case "target opponent's":
			f.OpponentControls = true
			f.Extra = append(f.Extra, "target_player_graveyard")
		case "target player's":
			f.Extra = append(f.Extra, "target_player_graveyard")
		case "all":
			f.Extra = append(f.Extra, "all_graveyards")
		}
	}
	for _, f := range card.Faces {
		postProcessGraveyardMassExile(f)
	}
}
