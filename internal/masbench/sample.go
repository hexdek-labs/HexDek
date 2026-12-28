package masbench

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hexdek/hexdek/internal/deckparser"
)

// SampleNames lists the card names the boards need from the corpus: every
// card in a zone or a script, plus the cards the facts and choices name
// (tokens the engine builds by name resolve through the corpus too).
func SampleNames(boards []*Board) []string {
	seen := map[string]bool{}
	for _, b := range boards {
		for _, n := range boardCardNames(b) {
			seen[n] = true
		}
		for _, m := range b.Script {
			if m.Card != "" {
				seen[m.Card] = true
			}
		}
		facts, _ := b.Facts()
		var walk func(fs []Fact)
		walk = func(fs []Fact) {
			for _, f := range fs {
				if f.Card != "" {
					seen[f.Card] = true
				}
				for _, l := range f.AnyOf {
					walk(l)
				}
			}
		}
		walk(facts)
	}
	out := make([]string, 0, len(seen))
	for n := range seen {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// WriteSample writes the corpus rows and Scryfall oracle entries for names
// into dir (ast.jsonl and oracle.json), so the boards can run without the
// full data files (CI). A row matches by its full name or by one of its
// faces.
func WriteSample(names []string, astPath, oraclePath, dir string) error {
	want := map[string]bool{}
	for _, n := range names {
		want[deckparser.NormalizeName(n)] = true
	}
	match := func(name string) bool {
		if want[deckparser.NormalizeName(name)] {
			return true
		}
		for _, f := range strings.Split(name, " // ") {
			if want[deckparser.NormalizeName(strings.TrimSpace(f))] {
				return true
			}
		}
		return false
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	in, err := os.Open(astPath)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(filepath.Join(dir, "ast.jsonl"))
	if err != nil {
		return err
	}
	defer out.Close()
	w := bufio.NewWriter(out)
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	first := true
	for sc.Scan() {
		line := sc.Bytes()
		var head struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(line, &head); err != nil {
			return err
		}
		if (first && head.Name == "") || (head.Name != "" && match(head.Name)) {
			w.Write(line)
			w.WriteByte('\n')
		}
		first = false
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if oraclePath == "" {
		return nil
	}
	data, err := os.ReadFile(oraclePath)
	if err != nil {
		return err
	}
	var all []json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	var keep []json.RawMessage
	for _, raw := range all {
		var head struct {
			Name string `json:"name"`
		}
		if json.Unmarshal(raw, &head) == nil && match(head.Name) {
			keep = append(keep, raw)
		}
	}
	buf, err := json.Marshal(keep)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "oracle.json"), buf, 0o644)
}
