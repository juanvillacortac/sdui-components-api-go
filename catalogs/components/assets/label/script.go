package label

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewLabelTemplateFromMap(req.Template)
	if v := meta.Text; v != "" {
		template.Label.Meta.Text = v
	}
	if v := meta.Alignment; v != "" {
		template.Label.Meta.TextAlignment = v
	}
	if v := meta.Color; v != "" {
		template.Label.Meta.TextColor = v
	}
	if v := meta.FontWeight; v != "" {
		template.Label.Meta.WeightFont = v
	}
	return template, nil
}
