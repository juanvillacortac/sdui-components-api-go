package components

import (
	"embed"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages/engine"
)

//go:embed assets
var ComponentsCatalogFS embed.FS
var Repository = engine.NewFSRepository(ComponentsCatalogFS, "", "assets")

var ComponentsHandlersMap = map[string]any{}
