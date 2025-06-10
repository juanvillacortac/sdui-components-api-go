package checkboxwithfile

func (template *CheckboxWithFileTemplate) applyMetaValues(meta Meta) {
	template.Required = meta.Required
	template.DefaultValue = meta.DefaultValue
	template.IsEnabled = meta.IsEnabled
	template.SelectedValue = meta.SelectedValue
	if meta.ID != "" {
		template.ID = meta.ID
	}

	if meta.TitleWithFile.Meta.LinkColor != nil {
		template.TitleWithFile.Meta.LinkColor = *meta.TitleWithFile.Meta.LinkColor
	}

	if meta.TitleWithFile.Meta.Text != "" {
		template.TitleWithFile.Meta.Text = meta.TitleWithFile.Meta.Text
	}

	if meta.TitleWithFile.Meta.LinkText != "" {
		template.TitleWithFile.Meta.LinkText = meta.TitleWithFile.Meta.LinkText
	}

	if meta.TitleWithFile.Meta.TextAlignment != "" {
		template.TitleWithFile.Meta.TextAlignment = meta.TitleWithFile.Meta.TextAlignment
	}

	if meta.TitleWithFile.Meta.TextColor != "" {
		template.TitleWithFile.Meta.TextColor = meta.TitleWithFile.Meta.TextColor
	}

	if meta.TitleWithFile.Meta.TextSize != nil {
		template.TitleWithFile.Meta.TextSize = *meta.TitleWithFile.Meta.TextSize
	}

	if meta.TitleWithFile.Meta.Base64PdfFile != "" {
		template.TitleWithFile.Meta.Base64PdfFile = meta.TitleWithFile.Meta.Base64PdfFile
	}

	if meta.TitleWithFile.Meta.WeightFont != "" {
		template.TitleWithFile.Meta.WeightFont = meta.TitleWithFile.Meta.WeightFont
	}

	if meta.TitleWithFile.Meta.FileName != "" {
		template.TitleWithFile.Meta.FileName = meta.TitleWithFile.Meta.FileName
	}
}
