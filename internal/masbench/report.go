package masbench

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// Summary counts results by status.
func Summary(results []Result) map[string]int {
	out := map[string]int{}
	for _, r := range results {
		out[r.Status]++
	}
	return out
}

// RunAll plays every board (or only the ids given).
func RunAll(boards []*Board, src *CardSource, only map[string]bool) []Result {
	var out []Result
	for _, b := range boards {
		if len(only) > 0 && !only[b.ID] {
			continue
		}
		out = append(out, RunBoard(b, src))
	}
	return out
}

// WriteMarkdown writes a per-board table.
func WriteMarkdown(w io.Writer, results []Result) {
	s := Summary(results)
	fmt.Fprintf(w, "%d boards: %d right, %d wrong, %d harness gaps\n\n", len(results), s[StatusRight], s[StatusWrong], s[StatusGap])
	areas := map[string][2]int{}
	for _, r := range results {
		a := areas[r.Area]
		a[1]++
		if r.Status == StatusRight {
			a[0]++
		}
		areas[r.Area] = a
	}
	names := make([]string, 0, len(areas))
	for k := range areas {
		names = append(names, k)
	}
	sort.Strings(names)
	fmt.Fprintln(w, "| Area | Right |")
	fmt.Fprintln(w, "|---|---|")
	for _, n := range names {
		fmt.Fprintf(w, "| %s | %d/%d |\n", n, areas[n][0], areas[n][1])
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| Board | Area | Status | Failed facts / gap |")
	fmt.Fprintln(w, "|---|---|---|---|")
	for _, r := range results {
		detail := r.Gap
		if r.Status == StatusWrong {
			detail = strings.Join(r.Failed, "; ")
		}
		fmt.Fprintf(w, "| %s | %s | %s | %s |\n", r.ID, r.Area, r.Status, esc(detail))
	}
}

func esc(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > 300 {
		s = s[:300] + "..."
	}
	return s
}
