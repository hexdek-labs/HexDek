package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// residual_count_rewrite.go — a clause whose amount is a count the engine
// knows (parseSelfCalcCount: domain, opponents you have, your life total
// ...), written as "..., where X is [N plus] <count>" or "... for each
// <count>": the count is worked out when the clause resolves (CR 608.2h)
// and the clause is read again with the number in place ("Tribal Flames
// deals X damage to any target, where X is the number of basic land types
// among lands you control" with three types reads as "deals 3 damage";
// "You gain 2 life for each basic land type among lands you control" as
// "you gain 6 life").

var (
	reCountWhereX  = regexp.MustCompile(`^(.+?),? where x is (?:(\d+|one|two|three) plus )?(the number of .+)$`)
	reCountForEach = regexp.MustCompile(`^(.+?) for each (.+)$`)
	reCountXWord   = regexp.MustCompile(`\bx\b`)
	reCountPT      = regexp.MustCompile(`([+-])(\d+)/([+-])(\d+)`)
	reCountGain    = regexp.MustCompile(`\b(gains?|loses?) (\d+) life\b`)
	reCountPay     = regexp.MustCompile(`\{1\}$`)
)

func resolveCountRewriteText(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil {
		return false
	}
	low := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	if m := reCountWhereX.FindStringSubmatch(low); m != nil && reCountXWord.MatchString(m[1]) {
		cnt, ok := parseSelfCalcCount(m[3])
		if !ok {
			return false
		}
		n := cnt(gs, src)
		if m[2] != "" {
			if k, ok := selfCalcPlus(m[2]); ok {
				n += k
			}
		}
		body := reCountXWord.ReplaceAllString(m[1], strconv.Itoa(n))
		if strings.Contains(body, " where x") || strings.Contains(body, " for each ") {
			return false
		}
		return resolveResidualByText(gs, src, body)
	}
	if m := reCountForEach.FindStringSubmatch(low); m != nil {
		cnt, ok := parseSelfCalcCount(m[2])
		if !ok || strings.Contains(m[1], " for each ") {
			return false
		}
		n := cnt(gs, src)
		body, ok := multiplyClause(m[1], n)
		if !ok {
			return false
		}
		return resolveResidualByText(gs, src, body)
	}
	return false
}

// multiplyClause writes "<clause> for each <count>" with the amount n:
// "+1/+1" -> "+n/+n", "gain 2 life" -> "gain 2n life", "a card" -> "n
// cards", "a 1/1 ... token" -> "n 1/1 ... tokens", "pays {1}" -> "pays {n}".
func multiplyClause(c string, n int) (string, bool) {
	if n == 1 {
		return c, true
	}
	switch {
	case reCountPT.MatchString(c):
		return reCountPT.ReplaceAllStringFunc(c, func(s string) string {
			m := reCountPT.FindStringSubmatch(s)
			a, _ := strconv.Atoi(m[2])
			b, _ := strconv.Atoi(m[4])
			return m[1] + strconv.Itoa(a*n) + "/" + m[3] + strconv.Itoa(b*n)
		}), true
	case reCountGain.MatchString(c):
		return reCountGain.ReplaceAllStringFunc(c, func(s string) string {
			m := reCountGain.FindStringSubmatch(s)
			a, _ := strconv.Atoi(m[2])
			return m[1] + " " + strconv.Itoa(a*n) + " life"
		}), true
	case strings.HasSuffix(c, " a card"):
		return strings.TrimSuffix(c, " a card") + " " + strconv.Itoa(n) + " cards", true
	case strings.HasPrefix(c, "create a ") && strings.Contains(c, " token"):
		i := strings.Index(c, " token")
		return "create " + strconv.Itoa(n) + " " + c[len("create a "):i] + " tokens" + c[i+len(" token"):], true
	case reCountPay.MatchString(c):
		return reCountPay.ReplaceAllString(c, "{"+strconv.Itoa(n)+"}"), true
	}
	return "", false
}

func selfCalcPlus(s string) (int, bool) {
	switch s {
	case "one":
		return 1, true
	case "two":
		return 2, true
	case "three":
		return 3, true
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}
