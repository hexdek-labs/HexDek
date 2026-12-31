package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// clash_if_you_win.go — "When this creature enters, clash with an
// opponent. If you win, put a +1/+1 counter on this creature." (Adder-Staff
// Boggart, Bog Hoodlums, Oaken Brawler, Paperfin Rascal, Rosecot Knight,
// Nath's Elite; the spells Pollen Lullaby, Broken Ambitions, Captivating
// Glance ... — 25 cards).
//
// The clash resolver compared the revealed mana values and only logged who
// won; the exporter writes "If you win, <effect>" as an if_intervening_tail
// static with a state_flag_check(you_win) condition that nothing read. The
// clash now reports its result on the did-the-action-happen record
// (prior_action_r179.go: won = succeeded), and the sentence is a later
// sentence of the ability or spell that runs when you won
// (prior_action_tail.go).

// clashWinTailEffect is the effect of an "If you win, ..." static, or nil.
func clashWinTailEffect(st *gameast.Static) gameast.Effect {
	if st == nil || st.Condition != nil || st.Modification == nil || st.Modification.ModKind != "if_intervening_tail" ||
		len(st.Modification.Args) < 2 {
		return nil
	}
	cond, ok := st.Modification.Args[0].(*gameast.Modification)
	if !ok || cond == nil || cond.ModKind != "state_flag_check" || len(cond.Args) == 0 {
		return nil
	}
	if flag, _ := cond.Args[0].(string); flag != "you_win" {
		return nil
	}
	body, _ := st.Modification.Args[1].(string)
	if body == "" {
		return nil
	}
	return &gameast.ModificationEffect{ModKind: priorActionTailKind, Args: []interface{}{true, body}}
}
