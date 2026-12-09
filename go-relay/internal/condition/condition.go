// Package condition implements the path/op/value grammar for conditional batch
// operations, tested against the previous operation's result.
package condition

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// Condition gates on a dot-path lookup into a data map:
//
//		{ "path": "data.hp.value", "op": "lte", "value": 0 }
//
//	  - path: dot-separated lookup. A numeric segment indexes into an array.
//	  - op: eq | ne | lt | lte | gt | gte | exists | not-exists | contains
//	  - value: literal to compare against (required except for exists/not-exists)
//
// Semantics:
//   - Nil data makes exists false, not-exists true, and every other operator false.
//   - A missing path makes exists false, not-exists true, and every other
//     operator false. It is never an error.
//   - lt/lte/gt/gte compare two numbers by value and two strings by
//     lexicographic order. A mixed pair or a type with no order gives false.
//   - eq/ne compare numbers numerically (so JSON 5 equals 5.0) and everything
//     else by deep equality.
//   - contains is true when a string result contains the value as a substring,
//     or when an array result contains an element equal to the value.
type Condition struct {
	Path     string
	Op       string
	Value    any
	HasValue bool
}

var Ops = map[string]bool{
	"eq": true, "ne": true,
	"lt": true, "lte": true, "gt": true, "gte": true,
	"exists": true, "not-exists": true,
	"contains": true,
}

// Validate returns a 400-ready error message, or "".
func (c Condition) Validate() string {
	if strings.TrimSpace(c.Path) == "" {
		return "condition requires a non-empty 'path'"
	}
	if !Ops[c.Op] {
		return fmt.Sprintf("condition has unknown op '%s' (supported: eq, ne, lt, lte, gt, gte, exists, not-exists, contains)", c.Op)
	}
	if !c.HasValue && c.Op != "exists" && c.Op != "not-exists" {
		return fmt.Sprintf("condition op '%s' requires a 'value'", c.Op)
	}
	return ""
}

func Lookup(data map[string]any, path string) (any, bool) {
	var current any = data
	for _, seg := range strings.Split(path, ".") {
		switch node := current.(type) {
		case map[string]any:
			v, ok := node[seg]
			if !ok {
				return nil, false
			}
			current = v
		case []any:
			idx, err := strconv.Atoi(seg)
			if err != nil || idx < 0 || idx >= len(node) {
				return nil, false
			}
			current = node[idx]
		default:
			return nil, false
		}
	}
	return current, true
}

func (c Condition) Evaluate(data map[string]any) bool {
	if data == nil {
		return c.Op == "not-exists"
	}
	actual, found := Lookup(data, c.Path)

	switch c.Op {
	case "exists":
		return found
	case "not-exists":
		return !found
	}
	if !found {
		return false
	}

	switch c.Op {
	case "eq":
		return equals(actual, c.Value)
	case "ne":
		return !equals(actual, c.Value)
	case "lt", "lte", "gt", "gte":
		cmp, ok := compare(actual, c.Value)
		if !ok {
			return false
		}
		switch c.Op {
		case "lt":
			return cmp < 0
		case "lte":
			return cmp <= 0
		case "gt":
			return cmp > 0
		default:
			return cmp >= 0
		}
	case "contains":
		switch node := actual.(type) {
		case string:
			s, ok := c.Value.(string)
			return ok && strings.Contains(node, s)
		case []any:
			for _, el := range node {
				if equals(el, c.Value) {
					return true
				}
			}
			return false
		}
		return false
	}
	return false
}

func asFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	}
	return 0, false
}

func equals(a, b any) bool {
	af, aok := asFloat(a)
	bf, bok := asFloat(b)
	if aok && bok {
		return af == bf
	}
	return reflect.DeepEqual(a, b)
}

// compare returns (0, false) for unordered types.
func compare(a, b any) (int, bool) {
	af, aok := asFloat(a)
	bf, bok := asFloat(b)
	if aok && bok {
		switch {
		case af < bf:
			return -1, true
		case af > bf:
			return 1, true
		}
		return 0, true
	}
	as, aok := a.(string)
	bs, bok := b.(string)
	if aok && bok {
		return strings.Compare(as, bs), true
	}
	return 0, false
}
