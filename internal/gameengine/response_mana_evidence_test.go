package gameengine

import (
	"encoding/json"
	"testing"
)

func TestResponseManaEvidence_ExportsEmptyAndPopulatedAttempts(t *testing.T) {
	trace := responseManaTrace{
		before: ColoredManaPool{U: 1},
		estimate: ColoredManaEstimate{Fixed: [6]int{0, 1}, Flex: []uint8{colorBitMaskU | colorBitMaskB}},
	}
	encode := func() map[string]string {
		t.Helper()
		details := map[string]interface{}{}
		trace.addDetails(details)
		got := map[string]string{}
		for key, value := range details {
			// These are the shapes the Commander evidence bridge retains.
			switch value.(type) {
			case []int, []string, [][]string, []bool:
			default:
				t.Fatalf("%s has an unsupported evidence type %T", key, value)
			}
			encoded, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			got[key] = string(encoded)
		}
		return got
	}
	empty := encode()
	if empty["attempted_sources"] != "[]" || empty["floating_before"] != "[0,1,0,0,0,0,0]" ||
		empty["colored_estimate_before"] != "[0,1,0,0,0,0,0]" || empty["colored_estimate_flex_masks"] != "[6]" {
		t.Fatalf("unexpected evidence without attempts: %v", empty)
	}
	trace.record("Dimir Signet", 0, false)
	trace.record("Island", 1, true)
	funded := encode()
	if funded["attempted_sources"] != "[\"Dimir Signet\",\"Island\"]" ||
		funded["attempted_source_pips"] != "[0,1]" || funded["attempted_source_applied"] != "[false,true]" {
		t.Fatalf("unexpected evidence after attempts: %v", funded)
	}
}
