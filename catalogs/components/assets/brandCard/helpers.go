package brandcard

func (template *BrandCardTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}

	if meta.IsChecked != nil {
		template.IsChecked = *meta.IsChecked
	}

	if meta.Image.Icon != "" {
		template.Image.Meta.Icon = meta.Image.Icon
	}

	if meta.Image.Width != nil {
		template.Image.Meta.Width = *meta.Image.Width
	}

	if meta.Image.Height != nil {
		template.Image.Meta.Height = *meta.Image.Height
	}

	if meta.Image.ScaleType != "" {
		template.Image.Meta.ScaleType = meta.Image.ScaleType
	}

	if meta.Title.Text != "" {
		template.Title.Meta.Text = meta.Title.Text
	}

	if meta.Title.TextSize != nil {
		template.Title.Meta.TextSize = *meta.Title.TextSize
	}

	if meta.Title.WeightFont != "" {
		template.Title.Meta.WeightFont = meta.Title.WeightFont
	}

	if meta.Title.TextAlignment != "" {
		template.Title.Meta.TextAlignment = meta.Title.TextAlignment
	}

	if meta.Title.TextColor != "" {
		template.Title.Meta.TextColor = meta.Title.TextColor
	}
}
