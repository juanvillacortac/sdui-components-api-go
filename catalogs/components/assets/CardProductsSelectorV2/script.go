package cardproductsselectorv2

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta, err := NewMetaFromMap(req.Meta)
	if err != nil {
		return nil, err
	}
	template := NewCardProductsSelectorV2TemplateFromMap(req.Template)
	template.applyMetaValues(ctx, meta)
	return template, nil
}
