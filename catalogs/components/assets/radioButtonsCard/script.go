package radiobuttonscard

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewRadioButtonsCardTemplateFromMap(req.Template)
	if err := template.applyMetaValues(ctx, meta); err != nil {
		return nil, err
	}

	if meta.Card.LabelList != nil {
		template.CardContent.LabelList = &TemplateLabelList{}
		if meta.Card.LabelList.Symbol != "" {
			template.CardContent.LabelList.Symbol = meta.Card.LabelList.Symbol
		}
		if meta.Card.LabelList.SymbolColor != "" {
			template.CardContent.LabelList.SymbolColor = meta.Card.LabelList.SymbolColor
		}

		if len(meta.Card.LabelList.Labels) > 0 {
			template.CardContent.LabelList.Labels = []any{}
			helpers := dynpages.NewHandlerHelpers(ctx)
			for _, pc := range meta.Card.LabelList.Labels {
				rendered, err := helpers.RenderComponent(pc.Component, pc.Meta)
				if err != nil {
					return template, err
				}
				template.CardContent.LabelList.Labels = append(template.CardContent.LabelList.Labels, rendered)
			}
		}
	}

	return template, nil
}
