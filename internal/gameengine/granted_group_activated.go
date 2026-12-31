package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// granted_group_activated.go — "All Slivers have '{2}, Sacrifice this
// permanent: This permanent deals 2 damage to any target.'" (Acidic
// Sliver), "... '{B}: Regenerate this permanent.'" (Sedge Sliver), Spectral
// / Armor / Barbed / Telekinetic / Necrotic / Mnemonic / Darkheart Sliver,
// "Other Humans you control have ..." and the other static grants of a
// quoted ACTIVATED ability to a group.
//
// The exporter compiles the line to a group_quoted_ability_grant static
// whose args carry the quoted ability parsed like a printed one and the
// subject filter, and nothing read it (except the mana slice,
// granted_mana.go): no Sliver ever had the ability. The ability-adding
// effect applies in layer 6 (CR 613.1f) to every permanent the subject
// matches, so it is one more group part of the borrowed-abilities AST
// (borrowed_activated.go): the recipients get the ability after their
// printed ones, re-read whenever someone is about to activate, with the
// recipient as its source ("this permanent"). Mana abilities stay with
// granted_mana.go; a conditional grant ("as long as ...") is left alone.

const grantedAbilitiesZone = "granted"

// attachedToSourceExtra: the recipient is the object the granting Aura or
// Equipment is attached to.
const attachedToSourceExtra = "attached_to_source"

// commanderOwnedExtra: the recipient is a commander creature the granting
// permanent's controller owns ("commander creatures you own").
const commanderOwnedExtra = "commander_owned"

// attachedGrantKinds: "Enchanted <x> has \"<ability>\"" / "Equipped
// creature has \"<ability>\"" (Chamber of Manipulation, Sorcerer's Wand,
// Fishing Pole, ...): the recipient is the object the Aura or Equipment is
// attached to. The exporter carries the parsed ability as the third arg.
var attachedGrantKinds = map[string]bool{"aura_inline_ability": true, "equip_inline_ability": true}

// groupGrantPart reads a group_quoted_ability_grant static (or an attached
// inline grant) as a part.
func groupGrantPart(st *gameast.Static) (borrowPart, bool) {
	if st == nil || st.Condition != nil || st.Modification == nil {
		return borrowPart{}, false
	}
	if attachedGrantKinds[st.Modification.ModKind] {
		var abilities []gameast.Ability
		hasTriggered := false
		for _, a := range st.Modification.Args {
			// A granted triggered ability ("Enchanted creature has 'At
			// the beginning of your upkeep, you lose 1 life.'", "...
			// 'Whenever you gain life, put that many +1/+1 counters on
			// this creature.'") rides on the creature too. The attack,
			// combat-damage-to-a-player and becomes-untapped forms
			// keep their own dispatch from the text
			// (attached_granted_damage_trigger.go, granted_untap_trigger.go).
			if v, ok := a.(*gameast.Triggered); ok && v != nil && v.Effect != nil && !attachedTriggerHasOwnDispatch(v) &&
				!strings.Contains(v.Raw, "~") {
				abilities = append(abilities, v)
				hasTriggered = true
				continue
			}
			// "~" in the quoted ability is the Aura / Equipment itself
			// ("{T}, Sacrifice ~: ~ deals 2 damage", "{T}, unattach ~:
			// ..."): the copy on the creature would read it as the
			// creature, so such an ability is left alone.
			if v, ok := a.(*gameast.Activated); ok && v != nil && v.Effect != nil && !effectProducesMana(v.Effect) &&
				!strings.Contains(v.Raw, "~") {
				abilities = append(abilities, v)
			}
		}
		if len(abilities) == 0 {
			return borrowPart{}, false
		}
		return borrowPart{zone: grantedAbilitiesZone, granted: abilities, hasTriggered: hasTriggered,
			recipients: &gameast.Filter{Extra: []string{attachedToSourceExtra}}}, true
	}
	if st.Modification.ModKind != "group_quoted_ability_grant" {
		return borrowPart{}, false
	}
	var abilities []gameast.Ability
	var subj *gameast.Filter
	hasTriggered := false
	for _, a := range st.Modification.Args {
		switch v := a.(type) {
		case *gameast.Activated:
			if v != nil && v.Effect != nil && !effectProducesMana(v.Effect) {
				abilities = append(abilities, v)
			}
		case *gameast.Triggered:
			// A granted triggered ability (Harmonic Sliver's "When this
			// permanent enters, destroy target artifact or enchantment",
			// a Background's "Commander creatures you own have
			// 'Whenever this creature attacks a player, ...'"): kept on
			// the recipients' AST, refreshed as permanents enter and at
			// each state-based-action check (refreshGrantedTriggers).
			if v != nil && v.Effect != nil {
				abilities = append(abilities, v)
				hasTriggered = true
			}
		case *gameast.Filter:
			if subj == nil {
				subj = v
			}
		case []interface{}:
			// a ("tail", text) rider: a condition this part doesn't read.
			return borrowPart{}, false
		}
	}
	if len(abilities) == 0 || subj == nil {
		return borrowPart{}, false
	}
	recipients, ok := groupGrantRecipients(*subj)
	if !ok {
		return borrowPart{}, false
	}
	return borrowPart{zone: grantedAbilitiesZone, granted: abilities, recipients: &recipients, hasTriggered: hasTriggered}, true
}

// groupGrantRecipients turns the exporter's subject filter ("tribe:sliver",
// "tribe:other elve", "other", "token_only") into a recipients filter.
func groupGrantRecipients(f gameast.Filter) (gameast.Filter, bool) {
	switch f.Base {
	case "creature", "permanent", "artifact", "land", "enchantment":
	default:
		return gameast.Filter{}, false
	}
	out := gameast.Filter{Base: f.Base, YouControl: f.YouControl}
	for _, x := range f.Extra {
		switch {
		case x == "other":
			out.Extra = append(out.Extra, "another")
		case x == "token_only":
			out.Extra = append(out.Extra, "token")
		case x == "commander_only":
			// "Commander creatures you own" (Backgrounds).
			out.Extra = append(out.Extra, commanderOwnedExtra)
		case strings.HasPrefix(x, "tribe:"):
			t := strings.TrimPrefix(x, "tribe:")
			if rest, ok := strings.CutPrefix(t, "other "); ok {
				out.Extra = append(out.Extra, "another")
				t = rest
			}
			if t == "creature token" {
				out.Base = "creature"
				out.Extra = append(out.Extra, "token")
				continue
			}
			if strings.Contains(t, " ") || t == "" {
				return gameast.Filter{}, false
			}
			// The exporter singularized by dropping the plural "s":
			// "elves" -> "elve", "wolves" -> "wolve".
			if strings.HasSuffix(t, "ve") {
				t = strings.TrimSuffix(t, "ve") + "f"
			}
			out.CreatureTypes = append(out.CreatureTypes, t)
		default:
			return gameast.Filter{}, false
		}
	}
	return out, true
}

// refreshGrantedTriggers keeps the triggered abilities that group grants
// give on every recipient's AST. Triggers fire from the permanents' ASTs at
// any event, so the set is brought up to date at each state-based-action
// check (after anything changed what is on the battlefield) and, for an
// entering permanent, before its enter triggers are looked at. With no
// triggered group grant on the battlefield it is one memo lookup per
// permanent, plus one clearing pass after the last such source leaves.
func refreshGrantedTriggers(gs *GameState) {
	if gs == nil {
		return
	}
	groups := groupBorrowSources(gs)
	active := false
	for _, g := range groups {
		if g.part.hasTriggered {
			active = true
			break
		}
	}
	if !active && !gs.grantedTriggersActive {
		return
	}
	gs.grantedTriggersActive = active
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p != nil {
				refreshBorrowedWith(gs, p, groups)
			}
		}
	}
}

// attachedTriggerHasOwnDispatch: the attached grants whose quoted trigger
// is already dispatched from the Aura's text.
func attachedTriggerHasOwnDispatch(t *gameast.Triggered) bool {
	raw := strings.ToLower(strings.TrimSpace(t.Raw))
	for _, p := range []string{grantedAttackPrefix, grantedCombatDamagePrefix, grantedUntapPrefix} {
		if strings.HasPrefix(raw, strings.TrimPrefix(p, `"`)) {
			return true
		}
	}
	return false
}
