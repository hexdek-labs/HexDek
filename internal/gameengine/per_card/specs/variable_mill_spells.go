package specs

import "strings"

// VariablePlayerMillFlashback identifies a spell whose player target and
// variable flashback cost need explicit announcement.
func VariablePlayerMillFlashback(name string) string {
	if strings.EqualFold(name, "Increasing Confusion") {
		return "{X}{U}"
	}
	return ""
}
