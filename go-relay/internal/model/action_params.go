package model

import (
	"fmt"
	"regexp"
	"strings"
)

// This file holds the per-action parameter policy and the script check that
// goes with it. They live in model, next to ActionToScopeRequired, because
// HTTP, POST /batch and the client WebSocket API all dispatch these action
// types: a check in one dispatcher only is a bypass, and the ws package
// cannot import the handler helpers.

type actionParamRule func(params map[string]any, scopes []string) string

// actionParamRules holds the per-action checks that carry authority: a parameter
// needing a scope beyond the route's own group, or one carrying a script.
//
// A pure request-shape check stays on the route: it grants nothing and reads
// better per route.
var actionParamRules = map[string]actionParamRule{
	// A Macro carries executable code, so creating one needs macro:write on top of
	// the entity:write /create already requires.
	"create": func(params map[string]any, scopes []string) string {
		if paramString(params["entityType"]) != "Macro" {
			return ""
		}
		if !HasScope(scopes, ScopeMacroWrite) {
			return "macro:write scope is required to create macros"
		}
		data, _ := params["data"].(map[string]any)
		if data == nil {
			return ""
		}
		if cmd, ok := data["command"].(string); ok && !ValidateScript(cmd) {
			return "Script contains forbidden patterns"
		}
		return ""
	},

	"execute-js": func(params map[string]any, _ []string) string {
		if s := paramString(params["script"]); s != "" && !ValidateScript(s) {
			return "Script contains forbidden patterns"
		}
		return ""
	},

	"spawn-token": func(params map[string]any, scopes []string) string {
		if !paramBool(params["addToCombat"]) {
			return ""
		}
		if !HasScope(scopes, ScopeEncounterManage) {
			return "encounter:manage scope is required when addToCombat is true"
		}
		return ""
	},

	// placeTemplate writes a MeasuredTemplate, which is a canvas document. It thus
	// needs canvas:write on top of the dnd5e:write these four routes require.
	"use-ability": useTemplateRule,
	"use-feature": useTemplateRule,
	"use-spell":   useTemplateRule,
	"use-item":    useTemplateRule,

	// The fog endpoints take a users array that costs one scene-size repaint per
	// entry, thus the cap is a resource limit and belongs on every transport.
	"reset-fog":  fogUsersRule,
	"fog-reveal": fogUsersRule,
	"fog-hide":   fogUsersRule,
}

func useTemplateRule(params map[string]any, scopes []string) string {
	if params["placeTemplate"] == nil {
		return ""
	}
	if !HasScope(scopes, ScopeCanvasWrite) {
		return "placeTemplate needs the canvas:write scope in addition to dnd5e:write"
	}
	return ""
}

// MaxFogUsers caps the users array on the fog endpoints. The module repaints a
// scene-size fog image for each entry, so a long list multiplies the cost of
// one request.
const MaxFogUsers = 64

func fogUsersRule(params map[string]any, _ []string) string {
	return validateFogUsers(params)
}

// validateFogUsers checks the optional users array and removes its duplicate
// entries in place. It gives an error message, or "".
func validateFogUsers(params map[string]any) string {
	raw, ok := params["users"]
	if !ok || raw == nil {
		return ""
	}
	list, ok := raw.([]any)
	if !ok {
		return "'users' must be an array of user IDs or names"
	}
	seen := make(map[string]struct{}, len(list))
	unique := make([]any, 0, len(list))
	for _, entry := range list {
		name, ok := entry.(string)
		if !ok {
			return "Each entry in 'users' must be a user ID or name"
		}
		name = strings.TrimSpace(name)
		if name == "" {
			return "Each entry in 'users' must be a user ID or name"
		}
		if _, dup := seen[name]; dup {
			continue
		}
		seen[name] = struct{}{}
		unique = append(unique, name)
	}
	if len(unique) > MaxFogUsers {
		return fmt.Sprintf("'users' must contain %d entries or less", MaxFogUsers)
	}
	params["users"] = unique
	return ""
}

// ValidateActionParams returns an error message, or "". Call it from every
// transport that dispatches action types. Pass nil scopes for a principal that
// holds no scope; scope-reading rules then refuse, the safe direction.
func ValidateActionParams(action string, params map[string]any, scopes []string) string {
	rule, ok := actionParamRules[action]
	if !ok {
		return ""
	}
	if params == nil {
		params = map[string]any{}
	}
	return rule(params, scopes)
}

// actionParamRenames maps, for each action, a public parameter name to the
// name that the module reads.
var actionParamRenames = map[string]map[string]string{
	"start-encounter": {"tokens": "tokenUuids"},
}

// StampScopes sets "_scopes" on an outgoing payload, which drives the module's
// entity-type checks after the UUID lookup. Build scopes from the authenticated
// principal, never from input: the call replaces any value that the caller sent.
// A nil list goes out as [], because the module reads an absent or null
// _scopes as "every scope".
func StampScopes(payload map[string]any, scopes []string) {
	if scopes == nil {
		scopes = []string{}
	}
	payload["_scopes"] = scopes
}

// NormalizeActionParams renames the public parameters of an action in place to
// the names that the module reads. When both names are present, the public
// name wins. Call it from every transport on the outgoing payload, just before
// Send.
func NormalizeActionParams(action string, payload map[string]any) {
	for public, module := range actionParamRenames[action] {
		if v, ok := payload[public]; ok {
			payload[module] = v
			delete(payload, public)
		}
	}
}

// ActionsWithParamRules lets tests prove the registry stays wired to every
// transport.
func ActionsWithParamRules() []string {
	out := make([]string, 0, len(actionParamRules))
	for a := range actionParamRules {
		out = append(out, a)
	}
	return out
}

func paramString(v any) string {
	s, _ := v.(string)
	return s
}

// paramBool also accepts the string forms: query-string parameters arrive as text.
func paramBool(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t == "true" || t == "1"
	case float64:
		return t != 0
	case int:
		return t != 0
	}
	return false
}

// Defence in depth only: the permission checks of the module are the real
// boundary.
var forbiddenScriptPatterns = []*regexp.Regexp{
	regexp.MustCompile(`localStorage`),
	regexp.MustCompile(`sessionStorage`),
	regexp.MustCompile(`document\.cookie`),
	regexp.MustCompile(`eval\(`),
	regexp.MustCompile(`new Worker\(`),
	regexp.MustCompile(`new SharedWorker\(`),
	regexp.MustCompile(`__proto__`),
	regexp.MustCompile(`atob\(`),
	regexp.MustCompile(`btoa\(`),
	regexp.MustCompile(`crypto\.`),
	regexp.MustCompile(`Intl\.`),
	regexp.MustCompile(`postMessage\(`),
	regexp.MustCompile(`XMLHttpRequest`),
	regexp.MustCompile(`importScripts\(`),
	regexp.MustCompile(`apiKey`),
	regexp.MustCompile(`privateKey`),
	regexp.MustCompile(`password`),
	regexp.MustCompile(`Function\(`),
	regexp.MustCompile(`Function\.constructor`),
	regexp.MustCompile(`globalThis`),
	regexp.MustCompile(`game\.settings\.set`),
	regexp.MustCompile(`Reflect\.`),
	regexp.MustCompile(`Proxy`),
	regexp.MustCompile(`import\(`),
}

// ValidateScript gives false when the script holds a forbidden pattern.
func ValidateScript(script string) bool {
	for _, pattern := range forbiddenScriptPatterns {
		if pattern.MatchString(script) {
			return false
		}
	}
	return true
}
