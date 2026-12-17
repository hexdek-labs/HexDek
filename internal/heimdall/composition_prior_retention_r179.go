package heimdall

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync/atomic"
)

// composition_prior_retention_r179.go — bound the per-game record
// directory (#1112).
//
// writeCompositionPriorRecord writes one JSON per game, named by RNG
// seed, and nothing ever deleted them. Measured on the production host
// 2026-12-17: 508,005 files, 2.6 GB, growing by 8,356 files/hour, which
// matches the grinder's ~139 games/min almost exactly. That is ~200,000
// files and ~1 GB per day, indefinitely.
//
// Disk was not the pressing cost — the host was at 33%. The DIRECTORY
// was: its inode had reached 604 MB, so every ls, glob, backup and du
// over the path reads half a gigabyte of index, and every new file is
// inserted into it. That degrades long before the disk fills, and it is
// why counting the files took a visible pause.
//
// Trimming is safe because of what reads this back: the records are
// documented in composition_prior_log.go as "best-effort debug
// telemetry", and the only reader is cmd/hexdek-composition-replay,
// which looks up ONE game by seed for a debug / tuning workflow. Nothing
// reads the set in bulk and nothing aggregates it. Keeping the most
// recent N preserves that use case exactly — you replay a recent game,
// not one from half a million games ago.
//
// Precedent for the shape: cleanOldRotations in internal/hat/selfplay.go
// bounds the training-sample output the same way.

const (
	// compositionPriorDefaultRetain is the number of most-recent records
	// kept. At the measured 8,356/hour that is a little over two days of
	// history, and roughly 100 MB at the observed ~3.5 KB per record.
	//
	// Chosen to be generous rather than tight: the records are cheap and
	// the failure mode of too-small retention (a debug lookup misses) is
	// worse than the failure mode of too-large (some disk).
	compositionPriorDefaultRetain = 20000

	// compositionPriorDefaultPruneEvery amortizes the directory scan. Pruning on
	// every write would read the whole directory per game, which is the
	// very cost this exists to avoid. Once retention is established the
	// directory holds ~retain entries and a scan is cheap, but the FIRST
	// prune on an existing 508k-file directory is not — so it happens
	// once per this many writes, not once per write.
	compositionPriorDefaultPruneEvery = 500
)

// compositionPriorPruneEvery is a var, not a const, solely so tests can
// lower it. The write counter is process-global, so a test that drives
// the real writer cannot know its phase: with the interval at 500 the
// surviving count after N writes is anywhere in [retain, retain+499],
// which does not discriminate a working prune from a broken one. A test
// seam is the honest fix — the alternative was an assertion loose enough
// to pass either way.
var compositionPriorPruneEvery = compositionPriorDefaultPruneEvery

// compositionPriorWrites counts writes since process start, so the prune
// interval does not need any persisted state.
var compositionPriorWrites atomic.Uint64

// compositionPriorRetain reads the retention count, allowing an operator
// to widen or disable it without a rebuild. HEXDEK_COMPOSITION_PRIOR_RETAIN=0
// disables pruning entirely (the pre-r179 behaviour), which is the escape
// hatch if someone turns out to need the full history after all.
func compositionPriorRetain() int {
	if v := os.Getenv("HEXDEK_COMPOSITION_PRIOR_RETAIN"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			return n
		}
	}
	return compositionPriorDefaultRetain
}

// maybePruneCompositionPriors removes the oldest records beyond the
// retention count, every compositionPriorPruneEvery writes.
//
// Best-effort and silent, matching the writer it serves: a failure to
// prune must never affect a game.
func maybePruneCompositionPriors(dataDir string) {
	retain := compositionPriorRetain()
	if retain == 0 {
		return
	}
	if compositionPriorWrites.Add(1)%uint64(compositionPriorPruneEvery) != 0 {
		return
	}
	pruneCompositionPriors(dataDir, retain)
}

// pruneCompositionPriors keeps the `retain` most recently modified
// records and deletes the rest. Exported-for-test via the unexported
// name; called directly by tests so they do not depend on the write
// counter's phase.
func pruneCompositionPriors(dataDir string, retain int) int {
	if retain <= 0 {
		return 0
	}
	dir := CompositionPriorLogDir(dataDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	if len(entries) <= retain {
		return 0
	}

	type rec struct {
		name string
		mod  int64
	}
	recs := make([]rec, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if filepath.Ext(e.Name()) != ".json" {
			continue
		}
		info, err := e.Info()
		if err != nil {
			// A file that vanished between ReadDir and Info is one
			// another process already removed. Skip it rather than
			// treating it as age zero, which would make it a deletion
			// candidate twice.
			continue
		}
		recs = append(recs, rec{name: e.Name(), mod: info.ModTime().UnixNano()})
	}
	if len(recs) <= retain {
		return 0
	}
	// Newest first, so everything at index >= retain is surplus.
	sort.Slice(recs, func(i, j int) bool {
		if recs[i].mod != recs[j].mod {
			return recs[i].mod > recs[j].mod
		}
		// Deterministic tiebreak: same-nanosecond stamps are common on
		// fast filesystems, and an unstable sort would make which file
		// survives depend on Go's sort internals.
		return recs[i].name > recs[j].name
	})

	removed := 0
	for _, r := range recs[retain:] {
		if err := os.Remove(filepath.Join(dir, r.name)); err == nil {
			removed++
		}
	}
	return removed
}
