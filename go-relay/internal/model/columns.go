package model

import "strings"

// Col converts a snake_case column name to the quoted camelCase name Sequelize
// created. An all-lowercase name with no underscore is identical in both
// conventions and comes back unchanged.
//
// The quotation marks are MANDATORY: Postgres folds an unquoted identifier to
// lowercase and then cannot find the column, while SQLite's case-insensitive
// identifiers hide the bug locally.
func Col(dbType, name string) string {
	if !strings.Contains(name, "_") {
		if name == strings.ToLower(name) {
			return name
		}
		return `"` + name + `"`
	}
	parts := strings.Split(name, "_")
	result := parts[0]
	for _, part := range parts[1:] {
		if len(part) > 0 {
			result += strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return `"` + result + `"`
}

// NormalizeColumnName lets a db:"api_key" tag match both the Go "api_key" column
// and the Sequelize "apiKey" one.
func NormalizeColumnName(s string) string {
	return strings.ToLower(strings.ReplaceAll(s, "_", ""))
}
