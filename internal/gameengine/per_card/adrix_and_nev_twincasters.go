package per_card

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerAdrixAndNevTwincasters wires Adrix and Nev, Twincasters.
//
// Oracle text (Scryfall, verified 2026-05-04):
//
//	{2}{G}{U}
//	Legendary Creature — Merfolk Wizard
//	Ward {2}
//	If one or more tokens would be created under your control, twice
//	that many of those tokens are created instead.
//
// Implementation:
//   - The printed ability is a replacement effect, not a trigger. It is
//     modelled as an extra token minted as each of your tokens enters.
//     Registered as a collector (#1380): the handler runs as part of the
//     entering event and never puts an object on the stack. As a stack
//     trigger it went on the stack for every permanent entering the
//     battlefield, including opponents' lands, and then did nothing.
//   - The extra token is a copy of the token that entered: same name,
//     types, abilities and keywords (#1380). It used to be named
//     "<name> (Adrix copy)", which counted as a differently named token
//     (Gimbal, Gremlin Prodigy's X), and it had no abilities (a doubled
//     Treasure could not make mana).
//   - Adrix registers no would_create_token replacement, so every token
//     entering under your control gets exactly one extra copy here,
//     whichever path made it (the replacement chain, or a per_card maker
//     that bypasses it), and nothing is doubled twice.
//   - A game-level guard stops the extra token from being doubled again.
//   - Ward is handled by the AST keyword pipeline.
func registerAdrixAndNevTwincasters(r *Registry) {
	r.OnETB("Adrix and Nev, Twincasters", adrixAndNevETB)
	r.OnTriggerCollector("Adrix and Nev, Twincasters", "permanent_etb", adrixAndNevDouble)
}

// adrixAndNevETB registers the would_create_token doubler. Tokens made
// through the replacement chain are doubled there, so the maker sees all of
// them: Gimbal, Gremlin Prodigy puts its X counters on every Gremlin,
// including the doubled ones (tape r6 g501/g503: the copies were made after
// the fact, got no counters and died at 0/0). The permanent_etb copier
// below still doubles tokens a per_card maker put onto the battlefield
// directly.
func adrixAndNevETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil {
		return
	}
	gameengine.RegisterTokenDoublerControllerOnly(gs, perm)
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	perm.Flags[adrixDoublerFlag] = 1
}

const adrixDoublerFlag = "adrix_chain_doubler"

const adrixMintingFlag = "adrix_minting"

func adrixAndNevDouble(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "adrix_and_nev_token_doubler"
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	enteringPerm, _ := ctx["perm"].(*gameengine.Permanent)
	if enteringPerm == nil {
		enteringPerm, _ = ctx["permanent"].(*gameengine.Permanent)
	}
	if enteringPerm == nil || enteringPerm.Card == nil {
		return
	}
	if enteringPerm.Controller != perm.Controller {
		return
	}
	if !enteringPerm.IsToken() {
		return
	}
	if enteringPerm.Flags != nil && enteringPerm.Flags["adrix_copy"] == 1 {
		return
	}
	// Made by a creation event that went through the would_create_token
	// chain: the replacement registered at ETB already doubled it.
	if perm.Flags[adrixDoublerFlag] == 1 && gameengine.TokenChainMinting(gs) {
		return
	}
	// The extra token's own entry re-fires permanent_etb before this
	// handler returns; it must not be doubled again.
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	if gs.Flags[adrixMintingFlag] > 0 {
		return
	}
	gs.Flags[adrixMintingFlag]++
	defer func() { gs.Flags[adrixMintingFlag]-- }()

	src := enteringPerm.Card
	cp := src.DeepCopy()
	cp.InstanceID = ""
	cp.Owner = perm.Controller
	gameengine.MintTokenInstanceID(gs, cp, src.InstanceID, "")
	tokenPerm := enterBattlefieldWithETB(gs, perm.Controller, cp, enteringPerm.Tapped)
	if tokenPerm != nil {
		if tokenPerm.Flags == nil {
			tokenPerm.Flags = map[string]int{}
		}
		tokenPerm.Flags["adrix_copy"] = 1
		// Keywords a token maker gave the token as it was created.
		var kws []string
		for k := range enteringPerm.Flags {
			if strings.HasPrefix(k, "kw:") {
				kws = append(kws, strings.TrimPrefix(k, "kw:"))
			}
		}
		gameengine.SetKeywordFlags(gs, tokenPerm, kws...)
	}
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":     perm.Controller,
		"original": src.DisplayName(),
	})
}
