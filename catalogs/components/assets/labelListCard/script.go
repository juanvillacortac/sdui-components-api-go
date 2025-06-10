package labellistcard

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewLabelListCardTemplateFromMap(req.Template)
	template.applyMetaValues(meta)

	helpers := dynpages.NewHandlerHelpers(ctx)
	// Default render labelList
	rendered, err := helpers.RenderComponent("labelList", meta.ComponentCard.LabelList.Meta)
	if err != nil {
		return template, err
	}

	template.ComponentCard.LabelList = rendered.(map[string]any)
	return template, nil
}
