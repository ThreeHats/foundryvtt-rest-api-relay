package helpers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

type ParamSource string

const (
	FromBody   ParamSource = "body"
	FromQuery  ParamSource = "query"
	FromParams ParamSource = "params"
)

type ParamType string

const (
	TypeString  ParamType = "string"
	TypeNumber  ParamType = "number"
	TypeBoolean ParamType = "boolean"
	TypeArray   ParamType = "array"
	TypeObject  ParamType = "object"
)

type ParamDef struct {
	Name        string
	From        []ParamSource // Sources to check in order
	Type        ParamType     // Expected type for coercion
	Required    bool
	Description string // Human-readable description for API docs
}

type Params map[string]any

func (p Params) GetString(key string) string {
	v, _ := p[key].(string)
	return v
}

func (p Params) GetInt(key string) int {
	switch v := p[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		i, _ := strconv.Atoi(v)
		return i
	}
	return 0
}

func (p Params) GetFloat(key string) float64 {
	switch v := p[key].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case string:
		f, _ := strconv.ParseFloat(v, 64)
		return f
	}
	return 0
}

func (p Params) GetBool(key string) bool {
	v, _ := p[key].(bool)
	return v
}

func (p Params) Has(key string) bool {
	v, ok := p[key]
	return ok && v != nil
}

// ExtractParams needs body as pre-parsed JSON.
func ExtractParams(r *http.Request, body map[string]any, defs []ParamDef) (Params, error) {
	params := make(Params)
	var query url.Values // parsed lazily on first FromQuery access

	for _, def := range defs {
		var value any

		for _, source := range def.From {
			switch source {
			case FromQuery:
				if query == nil {
					query = r.URL.Query()
				}
				if v := query.Get(def.Name); v != "" {
					value = v
				}
			case FromBody:
				if body != nil {
					if v, ok := body[def.Name]; ok {
						value = v
					}
				}
			case FromParams:
				if v := chi.URLParam(r, def.Name); v != "" {
					value = v
				}
			}
			if value != nil {
				break
			}
		}

		if value == nil {
			continue
		}

		if def.Type != "" {
			coerced, err := coerceType(def.Name, value, def.Type)
			if err != nil {
				return nil, err
			}
			value = coerced
		}

		params[def.Name] = value
	}

	return params, nil
}

func ValidateRequired(params Params, defs []ParamDef) error {
	for _, def := range defs {
		if def.Required {
			if !params.Has(def.Name) {
				return fmt.Errorf("'%s' is required", def.Name)
			}
		}
	}
	return nil
}

func coerceType(name string, value any, expected ParamType) (any, error) {
	switch expected {
	case TypeNumber:
		switch v := value.(type) {
		case float64:
			return v, nil
		case int:
			return float64(v), nil
		case string:
			f, err := strconv.ParseFloat(v, 64)
			if err != nil {
				return nil, fmt.Errorf("'%s' must be a valid number", name)
			}
			return f, nil
		case json.Number:
			f, err := v.Float64()
			if err != nil {
				return nil, fmt.Errorf("'%s' must be a valid number", name)
			}
			return f, nil
		default:
			return nil, fmt.Errorf("'%s' must be a valid number", name)
		}

	case TypeBoolean:
		switch v := value.(type) {
		case bool:
			return v, nil
		case string:
			lower := strings.ToLower(v)
			if lower == "true" {
				return true, nil
			}
			if lower == "false" {
				return false, nil
			}
			return nil, fmt.Errorf("'%s' must be a valid boolean", name)
		default:
			return nil, fmt.Errorf("'%s' must be a valid boolean", name)
		}

	case TypeArray:
		switch v := value.(type) {
		case []any:
			return v, nil
		case string:
			var arr []any
			if err := json.Unmarshal([]byte(v), &arr); err != nil {
				return nil, fmt.Errorf("'%s' must be a valid array", name)
			}
			return arr, nil
		default:
			return nil, fmt.Errorf("'%s' must be an array", name)
		}

	case TypeObject:
		switch v := value.(type) {
		case map[string]any:
			return v, nil
		default:
			return nil, fmt.Errorf("'%s' must be an object", name)
		}

	case TypeString:
		switch v := value.(type) {
		case string:
			return v, nil
		default:
			return nil, fmt.Errorf("'%s' must be a string", name)
		}
	}

	return value, nil
}
