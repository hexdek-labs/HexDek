package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// graveyard_actor.go — the actor of a printed "whenever <actor> dies" /
// "whenever <actor> is put into a graveyard from the battlefield" observer
// trigger, read as a small grammar instead of a list of fixed wordings.
//
//	Athreos, God of Passage  "another creature you own dies"
//	Prince of Thralls        "a permanent an opponent controls is put into a graveyard"
//	Teysa, Orzhov Scion      "another black creature you control dies"
//	Rising Populace          "another creature or planeswalker you control dies"
//	Soulcatcher              "a creature with flying dies"
//	Kheru Bloodsucker        "a creature you control with toughness 4 or greater dies"
//	Joel, Resolute Survivor  "a creature token dies"
//	Kothophed                "a permanent owned by another player is put into a graveyard from the battlefield"
//	Yomiji                   "a legendary permanent other than ~ is put into a graveyard from the battlefield"
//
// deathSpecFromRaw (observer_raw_dispatch.go) keeps the wordings it knew;
// this reader takes the ones it refused (about 60 corpus abilities never
// fired). Actors it cannot read ("dealt damage by this creature this
// turn", "of the chosen type", "blocking this creature") stay silent.

type graveyardActor struct {
	another  bool
	nontoken bool
	token    bool // "a creature token"
	dies     bool // "dies" (a creature / planeswalker) vs "is put into a graveyard"
	nouns    []string
	adjs     []string // colours, "legendary", "non-<x>", subtypes before the noun
	control  string   // "", "you", "opponent"
	owner    string   // "", "you", "other", "not_you_own"
	withKw   string
	tough    int // "with toughness N or greater"
	pow      int // "with power N or less" (pow >= 0 when set)
	powSet   bool
	gyOwner  string // "your graveyard" / "an opponent's graveyard"
	notSelf  bool   // "other than ~"
	// damagedBy: "dealt damage by <this creature | ~ | equipped creature |
	// enchanted creature> this turn" (damaged_by.go).
	damagedBy string
}

var (
	reGYActorHead     = regexp.MustCompile(`^(?:whenever|when) (a|an|another) (.+?) (dies|is put into (a|your|an opponent's|any|a player's) graveyard)(?: from (?:the battlefield|play))?$`)
	reGYDealtDamageBy = regexp.MustCompile(` dealt damage by ((?:this creature|equipped creature|enchanted creature|~(?: [a-z]+)?|[a-z]+)) this turn`)
	reGYWithKw        = regexp.MustCompile(` with (flying|defender|shadow|first strike|deathtouch|trample|haste|lifelink|vigilance|reach|menace)$`)
	reGYWithTough     = regexp.MustCompile(` with toughness (\d+) or greater$`)
	reGYWithPower     = regexp.MustCompile(` with power (\d+) or less$`)
	gyColorLetters    = map[string]string{"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G"}
)

func parseGraveyardActor(raw string) (graveyardActor, bool) {
	low := strings.ToLower(strings.TrimSpace(raw))
	head, _, _ := strings.Cut(low, ", ")
	m := reGYActorHead.FindStringSubmatch(head)
	if m == nil {
		return graveyardActor{}, false
	}
	a := graveyardActor{another: m[1] == "another", dies: m[3] == "dies"}
	switch m[4] {
	case "your":
		a.gyOwner = "you"
	case "an opponent's":
		a.gyOwner = "opponent"
	}
	d := " " + m[2]
	if mm := reGYDealtDamageBy.FindStringSubmatch(d); mm != nil {
		a.damagedBy = mm[1]
		d = strings.Replace(d, mm[0], "", 1)
	}
	for _, bad := range []string{" dealt damage", " chosen type", " blocking", " greatest", " this turn", " named", " counter"} {
		if strings.Contains(d, bad) {
			return graveyardActor{}, false
		}
	}
	if mm := reGYWithKw.FindStringSubmatch(d); mm != nil {
		a.withKw = mm[1]
		d = strings.TrimSuffix(d, mm[0])
	}
	if mm := reGYWithTough.FindStringSubmatch(d); mm != nil {
		a.tough, _ = strconv.Atoi(mm[1])
		d = strings.TrimSuffix(d, mm[0])
	}
	if mm := reGYWithPower.FindStringSubmatch(d); mm != nil {
		a.pow, _ = strconv.Atoi(mm[1])
		a.powSet = true
		d = strings.TrimSuffix(d, mm[0])
	}
	for _, c := range []struct{ suffix, control, owner string }{
		{" you control but don't own", "you", "not_you_own"},
		{" an opponent controls", "opponent", ""},
		{" you control", "you", ""},
		{" you own", "", "you"},
		{" owned by another player", "", "other"},
	} {
		if strings.HasSuffix(d, c.suffix) {
			a.control, a.owner = c.control, c.owner
			d = strings.TrimSuffix(d, c.suffix)
			break
		}
	}
	for _, o := range []string{" other than ~", " other than this enchantment", " other than this creature", " other than this artifact"} {
		if strings.HasSuffix(d, o) {
			a.notSelf = true
			d = strings.TrimSuffix(d, o)
			break
		}
	}
	words := strings.Fields(d)
	if len(words) == 0 {
		return graveyardActor{}, false
	}
	if words[0] == "nontoken" {
		a.nontoken = true
		words = words[1:]
	}
	if n := len(words); n > 0 && words[n-1] == "token" {
		a.token = true
		words = words[:n-1]
	}
	// Nouns: the last word, plus "X or Y" alternatives.
	var nouns, adjs []string
	for i := 0; i < len(words); i++ {
		w := words[i]
		if i+2 < len(words) && words[i+1] == "or" {
			nouns = append(nouns, w, words[i+2])
			i += 2
			continue
		}
		if i == len(words)-1 {
			nouns = append(nouns, w)
		} else {
			adjs = append(adjs, w)
		}
	}
	if len(nouns) == 0 {
		return graveyardActor{}, false
	}
	a.nouns, a.adjs = nouns, adjs
	if a.dies {
		// "dies" needs a creature or planeswalker among the nouns, or a
		// creature subtype ("another zombie dies").
		ok := false
		for _, n := range nouns {
			if n != "permanent" && n != "artifact" && n != "enchantment" && n != "land" {
				ok = true
			}
		}
		if !ok {
			return graveyardActor{}, false
		}
	}
	return a, true
}

func gyNounMatches(gs *GameState, p *Permanent, noun string) bool {
	switch noun {
	case "permanent":
		return true
	case "creature", "artifact", "enchantment", "land", "planeswalker":
		return p.hasType(noun) || (p.Card != nil && cardHasType(p.Card, noun))
	}
	return p.Card != nil && (cardHasSubtype(p.Card, noun) || p.hasType(noun))
}

func gyAdjMatches(gs *GameState, p *Permanent, adj string) bool {
	colors := cardColors(p.Card)
	if neg, ok := strings.CutPrefix(adj, "non-"); ok {
		return !gyAdjMatches(gs, p, neg)
	}
	if neg, ok := strings.CutPrefix(adj, "non"); ok && neg != "" && neg != "token" {
		if _, isColor := gyColorLetters[neg]; isColor || neg == "artifact" || neg == "legendary" || neg == "creature" {
			return !gyAdjMatches(gs, p, neg)
		}
	}
	if letter, ok := gyColorLetters[adj]; ok {
		_, has := colors[letter]
		return has
	}
	switch adj {
	case "multicolored":
		return len(colors) > 1
	case "colorless":
		return len(colors) == 0
	case "legendary":
		return p.IsLegendary()
	case "artifact", "enchantment", "land", "creature":
		return gyNounMatches(gs, p, adj)
	}
	// A subtype before the noun: "another zombie creature", "a sliver
	// creature".
	return p.Card != nil && (cardHasSubtype(p.Card, adj) || p.hasType(adj))
}

// graveyardActorMatches reports whether dying (moving battlefield →
// graveyard) is the observer's actor.
func graveyardActorMatches(gs *GameState, a graveyardActor, observer, dying *Permanent) bool {
	if dying == nil || dying.Card == nil || observer == nil {
		return false
	}
	if (a.another || a.notSelf) && dying == observer {
		return false
	}
	if a.nontoken && dying.IsToken() {
		return false
	}
	if a.token && !dying.IsToken() {
		return false
	}
	nounOK := false
	for _, n := range a.nouns {
		if gyNounMatches(gs, dying, n) {
			nounOK = true
			break
		}
	}
	if !nounOK {
		return false
	}
	for _, adj := range a.adjs {
		if !gyAdjMatches(gs, dying, adj) {
			return false
		}
	}
	switch a.control {
	case "you":
		if dying.Controller != observer.Controller {
			return false
		}
	case "opponent":
		if dying.Controller == observer.Controller {
			return false
		}
	}
	owner := dying.Owner
	if dying.Card != nil {
		owner = dying.Card.Owner
	}
	switch a.owner {
	case "you":
		if owner != observer.Controller {
			return false
		}
	case "other", "not_you_own":
		if owner == observer.Controller {
			return false
		}
	}
	switch a.gyOwner {
	case "you":
		if owner != observer.Controller {
			return false
		}
	case "opponent":
		if owner == observer.Controller {
			return false
		}
	}
	if a.withKw != "" && !dying.HasKeyword(a.withKw) {
		return false
	}
	if a.tough > 0 && dying.Toughness() < a.tough {
		return false
	}
	if a.powSet && dying.Power() > a.pow {
		return false
	}
	if a.damagedBy != "" {
		if a.damagedBy != "equipped creature" && a.damagedBy != "enchanted creature" && !damagedBySelfWord(observer, a.damagedBy) {
			return false
		}
		src := damagedBySource(observer, a.damagedBy)
		if src == nil || !dying.DamagedBy[src] {
			return false
		}
	}
	return true
}
