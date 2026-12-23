"""Seat-tracker language probe (r185). Read-only corpus scan.

Usage:
  1. Flatten Scryfall oracle-cards.json to [{name,text,cmdr,type}] (see
     docs/seat-tracker-plan-r185.md, "Method").
  2. python3 -I scripts/seat_tracker_language_probe.py cards.json fam.json phrases.json

Prints one row per regex family: total distinct cards, Commander-legal
cards, first five Commander-legal examples. fam.json holds the card names
per family; phrases.json the most common matched phrasings per family.
The families are deliberately loose (they over-match); counts are upper
bounds for language prevalence, not engine work items.
"""
import json,re,sys,collections
cards=json.load(open(sys.argv[1]))
Y=r"(?:you(?:'ve| have)?)"
OPP=r"(?:an opponent|each opponent|any opponent|one or more opponents|a player|any player|that player|target opponent|target player)"
F=collections.OrderedDict()
def f(k,p): F[k]=re.compile(p,re.I)
# ---- this-turn conditions (seat tallies)
f("T.gained_life", r"(?:if|as long as|unless|for each)[^.]{0,40}\byou(?:'ve| have)? gained (?:\w+ or more )?life this turn|you gained life this turn|life you(?:'ve| have)? gained this turn|amount of life you gained this turn")
f("T.gained_N_life", r"gained (?:\w+|\d+) or more life this turn")
f("T.lost_life_you", r"you(?:'ve| have)? lost (?:\w+ or more )?life this turn|life you(?:'ve| have)? lost this turn")
f("T.opp_lost_life", r"(?:opponent|opponents|player|players)[^.]{0,30}lost (?:\w+ or more )?life this turn|life (?:your )?opponents have lost this turn|life [^.]{0,20}opponents? lost this turn")
f("T.drew", r"(?:you(?:'ve| have)?|player has|opponent has|they've) drawn (?:\w+ or more |two or more |your second )?cards? this turn|drew (?:\w+ or more |two or more )?cards? this turn|cards? you(?:'ve| have)? drawn this turn|draws? (?:their|your|his or her) (?:second|third|first) card each turn")
f("T.milled", r"milled[^.]{0,20}this turn|cards? (?:were |was )?put into (?:your|a) graveyard from (?:your|a|anywhere)[^.]{0,30}this turn|(?:cards?|creatures?)[^.]{0,30}put into (?:your |a )?graveyards?[^.]{0,30}this turn")
f("T.cast_spell_any", r"(?:you(?:'ve| have)?|a player has|an opponent has|that player has|they've) cast (?:a|an|another|one or more|no|two or more|three or more|\w+ or more) [^.]{0,40}?spells? this turn|(?:you|they|player) (?:haven't|didn't|hasn't) cast [^.]{0,20}spells? this turn|spells? (?:you(?:'ve| have)?|they've|that player has|an opponent has) cast this turn")
f("T.cast_N_or_more", r"cast (?:two|three|four|five|\w+) or more spells this turn|(?:second|third|fourth|fifth) spell (?:you cast )?(?:each|this) turn|cast your (?:second|third|fourth|fifth) spell each turn")
f("T.second_spell_each_turn", r"(?:second|third|fourth) (?:spell|card|creature|instant|sorcery|noncreature spell)[^.]{0,30}each turn|more than one spell each turn|only one spell each turn")
f("T.storm_like", r"\bstorm\b|for each (?:other )?spell (?:cast|that was cast) before it this turn|spells? cast before it this turn")
f("T.foreach_cast_this_turn", r"for each (?:other )?[^.]{0,30}spells? (?:you(?:'ve| have)?|they've|cast) (?:cast )?this turn|number of [^.]{0,30}spells? (?:you(?:'ve| have)?|cast) [^.]{0,10}this turn")
f("T.foreach_cast_this_game", r"spells? you(?:'ve| have)? cast this game|cast this game|for each time you(?:'ve| have)? cast [^.]{0,40}this game|played this game")
f("T.creature_entered", r"(?:a |an |one or more |two or more |\w+ or more )?(?:creatures?|permanents?|artifacts?|lands?|enchantments?|tokens?|nontoken creatures?)[^.]{0,30}(?:entered|came into play) (?:the battlefield )?(?:under your control )?this turn|entered the battlefield under your control this turn")
f("T.creature_died", r"(?:creature|creatures|permanent|nontoken creature|another creature)[^.]{0,30}died this turn|(?:creature|creatures|permanents?)[^.]{0,40}put into a graveyard from the battlefield this turn")
f("T.attacked", r"(?:you(?:'ve| have)? attacked|attacked with [^.]{0,30}this turn|creatures? (?:you control )?attacked this turn|attacked this turn|you attacked)")
f("T.dealt_damage", r"(?:dealt|been dealt) (?:combat |noncombat )?damage (?:to [^.]{0,30})?this turn|(?:was|were|has been|have been) dealt damage this turn")
f("T.discarded", r"discarded [^.]{0,30}this turn|discarded a card this turn")
f("T.sacrificed", r"sacrificed [^.]{0,30}this turn")
f("T.counter_put", r"(?:counters? (?:were |was )?put on [^.]{0,40}this turn|put (?:one or more )?(?:a )?[^.]{0,20}counters? on [^.]{0,40}this turn)")
f("T.activated", r"activated (?:an |a |\w+ )?abilit(?:y|ies)[^.]{0,30}this turn|activate[^.]{0,40}(?:only|more than) once each turn|activate[^.]{0,40}no more than (?:once|twice|\w+ times) each turn")
f("T.land_played", r"(?:played|play) (?:a |an |\w+ )?(?:land|lands) this turn|land entered the battlefield under your control this turn|landfall")
f("T.token_created", r"created? (?:a |one or more |\w+ )?tokens? this turn|tokens? (?:you(?:'ve)? created|were created) this turn")
f("T.tapped_untapped", r"(?:became|become)s? tapped this turn|untapped this turn")
f("T.exiled_this_turn", r"(?:exiled|put into exile) [^.]{0,30}this turn|left the battlefield this turn|leaves the battlefield this turn")
f("T.searched", r"searched (?:your|their) library this turn")
f("T.committed_crime", r"committed a crime this turn|commit a crime")
f("T.descended", r"descended this turn|\bdescend \d")
f("T.surveilled_scried", r"(?:surveilled|scried) this turn")
f("T.revolt_morbid_raid", r"\b(?:revolt|morbid|raid|spectacle|ferocious)\b\s*[—-]")
f("T.coven_etc", r"\b(?:delirium|threshold|metalcraft|hellbent|coven|formidable|ferocious)\b")  # static-board, contrast
# ---- last turn
f("L.last_turn", r"last turn|since (?:your|their|his or her) last turn|since the end of your last turn|during your last turn")
f("L.werewolf_daybound", r"\bdaybound\b|\bnightbound\b|no spells were cast last turn|cast two or more spells last turn")
f("L.since_last_turn", r"since your last turn|since the beginning of your last turn|since you last")
# ---- triggered one-shots
f("X.next_spell", r"(?:your|the) next (?:[\w\- ]{0,30})?spell|next time you cast|the next [\w ]{0,30}spell you cast")
f("X.next_enters", r"the next (?:[\w\- ]{0,30})?(?:creature|permanent|artifact|land|token)[\w ]{0,30}(?:enters|you put onto|you control enters)")
f("X.next_time", r"the next time")
f("X.next_turn", r"(?:your|their|that player's) next turn|next upkeep|next end step|next untap step|at the beginning of the next")
f("X.delayed_this_turn_whenever", r"(?:this turn|until end of turn), (?:whenever|when) ")
# ---- game-scope
f("G.rest_of_game", r"for the rest of the game")
f("G.emblem", r"\bemblem\b")
f("G.speed", r"\bstart your engines\b|\bmax speed\b|\byour speed\b")
f("G.power_up", r"\bpower-up\b")
f("G.initiative_monarch_ring", r"\bthe initiative\b|\bthe monarch\b|\bthe ring tempts you\b|\bcity's blessing\b|\bascend\b|\bday\b and \bnight\b|\bit becomes (?:day|night)\b")
f("G.this_game", r"this game")
f("G.experience_energy_rad", r"experience counters?|\{E\}|rad counters?|poison counters?|ticket counters?")
f("G.dungeon_venture", r"venture into the dungeon|completed a dungeon")
# ---- round/each-turn
f("R.each_players_turn", r"(?:during )?each player's turn|each turn, the first|the first time each turn|once each turn|each turn")
f("R.each_opponents_turn", r"during each opponent's turn|during each of your opponents' turns|each opponent's turn|during an opponent's turn|during opponents' turns")
f("R.first_time_each_turn", r"(?:the )?first time each turn|first [\w ]{0,30} each turn|once each turn")
f("R.round", r"until your next turn|until the beginning of your next turn|each round|since your last turn")
# ---- opponent-scope modifiers
f("O.opponent_this_turn", r"(?:an opponent|each opponent|opponents?|that player|any player|a player)[^.]{0,60}this turn")

TY=r"(?:instant|sorcery|instant or sorcery|instant and sorcery|creature|noncreature|artifact|enchantment|planeswalker|battle|legendary|historic|multicolored|colorless|nonartifact|Aura|Equipment|Vehicle|Dragon|Spirit|Arcane|Lesson|kicked|nonland|land|permanent|monocolored|white|blue|black|red|green|outlaw)"
f("C.type_cast_this_turn", r"cast (?:a|an|another|one or more|no|two or more) "+TY+r"[\w ]{0,20}spells? this turn|"+TY+r" spells? (?:you(?:'ve| have)? )?cast this turn")
f("C.magecraft_prowess", r"\bmagecraft\b|\bprowess\b|whenever you cast or copy an instant or sorcery|whenever you cast an instant or sorcery spell|whenever you cast a noncreature spell")
f("C.nth_type_each_turn", r"(?:first|second|third|fourth) "+TY+r"[\w ]{0,20}spells? (?:you cast |a player casts |an opponent casts |that player casts )?each turn")
f("C.foreach_type_cast", r"for each "+TY+r"[\w ]{0,25}spells? you(?:'ve| have)? cast (?:this turn|this game)|number of "+TY+r"[\w ]{0,25}spells? you(?:'ve| have)? cast this (?:turn|game)")
f("C.from_zone", r"cast (?:it |them |a spell |spells |[\w ]{0,20}spells? )?from (?:your hand|a graveyard|your graveyard|exile|the command zone|anywhere other than (?:your|their) hand|outside your hand|among)[^.]{0,30}this turn|whenever you cast (?:a |an )?[\w ]{0,25}spell from (?:your graveyard|a graveyard|exile|the command zone|anywhere other than your hand)|cast your commander from the command zone|spells? cast from (?:a graveyard|exile|anywhere other)")
f("C.rule_of_law", r"can't cast more than one spell each turn|can't cast more than one [\w ]{0,20}spell each turn|can't cast (?:spells|more than)[^.]{0,30}each turn")
f("K.this_combat", r"this combat|until end of combat|end of combat")
f("K.combat_damage_this_turn", r"(?:dealt|deal) combat damage (?:to [^.]{0,30})?this turn|combat damage [^.]{0,30}this turn")
f("K.blocked_this_turn", r"blocked this turn|(?:blocked|was blocked)[^.]{0,30}this turn|blocked or was blocked by [^.]{0,40}this turn")
f("K.additional_combat", r"additional combat phase|first combat phase|after (?:the|this) (?:first )?combat|each combat\b")
f("K.attack_with_N", r"attack(?:s|ed)? with (?:two|three|four|five|\w+) or more creatures|(?:two|three|four|\w+) or more creatures attack(?:ed)?")
f("K.combat_window", r"(?:cast|activate) [^.]{0,30}only during combat|only during (?:the )?declare (?:attackers|blockers) step|during combat|declare blockers step|beginning of combat on your turn")
f("K.attacked_this_turn_cond", r"(?:if|as long as|unless)[^.]{0,40}(?:attacked|attacked with [^.]{0,30}) this turn|creatures? (?:you control )?attacked this turn|(?:you|a player|an opponent) attacked (?:this turn|with)")

f("P.miracle", r"\bmiracle\b|first card you drew this turn|first card (?:you|a player|that player) draws? (?:this|each) turn")
f("P.paradigm", r"\bparadigm\b")
f("P.first_draw_each_turn", r"(?:first|second|third) card (?:you draw|you've drawn|a player draws|an opponent draws|each opponent draws|they draw)[^.]{0,20}(?:each|this|during)")
f("P.once_each_turn_ability", r"activate (?:this ability|only) [^.]{0,40}once each turn|this ability triggers only once each turn|only once each turn|this ability can't be activated more than once each turn")
f("P.first_time_each_turn", r"first time each turn|the first time [^.]{0,60} each turn")
f("P.once_per_game", r"activate only once\b(?! each)|only once per game|this ability triggers only once\b(?! each)")
f("M.boast", r"\bboast\b")
f("M.exert", r"\bexert")
f("M.endure", r"\bendures? \w+|\bendure\b")
f("M.power_up_perm", r"\bpower-up\b")
f("M.this_attacked_this_turn", r"(?:if|as long as|unless|only if) (?:this creature|it|~|this) (?:attacked|blocked|was dealt damage|dealt damage|entered|became tapped)[^.]{0,20}this turn|activate only if [^.]{0,30}attacked this turn")
f("M.entered_this_turn_self", r"(?:this creature|this permanent|it) entered (?:the battlefield )?this turn")

res=collections.OrderedDict()
for k,p in F.items():
    hits=[c for c in cards if p.search(c['text'])]
    res[k]=hits
summ={}
for k,h in res.items():
    cm=[c for c in h if c['cmdr']]
    summ[k]={'n':len(h),'cmdr':len(cm),'ex':[c['name'] for c in cm[:8]]}
    print(f"{k:32s} {len(h):6d} {len(cm):6d}  {', '.join(c['name'] for c in cm[:5])}")

def norm(c,m):
    t=m.group(0).lower()
    return re.sub(r'\b(one|two|three|four|five|\d+)\b','N',t)
ph={}
for k,p in F.items():
    cnt=collections.Counter(); ex=collections.defaultdict(list)
    for c in res[k]:
        m=p.search(c['text']); key=norm(c,m); cnt[key]+=1
        if c['cmdr'] and len(ex[key])<4: ex[key].append(c['name'])
    ph[k]=[(a,n,ex[a]) for a,n in cnt.most_common(6)]
json.dump(ph,open(sys.argv[3],'w'),indent=1)
json.dump({k:[c['name'] for c in h] for k,h in res.items()},open(sys.argv[2],'w'))
