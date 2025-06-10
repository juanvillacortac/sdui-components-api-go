package verticalspacer

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewVerticalSpacerTemplateFromMap(req.Template)
	if v := meta.Height; v != nil {
		template.Meta.Height = *v
	}
	return template, nil
}
