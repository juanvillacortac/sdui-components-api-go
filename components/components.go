package components

import (
	"embed"
)

//go:embed catalog
var ComponentsCatalogFS embed.FS

var ComponentsHandlersMap = map[string]any{}
