package gameengine

import "github.com/hexdek/hexdek/internal/gameengine/instanceid"

// mdfc_faces.go — #1305: modal double-faced cards on the battlefield.
//
// The AST export writes one merged ability list for a modal DFC, so a
// Pathway land had both faces' mana abilities: Brightclimb Pathway //
// Grimclimb Pathway tapped for {W} or {B} whichever face was up, and a
// creature front (Tangled Florahedron) kept its land back face's "{T}: Add
// {G}". The card builder now splits a modal DFC's AST into its two faces
// (deckparser.AttachTransformFaces) but leaves the merged list on the card:
// in a hand or library the land-play and cast-face code read both faces.
//
// CR 712.8f: "While a modal double-faced spell is on the stack or a modal
// double-faced permanent is on the battlefield, it has only the
// characteristics of the face that's up." So a modal DFC entering the
// battlefield takes the face-up face's AST, and leaving it takes the merged
// list back. CR 712.12: a player playing one as a land chooses which land
// face is up (ChooseModalLandFace).

// IsModalDFCSplit: a modal DFC whose two faces were split by the card
// builder.
func (c *Card) IsModalDFCSplit() bool {
	return c != nil && len(c.Faces) == 2 && c.FaceLayout == "modal_dfc" &&
		c.Faces[0].AST != nil && c.Faces[1].AST != nil
}

// applyModalFaceAST puts face i's abilities on a modal DFC.
func applyModalFaceAST(c *Card, i int) {
	if !c.IsModalDFCSplit() || i < 0 || i > 1 {
		return
	}
	c.AST = c.Faces[i].AST
	c.ActiveFace = instanceid.FaceIndex(i)
}

// ApplyModalBattlefieldFace gives a modal DFC entering the battlefield the
// abilities of its face-up face. A card already showing one face (the back
// face, put up by SwapToBackFace, or a land face chosen on play) keeps it;
// otherwise it is front face up (CR 712.14).
func ApplyModalBattlefieldFace(c *Card) {
	if !c.IsModalDFCSplit() {
		return
	}
	if c.AST == c.Faces[0].AST || c.AST == c.Faces[1].AST {
		return
	}
	applyModalFaceAST(c, 0)
}

// revertModalMergedAST: a modal DFC leaving the battlefield has its merged
// list again (CR 712.8a: only the front face's characteristics outside the
// battlefield and stack; the merged list is what the hand / library code
// reads both faces from).
func revertModalMergedAST(c *Card) {
	if !c.IsModalDFCSplit() || c.ModalMergedAST == nil {
		return
	}
	c.AST = c.ModalMergedAST
	c.ActiveFace = instanceid.Front
}

// ModalLandFaces reports whether a modal DFC has a land on both faces (the
// Pathways, Hengegate Pathway // Mistgate Pathway, ...).
func ModalLandFaces(c *Card) bool {
	return c.IsModalDFCSplit() && MDFCFrontFaceIsLand(c) && MDFCBackFaceIsLand(c)
}

// ChooseModalLandFace picks the face (0 front, 1 back) to play a land/land
// modal DFC with (CR 712.12): the face whose colours cover more of the
// coloured pips in the seat's hand and command zone that its other lands
// don't already make. Ties go to the front face.
func ChooseModalLandFace(gs *GameState, seatIdx int, c *Card) int {
	if !ModalLandFaces(c) || gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return 0
	}
	seat := gs.Seats[seatIdx]
	var have uint8
	for _, p := range seat.Battlefield {
		if p == nil || p.Card == nil || p.Card == c || !p.IsLand() {
			continue
		}
		m, _ := landProducedProfileOn(gs, p)
		have |= m
	}
	var want [6]int
	for _, card := range append(append([]*Card(nil), seat.Hand...), seat.CommandZone...) {
		if card == nil || card == c {
			continue
		}
		req := ParseCostRequirements(card.ManaCostString)
		for slot, n := range req.Pure {
			want[slot] += n
		}
	}
	score := func(face int) int {
		probe := *c
		probe.AST = c.Faces[face].AST
		probe.TypeLine = c.Faces[face].TypeLine
		probe.Types = c.Faces[face].Types
		probe.landProfileReady, probe.ProducedColorsReady, probe.oracleTextAST = false, false, nil
		mask, _ := landProducedProfile(&probe)
		s := 0
		for slot := 0; slot < 5; slot++ {
			if mask&(1<<slot) != 0 && have&(1<<slot) == 0 {
				s += want[slot]
			}
		}
		return s
	}
	if score(1) > score(0) {
		return 1
	}
	return 0
}

// UseModalFrontLandFace puts a land/land modal DFC onto the battlefield
// front face up: the front face's types and abilities only.
func UseModalFrontLandFace(c *Card) {
	if !ModalLandFaces(c) {
		return
	}
	f := c.Faces[0]
	if f.Name != "" {
		c.Name = f.Name
	}
	if len(f.Types) > 0 {
		c.Types = append([]string(nil), f.Types...)
	}
	if f.TypeLine != "" {
		c.TypeLine = f.TypeLine
	}
	c.CastingBackFace = false
	applyModalFaceAST(c, 0)
}
