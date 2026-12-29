package astload

import (
	"reflect"
	"regexp"

	"github.com/hexdek/hexdek/internal/gameast"
)

// other_than_this.go — "sacrifice a creature other than this creature"
// (Lord of the Pit, Liege of the Pit, Demonic Taskmaster): the exporter
// leaves the whole phrase in Filter.Base, which no resolver reads, so the
// sacrifice found nothing to sacrifice and reported that it failed even
// with a creature on the battlefield. The base becomes the noun and the
// source is excluded with the "another" marker other_noun.go uses.

var otherThanThisRE = regexp.MustCompile(`^(creature|artifact|enchantment|land|permanent|planeswalker) other than (?:this (?:creature|artifact|enchantment|land|permanent)|~)$`)

func postProcessOtherThanThis(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		fixOtherThanThis(reflect.ValueOf(ab))
	}
}

func fixOtherThanThis(v reflect.Value) {
	switch v.Kind() {
	case reflect.Interface, reflect.Ptr:
		if !v.IsNil() {
			fixOtherThanThis(v.Elem())
		}
	case reflect.Slice:
		for i := 0; i < v.Len(); i++ {
			fixOtherThanThis(v.Index(i))
		}
	case reflect.Struct:
		if v.Type() == filterType {
			if !v.CanAddr() {
				return
			}
			f := v.Addr().Interface().(*gameast.Filter)
			if m := otherThanThisRE.FindStringSubmatch(f.Base); m != nil {
				f.Base = m[1]
				f.Extra = append(f.Extra, "another")
			}
			return
		}
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				fixOtherThanThis(v.Field(i))
			}
		}
	}
}
