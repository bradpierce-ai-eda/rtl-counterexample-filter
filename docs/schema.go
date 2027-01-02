// Package docs exposes the immutable normative wire schema to the offline
// decoder. It is the same file used by the published contract.
package docs

import _ "embed"

//go:embed schema-v1.json
var schemaV1 string

// SchemaV1 returns immutable schema bytes as a string.
func SchemaV1() string { return schemaV1 }
