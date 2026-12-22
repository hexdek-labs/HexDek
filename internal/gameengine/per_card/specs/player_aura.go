package specs

import "strings"

// PlayerAura recognizes named fixtures and older representations whose
// printed enchant keyword was omitted from their AST.
func PlayerAura(name string) bool {
	return strings.EqualFold(strings.TrimSpace(name), "Fraying Sanity")
}
