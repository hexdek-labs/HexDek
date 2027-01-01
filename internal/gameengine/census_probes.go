package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// census_probes.go — two questions the corpus census (cmd/hexdek-census)
// asks the engine, so a card whose every ability is typed but does nothing
// is not counted as fully compiled. Never called during a game.

// EffectKindUnread reports whether this effect node, resolved on the
// probe board, falls to an unhandled path (the parser_gap log): a typed
// label with no reader, or a reader that cannot do these arguments.
func EffectKindUnread(ast *gameast.CardAST, kind string, args []interface{}) (unread bool) {
	if kind == "" {
		return false
	}
	defer func() {
		if r := recover(); r != nil {
			unread = false // a reader exists; it only failed on the synthetic board
		}
	}()
	gs, src := probeBoard()
	if ast != nil {
		// Readers that look at their source's own text (library_tuck reads
		// "from your graveyard") see the real card.
		src.Card = &Card{Name: ast.Name, Owner: 0, Types: src.Card.Types, AST: ast, BasePower: 2, BaseToughness: 2}
	}
	resolveModificationEffect(gs, src, &gameast.ModificationEffect{ModKind: kind, Args: args})
	return src.Flags["parser_gap"] > 0
}

// SpellWithoutBody reports an instant or sorcery the engine resolves doing
// nothing: no spell body, and not a placeholder (counted separately) or a
// modal / spree spell (chosen on another path).
func SpellWithoutBody(ast *gameast.CardAST) bool {
	if ast == nil || len(ast.Abilities) == 0 {
		return false
	}
	for _, ab := range ast.Abilities {
		if kw, ok := ab.(*gameast.Keyword); ok {
			switch strings.ToLower(strings.TrimSpace(kw.Name)) {
			case "spree", "escalate", "entwine":
				return false
			}
		}
		if raw := strings.TrimSpace(abilityRawText(ab)); strings.HasPrefix(raw, "<") || strings.HasPrefix(raw, "•") {
			return false
		}
	}
	if spellHasModes(ast) {
		return false
	}
	return collectSpellEffect(&Card{Name: ast.Name, Types: []string{"instant"}, AST: ast}) == nil
}

func abilityRawText(ab gameast.Ability) string {
	switch a := ab.(type) {
	case *gameast.Static:
		return a.Raw
	case *gameast.Triggered:
		return a.Raw
	case *gameast.Activated:
		return a.Raw
	case *gameast.Keyword:
		return a.Raw
	}
	return ""
}
