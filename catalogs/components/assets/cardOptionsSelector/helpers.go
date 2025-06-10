package cardoptionsselector

import "context"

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
	data.SecondaryTextColor = data.TextColor
	if meta.SecondaryTextColor != "" {
		data.SecondaryTextColor = meta.SecondaryTextColor
	}
	data.SecondaryWeightFont = "bold"
	if meta.SecondaryWeightFont != "" {
		data.SecondaryWeightFont = meta.SecondaryWeightFont
	}
	if len(meta.SecondaryTexts) > 0 {
		data.SecondaryTexts = meta.SecondaryTexts
	}
}

func (template *CardOptionsSelectorTemplate) applyMetaValues(ctx context.Context, meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	templateItems := make([]OptionItem, 0)
	for _, item := range meta.Items {
		newItem := OptionItem{
			Icon: struct {
				Meta struct {
					Icon string "json:\"icon\""
				} "json:\"meta\""
			}{
				Meta: struct {
					Icon string "json:\"icon\""
				}{
					Icon: item.Icon,
				},
			},
			Title: struct {
				Meta TextTemplateValues `json:"meta"`
			}{
				Meta: defaultTitle,
			},
			Subtitle: struct {
				Meta TextTemplateValues `json:"meta"`
			}{
				Meta: defaultSubtitle,
			},
			SubtitleSelected: struct {
				Meta TextTemplateValues `json:"meta"`
			}{
				Meta: defaultSubtitle,
			},
			Description: struct {
				Meta TextTemplateValues `json:"meta"`
			}{
				Meta: defaultDescription,
			},
			ID:         item.ID,
			IsSelected: item.ID == meta.Value && meta.Value != "",
		}
		applyTextValues(item.Title, &newItem.Title.Meta)
		applyTextValues(item.Subtitle, &newItem.Subtitle.Meta)
		applyTextValues(item.SubtitleSelected, &newItem.SubtitleSelected.Meta)
		applyTextValues(item.Description, &newItem.Description.Meta)

		templateItems = append(templateItems, newItem)
	}
	template.OptionItems = templateItems
}
