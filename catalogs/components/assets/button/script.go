package button

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewButtonTemplateFromMap(req.Template)
	if meta.Text != "" {
		template.Text = meta.Text
	}
	return template, nil
}
