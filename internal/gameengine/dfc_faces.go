package gameengine

import (
	"regexp"
	"sort"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine/instanceid"
)

// dfc_faces.go — #1305: transforming double-faced cards.
//
// The AST export writes ONE ability list per double-faced row (front
// face's abilities followed by the back face's) and an empty "faces"
// list. So a Delver of Secrets on turn 1 already flew, Westvale Abbey was
// a land with flying, lifelink and haste, and since nothing seeded
// Permanent.FrontFaceAST / BackFaceAST (InitDFCFaces had no production
// caller), TransformPermanent was a "not_dfc" no-op for every card.
//
// Until the exporter emits per-face ASTs, the card builder splits the
// merged list itself, using the per-face oracle text from
// oracle-cards.json (SplitFaceAbilities): each ability's sentence is
// matched against the face texts, and the split point is the one that
// agrees with every matched ability. On the 2026-12-23 export this
// splits all 397 transform and 20 flip rows with no disagreement.
//
// The card then carries both faces (Card.Faces; CR 712.8, each face has
// its own set of characteristics): the front is its AST,
// type line, P/T and colours while it is front face up; entering the
// battlefield seeds the permanent's face ASTs; transforming swaps the
// whole face, not just the abilities.
//
// Modal DFCs (cast as either face) and meld cards keep the merged list
// for now: their back face is reached by a different path
// (SwapToBackFace / meld), which would also need to swap the AST.

// CardFace is one face of a double-faced card.
type CardFace struct {
	Name      string
	TypeLine  string // lowercase, like Card.TypeLine
	Types     []string
	Power     int
	Toughness int
	Colors    []string
	ManaCost  string // printed mana cost; "" for a back face (it has none)
	AST       *gameast.CardAST
}

var (
	dfcReminderRE = regexp.MustCompile(`\([^)]*\)`)
	dfcPunctRE    = regexp.MustCompile(`[^a-z0-9{}~+/ ]`)
	dfcSpaceRE    = regexp.MustCompile(`\s+`)
)

var dfcSelfWords = []string{
	"this creature", "this land", "this artifact", "this enchantment",
	"this permanent", "this saga", "this vehicle", "this planeswalker",
}

// normalizeFaceText lowercases, replaces the card's names and "this
// <type>" with "~", drops reminder text and punctuation.
func normalizeFaceText(s string, names []string) string {
	s = strings.ToLower(s)
	s = strings.NewReplacer("—", "-", "−", "-").Replace(s)
	sorted := append([]string(nil), names...)
	sort.Slice(sorted, func(i, j int) bool { return len(sorted[i]) > len(sorted[j]) })
	for _, n := range sorted {
		if n = strings.ToLower(strings.TrimSpace(n)); n != "" {
			s = strings.ReplaceAll(s, n, "~")
		}
	}
	s = dfcReminderRE.ReplaceAllString(s, "")
	for _, w := range dfcSelfWords {
		s = strings.ReplaceAll(s, w, "~")
	}
	s = dfcPunctRE.ReplaceAllString(s, " ")
	return strings.TrimSpace(dfcSpaceRE.ReplaceAllString(s, " "))
}

func abilityText(ab gameast.Ability) string {
	switch a := ab.(type) {
	case *gameast.Keyword:
		if a.Raw != "" {
			return a.Raw
		}
		return a.Name
	case *gameast.Static:
		return a.Raw
	case *gameast.Activated:
		return a.Raw
	case *gameast.Triggered:
		return a.Raw
	}
	return ""
}

// SplitFaceAbilities splits a merged two-face ability list into the front
// and back face's abilities. ok=false when no split point agrees with
// every ability whose text names exactly one face, or when either face
// would be empty of matched text.
func SplitFaceAbilities(ast *gameast.CardAST, frontText, backText string, names []string) (front, back *gameast.CardAST, ok bool) {
	if ast == nil || len(ast.Abilities) == 0 {
		return nil, nil, false
	}
	ft := normalizeFaceText(frontText, names)
	bt := normalizeFaceText(backText, names)
	// side[i]: 0 front only, 1 back only, 2 both or neither.
	side := make([]int, len(ast.Abilities))
	frontHits, backHits := 0, 0
	for i, ab := range ast.Abilities {
		r := normalizeFaceText(abilityText(ab), names)
		inF := r != "" && !strings.HasPrefix(r, "<") && strings.Contains(ft, r)
		inB := r != "" && !strings.HasPrefix(r, "<") && strings.Contains(bt, r)
		switch {
		case inF && !inB:
			side[i] = 0
			frontHits++
		case inB && !inF:
			side[i] = 1
			backHits++
		default:
			side[i] = 2
		}
	}
	if backHits == 0 {
		return nil, nil, false // nothing identifiably the back face's
	}
	// The split point k: abilities [0,k) are the front face's. Choose the
	// smallest k after the last front-only ability; every back-only
	// ability must come after it.
	k := 0
	for i, s := range side {
		if s == 0 {
			k = i + 1
		}
	}
	for i := 0; i < k; i++ {
		if side[i] == 1 {
			return nil, nil, false // the faces interleave: don't guess
		}
	}
	// Abilities matching neither face that sit between the last front-only
	// and the first back-only one stay with the front (printed order).
	cut := len(ast.Abilities)
	for i := k; i < len(side); i++ {
		if side[i] == 1 {
			cut = i
			break
		}
	}
	if cut < k {
		cut = k
	}
	front = shallowCardAST(ast, ast.Abilities[:cut])
	back = shallowCardAST(ast, ast.Abilities[cut:])
	return front, back, len(back.Abilities) > 0
}

func shallowCardAST(src *gameast.CardAST, abs []gameast.Ability) *gameast.CardAST {
	cp := *src
	cp.Abilities = append([]gameast.Ability(nil), abs...)
	cp.Faces = nil
	return &cp
}

// IsTransformingDFC: a card whose two faces were split for transforming
// (layout transform / flip).
func (c *Card) IsTransformingDFC() bool {
	return c != nil && len(c.Faces) == 2 && (c.FaceLayout == "transform" || c.FaceLayout == "flip") &&
		c.Faces[0].AST != nil && c.Faces[1].AST != nil
}

// applyCardFace puts face i's characteristics on the card.
func applyCardFace(c *Card, i int) {
	if c == nil || i < 0 || i >= len(c.Faces) {
		return
	}
	f := c.Faces[i]
	if f.AST != nil {
		c.AST = f.AST
	}
	if f.TypeLine != "" {
		c.TypeLine = f.TypeLine
	}
	if len(f.Types) > 0 {
		c.Types = append([]string(nil), f.Types...)
	}
	c.BasePower = f.Power
	c.BaseToughness = f.Toughness
	c.Colors = append([]string(nil), f.Colors...)
	if c.Faces[0].ManaCost != "" {
		// Faces carry their printed costs: the face up is the card's cost.
		// A back face has none, so it adds no devotion.
		c.ManaCostString = f.ManaCost
	}
	c.ActiveFace = instanceid.FaceIndex(i)
}

// InitTransformFaces seeds an entering permanent's face ASTs from its
// card, front face up (CR 712.14: "A double-faced card put onto the
// battlefield from a zone other than the stack enters the battlefield with
// its front face up by default"; a cast one resolves front face up too).
func InitTransformFaces(p *Permanent) {
	if p == nil || p.Card == nil || !p.Card.IsTransformingDFC() || p.FrontFaceAST != nil {
		return
	}
	if !p.Transformed {
		applyCardFace(p.Card, 0)
	}
	InitDFCFaces(p, p.Card.Faces[0].AST, p.Card.Faces[1].AST, p.Card.Name, p.Card.Name)
}

// transformOtherRE: the transform names an object other than the source —
// "whenever a Werewolf you control enters, you may transform it" (Vildin-
// Pack Alpha), "transform target Incubator token". The parser files these
// as transform_self; before #1305 the source never had faces, so the
// misread was inert. Now it would turn the SOURCE over, so they are skipped
// until the referent is carried.
var transformOtherRE = regexp.MustCompile(`(?i)(?:whenever (?:a|an|another|one or more) [^.]*?(?:enters|dies|attacks)[^.]*?transform (?:it|them|that creature)\b|transform (?:target|each|all|up to))`)

func transformNamesAnotherObject(raw string) bool {
	return raw != "" && transformOtherRE.MatchString(raw)
}

// transformedFaceName is the name of a transforming DFC's face that's up,
// or "" for any other card.
func transformedFaceName(c *Card) string {
	if c == nil || !c.IsTransformingDFC() {
		return ""
	}
	i := int(c.ActiveFace)
	if i < 0 || i >= len(c.Faces) {
		return ""
	}
	return c.Faces[i].Name
}
