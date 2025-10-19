package interactivedpicard

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewInteractiveDpicardTemplateFromMap(req.Template)
	template.applyMetaValues(ctx, meta)
	template.ExpandableCard.InteractiveTextField.ValidationErrors = template.ExpandableCard.InteractiveTextField.SingleValidation
	return template, nil
}
