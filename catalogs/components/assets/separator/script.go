package separator

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewSeparatorTemplateFromMap(req.Template)
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.Separator.ForegroundColor != "" {
		template.Separator.ForegroundColor = meta.Separator.ForegroundColor
	}
	if meta.Separator.Height != 0 {
		template.Separator.Height = meta.Separator.Height
	}
	return template, nil
}
