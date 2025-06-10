package radiobuttonslist

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewRadioButtonsListTemplateFromMap(req.Template)

	if meta.ID != "" {
		template.ID = meta.ID
	}

	if len(meta.Items) > 0 {
		helpers := dynpages.NewHandlerHelpers(ctx)
		for _, item := range meta.Items {
			rendered, err := helpers.RenderComponent(item.Component, item.Meta)
			if err != nil {
				return template, err
			}

			template.RadioButtonsList = append(template.RadioButtonsList, rendered.(map[string]any))
		}
	}
	return template, nil
}
