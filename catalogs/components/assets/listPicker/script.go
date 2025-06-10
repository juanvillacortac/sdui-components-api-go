package listpicker

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewListPickerTemplateFromMap(req.Template)
	if err := template.applyMetaValues(ctx, meta); err != nil {
		return nil, err
	}
	return template, nil
}
