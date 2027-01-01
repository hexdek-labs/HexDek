package gameengine

// becomes_target_self.go — "When this creature becomes the target of a
// spell or ability, sacrifice it." (the Illusions: Phantasmal Bear,
// Phantasmal Dragon; and the ability Phantasmal Image's copy gains).
//
// The printed trigger goes on the stack through the shared "becomes the
// target" dispatch (targeted_ast_triggers.go), which also fires the
// gained ability a Phantasmal Image copy carries as this flag.
// FlagSacrificeWhenTargeted marks a permanent that has gained that
// ability (Phantasmal Image's copy gains it, CR 707.9a).

// FlagSacrificeWhenTargeted: the permanent has "When this creature becomes
// the target of a spell or ability, sacrifice it."
const FlagSacrificeWhenTargeted = "sacrifice_when_targeted"
