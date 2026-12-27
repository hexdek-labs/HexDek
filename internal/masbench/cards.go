package masbench

import (
	"strings"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/deckparser"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// CardSource builds engine cards from the AST corpus and the card meta DB
// (the same pair the tournament runner loads).
type CardSource struct {
	Corpus *astload.Corpus
	Meta   *deckparser.MetaDB
}

// LoadCardSource loads the AST dataset and, when oraclePath is not empty,
// supplements the meta DB with Scryfall oracle data (power/toughness and
// card faces live there).
func LoadCardSource(astPath, oraclePath string) (*CardSource, error) {
	corpus, err := astload.Load(astPath)
	if err != nil {
		return nil, err
	}
	meta, err := deckparser.LoadMetaFromJSONL(astPath)
	if err != nil {
		return nil, err
	}
	if oraclePath != "" {
		if err := meta.SupplementWithOracleJSON(oraclePath); err != nil {
			return nil, err
		}
	}
	return &CardSource{Corpus: corpus, Meta: meta}, nil
}

// Build returns a fresh card for name, or nil when neither the corpus nor
// the meta DB knows it. Front-face names of two-faced cards resolve too.
func (cs *CardSource) Build(name string) *gameengine.Card {
	if c := deckparser.BuildCardFromName(name, cs.Corpus, cs.Meta); c != nil {
		return c
	}
	if full := cs.fullName(name); full != "" {
		return deckparser.BuildCardFromName(full, cs.Corpus, cs.Meta)
	}
	return nil
}

// fullName finds the "Front // Back" name whose face is name.
func (cs *CardSource) fullName(name string) string {
	if cs.Meta == nil {
		return ""
	}
	want := deckparser.NormalizeName(name)
	for _, m := range cs.Meta.All() {
		if m == nil || !strings.Contains(m.Name, " // ") {
			continue
		}
		for _, face := range strings.Split(m.Name, " // ") {
			if deckparser.NormalizeName(face) == want {
				return m.Name
			}
		}
	}
	return ""
}

// Known reports whether name resolves to a card with an AST.
func (cs *CardSource) Known(name string) bool {
	c := cs.Build(name)
	return c != nil && c.AST != nil
}

// tokenCard builds a token card from a board's token description.
func tokenCard(name string, t *TokenSpec, owner int) *gameengine.Card {
	var types []string
	for _, w := range strings.Fields(strings.ToLower(t.Types)) {
		w = strings.Trim(w, "—-")
		if w != "" {
			types = append(types, w)
		}
	}
	c := &gameengine.Card{
		Name:          name,
		Owner:         owner,
		Types:         append([]string{"token"}, types...),
		BasePower:     t.Power,
		BaseToughness: t.Toughness,
		TypeLine:      strings.ToLower(t.Types),
	}
	for _, r := range strings.ToUpper(t.Colors) {
		switch r {
		case 'W', 'U', 'B', 'R', 'G':
			c.Colors = append(c.Colors, string(r))
		}
	}
	ast := &gameast.CardAST{Name: name, FullyParsed: true}
	for _, kw := range t.Keywords {
		kw = strings.ToLower(strings.TrimSpace(kw))
		if kw == "" {
			continue
		}
		ast.Abilities = append(ast.Abilities, &gameast.Keyword{Name: kw, Raw: kw})
	}
	c.AST = ast
	return c
}
