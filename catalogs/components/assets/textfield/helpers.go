package textfield

func (template *TextfieldTemplate) applyTextMetaValues(meta TextMeta) {
	if meta.Value != "" {
		template.TextField.Meta.Text = meta.Value
	}
	if meta.Size != nil {
		template.TextField.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.TextField.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.TextField.Meta.WeightFont = meta.WeightFont
	}
}

func (template *TextfieldTemplate) applyPlaceHolderMetaValues(meta TextMeta) {
	if meta.Value != "" {
		template.TextField.PlaceHolder.Meta.Text = meta.Value
	}
	if meta.Size != nil {
		template.TextField.PlaceHolder.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.TextField.PlaceHolder.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.TextField.PlaceHolder.Meta.WeightFont = meta.WeightFont
	}
}

func (template *TextfieldTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.Required != nil {
		template.Required = *meta.Required
	}
	if meta.IsEnable != nil {
		template.IsEnable = *meta.IsEnable
	}
	if meta.MaxLength != nil {
		template.MaxLength = *meta.MaxLength
	}
	if meta.MinLength != nil {
		template.MinLength = *meta.MinLength
	}
	if meta.Regex != "" {
		template.Regex = meta.Regex
	}
	if meta.RegexInline != "" {
		template.RegexInline = meta.RegexInline
	}
	if meta.KeyboardType != "" {
		template.KeyboardType = meta.KeyboardType
	}
	template.applyTextMetaValues(meta.Text)
	template.applyPlaceHolderMetaValues(meta.PlaceHolder)
}
