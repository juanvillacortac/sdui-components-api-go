package credolabdata

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewCredolabDataTemplateFromMap(req.Template)
	if meta.Id != "" {
		template.Id = meta.Id
	}
	return template, nil
}
