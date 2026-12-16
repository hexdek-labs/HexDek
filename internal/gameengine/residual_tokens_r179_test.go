package gameengine

import (
	"math/rand"
	"strings"
	"testing"
)

// residual_tokens_r179_test.go — regressions for resolveTokensResidual.
//
// Every arm asserted here was CALIBRATED: the arm was stubbed out (made to
// return false / skip its mutation), the test was confirmed RED, and the arm
// restored to green. The refusal tests are calibrated the other way — the
// reject guard was removed and the test confirmed red.

// -----------------------------------------------------------------------------
// Fixtures
// -----------------------------------------------------------------------------

func rtGame(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	gs := NewGameState(4, rand.New(rand.NewSource(7)), nil)
	gs.Active = 0
	gs.Phase = "precombat_main"
	for _, s := range gs.Seats {
		s.Life = 40
	}
	src := addBattlefield(gs, 0, "Residual Source", 2, 2, "creature", "human")
	src.Card.TypeLine = "Creature — Human"
	return gs, src
}

// rtNewPerms returns the permanents seat 0 gained after `before`.
func rtNewPerms(gs *GameState, before int) []*Permanent {
	bf := gs.Seats[0].Battlefield
	if len(bf) <= before {
		return nil
	}
	return bf[before:]
}

// rtRun resolves `body` and returns (handled, newly created permanents).
func rtRun(t *testing.T, gs *GameState, src *Permanent, body string) (bool, []*Permanent) {
	t.Helper()
	before := len(gs.Seats[0].Battlefield)
	ok := resolveTokensResidual(gs, src, body)
	created := rtNewPerms(gs, before)
	if ok && len(created) == 0 {
		t.Fatalf("resolveTokensResidual(%q) returned TRUE but created nothing — "+
			"the log-and-claim bug class this handler exists to remove", body)
	}
	return ok, created
}

func rtCountNamed(gs *GameState, name string) int {
	n := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p != nil && p.Card != nil && p.Card.Name == name {
			n++
		}
	}
	return n
}

func rtHasType(p *Permanent, want string) bool {
	if p == nil || p.Card == nil {
		return false
	}
	for _, t := range p.Card.Types {
		if t == want {
			return true
		}
	}
	return false
}

// -----------------------------------------------------------------------------
// Arm: plain creature token — P/T, color, subtype, type line
// -----------------------------------------------------------------------------

func TestResidualTokens_PlainCreatureToken(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src, "create a 1/1 white soldier creature token")
	if !ok {
		t.Fatal("expected handled")
	}
	if len(created) != 1 {
		t.Fatalf("want 1 token, got %d", len(created))
	}
	tok := created[0]
	if tok.Power() != 1 || tok.Toughness() != 1 {
		t.Errorf("want 1/1, got %d/%d", tok.Power(), tok.Toughness())
	}
	if !tok.IsToken() || !tok.IsCreature() {
		t.Errorf("want a creature token, got types %v", tok.Card.Types)
	}
	if !rtHasType(tok, "soldier") {
		t.Errorf("want Soldier subtype in Types, got %v", tok.Card.Types)
	}
	if len(tok.Card.Colors) != 1 || tok.Card.Colors[0] != "W" {
		t.Errorf("want white, got colors %v — a colorless token breaks every "+
			"color-matters payoff", tok.Card.Colors)
	}
	// TypeLine matters: permanentHasSubtype (and the tribal-lord predicates
	// built on it) read the printed type line, not Types.
	if !strings.Contains(strings.ToLower(tok.Card.TypeLine), "soldier") {
		t.Errorf("want Soldier on the type line, got %q", tok.Card.TypeLine)
	}
	if !permanentHasSubtype(tok, "soldier") {
		t.Error("permanentHasSubtype(soldier) false — tribal payoffs would miss it")
	}
}

func TestResidualTokens_MulticolorAndMultiSubtype(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create a 1/1 white human soldier creature token")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	if !rtHasType(created[0], "human") || !rtHasType(created[0], "soldier") {
		t.Errorf("want both subtypes, got %v", created[0].Card.Types)
	}

	gs2, src2 := rtGame(t)
	ok, created = rtRun(t, gs2, src2,
		"create a 1/1 green and white citizen creature token")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	got := strings.Join(created[0].Card.Colors, "")
	if got != "GW" {
		t.Errorf("want GW, got %q", got)
	}
}

func TestResidualTokens_ColorlessStaysColorless(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create a 2/2 colorless assembly-worker artifact creature token")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	if len(created[0].Card.Colors) != 0 {
		t.Errorf("want colorless, got %v", created[0].Card.Colors)
	}
	if !created[0].IsArtifact() {
		t.Errorf("want an artifact creature, got %v", created[0].Card.Types)
	}
}

func TestResidualTokens_TrailingColorClause(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create an 8/8 beast creature token that's red, green, and white")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	got := strings.Join(created[0].Card.Colors, "")
	if got != "RGW" {
		t.Errorf("want RGW, got %q", got)
	}
}

func TestResidualTokens_AllColors(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create a 2/2 citizen creature token that's all colors")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	if strings.Join(created[0].Card.Colors, "") != "WUBRG" {
		t.Errorf("want WUBRG, got %v", created[0].Card.Colors)
	}
}

// -----------------------------------------------------------------------------
// Arm: printed count word
// -----------------------------------------------------------------------------

func TestResidualTokens_PluralCount(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create two 1/1 green saproling creature tokens")
	if !ok {
		t.Fatal("expected handled")
	}
	if len(created) != 2 {
		t.Fatalf("want 2 tokens, got %d", len(created))
	}

	gs2, src2 := rtGame(t)
	_, created = rtRun(t, gs2, src2,
		"create three 1/1 white soldier creature tokens")
	if len(created) != 3 {
		t.Fatalf("want 3 tokens, got %d", len(created))
	}
}

func TestResidualTokens_TrailingInsteadStripped(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create a 4/4 white angel creature token with flying instead")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
}

// -----------------------------------------------------------------------------
// Arm: keywords via SetKeywordFlags (layer-aware)
// -----------------------------------------------------------------------------

func TestResidualTokens_KeywordsGranted(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create a 4/4 white angel creature token with flying and vigilance")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	tok := created[0]
	for _, kw := range []string{"flying", "vigilance"} {
		if !keywordActive(gs, tok, kw) {
			t.Errorf("token lacks %s — the LAYER query is what combat reads, "+
				"so a raw-flag-only stamp would not count", kw)
		}
	}
}

func TestResidualTokens_MultiwordKeyword(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create a 2/2 red dwarf berserker creature token with first strike")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	if !keywordActive(gs, created[0], "first strike") {
		t.Error("want first strike")
	}
}

// An unrecognized keyword must REFUSE the whole clause rather than mint a
// token that silently lacks it.
func TestResidualTokens_UnknownKeywordRefuses(t *testing.T) {
	gs, src := rtGame(t)
	before := len(gs.Seats[0].Battlefield)
	if resolveTokensResidual(gs, src,
		"create a 1/1 green elf creature token with protection from blue") {
		t.Error("want refusal for a keyword the engine cannot grant")
	}
	if len(gs.Seats[0].Battlefield) != before {
		t.Error("refusal mutated the battlefield")
	}
}

// -----------------------------------------------------------------------------
// Arm: tapped / tapped-and-attacking
// -----------------------------------------------------------------------------

func TestResidualTokens_TappedModifier(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create a tapped 2/2 black zombie creature token")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	if !created[0].Tapped {
		t.Error("want the token tapped")
	}
}

func TestResidualTokens_TappedAndAttackingDuringCombat(t *testing.T) {
	gs, src := rtGame(t)
	gs.Step = "declare_attackers"
	// A live combat: one of our creatures is already attacking seat 2.
	atk := addBattlefield(gs, 0, "Vanguard", 2, 2, "creature")
	MarkEnteredAttacking(atk)
	SetAttackerDefender(atk, 2)

	ok, created := rtRun(t, gs, src,
		"create a 1/1 red goblin creature token that's tapped and attacking")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	tok := created[0]
	if !tok.Tapped {
		t.Error("want tapped")
	}
	if !tok.IsAttacking() {
		t.Error("want the token attacking")
	}
	if tok.Flags[flagEnteredAttacking] != 1 {
		t.Error("want the entered-attacking marker so the §508 legality " +
			"carve-out applies")
	}
	if d, okd := AttackerDefender(tok); !okd || d != 2 {
		t.Errorf("want defender seat 2, got %d (ok=%v)", d, okd)
	}
}

// Outside combat there is nothing to attack: the token still enters (tapped),
// but no stale attacking flag is left behind for the next combat to read.
func TestResidualTokens_AttackingOutsideCombatLeavesNoFlag(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create a 1/1 red goblin creature token that's tapped and attacking")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	if !created[0].Tapped {
		t.Error("want tapped")
	}
	if created[0].IsAttacking() {
		t.Error("a token minted out of combat must not carry an attacking flag")
	}
}

// -----------------------------------------------------------------------------
// Arm: named tokens (both idioms)
// -----------------------------------------------------------------------------

func TestResidualTokens_NamedSuffix(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create a 2/2 colorless wizard soldier creature token named cadet")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	if created[0].Card.Name != "Cadet" {
		t.Errorf("want name Cadet, got %q", created[0].Card.Name)
	}
}

func TestResidualTokens_NamePrefixLegendary(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create marit lage, a legendary 20/20 black avatar creature token "+
			"with flying and indestructible")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	tok := created[0]
	if tok.Card.Name != "Marit Lage" {
		t.Errorf("want Marit Lage, got %q", tok.Card.Name)
	}
	if tok.Power() != 20 || tok.Toughness() != 20 {
		t.Errorf("want 20/20, got %d/%d", tok.Power(), tok.Toughness())
	}
	if !tok.IsLegendary() {
		t.Error("want the legendary supertype")
	}
	if !keywordActive(gs, tok, "flying") || !keywordActive(gs, tok, "indestructible") {
		t.Error("want flying + indestructible")
	}
}

// A multi-comma name must survive intact.
func TestResidualTokens_NamePrefixWithCommas(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create voja, friend to elves, a legendary 3/3 green and white wolf creature token")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	if created[0].Card.Name != "Voja, Friend To Elves" {
		t.Errorf("got name %q", created[0].Card.Name)
	}
}

// -----------------------------------------------------------------------------
// Arm: predefined artifact tokens
// -----------------------------------------------------------------------------

func TestResidualTokens_PredefinedArtifactTokens(t *testing.T) {
	cases := []struct {
		body string
		name string
	}{
		{"create a treasure token", "Treasure Token"},
		{"create a food token", "Food Token"},
		{"create a clue token", "Clue Token"},
		{"create a blood token", "Blood Token"},
		{"create a map token", "Map Token"},
		{"create a junk token", "Junk Token"},
	}
	for _, c := range cases {
		gs, src := rtGame(t)
		ok, created := rtRun(t, gs, src, c.body)
		if !ok || len(created) != 1 {
			t.Fatalf("%q: handled=%v created=%d", c.body, ok, len(created))
		}
		if created[0].Card.Name != c.name {
			t.Errorf("%q: want %s, got %q", c.body, c.name, created[0].Card.Name)
		}
		if !created[0].IsArtifact() {
			t.Errorf("%q: want an artifact token, got %v", c.body, created[0].Card.Types)
		}
	}
}

func TestResidualTokens_PredefinedCountAndTapped(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src, "create two food tokens")
	if !ok || len(created) != 2 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}

	gs2, src2 := rtGame(t)
	_, created = rtRun(t, gs2, src2, "create a tapped powerstone token")
	if len(created) != 1 || !created[0].Tapped {
		t.Fatalf("want one tapped Powerstone, got %d", len(created))
	}
}

// The Clue/Food/Blood/Map tokens must be the REAL predefined tokens, i.e. the
// ones ActivatePredefinedTokenAbility can execute. A generic artifact token
// named "Food" would look right and do nothing.
func TestResidualTokens_PredefinedFoodIsActivatable(t *testing.T) {
	gs, src := rtGame(t)
	_, created := rtRun(t, gs, src, "create a food token")
	if len(created) != 1 {
		t.Fatalf("want 1 token, got %d", len(created))
	}
	if sub := predefinedTokenSacSubtype(created[0]); sub != "food" {
		t.Errorf("want the predefined food token (activatable sac ability), got %q", sub)
	}
}

// -----------------------------------------------------------------------------
// Arm: count phrases
// -----------------------------------------------------------------------------

func TestResidualTokens_ForEachNounYouControl(t *testing.T) {
	gs, src := rtGame(t)
	for i := 0; i < 3; i++ {
		e := addBattlefield(gs, 0, "Llanowar Elves", 1, 1, "creature", "elf")
		e.Card.TypeLine = "Creature — Elf Druid"
	}
	ok, created := rtRun(t, gs, src,
		"create a 1/1 green elf warrior creature token for each elf you control")
	if !ok {
		t.Fatal("expected handled")
	}
	if len(created) != 3 {
		t.Fatalf("want 3 tokens (one per Elf), got %d", len(created))
	}
}

func TestResidualTokens_NumberOfOpponents(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create a number of 2/2 white knight creature tokens with vigilance "+
			"equal to the number of opponents you have")
	if !ok {
		t.Fatal("expected handled")
	}
	if len(created) != 3 {
		t.Fatalf("4-player table: want 3 tokens, got %d", len(created))
	}
	if !keywordActive(gs, created[0], "vigilance") {
		t.Error("want vigilance on the counted tokens too")
	}
}

func TestResidualTokens_DevotionCount(t *testing.T) {
	gs, src := rtGame(t)
	p := addBattlefield(gs, 0, "White Weenie", 1, 1, "creature")
	p.Card.ManaCostString = "{W}{W}"
	ok, created := rtRun(t, gs, src,
		"create a number of 1/1 white soldier creature tokens equal to your devotion to white")
	if !ok {
		t.Fatal("expected handled")
	}
	if len(created) != 2 {
		t.Fatalf("devotion 2: want 2 tokens, got %d", len(created))
	}
}

func TestResidualTokens_CounterOnSourceCount(t *testing.T) {
	gs, src := rtGame(t)
	src.AddCounter("+1/+1", 4)
	ok, created := rtRun(t, gs, src,
		"create a 1/1 green saproling creature token for each +1/+1 counter on this creature")
	if !ok {
		t.Fatal("expected handled")
	}
	if len(created) != 4 {
		t.Fatalf("want 4 tokens, got %d", len(created))
	}
}

func TestResidualTokens_XPowerToughness(t *testing.T) {
	gs, src := rtGame(t)
	for i := 0; i < 5; i++ {
		addBattlefield(gs, 0, "Forest", 0, 0, "land", "forest")
	}
	ok, created := rtRun(t, gs, src,
		"create an x/x green wurm creature token, where x is the number of lands you control")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	if created[0].Power() != 5 || created[0].Toughness() != 5 {
		t.Errorf("want 5/5, got %d/%d", created[0].Power(), created[0].Toughness())
	}
}

func TestResidualTokens_XCount(t *testing.T) {
	gs, src := rtGame(t)
	for i := 0; i < 2; i++ {
		addBattlefield(gs, 0, "Forest", 0, 0, "land", "forest")
	}
	ok, created := rtRun(t, gs, src,
		"create x treasure tokens, where x is the number of lands you control")
	if !ok {
		t.Fatal("expected handled")
	}
	if len(created) != 2 {
		t.Fatalf("want 2 Treasures, got %d", len(created))
	}
}

// An X with no "where x is" clause has no resolvable value — refuse.
func TestResidualTokens_XWithoutDefinitionRefuses(t *testing.T) {
	gs, src := rtGame(t)
	before := len(gs.Seats[0].Battlefield)
	if resolveTokensResidual(gs, src,
		"create an x/x black demon creature token with flying") {
		t.Error("want refusal: X is undefined in this clause")
	}
	if len(gs.Seats[0].Battlefield) != before {
		t.Error("refusal mutated the battlefield")
	}
}

func TestResidualTokens_UnrecognizedCountRefuses(t *testing.T) {
	gs, src := rtGame(t)
	for _, body := range []string{
		"create a number of treasure tokens equal to the result",
		"create a 1/1 white soldier creature token for each permanent exiled this way",
		"create x treasure tokens, where x is that spell's mana value",
	} {
		before := len(gs.Seats[0].Battlefield)
		if resolveTokensResidual(gs, src, body) {
			t.Errorf("%q: want refusal for an unresolvable count", body)
		}
		if len(gs.Seats[0].Battlefield) != before {
			t.Errorf("%q: refusal mutated the battlefield", body)
		}
	}
}

// -----------------------------------------------------------------------------
// Canonical-helper delegation — the doubler chain
// -----------------------------------------------------------------------------

// Doubling Season must double a residual creature token. This is the proof
// that the arm goes through CreateDoubledTokens / FireCreateTokenEvent and
// not a raw mint loop (the canonical-helper-bypass bug class).
func TestResidualTokens_TokenDoublerApplies(t *testing.T) {
	gs, src := rtGame(t)
	addDoublerSource(gs, 0, "Doubling Season", RegisterDoublingSeason)

	ok, created := rtRun(t, gs, src,
		"create two 1/1 green saproling creature tokens")
	if !ok {
		t.Fatal("expected handled")
	}
	if len(created) != 4 {
		t.Fatalf("Doubling Season: want 4 Saprolings from \"two\", got %d — "+
			"a raw mint loop would have produced 2", len(created))
	}
}

func TestResidualTokens_PredefinedDoublerApplies(t *testing.T) {
	gs, src := rtGame(t)
	addDoublerSource(gs, 0, "Doubling Season", RegisterDoublingSeason)

	ok, _ := rtRun(t, gs, src, "create a treasure token")
	if !ok {
		t.Fatal("expected handled")
	}
	if n := rtCountNamed(gs, "Treasure Token"); n != 2 {
		t.Fatalf("Doubling Season: want 2 Treasures, got %d", n)
	}
}

func TestResidualTokens_TokensCreatedCounted(t *testing.T) {
	gs, src := rtGame(t)
	if _, _ = rtRun(t, gs, src, "create two 1/1 white soldier creature tokens"); true {
	}
	if gs.Seats[0].Turn.TokensCreated != 2 {
		t.Errorf("want TokensCreated=2 (the token-matters bookkeeping the "+
			"canonical minter maintains), got %d", gs.Seats[0].Turn.TokensCreated)
	}
}

// -----------------------------------------------------------------------------
// Arm: amass
// -----------------------------------------------------------------------------

func TestResidualTokens_Amass(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src, "amass orcs 3")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	army := created[0]
	if !rtHasType(army, "army") || !rtHasType(army, "orc") {
		t.Errorf("want an Orc Army, got %v", army.Card.Types)
	}
	if len(army.Card.Colors) != 1 || army.Card.Colors[0] != "B" {
		t.Errorf("the Army token is black, got %v", army.Card.Colors)
	}
	if army.Counters["+1/+1"] != 3 {
		t.Errorf("want 3 +1/+1 counters, got %d", army.Counters["+1/+1"])
	}
}

// amass grows the SAME Army rather than making a second one.
func TestResidualTokens_AmassGrowsExistingArmy(t *testing.T) {
	gs, src := rtGame(t)
	if ok, _ := rtRun(t, gs, src, "amass zombies 2"); !ok {
		t.Fatal("first amass not handled")
	}
	before := len(gs.Seats[0].Battlefield)
	if !resolveTokensResidual(gs, src, "amass zombies 2") {
		t.Fatal("second amass not handled")
	}
	if len(gs.Seats[0].Battlefield) != before {
		t.Error("second amass created a second Army")
	}
	var army *Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if rtHasType(p, "army") {
			army = p
		}
	}
	if army == nil || army.Counters["+1/+1"] != 4 {
		t.Fatalf("want one Army with 4 counters, got %v", army)
	}
}

// The amass counters go through the §616 chain, so Doubling Season doubles
// them (proof of the canonical Amass delegation, not a raw AddCounter).
func TestResidualTokens_AmassCounterDoublerApplies(t *testing.T) {
	gs, src := rtGame(t)
	addDoublerSource(gs, 0, "Doubling Season", RegisterDoublingSeason)
	ok, created := rtRun(t, gs, src, "amass goblins 1")
	if !ok || len(created) == 0 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	var army *Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if rtHasType(p, "army") {
			army = p
		}
	}
	if army == nil || army.Counters["+1/+1"] != 2 {
		t.Fatalf("Doubling Season: want 2 counters on the Army, got %v", army)
	}
}

// "amass-tribe-x" is a scaffold placeholder with neither a tribe nor a count.
func TestResidualTokens_AmassPlaceholderRefuses(t *testing.T) {
	gs, src := rtGame(t)
	for _, body := range []string{"amass-tribe-x", "amass orcs x"} {
		before := len(gs.Seats[0].Battlefield)
		if resolveTokensResidual(gs, src, body) {
			t.Errorf("%q: want refusal", body)
		}
		if len(gs.Seats[0].Battlefield) != before {
			t.Errorf("%q: refusal mutated the battlefield", body)
		}
	}
}

// -----------------------------------------------------------------------------
// Arm: incubate
// -----------------------------------------------------------------------------

func TestResidualTokens_Incubate(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src, "incubate 2")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	tok := created[0]
	if !rtHasType(tok, "incubator") || !tok.IsToken() {
		t.Errorf("want an Incubator token, got %v", tok.Card.Types)
	}
	if tok.Counters["+1/+1"] != 2 {
		t.Errorf("want 2 +1/+1 counters, got %d", tok.Counters["+1/+1"])
	}
}

// -----------------------------------------------------------------------------
// Arm: token copy of the source
// -----------------------------------------------------------------------------

func TestResidualTokens_SelfTokenCopy(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create a token that's a copy of this creature")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	cp := created[0]
	if cp.Card.DisplayName() != src.Card.DisplayName() {
		t.Errorf("want a copy of %q, got %q",
			src.Card.DisplayName(), cp.Card.DisplayName())
	}
	if !cp.IsToken() {
		t.Error("the copy must be a token")
	}
	if cp.Card == src.Card {
		t.Error("the copy must not share the source's Card pointer")
	}
}

func TestResidualTokens_TappedSelfTokenCopy(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create a tapped token that's a copy of this creature")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	if !created[0].Tapped {
		t.Error("want the copy tapped")
	}
}

// Every other copy wording names a referent this handler cannot resolve.
func TestResidualTokens_ForeignCopyRefuses(t *testing.T) {
	gs, src := rtGame(t)
	for _, body := range []string{
		"create a token that's a copy of that creature",
		"create a tapped and attacking token that's a copy of it",
		"create two tokens that are copies of the exiled card",
		"create a token that's a copy of that card, except it's a 5/5 black demon",
	} {
		before := len(gs.Seats[0].Battlefield)
		if resolveTokensResidual(gs, src, body) {
			t.Errorf("%q: want refusal (unresolvable copy referent)", body)
		}
		if len(gs.Seats[0].Battlefield) != before {
			t.Errorf("%q: refusal mutated the battlefield", body)
		}
	}
}

// -----------------------------------------------------------------------------
// Arm: comma / conjunction lists of different tokens
// -----------------------------------------------------------------------------

func TestResidualTokens_CommaList(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create a 2/2 green wolf creature token, a 3/3 green beast creature token, "+
			"and a 4/4 green beast creature token")
	if !ok {
		t.Fatal("expected handled")
	}
	if len(created) != 3 {
		t.Fatalf("want 3 tokens, got %d", len(created))
	}
	want := map[string][2]int{
		"Wolf Token":  {2, 2},
		"Beast Token": {3, 3},
	}
	if got := created[0].Card.Name; got != "Wolf Token" {
		t.Errorf("first token: want Wolf Token, got %q", got)
	}
	if pt := want[created[0].Card.Name]; created[0].Power() != pt[0] {
		t.Errorf("Wolf: want %d power, got %d", pt[0], created[0].Power())
	}
	if created[1].Power() != 3 || created[2].Power() != 4 {
		t.Errorf("want 3/3 then 4/4 Beasts, got %d and %d",
			created[1].Power(), created[2].Power())
	}
}

func TestResidualTokens_ConjunctionList(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create a 1/1 green squirrel creature token and a 0/3 blue crab creature token")
	if !ok || len(created) != 2 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	if created[0].Toughness() != 1 || created[1].Toughness() != 3 {
		t.Errorf("want 1/1 then 0/3, got %d/%d and %d/%d",
			created[0].Power(), created[0].Toughness(),
			created[1].Power(), created[1].Toughness())
	}
}

// A conjunction INSIDE a keyword or color list must never be torn apart.
func TestResidualTokens_ConjunctionNotSplitInsideKeywords(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create a 4/4 white angel creature token with flying and vigilance")
	if !ok || len(created) != 1 {
		t.Fatalf("want exactly one Angel, got handled=%v created=%d", ok, len(created))
	}
}

// -----------------------------------------------------------------------------
// Refusals — the census contract
// -----------------------------------------------------------------------------

// Tokens whose printed text grants them an inline ability: the ability IS the
// card, so an ability-less token is worse than nothing.
func TestResidualTokens_InlineAbilityRefuses(t *testing.T) {
	gs, src := rtGame(t)
	bodies := []string{
		`create a 1/1 red mercenary creature token with "{t}: target creature ` +
			`you control gets +1/+0 until end of turn. activate only as a sorcery."`,
		`create a green and white elemental creature token with "this token's ` +
			`power and toughness are each equal to the number of creatures you control."`,
		`create a colorless equipment artifact token named axe with "equipped ` +
			`creature gets +1/+0" and equip {2}`,
		`create zabu, a legendary 2/2 green cat creature token with "landfall - ` +
			`whenever a land you control enters, put a +1/+1 counter on zabu."`,
	}
	for _, body := range bodies {
		before := len(gs.Seats[0].Battlefield)
		if resolveTokensResidual(gs, src, body) {
			t.Errorf("want refusal for an inline-ability token: %q", body)
		}
		if len(gs.Seats[0].Battlefield) != before {
			t.Errorf("refusal mutated the battlefield: %q", body)
		}
	}
}

func TestResidualTokens_CompoundAndAnaphoricRefuse(t *testing.T) {
	gs, src := rtGame(t)
	bodies := []string{
		"create a 1/1 white soldier creature token, then attach this equipment to it",
		"create a 3/3 green centaur creature token, then populate",
		"create a food token, then investigate",
		"create that many treasure tokens",
		"create that many 1/1 white monk creature tokens with prowess",
		"create two of those tokens instead",
		"create x of those tokens instead",
		"create two tokens that are copies of ~, except they're not legendary",
		"create a white aura enchantment token named mask attached to another target permanent",
		"create a 1/1 red human creature token if this is the first time this ability has resolved this turn",
		"create a 3/3 green raccoon creature token if you control a creature with power 4 or greater",
		"create an x/x black zombie creature token, where x is a number from 2 to 6 chosen at random",
		"create your choice of a clue token, a food token, or a treasure token",
		"create a lander token",
		"create ten scryb sprites tokens",
		"create an akroma, angel of wrath token",
		"create a copy of the chosen card",
		"create a 1/1 white legendary dog creature token and name it",
	}
	for _, body := range bodies {
		before := len(gs.Seats[0].Battlefield)
		if resolveTokensResidual(gs, src, body) {
			t.Errorf("want refusal: %q", body)
		}
		if len(gs.Seats[0].Battlefield) != before {
			t.Errorf("refusal mutated the battlefield: %q", body)
		}
	}
}

// A noncreature, non-predefined token's whole function is the quoted ability
// that was already refused; minting a bare shell is not an improvement.
func TestResidualTokens_BareNoncreatureTokenRefuses(t *testing.T) {
	gs, src := rtGame(t)
	for _, body := range []string{
		"create a colorless equipment artifact token named stoneforged blade",
		"create a colorless artifact token named scrap",
	} {
		before := len(gs.Seats[0].Battlefield)
		if resolveTokensResidual(gs, src, body) {
			t.Errorf("want refusal: %q", body)
		}
		if len(gs.Seats[0].Battlefield) != before {
			t.Errorf("refusal mutated the battlefield: %q", body)
		}
	}
}

// Non-token bodies must pass straight through so the other residual arms see
// them.
func TestResidualTokens_NonTokenBodiesIgnored(t *testing.T) {
	gs, src := rtGame(t)
	for _, body := range []string{
		"draw a card",
		"destroy target creature",
		"each opponent loses 2 life",
		"",
		"create undead - whenever you complete a dungeon, return target " +
			"creature card from your graveyard to the battlefield",
	} {
		before := len(gs.Seats[0].Battlefield)
		if resolveTokensResidual(gs, src, body) {
			t.Errorf("want pass-through: %q", body)
		}
		if len(gs.Seats[0].Battlefield) != before {
			t.Errorf("pass-through mutated the battlefield: %q", body)
		}
	}
}

// A count that resolves to zero mutated nothing, so it must report false —
// returning true there is the log-and-claim bug in a different costume.
func TestResidualTokens_ZeroCountReportsFalse(t *testing.T) {
	gs, src := rtGame(t)
	before := len(gs.Seats[0].Battlefield)
	if resolveTokensResidual(gs, src,
		"create a 1/1 green elf warrior creature token for each elf you control") {
		t.Error("no Elves on board: want false, nothing was created")
	}
	if len(gs.Seats[0].Battlefield) != before {
		t.Error("zero count mutated the battlefield")
	}
}

// -----------------------------------------------------------------------------
// Safety: a departed seat cannot be given tokens (CR §800.4a gate lives in
// FireCreateTokenEvent — this pins that the arm actually routes through it).
// -----------------------------------------------------------------------------

func TestResidualTokens_DepartedSeatCreatesNothing(t *testing.T) {
	gs, src := rtGame(t)
	gs.Seats[0].LeftGame = true
	before := len(gs.Seats[0].Battlefield)
	if resolveTokensResidual(gs, src, "create a 1/1 white soldier creature token") {
		t.Error("a seat that has left the game must not receive tokens")
	}
	if len(gs.Seats[0].Battlefield) != before {
		t.Error("a departed seat's battlefield was mutated")
	}
}

// -----------------------------------------------------------------------------
// Parser unit coverage for shapes the integration tests do not reach
// -----------------------------------------------------------------------------

func TestResidualTokens_ParserRejectsStructuralLeftovers(t *testing.T) {
	for _, body := range []string{
		"create a 2/2 creature token of the chosen color and type",
		"create a 1/1 creature token of the chosen color and type",
		"create x ~ tokens",
		"create a ~'s ban token",
		"create a mutagen token for each +1/+1 counter on it",
		"create half x food tokens, rounded up",
	} {
		if _, ok := parseResidualTokenSpec(normalizeResidualTokenText(body)); ok {
			t.Errorf("parser accepted an unmodelled shape: %q", body)
		}
	}
}

func TestResidualTokens_BracketArtifactStripped(t *testing.T) {
	gs, src := rtGame(t)
	ok, created := rtRun(t, gs, src,
		"create a [tapped] 1/1 white spirit creature token with flying")
	if !ok || len(created) != 1 {
		t.Fatalf("handled=%v created=%d", ok, len(created))
	}
	if !created[0].Tapped || !keywordActive(gs, created[0], "flying") {
		t.Error("want a tapped flying Spirit")
	}
}

// -----------------------------------------------------------------------------
// Guard calibration for the three bodies that ONLY the reject list / the
// restricted conjunction split catch.
//
// These were found by re-running the whole 419-text worklist with the guards
// disabled and diffing the accepted set. The first two bodies are accepted —
// WRONGLY — without the guard; the third is REFUSED without it.
// -----------------------------------------------------------------------------

// Without the " and/or " reject, the count phrase "artifact and/or creature
// card in your graveyard" reaches parseSelfCalcCount, which matches on the
// "creature cards in your graveyard" substring and silently counts ONLY the
// creature cards — a wrong token count, not a refusal.
func TestResidualTokens_AndOrCountRefused(t *testing.T) {
	gs, src := rtGame(t)
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard,
		&Card{Name: "A creature", Types: []string{"creature"}},
		&Card{Name: "An artifact", Types: []string{"artifact"}},
		&Card{Name: "Another artifact", Types: []string{"artifact"}})
	before := len(gs.Seats[0].Battlefield)
	if resolveTokensResidual(gs, src,
		"create a 1/1 green insect creature token for each artifact "+
			"and/or creature card in your graveyard") {
		t.Error("want refusal: an \"and/or\" count would silently drop one of " +
			"the two card types and mint the wrong number of tokens")
	}
	if len(gs.Seats[0].Battlefield) != before {
		t.Error("refusal mutated the battlefield")
	}
}

// Without the quote reject, the "named <...>" tail swallows a truncated
// compound body wholesale and mints a token named `cadet. surveil 1."`,
// dropping the surveil.
func TestResidualTokens_TruncatedQuotedBodyRefused(t *testing.T) {
	gs, src := rtGame(t)
	before := len(gs.Seats[0].Battlefield)
	if resolveTokensResidual(gs, src,
		`create a 2/2 colorless wizard soldier creature token named cadet. surveil 1."`) {
		t.Error("want refusal: the trailing quote marks a truncated compound " +
			"body whose second effect would be dropped")
	}
	if len(gs.Seats[0].Battlefield) != before {
		t.Error("refusal mutated the battlefield")
	}
}

// The conjunction split must be restricted to " and a/an ". A bare " and "
// split mangles the second clause of this body and refuses the whole thing.
// (TestResidualTokens_ConjunctionList is the positive side; this names the
// guard it depends on.)
func TestResidualTokens_ConjunctionSplitIsRestricted(t *testing.T) {
	if !reResidualTokenAndSplit.MatchString(
		"a 1/1 green squirrel creature token and a 0/3 blue crab creature token") {
		t.Fatal("the restricted split must still match the two-item idiom")
	}
	if reResidualTokenAndSplit.MatchString(
		"a 4/4 white angel creature token with flying and vigilance") {
		t.Error("the restricted split must NOT match a keyword conjunction")
	}
	if reResidualTokenAndSplit.MatchString(
		"a 1/1 green and white citizen creature token") {
		t.Error("the restricted split must NOT match a colour conjunction")
	}
}
