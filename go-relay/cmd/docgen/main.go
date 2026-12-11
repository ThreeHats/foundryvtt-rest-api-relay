// Command docgen parses the Go handler sources into api-docs.json,
// openapi.json, asyncapi.json and the API markdown. Run it from go-relay/.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// apiVersion is the info.version of the generated specs. The release
// workflow sets API_VERSION to the tag.
var apiVersion = versionFromEnv(os.Getenv("API_VERSION"))

// versionFromEnv gives "dev" when API_VERSION is empty. Only a release build
// sets it, thus the spec files in the git tree hold "dev".
func versionFromEnv(v string) string {
	if v = strings.TrimSpace(v); v != "" {
		return v
	}
	return "dev"
}

type paramDef struct {
	Name        string
	Type        string   // "string", "number", "boolean", "array", "object"
	ItemType    string   // element type when Type == "array", e.g. "string"
	From        []string // "query", "body", "params"
	Required    bool
	Description string
}

func buildProp(p paramDef) map[string]any {
	prop := map[string]any{"type": openAPIType(p.Type)}
	if p.Type == "array" && p.ItemType != "" {
		prop["items"] = map[string]any{"type": p.ItemType}
	}
	if p.Description != "" {
		prop["description"] = p.Description
	}
	return prop
}

type routeInfo struct {
	Method        string
	Path          string
	Summary       string // first line of doc comment
	Description   string // subsequent lines of doc comment
	Tag           string
	Returns       string
	MsgType       string // WebSocket message type (from APIRouteConfig.Type)
	Required      []paramDef
	Optional      []paramDef
	IsSSE         bool
	IsManual      bool   // not built with CreateAPIRoute/h()
	RequiredScope string // scope constant value, e.g. "entity:read"
	NoAuth        bool   // override global security with empty requirement (public endpoint)
	Has410        bool   // endpoint can return 410 Gone (e.g. single-use code already consumed)
}

func main() {
	baseDir := "."
	if _, err := os.Stat("internal/handler"); os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr, "Run this command from the go-relay directory")
		os.Exit(1)
	}

	allRoutes, wsChannels := collectRoutes(baseDir)

	outDir := filepath.Join(baseDir, "..", "public")
	os.MkdirAll(outDir, 0o755)

	writeJSON(filepath.Join(outDir, "api-docs.json"), buildAPIDocs(allRoutes))
	writeJSON(filepath.Join(outDir, "openapi.json"), buildOpenAPI(allRoutes))
	writeJSON(filepath.Join(outDir, "asyncapi.json"), buildAsyncAPI(allRoutes, wsChannels))

	mdDir := filepath.Join(baseDir, "..", "docs", "md", "api")
	os.MkdirAll(mdDir, 0o755)
	generateMarkdown(allRoutes, wsChannels, mdDir)

	fmt.Printf("Generated %d routes into %s\n", len(allRoutes), outDir)
}

// collectRoutes parses the handler sources under baseDir into the route list
// and the WebSocket-only channels.
func collectRoutes(baseDir string) ([]routeInfo, []wsChannelDef) {
	handlerDir := filepath.Join(baseDir, "internal", "handler")
	wsDir := filepath.Join(baseDir, "internal", "ws")

	entitySrc := mustRead(filepath.Join(handlerDir, "entity.go"))
	dnd5eSrc := mustRead(filepath.Join(handlerDir, "dnd5e.go"))
	routesSrc := mustRead(filepath.Join(handlerDir, "routes.go"))
	sheetSrc := mustRead(filepath.Join(handlerDir, "sheet.go"))
	fsSrc := mustRead(filepath.Join(handlerDir, "filesystem.go"))
	sessionSrc := mustRead(filepath.Join(handlerDir, "session.go"))
	playlistSrc := mustRead(filepath.Join(handlerDir, "playlist.go"))
	sceneImageSrc := mustRead(filepath.Join(handlerDir, "scene_image.go"))
	batchSrc := mustRead(filepath.Join(handlerDir, "batch.go"))
	webhooksSrc := mustRead(filepath.Join(handlerDir, "webhooks.go"))
	auditLogSrc := mustRead(filepath.Join(handlerDir, "audit_log_api.go"))
	userSrc := mustRead(filepath.Join(handlerDir, "user.go"))
	scopesSrc := mustRead(filepath.Join(baseDir, "internal", "model", "scopes.go"))

	scopeConstMap := parseScopeConstants(scopesSrc)
	handlerScope := parseHandlerScopes(routesSrc, scopeConstMap)

	// entity.go defines the shared helper param functions, so parse it first and
	// pass its helpers to the other files.
	configFuncs := parseConfigFunctions(entitySrc)
	entityHelpers := parseHelperParamFuncs(strings.Split(entitySrc, "\n"))
	for k, v := range parseConfigFunctions(playlistSrc, entityHelpers) {
		configFuncs[k] = v
	}
	for k, v := range parseConfigFunctions(userSrc, entityHelpers) {
		configFuncs[k] = v
	}

	routes := parseRoutes(routesSrc)

	dnd5eRoutes := parseDnd5eRoutes(dnd5eSrc)

	sheetRoutes := parseManualHandlers(sheetSrc)
	fsRoutes := parseManualHandlers(fsSrc)
	sessionRoutes := parseManualHandlers(sessionSrc)
	sseRoutes := parseManualHandlers(routesSrc)    // SSE handlers are in routes.go
	entityManual := parseManualHandlers(entitySrc) // clientsHandler is in entity.go
	sceneImageManual := parseManualHandlers(sceneImageSrc)
	batchManual := parseManualHandlers(batchSrc)
	webhookManual := parseManualHandlers(webhooksSrc)
	auditLogManual := parseManualHandlers(auditLogSrc)

	manualMap := make(map[string]*routeInfo)
	for i := range sheetRoutes {
		manualMap[sheetRoutes[i].funcName] = &sheetRoutes[i].info
	}
	for i := range fsRoutes {
		manualMap[fsRoutes[i].funcName] = &fsRoutes[i].info
	}
	for i := range sessionRoutes {
		manualMap[sessionRoutes[i].funcName] = &sessionRoutes[i].info
	}
	for i := range sseRoutes {
		manualMap[sseRoutes[i].funcName] = &sseRoutes[i].info
	}
	for i := range entityManual {
		manualMap[entityManual[i].funcName] = &entityManual[i].info
	}
	for i := range sceneImageManual {
		manualMap[sceneImageManual[i].funcName] = &sceneImageManual[i].info
	}
	for i := range batchManual {
		manualMap[batchManual[i].funcName] = &batchManual[i].info
	}
	for i := range webhookManual {
		manualMap[webhookManual[i].funcName] = &webhookManual[i].info
	}
	for i := range auditLogManual {
		manualMap[auditLogManual[i].funcName] = &auditLogManual[i].info
	}

	var allRoutes []routeInfo
	for _, rt := range routes {
		if rt.handlerFunc == "contentsDeprecated" {
			allRoutes = append(allRoutes, routeInfo{
				Method:        rt.method,
				Path:          rt.path,
				Summary:       "This route is deprecated",
				Description:   "Use /structure with the path query parameter instead.",
				Tag:           "Structure",
				Returns:       "Error message directing to use /structure endpoint",
				IsManual:      true,
				RequiredScope: handlerScope["contentsDeprecated"],
			})
			continue
		}
		if cfg, ok := configFuncs[rt.handlerFunc]; ok {
			ri := routeInfo{
				Method:        rt.method,
				Path:          rt.path,
				Summary:       cfg.summary,
				Description:   cfg.description,
				Tag:           cfg.tag,
				Returns:       cfg.returns,
				MsgType:       cfg.msgType,
				Required:      cfg.required,
				Optional:      cfg.optional,
				RequiredScope: handlerScope[rt.handlerFunc],
			}
			allRoutes = append(allRoutes, ri)
		} else if manual, ok := manualMap[rt.handlerFunc]; ok {
			manual.Method = rt.method
			manual.Path = rt.path
			manual.IsManual = true
			// Group middleware wins over the @scope annotation.
			if s := handlerScope[rt.handlerFunc]; s != "" {
				manual.RequiredScope = s
			}
			allRoutes = append(allRoutes, *manual)
		}
	}

	for _, ri := range dnd5eRoutes {
		ri.Path = "/dnd5e" + ri.Path
		if ri.RequiredScope == "" {
			// One chi mount serves the read and the write routes, so the scope
			// comes from the path, as it does at request time.
			ri.RequiredScope = model.Dnd5eScopeForPath(ri.Path)
		}
		allRoutes = append(allRoutes, ri)
	}

	allRoutes = append(allRoutes, buildAuthRoutes()...)

	wsChannels := parseWSChannels(
		mustRead(filepath.Join(wsDir, "remote_request.go")),
	)

	return allRoutes, wsChannels
}

type rawRoute struct {
	method      string
	path        string
	handlerFunc string
}

func parseRoutes(src string) []rawRoute {
	var routes []rawRoute

	// Pattern: r.Get("/path", h(mgr, pending, funcName))
	reH := regexp.MustCompile(`r\.(Get|Post|Put|Patch|Delete)\("([^"]+)",\s*h\(mgr,\s*pending,\s*(\w+)\)\)`)
	for _, m := range reH.FindAllStringSubmatch(src, -1) {
		routes = append(routes, rawRoute{method: strings.ToUpper(m[1]), path: m[2], handlerFunc: m[3]})
	}

	// Pattern: r.Post("/path", helpers.CreateAPIRoute(mgr, pending, funcName(...)))
	// Parameterized config functions like macroExecute, executeJsPost.
	reCreateAPIRoute := regexp.MustCompile(`r\.(Get|Post|Put|Patch|Delete)\("([^"]+)",\s*helpers\.CreateAPIRoute\(mgr,\s*pending,\s*(\w+)\(`)
	for _, m := range reCreateAPIRoute.FindAllStringSubmatch(src, -1) {
		routes = append(routes, rawRoute{method: strings.ToUpper(m[1]), path: m[2], handlerFunc: m[3]})
	}

	// Pattern: r.Get("/path", handlerFunc(mgr, pending)) or handlerFunc(mgr, pending, ...)
	// Manual handlers like sheetGetHandler, uploadHandler, sessionHandshakeHandler, etc.
	reManual := regexp.MustCompile(`r\.(Get|Post|Put|Patch|Delete)\("([^"]+)",\s*(\w+)\(`)
	for _, m := range reManual.FindAllStringSubmatch(src, -1) {
		funcName := m[3]
		if funcName == "h" || funcName == "helpers" {
			continue // already handled above
		}
		routes = append(routes, rawRoute{method: strings.ToUpper(m[1]), path: m[2], handlerFunc: funcName})
	}

	// Pattern: r.Get("/path", funcRef), a direct function reference (no parens), e.g. contentsDeprecated
	reDirect := regexp.MustCompile(`r\.(Get|Post|Put|Patch|Delete)\("([^"]+)",\s*(\w+)\)`)
	for _, m := range reDirect.FindAllStringSubmatch(src, -1) {
		funcName := m[3]
		if funcName == "h" {
			continue
		}
		found := false
		for _, existing := range routes {
			if existing.path == m[2] && existing.method == strings.ToUpper(m[1]) {
				found = true
				break
			}
		}
		if !found {
			routes = append(routes, rawRoute{method: strings.ToUpper(m[1]), path: m[2], handlerFunc: funcName})
		}
	}

	return routes
}

// parseScopeConstants maps a scope const name to its value ("entity:read").
func parseScopeConstants(src string) map[string]string {
	result := make(map[string]string)
	re := regexp.MustCompile(`(\w+)\s*=\s*"([^"]+)"`)
	for _, m := range re.FindAllStringSubmatch(src, -1) {
		result[m[1]] = m[2]
	}
	return result
}

// parseHandlerScopes maps a handler name to its required scope, inferred from
// the r.Use(scope(model.ScopeXxx)) group middleware in routes.go.
func parseHandlerScopes(routesSrc string, scopeConstMap map[string]string) map[string]string {
	result := make(map[string]string)

	reScope := regexp.MustCompile(`r\.Use\(scope\(model\.(\w+)\)\)`)
	reHFunc := regexp.MustCompile(`\bh\(mgr,\s*pending,\s*(\w+)\)`)
	reCreateAPI := regexp.MustCompile(`helpers\.CreateAPIRoute\(mgr,\s*pending,\s*(\w+)\(`)
	reManualFunc := regexp.MustCompile(`r\.(Get|Post|Put|Patch|Delete)\("[^"]+",\s*(\w+)\(`)
	reDirect := regexp.MustCompile(`r\.(Get|Post|Put|Patch|Delete)\("[^"]+",\s*(\w+)\)`)

	lines := strings.Split(routesSrc, "\n")
	currentScope := ""
	depth := 0
	scopeDepth := -1

	for _, line := range lines {
		// Clear the scope when we leave the group that set it.
		for _, ch := range line {
			if ch == '{' {
				depth++
			} else if ch == '}' {
				depth--
				if scopeDepth >= 0 && depth < scopeDepth {
					currentScope = ""
					scopeDepth = -1
				}
			}
		}

		if m := reScope.FindStringSubmatch(line); m != nil {
			if val, ok := scopeConstMap[m[1]]; ok {
				currentScope = val
				scopeDepth = depth
			}
		}

		if currentScope == "" {
			continue
		}

		// h(mgr, pending, funcName)
		if m := reHFunc.FindStringSubmatch(line); m != nil {
			result[m[1]] = currentScope
		}
		// helpers.CreateAPIRoute(mgr, pending, funcName(
		if m := reCreateAPI.FindStringSubmatch(line); m != nil {
			result[m[1]] = currentScope
		}
		// r.Method("/path", manualFunc(
		if m := reManualFunc.FindStringSubmatch(line); m != nil {
			fn := m[2]
			if fn != "h" && fn != "helpers" {
				result[fn] = currentScope
			}
		}
		// r.Method("/path", directRef)
		if m := reDirect.FindStringSubmatch(line); m != nil {
			fn := m[2]
			if fn != "h" && fn != "helpers" {
				if _, exists := result[fn]; !exists {
					result[fn] = currentScope
				}
			}
		}
	}

	return result
}

type parsedConfig struct {
	summary     string
	description string
	tag         string
	returns     string
	msgType     string
	required    []paramDef
	optional    []paramDef
}

func parseConfigFunctions(src string, extraHelpers ...map[string]paramDef) map[string]*parsedConfig {
	configs := make(map[string]*parsedConfig)
	lines := strings.Split(src, "\n")

	helperParams := parseHelperParamFuncs(lines)
	for _, eh := range extraHelpers {
		for k, v := range eh {
			if _, exists := helperParams[k]; !exists {
				helperParams[k] = v
			}
		}
	}

	pkgParams := parsePkgLevelParams(lines)

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])

		if !strings.HasPrefix(line, "func ") {
			continue
		}
		if !strings.Contains(line, "helpers.APIRouteConfig") {
			continue
		}

		re := regexp.MustCompile(`func (\w+)\([^)]*\)\s*helpers\.APIRouteConfig`)
		m := re.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		funcName := m[1]

		summary, desc, tag, returns, _ := extractDocComment(lines, i)

		bodyStart := i
		body := extractFuncBody(lines, bodyStart)

		cfg := parseConfigBody(body, src, helperParams, pkgParams)
		cfg.summary = summary
		cfg.description = desc
		cfg.tag = tag
		cfg.returns = returns

		configs[funcName] = cfg
	}

	return configs
}

// extractDocComment reads the block above line i. Go doc comments must be
// contiguous with the declaration.
func extractDocComment(lines []string, i int) (summary, desc, tag, returns, scope string) {
	var commentLines []string
	for j := i - 1; j >= 0; j-- {
		trimmed := strings.TrimSpace(lines[j])
		if strings.HasPrefix(trimmed, "//") {
			commentLines = append([]string{trimmed}, commentLines...)
		} else {
			break
		}
	}

	var descLines []string
	for _, cl := range commentLines {
		text := strings.TrimPrefix(cl, "//")
		text = strings.TrimSpace(text)

		if strings.HasPrefix(text, "@tag ") {
			tag = strings.TrimPrefix(text, "@tag ")
			continue
		}
		if strings.HasPrefix(text, "@returns ") {
			returns = strings.TrimPrefix(text, "@returns ")
			continue
		}
		if strings.HasPrefix(text, "@scope ") {
			scope = strings.TrimPrefix(text, "@scope ")
			continue
		}
		if strings.HasPrefix(text, "@param ") {
			continue // handled separately for manual handlers
		}

		if summary == "" && text != "" {
			summary = text
		} else if text != "" {
			descLines = append(descLines, text)
		}
	}
	desc = strings.Join(descLines, " ")
	return
}

func extractFuncBody(lines []string, startLine int) string {
	var buf strings.Builder
	depth := 0
	started := false
	for i := startLine; i < len(lines); i++ {
		line := lines[i]
		for _, ch := range line {
			if ch == '{' {
				depth++
				started = true
			}
			if ch == '}' {
				depth--
			}
		}
		buf.WriteString(line)
		buf.WriteByte('\n')
		if started && depth == 0 {
			break
		}
	}
	return buf.String()
}

// parseConfigBody reads Type and the param slices. fullSrc resolves variables
// declared outside body.
func parseConfigBody(body, fullSrc string, helperParams map[string]paramDef, pkgParams map[string]paramDef) *parsedConfig {
	cfg := &parsedConfig{}

	reType := regexp.MustCompile(`Type:\s*"([^"]+)"`)
	if m := reType.FindStringSubmatch(body); m != nil {
		cfg.msgType = m[1]
	}

	reEncSimple := regexp.MustCompile(`return encSimple\("([^"]+)"\)`)
	if m := reEncSimple.FindStringSubmatch(body); m != nil {
		cfg.msgType = m[1]
		// encSimple routes have: clientIDParam(), encounterParam, userIDParam()
		cfg.optional = []paramDef{
			helperParams["clientIDParam"],
			pkgParams["encounterParam"],
			helperParams["userIDParam"],
		}
		return cfg
	}

	cfg.required = extractParamSlice(body, fullSrc, "RequiredParams", helperParams, pkgParams)
	cfg.optional = extractParamSlice(body, fullSrc, "OptionalParams", helperParams, pkgParams)

	return cfg
}

// extractParamSlice pulls a []helpers.ParamDef{...} block. fullSrc resolves
// variable references declared outside body.
func extractParamSlice(body, fullSrc, fieldName string, helperParams map[string]paramDef, pkgParams map[string]paramDef) []paramDef {
	idx := strings.Index(body, fieldName+":")
	if idx < 0 {
		return nil
	}

	rest := body[idx:]
	brStart := strings.Index(rest, "[]helpers.ParamDef{")
	if brStart < 0 {
		return nil
	}
	rest = rest[brStart+len("[]helpers.ParamDef{"):]

	// Also handles append([]helpers.ParamDef{...}, rollOptions...).
	fieldStart := body[idx:]
	// Truncate at the next field, so append in another field cannot match.
	for _, nextField := range []string{"RequiredParams:", "OptionalParams:", "ValidateParams:", "BuildPayload:", "BuildPendingRequest:", "Timeout:"} {
		if nextField == fieldName+":" {
			continue
		}
		if nextIdx := strings.Index(fieldStart[len(fieldName)+1:], nextField); nextIdx >= 0 {
			fieldStart = fieldStart[:len(fieldName)+1+nextIdx]
			break
		}
	}
	isAppend := false
	appendVarName := ""
	reAppend := regexp.MustCompile(`append\(\[\]helpers\.ParamDef\{([^}]*)\},\s*(\w+)\.\.\.\)`)
	if m := reAppend.FindStringSubmatch(fieldStart); m != nil {
		isAppend = true
		appendVarName = m[2]
	}

	depth := 1
	var paramText strings.Builder
	for _, ch := range rest {
		if ch == '{' {
			depth++
		}
		if ch == '}' {
			depth--
			if depth == 0 {
				break
			}
		}
		paramText.WriteRune(ch)
	}

	params := parseParamEntries(paramText.String(), helperParams, pkgParams)

	if isAppend && appendVarName != "" {
		appendParams := resolveParamVar(fullSrc, appendVarName, helperParams, pkgParams)
		if appendParams == nil {
			appendParams = resolveParamVar(body, appendVarName, helperParams, pkgParams)
		}
		params = append(params, appendParams...)
	}

	return params
}

func parseParamEntries(text string, helperParams map[string]paramDef, pkgParams map[string]paramDef) []paramDef {
	var params []paramDef

	entries := splitTopLevel(text)

	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}

		reFuncCall := regexp.MustCompile(`^(\w+)\(\)$`)
		if m := reFuncCall.FindStringSubmatch(entry); m != nil {
			if p, ok := helperParams[m[1]]; ok {
				params = append(params, p)
			}
			continue
		}

		if p, ok := pkgParams[entry]; ok {
			params = append(params, p)
			continue
		}

		if !strings.Contains(entry, "{") && !strings.Contains(entry, ":") {
			trimmed := strings.TrimSpace(entry)
			if p, ok := pkgParams[trimmed]; ok {
				params = append(params, p)
			}
			continue
		}

		p := parseInlineParamDef(entry)
		if p.Name != "" {
			params = append(params, p)
		}
	}

	return params
}

func splitTopLevel(text string) []string {
	var parts []string
	depth := 0
	var current strings.Builder
	for _, ch := range text {
		switch ch {
		case '{':
			depth++
			current.WriteRune(ch)
		case '}':
			depth--
			current.WriteRune(ch)
		case ',':
			if depth == 0 {
				parts = append(parts, current.String())
				current.Reset()
			} else {
				current.WriteRune(ch)
			}
		default:
			current.WriteRune(ch)
		}
	}
	if s := current.String(); strings.TrimSpace(s) != "" {
		parts = append(parts, s)
	}
	return parts
}

func parseInlineParamDef(text string) paramDef {
	var p paramDef

	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "{") {
		text = text[1:]
	}
	if strings.HasSuffix(text, "}") {
		text = text[:len(text)-1]
	}

	reName := regexp.MustCompile(`Name:\s*"([^"]+)"`)
	if m := reName.FindStringSubmatch(text); m != nil {
		p.Name = m[1]
	}

	if idx := strings.Index(text, `Description: "`); idx >= 0 {
		rest := text[idx+len(`Description: "`):]
		var desc strings.Builder
		for i := 0; i < len(rest); i++ {
			if rest[i] == '\\' && i+1 < len(rest) && rest[i+1] == '"' {
				desc.WriteByte('"')
				i++ // skip the escaped quote
			} else if rest[i] == '"' {
				break // unescaped closing quote
			} else {
				desc.WriteByte(rest[i])
			}
		}
		p.Description = desc.String()
	}

	if strings.Contains(text, "Required: true") {
		p.Required = true
	}

	reParamType := regexp.MustCompile(`Type:\s*helpers\.(Type\w+)`)
	if m := reParamType.FindStringSubmatch(text); m != nil {
		p.Type = mapParamType(m[1])
	}
	if p.Type == "" {
		p.Type = "string" // default
	}

	p.From = extractFromSources(text)

	return p
}

func mapParamType(t string) string {
	switch t {
	case "TypeString":
		return "string"
	case "TypeNumber":
		return "number"
	case "TypeBoolean":
		return "boolean"
	case "TypeArray":
		return "array"
	case "TypeObject":
		return "object"
	}
	return "string"
}

func extractFromSources(text string) []string {
	var sources []string
	if strings.Contains(text, "FromQuery") {
		sources = append(sources, "query")
	}
	if strings.Contains(text, "FromBody") {
		sources = append(sources, "body")
	}
	if strings.Contains(text, "FromParams") {
		sources = append(sources, "params")
	}
	if strings.Contains(text, "bqParam") || (strings.Contains(text, "From: bq") && !strings.Contains(text, "FromBody") && !strings.Contains(text, "FromQuery")) {
		if len(sources) == 0 {
			sources = []string{"body", "query"}
		}
	}
	if len(sources) == 0 {
		sources = []string{"query"} // default
	}
	return sources
}

func parseHelperParamFuncs(lines []string) map[string]paramDef {
	helpers := make(map[string]paramDef)
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		reFn := regexp.MustCompile(`^func (\w+Param)\(\)\s*helpers\.ParamDef`)
		if m := reFn.FindStringSubmatch(trimmed); m != nil {
			body := extractFuncBody(lines, i)
			p := parseReturnedParamDef(body)
			if p.Name != "" {
				helpers[m[1]] = p
			}
		}
	}
	return helpers
}

// parsePkgLevelParams extracts `var xParam = helpers.ParamDef{...}` declarations.
func parsePkgLevelParams(lines []string) map[string]paramDef {
	params := make(map[string]paramDef)
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		reVar := regexp.MustCompile(`^var\s+(\w+)\s*=\s*helpers\.ParamDef\{`)
		if m := reVar.FindStringSubmatch(trimmed); m != nil {
			body := extractFuncBody(lines, i)
			p := parseInlineParamDef(body[strings.Index(body, "{"):])
			if p.Name != "" {
				params[m[1]] = p
			}
		}

		reLocal := regexp.MustCompile(`^\s*(\w+)\s*:=\s*helpers\.ParamDef\{`)
		if m := reLocal.FindStringSubmatch(line); m != nil {
			rest := line[strings.Index(line, "{"):]
			if strings.Count(rest, "{") > strings.Count(rest, "}") {
				for j := i + 1; j < len(lines); j++ {
					rest += "\n" + lines[j]
					if strings.Count(rest, "{") <= strings.Count(rest, "}") {
						break
					}
				}
			}
			p := parseInlineParamDef(rest)
			if p.Name != "" {
				params[m[1]] = p
			}
		}
	}
	return params
}

// parseReturnedParamDef reads the ParamDef a helper such as clientIDParam returns.
func parseReturnedParamDef(body string) paramDef {
	idx := strings.Index(body, "helpers.ParamDef{")
	if idx < 0 {
		return paramDef{}
	}
	return parseInlineParamDef(body[idx+len("helpers.ParamDef"):])
}

func resolveParamVar(fullBody, varName string, helperParams map[string]paramDef, pkgParams map[string]paramDef) []paramDef {
	re := regexp.MustCompile(varName + `\s*:=\s*\[\]helpers\.ParamDef\{`)
	idx := re.FindStringIndex(fullBody)
	if idx == nil {
		return nil
	}

	rest := fullBody[idx[1]:]
	depth := 1
	var buf strings.Builder
	for _, ch := range rest {
		if ch == '{' {
			depth++
		}
		if ch == '}' {
			depth--
			if depth == 0 {
				break
			}
		}
		buf.WriteRune(ch)
	}

	return parseParamEntries(buf.String(), helperParams, pkgParams)
}

func parseDnd5eRoutes(src string) []routeInfo {
	var routes []routeInfo
	lines := strings.Split(src, "\n")

	// dnd5e.go also uses helpers defined in entity.go.
	helperParams := map[string]paramDef{
		"clientIDParam": {Name: "clientId", Type: "string", From: []string{"query"}, Description: "Client ID for the Foundry world"},
		"userIDParam":   {Name: "userId", Type: "string", From: []string{"query", "body"}, Description: "Foundry user ID or username to scope permissions (omit for GM-level access)"},
		"selectedParam": {Name: "selected", Type: "boolean", From: []string{"query", "body"}, Description: "Whether to get the selected entity"},
	}
	pkgParams := parsePkgLevelParams(lines)

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])

		reRoute := regexp.MustCompile(`r\.(Get|Post|Put|Patch|Delete)\("([^"]+)",\s*helpers\.CreateAPIRoute\(mgr,\s*pending,\s*helpers\.APIRouteConfig\{`)
		m := reRoute.FindStringSubmatch(line)
		if m == nil {
			continue
		}

		method := strings.ToUpper(m[1])
		path := m[2]

		summary, desc, tag, returns, _ := extractDocComment(lines, i)

		bodyStart := i
		body := extractFuncBody(lines, bodyStart)

		if strings.Contains(lines[max(0, i-3)], "for _, route := range") {
			// Handled by parseDnd5eForLoop below.
			continue
		}

		cfg := parseConfigBody(body, src, helperParams, pkgParams)

		ri := routeInfo{
			Method:      method,
			Path:        path,
			Summary:     summary,
			Description: desc,
			Tag:         tag,
			Returns:     returns,
			MsgType:     cfg.msgType,
			Required:    cfg.required,
			Optional:    cfg.optional,
		}
		routes = append(routes, ri)
	}

	routes = append(routes, parseDnd5eForLoop(src, helperParams, pkgParams)...)

	return routes
}

func parseDnd5eForLoop(src string, helperParams map[string]paramDef, pkgParams map[string]paramDef) []routeInfo {
	reLoop := regexp.MustCompile(`for _, route := range \[\]struct \{[\s\S]*?\}\{([\s\S]*?)\} \{`)
	m := reLoop.FindStringSubmatch(src)
	if m == nil {
		return nil
	}

	rePair := regexp.MustCompile(`\{"([^"]+)",\s*"([^"]+)"\}`)
	pairs := rePair.FindAllStringSubmatch(m[1], -1)

	actorUuid := pkgParams["actorUuid"]
	if actorUuid.Name == "" {
		actorUuid = paramDef{Name: "actorUuid", Type: "string", From: []string{"body", "query"}, Required: true, Description: "UUID of the actor"}
	}

	abilityParams := resolveParamVar(src, "abilityParams", helperParams, pkgParams)

	useComments := map[string][2]string{
		"use-ability": {"Use an ability", "Activates a specific ability for an actor, optionally targeting another entity"},
		"use-feature": {"Use a feature", "Activates a specific feature for an actor, optionally targeting another entity"},
		"use-spell":   {"Use a spell", "Casts a specific spell for an actor, optionally targeting another entity"},
		"use-item":    {"Use an item", "Uses a specific item for an actor, optionally targeting another entity"},
	}

	var routes []routeInfo
	for _, pair := range pairs {
		path := pair[1]
		reqType := pair[2]

		summary := "Use " + strings.TrimPrefix(reqType, "use-")
		desc := ""
		if c, ok := useComments[reqType]; ok {
			summary = c[0]
			desc = c[1]
		}

		ri := routeInfo{
			Method:      "POST",
			Path:        path,
			Summary:     summary,
			Description: desc,
			Tag:         "Dnd5e",
			Returns:     "Result of the " + strings.ReplaceAll(reqType, "-", " ") + " operation",
			MsgType:     reqType,
			Required:    []paramDef{actorUuid},
			Optional:    abilityParams,
		}
		routes = append(routes, ri)
	}

	return routes
}

type manualHandler struct {
	funcName string
	info     routeInfo
}

func parseManualHandlers(src string) []manualHandler {
	var handlers []manualHandler
	lines := strings.Split(src, "\n")

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])

		if !strings.HasPrefix(line, "func ") {
			continue
		}
		if strings.Contains(line, "helpers.APIRouteConfig") {
			continue
		}
		reFn := regexp.MustCompile(`^func (\w+Handler|\w+Subscribe)\(`)
		m := reFn.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		funcName := m[1]

		summary, desc, tag, returns, scope := extractDocComment(lines, i)
		if tag == "" {
			continue // no doc comment, skip
		}

		required, optional := extractParamAnnotations(lines, i)

		isSSE := strings.Contains(funcName, "Subscribe")

		handlers = append(handlers, manualHandler{
			funcName: funcName,
			info: routeInfo{
				Summary:       summary,
				Description:   desc,
				Tag:           tag,
				Returns:       returns,
				Required:      required,
				Optional:      optional,
				IsSSE:         isSSE,
				IsManual:      true,
				RequiredScope: scope,
			},
		})
	}

	return handlers
}

// extractParamAnnotations parses `@param {type} name [location] description`.
func extractParamAnnotations(lines []string, funcLine int) (required, optional []paramDef) {
	reParam := regexp.MustCompile(`@param\s+\{(\w+)\}\s+(\S+)\s+\[([^\]]+)\]\s+(.+)`)

	for j := funcLine - 1; j >= 0; j-- {
		trimmed := strings.TrimSpace(lines[j])
		if !strings.HasPrefix(trimmed, "//") {
			if trimmed == "" {
				continue
			}
			break
		}
		text := strings.TrimPrefix(trimmed, "//")
		text = strings.TrimSpace(text)

		if m := reParam.FindStringSubmatch(text); m != nil {
			pType := m[1]
			name := m[2]
			location := m[3]
			description := m[4]

			isRequired := strings.Contains(strings.ToLower(location), "required")
			fromSources := parseLocationToSources(location)

			p := paramDef{
				Name:        name,
				Type:        pType,
				From:        fromSources,
				Required:    isRequired,
				Description: description,
			}

			if isRequired {
				required = append(required, p)
			} else {
				optional = append(optional, p)
			}
		}
	}

	for i, j := 0, len(required)-1; i < j; i, j = i+1, j-1 {
		required[i], required[j] = required[j], required[i]
	}
	for i, j := 0, len(optional)-1; i < j; i, j = i+1, j-1 {
		optional[i], optional[j] = optional[j], optional[i]
	}

	return required, optional
}

func parseLocationToSources(loc string) []string {
	loc = strings.ToLower(loc)
	loc = strings.Replace(loc, "required", "", -1)
	loc = strings.Replace(loc, ",,", ",", -1)
	loc = strings.Trim(loc, ", ")

	var sources []string
	if strings.Contains(loc, "query") {
		sources = append(sources, "query")
	}
	if strings.Contains(loc, "body") {
		sources = append(sources, "body")
	}
	if strings.Contains(loc, "params") {
		sources = append(sources, "params")
	}
	if strings.Contains(loc, "header") {
		sources = append(sources, "header")
	}
	if len(sources) == 0 {
		sources = []string{"query"}
	}
	return sources
}

var canvasDocumentTypes = []string{"tokens", "tiles", "drawings", "lights", "sounds", "notes", "templates", "walls"}

// chiPathToExpress: {param} -> :param, /* -> /:path.
func chiPathToExpress(path string) string {
	re := regexp.MustCompile(`\{(\w+)\}`)
	path = re.ReplaceAllString(path, ":$1")
	path = strings.Replace(path, "/*", "/:path", 1)
	return path
}

func buildAPIDocs(routes []routeInfo) map[string]any {
	var endpoints []map[string]any

	for _, r := range routes {
		if strings.Contains(r.Path, "{documentType}") {
			for _, dt := range canvasDocumentTypes {
				expanded := strings.Replace(r.Path, "{documentType}", dt, 1)
				ep := map[string]any{
					"method":      r.Method,
					"path":        expanded,
					"description": r.Summary,
				}
				if r.RequiredScope != "" {
					ep["x-required-scope"] = r.RequiredScope
				}

				var reqParams []map[string]any
				for _, p := range r.Required {
					if p.Name == "documentType" {
						continue // already baked into the path
					}
					reqParams = append(reqParams, paramToAPIDoc(p))
				}
				var optParams []map[string]any
				for _, p := range r.Optional {
					if p.Name == "documentType" {
						continue
					}
					optParams = append(optParams, paramToAPIDoc(p))
				}
				if reqParams == nil {
					reqParams = []map[string]any{}
				}
				if optParams == nil {
					optParams = []map[string]any{}
				}
				ep["requiredParameters"] = reqParams
				ep["optionalParameters"] = optParams
				endpoints = append(endpoints, ep)
			}
			continue
		}

		ep := map[string]any{
			"method":      r.Method,
			"path":        chiPathToExpress(r.Path),
			"description": r.Summary,
		}
		if r.RequiredScope != "" {
			ep["x-required-scope"] = r.RequiredScope
		}

		var reqParams []map[string]any
		for _, p := range r.Required {
			reqParams = append(reqParams, paramToAPIDoc(p))
		}
		var optParams []map[string]any
		for _, p := range r.Optional {
			optParams = append(optParams, paramToAPIDoc(p))
		}

		if reqParams == nil {
			reqParams = []map[string]any{}
		}
		if optParams == nil {
			optParams = []map[string]any{}
		}

		ep["requiredParameters"] = reqParams
		ep["optionalParameters"] = optParams
		endpoints = append(endpoints, ep)
	}

	return map[string]any{
		"version": apiVersion,
		"baseUrl": "https://your-relay-server.com",
		"authentication": map[string]any{
			"required":    true,
			"headerName":  "x-api-key",
			"description": "API key must be included in the x-api-key header for all endpoints except /api/status and /api/docs",
		},
		"endpoints": endpoints,
	}
}

func paramToAPIDoc(p paramDef) map[string]any {
	location := strings.Join(p.From, "/")
	location = strings.Replace(location, "params", "path", 1)

	return map[string]any{
		"name":        p.Name,
		"type":        p.Type,
		"description": p.Description,
		"location":    location,
	}
}

func buildOpenAPI(routes []routeInfo) map[string]any {
	tags := collectTags(routes)
	paths := buildOpenAPIPaths(routes)

	return map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":       "FoundryVTT REST API",
			"description": "REST API relay server for accessing Foundry VTT data remotely. Provides WebSocket connectivity and HTTP endpoints to interact with Foundry VTT worlds.",
			"version":     apiVersion,
			"license":     map[string]string{"name": "MIT"},
		},
		"servers": []map[string]any{
			{"url": "http://localhost:3010", "description": "Replaced dynamically at /openapi.json"},
		},
		"security": []map[string]any{
			{"apiKey": []string{}},
		},
		"tags":       tags,
		"paths":      paths,
		"components": openAPIComponents(),
	}
}

func collectTags(routes []routeInfo) []map[string]string {
	tagSet := make(map[string]bool)
	for _, r := range routes {
		if r.Tag != "" {
			tagSet[r.Tag] = true
		}
	}
	var tagNames []string
	for t := range tagSet {
		tagNames = append(tagNames, t)
	}
	sort.Strings(tagNames)

	var tags []map[string]string
	for _, t := range tagNames {
		tags = append(tags, map[string]string{"name": t})
	}
	return tags
}

func buildOpenAPIPaths(routes []routeInfo) map[string]any {
	paths := make(map[string]any)

	for _, r := range routes {
		oaPath := r.Path
		oaPath = strings.ReplaceAll(oaPath, "/*", "/{path}")

		method := strings.ToLower(r.Method)

		operationID := fmt.Sprintf("%s_%s", method, strings.ReplaceAll(strings.TrimPrefix(oaPath, "/"), "/", "_"))
		operationID = strings.ReplaceAll(operationID, "{", "")
		operationID = strings.ReplaceAll(operationID, "}", "")
		operationID = strings.ReplaceAll(operationID, "-", "_")

		operation := map[string]any{
			"summary":     r.Summary,
			"operationId": operationID,
			"responses":   buildResponses(r),
		}

		if r.Tag != "" {
			operation["tags"] = []string{r.Tag}
		}

		if r.RequiredScope != "" {
			operation["x-required-scope"] = r.RequiredScope
		}

		var params []map[string]any
		allParamDefs := append(r.Required, r.Optional...)
		for _, p := range allParamDefs {
			for _, from := range p.From {
				if from == "body" {
					continue // body params go in requestBody
				}
				in := from
				if in == "params" {
					in = "path"
				}
				param := map[string]any{
					"name":        p.Name,
					"in":          in,
					"required":    p.Required,
					"description": p.Description,
					"schema":      map[string]string{"type": openAPIType(p.Type)},
				}
				params = append(params, param)
				break // only add once per param
			}
		}

		if len(params) > 0 {
			operation["parameters"] = params
		}

		if method == "post" || method == "put" || method == "patch" || method == "delete" {
			bodyProps := make(map[string]any)
			var requiredProps []string
			for _, p := range allParamDefs {
				hasBody := false
				for _, f := range p.From {
					if f == "body" {
						hasBody = true
						break
					}
				}
				if !hasBody {
					continue
				}
				bodyProps[p.Name] = buildProp(p)
				if p.Required {
					requiredProps = append(requiredProps, p.Name)
				}
			}
			if len(bodyProps) > 0 {
				schema := map[string]any{
					"type":       "object",
					"properties": bodyProps,
				}
				if len(requiredProps) > 0 {
					schema["required"] = requiredProps
				}
				operation["requestBody"] = map[string]any{
					"content": map[string]any{
						"application/json": map[string]any{
							"schema": schema,
						},
					},
				}
			}
		}

		if r.NoAuth {
			operation["security"] = []any{}
		}

		if _, ok := paths[oaPath]; !ok {
			paths[oaPath] = make(map[string]any)
		}
		paths[oaPath].(map[string]any)[method] = operation
	}

	return paths
}

func buildResponses(r routeInfo) map[string]any {
	successDesc := "Successful response"
	if r.Returns != "" {
		successDesc = r.Returns
	}

	responses := map[string]any{
		"200": map[string]any{
			"description": successDesc,
			"content": map[string]any{
				"application/json": map[string]any{
					"schema": map[string]string{"type": "object"},
				},
			},
		},
		"400": map[string]any{
			"description": "Bad request - missing or invalid parameters",
			"content": map[string]any{
				"application/json": map[string]any{
					"schema": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"error": map[string]string{"type": "string"},
						},
					},
					"example": map[string]string{
						"error":    "Client ID is required",
						"howToUse": "Add ?clientId=yourClientId to your request",
					},
				},
			},
		},
		"401": map[string]any{
			"description": "Unauthorized - invalid or missing API key",
			"content": map[string]any{
				"application/json": map[string]any{
					"schema": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"error": map[string]string{"type": "string"},
						},
					},
				},
			},
		},
	}

	if r.Has410 {
		responses["410"] = map[string]any{
			"description": "Gone - exchange code has already been used (single-use only)",
			"content": map[string]any{
				"application/json": map[string]any{
					"schema": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"error": map[string]string{"type": "string"},
						},
					},
				},
			},
		}
	}

	if r.IsSSE {
		responses["200"] = map[string]any{
			"description": successDesc,
			"content": map[string]any{
				"text/event-stream": map[string]any{
					"schema": map[string]string{"type": "string"},
				},
			},
		}
	}

	return responses
}

func openAPIType(t string) string {
	switch t {
	case "number":
		return "number"
	case "boolean":
		return "boolean"
	case "array":
		return "array"
	case "object":
		return "object"
	default:
		return "string"
	}
}

func openAPIComponents() map[string]any {
	return map[string]any{
		"securitySchemes": map[string]any{
			"apiKey": map[string]any{
				"type": "apiKey",
				"in":   "header",
				"name": "x-api-key",
			},
		},
	}
}

// WS-only channel parser. Annotate a RegisterXxx doc block in this format and
// docgen picks the message type up with no change of its own:
//
//	// @ws-type     remote-request
//	// @ws-result   remote-response
//	// @ws-summary  One-line description
//	// @ws-description  Additional detail (may span multiple @ws-description lines)
//	// @ws-note     Optional note shown in the docs table (e.g. auth requirements)
//	// @ws-send fieldName {type} required|optional  Description
//	// @ws-recv fieldName {type} required|optional  Description

type wsFieldDef struct {
	Name        string
	Type        string
	Required    bool
	Description string
}

type wsChannelDef struct {
	MsgType     string
	ResultType  string
	Summary     string
	Description string
	Note        string // shown in the websocket.md table row, e.g. "(module token only)"
	Send        []wsFieldDef
	Recv        []wsFieldDef
}

func parseWSChannels(srcs ...string) []wsChannelDef {
	reField := regexp.MustCompile(`@ws-(send|recv)\s+(\S+)\s+\{(\w+)\}\s+(required|optional)\s+(.+)`)

	var channels []wsChannelDef
	for _, src := range srcs {
		lines := strings.Split(src, "\n")
		for i, line := range lines {
			trimmed := strings.TrimSpace(line)
			if !strings.HasPrefix(trimmed, "func Register") {
				continue
			}

			// Read bottom-up, so ordered fields get reversed after the loop.
			var ch wsChannelDef
			var descLines []string
			var sendFields []wsFieldDef
			var recvFields []wsFieldDef

			for j := i - 1; j >= 0; j-- {
				cl := strings.TrimSpace(lines[j])
				if cl == "" {
					continue
				}
				if !strings.HasPrefix(cl, "//") {
					break
				}
				text := strings.TrimSpace(strings.TrimPrefix(cl, "//"))

				switch {
				case strings.HasPrefix(text, "@ws-type "):
					ch.MsgType = strings.TrimSpace(strings.TrimPrefix(text, "@ws-type "))
				case strings.HasPrefix(text, "@ws-result "):
					ch.ResultType = strings.TrimSpace(strings.TrimPrefix(text, "@ws-result "))
				case strings.HasPrefix(text, "@ws-summary "):
					ch.Summary = strings.TrimSpace(strings.TrimPrefix(text, "@ws-summary "))
				case strings.HasPrefix(text, "@ws-description "):
					descLines = append(descLines, strings.TrimSpace(strings.TrimPrefix(text, "@ws-description ")))
				case strings.HasPrefix(text, "@ws-note "):
					ch.Note = strings.TrimSpace(strings.TrimPrefix(text, "@ws-note "))
				default:
					if m := reField.FindStringSubmatch(text); m != nil {
						fd := wsFieldDef{
							Name:        m[2],
							Type:        m[3],
							Required:    m[4] == "required",
							Description: m[5],
						}
						if m[1] == "send" {
							sendFields = append(sendFields, fd)
						} else {
							recvFields = append(recvFields, fd)
						}
					}
				}
			}

			for l, r := 0, len(descLines)-1; l < r; l, r = l+1, r-1 {
				descLines[l], descLines[r] = descLines[r], descLines[l]
			}
			ch.Description = strings.Join(descLines, " ")
			for l, r := 0, len(sendFields)-1; l < r; l, r = l+1, r-1 {
				sendFields[l], sendFields[r] = sendFields[r], sendFields[l]
			}
			ch.Send = sendFields
			for l, r := 0, len(recvFields)-1; l < r; l, r = l+1, r-1 {
				recvFields[l], recvFields[r] = recvFields[r], recvFields[l]
			}
			ch.Recv = recvFields

			if ch.MsgType != "" {
				channels = append(channels, ch)
			}
		}
	}
	return channels
}

func buildWSOnlyChannel(ch wsChannelDef) map[string]any {
	sendProps := map[string]any{
		"type":      map[string]any{"type": "string", "const": ch.MsgType, "description": "Message type"},
		"requestId": map[string]any{"type": "string", "description": "Unique request ID for correlation"},
	}
	sendRequired := []string{"type", "requestId"}
	for _, f := range ch.Send {
		prop := map[string]any{"type": openAPIType(f.Type)}
		if f.Description != "" {
			prop["description"] = f.Description
		}
		sendProps[f.Name] = prop
		if f.Required {
			sendRequired = append(sendRequired, f.Name)
		}
	}

	resultType := ch.ResultType
	if resultType == "" {
		resultType = ch.MsgType + "-result"
	}
	recvProps := map[string]any{
		"type":      map[string]any{"type": "string", "const": resultType, "description": "Response message type"},
		"requestId": map[string]any{"type": "string", "description": "Echoed request ID"},
		"success":   map[string]any{"type": "boolean"},
		"error":     map[string]any{"type": "string", "description": "Error message if request failed"},
	}
	recvRequired := []string{"type", "requestId", "success"}
	for _, f := range ch.Recv {
		prop := map[string]any{"type": openAPIType(f.Type)}
		if f.Description != "" {
			prop["description"] = f.Description
		}
		recvProps[f.Name] = prop
	}

	desc := ch.Summary
	if ch.Description != "" {
		desc += " " + ch.Description
	}

	return map[string]any{
		"description": desc,
		"publish": map[string]any{
			"operationId": "send_" + strings.ReplaceAll(ch.MsgType, "-", "_"),
			"summary":     "Send " + ch.MsgType,
			"message": map[string]any{
				"name":    ch.MsgType,
				"summary": ch.Summary,
				"payload": map[string]any{
					"type":       "object",
					"properties": sendProps,
					"required":   sendRequired,
				},
			},
		},
		"subscribe": map[string]any{
			"operationId": "receive_" + strings.ReplaceAll(resultType, "-", "_"),
			"summary":     "Receive " + resultType,
			"message": map[string]any{
				"name": resultType,
				"payload": map[string]any{
					"type":       "object",
					"properties": recvProps,
					"required":   recvRequired,
				},
			},
		},
	}
}

func buildAsyncAPI(routes []routeInfo, wsOnly []wsChannelDef) map[string]any {
	channels := make(map[string]any)

	seen := make(map[string]bool)

	for _, r := range routes {
		msgType := r.MsgType
		if msgType == "" || r.IsSSE || r.IsManual {
			continue // SSE and manual handlers don't have WS message types (except those with MsgType set)
		}
		if seen[msgType] {
			continue
		}
		seen[msgType] = true

		channelName := "request/" + msgType

		props := map[string]any{
			"type": map[string]any{
				"type":        "string",
				"const":       msgType,
				"description": "Message type",
			},
			"requestId": map[string]any{
				"type":        "string",
				"description": "Unique request ID for correlation",
			},
		}
		var requiredFields []string
		requiredFields = append(requiredFields, "type", "requestId")

		allParams := append(r.Required, r.Optional...)
		for _, p := range allParams {
			if p.Name == "clientId" {
				continue // clientId is part of the WS connection, not the message
			}
			props[p.Name] = buildProp(p)
			if p.Required {
				requiredFields = append(requiredFields, p.Name)
			}
		}

		resultType := msgType + "-result"

		publish := map[string]any{
			"operationId": "send_" + msgType,
			"summary":     "Send " + msgType + " request",
			"message": map[string]any{
				"name":    msgType,
				"summary": r.Summary,
				"payload": map[string]any{
					"type":       "object",
					"properties": props,
					"required":   requiredFields,
				},
			},
		}
		if r.RequiredScope != "" {
			publish["x-required-scope"] = r.RequiredScope
		}

		channel := map[string]any{
			"description": r.Summary,
			"publish":     publish,
			"subscribe": map[string]any{
				"operationId": "receive_" + msgType + "_result",
				"summary":     "Receive " + msgType + " response",
				"message": map[string]any{
					"name": resultType,
					"payload": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"type": map[string]any{
								"type":        "string",
								"const":       resultType,
								"description": "Response message type",
							},
							"requestId": map[string]any{
								"type":        "string",
								"description": "Echoed request ID",
							},
							"clientId": map[string]any{
								"type":        "string",
								"description": "Foundry client ID",
							},
							"error": map[string]any{
								"type":        "string",
								"description": "Error message if request failed",
							},
						},
						"required": []string{"type", "requestId"},
					},
				},
			},
		}

		channels[channelName] = channel
	}

	channels["events/chat"] = buildChatEventChannel()
	channels["events/roll"] = buildRollEventChannel()
	channels["events/hooks"] = buildHookEventChannel()
	channels["events/combat"] = buildCombatEventChannel()
	channels["events/actor"] = buildActorEventChannel()
	channels["events/scene"] = buildSceneEventChannel()
	channels["control/subscribe"] = buildSubscribeControlChannel()
	channels["control/unsubscribe"] = buildUnsubscribeControlChannel()
	channels["control/ping"] = buildPingChannel()
	channels["session/interactive-start"] = buildInteractiveSessionStartChannel()
	channels["session/interactive-input"] = buildInteractiveInputChannel()
	channels["session/interactive-end"] = buildInteractiveSessionEndChannel()

	for _, ch := range wsOnly {
		channels["ws/"+ch.MsgType] = buildWSOnlyChannel(ch)
	}

	return map[string]any{
		"asyncapi": "2.6.0",
		"info": map[string]any{
			"title":       "FoundryVTT WebSocket API",
			"description": "Client-facing WebSocket API for bidirectional communication with Foundry VTT through the relay server. Connect to /ws/api with a token and clientId to send requests and receive real-time events.",
			"version":     apiVersion,
			"license":     map[string]string{"name": "MIT"},
		},
		"servers": map[string]any{
			"production": map[string]any{
				"url":         "ws://localhost:3010/ws/api",
				"protocol":    "ws",
				"description": "Replaced dynamically at /asyncapi.json",
				"variables": map[string]any{
					"token":    map[string]string{"description": "API key for authentication"},
					"clientId": map[string]string{"description": "ID of the connected Foundry instance to target"},
				},
			},
		},
		"channels": channels,
		"components": map[string]any{
			"schemas": map[string]any{
				"ErrorMessage": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type":      map[string]any{"type": "string", "const": "error"},
						"error":     map[string]any{"type": "string"},
						"requestId": map[string]any{"type": "string"},
					},
					"required": []string{"type", "error"},
				},
				"ConnectedMessage": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type":     map[string]any{"type": "string", "const": "connected"},
						"clientId": map[string]any{"type": "string"},
						"supportedTypes": map[string]any{
							"type":  "array",
							"items": map[string]string{"type": "string"},
						},
						"eventChannels": map[string]any{
							"type":  "array",
							"items": map[string]string{"type": "string"},
						},
					},
				},
			},
		},
	}
}

func buildChatEventChannel() map[string]any {
	return map[string]any{
		"description": "Real-time chat message events from Foundry. Subscribe with { type: \"subscribe\", channel: \"chat-events\" }.",
		"subscribe": map[string]any{
			"operationId": "receive_chat_event",
			"summary":     "Receive chat events",
			"message": map[string]any{
				"name": "chat-event",
				"payload": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type":  map[string]any{"type": "string", "const": "chat-event"},
						"event": map[string]any{"type": "string", "enum": []string{"chat-create", "chat-update", "chat-delete"}, "description": "Event type"},
						"data":  map[string]any{"type": "object", "description": "Chat event as the module sends it. A key bound to a Foundry user gets only the messages that this user can read"},
					},
					"required": []string{"type", "event", "data"},
				},
			},
		},
	}
}

func buildRollEventChannel() map[string]any {
	return map[string]any{
		"description": "Real-time dice roll events from Foundry. Subscribe with { type: \"subscribe\", channel: \"roll-events\" }.",
		"subscribe": map[string]any{
			"operationId": "receive_roll_event",
			"summary":     "Receive roll events",
			"message": map[string]any{
				"name": "roll-event",
				"payload": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type": map[string]any{"type": "string", "const": "roll-event"},
						"data": map[string]any{"type": "object", "description": "Roll event from the module, with the roll in data.data. A key bound to a Foundry user gets only the rolls that this user can see: public rolls, rolls whispered to the user, and the rolls of the user that are not blind"},
					},
					"required": []string{"type", "data"},
				},
			},
		},
	}
}

var allEventChannels = []string{"chat-events", "roll-events", "hooks", "combat-events", "actor-events", "scene-events"}

func buildSubscribeControlChannel() map[string]any {
	return map[string]any{
		"description": "Subscribe to event channels. Filters vary by channel.",
		"publish": map[string]any{
			"operationId": "subscribe",
			"summary":     "Subscribe to an event channel",
			"message": map[string]any{
				"name": "subscribe",
				"payload": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type":      map[string]any{"type": "string", "const": "subscribe"},
						"channel":   map[string]any{"type": "string", "enum": allEventChannels, "description": "Event channel to subscribe to"},
						"requestId": map[string]any{"type": "string"},
						"filters": map[string]any{
							"type":        "object",
							"description": "Optional filters (chat-events: speaker, type, whisperOnly, userId; hooks: hookFilters; actor-events: actorUuid; scene-events: sceneId)",
							"properties": map[string]any{
								"speaker":     map[string]any{"type": "string", "description": "Filter chat events by speaker alias"},
								"type":        map[string]any{"type": "number", "description": "Filter chat events by message type"},
								"whisperOnly": map[string]any{"type": "boolean", "description": "Only receive whispered chat messages"},
								"userId":      map[string]any{"type": "string", "description": "Filter by Foundry user ID or username"},
								"hookFilters": map[string]any{"type": "array", "items": map[string]string{"type": "string"}, "description": "Filter hooks channel to specific hook names (empty = all)"},
								"actorUuid":   map[string]any{"type": "string", "description": "Filter actor-events to a specific actor UUID"},
								"sceneId":     map[string]any{"type": "string", "description": "Filter scene-events to a specific scene ID"},
							},
						},
					},
					"required": []string{"type", "channel"},
				},
			},
		},
	}
}

func buildUnsubscribeControlChannel() map[string]any {
	return map[string]any{
		"description": "Unsubscribe from event channels",
		"publish": map[string]any{
			"operationId": "unsubscribe",
			"summary":     "Unsubscribe from an event channel",
			"message": map[string]any{
				"name": "unsubscribe",
				"payload": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type":      map[string]any{"type": "string", "const": "unsubscribe"},
						"channel":   map[string]any{"type": "string", "enum": allEventChannels, "description": "Omit to unsubscribe from all channels"},
						"requestId": map[string]any{"type": "string"},
					},
					"required": []string{"type"},
				},
			},
		},
	}
}

func buildHookEventChannel() map[string]any {
	return map[string]any{
		"description": "Generic Foundry hook events. Subscribe with { type: \"subscribe\", channel: \"hooks\" }. Use hookFilters to limit to specific hooks.",
		"subscribe": map[string]any{
			"operationId": "receive_hook_event",
			"summary":     "Receive Foundry hook events",
			"message": map[string]any{
				"name": "hook-event",
				"payload": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type": map[string]any{"type": "string", "const": "hook-event"},
						"hook": map[string]any{"type": "string", "description": "Hook name (e.g. updateActor, createItem)"},
						"data": map[string]any{"type": "object", "description": "Hook event data"},
					},
					"required": []string{"type", "hook"},
				},
			},
		},
	}
}

func buildCombatEventChannel() map[string]any {
	return map[string]any{
		"description": "Combat/encounter events from Foundry. Subscribe with { type: \"subscribe\", channel: \"combat-events\" }.",
		"subscribe": map[string]any{
			"operationId": "receive_combat_event",
			"summary":     "Receive combat events",
			"message": map[string]any{
				"name": "combat-event",
				"payload": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type":        map[string]any{"type": "string", "const": "combat-event"},
						"event":       map[string]any{"type": "string", "description": "Combat event type (e.g. combat-start, combat-turn, combat-round, combat-end)"},
						"data":        map[string]any{"type": "object", "description": "Combat event data"},
						"encounterId": map[string]any{"type": "string", "description": "Encounter ID"},
					},
					"required": []string{"type", "event"},
				},
			},
		},
	}
}

func buildActorEventChannel() map[string]any {
	return map[string]any{
		"description": "Actor update events from Foundry. Subscribe with { type: \"subscribe\", channel: \"actor-events\" }. Optionally filter by actorUuid.",
		"subscribe": map[string]any{
			"operationId": "receive_actor_event",
			"summary":     "Receive actor events",
			"message": map[string]any{
				"name": "actor-event",
				"payload": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type":      map[string]any{"type": "string", "const": "actor-event"},
						"event":     map[string]any{"type": "string", "description": "Actor event type (e.g. actor-update, actor-create, actor-delete)"},
						"data":      map[string]any{"type": "object", "description": "Actor event data"},
						"actorUuid": map[string]any{"type": "string", "description": "UUID of the affected actor"},
					},
					"required": []string{"type", "event"},
				},
			},
		},
	}
}

func buildSceneEventChannel() map[string]any {
	return map[string]any{
		"description": "Scene events from Foundry. Subscribe with { type: \"subscribe\", channel: \"scene-events\" }. Optionally filter by sceneId.",
		"subscribe": map[string]any{
			"operationId": "receive_scene_event",
			"summary":     "Receive scene events",
			"message": map[string]any{
				"name": "scene-event",
				"payload": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type":    map[string]any{"type": "string", "const": "scene-event"},
						"event":   map[string]any{"type": "string", "description": "Scene event type (e.g. scene-update, scene-activate)"},
						"data":    map[string]any{"type": "object", "description": "Scene event data"},
						"sceneId": map[string]any{"type": "string", "description": "ID of the affected scene"},
					},
					"required": []string{"type", "event"},
				},
			},
		},
	}
}

func buildPingChannel() map[string]any {
	return map[string]any{
		"description": "Application-level ping/pong for keepalive",
		"publish": map[string]any{
			"operationId": "send_ping",
			"summary":     "Send ping",
			"message": map[string]any{
				"name": "ping",
				"payload": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type":      map[string]any{"type": "string", "const": "ping"},
						"requestId": map[string]any{"type": "string"},
					},
					"required": []string{"type"},
				},
			},
		},
		"subscribe": map[string]any{
			"operationId": "receive_pong",
			"summary":     "Receive pong",
			"message": map[string]any{
				"name": "pong",
				"payload": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type":      map[string]any{"type": "string", "const": "pong"},
						"requestId": map[string]any{"type": "string"},
					},
					"required": []string{"type"},
				},
			},
		},
	}
}

func buildInteractiveSessionStartChannel() map[string]any {
	return map[string]any{
		"description": "Start an interactive session with a Foundry entity (e.g. character sheet). The session allows sending input and receiving real-time updates.",
		"publish": map[string]any{
			"operationId": "send_interactive_session_start",
			"summary":     "Start interactive session",
			"message": map[string]any{
				"name": "interactive-session-start",
				"payload": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type":      map[string]any{"type": "string", "const": "interactive-session-start"},
						"requestId": map[string]any{"type": "string"},
						"uuid":      map[string]any{"type": "string", "description": "UUID of the Foundry document to interact with"},
					},
					"required": []string{"type", "requestId", "uuid"},
				},
			},
		},
		"subscribe": map[string]any{
			"operationId": "receive_interactive_session_start_result",
			"summary":     "Receive interactive session start confirmation",
			"message": map[string]any{
				"name": "interactive-session-start-result",
				"payload": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type":      map[string]any{"type": "string", "const": "interactive-session-start-result"},
						"requestId": map[string]any{"type": "string"},
						"sessionId": map[string]any{"type": "string"},
						"error":     map[string]any{"type": "string"},
					},
					"required": []string{"type", "requestId"},
				},
			},
		},
	}
}

func buildInteractiveInputChannel() map[string]any {
	return map[string]any{
		"description": "Send input to an active interactive session",
		"publish": map[string]any{
			"operationId": "send_interactive_input",
			"summary":     "Send input to interactive session",
			"message": map[string]any{
				"name": "interactive-input",
				"payload": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type":      map[string]any{"type": "string", "const": "interactive-input"},
						"requestId": map[string]any{"type": "string"},
						"sessionId": map[string]any{"type": "string", "description": "Session ID from interactive-session-start response"},
						"action":    map[string]any{"type": "string", "description": "Action to perform"},
						"data":      map[string]any{"type": "object", "description": "Action-specific data"},
					},
					"required": []string{"type", "requestId", "sessionId", "action"},
				},
			},
		},
	}
}

func buildInteractiveSessionEndChannel() map[string]any {
	return map[string]any{
		"description": "End an active interactive session",
		"publish": map[string]any{
			"operationId": "send_interactive_session_end",
			"summary":     "End interactive session",
			"message": map[string]any{
				"name": "interactive-session-end",
				"payload": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type":      map[string]any{"type": "string", "const": "interactive-session-end"},
						"requestId": map[string]any{"type": "string"},
						"sessionId": map[string]any{"type": "string", "description": "Session ID to terminate"},
					},
					"required": []string{"type", "requestId", "sessionId"},
				},
			},
		},
		"subscribe": map[string]any{
			"operationId": "receive_interactive_session_end_result",
			"summary":     "Receive interactive session end confirmation",
			"message": map[string]any{
				"name": "interactive-session-end-result",
				"payload": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"type":      map[string]any{"type": "string", "const": "interactive-session-end-result"},
						"requestId": map[string]any{"type": "string"},
						"error":     map[string]any{"type": "string"},
					},
					"required": []string{"type", "requestId"},
				},
			},
		},
	}
}

func buildAuthRoutes() []routeInfo {
	return []routeInfo{
		{
			Method:      "POST",
			Path:        "/auth/key-request",
			Summary:     "Request a scoped API key",
			Description: "Initiates a key request that a user must approve in the dashboard. Supports two flows:\n\n**Device flow (no `callbackUrl`)** — for CLI tools, scripts, and desktop apps. The response contains an `approvalUrl` to direct the user to. Poll `GET /auth/key-request/{code}/status` until `status` is `approved`, then read `apiKey` from the response.\n\n**Web flow (`callbackUrl` provided)** — for web apps that can receive an HTTP redirect. After the user approves, the dashboard redirects to your `callbackUrl` with a `code` query parameter containing the exchange code. POST that code to `POST /auth/key-request/exchange` to retrieve the API key.",
			Tag:         "Auth",
			Returns:     "`code`, `approvalUrl`, `expiresIn`, `expiresAt`",
			IsManual:    true,
			Required: []paramDef{
				{Name: "appName", Type: "string", From: []string{"body"}, Required: true, Description: "Name of the application requesting access"},
				{Name: "scopes", Type: "array", ItemType: "string", From: []string{"body"}, Required: true, Description: "List of permission scopes the key requires"},
			},
			Optional: []paramDef{
				{Name: "appDescription", Type: "string", From: []string{"body"}, Description: "Short description of what the application does"},
				{Name: "appUrl", Type: "string", From: []string{"body"}, Description: "Homepage or docs URL for the application"},
				{Name: "callbackUrl", Type: "string", From: []string{"body"}, Description: "Enables web flow: URL the dashboard redirects to after approval, with a `code` query parameter containing the exchange code"},
				{Name: "clientIds", Type: "array", ItemType: "string", From: []string{"body"}, Description: "Foundry client IDs to restrict the key to"},
				{Name: "suggestedMonthlyLimit", Type: "number", From: []string{"body"}, Description: "Suggested per-key monthly request cap (user may override)"},
				{Name: "suggestedExpiry", Type: "string", From: []string{"body"}, Description: "Suggested expiry date ISO 8601 (user may override)"},
			},
		},
		{
			Method:      "GET",
			Path:        "/auth/key-request/{code}/status",
			Summary:     "Poll key request status",
			Description: "Returns the current status of a pending key request. When `status` is `approved`, the response includes the newly created `apiKey`. Once the key has been retrieved, the status becomes `exchanged` and the key is no longer returned.",
			Tag:         "Auth",
			Returns:     "`status` (`pending` | `approved` | `denied` | `expired` | `exchanged`), `apiKey`, `scopes`, `clientIds` (when approved)",
			IsManual:    true,
			Required: []paramDef{
				{Name: "code", Type: "string", From: []string{"params"}, Required: true, Description: "The code returned by POST /auth/key-request"},
			},
		},
		{
			Method:      "POST",
			Path:        "/auth/key-request/exchange",
			Summary:     "Exchange approval code for API key (web flow)",
			Description: "Web flow only. After the user approves the request in the dashboard, the relay redirects to the `callbackUrl` with a one-time `code` query parameter. POST that code here to receive the API key. The code is single-use — a second call returns 410.",
			Tag:         "Auth",
			Returns:     "`apiKey`, `scopes`, `clientIds`",
			IsManual:    true,
			NoAuth:      true,
			Has410:      true,
			Required: []paramDef{
				{Name: "code", Type: "string", From: []string{"body"}, Required: true, Description: "The exchange code delivered to your callbackUrl"},
			},
		},
	}
}

// tagToFilename lowercases the whole tag, so FileSystem -> filesystem.md.
func tagToFilename(tag string) string {
	return strings.ToLower(tag)
}

func generateMarkdown(routes []routeInfo, wsOnly []wsChannelDef, outDir string) {
	tagRoutes := make(map[string][]routeInfo)
	var tagOrder []string
	tagSeen := make(map[string]bool)

	for _, r := range routes {
		tag := r.Tag
		if tag == "" {
			continue
		}
		if !tagSeen[tag] {
			tagSeen[tag] = true
			tagOrder = append(tagOrder, tag)
		}
		tagRoutes[tag] = append(tagRoutes[tag], r)
	}

	sort.Strings(tagOrder)

	for _, tag := range tagOrder {
		rts := tagRoutes[tag]
		filename := tagToFilename(tag) + ".md"
		fpath := filepath.Join(outDir, filename)

		var buf strings.Builder

		hasSSE := false
		hasNonSSE := false
		for _, r := range rts {
			if r.IsSSE {
				hasSSE = true
			} else {
				hasNonSSE = true
			}
		}

		buf.WriteString("---\ntag: " + strings.ToLower(tag) + "\n---\n")
		buf.WriteString("import Tabs from '@theme/Tabs';\nimport TabItem from '@theme/TabItem';\n\n\n")
		if hasNonSSE {
			buf.WriteString("import ApiTester from '@site/src/components/ApiTester';\n")
		}
		if hasSSE {
			buf.WriteString("import SseTester from '@site/src/components/SseTester';\n")
		}
		buf.WriteString("\n")
		buf.WriteString("# " + escapeMDX(tag) + "\n")

		for idx, r := range rts {
			buf.WriteString("\n## " + r.Method + " " + chiPathToExpress(r.Path) + "\n\n")

			if r.Summary != "" {
				buf.WriteString(escapeMDX(r.Summary) + "\n")
			}
			if r.Description != "" {
				buf.WriteString("\n" + escapeMDX(r.Description) + "\n")
			}

			if r.RequiredScope != "" {
				buf.WriteString(fmt.Sprintf("\n**Required scope:** `%s`\n", r.RequiredScope))
			}

			allParams := append(r.Required, r.Optional...)
			if len(allParams) > 0 {
				buf.WriteString("\n### Parameters\n\n")
				buf.WriteString("| Name | Type | Required | Source | Description |\n")
				buf.WriteString("|------|------|----------|--------|-------------|\n")
				for _, p := range allParams {
					reqMark := ""
					if p.Required {
						reqMark = "\u2713"
					}
					source := strings.Join(p.From, ", ")
					buf.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s |\n", p.Name, p.Type, reqMark, source, escapeMDXCell(p.Description)))
				}
			}

			if r.Returns != "" {
				buf.WriteString("\n### Returns\n\n")
				retType := "object"
				retDesc := r.Returns
				lowerRet := strings.ToLower(r.Returns)
				if strings.Contains(lowerRet, "binary") || strings.Contains(lowerRet, "image") {
					retType = "binary"
				} else if strings.Contains(lowerRet, "sse") || strings.Contains(lowerRet, "event stream") {
					retType = "SSE stream"
				} else if strings.Contains(lowerRet, "array") {
					retType = "array"
				}
				buf.WriteString(fmt.Sprintf("**%s** - %s\n", retType, escapeMDX(retDesc)))
			}

			buf.WriteString("\n### Try It Out\n\n")
			var paramObjs []string
			for _, p := range allParams {
				source := ""
				if len(p.From) > 0 {
					source = p.From[0]
				}
				paramObjs = append(paramObjs, fmt.Sprintf(
					`{"name":"%s","type":"%s","required":%v,"source":"%s"}`,
					p.Name, p.Type, p.Required, source))
			}
			if r.IsSSE {
				buf.WriteString("<SseTester\n")
				buf.WriteString(fmt.Sprintf("  path=\"%s\"\n", chiPathToExpress(r.Path)))
				buf.WriteString(fmt.Sprintf("  parameters={[%s]}\n", strings.Join(paramObjs, ",")))
				buf.WriteString("/>\n")
			} else {
				buf.WriteString("<ApiTester\n")
				buf.WriteString(fmt.Sprintf("  method=\"%s\"\n", r.Method))
				buf.WriteString(fmt.Sprintf("  path=\"%s\"\n", chiPathToExpress(r.Path)))
				buf.WriteString(fmt.Sprintf("  parameters={[%s]}\n", strings.Join(paramObjs, ",")))
				buf.WriteString("/>\n")
			}

			if idx < len(rts)-1 {
				buf.WriteString("\n---\n")
			}
		}

		buf.WriteString("\n")

		if err := os.WriteFile(fpath, []byte(buf.String()), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to write %s: %v\n", fpath, err)
			continue
		}
		fmt.Printf("  Wrote %s\n", fpath)
	}

	generateWebSocketMarkdown(routes, wsOnly, outDir)
}

func generateWebSocketMarkdown(routes []routeInfo, wsOnly []wsChannelDef, outDir string) {
	var buf strings.Builder

	buf.WriteString(`---
tag: WebSocket
---

import WsTester from '@site/src/components/WsTester';
import WsMessageTester, { WsConnectionBar } from '@site/src/components/WsMessageTester';

# WebSocket API

The WebSocket API provides bidirectional communication with Foundry VTT through the relay server. It supports the same operations as the REST API, plus real-time event subscriptions.

## Connection

Connect to ` + "`/ws/api`" + ` and authenticate with the **first message** after the socket opens.

` + "```" + `
ws://<host>/ws/api?clientId=<clientId>
` + "```" + `

After the WebSocket opens, send your auth payload as the first message:

` + "```json" + `
{
  "type": "auth",
  "token": "YOUR_SCOPED_API_KEY"
}
` + "```" + `

The relay responds with ` + "`{ \"type\": \"auth-success\" }`" + ` on success, or closes the connection with code ` + "`4002`" + ` on failure.

` + "`clientId`" + ` is auto-resolved when omitted: if your scoped key is bound to one client it is used automatically; if multiple clients are connected, you must specify which one.

## Message Format

All messages are JSON objects with a ` + "`type`" + ` field. Request messages must also include a ` + "`requestId`" + ` for correlation.

### Request

` + "```json" + `
{
  "type": "search",
  "requestId": "my-unique-id",
  "query": "dragon"
}
` + "```" + `

### Response

` + "```json" + `
{
  "type": "search-result",
  "requestId": "my-unique-id",
  "clientId": "abc123",
  "results": [...]
}
` + "```" + `

## Event Subscriptions

Subscribe to real-time events from Foundry:

` + "```json" + `
{
  "type": "subscribe",
  "channel": "chat-events",
  "filters": { "speaker": "GM" }
}
` + "```" + `

Available channels: ` + "`chat-events`" + `, ` + "`roll-events`" + `

To unsubscribe:

` + "```json" + `
{
  "type": "unsubscribe",
  "channel": "chat-events"
}
` + "```" + `

## Try It Out

Use the connection bar below to connect once — all message testers on this page share the same connection.

<WsConnectionBar />

---

`)

	// tagOrder defines the display sequence for groups. Tags without a
	// WS message type produce no entries. A tag missing from this list
	// still appears, in the sorted catch-all below.
	tagOrder := []string{
		"Entity", "Structure", "Search", "Filter", "Compendium", "Journal",
		"Table", "Ownership", "Encounter", "Roll", "Chat", "Effects",
		"Scene", "Canvas", "Targets", "Time", "Playlist", "Players",
		"Macro", "Utility", "FileSystem", "User", "Dnd5e", "Session",
	}

	type wsEntry struct {
		MsgType     string
		ResultType  string
		Summary     string
		Description string
		Note        string
		Tag         string
		Params      []paramDef // required + optional (excluding clientId)
	}

	seenMsg := make(map[string]bool)
	tagEntries := make(map[string][]wsEntry)

	for _, r := range routes {
		if r.MsgType == "" || r.IsSSE || seenMsg[r.MsgType] {
			continue
		}
		seenMsg[r.MsgType] = true

		tag := r.Tag
		if tag == "" {
			tag = "Utility"
		}

		var params []paramDef
		for _, p := range r.Required {
			if p.Name != "clientId" {
				params = append(params, p)
			}
		}
		for _, p := range r.Optional {
			if p.Name != "clientId" {
				params = append(params, p)
			}
		}

		tagEntries[tag] = append(tagEntries[tag], wsEntry{
			MsgType:     r.MsgType,
			ResultType:  r.MsgType + "-result",
			Summary:     r.Summary,
			Description: r.Description,
			Tag:         tag,
			Params:      params,
		})
	}

	emittedTags := make(map[string]bool)
	for _, tag := range tagOrder {
		entries := tagEntries[tag]
		if len(entries) == 0 {
			continue
		}
		emittedTags[tag] = true
		buf.WriteString(fmt.Sprintf("## %s\n\n", escapeMDX(tag)))
		for _, e := range entries {
			writeWSEntry(&buf, e.MsgType, e.ResultType, e.Summary, e.Description, e.Note, e.Params)
		}
	}

	// Catch-all, sorted so the output stays deterministic.
	var extraTags []string
	for tag := range tagEntries {
		if !emittedTags[tag] {
			extraTags = append(extraTags, tag)
		}
	}
	sort.Strings(extraTags)
	for _, tag := range extraTags {
		buf.WriteString(fmt.Sprintf("## %s\n\n", escapeMDX(tag)))
		for _, e := range tagEntries[tag] {
			writeWSEntry(&buf, e.MsgType, e.ResultType, e.Summary, e.Description, e.Note, e.Params)
		}
	}

	if len(wsOnly) > 0 {
		buf.WriteString("## Cross-World Operations\n\n")
		for _, ch := range wsOnly {
			var params []paramDef
			for _, f := range ch.Send {
				if f.Name == "requestId" {
					continue
				}
				params = append(params, paramDef{
					Name:        f.Name,
					Type:        f.Type,
					Required:    f.Required,
					Description: f.Description,
				})
			}
			writeWSEntry(&buf, ch.MsgType, ch.ResultType, ch.Summary, ch.Description, ch.Note, params)
		}
	}

	buf.WriteString(`## AsyncAPI Spec

The full AsyncAPI specification is available at ` + "`/asyncapi.json`" + `.
`)

	wsPath := filepath.Join(outDir, "websocket.md")
	if err := os.WriteFile(wsPath, []byte(buf.String()), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write %s: %v\n", wsPath, err)
		return
	}
	fmt.Printf("  Wrote %s\n", wsPath)
}

func writeWSEntry(buf *strings.Builder, msgType, resultType, summary, description, note string, params []paramDef) {
	buf.WriteString(fmt.Sprintf("### `%s`\n\n", msgType))

	if summary != "" {
		buf.WriteString(escapeMDX(summary))
		buf.WriteString("\n\n")
	}
	if note != "" {
		buf.WriteString(fmt.Sprintf(":::note\n%s\n:::\n\n", escapeMDX(note)))
	}
	if description != "" {
		buf.WriteString(escapeMDX(description))
		buf.WriteString("\n\n")
	}

	if len(params) > 0 {
		buf.WriteString("| Parameter | Type | Required | Description |\n")
		buf.WriteString("|-----------|------|----------|-------------|\n")
		for _, p := range params {
			req := "no"
			if p.Required {
				req = "**yes**"
			}
			desc := p.Description
			if desc == "" {
				desc = "\u2014"
			}
			buf.WriteString(fmt.Sprintf("| `%s` | %s | %s | %s |\n", p.Name, openAPIType(p.Type), req, escapeMDXCell(desc)))
		}
		buf.WriteString("\n")
	}

	buf.WriteString(fmt.Sprintf("<WsMessageTester messageType=%q", msgType))
	if resultType != "" && resultType != msgType+"-result" {
		buf.WriteString(fmt.Sprintf(" resultType=%q", resultType))
	}
	if len(params) > 0 {
		buf.WriteString(" parameters={[")
		for i, p := range params {
			if i > 0 {
				buf.WriteString(",")
			}
			desc := p.Description
			buf.WriteString(fmt.Sprintf(
				`{"name":%q,"type":%q,"required":%v,"description":%q}`,
				p.Name, openAPIType(p.Type), p.Required, desc,
			))
		}
		buf.WriteString("]}")
	}
	buf.WriteString(" />\n\n---\n\n")
}

func mustRead(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read %s: %v\n", path, err)
		os.Exit(1)
	}
	return string(data)
}

func writeJSON(path string, data any) {
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to marshal JSON: %v\n", err)
		os.Exit(1)
	}
	b = append(b, '\n')
	if err := os.WriteFile(path, b, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write %s: %v\n", path, err)
		os.Exit(1)
	}
	fmt.Printf("  Wrote %s (%d bytes)\n", path, len(b))
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
