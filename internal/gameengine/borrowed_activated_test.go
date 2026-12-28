package gameengine

import (
	"math/rand"
	"strconv"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "<this> has all activated abilities of <set>" (astload
// borrow_activated.go + borrowed_activated.go). Verbatim rows of the
// 2026-10-16 prod ast_dataset.jsonl: every borrower below did nothing
// before (Trazyn was a lone <long-tail:…> placeholder; the others a
// parsed_tail / conditional_static), so none of them had a single
// borrowed ability. 4 seats, the borrower on seat 1.
const borrowRows = `{"name": "Mirran Safehouse", "oracle_text": "As long as this artifact is on the battlefield, it has all activated abilities of all land cards in all graveyards.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mirran Safehouse", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as this artifact is on the battlefield, it has all activated abilities of all land cards in all graveyards"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as this artifact is on the battlefield, it has all activated abilities of all land cards in all graveyards"], "layer": null}, "raw": "as long as this artifact is on the battlefield, it has all activated abilities of all land cards in all graveyards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Robaran Mercenaries", "oracle_text": "Vigilance\nThis creature has all activated abilities of all legendary creatures you control.", "type_line": "Creature — Human Mercenary", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Robaran Mercenaries", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["this creature has all activated abilities of all legendary creatures you control"], "layer": null}, "raw": "this creature has all activated abilities of all legendary creatures you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Trazyn the Infinite", "oracle_text": "Deathtouch\nPrismatic Gallery — As long as Trazyn is on the battlefield, it has all activated abilities of all artifact cards in your graveyard.", "type_line": "Legendary Artifact Creature — Necron", "mana_cost": "{4}{B}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Trazyn the Infinite", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["trazyn_the_infinite"], "layer": null}, "raw": "<long-tail:trazyn_the_infinite>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Marvin, Murderous Mimic", "oracle_text": "Marvin has all activated abilities of creatures you control that don't have the same name as this creature.", "type_line": "Legendary Artifact Creature — Toy", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Marvin, Murderous Mimic", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["~ has all activated abilities of creatures you control that don't have the same name as this creature"], "layer": null}, "raw": "~ has all activated abilities of creatures you control that don't have the same name as this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Necrotic Ooze", "oracle_text": "As long as this creature is on the battlefield, it has all activated abilities of all creature cards in all graveyards.", "type_line": "Creature — Ooze", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Necrotic Ooze", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as this creature is on the battlefield, it has all activated abilities of all creature cards in all graveyards"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as this creature is on the battlefield, it has all activated abilities of all creature cards in all graveyards"], "layer": null}, "raw": "as long as this creature is on the battlefield, it has all activated abilities of all creature cards in all graveyards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thranduil, the Elvenking", "oracle_text": "Thranduil has all activated abilities of all Elf cards in your graveyard.\nWhenever another legendary Elf you control enters, draw two cards, then discard a card.", "type_line": "Legendary Creature — Elf Noble", "mana_cost": "{2}{B}{G}{U}", "cmc": 5.0, "colors": ["B", "G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Thranduil, the Elvenking", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["~ has all activated abilities of all elf cards in your graveyard"], "layer": null}, "raw": "~ has all activated abilities of all elf cards in your graveyard"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_typed_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Discard", "kind": "discard", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "controller"}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another legendary elf you control enters, draw two cards, then discard a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Patchwork Crawler", "oracle_text": "{2}{U}: Exile target creature card from your graveyard and put a +1/+1 counter on this creature.\nThis creature has all activated abilities of all creature cards exiled with it.", "type_line": "Creature — Zombie Horror", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Patchwork Crawler", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "timing_restriction": null, "raw": "{2}{u}: exile target creature card from your graveyard and put a +1/+1 counter on this creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["this creature has all activated abilities of all creature cards exiled with it"], "layer": null}, "raw": "this creature has all activated abilities of all creature cards exiled with it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Drana and Linvala", "oracle_text": "Flying, vigilance\nActivated abilities of creatures your opponents control can't be activated.\nDrana and Linvala has all activated abilities of all creatures your opponents control. You may spend mana as though it were mana of any color to activate those abilities.", "type_line": "Legendary Creature — Vampire Angel", "mana_cost": "{1}{W}{W}{B}", "cmc": 4.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Drana and Linvala", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "activated_cant", "args": ["creatures your opponents control"], "layer": null}, "raw": "activated abilities of creatures your opponents control can't be activated"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["~ has all activated abilities of all creatures your opponents control"], "layer": null}, "raw": "~ has all activated abilities of all creatures your opponents control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "spend_any_color", "args": ["activate those abilities"], "layer": null}, "raw": "you may spend mana as though it were mana of any color to activate those abilities"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sharkey, Tyrant of the Shire", "oracle_text": "Activated abilities of lands your opponents control can't be activated unless they're mana abilities.\nSharkey has all activated abilities of lands your opponents control except mana abilities.\nMana of any type can be spent to activate Sharkey's abilities.", "type_line": "Legendary Creature — Avatar Rogue", "mana_cost": "{2}{U}{B}", "cmc": 4.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "Sharkey, Tyrant of the Shire", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "activated_cant", "args": ["lands your opponents control"], "layer": null}, "raw": "activated abilities of lands your opponents control can't be activated unless they're mana abilities"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["~ has all activated abilities of lands your opponents control except mana abilities"], "layer": null}, "raw": "~ has all activated abilities of lands your opponents control except mana abilities"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "any_type_mana_rider", "args": ["activate"], "layer": null}, "raw": "mana of any type can be spent to activate ~'s abilities"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Experiment Kraj", "oracle_text": "Experiment Kraj has all activated abilities of each other creature with a +1/+1 counter on it.\n{T}: Put a +1/+1 counter on target creature.", "type_line": "Legendary Creature — Ooze Mutant", "mana_cost": "{2}{G}{G}{U}{U}", "cmc": 6.0, "colors": ["G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Experiment Kraj", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["~ has all activated abilities of each other creature with a +1/+1 counter on it"], "layer": null}, "raw": "~ has all activated abilities of each other creature with a +1/+1 counter on it"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{t}: put a +1/+1 counter on target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Dark Impostor", "oracle_text": "{4}{B}{B}: Exile target creature and put a +1/+1 counter on this creature.\nThis creature has all activated abilities of all creature cards exiled with it.", "type_line": "Creature — Vampire Assassin", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Dark Impostor", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{4}", "generic": 4, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "timing_restriction": null, "raw": "{4}{b}{b}: exile target creature and put a +1/+1 counter on this creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["this creature has all activated abilities of all creature cards exiled with it"], "layer": null}, "raw": "this creature has all activated abilities of all creature cards exiled with it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Manascape Refractor", "oracle_text": "This artifact enters tapped.\nThis artifact has all activated abilities of all lands on the battlefield.\nYou may spend mana as though it were mana of any color to pay the activation costs of this artifact's abilities.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Manascape Refractor", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["etb_tapped_self"], "layer": null}, "raw": "<per-card:etb_tapped_self>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["manascape_refractor_has_all_land_activated_abilities"], "layer": null}, "raw": "<per-card:manascape_refractor_has_all_land_activated_abilities>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["any_color_to_pay_self_activations"], "layer": null}, "raw": "<per-card:any_color_to_pay_self_activations>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Myr Welder", "oracle_text": "Imprint — {T}: Exile target artifact card from a graveyard.\nThis creature has all activated abilities of all cards exiled with it.", "type_line": "Artifact Creature — Myr", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Myr Welder", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["imprint - {t}"]}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "imprint - {t}: exile target artifact card from a graveyard"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["this creature has all activated abilities of all cards exiled with it"], "layer": null}, "raw": "this creature has all activated abilities of all cards exiled with it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ghost Quarter", "oracle_text": "{T}: Add {C}.\n{T}, Sacrifice this land: Destroy target land. Its controller may search their library for a basic land card, put it onto the battlefield, then shuffle.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Ghost Quarter", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "land", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{t}, sacrifice this land: destroy target land"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chain_controller_may", "args": ["its controller may search their library for a basic land card, put it onto the battlefield, then shuffle"], "layer": null}, "raw": "its controller may search their library for a basic land card, put it onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Prodigal Sorcerer", "oracle_text": "{T}: This creature deals 1 damage to any target.", "type_line": "Creature — Human Wizard Sorcerer", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Prodigal Sorcerer", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{t}: this creature deals 1 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Krenko, Mob Boss", "oracle_text": "{T}: Create X 1/1 red Goblin creature tokens, where X is the number of Goblins you control.", "type_line": "Legendary Creature — Goblin Warrior", "mana_cost": "{2}{R}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Krenko, Mob Boss", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": "x", "pt": [1, 1], "types": ["goblin"], "color": ["R"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{t}: create x 1/1 red goblin creature tokens, where x is the number of goblins you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Llanowar Elves", "oracle_text": "{T}: Add {G}.", "type_line": "Creature — Elf Druid", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Llanowar Elves", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rod of Ruin", "oracle_text": "{3}, {T}: This artifact deals 1 damage to any target.", "type_line": "Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Rod of Ruin", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{3}, {t}: this artifact deals 1 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mind Stone", "oracle_text": "{T}: Add {C}.\n{1}, {T}, Sacrifice this artifact: Draw a card.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mind Stone", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}, {t}, sacrifice this artifact: draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func borrowCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(borrowRows))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func borrowCard(t *testing.T, c *astload.Corpus, name string, owner int, types ...string) *Card {
	t.Helper()
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return &Card{Name: name, AST: ast, Owner: owner, Types: types, BasePower: 2, BaseToughness: 2}
}

func borrowPerm(gs *GameState, c *Card, seat int) *Permanent {
	p := &Permanent{Card: c, Controller: seat, Owner: c.Owner, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	return p
}

// borrowedRaws lists the raw text of the borrower's activated abilities
// beyond its printed ones.
func borrowedRaws(p *Permanent) []string {
	base := printedAST(p)
	var out []string
	for _, ab := range p.Card.AST.Abilities[len(base.Abilities):] {
		if a, ok := ab.(*gameast.Activated); ok {
			out = append(out, a.Raw)
		}
	}
	return out
}

func TestBorrowActivated_CompilesThePhraseFamily(t *testing.T) {
	c := borrowCorpus(t)
	for _, name := range []string{"Trazyn the Infinite", "Necrotic Ooze", "Thranduil, the Elvenking", "Mirran Safehouse",
		"Robaran Mercenaries", "Marvin, Murderous Mimic", "Experiment Kraj", "Sharkey, Tyrant of the Shire",
		"Drana and Linvala", "Myr Welder", "Dark Impostor", "Patchwork Crawler"} {
		ast, _ := c.Get(name)
		if len(borrowParts(ast)) != 1 {
			t.Errorf("%s: %d borrow parts, want 1", name, len(borrowParts(ast)))
		}
	}
	trazyn, _ := c.Get("Trazyn the Infinite")
	if !hasKeywordAST(trazyn, "deathtouch") {
		t.Errorf("Trazyn lost Deathtouch")
	}
}

func hasKeywordAST(ast *gameast.CardAST, kw string) bool {
	for _, ab := range ast.Abilities {
		if k, ok := ab.(*gameast.Keyword); ok && strings.EqualFold(k.Name, kw) {
			return true
		}
	}
	return false
}

func TestBorrowActivated_Table(t *testing.T) {
	c := borrowCorpus(t)
	type donor struct {
		name  string
		zone  string // graveyard / battlefield / exiled_with
		seat  int
		types []string
		plus1 bool // +1/+1 counter on it
	}
	cases := []struct {
		borrower string
		types    []string
		donors   []donor
		want     []string // borrowed raws, in order
	}{
		{"Trazyn the Infinite", []string{"artifact", "creature", "legendary", "necron"},
			[]donor{{"Rod of Ruin", "graveyard", 1, []string{"artifact"}, false}, {"Mind Stone", "graveyard", 2, []string{"artifact"}, false},
				{"Prodigal Sorcerer", "graveyard", 1, []string{"creature"}, false}},
			[]string{"{3}, {t}: this artifact deals 1 damage to any target"}},
		{"Necrotic Ooze", []string{"creature", "ooze"},
			[]donor{{"Prodigal Sorcerer", "graveyard", 3, []string{"creature"}, false}, {"Rod of Ruin", "graveyard", 1, []string{"artifact"}, false}},
			[]string{"{t}: this creature deals 1 damage to any target"}},
		{"Thranduil, the Elvenking", []string{"creature", "legendary", "elf", "noble"},
			[]donor{{"Llanowar Elves", "graveyard", 1, []string{"creature", "elf", "druid"}, false}, {"Prodigal Sorcerer", "graveyard", 1, []string{"creature"}, false},
				{"Llanowar Elves", "graveyard", 2, []string{"creature", "elf", "druid"}, false}},
			[]string{"{t}: add {g}"}},
		{"Mirran Safehouse", []string{"artifact"},
			[]donor{{"Ghost Quarter", "graveyard", 0, []string{"land"}, false}},
			[]string{"{t}: add {c}", "{t}, sacrifice this land: destroy target land"}},
		{"Robaran Mercenaries", []string{"creature"},
			[]donor{{"Krenko, Mob Boss", "battlefield", 1, []string{"creature", "legendary", "goblin"}, false}, {"Prodigal Sorcerer", "battlefield", 1, []string{"creature"}, false}},
			[]string{"{t}: create x 1/1 red goblin creature tokens, where x is the number of goblins you control"}},
		{"Marvin, Murderous Mimic", []string{"creature", "legendary"},
			[]donor{{"Prodigal Sorcerer", "battlefield", 1, []string{"creature"}, false}, {"Prodigal Sorcerer", "battlefield", 2, []string{"creature"}, false}},
			[]string{"{t}: this creature deals 1 damage to any target"}},
		{"Experiment Kraj", []string{"creature", "legendary"},
			[]donor{{"Prodigal Sorcerer", "battlefield", 2, []string{"creature"}, true}, {"Krenko, Mob Boss", "battlefield", 3, []string{"creature", "legendary"}, false}},
			[]string{"{t}: this creature deals 1 damage to any target"}},
		{"Sharkey, Tyrant of the Shire", []string{"creature", "legendary"},
			[]donor{{"Ghost Quarter", "battlefield", 2, []string{"land"}, false}, {"Ghost Quarter", "battlefield", 1, []string{"land"}, false}},
			[]string{"{t}, sacrifice this land: destroy target land"}},
		{"Drana and Linvala", []string{"creature", "legendary"},
			[]donor{{"Prodigal Sorcerer", "battlefield", 0, []string{"creature"}, false}, {"Krenko, Mob Boss", "battlefield", 1, []string{"creature"}, false}},
			[]string{"{t}: this creature deals 1 damage to any target"}},
		{"Myr Welder", []string{"artifact", "creature"},
			[]donor{{"Rod of Ruin", "exiled_with", 2, []string{"artifact"}, false}, {"Mind Stone", "graveyard", 1, []string{"artifact"}, false}},
			[]string{"{3}, {t}: this artifact deals 1 damage to any target"}},
		{"Dark Impostor", []string{"creature"},
			[]donor{{"Prodigal Sorcerer", "exiled_with", 2, []string{"creature"}, false}, {"Rod of Ruin", "exiled_with", 2, []string{"artifact"}, false}},
			[]string{"{t}: this creature deals 1 damage to any target"}},
	}
	for _, tc := range cases {
		t.Run(tc.borrower, func(t *testing.T) {
			gs := NewGameState(4, rand.New(rand.NewSource(7)), nil)
			b := borrowPerm(gs, borrowCard(t, c, tc.borrower, 1, tc.types...), 1)
			printed := len(b.Card.AST.Abilities)
			for _, d := range tc.donors {
				dc := borrowCard(t, c, d.name, d.seat, d.types...)
				switch d.zone {
				case "graveyard":
					gs.Seats[d.seat].Graveyard = append(gs.Seats[d.seat].Graveyard, dc)
				case "exiled_with":
					gs.Seats[d.seat].Exile = append(gs.Seats[d.seat].Exile, dc)
					b.LinkedExile = append(b.LinkedExile, dc)
				case "battlefield":
					q := borrowPerm(gs, dc, d.seat)
					if d.plus1 {
						q.Counters["+1/+1"] = 1
					}
				}
			}
			RefreshBorrowedActivated(gs, 1)
			got := borrowedRaws(b)
			if strings.Join(got, " | ") != strings.Join(tc.want, " | ") {
				t.Fatalf("borrowed %q, want %q", got, tc.want)
			}
			if len(printedAST(b).Abilities) != printed {
				t.Errorf("printed AST changed: %d abilities, want %d", len(printedAST(b).Abilities), printed)
			}
			// Leaving the battlefield gives the printed AST back.
			FireZoneChangeTriggers(gs, b, b.Card, "battlefield", "graveyard")
			if b.Card.AST.BorrowBase != nil || len(b.Card.AST.Abilities) != printed {
				t.Errorf("borrowed abilities kept after leaving the battlefield")
			}
		})
	}
}

// The borrowed ability is activated and resolved by the engine exactly
// like the printed one, with the borrower as its source: Trazyn taps to
// deal Rod of Ruin's 1 damage to the same player the Rod itself would
// hit, on the same board. When the Rod leaves the graveyard the ability
// goes.
func TestBorrowActivated_TrazynActivatesRodOfRuin(t *testing.T) {
	c := borrowCorpus(t)
	board := func() *GameState {
		gs := NewGameState(4, rand.New(rand.NewSource(7)), nil)
		gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
		for _, s := range gs.Seats {
			s.Life = 40
		}
		gs.Seats[1].ManaPool = 3
		return gs
	}
	lives := func(gs *GameState) []int {
		var out []int
		for _, s := range gs.Seats {
			out = append(out, s.Life)
		}
		return out
	}

	printed := board()
	rod := borrowPerm(printed, borrowCard(t, c, "Rod of Ruin", 1, "artifact"), 1)
	if err := ActivateAbility(printed, 1, rod, 0, nil); err != nil {
		t.Fatalf("activate the Rod: %v", err)
	}
	DrainStack(printed)

	gs := board()
	trazyn := borrowPerm(gs, borrowCard(t, c, "Trazyn the Infinite", 1, "artifact", "creature"), 1)
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, borrowCard(t, c, "Rod of Ruin", 1, "artifact"))
	RefreshBorrowedActivated(gs, 1)
	idx := -1
	for i, ab := range trazyn.Card.AST.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && strings.Contains(a.Raw, "1 damage") {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatalf("Trazyn has no borrowed Rod of Ruin ability: %d abilities", len(trazyn.Card.AST.Abilities))
	}
	if err := ActivateAbility(gs, 1, trazyn, idx, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	if !trazyn.Tapped || gs.Seats[1].ManaPool != 0 {
		t.Errorf("the {3}, {T} cost was not paid: tapped=%v pool=%d", trazyn.Tapped, gs.Seats[1].ManaPool)
	}
	want, got := lives(printed), lives(gs)
	if fmtInts(got) != fmtInts(want) || fmtInts(want) == "40 40 40 40" {
		t.Errorf("life after Trazyn's borrowed ability %v, after the Rod's own %v; want the same 1 damage", got, want)
	}
	gs.Seats[1].Graveyard = nil
	RefreshBorrowedActivated(gs, 1)
	if len(borrowedRaws(trazyn)) != 0 {
		t.Errorf("Trazyn kept the Rod's ability after the Rod left the graveyard")
	}
}

func fmtInts(xs []int) string {
	var b strings.Builder
	for i, x := range xs {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(strconv.Itoa(x))
	}
	return b.String()
}
