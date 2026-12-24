package main

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Tape text format (v1), one frame per action:
//
//	#17 T2 main/main1 active=S1 | S1 play_land "Forest"
//	  ? S1 cast-choice: chose Sol Ring; passed over: Arcane Signet
//	  @S1 life=40 lib=90 gy=0 exile=0 | hand: ... | cmdzone: ... | bf: Forest, Sol Ring (T)
//
// "?" lines are the decisions that led to the action. "@KEY" lines are
// board state AFTER the action, printed only when that key changed since
// the previous frame; a reader carries unchanged lines forward. Header
// lines before the first frame and the CARD TEXT appendix after the last
// are free text.

const tapeMagic = "HEXDEK TAPE v1"

type Tape struct {
	Header []string
	Steps  []Step
	Footer []string

	seen map[string]bool // card names mentioned, for the card-text appendix
}

func boardKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		// seats first in numeric order, stack last
		ai, aok := seatNum(keys[i])
		bi, bok := seatNum(keys[j])
		if aok && bok {
			return ai < bi
		}
		if aok != bok {
			return aok
		}
		return keys[i] < keys[j]
	})
	return keys
}

func seatNum(k string) (int, bool) {
	if !strings.HasPrefix(k, "S") {
		return 0, false
	}
	n, err := strconv.Atoi(k[1:])
	return n, err == nil
}

func frameHeader(s Step) string {
	who := "game"
	if s.Seat >= 0 {
		who = fmt.Sprintf("S%d", s.Seat)
	}
	return fmt.Sprintf("#%d T%d %s active=S%d | %s %s", s.N, s.Turn, s.Phase, s.Active, who, s.Text)
}

func WriteTape(w io.Writer, t *Tape) error {
	bw := bufio.NewWriter(w)
	fmt.Fprintln(bw, tapeMagic)
	for _, h := range t.Header {
		fmt.Fprintln(bw, h)
	}
	prev := map[string]string{}
	lastTurn := -1
	for _, s := range t.Steps {
		if s.Turn != lastTurn {
			fmt.Fprintf(bw, "\n== TURN %d (active S%d) ==\n", s.Turn, s.Active)
			lastTurn = s.Turn
		}
		fmt.Fprintln(bw, frameHeader(s))
		for _, d := range s.Decisions {
			fmt.Fprintln(bw, "  ? "+d)
		}
		for _, k := range boardKeys(s.Board) {
			if prev[k] != s.Board[k] {
				fmt.Fprintf(bw, "  @%s %s\n", k, s.Board[k])
				prev[k] = s.Board[k]
			}
		}
	}
	if len(t.Footer) > 0 {
		fmt.Fprintln(bw)
		for _, f := range t.Footer {
			fmt.Fprintln(bw, f)
		}
	}
	return bw.Flush()
}

var frameRE = regexp.MustCompile(`^#(\d+) T(-?\d+) (\S+) active=S(-?\d+) \| (\S+) (.*)$`)

// ReadTape parses a tape and rebuilds the FULL board at every frame by
// carrying unchanged @ lines forward.
func ReadTape(r io.Reader) (*Tape, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	t := &Tape{}
	if !sc.Scan() || strings.TrimSpace(sc.Text()) != tapeMagic {
		return nil, fmt.Errorf("not a tape (missing %q header)", tapeMagic)
	}
	cur := map[string]string{}
	var st *Step
	inFooter := false
	flush := func() {
		if st != nil {
			st.Board = copyMap(cur)
			t.Steps = append(t.Steps, *st)
			st = nil
		}
	}
	for sc.Scan() {
		ln := sc.Text()
		if inFooter {
			t.Footer = append(t.Footer, ln)
			continue
		}
		if m := frameRE.FindStringSubmatch(ln); m != nil {
			flush()
			n, _ := strconv.Atoi(m[1])
			turn, _ := strconv.Atoi(m[2])
			act, _ := strconv.Atoi(m[4])
			seat := -1
			if k, ok := seatNum(m[5]); ok {
				seat = k
			}
			kind := m[6]
			if i := strings.IndexByte(kind, ' '); i >= 0 {
				kind = kind[:i]
			}
			st = &Step{N: n, Turn: turn, Phase: m[3], Active: act, Seat: seat, Kind: kind, Text: m[6]}
			continue
		}
		switch {
		case strings.HasPrefix(ln, "  ? ") && st != nil:
			st.Decisions = append(st.Decisions, ln[4:])
		case strings.HasPrefix(ln, "  @") && st != nil:
			kv := ln[3:]
			if i := strings.IndexByte(kv, ' '); i > 0 {
				cur[kv[:i]] = kv[i+1:]
			}
		case strings.HasPrefix(ln, "== TURN "), strings.TrimSpace(ln) == "":
		case strings.HasPrefix(ln, cardTextHeading):
			flush()
			inFooter = true
			t.Footer = append(t.Footer, ln)
		case len(t.Steps) == 0 && st == nil:
			t.Header = append(t.Header, ln)
		}
	}
	flush()
	return t, sc.Err()
}

func copyMap(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// FindTurn returns the index of the first frame of turn n, or -1.
func (t *Tape) FindTurn(n int) int {
	for i, s := range t.Steps {
		if s.Turn == n {
			return i
		}
	}
	return -1
}

// RenderFrame prints one frame with the FULL board (every seat + stack),
// plus `context` preceding action headers so the reader sees what led here.
func RenderFrame(w io.Writer, t *Tape, i, context int) {
	if i < 0 || i >= len(t.Steps) {
		fmt.Fprintf(w, "no frame %d (tape has %d frames)\n", i, len(t.Steps))
		return
	}
	from := i - context
	if from < 0 {
		from = 0
	}
	for j := from; j < i; j++ {
		fmt.Fprintln(w, "   "+frameHeader(t.Steps[j]))
	}
	s := t.Steps[i]
	fmt.Fprintln(w, ">> "+frameHeader(s))
	for _, d := range s.Decisions {
		fmt.Fprintln(w, "   ? "+d)
	}
	fmt.Fprintf(w, "   board after frame %d of %d:\n", i, len(t.Steps)-1)
	for _, k := range boardKeys(s.Board) {
		fmt.Fprintf(w, "   @%s %s\n", k, s.Board[k])
	}
}

// REPL drives frame stepping over a loaded tape. Commands:
//
//	n [k]   forward k frames (default 1)     b [k]  back k frames
//	t N     jump to first frame of turn N    g N    go to frame N
//	nt/bt   next / previous turn             / text find next frame containing text
//	q       quit
func REPL(in io.Reader, out io.Writer, t *Tape, start int) {
	cur := start
	if cur < 0 || cur >= len(t.Steps) {
		cur = 0
	}
	RenderFrame(out, t, cur, 0)
	sc := bufio.NewScanner(in)
	for {
		fmt.Fprint(out, "tape> ")
		if !sc.Scan() {
			fmt.Fprintln(out)
			return
		}
		f := strings.Fields(sc.Text())
		if len(f) == 0 {
			f = []string{"n"}
		}
		arg := 1
		if len(f) > 1 {
			if v, err := strconv.Atoi(f[1]); err == nil {
				arg = v
			}
		}
		switch f[0] {
		case "q", "quit", "exit":
			return
		case "n", "next":
			cur = clamp(cur+arg, len(t.Steps))
		case "b", "back":
			cur = clamp(cur-arg, len(t.Steps))
		case "g", "go":
			cur = clamp(arg, len(t.Steps))
		case "t", "turn":
			if j := t.FindTurn(arg); j >= 0 {
				cur = j
			} else {
				fmt.Fprintf(out, "no turn %d\n", arg)
				continue
			}
		case "nt":
			if j := t.FindTurn(t.Steps[cur].Turn + 1); j >= 0 {
				cur = j
			}
		case "bt":
			if j := t.FindTurn(t.Steps[cur].Turn - 1); j >= 0 {
				cur = j
			}
		case "/":
			q := strings.Join(f[1:], " ")
			found := false
			for j := cur + 1; j < len(t.Steps); j++ {
				if strings.Contains(frameHeader(t.Steps[j]), q) {
					cur, found = j, true
					break
				}
			}
			if !found {
				fmt.Fprintf(out, "%q not found after frame %d\n", q, cur)
				continue
			}
		default:
			fmt.Fprintln(out, "commands: n [k], b [k], g N, t N, nt, bt, / text, q")
			continue
		}
		RenderFrame(out, t, cur, 0)
	}
}

func clamp(i, n int) int {
	if i < 0 {
		return 0
	}
	if i >= n {
		return n - 1
	}
	return i
}
