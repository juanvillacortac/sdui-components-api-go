package textfieldoptioncard

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewTextFieldOptionCardTemplateFromMap(req.Template)
	template.applyMetaValues(meta)

	if meta.InteractiveTextField.Meta != nil {
		helpers := dynpages.NewHandlerHelpers(ctx)
		rendered, err := helpers.RenderComponent("interactiveTextField", meta.InteractiveTextField.Meta)
		if err != nil {
			return template, err
		}

		template.InteractiveTextField = rendered.(map[string]any)
	}

	return template, nil
}
