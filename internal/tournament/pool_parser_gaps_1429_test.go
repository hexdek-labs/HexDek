package tournament

import "testing"

// #1429: the pool and lazy-pool runners never copied each game's
// ParserGapSnippets into the tournament result, so `--pool --audit`
// reported zero parser gaps while the same decks in rotate mode reported
// them. The pool path must carry at least what the rotate path does for
// the same decks and seed range.
func TestPoolMode_KeepsParserGapSnippets(t *testing.T) {
	decks := loadDecksOrSkip(t, 4)
	rot, err := Run(TournamentConfig{
		Decks: decks, NSeats: 4, NGames: 6, Seed: 23, Workers: 1,
		CommanderMode: true, AuditEnabled: true,
	})
	if err != nil {
		t.Fatalf("rotate Run: %v", err)
	}
	if len(rot.ParserGapSnippets) == 0 {
		t.Skip("these decks produced no parser_gap events in rotate mode; nothing to compare")
	}
	pool, err := Run(TournamentConfig{
		Decks: loadDecksOrSkip(t, 4), NSeats: 4, NGames: 6, Seed: 23, Workers: 1,
		CommanderMode: true, AuditEnabled: true, PoolMode: true,
	})
	if err != nil {
		t.Fatalf("pool Run: %v", err)
	}
	if pool.Mode != ModePool {
		t.Fatalf("Mode = %q, want %q", pool.Mode, ModePool)
	}
	if len(pool.ParserGapSnippets) == 0 {
		t.Fatalf("pool-mode result has no parser_gap snippets; rotate mode on the same decks had %d kinds", len(rot.ParserGapSnippets))
	}
}

func TestMergeParserGaps(t *testing.T) {
	dst := map[string]int{"a": 1}
	mergeParserGaps(dst, map[string]int{"a": 2, "b": 1})
	mergeParserGaps(dst, nil)
	if dst["a"] != 3 || dst["b"] != 1 || len(dst) != 2 {
		t.Fatalf("merged = %v, want a:3 b:1", dst)
	}
}
