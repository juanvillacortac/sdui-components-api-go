package bottomsheetlabellist

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func applyTextValues(meta TextMeta, data *TextTemplateValues) {
	if meta.Value != "" {
		data.Text = meta.Value
	}
	if meta.Alignment != "" {
		data.TextAlignment = meta.Alignment
	}
	if meta.Color != "" {
		data.TextColor = meta.Color
	}
	if meta.Size > 0 {
		data.TextSize = meta.Size
	}
	if meta.WeightFont != "" {
		data.WeightFont = meta.WeightFont
	}
}

func (template *BottomSheetLabelListTemplate) applyMetaValues(ctx context.Context, meta Meta) {

	template.Icon = meta.Icon

	applyTextValues(meta.Title, &template.Title.Meta)

	labelIcons := []any{}
	for _, labels := range meta.LabelIconList {
		helpers := dynpages.NewHandlerHelpers(ctx)
		rendered, err := helpers.RenderComponent(labels.Component, labels.Meta)
		if err != nil {
			return
		}
		labelIcons = append(labelIcons, rendered)
	}
	template.LabelIconList = labelIcons

}
