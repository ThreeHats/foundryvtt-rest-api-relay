package ws

// ModuleTooOldMessage is the error text for an action that the module of the
// world does not have.
const ModuleTooOldMessage = "This route needs Foundry REST API module 4.0.0 or later. Update the module in this world."

// module4Actions holds the actions that module 4.0.0 added. A module before
// 4.0.0 gives no answer to them, thus the caller would wait for the timeout.
// The list names only the new actions: an action that is absent here goes to
// each module, as before.
var module4Actions = map[string]bool{
	"actor-summary":            true,
	"add-item":                 true,
	"add-resource":             true,
	"advance-time":             true,
	"advance-time-to":          true,
	"apply-patch":              true,
	"clear-ownership":          true,
	"clear-targets":            true,
	"create-table":             true,
	"delete-table":             true,
	"environment-export":       true,
	"export-chat":              true,
	"fog-hide":                 true,
	"fog-reveal":               true,
	"filter-documents":         true,
	"get-compendium-document":  true,
	"get-compendium-index":     true,
	"get-ownership":            true,
	"get-table":                true,
	"get-table-results":        true,
	"get-targets":              true,
	"get-time":                 true,
	"journal-page-create":      true,
	"journal-page-delete":      true,
	"journal-page-get":         true,
	"journal-pages-get":        true,
	"journal-pages-reorder":    true,
	"journal-page-update":      true,
	"list-compendiums":         true,
	"modify-hp":                true,
	"pause-game":               true,
	"player-prompt-create":     true,
	"player-prompt-status":     true,
	"rebuild-compendium-index": true,
	"reroll-initiative":        true,
	"reset-fog":                true,
	"reset-table":              true,
	"resume-game":              true,
	"roll-request-create":      true,
	"roll-request-status":      true,
	"roll-table":               true,
	"set-door-state":           true,
	"set-ownership":            true,
	"set-targets":              true,
	"set-time":                 true,
	"set-time-date":            true,
	"show-image":               true,
	"spawn-token":              true,
	"tables":                   true,
	"trigger-ping":             true,
	"update-initiative":        true,
	"update-table":             true,
}

// NeedsNewerModule reports whether the action is one that the module of this
// client does not have. A module from 4.0.0 names its features when it
// connects, and an older module names none.
func (c *Client) NeedsNewerModule(action string) bool {
	return module4Actions[action] && !c.HasFeature(FeatureUploadChunk)
}
