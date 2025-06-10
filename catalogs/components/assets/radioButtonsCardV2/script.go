package radiobuttonscardv2

import (
	"context"
	"encoding/json"
	"log"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	data, _ := json.MarshalIndent(req.Template, "", "  ")
	log.Println(string(data))
	meta := NewMetaFromMap(req.Meta)
	template := NewRadioButtonsCardV2TemplateFromMap(req.Template)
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
