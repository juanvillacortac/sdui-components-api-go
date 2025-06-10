package cardproductsselectorv2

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

func (template *CardProductsSelectorV2Template) applyMetaValues(ctx context.Context, meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}

	template.HasSingleSelection = meta.HasSingleSelection

	var templateItems []OptionItem

	for _, metaItem := range meta.Items {
		var option OptionItem
		option.ID = metaItem.ID

		option.Icon.Meta.Icon = metaItem.Icon

		option.IsSelected = metaItem.IsSelected

		option.HeaderTitle.Meta = defaultHeaderTitle
		option.HeaderTitleSelected.Meta = defaultHeaderTitle
		option.HeaderSubtitle.Meta = defaultHeaderSubtitle

		option.BodyTitle.Meta = defaultBodyTitle
		option.BodySubtitle.Meta = defaultBodySubtitle
		option.BodyDescription.Meta = defaultBodyDescription

		applyTextValues(metaItem.HeaderTitle, &option.HeaderTitle.Meta)
		applyTextValues(metaItem.HeaderTitleSelected, &option.HeaderTitleSelected.Meta)
		applyTextValues(metaItem.HeaderSubtitle, &option.HeaderSubtitle.Meta)

		option.HeaderSubtitleSelected.Meta = option.HeaderSubtitle.Meta
		applyTextValues(metaItem.HeaderSubtitleSelected, &option.HeaderSubtitleSelected.Meta)

		applyTextValues(metaItem.BodyTitle, &option.BodyTitle.Meta)
		applyTextValues(metaItem.BodySubtitle, &option.BodySubtitle.Meta)
		applyTextValues(metaItem.BodyDescription, &option.BodyDescription.Meta)

		option.InformativeHeadband.Label.Meta = defaultHeadbandLabel
		applyTextValues(metaItem.InformativeHeadband.Label, &option.InformativeHeadband.Label.Meta)

		if metaItem.InformativeHeadband.Icon.Meta.ForegroundColor != "" {
			option.InformativeHeadband.Icon.Meta.ForegroundColor = metaItem.InformativeHeadband.Icon.Meta.ForegroundColor
		}
		if metaItem.InformativeHeadband.Icon.Meta.Gravity != "" {
			option.InformativeHeadband.Icon.Meta.Gravity = metaItem.InformativeHeadband.Icon.Meta.Gravity
		}
		if metaItem.InformativeHeadband.Icon.Meta.Icon != "" {
			option.InformativeHeadband.Icon.Meta.Icon = metaItem.InformativeHeadband.Icon.Meta.Icon
		}

		helpers := dynpages.NewHandlerHelpers(ctx)

		rendered, err := helpers.RenderComponent("BottomSheetLabelList", metaItem.InformativeHeadband.Content)
		if err != nil {
			continue
		}
		option.InformativeHeadband.BottomSheetLabelList = rendered.(map[string]any)

		templateItems = append(templateItems, option)
	}
	template.ProductItems = templateItems
}
