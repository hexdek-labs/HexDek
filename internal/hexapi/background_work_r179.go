package hexapi

import "sync"

// background_work_r179.go — track the Handler's fire-and-forget goroutines.
//
// Twelve endpoints launch untracked goroutines and return immediately —
// six `go h.runFreya(path)` and six `go h.registerDeckVersion(...)`
// across deck save, clone, fork, import, a fresh re-run and version
// restore. Nothing tracked them, which is correct for production (the
// caller should not block on a deck analysis) and wrong for anything
// that needs to know when the work has finished.
//
// The concrete failure: registerDeckVersion writes
// <DecksDir>/.versions/deck_dag.json with a write-temp-then-rename. A
// test using t.TempDir() for DecksDir gets its cleanup RemoveAll racing
// that rename, and fails with
//
//	TempDir RemoveAll cleanup: unlinkat .../001/decks: directory not empty
//
// reported as the TEST failing, which is why it read as a mysterious
// intermittent rather than a teardown race. See #1084.
//
// REPRODUCED and ATTRIBUTED, not inferred. The first attempt at this fix
// wrapped only the runFreya goroutines and had NO EFFECT — 5 failures in
// 300 runs with it versus 3 without. runFreya returns at its
// findFreyaBinary check in tests and writes nothing, so it was never the
// writer. A probe that did the RemoveAll by hand and listed what was
// left named the real one:
//
//	LEFT: decks/.versions/deck_dag.json       (528 bytes)
//	LEFT: decks/.versions/deck_dag.json.tmp   <- a rename in flight
//	versioning: save DAG: mkdir .../decks: no such file or directory
//
// That last line is registerDeckVersion logging AFTER the directory was
// already gone. The .tmp leftover is the write-then-rename caught
// mid-flight.
//
// This is a WaitGroup, not a semaphore or a queue: the goal is only to be
// able to ASK whether in-flight background work has drained. Nothing
// about concurrency limits or ordering changes.
type backgroundWork struct {
	wg sync.WaitGroup
}

// goBackground runs fn in a goroutine that the Handler can wait for.
// Replaces a bare `go fn()` at every site that writes into DecksDir.
func (h *Handler) goBackground(fn func()) {
	h.bg.wg.Add(1)
	go func() {
		defer h.bg.wg.Done()
		fn()
	}()
}

// WaitForBackgroundWork blocks until every goroutine started through
// goBackground has returned.
//
// Exported for tests and for a future graceful shutdown — a server told
// to stop should let an in-flight deck analysis finish writing rather
// than leave a half-written profile. It is deliberately NOT called on any
// request path: the whole point of those goroutines is that the HTTP
// response does not wait for them.
//
// Note it waits for work already started, not for work a later request
// might start. A caller that needs quiescence must stop accepting
// requests first.
func (h *Handler) WaitForBackgroundWork() {
	h.bg.wg.Wait()
}
