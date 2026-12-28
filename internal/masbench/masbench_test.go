package masbench

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
)

const dataDir = "../../data/mas-benchmark"

var (
	srcOnce sync.Once
	srcErr  error
	sampleS *CardSource
)

func sampleSource(t *testing.T) *CardSource {
	t.Helper()
	srcOnce.Do(func() {
		sampleS, srcErr = LoadCardSource(filepath.Join(dataDir, "ci-ast-sample.jsonl"), filepath.Join(dataDir, "ci-oracle-sample.json"))
	})
	if srcErr != nil {
		t.Skipf("card sample not available: %v", srcErr)
	}
	return sampleS
}

func readList(path string) map[string]bool {
	out := map[string]bool{}
	f, err := os.Open(path)
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			out[line] = true
		}
	}
	return out
}

// runSet plays one board set and checks its pass list: every board on the
// list must stay right (the list may only grow).
func runSet(t *testing.T, boardsPath, passPath string) {
	src := sampleSource(t)
	boards, err := LoadBoards(boardsPath)
	if err != nil {
		t.Skipf("boards not available: %v", err)
	}
	results := RunAll(boards, src, nil)
	s := Summary(results)
	t.Logf("%s: %d boards: %d right, %d wrong, %d harness gaps", filepath.Base(boardsPath),
		len(results), s[StatusRight], s[StatusWrong], s[StatusGap])
	pass := readList(passPath)
	var regressed, newRight []string
	for _, r := range results {
		switch {
		case pass[r.ID] && r.Status != StatusRight:
			regressed = append(regressed, r.ID+" ("+r.Status+": "+strings.Join(r.Failed, "; ")+r.Gap+")")
		case !pass[r.ID] && r.Status == StatusRight:
			newRight = append(newRight, r.ID)
		}
	}
	sort.Strings(newRight)
	if len(newRight) > 0 {
		t.Logf("right but not on %s yet (add them): %s", filepath.Base(passPath), strings.Join(newRight, " "))
	}
	for _, r := range regressed {
		t.Errorf("board on the pass list is no longer right: %s", r)
	}
}

// TestMASRulesBoards runs the mas-benchmark rules boards (CC BY 4.0, see
// data/mas-benchmark/NOTICE.md) and holds data/mas-benchmark/pass-list.txt.
func TestMASRulesBoards(t *testing.T) {
	if testing.Short() {
		t.Skip("plays 305 boards")
	}
	runSet(t, filepath.Join(dataDir, "rules.json"), filepath.Join(dataDir, "pass-list.txt"))
}

// TestHoldoutBoards runs HexDek's own hold-out boards (data/ourboards),
// written from the rules with cards the benchmark doesn't use, and holds
// data/ourboards/pass-list.txt. Reported apart from the public set: a
// public score rising while this one stays flat is overfitting.
func TestHoldoutBoards(t *testing.T) {
	runSet(t, "../../data/ourboards/rules.json", "../../data/ourboards/pass-list.txt")
}
