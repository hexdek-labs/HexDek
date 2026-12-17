package hexapi

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hexdek/hexdek/internal/hat"
)

// training_samples_r179_test.go — regressions for issue #1085.
//
// The bug was not subtle and not in the game: 67 tests in this package
// build &Showmatch{} as a struct literal, leaving trainingDir == "", and
// filepath.Join("", "samples.jsonl") resolves to a bare relative path —
// the package source directory under `go test`. The repo therefore had a
// tracked internal/hexapi/samples.jsonl and a dirty tree after every run.

func r179Samples() []hat.PivotEnrichedSample {
	return make([]hat.PivotEnrichedSample, 3)
}

// THE HEADLINE: a zero-value Showmatch must write nothing, anywhere.
func TestR179_ZeroValueShowmatchWritesNoSamples(t *testing.T) {
	dir := t.TempDir()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	// A selfPlay manager is attached DELIBERATELY. Without it the nil-
	// selfPlay guard returns early and this test passes whether or not
	// the trainingDir guard exists — it would not discriminate, which a
	// calibration pass caught: stubbing the trainingDir guard left this
	// green. The production server always has a selfPlay manager, so the
	// empty trainingDir is the only thing standing between it and the
	// package source directory.
	sm := &Showmatch{selfPlay: hat.NewSelfPlayManager(hat.SelfPlayConfig{})}
	sm.writeTrainingSamples(r179Samples())

	// Anything at all in the working directory is a failure — the point is
	// that the bare relative path is never opened.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		t.Errorf("a zero-value Showmatch wrote %q into the working directory", e.Name())
	}
}

// Over-correction guard: with a real trainingDir it must STILL write.
// Without this, a helper that returned early unconditionally would pass
// the test above.
func TestR179_ConfiguredShowmatchStillWritesSamples(t *testing.T) {
	dir := t.TempDir()
	sm := &Showmatch{trainingDir: dir, selfPlay: hat.NewSelfPlayManager(hat.SelfPlayConfig{})}
	sm.writeTrainingSamples(r179Samples())

	path := filepath.Join(dir, "samples.jsonl")
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatalf("configured Showmatch wrote no samples file: %v", err)
	}
	if fi.Size() == 0 {
		t.Error("samples file is empty")
	}
}

// An empty sample slice is not an error and must not create the file —
// otherwise every game with nothing to log still touches disk.
func TestR179_NoSamplesCreatesNoFile(t *testing.T) {
	dir := t.TempDir()
	sm := &Showmatch{trainingDir: dir, selfPlay: hat.NewSelfPlayManager(hat.SelfPlayConfig{})}
	sm.writeTrainingSamples(nil)

	if _, err := os.Stat(filepath.Join(dir, "samples.jsonl")); err == nil {
		t.Error("an empty sample set created the file anyway")
	}
}

// A configured dir but no selfPlay manager must not panic — several test
// fixtures set one without the other.
func TestR179_NilSelfPlayDoesNotPanic(t *testing.T) {
	dir := t.TempDir()
	sm := &Showmatch{trainingDir: dir}
	sm.writeTrainingSamples(r179Samples())
}
