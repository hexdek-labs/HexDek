package hexapi

import (
	"path/filepath"

	"github.com/hexdek/hexdek/internal/hat"
)

// training_samples_r179.go — the ONE place training samples get written.
//
// Four call sites previously built the path inline as
// filepath.Join(sm.trainingDir, "samples.jsonl"). 67 tests in this
// package construct &Showmatch{} as a struct literal, which leaves
// trainingDir at "", and filepath.Join("", "samples.jsonl") resolves to
// a bare relative "samples.jsonl" — the PACKAGE DIRECTORY during a test
// run. internal/hexapi/samples.jsonl is a tracked file precisely because
// of this: it was committed by accident inside c50b492b (a grinder-
// logging commit, nothing to do with training data) carrying 48 lines,
// and one test run appends thousands more.
//
// The practical cost was not the file. It was that `git status` came back
// dirty after every test run, which trains everyone in the repo to ignore
// a dirty tree — and a dirty tree is how a real accidental edit hides.
//
// Guarding at the four call sites would have left the trap intact for the
// fifth, so they are collapsed into this helper instead. It is the only
// thing that knows the filename.
func (sm *Showmatch) writeTrainingSamples(samples []hat.PivotEnrichedSample) {
	if sm == nil || len(samples) == 0 {
		return
	}
	// A zero-value Showmatch has no training directory. Writing to a bare
	// relative path would land in whatever the process's cwd happens to
	// be, which for `go test` is the package source directory.
	if sm.trainingDir == "" {
		return
	}
	if sm.selfPlay == nil {
		return
	}
	_ = sm.selfPlay.WriteEnrichedSamples(
		filepath.Join(sm.trainingDir, "samples.jsonl"), samples)
}
