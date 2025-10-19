package imagecontainer

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewImageContainerTemplateFromMap(req.Template)
	template.applyMetaValues(req.GeneralParams, meta)
	return template, nil
}
