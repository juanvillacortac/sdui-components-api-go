package checkboxwithlink

func (template *CheckboxWithLinkTemplate) applyMetaValues(meta Meta) {
	template.Required = meta.Required
	template.DefaultValue = meta.DefaultValue
	template.IsEnabled = meta.IsEnabled
	template.SelectedValue = meta.SelectedValue
	if meta.ID != "" {
		template.ID = meta.ID
	}

	if meta.TitleWithLink.Meta.LinkColor != nil {
		template.TitleWithLink.Meta.LinkColor = meta.TitleWithLink.Meta.LinkColor
	}

	if meta.TitleWithLink.Meta.Text != "" {
		template.TitleWithLink.Meta.Text = meta.TitleWithLink.Meta.Text
	}

	if meta.TitleWithLink.Meta.LinkText != "" {
		template.TitleWithLink.Meta.LinkText = meta.TitleWithLink.Meta.LinkText
	}

	if meta.TitleWithLink.Meta.TextAlignment != "" {
		template.TitleWithLink.Meta.TextAlignment = meta.TitleWithLink.Meta.TextAlignment
	}

	if meta.TitleWithLink.Meta.TextColor != "" {
		template.TitleWithLink.Meta.TextColor = meta.TitleWithLink.Meta.TextColor
	}

	if meta.TitleWithLink.Meta.TextSize != nil {
		template.TitleWithLink.Meta.TextSize = *meta.TitleWithLink.Meta.TextSize
	}

	if meta.TitleWithLink.Meta.URL != "" {
		template.TitleWithLink.Meta.URL = meta.TitleWithLink.Meta.URL
	}

	if meta.TitleWithLink.Meta.WeightFont != "" {
		template.TitleWithLink.Meta.WeightFont = meta.TitleWithLink.Meta.WeightFont
	}

	if meta.BottomSheet.Title.Meta.Text != "" {
		template.BottomSheet.Title.Meta.Text = meta.BottomSheet.Title.Meta.Text
	}
	if meta.BottomSheet.Title.Meta.TextAlignment != "" {
		template.BottomSheet.Title.Meta.TextAlignment = meta.BottomSheet.Title.Meta.TextAlignment
	}
	if meta.BottomSheet.Title.Meta.TextColor != "" {
		template.BottomSheet.Title.Meta.TextColor = meta.BottomSheet.Title.Meta.TextColor
	}
	if meta.BottomSheet.Title.Meta.WeightFont != "" {
		template.BottomSheet.Title.Meta.WeightFont = meta.BottomSheet.Title.Meta.WeightFont
	}
	if meta.BottomSheet.Title.Meta.TextSize != nil {
		template.BottomSheet.Title.Meta.TextSize = *meta.BottomSheet.Title.Meta.TextSize
	}
	if meta.BottomSheet.Title.Meta.Text != "" {
		template.BottomSheet.Title.Meta.Text = meta.BottomSheet.Title.Meta.Text
	}

	if len(meta.BottomSheet.Content) > 0 {
		template.BottomSheet.Content = meta.BottomSheet.Content
	}

}
