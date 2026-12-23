package check

import (
	"encoding/json"
	"testing"
)

func raw(s string) json.RawMessage { return json.RawMessage(s) }

func TestEqual(t *testing.T) {
	for _, tc := range []struct {
		expect, got string
		ok          bool
	}{
		{`["2", true]`, `["2",true]`, true},
		{`[[]]`, `[null]`, true},
		{`[null]`, `[[]]`, true},
		{`[{"a": []}]`, `[{"a": null}]`, true},
		{`[3]`, `[3.0]`, false},
		{`[3]`, `[4]`, false},
		{`[]`, `[]`, true},
		{`["a","b"]`, `["b","a"]`, false},
	} {
		ok, reason := Equal(raw(tc.expect), raw(tc.got))
		if ok != tc.ok {
			t.Errorf("Equal(%s, %s) = %v (%s), want %v", tc.expect, tc.got, ok, reason, tc.ok)
		}
	}
}
