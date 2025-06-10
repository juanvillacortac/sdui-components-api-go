package labellist

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewLabelListTemplateFromMap(req.Template)

	if meta.ID != "" {
		template.ID = meta.ID
	}

	if meta.LabelList.SymbolColor != "" {
		template.LabelList.SymbolColor = meta.LabelList.SymbolColor
	}

	if meta.LabelList.Symbol != "" {
		template.LabelList.Symbol = meta.LabelList.Symbol
	}

	helpers := dynpages.NewHandlerHelpers(ctx)
	for _, pc := range meta.LabelList.Labels {
		rendered, err := helpers.RenderComponent(pc.Component, pc.Meta)
		if err != nil {
			return template, err
		}
		template.LabelList.Labels = append(template.LabelList.Labels, rendered)
	}
	return template, nil
}
