package cardproductsselector

import (
	"log"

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

func (template *CardProductsSelectorTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	templateItems := make([]OptionItem, 0)

exit:
	for _, metaItem := range meta.Items {
		var option OptionItem
		option.ID = metaItem.ID

		for _, disabled := range meta.DisabledItems {
			if disabled != "" && disabled == metaItem.ID {
				continue exit
			}
		}

		option.Icon.Meta.Icon = metaItem.Icon

		switch v := meta.Selected.(type) {
		case string:
			if v != "" && v == option.ID {
				option.IsSelected = true
			}
		case []any:
			for _, v := range v {
				switch v := v.(type) {
				case string:
					if v != "" && v == option.ID {
						option.IsSelected = true
					}
				case map[string]any:
					var selected SelectedValue
					if err := dynpages.UnmarshalMap(v, &selected); err != nil {
						log.Printf("ERROR: cardProductsSelector %+v \n", err)
					}
					if selected.ID != "" && selected.ID == option.ID {
						option.IsSelected = selected.Value.Selected
					}
				}
			}
		}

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

		option.InformativeHeadband.Icon.Meta.Icon = defaultHeadbandIcon
		if icon := metaItem.InformativeHeadband.Icon; icon != "" {
			option.InformativeHeadband.Icon.Meta.Icon = icon
		}

		option.InformativeHeadband.Content.Title.Meta = defaultBodyTitle
		option.InformativeHeadband.Content.Subtitle.Meta = defaultBodySubtitle
		applyTextValues(metaItem.InformativeHeadband.Title, &option.InformativeHeadband.Content.Title.Meta)
		applyTextValues(metaItem.InformativeHeadband.Subtitle, &option.InformativeHeadband.Content.Subtitle.Meta)

		option.InformativeHeadband.Content.LabelList.Symbol = "•"
		option.InformativeHeadband.Content.LabelList.SymbolColor = defaultHeadbandLabelListDescription.TextColor
		if metaItem.InformativeHeadband.LabelList.SymbolColor != "" {
			option.InformativeHeadband.Content.LabelList.SymbolColor = metaItem.InformativeHeadband.LabelList.SymbolColor
		}
		if metaItem.InformativeHeadband.LabelList.Symbol != "" {
			option.InformativeHeadband.Content.LabelList.Symbol = metaItem.InformativeHeadband.LabelList.Symbol
		}

		labels := make([]LabelItem, 0)
		for _, l := range metaItem.InformativeHeadband.LabelList.Labels {
			var label LabelItem
			label.ID = "label"
			label.Type = "label"
			label.Label.Meta = defaultHeadbandLabelListDescription
			applyTextValues(l, &label.Label.Meta)
			labels = append(labels, label)
		}
		option.InformativeHeadband.Content.LabelList.Labels = labels

		templateItems = append(templateItems, option)
	}

	template.ProductItems = templateItems
}
