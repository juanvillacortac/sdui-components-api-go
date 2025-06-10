package bottomsheet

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

func applyContentItemTextValues(meta TextMeta, data *ContentItemTextValues) {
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
	if meta.URL != "" {
		data.URL = &meta.URL
	}
	data.Underline = meta.Underline
}

func (template *BottomsheetTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	template.BottomSheet.IconAction.Meta.Icon = defaultIcon
	if meta.Icon != "" {
		template.BottomSheet.IconAction.Meta.Icon = meta.Icon
	}
	template.BottomSheet.TitleAction.Meta = defaultLabel
	applyTextValues(meta.Label, &template.BottomSheet.TitleAction.Meta)

	template.BottomSheet.Title.Meta = defaultTitle
	applyTextValues(meta.Title, &template.BottomSheet.Title.Meta)

	items := make([]ContentItem, 0)
	for _, meta := range meta.Content {
		var item ContentItem
		if meta.Title != nil {
			item.Title = &struct {
				Meta ContentItemTextValues "json:\"meta\""
			}{
				Meta: defaultContentTitle,
			}
			applyContentItemTextValues(*meta.Title, &item.Title.Meta)
		}
		if meta.Description != nil {
			item.Description = &struct {
				Meta ContentItemTextValues "json:\"meta\""
			}{
				Meta: defaultContentDescription,
			}
			applyContentItemTextValues(*meta.Description, &item.Description.Meta)
		}
		items = append(items, item)
	}
	template.BottomSheet.Content = items
}
