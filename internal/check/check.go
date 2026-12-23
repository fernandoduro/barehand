package check

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
)

func Equal(expect, got json.RawMessage) (bool, string) {
	e, err := decode(expect)
	if err != nil {
		return false, fmt.Sprintf("bad expect: %v", err)
	}
	g, err := decode(got)
	if err != nil {
		return false, fmt.Sprintf("bad result: %v", err)
	}
	if reflect.DeepEqual(normalize(e), normalize(g)) {
		return true, ""
	}
	return false, "got a different value"
}

func decode(b json.RawMessage) (any, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v any
	err := d.Decode(&v)
	return v, err
}

func normalize(v any) any {
	switch x := v.(type) {
	case nil:
		return []any{}
	case []any:
		out := make([]any, len(x))
		for i := range x {
			out[i] = normalize(x[i])
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			out[k] = normalize(val)
		}
		return out
	}
	return v
}
