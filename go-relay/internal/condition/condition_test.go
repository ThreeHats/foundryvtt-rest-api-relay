package condition

// Unit tests for the shared condition grammar: path lookup, operator
// semantics, validation, and nil-data behavior. Moved here from the batch
// handler when its pass-through wrapper was removed.

import (
	"strings"
	"testing"
)

func cond(path, op string, value any) Condition {
	return Condition{Path: path, Op: op, Value: value, HasValue: true}
}

func condNoValue(path, op string) Condition {
	return Condition{Path: path, Op: op}
}

func TestLookup(t *testing.T) {
	data := map[string]any{
		"data": map[string]any{
			"hp":    map[string]any{"value": float64(0), "max": float64(20)},
			"name":  "Grog",
			"tags":  []any{"a", "b"},
			"rolls": []any{map[string]any{"total": float64(17)}},
		},
	}

	cases := []struct {
		path  string
		want  any
		found bool
	}{
		{"data.hp.value", float64(0), true},
		{"data.name", "Grog", true},
		{"data.tags.1", "b", true},
		{"data.rolls.0.total", float64(17), true},
		{"data.hp.missing", nil, false},
		{"data.tags.5", nil, false},
		{"data.tags.x", nil, false},
		{"data.name.deeper", nil, false},
		{"nope", nil, false},
	}
	for _, tc := range cases {
		got, found := Lookup(data, tc.path)
		if found != tc.found {
			t.Errorf("Lookup(%q) found = %v, want %v", tc.path, found, tc.found)
			continue
		}
		if found && got != tc.want {
			t.Errorf("Lookup(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestEvaluateOperators(t *testing.T) {
	data := map[string]any{
		"hp":    float64(5),
		"name":  "Grog",
		"dead":  false,
		"tags":  []any{"prone", "stunned"},
		"count": float64(3),
	}

	cases := []struct {
		name string
		c    Condition
		want bool
	}{
		{"eq number true", cond("hp", "eq", float64(5)), true},
		{"eq int vs float", cond("hp", "eq", 5), true},
		{"eq number false", cond("hp", "eq", float64(6)), false},
		{"eq string", cond("name", "eq", "Grog"), true},
		{"eq bool", cond("dead", "eq", false), true},
		{"ne", cond("hp", "ne", float64(6)), true},
		{"ne false", cond("hp", "ne", float64(5)), false},
		{"lt true", cond("hp", "lt", float64(6)), true},
		{"lt false equal", cond("hp", "lt", float64(5)), false},
		{"lte equal", cond("hp", "lte", float64(5)), true},
		{"gt", cond("hp", "gt", float64(4)), true},
		{"gte equal", cond("hp", "gte", float64(5)), true},
		{"lt string lexicographic", cond("name", "lt", "Hrog"), true},
		{"lt mixed types false", cond("name", "lt", float64(3)), false},
		{"lt on bool false", cond("dead", "lt", true), false},
		{"exists", condNoValue("hp", "exists"), true},
		{"exists missing", condNoValue("nope", "exists"), false},
		{"not-exists missing", condNoValue("nope", "not-exists"), true},
		{"not-exists present", condNoValue("hp", "not-exists"), false},
		{"contains substring", cond("name", "contains", "ro"), true},
		{"contains substring false", cond("name", "contains", "xx"), false},
		{"contains array element", cond("tags", "contains", "prone"), true},
		{"contains array element false", cond("tags", "contains", "blinded"), false},
		{"contains on number false", cond("hp", "contains", "5"), false},
		{"missing path eq false", cond("nope", "eq", float64(1)), false},
		{"missing path lt false", cond("nope", "lt", float64(1)), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.c.Evaluate(data); got != tc.want {
				t.Fatalf("Evaluate() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEvaluateNilData(t *testing.T) {
	if cond("data.hp", "eq", float64(1)).Evaluate(nil) {
		t.Fatal("eq against nil data should be false")
	}
	if condNoValue("data.hp", "exists").Evaluate(nil) {
		t.Fatal("exists against nil data should be false")
	}
	if !condNoValue("data.hp", "not-exists").Evaluate(nil) {
		t.Fatal("not-exists against nil data should be true")
	}
}

func TestValidate(t *testing.T) {
	cases := []struct {
		name    string
		c       Condition
		wantErr string
	}{
		{"valid", cond("a.b", "eq", 1), ""},
		{"empty path", cond("", "eq", 1), "non-empty 'path'"},
		{"unknown op", cond("a", "matches", 1), "unknown op"},
		{"missing value", condNoValue("a", "eq"), "requires a 'value'"},
		{"exists needs no value", condNoValue("a", "exists"), ""},
		{"not-exists needs no value", condNoValue("a", "not-exists"), ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.c.Validate()
			if tc.wantErr == "" && got != "" {
				t.Fatalf("Validate() = %q, want valid", got)
			}
			if tc.wantErr != "" && !strings.Contains(got, tc.wantErr) {
				t.Fatalf("Validate() = %q, want containing %q", got, tc.wantErr)
			}
		})
	}
}
