package specs

import "strings"

// SelfCyclingMillCount reports the printed each-opponent mill trigger on cycling this card.
func SelfCyclingMillCount(name string) int {
	if strings.EqualFold(name, "Fractured Sanity") {
		return 4
	}
	return 0
}
