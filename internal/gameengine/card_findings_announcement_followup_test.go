package gameengine

import (
	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"strings"
	"testing"
)

type auditWildZoneHat struct {
	GreedyHatStub
	calls, pool int
}

func (h *auditWildZoneHat) ChooseMode(gs *GameState, seat int, _ []gameast.Effect) int {
	h.calls++
	h.pool = gs.Seats[seat].ManaPool
	return 0
}
func TestCardFindings_WildspeakerZoneAnnouncement(t *testing.T) {
	gs, _, _, _, _, _ := auditSongGame(t, 61)
	co, err := astload.LoadReader(strings.NewReader("{\"name\":\"Return of the Wildspeaker\",\"oracle_text\":\"Choose one —\\n• Draw cards equal to the greatest power among non-Human creatures you control.\\n• Non-Human creatures you control get +3/+3 until end of turn.\",\"type_line\":\"Instant\",\"mana_cost\":\"{4}{G}\",\"cmc\":5.0,\"colors\":[\"G\"],\"ast\":{\"__ast_type__\":\"CardAST\",\"name\":\"Return of the Wildspeaker\",\"abilities\":[{\"__ast_type__\":\"Static\",\"condition\":null,\"modification\":{\"__ast_type__\":\"Modification\",\"kind\":\"parsed_tail\",\"args\":[\"choose one — • draw cards equal to the greatest power among non-human creatures you control. ; • non-human creatures you control get +3/+3 until end of turn\"],\"layer\":null},\"raw\":\"choose one — • draw cards equal to the greatest power among non-human creatures you control. ; • non-human creatures you control get +3/+3 until end of turn\"}],\"parse_errors\":[],\"fully_parsed\":true,\"morph_cost\":null,\"disguise_cost\":null,\"manifest_token\":false,\"has_morph\":false,\"has_megamorph\":false,\"has_disguise\":false,\"faces\":[]}}"))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := co.Get("Return of the Wildspeaker")
	if !ok {
		t.Fatal("missing Wildspeaker")
	}
	c := &Card{Name: "Return of the Wildspeaker", Owner: 0, Types: []string{"instant"}, CMC: 5, AST: ast}
	gs.Seats[0].Hand = nil
	gs.Seats[0].Exile = []*Card{c}
	gs.Seats[0].ManaPool = 5
	h := &auditWildZoneHat{}
	gs.Seats[0].Hat = h
	_, err = CastFromZone(gs, 0, c, "exile", &ZoneCastPermission{Zone: "exile", Keyword: "static_exile_cast", ManaCost: 5, RequireController: 0}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if h.calls != 1 || h.pool != 5 {
		t.Errorf("AUDIT_MISMATCH: mode choices=%d pool at choice=%d, want 1/5 before payment", h.calls, h.pool)
	}
}
func TestCardFindings_SongZoneAnnouncement(t *testing.T) {
	gs, song, a, _, _, instant := auditSongGame(t, 61)
	gs.Seats[0].Hand = nil
	gs.Seats[0].Exile = []*Card{song}
	perm := &ZoneCastPermission{Zone: "exile", Keyword: "static_exile_cast", ManaCost: 5, RequireController: 0}
	if _, err := CastFromZone(gs, 0, song, "exile", perm, []Target{auditSongTarget(instant)}); err == nil {
		t.Error("AUDIT_MISMATCH: illegal exile-cast target accepted")
	}
	if gs.Seats[0].ManaPool != 5 || !auditSongHas(gs.Seats[0].Exile, song) {
		t.Error("AUDIT_MISMATCH: illegal cast spent mana or moved card")
		return
	}
	if _, err := CastFromZone(gs, 0, song, "exile", perm, []Target{auditSongTarget(a)}); err != nil {
		t.Fatal(err)
	}
	if !auditSongHas(gs.Seats[0].Hand, a) {
		t.Error("AUDIT_MISMATCH: legal exile-cast target not returned")
	}
}
func TestCardFindings_SongGenericCopy(t *testing.T) {
	gs, song, a, _, _, _ := auditSongGame(t, 62)
	gs.Seats[0].Hand = nil
	item := &StackItem{Kind: "spell", Card: song, Controller: 0, Effect: collectSpellEffect(song), Targets: []Target{auditSongTarget(a)}}
	PushStackItem(gs, item)
	src := &Permanent{Controller: 0, Owner: 0, Card: &Card{Name: "Copy effect"}}
	resolveCopySpell(gs, src, &gameast.CopySpell{})
	if len(gs.Stack) != 2 {
		t.Fatalf("want original and copy, got %d", len(gs.Stack))
	}
	copy := gs.Stack[1]
	if len(copy.Targets) != 1 || copy.Targets[0].Card != a {
		t.Error("AUDIT_MISMATCH: spell copy lost its announced target")
		return
	}
	ResolveStackTop(gs)
	ResolveStackTop(gs)
	if !auditSongHas(gs.Seats[0].Hand, a) {
		t.Error("AUDIT_MISMATCH: copied spell did not return original target")
	}
}
