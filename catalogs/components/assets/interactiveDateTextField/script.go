package interactivedatetextfield

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewInteractiveDateTextFieldTemplateFromMap(req.Template)
	template.applyMetaValues(ctx, meta)

	if meta.BottomSheetLiteral != nil {
		helpers := dynpages.NewHandlerHelpers(ctx)

		component, err := helpers.RenderComponent("bottomsheet", meta.BottomSheetLiteral)
		if err != nil {
			return nil, err
		}
		if component != nil {
			m, _ := dynpages.ToMap(component)
			templateMap := template.ToMap()
			if bottomSheet, ok := m["bottomSheet"].(map[string]any); ok && bottomSheet != nil {
				templateMap["bottomSheet"] = bottomSheet
			}
			return templateMap, nil
		}
	}

	return template, nil
}
