package heimdall

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// composition_prior_retention_r179_test.go — regressions for #1112.

func seedPriorDir(t *testing.T, n int) string {
	t.Helper()
	dataDir := t.TempDir()
	dir := CompositionPriorLogDir(dataDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	base := time.Now().Add(-time.Duration(n) * time.Minute)
	for i := 0; i < n; i++ {
		p := filepath.Join(dir, fmt.Sprintf("%d.json", 1000+i))
		if err := os.WriteFile(p, []byte(`{"game_seed":{}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		// Ascending mtime, so file 1000+i is older than 1000+i+1.
		mt := base.Add(time.Duration(i) * time.Minute)
		if err := os.Chtimes(p, mt, mt); err != nil {
			t.Fatal(err)
		}
	}
	return dataDir
}

func countPriors(t *testing.T, dataDir string) int {
	t.Helper()
	es, err := os.ReadDir(CompositionPriorLogDir(dataDir))
	if err != nil {
		t.Fatal(err)
	}
	return len(es)
}

func TestR179_PruneKeepsExactlyRetain(t *testing.T) {
	dataDir := seedPriorDir(t, 50)
	if got := pruneCompositionPriors(dataDir, 10); got != 40 {
		t.Errorf("removed %d, want 40", got)
	}
	if got := countPriors(t, dataDir); got != 10 {
		t.Errorf("%d files remain, want 10", got)
	}
}

// The NEWEST must survive — a prune that kept the oldest would be
// actively worse than no prune, since the debug CLI replays recent games.
func TestR179_PruneKeepsTheNewest(t *testing.T) {
	dataDir := seedPriorDir(t, 20)
	pruneCompositionPriors(dataDir, 5)
	for i := 15; i < 20; i++ {
		p := filepath.Join(CompositionPriorLogDir(dataDir), fmt.Sprintf("%d.json", 1000+i))
		if _, err := os.Stat(p); err != nil {
			t.Errorf("newest record %d.json was pruned: %v", 1000+i, err)
		}
	}
	for i := 0; i < 15; i++ {
		p := filepath.Join(CompositionPriorLogDir(dataDir), fmt.Sprintf("%d.json", 1000+i))
		if _, err := os.Stat(p); err == nil {
			t.Errorf("oldest record %d.json survived", 1000+i)
		}
	}
}

// Under the retention count, nothing is touched.
func TestR179_PruneBelowRetainIsNoOp(t *testing.T) {
	dataDir := seedPriorDir(t, 5)
	if got := pruneCompositionPriors(dataDir, 10); got != 0 {
		t.Errorf("removed %d from an under-quota directory, want 0", got)
	}
	if got := countPriors(t, dataDir); got != 5 {
		t.Errorf("%d files remain, want 5", got)
	}
}

// retain=0 is the documented escape hatch: pruning off entirely.
func TestR179_RetainZeroDisablesPruning(t *testing.T) {
	dataDir := seedPriorDir(t, 30)
	if got := pruneCompositionPriors(dataDir, 0); got != 0 {
		t.Errorf("removed %d with retain=0, want 0", got)
	}
	if got := countPriors(t, dataDir); got != 30 {
		t.Errorf("%d files remain, want 30", got)
	}
}

func TestR179_RetainEnvOverride(t *testing.T) {
	t.Setenv("HEXDEK_COMPOSITION_PRIOR_RETAIN", "7")
	if got := compositionPriorRetain(); got != 7 {
		t.Errorf("retain = %d, want 7", got)
	}
	t.Setenv("HEXDEK_COMPOSITION_PRIOR_RETAIN", "0")
	if got := compositionPriorRetain(); got != 0 {
		t.Errorf("retain = %d, want 0 (pruning disabled)", got)
	}
	t.Setenv("HEXDEK_COMPOSITION_PRIOR_RETAIN", "not-a-number")
	if got := compositionPriorRetain(); got != compositionPriorDefaultRetain {
		t.Errorf("garbage env gave %d, want the default %d", got, compositionPriorDefaultRetain)
	}
}

// Non-.json files are left alone — the directory is ours but a stray
// README or a partial download is not a record to delete.
func TestR179_PruneIgnoresNonJSON(t *testing.T) {
	dataDir := seedPriorDir(t, 20)
	stray := filepath.Join(CompositionPriorLogDir(dataDir), "NOTES.txt")
	if err := os.WriteFile(stray, []byte("keep me"), 0o644); err != nil {
		t.Fatal(err)
	}
	pruneCompositionPriors(dataDir, 5)
	if _, err := os.Stat(stray); err != nil {
		t.Errorf("a non-.json file was pruned: %v", err)
	}
}

// A missing directory must not panic or error — the first game of a
// fresh install writes before any prune has run.
func TestR179_PruneMissingDirIsSafe(t *testing.T) {
	if got := pruneCompositionPriors(t.TempDir(), 10); got != 0 {
		t.Errorf("removed %d from a missing directory, want 0", got)
	}
}

// End-to-end through the real writer: the prune must actually be reached
// from writeCompositionPriorRecord, not merely exist.
func TestR179_WriterReachesThePrune(t *testing.T) {
	dataDir := seedPriorDir(t, 30)
	t.Setenv("HEXDEK_COMPOSITION_PRIOR_RETAIN", "10")
	// Lower the interval: the write counter is process-global, so at the
	// production interval of 500 the surviving count after N writes lands
	// anywhere in [retain, retain+499] depending on what ran before this
	// test — which cannot distinguish a working prune from a broken one.
	// An earlier version of this test asserted `> 11` and failed in a
	// full-package run at 15 files for exactly that reason, while passing
	// in isolation.
	prev := compositionPriorPruneEvery
	compositionPriorPruneEvery = 5
	t.Cleanup(func() { compositionPriorPruneEvery = prev })

	for i := 0; i < 40; i++ {
		writeCompositionPriorRecord(dataDir, CompositionPriorReplayRecord{
			GameSeed: GameSeed{RNGSeed: int64(90000 + i)},
			Effects:  []CompositionPriorEffect{{}},
		})
	}
	// With interval 5 and retain 10, the last prune is at most 4 writes
	// back, so the bound is tight and provable: retain + interval - 1.
	if got := countPriors(t, dataDir); got > 10+compositionPriorPruneEvery-1 {
		t.Errorf("%d files remain after 40 writes with retain=10 interval=%d — "+
			"the writer never pruned", got, compositionPriorPruneEvery)
	}
}
