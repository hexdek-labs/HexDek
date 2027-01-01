package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// placeholder_oracle_text.go — the printed text behind a "<per-card:...>"
// placeholder ability.
//
// Cards whose text did not parse export each ability as a placeholder
// ("<per-card:forbidden_orchard_any_color>") and astload keeps their
// printed text in AST.OracleText. When the printed lines line up one to
// one with the abilities, the line at an ability's index is that
// ability's text, and the shared readers can run it: the land mana
// profile reads "{T}: Add one mana of any color." (Forbidden Orchard), and
// an untyped placeholder effect resolves its printed sentence through the
// residual text reader ("target opponent creates a 1/1 colorless Spirit
// creature token"). The enter-trigger doubler / stopper reader
// (etb_trigger_text.go, Elesh Norn) uses oracleTextLines too.

// oracleTextLines returns the card's printed lines (placeholder cards
// only; empty otherwise).
func oracleTextLines(c *Card) []string {
	if c == nil || c.AST == nil || c.AST.OracleText == "" {
		return nil
	}
	var out []string
	for _, l := range strings.Split(c.AST.OracleText, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// placeholderAbilityLine returns the printed line of ability idx when the
// card's printed lines line up one to one with its abilities.
func placeholderAbilityLine(c *Card, idx int) (string, bool) {
	lines := oracleTextLines(c)
	if c == nil || c.AST == nil || len(lines) == 0 || len(lines) != len(c.AST.Abilities) || idx < 0 || idx >= len(lines) {
		return "", false
	}
	return lines[idx], true
}

var reReminderText = regexp.MustCompile(`\s*\([^)]*\)`)

// placeholderEffectText strips a printed line down to its effect: the
// reminder text, an activation cost ("{T}: "), and a trigger condition
// ("Whenever you tap this land for mana, ").
func placeholderEffectText(line string) string {
	s := strings.TrimSpace(reReminderText.ReplaceAllString(line, ""))
	if i := strings.Index(s, ": "); i > 0 && strings.HasPrefix(s, "{") {
		s = s[i+2:]
	}
	low := strings.ToLower(s)
	if strings.HasPrefix(low, "when") || strings.HasPrefix(low, "at ") {
		if i := strings.Index(s, ", "); i > 0 {
			s = s[i+2:]
		}
	}
	return strings.TrimSuffix(strings.TrimSpace(s), ".")
}

var reAddManaSymbols = regexp.MustCompile(`^add ((?:\{[wubrgc]\})+)$`)

// addManaFromText reads "add one mana of any color" / "add {G}{G}" into
// an AddMana effect; nil for anything else.
func addManaFromText(text string) gameast.Effect {
	low := strings.ToLower(strings.TrimSpace(text))
	if low == "add one mana of any color" {
		return &gameast.AddMana{AnyColorCount: 1}
	}
	if m := reAddManaSymbols.FindStringSubmatch(low); m != nil {
		var pool []gameast.ManaSymbol
		for _, sym := range strings.Split(strings.Trim(m[1], "{}"), "}{") {
			pool = append(pool, gameast.ManaSymbol{Raw: "{" + strings.ToUpper(sym) + "}", Color: []string{strings.ToUpper(sym)}})
		}
		return &gameast.AddMana{Pool: pool}
	}
	return nil
}

// effectIsPlaceholder: an ability effect that is only a placeholder.
func effectIsPlaceholder(e gameast.Effect) bool {
	m, ok := e.(*gameast.ModificationEffect)
	return ok && m.ModKind == "untyped_effect" && placeholderAbilityText(modArgString(m.Args, 0))
}

// placeholderManaEffect: the AddMana a placeholder activated ability's
// printed line reads as, or nil.
func placeholderManaEffect(c *Card, idx int) gameast.Effect {
	line, ok := placeholderAbilityLine(c, idx)
	if !ok {
		return nil
	}
	return addManaFromText(placeholderEffectText(line))
}

// placeholderEffectTextFor finds the ability carrying placeholder raw and
// returns its printed effect sentence.
func placeholderEffectTextFor(c *Card, raw string) (string, bool) {
	if c == nil || c.AST == nil {
		return "", false
	}
	for i, ab := range c.AST.Abilities {
		var e gameast.Effect
		switch v := ab.(type) {
		case *gameast.Triggered:
			e = v.Effect
		case *gameast.Activated:
			e = v.Effect
		default:
			continue
		}
		m, ok := e.(*gameast.ModificationEffect)
		if !ok || modArgString(m.Args, 0) != raw {
			continue
		}
		line, ok := placeholderAbilityLine(c, i)
		if !ok {
			return "", false
		}
		return placeholderEffectText(line), true
	}
	return "", false
}

// withPlaceholderManaEffects returns the card's abilities with each
// placeholder activated ability whose printed line adds mana replaced by
// a copy carrying that AddMana.
func withPlaceholderManaEffects(c *Card) []gameast.Ability {
	abs := c.AST.Abilities
	var out []gameast.Ability
	for i, ab := range abs {
		act, ok := ab.(*gameast.Activated)
		if !ok || !effectIsPlaceholder(act.Effect) {
			continue
		}
		e := placeholderManaEffect(c, i)
		if e == nil {
			continue
		}
		if out == nil {
			out = append([]gameast.Ability(nil), abs...)
		}
		cp := *act
		cp.Effect = e
		out[i] = &cp
	}
	if out == nil {
		return abs
	}
	return out
}

// placeholderSpellBody: the body of an instant or sorcery whose abilities
// are only placeholders (Vines of Vastwood): each printed sentence, keyword
// lines skipped, resolves through the residual reader in order. Nil when
// the card has any real ability or no printed text.
func placeholderSpellBody(c *Card) gameast.Effect {
	if c == nil || c.AST == nil || c.AST.OracleText == "" || (!cardHasType(c, "instant") && !cardHasType(c, "sorcery")) {
		return nil
	}
	for _, ab := range c.AST.Abilities {
		switch v := ab.(type) {
		case *gameast.Keyword:
		case *gameast.Static:
			if !placeholderAbilityText(v.Raw) {
				return nil
			}
		default:
			return nil
		}
	}
	var items []gameast.Effect
	for _, line := range oracleTextLines(c) {
		line = strings.TrimSpace(reReminderText.ReplaceAllString(line, ""))
		if line == "" || placeholderKeywordLine(line) {
			continue
		}
		for _, sent := range strings.Split(line, ". ") {
			if sent = strings.TrimSuffix(strings.TrimSpace(sent), "."); sent != "" {
				items = append(items, &gameast.ModificationEffect{ModKind: "parsed_effect_residual", Args: []interface{}{sent}})
			}
		}
	}
	switch len(items) {
	case 0:
		return nil
	case 1:
		return items[0]
	}
	return &gameast.Sequence{Items: items}
}

var rePlaceholderKeywordLine = regexp.MustCompile(`^(?i)(kicker|multikicker|flash|buyback|flashback|entwine|splice onto [a-z]+|replicate|overload|cycling|convoke|delve|affinity for [a-z]+|split second|storm|cascade|retrace|rebound)\b[^.]*$`)

// placeholderKeywordLine: a printed keyword line ("Kicker {G}"), which is
// a casting option, not part of the spell's effect.
func placeholderKeywordLine(line string) bool {
	return rePlaceholderKeywordLine.MatchString(strings.TrimSpace(line))
}

// abilityTextOrPrinted is an ability's own text, or its printed line when
// the ability is a placeholder (Dress Down's "Creatures lose all
// abilities.").
func abilityTextOrPrinted(c *Card, idx int, raw string) string {
	if placeholderAbilityText(raw) {
		if line, ok := placeholderAbilityLine(c, idx); ok {
			return line
		}
	}
	return raw
}
