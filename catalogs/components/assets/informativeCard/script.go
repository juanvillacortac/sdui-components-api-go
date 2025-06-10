package informativecard

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewInformativeCardTemplateFromMap(req.Template)
	if meta.ID != "" {
		template.ID = meta.ID
	}
	firstItemTemplate := template.Data[0]
	if len(meta.Data) > len(template.Data) {
		for i := len(template.Data); i < len(meta.Data); i++ {
			template.Data = append(template.Data, firstItemTemplate)
		}
	} else {
		template.Data = template.Data[:len(meta.Data)]
	}
	for i, item := range meta.Data {
		if item.Title.Text != "" {
			template.Data[i].Title.Meta.Text = item.Title.Text
		}
		if item.Title.TextColor != "" {
			template.Data[i].Title.Meta.TextColor = item.Title.TextColor
		}
		if item.Title.TextAlignment != "" {
			template.Data[i].Title.Meta.TextAlignment = item.Title.TextAlignment
		}
		if item.Title.WeightFont != "" {
			template.Data[i].Title.Meta.WeightFont = item.Title.WeightFont
		}
		if item.Title.TextSize != nil {
			template.Data[i].Title.Meta.TextSize = *item.Title.TextSize
		}
		if item.Subtitle.Text != "" {
			template.Data[i].Subtitle.Meta.Text = item.Subtitle.Text
		}
		if item.Subtitle.TextColor != "" {
			template.Data[i].Subtitle.Meta.TextColor = item.Subtitle.TextColor
		}
		if item.Subtitle.TextAlignment != "" {
			template.Data[i].Subtitle.Meta.TextAlignment = item.Subtitle.TextAlignment
		}
		if item.Subtitle.TextColor != "" {
			template.Data[i].Subtitle.Meta.WeightFont = item.Subtitle.WeightFont
		}
		if item.Subtitle.TextSize != nil {
			template.Data[i].Subtitle.Meta.TextSize = *item.Subtitle.TextSize
		}
	}
	return template, nil
}
