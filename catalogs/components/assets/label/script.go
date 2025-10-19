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
	if v := meta.SecondaryText; v != "" {
		template.Label.Meta.SecondaryText = &v
	}
	if v := meta.FontSize; v != nil {
		template.Label.Meta.TextSize = *v
	}
	if v := meta.Alignment; v != "" {
		template.Label.Meta.TextAlignment = v
	}
	if v := meta.Color; v != "" {
		template.Label.Meta.TextColor = v
	}
	if v := meta.SecondaryColor; v != "" {
		template.Label.Meta.SecondaryTextColor = &v
	}
	if v := meta.FontWeight; v != "" {
		template.Label.Meta.WeightFont = v
	}
	if v := meta.SecondaryFontWeight; v != "" {
		template.Label.Meta.SecondaryWeightFont = &v
	}
	return template, nil
}
