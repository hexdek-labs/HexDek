package per_card

// etb_ownership_sweep.go — declare self-ETB ownership for OnETB handlers
// that fully implement their card's printed ETB trigger.
//
// The engine pushes a card's AST self-ETB trigger AND calls its per_card
// OnETB handler unless the card declares OwnsETBTrigger (opt-in since
// db83c321, because some OnETB handlers are only bookkeeping). 121 cards
// had both an OnETB handler and an AST self-ETB trigger with no
// declaration, so the ETB effect happened twice wherever the AST node was
// resolvable: Eternal Witness returned two cards (tape g11 #525-#532,
// #805-#814); Solemn Simulacrum, Palinchron, Peregrine Drake, Dockside
// Extortionist, Oblivion Ring, Snapcaster Mage, Fleshbag Marauder and the
// rest of the list below doubled the same way.
//
// Each card below was checked against its oracle text: the handler
// performs the whole printed ETB effect (or the AST node is a stub the
// resolver ignores, where ownership changes nothing). Left OUT on
// purpose, because the AST node is (part of) the real implementation:
// Hidetsugu and Kairi, Toph Greatest Earthbender, Nevinyrral Urborg
// Tyrant, Lumra Bellow of the Woods, Karumonix the Rat King, High
// Perfect Morcant, Roaming Throne, Door of Destinies, Aang and Katara,
// Prime Speaker Zegana, Morlun Devourer of Spiders, Vibrance,
// Phylactery Lich, and Cloud Midgar Mercenary (its OnETB installs the
// ETB-doubler static that doubles the AST trigger; the doubler suite
// pins that).
var etbOwnershipSweep = []string{
	"Palinchron", "Solemn Simulacrum", "Angel of Despair", "Sharuum the Hegemon",
	"Bojuka Bog", "Up the Beanstalk", "Ty Lee, Chi Blocker", "Volatile Stormdrake",
	"Detention Sphere", "Peregrine Drake", "Yathan Roadwatcher", "Tolsimir, Midnight's Light",
	"Bringer of the Last Gift", "Niv-Mizzet Reborn", "The Meathook Massacre", "Goblin Goliath",
	"Troublemaker Ouphe", "Ravenloft Adventurer", "Ureni, the Song Unending", "Grave Venerations",
	"Thassa's Oracle", "Elderscale Wurm", "Asmoranomardicadaistinaculdacar", "Rendmaw, Creaking Nest",
	"Lord of Tresserhorn", "Snapcaster Mage", "Sun-Spider, Nimble Webber", "Plaguecrafter",
	"Eternal Witness", "Gruff Triplets", "The Reaper, King No More",
	"Master of Death", "Phylath, World Sculptor", "Rocco, Cabaretti Caterer", "Torgaar, Famine Incarnate",
	"Mabel, Heir to Cragflame", "Fleshbag Marauder", "Deadbridge Chant", "Faceless Butcher",
	"Cloud, Ex-SOLDIER", "Donatello, Rad Scientist", "Wan Shi Tong, All-Knowing", "Dockside Extortionist",
	"Yasharn, Implacable Earth", "Runo Stromkirk // Krothuss, Lord of the Deep", "Glacial Chasm",
	"Etali, Primal Conqueror // Etali, Primal Sickness", "Liliana's Standard Bearer",
	"Knight of the White Orchid", "Breaching Leviathan", "Gilded Drake", "Cynette, Jelly Drover",
	"Court of Embereth", "Atris, Oracle of Half-Truths", "Toph, Hardheaded Teacher", "Karmic Guide",
	"Valki, God of Lies // Tibalt, Cosmic Impostor", "High Fae Negotiator", "Niambi, Esteemed Speaker",
	"Sheoldred // The True Scriptures", "Banisher Priest", "Jeleva, Nephalia's Scourge",
	"Noxious Gearhulk", "Phyrexian Dreadnought", "Caradora, Heart of Alacria", "Atraxa, Grand Unifier",
	"Zethi, Arcane Blademaster", "Court of Vantress", "Cloud of Faeries", "Derevi, Empyrial Tactician",
	"Tenacious Tomeseeker", "Grave Scrabbler", "Smirking Spelljacker", "Kardur, Doomscourge",
	"Oblivion Ring", "Sunderflock", "Eon Frolicker", "Skyline Despot", "Animate Dead",
	"Bladewing the Risen", "Merciless Executioner", "Great Whale", "Hostage Taker",
	"Abdel Adrian, Gorion's Ward", "Infinite Guideline Station", "Shiko, Paragon of the Way",
	"Queen Marchesa", "Courier Bat", "Slickshot Lockpicker", "Transcendent Dragon",
	"Byrke, Long Ear of the Law", "Orcish Bowmasters", "Mairsil, the Pretender",
	"Golos, Tireless Pilgrim", "Tiamat", "Zidane, Tantalus Thief", "Trumpeting Carnosaur",
	"Joshua, Phoenix's Dominant // Phoenix, Warden of Fire",
	"Unstable Glyphbridge // Sandswirl Wanderglyph", "Eddie Brock // Venom, Lethal Protector",
	"Skitterbeam Battalion",
	// "As this enters" replacements the handler applies; the parsed node
	// would make a second (possibly different) choice or copy.
	"Caged Sun", "Gauntlet of Power", "The Mimeoplasm", "Ixidron",
	// AST ETB node is an unresolved stub; ownership only removes noise.
	"Eluge, the Shoreless Sea", "Indominus Rex, Alpha",
	// #1381 — "Whenever ~ enters or attacks" cards. The handler does the
	// enter half (its OnTrigger on the attack event already keeps the
	// parsed node off the attack half). Checked with a run of each card's
	// prod AST row with and without ownership:
	//   - the parsed node did the enter effect a second time: Sidisi
	//     (milled 6), Kefka (two discards each), Korvold (sacrificed two),
	//     Omo (a third everything counter), Anikthea (exiled an
	//     opponent's permanent), Bruse Tarl (a second creature got double
	//     strike and lifelink);
	//   - the parsed node is a parsed_effect_residual / look-only stub that
	//     put an empty trigger on the stack: Roxanne, Sin, Zoraline, Scriv,
	//     Ureni of the Unwritten, The Rani.
	"Sidisi, Brood Tyrant", "Kefka, Court Mage // Kefka, Ruler of Ruin",
	"Korvold, Fae-Cursed King", "Omo, Queen of Vesuva", "Anikthea, Hand of Erebos",
	"Bruse Tarl, Boorish Herder", "Roxanne, Starfall Savant", "Sin, Spira's Punishment",
	"Zoraline, Cosmos Caller", "Scriv, the Obligator", "Ureni of the Unwritten", "The Rani",
}

func init() {
	registerETBOwnershipSweep(Global())
	AddResetHook(registerETBOwnershipSweep)
}

func registerETBOwnershipSweep(r *Registry) {
	if r == nil {
		return
	}
	for _, name := range etbOwnershipSweep {
		r.OwnsETBTrigger(name)
	}
}
